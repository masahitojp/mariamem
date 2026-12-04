package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_ASN1_INTEGER(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v207 int32
	_ = v207
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235, v235__h uint64
	_, _ = v235, v235__h
	var v238 int32
	_ = v238
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v456 int32
	_ = v456
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v504 int32
	_ = v504
	var v505, v505__h uint64
	_, _ = v505, v505__h
	var v506, v506__h uint64
	_, _ = v506, v506__h
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v522 int32
	_ = v522
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v569 int32
	_ = v569
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v634 int32
	_ = v634
	v4 = int32(0)
	v12, v12__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v4
	if l1 == v4 {
		v634 = v4
		m.G0 = v15 + int32(16)
		return v634
	} else {
		if l2 < int32(3) {
			v634 = v4
			m.G0 = v15 + int32(16)
			return v634
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v25 == int32(0) {
				v634 = v4
				m.G0 = v15 + int32(16)
				return v634
			} else {
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
				if v28 != int32(2) {
					v634 = v4
					m.G0 = v15 + int32(16)
					return v634
				} else {
					v32 = v15 + int32(4)
					v33 = int32(0)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v33
					v44 = int32(-132)
					v46 = v41 + int32(1)
					if base.Ui32(l2) < base.Ui32(v46) {
						v207 = v44
						v225 = v207
					} else {
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v41)), 0, 1))))
						v50 = base.I32_extend8_s(v49)
						if int32(0) <= v50 {
							v185 = v49
							v188 = v46
							if base.Ui32(l2) < base.Ui32(v185+v188) {
								v207 = int32(-132)
								v225 = v207
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v188
								if v185 == int32(0) {
									v225 = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v185
									v207 = v185
									v225 = v207
								}
							}
						} else {
							v54 = v49 & int32(127)
							if v50 != int32(-128) {
								if v54 == int32(1) {
									v74 = v41 + int32(2)
									if base.Ui32(l2) < base.Ui32(v74) {
										v207 = v44
										v225 = v207
									} else {
										v76 = int32(128)
										v77 = v74
										v78 = int32(3)
										v79 = v49 & v78
										if base.Ui32(v78) <= base.Ui32(v54-int32(1)) {
											v86 = v49 & int32(124)
											v89 = v41 + v86 + int32(1)
											v94 = v86
											for {
												v103 = v94 - int32(4)
												if v103 != 0 {
													v94 = v103
													continue
												} else {
													break
												}
												break
											}
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v89-int32(4))), 0, 4)))
											v113 = int32(8)
											v117 = int32(base.Ui32((v107^base.I32_rotr(v107, int32(16)))&int32(-16711936))>>(uint(v113)%32)) ^ base.I32_rotr(v107, v113)
											if v79 == int32(0) {
												v157 = v117
											} else {
												v124 = v117
												v127 = v89
												v137 = v124
												v138 = v25 + v127
												v139 = v79
												for {
													v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
													v148 = v145 | v137<<(uint(int32(8))%32)
													v149 = int32(1)
													v152 = v139 - v149
													if v152 != 0 {
														v137 = v148
														v138 = v138 + v149
														v139 = v152
														continue
													} else {
														break
													}
													break
												}
												v157 = v148
											}
										} else {
											v124 = int32(0)
											v127 = v46
											v137 = v124
											v138 = v25 + v127
											v139 = v79
											for {
												v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
												v148 = v145 | v137<<(uint(int32(8))%32)
												v149 = int32(1)
												v152 = v139 - v149
												if v152 != 0 {
													v137 = v148
													v138 = v138 + v149
													v139 = v152
													continue
												} else {
													break
												}
												break
											}
											v157 = v148
										}
										v169 = v157
										v172 = v77
										v175 = v76
										v177 = int32(-140)
										if v169 < int32(0) {
											v207 = v177
											v225 = v207
										} else {
											if base.Ui32(v169) < base.Ui32(v175) {
												v207 = v177
												v225 = v207
											} else {
												v185 = v169
												v188 = v172
												if base.Ui32(l2) < base.Ui32(v185+v188) {
													v207 = int32(-132)
													v225 = v207
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v188
													if v185 == int32(0) {
														v225 = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v185
														v207 = v185
														v225 = v207
													}
												}
											}
										}
									}
								} else {
									if base.Ui32(int32(4)) < base.Ui32(v54) {
										v225 = int32(-140)
									} else {
										v68 = int32(1) << (uint(v54<<(uint(int32(3))%32)-int32(8)) % 32)
										v69 = v46 + v54
										if base.Ui32(l2) < base.Ui32(v69) {
											v207 = v44
											v225 = v207
										} else {
											if v54 != 0 {
												v76 = v68
												v77 = v69
												v78 = int32(3)
												v79 = v49 & v78
												if base.Ui32(v78) <= base.Ui32(v54-int32(1)) {
													v86 = v49 & int32(124)
													v89 = v41 + v86 + int32(1)
													v94 = v86
													for {
														v103 = v94 - int32(4)
														if v103 != 0 {
															v94 = v103
															continue
														} else {
															break
														}
														break
													}
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v89-int32(4))), 0, 4)))
													v113 = int32(8)
													v117 = int32(base.Ui32((v107^base.I32_rotr(v107, int32(16)))&int32(-16711936))>>(uint(v113)%32)) ^ base.I32_rotr(v107, v113)
													if v79 == int32(0) {
														v157 = v117
													} else {
														v124 = v117
														v127 = v89
														v137 = v124
														v138 = v25 + v127
														v139 = v79
														for {
															v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
															v148 = v145 | v137<<(uint(int32(8))%32)
															v149 = int32(1)
															v152 = v139 - v149
															if v152 != 0 {
																v137 = v148
																v138 = v138 + v149
																v139 = v152
																continue
															} else {
																break
															}
															break
														}
														v157 = v148
													}
												} else {
													v124 = int32(0)
													v127 = v46
													v137 = v124
													v138 = v25 + v127
													v139 = v79
													for {
														v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
														v148 = v145 | v137<<(uint(int32(8))%32)
														v149 = int32(1)
														v152 = v139 - v149
														if v152 != 0 {
															v137 = v148
															v138 = v138 + v149
															v139 = v152
															continue
														} else {
															break
														}
														break
													}
													v157 = v148
												}
												v169 = v157
												v172 = v77
												v175 = v76
											} else {
												v169 = int32(0)
												v172 = v46
												v175 = v68
											}
											v177 = int32(-140)
											if v169 < int32(0) {
												v207 = v177
												v225 = v207
											} else {
												if base.Ui32(v169) < base.Ui32(v175) {
													v207 = v177
													v225 = v207
												} else {
													v185 = v169
													v188 = v172
													if base.Ui32(l2) < base.Ui32(v185+v188) {
														v207 = int32(-132)
														v225 = v207
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v188
														if v185 == int32(0) {
															v225 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v185
															v207 = v185
															v225 = v207
														}
													}
												}
											}
										}
									}
								}
							} else {
								v68 = v33
								v69 = v46 + v54
								if base.Ui32(l2) < base.Ui32(v69) {
									v207 = v44
									v225 = v207
								} else {
									if v54 != 0 {
										v76 = v68
										v77 = v69
										v78 = int32(3)
										v79 = v49 & v78
										if base.Ui32(v78) <= base.Ui32(v54-int32(1)) {
											v86 = v49 & int32(124)
											v89 = v41 + v86 + int32(1)
											v94 = v86
											for {
												v103 = v94 - int32(4)
												if v103 != 0 {
													v94 = v103
													continue
												} else {
													break
												}
												break
											}
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v89-int32(4))), 0, 4)))
											v113 = int32(8)
											v117 = int32(base.Ui32((v107^base.I32_rotr(v107, int32(16)))&int32(-16711936))>>(uint(v113)%32)) ^ base.I32_rotr(v107, v113)
											if v79 == int32(0) {
												v157 = v117
											} else {
												v124 = v117
												v127 = v89
												v137 = v124
												v138 = v25 + v127
												v139 = v79
												for {
													v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
													v148 = v145 | v137<<(uint(int32(8))%32)
													v149 = int32(1)
													v152 = v139 - v149
													if v152 != 0 {
														v137 = v148
														v138 = v138 + v149
														v139 = v152
														continue
													} else {
														break
													}
													break
												}
												v157 = v148
											}
										} else {
											v124 = int32(0)
											v127 = v46
											v137 = v124
											v138 = v25 + v127
											v139 = v79
											for {
												v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
												v148 = v145 | v137<<(uint(int32(8))%32)
												v149 = int32(1)
												v152 = v139 - v149
												if v152 != 0 {
													v137 = v148
													v138 = v138 + v149
													v139 = v152
													continue
												} else {
													break
												}
												break
											}
											v157 = v148
										}
										v169 = v157
										v172 = v77
										v175 = v76
									} else {
										v169 = int32(0)
										v172 = v46
										v175 = v68
									}
									v177 = int32(-140)
									if v169 < int32(0) {
										v207 = v177
										v225 = v207
									} else {
										if base.Ui32(v169) < base.Ui32(v175) {
											v207 = v177
											v225 = v207
										} else {
											v185 = v169
											v188 = v172
											if base.Ui32(l2) < base.Ui32(v185+v188) {
												v207 = int32(-132)
												v225 = v207
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v188
												if v185 == int32(0) {
													v225 = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v185
													v207 = v185
													v225 = v207
												}
											}
										}
									}
								}
							}
						}
					}
					if v225 <= int32(0) {
						v634 = v4
						m.G0 = v15 + int32(16)
						return v634
					} else {
						v229 = F_wolfSSL_Malloc(m, int32(44))
						mBase = m.M
						v232 = m.ExcPending
						if v232 != 0 {
							return int32(0)
						} else {
							if v229 == int32(0) {
								v634 = v4
								m.G0 = v15 + int32(16)
								return v634
							} else {
								v235, v235__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v229, int32(16), v235, v235__h)
								v238 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 4))) = v238
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 32, 8))) = int64(0)
								base.Simd_p_v128_store(m, v229, v238, v12, v12__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 28, 4))) = int32(20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4))) = v229
								v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
								v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
								v249 = v247 + v248
								if int32(21) <= v249 {
									v252 = F_wolfSSL_Malloc(m, v249)
									mBase = m.M
									v253 = m.ExcPending
									if v253 != 0 {
										return int32(0)
									} else {
										if v252 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 4))) = int32(0)
											v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 32, 1))))
											if v616&int32(1) == int32(0) {
												F_wolfSSL_Free(m, v229)
												mBase = m.M
												v628 = m.ExcPending
												if v628 != 0 {
													return int32(0)
												} else {
													v634 = int32(0)
													m.G0 = v15 + int32(16)
													return v634
												}
											} else {
												v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
												if v621 == int32(0) {
													F_wolfSSL_Free(m, v229)
													mBase = m.M
													v628 = m.ExcPending
													if v628 != 0 {
														return int32(0)
													} else {
														v634 = int32(0)
														m.G0 = v15 + int32(16)
														return v634
													}
												} else {
													F_wolfSSL_Free(m, v621)
													mBase = m.M
													v625 = m.ExcPending
													if v625 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v229)
														mBase = m.M
														v628 = m.ExcPending
														if v628 != 0 {
															return int32(0)
														} else {
															v634 = int32(0)
															m.G0 = v15 + int32(16)
															return v634
														}
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 28, 4))) = v249
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4))) = v252
											v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 32, 1))))
											v260 = v258 | int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 32, 1))) = uint8(v260)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 8))) = int64(8589934592)
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
											v267 = v265 + v266
											if v267 != 0 {
												v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
												v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												base.MemoryCopy(m, v268, v269, v267)
											} else {
											}
											v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
											v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
											v273 = v271 + v272
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 4))) = v273
											v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
											v276 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v276
											v279 = v15 + int32(12)
											v281 = v15 + int32(8)
											v282 = int32(0)
											v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v282
											v293 = int32(-132)
											v295 = v290 + v276
											if base.Ui32(v273) < base.Ui32(v295) {
												v456 = v293
												v474 = v456
											} else {
												v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v290)), 0, 1))))
												v299 = base.I32_extend8_s(v298)
												if int32(0) <= v299 {
													v434 = v298
													v437 = v295
													if base.Ui32(v273) < base.Ui32(v434+v437) {
														v456 = int32(-132)
														v474 = v456
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
														if v434 == int32(0) {
															v474 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
															v456 = v434
															v474 = v456
														}
													}
												} else {
													v303 = v298 & int32(127)
													if v299 != int32(-128) {
														if v303 == int32(1) {
															v323 = v290 + int32(2)
															if base.Ui32(v273) < base.Ui32(v323) {
																v456 = v293
																v474 = v456
															} else {
																v325 = int32(128)
																v326 = v323
																v327 = int32(3)
																v328 = v298 & v327
																if base.Ui32(v327) <= base.Ui32(v303-int32(1)) {
																	v335 = v298 & int32(124)
																	v338 = v290 + v335 + int32(1)
																	v343 = v335
																	for {
																		v352 = v343 - int32(4)
																		if v352 != 0 {
																			v343 = v352
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v338-int32(4))), 0, 4)))
																	v362 = int32(8)
																	v366 = int32(base.Ui32((v356^base.I32_rotr(v356, int32(16)))&int32(-16711936))>>(uint(v362)%32)) ^ base.I32_rotr(v356, v362)
																	if v328 == int32(0) {
																		v406 = v366
																	} else {
																		v373 = v366
																		v376 = v338
																		v386 = v373
																		v387 = v275 + v376
																		v388 = v328
																		for {
																			v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																			v397 = v394 | v386<<(uint(int32(8))%32)
																			v398 = int32(1)
																			v401 = v388 - v398
																			if v401 != 0 {
																				v386 = v397
																				v387 = v387 + v398
																				v388 = v401
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v406 = v397
																	}
																} else {
																	v373 = int32(0)
																	v376 = v295
																	v386 = v373
																	v387 = v275 + v376
																	v388 = v328
																	for {
																		v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																		v397 = v394 | v386<<(uint(int32(8))%32)
																		v398 = int32(1)
																		v401 = v388 - v398
																		if v401 != 0 {
																			v386 = v397
																			v387 = v387 + v398
																			v388 = v401
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v406 = v397
																}
																v418 = v406
																v421 = v326
																v424 = v325
																v426 = int32(-140)
																if v418 < int32(0) {
																	v456 = v426
																	v474 = v456
																} else {
																	if base.Ui32(v418) < base.Ui32(v424) {
																		v456 = v426
																		v474 = v456
																	} else {
																		v434 = v418
																		v437 = v421
																		if base.Ui32(v273) < base.Ui32(v434+v437) {
																			v456 = int32(-132)
																			v474 = v456
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
																			if v434 == int32(0) {
																				v474 = int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
																				v456 = v434
																				v474 = v456
																			}
																		}
																	}
																}
															}
														} else {
															if base.Ui32(int32(4)) < base.Ui32(v303) {
																v474 = int32(-140)
															} else {
																v317 = int32(1) << (uint(v303<<(uint(int32(3))%32)-int32(8)) % 32)
																v318 = v295 + v303
																if base.Ui32(v273) < base.Ui32(v318) {
																	v456 = v293
																	v474 = v456
																} else {
																	if v303 != 0 {
																		v325 = v317
																		v326 = v318
																		v327 = int32(3)
																		v328 = v298 & v327
																		if base.Ui32(v327) <= base.Ui32(v303-int32(1)) {
																			v335 = v298 & int32(124)
																			v338 = v290 + v335 + int32(1)
																			v343 = v335
																			for {
																				v352 = v343 - int32(4)
																				if v352 != 0 {
																					v343 = v352
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v338-int32(4))), 0, 4)))
																			v362 = int32(8)
																			v366 = int32(base.Ui32((v356^base.I32_rotr(v356, int32(16)))&int32(-16711936))>>(uint(v362)%32)) ^ base.I32_rotr(v356, v362)
																			if v328 == int32(0) {
																				v406 = v366
																			} else {
																				v373 = v366
																				v376 = v338
																				v386 = v373
																				v387 = v275 + v376
																				v388 = v328
																				for {
																					v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																					v397 = v394 | v386<<(uint(int32(8))%32)
																					v398 = int32(1)
																					v401 = v388 - v398
																					if v401 != 0 {
																						v386 = v397
																						v387 = v387 + v398
																						v388 = v401
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v406 = v397
																			}
																		} else {
																			v373 = int32(0)
																			v376 = v295
																			v386 = v373
																			v387 = v275 + v376
																			v388 = v328
																			for {
																				v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																				v397 = v394 | v386<<(uint(int32(8))%32)
																				v398 = int32(1)
																				v401 = v388 - v398
																				if v401 != 0 {
																					v386 = v397
																					v387 = v387 + v398
																					v388 = v401
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v406 = v397
																		}
																		v418 = v406
																		v421 = v326
																		v424 = v325
																	} else {
																		v418 = int32(0)
																		v421 = v295
																		v424 = v317
																	}
																	v426 = int32(-140)
																	if v418 < int32(0) {
																		v456 = v426
																		v474 = v456
																	} else {
																		if base.Ui32(v418) < base.Ui32(v424) {
																			v456 = v426
																			v474 = v456
																		} else {
																			v434 = v418
																			v437 = v421
																			if base.Ui32(v273) < base.Ui32(v434+v437) {
																				v456 = int32(-132)
																				v474 = v456
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
																				if v434 == int32(0) {
																					v474 = int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
																					v456 = v434
																					v474 = v456
																				}
																			}
																		}
																	}
																}
															}
														}
													} else {
														v317 = v282
														v318 = v295 + v303
														if base.Ui32(v273) < base.Ui32(v318) {
															v456 = v293
															v474 = v456
														} else {
															if v303 != 0 {
																v325 = v317
																v326 = v318
																v327 = int32(3)
																v328 = v298 & v327
																if base.Ui32(v327) <= base.Ui32(v303-int32(1)) {
																	v335 = v298 & int32(124)
																	v338 = v290 + v335 + int32(1)
																	v343 = v335
																	for {
																		v352 = v343 - int32(4)
																		if v352 != 0 {
																			v343 = v352
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v338-int32(4))), 0, 4)))
																	v362 = int32(8)
																	v366 = int32(base.Ui32((v356^base.I32_rotr(v356, int32(16)))&int32(-16711936))>>(uint(v362)%32)) ^ base.I32_rotr(v356, v362)
																	if v328 == int32(0) {
																		v406 = v366
																	} else {
																		v373 = v366
																		v376 = v338
																		v386 = v373
																		v387 = v275 + v376
																		v388 = v328
																		for {
																			v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																			v397 = v394 | v386<<(uint(int32(8))%32)
																			v398 = int32(1)
																			v401 = v388 - v398
																			if v401 != 0 {
																				v386 = v397
																				v387 = v387 + v398
																				v388 = v401
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v406 = v397
																	}
																} else {
																	v373 = int32(0)
																	v376 = v295
																	v386 = v373
																	v387 = v275 + v376
																	v388 = v328
																	for {
																		v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																		v397 = v394 | v386<<(uint(int32(8))%32)
																		v398 = int32(1)
																		v401 = v388 - v398
																		if v401 != 0 {
																			v386 = v397
																			v387 = v387 + v398
																			v388 = v401
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v406 = v397
																}
																v418 = v406
																v421 = v326
																v424 = v325
															} else {
																v418 = int32(0)
																v421 = v295
																v424 = v317
															}
															v426 = int32(-140)
															if v418 < int32(0) {
																v456 = v426
																v474 = v456
															} else {
																if base.Ui32(v418) < base.Ui32(v424) {
																	v456 = v426
																	v474 = v456
																} else {
																	v434 = v418
																	v437 = v421
																	if base.Ui32(v273) < base.Ui32(v434+v437) {
																		v456 = int32(-132)
																		v474 = v456
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
																		if v434 == int32(0) {
																			v474 = int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
																			v456 = v434
																			v474 = v456
																		}
																	}
																}
															}
														}
													}
												}
											}
											if v474 < int32(0) {
												v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 32, 1))))
												if v616&int32(1) == int32(0) {
													F_wolfSSL_Free(m, v229)
													mBase = m.M
													v628 = m.ExcPending
													if v628 != 0 {
														return int32(0)
													} else {
														v634 = int32(0)
														m.G0 = v15 + int32(16)
														return v634
													}
												} else {
													v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
													if v621 == int32(0) {
														F_wolfSSL_Free(m, v229)
														mBase = m.M
														v628 = m.ExcPending
														if v628 != 0 {
															return int32(0)
														} else {
															v634 = int32(0)
															m.G0 = v15 + int32(16)
															return v634
														}
													} else {
														F_wolfSSL_Free(m, v621)
														mBase = m.M
														v625 = m.ExcPending
														if v625 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v229)
															mBase = m.M
															v628 = m.ExcPending
															if v628 != 0 {
																return int32(0)
															} else {
																v634 = int32(0)
																m.G0 = v15 + int32(16)
																return v634
															}
														}
													}
												}
											} else {
												v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
												v478 = v275 + v477
												v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))))
												v481 = v479 & int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 20, 1))) = uint8(v481)
												if v481 == int32(0) {
												} else {
													v485 = v273 - v477
													if v485 <= int32(0) {
													} else {
														if base.Ui32(int32(16)) <= base.Ui32(v485) {
															v491 = v485 & int32(2147483632)
															v494 = v491
															v496 = v478
															for {
																v504 = int32(0)
																v505, v505__h, v506, v506__h = base.Simd_p_fx207(m, v496, v504)
																v509 = int32(16)
																v512 = v494 - v509
																if v512 != 0 {
																	v494 = v512
																	v496 = v496 + v509
																	continue
																} else {
																	break
																}
																break
															}
															if v491 == v485 {
															} else {
																v522 = v491
																v532 = v273 - v522 - v477
																v534 = v275 + (v522 + v477)
																for {
																	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
																	v544 = v542 ^ int32(-1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))) = uint8(v544)
																	v546 = int32(1)
																	v549 = v532 - v546
																	if v549 != 0 {
																		v532 = v549
																		v534 = v534 + v546
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v522 = v4
															v532 = v273 - v522 - v477
															v534 = v275 + (v522 + v477)
															for {
																v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
																v544 = v542 ^ int32(-1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))) = uint8(v544)
																v546 = int32(1)
																v549 = v532 - v546
																if v549 != 0 {
																	v532 = v549
																	v534 = v534 + v546
																	continue
																} else {
																	break
																}
																break
															}
														}
													}
													v569 = v273 + v275 - int32(1)
													for {
														v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))))
														v578 = int32(1)
														v579 = v577 + v578
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))) = uint8(v579)
														if v579&int32(255) != v579 {
															v569 = v569 - v578
															continue
														} else {
															break
														}
														break
													}
													v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 20, 1))))
													if v586 == int32(0) {
													} else {
														v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 4))) = v589 | int32(258)
													}
												}
												if l0 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v229
												} else {
												}
												v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v606 + v607
												v634 = v229
												m.G0 = v15 + int32(16)
												return v634
											}
										}
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 8))) = int64(8589934592)
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
									v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
									v267 = v265 + v266
									if v267 != 0 {
										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
										v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										base.MemoryCopy(m, v268, v269, v267)
									} else {
									}
									v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
									v273 = v271 + v272
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 4))) = v273
									v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
									v276 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v276
									v279 = v15 + int32(12)
									v281 = v15 + int32(8)
									v282 = int32(0)
									v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v282
									v293 = int32(-132)
									v295 = v290 + v276
									if base.Ui32(v273) < base.Ui32(v295) {
										v456 = v293
										v474 = v456
									} else {
										v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v290)), 0, 1))))
										v299 = base.I32_extend8_s(v298)
										if int32(0) <= v299 {
											v434 = v298
											v437 = v295
											if base.Ui32(v273) < base.Ui32(v434+v437) {
												v456 = int32(-132)
												v474 = v456
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
												if v434 == int32(0) {
													v474 = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
													v456 = v434
													v474 = v456
												}
											}
										} else {
											v303 = v298 & int32(127)
											if v299 != int32(-128) {
												if v303 == int32(1) {
													v323 = v290 + int32(2)
													if base.Ui32(v273) < base.Ui32(v323) {
														v456 = v293
														v474 = v456
													} else {
														v325 = int32(128)
														v326 = v323
														v327 = int32(3)
														v328 = v298 & v327
														if base.Ui32(v327) <= base.Ui32(v303-int32(1)) {
															v335 = v298 & int32(124)
															v338 = v290 + v335 + int32(1)
															v343 = v335
															for {
																v352 = v343 - int32(4)
																if v352 != 0 {
																	v343 = v352
																	continue
																} else {
																	break
																}
																break
															}
															v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v338-int32(4))), 0, 4)))
															v362 = int32(8)
															v366 = int32(base.Ui32((v356^base.I32_rotr(v356, int32(16)))&int32(-16711936))>>(uint(v362)%32)) ^ base.I32_rotr(v356, v362)
															if v328 == int32(0) {
																v406 = v366
															} else {
																v373 = v366
																v376 = v338
																v386 = v373
																v387 = v275 + v376
																v388 = v328
																for {
																	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																	v397 = v394 | v386<<(uint(int32(8))%32)
																	v398 = int32(1)
																	v401 = v388 - v398
																	if v401 != 0 {
																		v386 = v397
																		v387 = v387 + v398
																		v388 = v401
																		continue
																	} else {
																		break
																	}
																	break
																}
																v406 = v397
															}
														} else {
															v373 = int32(0)
															v376 = v295
															v386 = v373
															v387 = v275 + v376
															v388 = v328
															for {
																v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																v397 = v394 | v386<<(uint(int32(8))%32)
																v398 = int32(1)
																v401 = v388 - v398
																if v401 != 0 {
																	v386 = v397
																	v387 = v387 + v398
																	v388 = v401
																	continue
																} else {
																	break
																}
																break
															}
															v406 = v397
														}
														v418 = v406
														v421 = v326
														v424 = v325
														v426 = int32(-140)
														if v418 < int32(0) {
															v456 = v426
															v474 = v456
														} else {
															if base.Ui32(v418) < base.Ui32(v424) {
																v456 = v426
																v474 = v456
															} else {
																v434 = v418
																v437 = v421
																if base.Ui32(v273) < base.Ui32(v434+v437) {
																	v456 = int32(-132)
																	v474 = v456
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
																	if v434 == int32(0) {
																		v474 = int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
																		v456 = v434
																		v474 = v456
																	}
																}
															}
														}
													}
												} else {
													if base.Ui32(int32(4)) < base.Ui32(v303) {
														v474 = int32(-140)
													} else {
														v317 = int32(1) << (uint(v303<<(uint(int32(3))%32)-int32(8)) % 32)
														v318 = v295 + v303
														if base.Ui32(v273) < base.Ui32(v318) {
															v456 = v293
															v474 = v456
														} else {
															if v303 != 0 {
																v325 = v317
																v326 = v318
																v327 = int32(3)
																v328 = v298 & v327
																if base.Ui32(v327) <= base.Ui32(v303-int32(1)) {
																	v335 = v298 & int32(124)
																	v338 = v290 + v335 + int32(1)
																	v343 = v335
																	for {
																		v352 = v343 - int32(4)
																		if v352 != 0 {
																			v343 = v352
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v338-int32(4))), 0, 4)))
																	v362 = int32(8)
																	v366 = int32(base.Ui32((v356^base.I32_rotr(v356, int32(16)))&int32(-16711936))>>(uint(v362)%32)) ^ base.I32_rotr(v356, v362)
																	if v328 == int32(0) {
																		v406 = v366
																	} else {
																		v373 = v366
																		v376 = v338
																		v386 = v373
																		v387 = v275 + v376
																		v388 = v328
																		for {
																			v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																			v397 = v394 | v386<<(uint(int32(8))%32)
																			v398 = int32(1)
																			v401 = v388 - v398
																			if v401 != 0 {
																				v386 = v397
																				v387 = v387 + v398
																				v388 = v401
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v406 = v397
																	}
																} else {
																	v373 = int32(0)
																	v376 = v295
																	v386 = v373
																	v387 = v275 + v376
																	v388 = v328
																	for {
																		v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																		v397 = v394 | v386<<(uint(int32(8))%32)
																		v398 = int32(1)
																		v401 = v388 - v398
																		if v401 != 0 {
																			v386 = v397
																			v387 = v387 + v398
																			v388 = v401
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v406 = v397
																}
																v418 = v406
																v421 = v326
																v424 = v325
															} else {
																v418 = int32(0)
																v421 = v295
																v424 = v317
															}
															v426 = int32(-140)
															if v418 < int32(0) {
																v456 = v426
																v474 = v456
															} else {
																if base.Ui32(v418) < base.Ui32(v424) {
																	v456 = v426
																	v474 = v456
																} else {
																	v434 = v418
																	v437 = v421
																	if base.Ui32(v273) < base.Ui32(v434+v437) {
																		v456 = int32(-132)
																		v474 = v456
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
																		if v434 == int32(0) {
																			v474 = int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
																			v456 = v434
																			v474 = v456
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v317 = v282
												v318 = v295 + v303
												if base.Ui32(v273) < base.Ui32(v318) {
													v456 = v293
													v474 = v456
												} else {
													if v303 != 0 {
														v325 = v317
														v326 = v318
														v327 = int32(3)
														v328 = v298 & v327
														if base.Ui32(v327) <= base.Ui32(v303-int32(1)) {
															v335 = v298 & int32(124)
															v338 = v290 + v335 + int32(1)
															v343 = v335
															for {
																v352 = v343 - int32(4)
																if v352 != 0 {
																	v343 = v352
																	continue
																} else {
																	break
																}
																break
															}
															v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v338-int32(4))), 0, 4)))
															v362 = int32(8)
															v366 = int32(base.Ui32((v356^base.I32_rotr(v356, int32(16)))&int32(-16711936))>>(uint(v362)%32)) ^ base.I32_rotr(v356, v362)
															if v328 == int32(0) {
																v406 = v366
															} else {
																v373 = v366
																v376 = v338
																v386 = v373
																v387 = v275 + v376
																v388 = v328
																for {
																	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																	v397 = v394 | v386<<(uint(int32(8))%32)
																	v398 = int32(1)
																	v401 = v388 - v398
																	if v401 != 0 {
																		v386 = v397
																		v387 = v387 + v398
																		v388 = v401
																		continue
																	} else {
																		break
																	}
																	break
																}
																v406 = v397
															}
														} else {
															v373 = int32(0)
															v376 = v295
															v386 = v373
															v387 = v275 + v376
															v388 = v328
															for {
																v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))))
																v397 = v394 | v386<<(uint(int32(8))%32)
																v398 = int32(1)
																v401 = v388 - v398
																if v401 != 0 {
																	v386 = v397
																	v387 = v387 + v398
																	v388 = v401
																	continue
																} else {
																	break
																}
																break
															}
															v406 = v397
														}
														v418 = v406
														v421 = v326
														v424 = v325
													} else {
														v418 = int32(0)
														v421 = v295
														v424 = v317
													}
													v426 = int32(-140)
													if v418 < int32(0) {
														v456 = v426
														v474 = v456
													} else {
														if base.Ui32(v418) < base.Ui32(v424) {
															v456 = v426
															v474 = v456
														} else {
															v434 = v418
															v437 = v421
															if base.Ui32(v273) < base.Ui32(v434+v437) {
																v456 = int32(-132)
																v474 = v456
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v437
																if v434 == int32(0) {
																	v474 = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v434
																	v456 = v434
																	v474 = v456
																}
															}
														}
													}
												}
											}
										}
									}
									if v474 < int32(0) {
										v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 32, 1))))
										if v616&int32(1) == int32(0) {
											F_wolfSSL_Free(m, v229)
											mBase = m.M
											v628 = m.ExcPending
											if v628 != 0 {
												return int32(0)
											} else {
												v634 = int32(0)
												m.G0 = v15 + int32(16)
												return v634
											}
										} else {
											v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
											if v621 == int32(0) {
												F_wolfSSL_Free(m, v229)
												mBase = m.M
												v628 = m.ExcPending
												if v628 != 0 {
													return int32(0)
												} else {
													v634 = int32(0)
													m.G0 = v15 + int32(16)
													return v634
												}
											} else {
												F_wolfSSL_Free(m, v621)
												mBase = m.M
												v625 = m.ExcPending
												if v625 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v229)
													mBase = m.M
													v628 = m.ExcPending
													if v628 != 0 {
														return int32(0)
													} else {
														v634 = int32(0)
														m.G0 = v15 + int32(16)
														return v634
													}
												}
											}
										}
									} else {
										v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
										v478 = v275 + v477
										v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))))
										v481 = v479 & int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 20, 1))) = uint8(v481)
										if v481 == int32(0) {
										} else {
											v485 = v273 - v477
											if v485 <= int32(0) {
											} else {
												if base.Ui32(int32(16)) <= base.Ui32(v485) {
													v491 = v485 & int32(2147483632)
													v494 = v491
													v496 = v478
													for {
														v504 = int32(0)
														v505, v505__h, v506, v506__h = base.Simd_p_fx207(m, v496, v504)
														v509 = int32(16)
														v512 = v494 - v509
														if v512 != 0 {
															v494 = v512
															v496 = v496 + v509
															continue
														} else {
															break
														}
														break
													}
													if v491 == v485 {
													} else {
														v522 = v491
														v532 = v273 - v522 - v477
														v534 = v275 + (v522 + v477)
														for {
															v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
															v544 = v542 ^ int32(-1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))) = uint8(v544)
															v546 = int32(1)
															v549 = v532 - v546
															if v549 != 0 {
																v532 = v549
																v534 = v534 + v546
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													v522 = v4
													v532 = v273 - v522 - v477
													v534 = v275 + (v522 + v477)
													for {
														v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
														v544 = v542 ^ int32(-1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))) = uint8(v544)
														v546 = int32(1)
														v549 = v532 - v546
														if v549 != 0 {
															v532 = v549
															v534 = v534 + v546
															continue
														} else {
															break
														}
														break
													}
												}
											}
											v569 = v273 + v275 - int32(1)
											for {
												v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))))
												v578 = int32(1)
												v579 = v577 + v578
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))) = uint8(v579)
												if v579&int32(255) != v579 {
													v569 = v569 - v578
													continue
												} else {
													break
												}
												break
											}
											v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 20, 1))))
											if v586 == int32(0) {
											} else {
												v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 4))) = v589 | int32(258)
											}
										}
										if l0 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v229
										} else {
										}
										v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 36, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v606 + v607
										v634 = v229
										m.G0 = v15 + int32(16)
										return v634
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
func F_wolfSSL_d2i_ECPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	if l1 == v4 {
		v139 = v4
		m.G0 = v9 + int32(16)
		return v139
	} else {
		if l2 <= int32(0) {
			v139 = v4
			m.G0 = v9 + int32(16)
			return v139
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v17 == int32(0) {
				v139 = v4
				m.G0 = v9 + int32(16)
				return v139
			} else {
				v22 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v22 == int32(0) {
						v139 = v4
						m.G0 = v9 + int32(16)
						return v139
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v30 = v9 + int32(12)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
						v32 = int32(0)
						v35 = m.G0
						v37 = v35 - int32(256)
						m.G0 = v37
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 15, 1))) = uint8(v32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v32
						v58 = F_ToTraditionalInline_ex2(m, v28, v30, l2, v37+int32(8), v37+int32(4))
						mBase = m.M
						if v32 <= v58 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
							v62 = int32(0)
							v64 = F_wc_ecc_get_oid(m, v61, v62, v62)
							mBase = m.M
							v65 = v64
						} else {
							v65 = v32
						}
						if base.B2i32(v28 != v32)&base.B2i32(v30 != v32)&base.B2i32(v31 != v32)&base.B2i32(l2 != v32) == int32(0) {
							v116 = int32(-173)
						} else {
							v70 = v37 + int32(16)
							base.MemoryFill(m, v70, int32(0), int32(224))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 144, 4))) = int32(3)
							v76 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 1))) = uint8(v76)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 52, 4))) = v37 + int32(15)
							v86 = F_GetASN_Items(m, int32(15942176), v70, int32(8), v76, v28, v30, l2)
							mBase = m.M
							v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 15, 1))))
							if v88 != v76 {
								v91 = int32(-140)
							} else {
								v91 = v86
							}
							if v86 != 0 {
								v92 = v86
							} else {
								v92 = v91
							}
							if v92 != 0 {
								if v92 != 0 {
									v116 = v92
								} else {
									v110 = v65
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 220, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 224, 4)))
									v115 = F_wc_ecc_import_private_key_ex(m, v111, v112, v113, v114, v31, v110)
									mBase = m.M
									v116 = v115
								}
							} else {
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 125, 1))))
								if v93 == int32(0) {
									if v92 != 0 {
										v116 = v92
									} else {
										v110 = v65
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4)))
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4)))
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 220, 4)))
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 224, 4)))
										v115 = F_wc_ecc_import_private_key_ex(m, v111, v112, v113, v114, v31, v110)
										mBase = m.M
										v116 = v115
									}
								} else {
									v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 153, 1))))
									if v96 == int32(0) {
										v116 = int32(-140)
									} else {
										v100 = int32(-172)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
										v102 = int32(0)
										v105 = F_wc_ecc_get_oid(m, v101, v102, v37+int32(252))
										mBase = m.M
										if v105 < v102 {
											v116 = v100
										} else {
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 252, 4)))
											if v108 != 0 {
												v110 = v105
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4)))
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4)))
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 220, 4)))
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 224, 4)))
												v115 = F_wc_ecc_import_private_key_ex(m, v111, v112, v113, v114, v31, v110)
												mBase = m.M
												v116 = v115
											} else {
												v116 = v100
											}
										}
									}
								}
							}
						}
						m.G0 = v37 + int32(256)
						if v116 != 0 {
							F_wolfSSL_EC_KEY_free(m, v22)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								v139 = v4
								m.G0 = v9 + int32(16)
								return v139
							}
						} else {
							v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 1))))
							v123 = v121 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 1))) = uint8(v123)
							v125 = F_SetECKeyExternal(m, v22)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								return int32(0)
							} else {
								if v125 != int32(1) {
									F_wolfSSL_EC_KEY_free(m, v22)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										v139 = v4
										m.G0 = v9 + int32(16)
										return v139
									}
								} else {
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v129 + v130
									if l0 == int32(0) {
										v139 = v22
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
										v139 = v22
									}
									m.G0 = v9 + int32(16)
									return v139
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_d2i_EC_PUBKEY_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v3
	if l0 == v3 {
		v63 = v3
		m.G0 = v8 + int32(16)
		return v63
	} else {
		v24 = F_wolfssl_read_bio(m, l0, v8+int32(12), v8+int32(8), v8+int32(4))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 != 0 {
				v43 = v3
				v44 = v3
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				if v45 == int32(0) {
					if v44 == int32(0) {
						F_wolfSSL_EC_KEY_free(m, v43)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							v63 = int32(0)
							m.G0 = v8 + int32(16)
							return v63
						}
					} else {
						if l1 == int32(0) {
							v63 = v43
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
							v63 = v43
						}
						m.G0 = v8 + int32(16)
						return v63
					}
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					if v48 == int32(0) {
						if v44 == int32(0) {
							F_wolfSSL_EC_KEY_free(m, v43)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v63 = int32(0)
								m.G0 = v8 + int32(16)
								return v63
							}
						} else {
							if l1 == int32(0) {
								v63 = v43
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
								v63 = v43
							}
							m.G0 = v8 + int32(16)
							return v63
						}
					} else {
						F_wolfSSL_Free(m, v48)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							if v44 == int32(0) {
								F_wolfSSL_EC_KEY_free(m, v43)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									v63 = int32(0)
									m.G0 = v8 + int32(16)
									return v63
								}
							} else {
								if l1 == int32(0) {
									v63 = v43
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
									v63 = v43
								}
								m.G0 = v8 + int32(16)
								return v63
							}
						}
					}
				}
			} else {
				v30 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 == int32(0) {
						v43 = v3
						v44 = v3
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						if v45 == int32(0) {
							if v44 == int32(0) {
								F_wolfSSL_EC_KEY_free(m, v43)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									v63 = int32(0)
									m.G0 = v8 + int32(16)
									return v63
								}
							} else {
								if l1 == int32(0) {
									v63 = v43
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
									v63 = v43
								}
								m.G0 = v8 + int32(16)
								return v63
							}
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							if v48 == int32(0) {
								if v44 == int32(0) {
									F_wolfSSL_EC_KEY_free(m, v43)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v63 = int32(0)
										m.G0 = v8 + int32(16)
										return v63
									}
								} else {
									if l1 == int32(0) {
										v63 = v43
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
										v63 = v43
									}
									m.G0 = v8 + int32(16)
									return v63
								}
							} else {
								F_wolfSSL_Free(m, v48)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									if v44 == int32(0) {
										F_wolfSSL_EC_KEY_free(m, v43)
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return int32(0)
										} else {
											v63 = int32(0)
											m.G0 = v8 + int32(16)
											return v63
										}
									} else {
										if l1 == int32(0) {
											v63 = v43
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
											v63 = v43
										}
										m.G0 = v8 + int32(16)
										return v63
									}
								}
							}
						}
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						v37 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v30, v34, v35, int32(2))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 == int32(1) {
								v43 = v30
								v44 = int32(1)
							} else {
								v43 = v30
								v44 = v3
							}
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
							if v45 == int32(0) {
								if v44 == int32(0) {
									F_wolfSSL_EC_KEY_free(m, v43)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v63 = int32(0)
										m.G0 = v8 + int32(16)
										return v63
									}
								} else {
									if l1 == int32(0) {
										v63 = v43
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
										v63 = v43
									}
									m.G0 = v8 + int32(16)
									return v63
								}
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								if v48 == int32(0) {
									if v44 == int32(0) {
										F_wolfSSL_EC_KEY_free(m, v43)
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return int32(0)
										} else {
											v63 = int32(0)
											m.G0 = v8 + int32(16)
											return v63
										}
									} else {
										if l1 == int32(0) {
											v63 = v43
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
											v63 = v43
										}
										m.G0 = v8 + int32(16)
										return v63
									}
								} else {
									F_wolfSSL_Free(m, v48)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										if v44 == int32(0) {
											F_wolfSSL_EC_KEY_free(m, v43)
											mBase = m.M
											v57 = m.ExcPending
											if v57 != 0 {
												return int32(0)
											} else {
												v63 = int32(0)
												m.G0 = v8 + int32(16)
												return v63
											}
										} else {
											if l1 == int32(0) {
												v63 = v43
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
												v63 = v43
											}
											m.G0 = v8 + int32(16)
											return v63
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
func F_wolfSSL_d2i_PKCS8_PKEY_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v3
	if l0 == v3 {
		v65 = v3
		m.G0 = v7 + int32(16)
		return v65
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v14 == int32(0) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v29 != 0 {
				v30 = l0
				v32 = v29
				for {
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 1))))
					if v34 == int32(4) {
						v37 = v32
					} else {
						v37 = v30
					}
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
					if v38 != 0 {
						v30 = v37
						v32 = v38
						continue
					} else {
						break
					}
					break
				}
				v39 = v37
			} else {
				v39 = l0
			}
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 60, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v43 + v44
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
			v53 = v47 - v43
			v54 = int32(0)
			if v53 < v54 {
				v65 = v54
				m.G0 = v7 + int32(16)
				return v65
			} else {
				v59 = F_wolfSSL_d2i_PKCS8_PKEY(m, l1, v7+int32(12), v53)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					v65 = v59
					m.G0 = v7 + int32(16)
					return v65
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 276, 4)))
			if v17 == int32(0) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v29 != 0 {
					v30 = l0
					v32 = v29
					for {
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 1))))
						if v34 == int32(4) {
							v37 = v32
						} else {
							v37 = v30
						}
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
						if v38 != 0 {
							v30 = v37
							v32 = v38
							continue
						} else {
							break
						}
						break
					}
					v39 = v37
				} else {
					v39 = l0
				}
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 60, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v43 + v44
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
				v53 = v47 - v43
				v54 = int32(0)
				if v53 < v54 {
					v65 = v54
					m.G0 = v7 + int32(16)
					return v65
				} else {
					v59 = F_wolfSSL_d2i_PKCS8_PKEY(m, l1, v7+int32(12), v53)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						v65 = v59
						m.G0 = v7 + int32(16)
						return v65
					}
				}
			} else {
				v24 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(3), int32(0), v7+int32(12))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v53 = v24
					v54 = int32(0)
					if v53 < v54 {
						v65 = v54
						m.G0 = v7 + int32(16)
						return v65
					} else {
						v59 = F_wolfSSL_d2i_PKCS8_PKEY(m, l1, v7+int32(12), v53)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							v65 = v59
							m.G0 = v7 + int32(16)
							return v65
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_d2i_PublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_d2i_evp_pkey(m, l0, l1, l2, l3, int32(0))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_d2i_X509_fp(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_d2i_X509_fp_ex(m, l0, l1, int32(0))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
