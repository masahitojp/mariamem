package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_IsTLS_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	return base.B2i32(v2 == int32(3)) & base.B2i32(v5 != int32(0))
}
func F__InitRng(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v88 int32
	_ = v88
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v143 int32
	_ = v143
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int64
	_ = v206
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v214 int64
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v254 int64
	_ = v254
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v270 int64
	_ = v270
	var v274 int64
	_ = v274
	var v279 int64
	_ = v279
	var v285 int32
	_ = v285
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v466 int32
	_ = v466
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v512 int32
	_ = v512
	var v517, v517__h uint64
	_, _ = v517, v517__h
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524, v524__h uint64
	_, _ = v524, v524__h
	var v525, v525__h uint64
	_, _ = v525, v525__h
	var v528, v528__h uint64
	_, _ = v528, v528__h
	var v534, v534__h uint64
	_, _ = v534, v534__h
	var v542, v542__h uint64
	_, _ = v542, v542__h
	var v550, v550__h uint64
	_, _ = v550, v550__h
	var v554, v554__h uint64
	_, _ = v554, v554__h
	var v556 int32
	_ = v556
	var v561, v561__h uint64
	_, _ = v561, v561__h
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v610 int32
	_ = v610
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v729 int32
	_ = v729
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	v18 = int32(-173)
	if l0 == v5 {
		v729 = v18
		m.G0 = v16 - int32(-64)
		return v729
	} else {
		if l2 != 0 {
			v22 = l1
		} else {
			v22 = int32(1)
		}
		if v22 == int32(0) {
			v729 = v18
			m.G0 = v16 - int32(-64)
			return v729
		} else {
			v25, v25__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(0), v25, v25__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
			v30 = F_wolfSSL_Malloc(m, int32(128))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v30
				if l2 != 0 {
					v37 = int32(36)
				} else {
					v37 = int32(52)
				}
				if v30 == int32(0) {
					v672 = int32(-125)
					v681 = int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v681)
					v687 = v672
					v696 = base.AtomicFence(m)
					if v37 != 0 {
						base.MemoryFill(m, v16, int32(0), v37)
					} else {
					}
					v699 = base.AtomicFence(m)
					v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v700 != 0 {
						F_wolfSSL_Free(m, v700)
						mBase = m.M
						v702 = m.ExcPending
						if v702 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
							switch v687 {
							case 0:
								v713 = int32(1)
								v715 = v687
							case 1:
								v709 = int32(-199)
								v713 = int32(2)
								v715 = v709
							default:
								v709 = v687
								v713 = int32(2)
								v715 = v709
							case 3:
								v713 = int32(3)
								v715 = int32(-209)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
							v729 = v715
							m.G0 = v16 - int32(-64)
							return v729
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
						switch v687 {
						case 0:
							v713 = int32(1)
							v715 = v687
						case 1:
							v709 = int32(-199)
							v713 = int32(2)
							v715 = v709
						default:
							v709 = v687
							v713 = int32(2)
							v715 = v709
						case 3:
							v713 = int32(3)
							v715 = int32(-209)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
						v729 = v715
						m.G0 = v16 - int32(-64)
						return v729
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v43 = m.G0
					v45 = v43 - int32(256)
					m.G0 = v45
					v47 = int32(0)
					v54 = int32(128)
					v57 = F_wc_RNG_HealthTest_ex_internal(m, v45, v47, v47, v47, int32(15988848), int32(48), v47, v47, v45+v54, v54, v42)
					mBase = m.M
					if v57 != 0 {
						v163 = v57
					} else {
						v63 = v5
						v65, v65__h = 0x0, 0x0
						for {
							v71 = int32(128)
							v73 = v45 + v71 + v63
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(4))), 0, 4)))
							v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(15988896))), 0, 8)))
							v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(15988900))), 0, 4)))
							__sv1, __sv1__h = base.Simd_p_i64x2_splat(v79 ^ v80)
							v93, v93__h = base.Simd_p_fx382(m, v76^v88, v65, v65__h, __sv1, __sv1__h)
							v95 = v63 + int32(8)
							if v95 != v71 {
								v63 = v95
								v65, v65__h = v93, v93__h
								continue
							} else {
								break
							}
							break
						}
						if base.Simd_p_v128_any_true(v93, v93__h) != 0 {
							v163 = int32(-1)
						} else {
							v100 = int32(0)
							v108 = int32(128)
							v111 = F_wc_RNG_HealthTest_ex_internal(m, v45, v100, int32(15988880), int32(16), int32(15988848), int32(32), v100, v100, v45+v108, v108, v42)
							mBase = m.M
							if v111 != 0 {
								v163 = v111
							} else {
								v118 = v100
								v120, v120__h = 0x0, 0x0
								for {
									v126 = int32(128)
									v128 = v45 + v126 + v118
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(4))), 0, 4)))
									v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(15988896))), 0, 8)))
									v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(15988900))), 0, 4)))
									__sv2, __sv2__h = base.Simd_p_i64x2_splat(v134 ^ v135)
									v148, v148__h = base.Simd_p_fx382(m, v131^v143, v120, v120__h, __sv2, __sv2__h)
									v150 = v118 + int32(8)
									if v150 != v126 {
										v118 = v150
										v120, v120__h = v148, v148__h
										continue
									} else {
										break
									}
									break
								}
								if base.Simd_p_v128_any_true(v148, v148__h) != 0 {
									v156 = int32(-1)
								} else {
									v156 = int32(0)
								}
								v163 = v156
							}
						}
					}
					m.G0 = v45 + int32(256)
					if v163 != 0 {
						v687 = int32(3)
						v696 = base.AtomicFence(m)
						if v37 != 0 {
							base.MemoryFill(m, v16, int32(0), v37)
						} else {
						}
						v699 = base.AtomicFence(m)
						v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v700 != 0 {
							F_wolfSSL_Free(m, v700)
							mBase = m.M
							v702 = m.ExcPending
							if v702 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
								switch v687 {
								case 0:
									v713 = int32(1)
									v715 = v687
								case 1:
									v709 = int32(-199)
									v713 = int32(2)
									v715 = v709
								default:
									v709 = v687
									v713 = int32(2)
									v715 = v709
								case 3:
									v713 = int32(3)
									v715 = int32(-209)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
								v729 = v715
								m.G0 = v16 - int32(-64)
								return v729
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
							switch v687 {
							case 0:
								v713 = int32(1)
								v715 = v687
							case 1:
								v709 = int32(-199)
								v713 = int32(2)
								v715 = v709
							default:
								v709 = v687
								v713 = int32(2)
								v715 = v709
							case 3:
								v713 = int32(3)
								v715 = int32(-209)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
							v729 = v715
							m.G0 = v16 - int32(-64)
							return v729
						}
					} else {
						v176 = F___wrap_open(m, int32(8571381), int32(67108864), int32(0))
						mBase = m.M
						v177 = m.ExcPending
						if v177 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v176
							if v176 != int32(-1) {
								v190 = v176
								v197 = m.G0
								v199 = v197 - int32(16)
								m.G0 = v199
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v202 != 0 {
									v204 = F___clock_gettime(m, int32(1), v199)
									mBase = m.M
									v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 8)))
									v209 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4))))
									if v204 != 0 {
										v211 = int64(0)
									} else {
										v211 = v206*int64(-1000000000) - v209
									}
									v214 = v211
								} else {
									v214 = int64(0)
								}
								v215 = m.G0
								v217 = v215 - int32(16)
								m.G0 = v217
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 12, 4))) = v37
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = v16
								v226 = F___wasi_fd_read(m, v190, v217+int32(8), int32(1), v217+int32(4))
								mBase = m.M
								if v226 != 0 {
									v227 = m.G1
									if v226 == int32(76) {
										v231 = int32(8)
									} else {
										v231 = v226
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v231
									v235 = int32(-1)
								} else {
									v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
									v235 = v234
								}
								m.G0 = v217 + int32(16)
								v239 = m.G1
								if v235 < int32(0) {
								} else {
									v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v243 == int32(0) {
									} else {
										v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(344))), 0, 4)))
										if v248 != 0 {
										} else {
											v249 = m.G1
											v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
											v252 = F___clock_gettime(m, int32(1), v199)
											mBase = m.M
											v253 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4))))
											v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 8)))
											v256 = F___pthread_mutex_lock(m, int32(18774108))
											mBase = m.M
											if base.Ui32(int32(4095)) < base.Ui32(v190) {
											} else {
												v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190<<(uint(int32(2))%32))), 18873792, 4)))
												if v261 < int32(0) {
												} else {
													v265 = v261 * int32(440)
													v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831936, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831936, 8))) = v266 + base.I64_extend_i32_u(v235)
													v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831952, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831952, 8))) = v270 + int64(1)
													v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831968, 8)))
													if v252 != 0 {
														v279 = int64(0)
													} else {
														v279 = v254*int64(1000000000) + v253
													}
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831968, 8))) = v274 + (v279 + v214)
												}
											}
											v285 = F___pthread_mutex_unlock(m, int32(18774108))
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v250
										}
									}
								}
								m.G0 = v199 + int32(16)
								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v297 = F___wrap_close(m, v296)
								mBase = m.M
								if v37 != v235 {
									v672 = int32(1)
									v681 = int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v681)
									v687 = v672
									v696 = base.AtomicFence(m)
									if v37 != 0 {
										base.MemoryFill(m, v16, int32(0), v37)
									} else {
									}
									v699 = base.AtomicFence(m)
									v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v700 != 0 {
										F_wolfSSL_Free(m, v700)
										mBase = m.M
										v702 = m.ExcPending
										if v702 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
											switch v687 {
											case 0:
												v713 = int32(1)
												v715 = v687
											case 1:
												v709 = int32(-199)
												v713 = int32(2)
												v715 = v709
											default:
												v709 = v687
												v713 = int32(2)
												v715 = v709
											case 3:
												v713 = int32(3)
												v715 = int32(-209)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
											v729 = v715
											m.G0 = v16 - int32(-64)
											return v729
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
										switch v687 {
										case 0:
											v713 = int32(1)
											v715 = v687
										case 1:
											v709 = int32(-199)
											v713 = int32(2)
											v715 = v709
										default:
											v709 = v687
											v713 = int32(2)
											v715 = v709
										case 3:
											v713 = int32(3)
											v715 = int32(-209)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
										v729 = v715
										m.G0 = v16 - int32(-64)
										return v729
									}
								} else {
									v300 = int32(0)
									v310 = m.G0
									v312 = v310 - int32(512)
									m.G0 = v312
									v314 = int32(-173)
									if v16 == v300 {
										v625 = v314
									} else {
										if base.Ui32(v37) < base.Ui32(int32(4)) {
											v625 = v314
										} else {
											v321 = int32(1)
											v322 = v37 - v321
											v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
											v331 = v327
											v332 = v14 + int32(-62)
											v334 = v321
											v335 = v322 & int32(-2)
											v339 = v300
											for {
												v341 = int32(1)
												v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332-v341)), 0, 1))))
												if v346 != v331&int32(255) {
													v350 = v341
												} else {
													v350 = v334 + v341
												}
												v354 = int32(1)
												v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
												if v357 != v346 {
													v359 = v354
												} else {
													v359 = v350 + v354
												}
												v362 = v339 | base.B2i32(int32(30) < v350) | base.B2i32(int32(30) < v359)
												v363 = int32(2)
												v364 = v332 + v363
												v366 = v335 - v363
												if v366 != 0 {
													v331 = v357
													v332 = v364
													v334 = v359
													v335 = v366
													v339 = v362
													continue
												} else {
													break
												}
												break
											}
											if v322&v321 != 0 {
												v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-int32(1))), 0, 1))))
												v375 = v362 | base.B2i32(v369 == v357)&base.B2i32(int32(29) < v359)
											} else {
												v375 = v362
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = base.I32_wrap_i64(int64(base.Ui64(base.I64_extend_i32_u(v37)-int64(512))>>(uint(int64(63))%64))) - int32(1)
											v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
											v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
											v387 = int32(0)
											v389 = int32(512)
											base.MemoryFill(m, v312, v387, v389)
											v393 = v37 & (v385 ^ int32(-1))
											v396 = v393 | v386&v389
											if v396 == v387 {
											} else {
												v400 = v393 & int32(3)
												if base.Ui32(int32(4)) <= base.Ui32(v396) {
													v410 = v387
													for {
														v416 = v16 + v410
														v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
														v418 = int32(1)
														v420 = v312 + v417<<(uint(v418)%32)
														v421 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 2))))
														v423 = v421 + v418
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 2))) = uint16(v423)
														v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+v418)), 0, 1))))
														v430 = v312 + v427<<(uint(v418)%32)
														v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 2))))
														v433 = v431 + v418
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 2))) = uint16(v433)
														v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+int32(2))), 0, 1))))
														v440 = v312 + v437<<(uint(v418)%32)
														v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))))
														v443 = v441 + v418
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))) = uint16(v443)
														v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+int32(3))), 0, 1))))
														v450 = v312 + v447<<(uint(v418)%32)
														v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 2))))
														v453 = v451 + v418
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 2))) = uint16(v453)
														v456 = v410 + int32(4)
														if v396-v400 != v456 {
															v410 = v456
															continue
														} else {
															break
														}
														break
													}
													if v400 == int32(0) {
													} else {
														v466 = v456
														v475 = v400
														v476 = v16 + v466
														for {
															v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))))
															v486 = int32(1)
															v488 = v312 + v485<<(uint(v486)%32)
															v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))))
															v491 = v489 + v486
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))) = uint16(v491)
															v496 = v475 - v486
															if v496 != 0 {
																v475 = v496
																v476 = v476 + v486
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													v466 = v387
													v475 = v400
													v476 = v16 + v466
													for {
														v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))))
														v486 = int32(1)
														v488 = v312 + v485<<(uint(v486)%32)
														v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))))
														v491 = v489 + v486
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))) = uint16(v491)
														v496 = v475 - v486
														if v496 != 0 {
															v475 = v496
															v476 = v476 + v486
															continue
														} else {
															break
														}
														break
													}
												}
											}
											v512 = int32(0)
											v517, v517__h = 0x0, 0x0
											for {
												v522 = v512 + v312
												v523 = int32(0)
												v524, v524__h = base.Simd_p_v128_load(m, v522, v523)
												v525, v525__h = 0x144014401440144, 0x144014401440144
												v528, v528__h = 0x100000001, 0x100000001
												v534, v534__h = base.Simd_p_v128_load64_zero(m, v522+int32(8), v523)
												v542, v542__h = base.Simd_p_v128_load(m, v522+int32(16), v523)
												v550, v550__h = base.Simd_p_v128_load64_zero(m, v522+int32(24), v523)
												v554, v554__h = base.Simd_p_fx242(m, v517, v517__h, v524, v524__h, v525, v525__h, v528, v528__h, v534, v534__h, v542, v542__h, v550, v550__h)
												v556 = v512 + int32(32)
												if v556 != int32(512) {
													v512 = v556
													v517, v517__h = v554, v554__h
													continue
												} else {
													break
												}
												break
											}
											v561, v561__h = base.Simd_p_fx221(m, v554, v554__h, v525, v525__h)
											__sv3, __sv3__h = base.Simd_p_fx222(m, v561, v561__h)
											v566 = base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, int32(0))
											if base.Ui32(v396) < base.Ui32(v37) {
												v568 = v16
												v569 = v37
												v571 = v566
												for {
													v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))))
													v581 = int32(1)
													v583 = v312 + v580<<(uint(v581)%32)
													v584 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 2))))
													v586 = v584 - v581
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 2))) = uint16(v586)
													v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568+v396)), 0, 1))))
													v592 = v312 + v589<<(uint(v581)%32)
													v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))))
													v595 = v593 + v581
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))) = uint16(v595)
													v603 = v571 | base.B2i32(base.Ui32(int32(324)) < base.Ui32(v595&int32(65535)))
													v605 = v569 - v581
													if v396 != v605 {
														v568 = v568 + v581
														v569 = v605
														v571 = v603
														continue
													} else {
														break
													}
													break
												}
												v610 = v603
											} else {
												v610 = v566
											}
											if v375 != 0 {
												v625 = int32(-294)
											} else {
												if v610 != 0 {
													v622 = int32(-295)
												} else {
													v622 = int32(0)
												}
												v625 = v622
											}
										}
									}
									m.G0 = v312 + int32(512)
									if v625 != 0 {
										v687 = v625
										v696 = base.AtomicFence(m)
										if v37 != 0 {
											base.MemoryFill(m, v16, int32(0), v37)
										} else {
										}
										v699 = base.AtomicFence(m)
										v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v700 != 0 {
											F_wolfSSL_Free(m, v700)
											mBase = m.M
											v702 = m.ExcPending
											if v702 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
												switch v687 {
												case 0:
													v713 = int32(1)
													v715 = v687
												case 1:
													v709 = int32(-199)
													v713 = int32(2)
													v715 = v709
												default:
													v709 = v687
													v713 = int32(2)
													v715 = v709
												case 3:
													v713 = int32(3)
													v715 = int32(-209)
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
												v729 = v715
												m.G0 = v16 - int32(-64)
												return v729
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
											switch v687 {
											case 0:
												v713 = int32(1)
												v715 = v687
											case 1:
												v709 = int32(-199)
												v713 = int32(2)
												v715 = v709
											default:
												v709 = v687
												v713 = int32(2)
												v715 = v709
											case 3:
												v713 = int32(3)
												v715 = int32(-209)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
											v729 = v715
											m.G0 = v16 - int32(-64)
											return v729
										}
									} else {
										v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										base.MemoryFill(m, v639, int32(0), int32(128))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 120, 4))) = v638
										v644 = int32(1)
										v646 = v639 + int32(8)
										v647 = int32(4)
										v652 = F_Hash_df(m, v639, v646, v647, v16|v647, v37-v647, l1, l2)
										mBase = m.M
										if v652 != 0 {
											v687 = v644
											v696 = base.AtomicFence(m)
											if v37 != 0 {
												base.MemoryFill(m, v16, int32(0), v37)
											} else {
											}
											v699 = base.AtomicFence(m)
											v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v700 != 0 {
												F_wolfSSL_Free(m, v700)
												mBase = m.M
												v702 = m.ExcPending
												if v702 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
													switch v687 {
													case 0:
														v713 = int32(1)
														v715 = v687
													case 1:
														v709 = int32(-199)
														v713 = int32(2)
														v715 = v709
													default:
														v709 = v687
														v713 = int32(2)
														v715 = v709
													case 3:
														v713 = int32(3)
														v715 = int32(-209)
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
													v729 = v715
													m.G0 = v16 - int32(-64)
													return v729
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
												switch v687 {
												case 0:
													v713 = int32(1)
													v715 = v687
												case 1:
													v709 = int32(-199)
													v713 = int32(2)
													v715 = v709
												default:
													v709 = v687
													v713 = int32(2)
													v715 = v709
												case 3:
													v713 = int32(3)
													v715 = int32(-209)
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
												v729 = v715
												m.G0 = v16 - int32(-64)
												return v729
											}
										} else {
											v655 = int32(0)
											v659 = F_Hash_df(m, v639, v639+int32(63), v655, v646, int32(55), v655, v655)
											mBase = m.M
											if v659 != 0 {
												v687 = v644
												v696 = base.AtomicFence(m)
												if v37 != 0 {
													base.MemoryFill(m, v16, int32(0), v37)
												} else {
												}
												v699 = base.AtomicFence(m)
												v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												if v700 != 0 {
													F_wolfSSL_Free(m, v700)
													mBase = m.M
													v702 = m.ExcPending
													if v702 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
														switch v687 {
														case 0:
															v713 = int32(1)
															v715 = v687
														case 1:
															v709 = int32(-199)
															v713 = int32(2)
															v715 = v709
														default:
															v709 = v687
															v713 = int32(2)
															v715 = v709
														case 3:
															v713 = int32(3)
															v715 = int32(-209)
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
														v729 = v715
														m.G0 = v16 - int32(-64)
														return v729
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
													switch v687 {
													case 0:
														v713 = int32(1)
														v715 = v687
													case 1:
														v709 = int32(-199)
														v713 = int32(2)
														v715 = v709
													default:
														v709 = v687
														v713 = int32(2)
														v715 = v709
													case 3:
														v713 = int32(3)
														v715 = int32(-209)
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
													v729 = v715
													m.G0 = v16 - int32(-64)
													return v729
												}
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 8))) = int64(1)
												v662 = base.AtomicFence(m)
												if v37 != 0 {
													base.MemoryFill(m, v16, int32(0), v37)
												} else {
												}
												v666 = base.AtomicFence(m)
												v713 = int32(1)
												v715 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
												v729 = v715
												m.G0 = v16 - int32(-64)
												return v729
											}
										}
									}
								}
							} else {
								v184 = F___wrap_open(m, int32(8571394), int32(67108864), int32(0))
								mBase = m.M
								v185 = m.ExcPending
								if v185 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v184
									if v184 != int32(-1) {
										v190 = v184
										v197 = m.G0
										v199 = v197 - int32(16)
										m.G0 = v199
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v202 != 0 {
											v204 = F___clock_gettime(m, int32(1), v199)
											mBase = m.M
											v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 8)))
											v209 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4))))
											if v204 != 0 {
												v211 = int64(0)
											} else {
												v211 = v206*int64(-1000000000) - v209
											}
											v214 = v211
										} else {
											v214 = int64(0)
										}
										v215 = m.G0
										v217 = v215 - int32(16)
										m.G0 = v217
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 12, 4))) = v37
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = v16
										v226 = F___wasi_fd_read(m, v190, v217+int32(8), int32(1), v217+int32(4))
										mBase = m.M
										if v226 != 0 {
											v227 = m.G1
											if v226 == int32(76) {
												v231 = int32(8)
											} else {
												v231 = v226
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = v231
											v235 = int32(-1)
										} else {
											v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
											v235 = v234
										}
										m.G0 = v217 + int32(16)
										v239 = m.G1
										if v235 < int32(0) {
										} else {
											v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v243 == int32(0) {
											} else {
												v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(344))), 0, 4)))
												if v248 != 0 {
												} else {
													v249 = m.G1
													v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
													v252 = F___clock_gettime(m, int32(1), v199)
													mBase = m.M
													v253 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4))))
													v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 8)))
													v256 = F___pthread_mutex_lock(m, int32(18774108))
													mBase = m.M
													if base.Ui32(int32(4095)) < base.Ui32(v190) {
													} else {
														v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190<<(uint(int32(2))%32))), 18873792, 4)))
														if v261 < int32(0) {
														} else {
															v265 = v261 * int32(440)
															v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831936, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831936, 8))) = v266 + base.I64_extend_i32_u(v235)
															v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831952, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831952, 8))) = v270 + int64(1)
															v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831968, 8)))
															if v252 != 0 {
																v279 = int64(0)
															} else {
																v279 = v254*int64(1000000000) + v253
															}
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 18831968, 8))) = v274 + (v279 + v214)
														}
													}
													v285 = F___pthread_mutex_unlock(m, int32(18774108))
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v250
												}
											}
										}
										m.G0 = v199 + int32(16)
										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v297 = F___wrap_close(m, v296)
										mBase = m.M
										if v37 != v235 {
											v672 = int32(1)
											v681 = int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v681)
											v687 = v672
											v696 = base.AtomicFence(m)
											if v37 != 0 {
												base.MemoryFill(m, v16, int32(0), v37)
											} else {
											}
											v699 = base.AtomicFence(m)
											v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v700 != 0 {
												F_wolfSSL_Free(m, v700)
												mBase = m.M
												v702 = m.ExcPending
												if v702 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
													switch v687 {
													case 0:
														v713 = int32(1)
														v715 = v687
													case 1:
														v709 = int32(-199)
														v713 = int32(2)
														v715 = v709
													default:
														v709 = v687
														v713 = int32(2)
														v715 = v709
													case 3:
														v713 = int32(3)
														v715 = int32(-209)
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
													v729 = v715
													m.G0 = v16 - int32(-64)
													return v729
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
												switch v687 {
												case 0:
													v713 = int32(1)
													v715 = v687
												case 1:
													v709 = int32(-199)
													v713 = int32(2)
													v715 = v709
												default:
													v709 = v687
													v713 = int32(2)
													v715 = v709
												case 3:
													v713 = int32(3)
													v715 = int32(-209)
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
												v729 = v715
												m.G0 = v16 - int32(-64)
												return v729
											}
										} else {
											v300 = int32(0)
											v310 = m.G0
											v312 = v310 - int32(512)
											m.G0 = v312
											v314 = int32(-173)
											if v16 == v300 {
												v625 = v314
											} else {
												if base.Ui32(v37) < base.Ui32(int32(4)) {
													v625 = v314
												} else {
													v321 = int32(1)
													v322 = v37 - v321
													v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
													v331 = v327
													v332 = v14 + int32(-62)
													v334 = v321
													v335 = v322 & int32(-2)
													v339 = v300
													for {
														v341 = int32(1)
														v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332-v341)), 0, 1))))
														if v346 != v331&int32(255) {
															v350 = v341
														} else {
															v350 = v334 + v341
														}
														v354 = int32(1)
														v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
														if v357 != v346 {
															v359 = v354
														} else {
															v359 = v350 + v354
														}
														v362 = v339 | base.B2i32(int32(30) < v350) | base.B2i32(int32(30) < v359)
														v363 = int32(2)
														v364 = v332 + v363
														v366 = v335 - v363
														if v366 != 0 {
															v331 = v357
															v332 = v364
															v334 = v359
															v335 = v366
															v339 = v362
															continue
														} else {
															break
														}
														break
													}
													if v322&v321 != 0 {
														v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-int32(1))), 0, 1))))
														v375 = v362 | base.B2i32(v369 == v357)&base.B2i32(int32(29) < v359)
													} else {
														v375 = v362
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = base.I32_wrap_i64(int64(base.Ui64(base.I64_extend_i32_u(v37)-int64(512))>>(uint(int64(63))%64))) - int32(1)
													v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
													v387 = int32(0)
													v389 = int32(512)
													base.MemoryFill(m, v312, v387, v389)
													v393 = v37 & (v385 ^ int32(-1))
													v396 = v393 | v386&v389
													if v396 == v387 {
													} else {
														v400 = v393 & int32(3)
														if base.Ui32(int32(4)) <= base.Ui32(v396) {
															v410 = v387
															for {
																v416 = v16 + v410
																v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))))
																v418 = int32(1)
																v420 = v312 + v417<<(uint(v418)%32)
																v421 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 2))))
																v423 = v421 + v418
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 2))) = uint16(v423)
																v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+v418)), 0, 1))))
																v430 = v312 + v427<<(uint(v418)%32)
																v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 2))))
																v433 = v431 + v418
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 2))) = uint16(v433)
																v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+int32(2))), 0, 1))))
																v440 = v312 + v437<<(uint(v418)%32)
																v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))))
																v443 = v441 + v418
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))) = uint16(v443)
																v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416+int32(3))), 0, 1))))
																v450 = v312 + v447<<(uint(v418)%32)
																v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 2))))
																v453 = v451 + v418
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 2))) = uint16(v453)
																v456 = v410 + int32(4)
																if v396-v400 != v456 {
																	v410 = v456
																	continue
																} else {
																	break
																}
																break
															}
															if v400 == int32(0) {
															} else {
																v466 = v456
																v475 = v400
																v476 = v16 + v466
																for {
																	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))))
																	v486 = int32(1)
																	v488 = v312 + v485<<(uint(v486)%32)
																	v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))))
																	v491 = v489 + v486
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))) = uint16(v491)
																	v496 = v475 - v486
																	if v496 != 0 {
																		v475 = v496
																		v476 = v476 + v486
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v466 = v387
															v475 = v400
															v476 = v16 + v466
															for {
																v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))))
																v486 = int32(1)
																v488 = v312 + v485<<(uint(v486)%32)
																v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))))
																v491 = v489 + v486
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 2))) = uint16(v491)
																v496 = v475 - v486
																if v496 != 0 {
																	v475 = v496
																	v476 = v476 + v486
																	continue
																} else {
																	break
																}
																break
															}
														}
													}
													v512 = int32(0)
													v517, v517__h = 0x0, 0x0
													for {
														v522 = v512 + v312
														v523 = int32(0)
														v524, v524__h = base.Simd_p_v128_load(m, v522, v523)
														v525, v525__h = 0x144014401440144, 0x144014401440144
														v528, v528__h = 0x100000001, 0x100000001
														v534, v534__h = base.Simd_p_v128_load64_zero(m, v522+int32(8), v523)
														v542, v542__h = base.Simd_p_v128_load(m, v522+int32(16), v523)
														v550, v550__h = base.Simd_p_v128_load64_zero(m, v522+int32(24), v523)
														v554, v554__h = base.Simd_p_fx242(m, v517, v517__h, v524, v524__h, v525, v525__h, v528, v528__h, v534, v534__h, v542, v542__h, v550, v550__h)
														v556 = v512 + int32(32)
														if v556 != int32(512) {
															v512 = v556
															v517, v517__h = v554, v554__h
															continue
														} else {
															break
														}
														break
													}
													v561, v561__h = base.Simd_p_fx221(m, v554, v554__h, v525, v525__h)
													__sv4, __sv4__h = base.Simd_p_fx222(m, v561, v561__h)
													v566 = base.Simd_p_i32x4_extract_lane(__sv4, __sv4__h, int32(0))
													if base.Ui32(v396) < base.Ui32(v37) {
														v568 = v16
														v569 = v37
														v571 = v566
														for {
															v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))))
															v581 = int32(1)
															v583 = v312 + v580<<(uint(v581)%32)
															v584 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 2))))
															v586 = v584 - v581
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 2))) = uint16(v586)
															v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568+v396)), 0, 1))))
															v592 = v312 + v589<<(uint(v581)%32)
															v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))))
															v595 = v593 + v581
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 2))) = uint16(v595)
															v603 = v571 | base.B2i32(base.Ui32(int32(324)) < base.Ui32(v595&int32(65535)))
															v605 = v569 - v581
															if v396 != v605 {
																v568 = v568 + v581
																v569 = v605
																v571 = v603
																continue
															} else {
																break
															}
															break
														}
														v610 = v603
													} else {
														v610 = v566
													}
													if v375 != 0 {
														v625 = int32(-294)
													} else {
														if v610 != 0 {
															v622 = int32(-295)
														} else {
															v622 = int32(0)
														}
														v625 = v622
													}
												}
											}
											m.G0 = v312 + int32(512)
											if v625 != 0 {
												v687 = v625
												v696 = base.AtomicFence(m)
												if v37 != 0 {
													base.MemoryFill(m, v16, int32(0), v37)
												} else {
												}
												v699 = base.AtomicFence(m)
												v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												if v700 != 0 {
													F_wolfSSL_Free(m, v700)
													mBase = m.M
													v702 = m.ExcPending
													if v702 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
														switch v687 {
														case 0:
															v713 = int32(1)
															v715 = v687
														case 1:
															v709 = int32(-199)
															v713 = int32(2)
															v715 = v709
														default:
															v709 = v687
															v713 = int32(2)
															v715 = v709
														case 3:
															v713 = int32(3)
															v715 = int32(-209)
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
														v729 = v715
														m.G0 = v16 - int32(-64)
														return v729
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
													switch v687 {
													case 0:
														v713 = int32(1)
														v715 = v687
													case 1:
														v709 = int32(-199)
														v713 = int32(2)
														v715 = v709
													default:
														v709 = v687
														v713 = int32(2)
														v715 = v709
													case 3:
														v713 = int32(3)
														v715 = int32(-209)
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
													v729 = v715
													m.G0 = v16 - int32(-64)
													return v729
												}
											} else {
												v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												base.MemoryFill(m, v639, int32(0), int32(128))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 120, 4))) = v638
												v644 = int32(1)
												v646 = v639 + int32(8)
												v647 = int32(4)
												v652 = F_Hash_df(m, v639, v646, v647, v16|v647, v37-v647, l1, l2)
												mBase = m.M
												if v652 != 0 {
													v687 = v644
													v696 = base.AtomicFence(m)
													if v37 != 0 {
														base.MemoryFill(m, v16, int32(0), v37)
													} else {
													}
													v699 = base.AtomicFence(m)
													v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													if v700 != 0 {
														F_wolfSSL_Free(m, v700)
														mBase = m.M
														v702 = m.ExcPending
														if v702 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
															switch v687 {
															case 0:
																v713 = int32(1)
																v715 = v687
															case 1:
																v709 = int32(-199)
																v713 = int32(2)
																v715 = v709
															default:
																v709 = v687
																v713 = int32(2)
																v715 = v709
															case 3:
																v713 = int32(3)
																v715 = int32(-209)
															}
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
															v729 = v715
															m.G0 = v16 - int32(-64)
															return v729
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
														switch v687 {
														case 0:
															v713 = int32(1)
															v715 = v687
														case 1:
															v709 = int32(-199)
															v713 = int32(2)
															v715 = v709
														default:
															v709 = v687
															v713 = int32(2)
															v715 = v709
														case 3:
															v713 = int32(3)
															v715 = int32(-209)
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
														v729 = v715
														m.G0 = v16 - int32(-64)
														return v729
													}
												} else {
													v655 = int32(0)
													v659 = F_Hash_df(m, v639, v639+int32(63), v655, v646, int32(55), v655, v655)
													mBase = m.M
													if v659 != 0 {
														v687 = v644
														v696 = base.AtomicFence(m)
														if v37 != 0 {
															base.MemoryFill(m, v16, int32(0), v37)
														} else {
														}
														v699 = base.AtomicFence(m)
														v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														if v700 != 0 {
															F_wolfSSL_Free(m, v700)
															mBase = m.M
															v702 = m.ExcPending
															if v702 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
																switch v687 {
																case 0:
																	v713 = int32(1)
																	v715 = v687
																case 1:
																	v709 = int32(-199)
																	v713 = int32(2)
																	v715 = v709
																default:
																	v709 = v687
																	v713 = int32(2)
																	v715 = v709
																case 3:
																	v713 = int32(3)
																	v715 = int32(-209)
																}
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
																v729 = v715
																m.G0 = v16 - int32(-64)
																return v729
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
															switch v687 {
															case 0:
																v713 = int32(1)
																v715 = v687
															case 1:
																v709 = int32(-199)
																v713 = int32(2)
																v715 = v709
															default:
																v709 = v687
																v713 = int32(2)
																v715 = v709
															case 3:
																v713 = int32(3)
																v715 = int32(-209)
															}
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
															v729 = v715
															m.G0 = v16 - int32(-64)
															return v729
														}
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 8))) = int64(1)
														v662 = base.AtomicFence(m)
														if v37 != 0 {
															base.MemoryFill(m, v16, int32(0), v37)
														} else {
														}
														v666 = base.AtomicFence(m)
														v713 = int32(1)
														v715 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
														v729 = v715
														m.G0 = v16 - int32(-64)
														return v729
													}
												}
											}
										}
									} else {
										v672 = int32(1)
										v681 = int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v681)
										v687 = v672
										v696 = base.AtomicFence(m)
										if v37 != 0 {
											base.MemoryFill(m, v16, int32(0), v37)
										} else {
										}
										v699 = base.AtomicFence(m)
										v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v700 != 0 {
											F_wolfSSL_Free(m, v700)
											mBase = m.M
											v702 = m.ExcPending
											if v702 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
												switch v687 {
												case 0:
													v713 = int32(1)
													v715 = v687
												case 1:
													v709 = int32(-199)
													v713 = int32(2)
													v715 = v709
												default:
													v709 = v687
													v713 = int32(2)
													v715 = v709
												case 3:
													v713 = int32(3)
													v715 = int32(-209)
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
												v729 = v715
												m.G0 = v16 - int32(-64)
												return v729
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
											switch v687 {
											case 0:
												v713 = int32(1)
												v715 = v687
											case 1:
												v709 = int32(-199)
												v713 = int32(2)
												v715 = v709
											default:
												v709 = v687
												v713 = int32(2)
												v715 = v709
											case 3:
												v713 = int32(3)
												v715 = int32(-209)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v713)
											v729 = v715
											m.G0 = v16 - int32(-64)
											return v729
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
func F___islower_l(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0-int32(97)) < base.Ui32(int32(26)))
}
func F___iswupper_l(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	v2 = int32(0)
	if base.Ui32(int32(131071)) < base.Ui32(l0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return base.B2i32(v117 != l0)
L2:
	;
	v117 = l0
	goto L1
L3:
	;
	v12 = int32(255)
	v13 = l0 & v12
	v14 = int32(3)
	v15 = base.I32_div_u_s(v13, v14)
	v21 = int32(2)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l0-v15*v14)&v12<<(uint(v21)%32))), 16489312, 4)))
	v24 = int32(8)
	v25 = int32(base.Ui32(l0) >> (uint(v24) % 32))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16490688, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26*int32(86)+v15)), 16490688, 1))))
	v35 = base.I32_rem_u_s(int32(base.Ui32(v23*v30)>>(uint(int32(11))%32)), int32(6))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16493360, 1))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v35+v36)<<(uint(v21)%32))), 16489328, 4)))
	v42 = v40 >> (uint(v24) % 32)
	v44 = v40 & v12
	if base.Ui32(v44) <= base.Ui32(int32(1)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v117 = v42&(int32(0)-(v2^v44)) + l0
	goto L1
L5:
	;
	goto L6
L6:
	;
	v53 = v42 & int32(255)
	if v53 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v60 = v53
	v61 = int32(base.Ui32(v42) >> (uint(int32(8)) % 32))
	goto L8
L8:
	;
	v67 = int32(1)
	v68 = int32(base.Ui32(v60) >> (uint(v67) % 32))
	v69 = v68 + v61
	v71 = v69 << (uint(v67) % 32)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16490288, 1))))
	if v72 == v13 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L2
L10:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(16490288))), 1, 1))))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76<<(uint(int32(2))%32))), 16489328, 4)))
	v81 = v79 & int32(255)
	if base.Ui32(v81) <= base.Ui32(int32(1)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v95 = base.B2i32(base.Ui32(v13) < base.Ui32(v72))
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v117 = (int32(0)-(v2^v81))&(v79>>(uint(int32(8))%32)) + l0
	goto L1
L14:
	;
	goto L15
L15:
	;
	goto L17
L17:
	;
	goto L18
L18:
	;
	v117 = int32(1) + l0
	goto L1
L19:
	;
	v96 = v61
	goto L21
L20:
	;
	v96 = v69
	goto L21
L21:
	;
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v98 = v68
	goto L24
L23:
	;
	v98 = v60 - v68
	goto L24
L24:
	;
	if v98 != 0 {
		v60 = v98
		v61 = v96
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L9
}
func F_init_block(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v120 int32
	_ = v120
	v5 = int32(0)
	for {
		v7 = l0 + v5
		v10 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(152))), 0, 2))) = uint16(v10)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(148))), 0, 2))) = uint16(v10)
		v17 = v5 + int32(8)
		if v17 != int32(1144) {
			v5 = v17
			continue
		} else {
			break
		}
		break
	}
	v20 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2756, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2752, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2748, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2744, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2736, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2732, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2728, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2724, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2720, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2716, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2704, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2700, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2696, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2692, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2688, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2684, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2556, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2552, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2548, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2544, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2540, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2536, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2532, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2528, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2520, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2508, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2492, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2480, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2476, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2472, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2464, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2460, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2456, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2452, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2448, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2444, 2))) = uint16(v20)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2440, 2))) = uint16(v20)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5804, 8))) = int64(0)
	v120 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1172, 2))) = uint16(v120)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5800, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4))) = v20
	return
}
func F_init_io_cache_share(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v24 int64
	_ = v24
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int64
	_ = v72
	var v76 int64
	_ = v76
	var v80 int64
	_ = v80
	var v84 int64
	_ = v84
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int64
	_ = v130
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	v14 = int32(16)
	v15 = v13 + v14
	v16 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v16
	v19 = v13 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v16
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v24
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 8))) = v28
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v14)), 0, 8))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = int32(0)
	v47 = m.G0
	v49 = v47 - int32(48)
	v51 = v49 + int32(8)
	v52 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = v52
	v55 = v49 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v52
	v59 = v49 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8))) = v52
	v63 = v49 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8))) = v52
	v67 = v49 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v52
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 8))) = v72
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 8))) = v76
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(44))), 0, 8))) = v80
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(52))), 0, 8))) = v84
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(60))), 0, 8))) = v88
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(68))), 0, 8))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(0)
	v105 = m.G0
	v107 = v105 - int32(48)
	v109 = v107 + int32(8)
	v110 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8))) = v110
	v113 = v107 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v110
	v117 = v107 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 8))) = v110
	v121 = v107 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8))) = v110
	v125 = v107 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8))) = v110
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v110
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(80))), 0, 8))) = v130
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(88))), 0, 8))) = v134
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(96))), 0, 8))) = v138
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(104))), 0, 8))) = v142
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(112))), 0, 8))) = v146
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(120))), 0, 8))) = v150
	v153 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4))) = l3
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(783)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l1
	if l2 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = int32(781)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4))) = l1
	} else {
	}
	return
}
func F_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v37 int32
	_ = v37
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895568, 0, 4)))
	v18 = F_my_malloc(m, l1<<(uint(int32(2))%32)+int32(4), int32(16))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18
		if v18 == int32(0) {
			return int32(1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l7
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l5
			if l3 != 0 {
				v37 = int32(-1)
			} else {
				v37 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v37
			return int32(0)
		}
	}
}
func F_intern_filename(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	if l0 == l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L6
L2:
	;
	v33 = l1
	goto L3
L3:
	;
	v44 = v33 - int32(1)
	v46 = v33
	goto L13
L4:
	;
	v33 = v8
	goto L3
L5:
	;
	goto L4
L6:
	;
	v15 = v8
	v16 = l1
	v17 = int32(512)
	goto L7
L7:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v19)
	if v19 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L8:
	;
	goto L5
L9:
	;
	v23 = int32(1)
	v28 = v17 - v23
	if v28 != 0 {
		v15 = v15 + v23
		v16 = v16 + v23
		v17 = v28
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4)))
	v78 = int32(512) - v74
	if v78 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(524))), 0, 4))) = v71 - l0
	goto L11
L13:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v47 != int32(47) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	if v61 == int32(47) {
		goto L26
	} else {
		goto L27
	}
L15:
	;
	goto L14
L16:
	;
	v44 = v62
	v46 = v46 + int32(1)
	goto L13
L17:
	;
	if v47 != 0 {
		v62 = v44
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v62 = v46
	goto L16
L20:
	;
	v50 = int32(510)
	v53 = v44 - v33 + int32(1)
	if v50 <= v53 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v56 = v50
	goto L23
L22:
	;
	v56 = v53
	goto L23
L23:
	;
	v57 = F_strmake(m, l0, v33, v56)
	mBase = m.M
	if v57 == l0 {
		v71 = l0
		goto L12
	} else {
		goto L24
	}
L24:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57-int32(1))), 0, 1))))
	if v61 != 0 {
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v71 = v57
	goto L12
L26:
	;
	v71 = v57
	goto L12
L27:
	;
	goto L28
L28:
	;
	v67 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))) = uint16(v67)
	v71 = v57 + int32(1)
	goto L12
L29:
	;
	m.G0 = v8 + int32(528)
	return l0
L30:
	;
	goto L29
L31:
	;
	v82 = l0 + v74
	v83 = v33 + v53
	v84 = v78
	goto L32
L32:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v86)
	if v86 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L33:
	;
	goto L30
L34:
	;
	v90 = int32(1)
	v95 = v84 - v90
	if v95 != 0 {
		v82 = v82 + v90
		v83 = v83 + v90
		v84 = v95
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
}
func F_is_startline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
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
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v370 int32
	_ = v370
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	v8 = int32(0)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v30 = l0
	v37 = v29
	goto L2
L1:
	;
	return int32(0)
L2:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16075232, 1))))
	goto L6
L3:
	;
	return int32(1)
L4:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v142 == int32(141) {
		goto L31
	} else {
		goto L32
	}
L5:
	;
	goto L4
L6:
	;
	v49 = v30 + v44
	goto L9
L9:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	switch v51 - int32(119) {
	case 0, 28, 29, 30, 31, 32, 33:
		goto L11
	case 1:
		goto L12
	default:
		goto L5
	case 22, 27:
		goto L14
	case 37, 39, 41, 43, 45:
		goto L15
	case 50:
		goto L13
	}
L11:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16075232, 1))))
	v49 = v49 + v86
	goto L9
L12:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 6, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 5, 1))))
	v49 = v80 + (v49 + v81<<(uint(int32(8))%32))
	goto L9
L13:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 3, 1))))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2, 1))))
	v49 = v72 + (v49 + v73<<(uint(int32(8))%32)) + int32(4)
	goto L9
L14:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 3, 1))))
	if v58 != int32(151) {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16075232, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))))
	v49 = v54 + (v49 + v55)
	goto L9
L16:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))))
	v66 = v61 + (v49 + v62<<(uint(int32(8))%32))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v67 != int32(122) {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v49 = v66 + int32(3)
	goto L9
L31:
	;
	v146 = v49 + int32(3)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 3, 1))))
	switch v147 - int32(119) {
	case 0:
		goto L37
	case 1:
		goto L36
	default:
		v161 = v146
		v162 = v147
		goto L34
	}
L32:
	;
	v307 = v142
	v308 = v49
	goto L33
L33:
	;
	v315 = v307 & int32(255)
	v317 = v315 - int32(137)
	if base.Ui32(int32(8)) < base.Ui32(v317) {
		goto L71
	} else {
		goto L72
	}
L34:
	;
	v166 = (v162 + int32(109)) & int32(255)
	if base.B2i32(base.Ui32(v166) < base.Ui32(int32(19)))&(int32(base.Ui32(int32(262207))>>(uint(v166)%32))&int32(1)) != 0 {
		goto L1
	} else {
		goto L38
	}
L35:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v161 = v159
	v162 = v160
	goto L34
L36:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 9, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 1))))
	v159 = v153 + (v146 + v154<<(uint(int32(8))%32))
	goto L35
L37:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16075351, 0, 1))))
	v159 = v146 + v151
	goto L35
L38:
	;
	v175 = F_is_startline(m, v161, l1, l2, l3, l4, int32(1), l6)
	mBase = m.M
	if v175 == int32(0) {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v185 = v161
	goto L40
L40:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 2, 1))))
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1, 1))))
	v197 = v192 + (v185 + v193<<(uint(int32(8))%32))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	if v198 == int32(121) {
		v185 = v197
		goto L40
	} else {
		goto L42
	}
L41:
	;
	goto L45
L42:
	;
	goto L41
L43:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	v307 = v299
	v308 = v206
	goto L33
L44:
	;
	goto L43
L45:
	;
	v206 = v197 + int32(3)
	goto L48
L48:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	switch v208 - int32(119) {
	case 0, 28, 29, 30, 31, 32, 33:
		goto L50
	case 1:
		goto L51
	default:
		goto L44
	case 22, 27:
		goto L53
	case 37, 39, 41, 43, 45:
		goto L54
	case 50:
		goto L52
	}
L50:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 16075232, 1))))
	v206 = v206 + v243
	goto L48
L51:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 6, 1))))
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 5, 1))))
	v206 = v237 + (v206 + v238<<(uint(int32(8))%32))
	goto L48
L52:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 3, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 1))))
	v206 = v229 + (v206 + v230<<(uint(int32(8))%32)) + int32(4)
	goto L48
L53:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 3, 1))))
	if v215 != int32(151) {
		goto L44
	} else {
		goto L55
	}
L54:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 16075232, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1, 1))))
	v206 = v211 + (v206 + v212)
	goto L48
L55:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1, 1))))
	v223 = v218 + (v206 + v219<<(uint(int32(8))%32))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	if v224 != int32(122) {
		goto L44
	} else {
		goto L56
	}
L56:
	;
	v206 = v223 + int32(3)
	goto L48
L70:
	;
	v379 = int32(121)
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	v385 = v380 + (v30 + v381<<(uint(int32(8))%32))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))))
	if v386 == v379 {
		v30 = v385
		v37 = v379
		goto L2
	} else {
		goto L95
	}
L71:
	;
	if v307&int32(251) == int32(128) {
		goto L82
	} else {
		goto L83
	}
L72:
	;
	v321 = int32(1) << (uint(v317) % 32)
	if v321&int32(99) == int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	if v321&int32(396) == int32(0) {
		goto L71
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v343 = F_is_startline(m, v308, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v343 != 0 {
		goto L70
	} else {
		goto L81
	}
L76:
	;
	v330 = int32(1)
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 1))))
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 3, 1))))
	v336 = v332 | v333<<(uint(int32(8))%32)
	if base.Ui32(int32(32)) <= base.Ui32(v336) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v340 = v330
	goto L79
L78:
	;
	v340 = v330 << (uint(v336) % 32)
	goto L79
L79:
	;
	v342 = F_is_startline(m, v308, v340|l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v342 != 0 {
		goto L70
	} else {
		goto L80
	}
L80:
	;
	goto L1
L81:
	;
	goto L1
L82:
	;
	v350 = F_is_startline(m, v308, l1, l2, l3, l4, int32(1), l6)
	mBase = m.M
	if v350 != 0 {
		goto L70
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v352 = v315 - int32(85)
	if base.Ui32(int32(9)) < base.Ui32(v352) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L1
L86:
	;
	if v315 == int32(135) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	if int32(1)<<(uint(v352)%32)&int32(515) == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1, 1))))
	if base.B2i32(l6 == v8)|base.B2i32(l3|l5 != v8)|(base.B2i32(v361 != int32(12))|(base.B2i32(l1&l2 != v8)|base.B2i32(v8 < l4))) == int32(0) {
		goto L70
	} else {
		goto L89
	}
L89:
	;
	goto L1
L90:
	;
	v370 = F_is_startline(m, v308, l1, l2, l3, l4+int32(1), l5, l6)
	mBase = m.M
	if v370 != 0 {
		goto L70
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if base.Ui32((v307-int32(29))&int32(255)) < base.Ui32(int32(254)) {
		goto L1
	} else {
		goto L94
	}
L93:
	;
	goto L1
L94:
	;
	goto L70
L95:
	;
	goto L3
}
