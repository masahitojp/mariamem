package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_sign_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v132 int32
	_ = v132
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v136 int32
	_ = v136
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v140 int32
	_ = v140
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v214, v214__h uint64
	_, _ = v214, v214__h
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v220, v220__h uint64
	_, _ = v220, v220__h
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v327 int32
	_ = v327
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v331 int32
	_ = v331
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v335 int32
	_ = v335
	var v336, v336__h uint64
	_, _ = v336, v336__h
	var v339, v339__h uint64
	_, _ = v339, v339__h
	var v342, v342__h uint64
	_, _ = v342, v342__h
	var v345, v345__h uint64
	_, _ = v345, v345__h
	var v348, v348__h uint64
	_, _ = v348, v348__h
	var v354, v354__h uint64
	_, _ = v354, v354__h
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	var v448, v448__h uint64
	_, _ = v448, v448__h
	var v451, v451__h uint64
	_, _ = v451, v451__h
	var v454, v454__h uint64
	_, _ = v454, v454__h
	var v457, v457__h uint64
	_, _ = v457, v457__h
	var v461, v461__h uint64
	_, _ = v461, v461__h
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554, v554__h uint64
	_, _ = v554, v554__h
	var v557 int32
	_ = v557
	var v558, v558__h uint64
	_, _ = v558, v558__h
	var v561 int32
	_ = v561
	var v562, v562__h uint64
	_, _ = v562, v562__h
	var v565 int32
	_ = v565
	var v566, v566__h uint64
	_, _ = v566, v566__h
	var v569, v569__h uint64
	_, _ = v569, v569__h
	var v572, v572__h uint64
	_, _ = v572, v572__h
	var v575, v575__h uint64
	_, _ = v575, v575__h
	var v578, v578__h uint64
	_, _ = v578, v578__h
	var v584, v584__h uint64
	_, _ = v584, v584__h
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635, v635__h uint64
	_, _ = v635, v635__h
	var v644 int32
	_ = v644
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	v6 = l5
	v8 = l7
	v11, v11__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(592)
	m.G0 = v14
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 366, 1))) = uint8(v8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 367, 1))) = uint8(v6)
	v18 = int32(-173)
	if l0 == int32(0) {
		v655 = v18
	} else {
		if l2 == int32(0) {
			v655 = v18
		} else {
			if l3 == int32(0) {
				v655 = v18
			} else {
				if l4 == int32(0) {
					v655 = v18
				} else {
					if v8 != 0 {
						v28 = l6
					} else {
						v28 = int32(1)
					}
					if v28 == int32(0) {
						v655 = v18
					} else {
						if l1 == int32(64) {
							v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
							v37 = int32(3)
							if v36&v37 != v37 {
								v655 = v18
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v42 = int32(64)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
								if base.Ui32(v41) < base.Ui32(v42) {
									v655 = int32(-132)
								} else {
									v48 = v14 + int32(368)
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
									if v48 == int32(0) {
										v78 = int32(-173)
									} else {
										v58 = int32(0)
										base.MemoryFill(m, v48-int32(-64), v58, int32(160))
										v61, v61__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
										base.Simd_p_v128_store(m, v48, int32(48), v61, v61__h)
										v64, v64__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
										base.Simd_p_v128_store(m, v48, int32(32), v64, v64__h)
										v67, v67__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
										base.Simd_p_v128_store(m, v48, int32(16), v67, v67__h)
										v70, v70__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
										base.Simd_p_v128_store(m, v48, v58, v70, v70__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 216, 4))) = v51
										v74, v74__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v48, int32(200), v74, v74__h)
										v78 = v58
									}
									if v78 != 0 {
										v633 = v78
									} else {
										v81 = int32(32)
										v84 = F_wc_Sha512Update(m, v14+int32(368), l4+v81, v81)
										mBase = m.M
										if v84 != 0 {
											v86 = v14 + int32(368)
											if v86 != 0 {
												v89 = base.AtomicFence(m)
												v91 = v86 & int32(3)
												if v91 == int32(0) {
													base.MemoryFill(m, v86, int32(0), int32(224))
												} else {
													v98 = int32(4) - v91
													if v98 != 0 {
														base.MemoryFill(m, v86, int32(0), v98)
													} else {
													}
													v101 = v86 + v98
													v102 = int32(0)
													base.MemoryFill(m, v101, v102, int32(220))
													if v91 == v102 {
													} else {
														if v91 == int32(0) {
														} else {
															base.MemoryFill(m, v101+int32(220), int32(0), v91)
														}
													}
												}
												v115 = base.AtomicFence(m)
											} else {
											}
											v633 = v84
										} else {
											v120 = v14 + int32(368)
											v122 = int32(-173)
											if v120 == int32(0) {
												v162 = v122
											} else {
												if v14 == int32(0) {
													v162 = v122
												} else {
													v127 = F_Sha512Final(m, v120)
													mBase = m.M
													if v127 != 0 {
														v162 = v127
													} else {
														v128 = int32(48)
														v132 = int32(32)
														v136 = int32(16)
														v140 = int32(0)
														v144, v144__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
														v147, v147__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
														v150, v150__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
														v153, v153__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
														v129, v129__h, v133, v133__h, v137, v137__h, v141, v141__h = base.Simd_p_fx513(m, v120, v128, v14, v132, v136, v140, v144, v144__h, v147, v147__h, v150, v150__h, v153, v153__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 192, 4))) = v140
														v159, v159__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v120, int32(200), v159, v159__h)
														v162 = v140
													}
												}
											}
											v164 = v14 + int32(368)
											if v164 != 0 {
												v167 = base.AtomicFence(m)
												v169 = v164 & int32(3)
												if v169 == int32(0) {
													base.MemoryFill(m, v164, int32(0), int32(224))
												} else {
													v176 = int32(4) - v169
													if v176 != 0 {
														base.MemoryFill(m, v164, int32(0), v176)
													} else {
													}
													v179 = v164 + v176
													v180 = int32(0)
													base.MemoryFill(m, v179, v180, int32(220))
													if v169 == v180 {
													} else {
														if v169 == int32(0) {
														} else {
															base.MemoryFill(m, v179+int32(220), int32(0), v169)
														}
													}
												}
												v193 = base.AtomicFence(m)
											} else {
											}
											if v162 != 0 {
												v633 = v162
											} else {
												v198 = v14 + int32(368)
												v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
												if v198 == int32(0) {
													v228 = int32(-173)
												} else {
													v208 = int32(0)
													base.MemoryFill(m, v198-int32(-64), v208, int32(160))
													v211, v211__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
													base.Simd_p_v128_store(m, v198, int32(48), v211, v211__h)
													v214, v214__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
													base.Simd_p_v128_store(m, v198, int32(32), v214, v214__h)
													v217, v217__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
													base.Simd_p_v128_store(m, v198, int32(16), v217, v217__h)
													v220, v220__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
													base.Simd_p_v128_store(m, v198, v208, v220, v220__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 216, 4))) = v201
													v224, v224__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v198, int32(200), v224, v224__h)
													v228 = v208
												}
												v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
												v231 = v229 & int32(248)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v231)
												v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))))
												v237 = v233&int32(63) | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))) = uint8(v237)
												if v228 != 0 {
													v277 = v228
													v279 = v14 + int32(368)
													if v279 != 0 {
														v282 = base.AtomicFence(m)
														v284 = v279 & int32(3)
														if v284 == int32(0) {
															base.MemoryFill(m, v279, int32(0), int32(224))
														} else {
															v291 = int32(4) - v284
															if v291 != 0 {
																base.MemoryFill(m, v279, int32(0), v291)
															} else {
															}
															v294 = v279 + v291
															v295 = int32(0)
															base.MemoryFill(m, v294, v295, int32(220))
															if v284 == v295 {
															} else {
																if v284 == int32(0) {
																} else {
																	base.MemoryFill(m, v294+int32(220), int32(0), v284)
																}
															}
														}
														v308 = base.AtomicFence(m)
													} else {
													}
													v633 = v277
												} else {
													if base.Ui32(v6) <= base.Ui32(int32(1)) {
														v245 = F_wc_Sha512Update(m, v14+int32(368), int32(15956608), int32(32))
														mBase = m.M
														if v245 != 0 {
															v277 = v245
															v279 = v14 + int32(368)
															if v279 != 0 {
																v282 = base.AtomicFence(m)
																v284 = v279 & int32(3)
																if v284 == int32(0) {
																	base.MemoryFill(m, v279, int32(0), int32(224))
																} else {
																	v291 = int32(4) - v284
																	if v291 != 0 {
																		base.MemoryFill(m, v279, int32(0), v291)
																	} else {
																	}
																	v294 = v279 + v291
																	v295 = int32(0)
																	base.MemoryFill(m, v294, v295, int32(220))
																	if v284 == v295 {
																	} else {
																		if v284 == int32(0) {
																		} else {
																			base.MemoryFill(m, v294+int32(220), int32(0), v284)
																		}
																	}
																}
																v308 = base.AtomicFence(m)
															} else {
															}
															v633 = v277
														} else {
															v251 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(367), int32(1))
															mBase = m.M
															if v251 != 0 {
																v277 = v251
																v279 = v14 + int32(368)
																if v279 != 0 {
																	v282 = base.AtomicFence(m)
																	v284 = v279 & int32(3)
																	if v284 == int32(0) {
																		base.MemoryFill(m, v279, int32(0), int32(224))
																	} else {
																		v291 = int32(4) - v284
																		if v291 != 0 {
																			base.MemoryFill(m, v279, int32(0), v291)
																		} else {
																		}
																		v294 = v279 + v291
																		v295 = int32(0)
																		base.MemoryFill(m, v294, v295, int32(220))
																		if v284 == v295 {
																		} else {
																			if v284 == int32(0) {
																			} else {
																				base.MemoryFill(m, v294+int32(220), int32(0), v284)
																			}
																		}
																	}
																	v308 = base.AtomicFence(m)
																} else {
																}
																v633 = v277
															} else {
																v257 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(366), int32(1))
																mBase = m.M
																if l6 == int32(0) {
																	v264 = v257
																} else {
																	if v257 != 0 {
																		v264 = v257
																	} else {
																		v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 366, 1))))
																		v263 = F_wc_Sha512Update(m, v14+int32(368), l6, v262)
																		mBase = m.M
																		v264 = v263
																	}
																}
																if v264 != 0 {
																	v277 = v264
																	v279 = v14 + int32(368)
																	if v279 != 0 {
																		v282 = base.AtomicFence(m)
																		v284 = v279 & int32(3)
																		if v284 == int32(0) {
																			base.MemoryFill(m, v279, int32(0), int32(224))
																		} else {
																			v291 = int32(4) - v284
																			if v291 != 0 {
																				base.MemoryFill(m, v279, int32(0), v291)
																			} else {
																			}
																			v294 = v279 + v291
																			v295 = int32(0)
																			base.MemoryFill(m, v294, v295, int32(220))
																			if v284 == v295 {
																			} else {
																				if v284 == int32(0) {
																				} else {
																					base.MemoryFill(m, v294+int32(220), int32(0), v284)
																				}
																			}
																		}
																		v308 = base.AtomicFence(m)
																	} else {
																	}
																	v633 = v277
																} else {
																	v268 = int32(32)
																	v271 = F_wc_Sha512Update(m, v14+int32(368), v14+v268, v268)
																	mBase = m.M
																	if v271 != 0 {
																		v277 = v271
																		v279 = v14 + int32(368)
																		if v279 != 0 {
																			v282 = base.AtomicFence(m)
																			v284 = v279 & int32(3)
																			if v284 == int32(0) {
																				base.MemoryFill(m, v279, int32(0), int32(224))
																			} else {
																				v291 = int32(4) - v284
																				if v291 != 0 {
																					base.MemoryFill(m, v279, int32(0), v291)
																				} else {
																				}
																				v294 = v279 + v291
																				v295 = int32(0)
																				base.MemoryFill(m, v294, v295, int32(220))
																				if v284 == v295 {
																				} else {
																					if v284 == int32(0) {
																					} else {
																						base.MemoryFill(m, v294+int32(220), int32(0), v284)
																					}
																				}
																			}
																			v308 = base.AtomicFence(m)
																		} else {
																		}
																		v633 = v277
																	} else {
																		v274 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																		mBase = m.M
																		if v274 == int32(0) {
																			v313 = v14 + int32(368)
																			v315 = v14 + int32(128)
																			v317 = int32(-173)
																			if v313 == int32(0) {
																				v357 = v317
																			} else {
																				if v315 == int32(0) {
																					v357 = v317
																				} else {
																					v322 = F_Sha512Final(m, v313)
																					mBase = m.M
																					if v322 != 0 {
																						v357 = v322
																					} else {
																						v323 = int32(48)
																						v327 = int32(32)
																						v331 = int32(16)
																						v335 = int32(0)
																						v339, v339__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																						v342, v342__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																						v345, v345__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																						v348, v348__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																						v324, v324__h, v328, v328__h, v332, v332__h, v336, v336__h = base.Simd_p_fx513(m, v313, v323, v315, v327, v331, v335, v339, v339__h, v342, v342__h, v345, v345__h, v348, v348__h)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 192, 4))) = v335
																						v354, v354__h = 0x0, 0x0
																						base.Simd_p_v128_store(m, v313, int32(200), v354, v354__h)
																						v357 = v335
																					}
																				}
																			}
																			v359 = v14 + int32(368)
																			if v359 != 0 {
																				v362 = base.AtomicFence(m)
																				v364 = v359 & int32(3)
																				if v364 == int32(0) {
																					base.MemoryFill(m, v359, int32(0), int32(224))
																				} else {
																					v371 = int32(4) - v364
																					if v371 != 0 {
																						base.MemoryFill(m, v359, int32(0), v371)
																					} else {
																					}
																					v374 = v359 + v371
																					v375 = int32(0)
																					base.MemoryFill(m, v374, v375, int32(220))
																					if v364 == v375 {
																					} else {
																						if v364 == int32(0) {
																						} else {
																							base.MemoryFill(m, v374+int32(220), int32(0), v364)
																						}
																					}
																				}
																				v388 = base.AtomicFence(m)
																			} else {
																			}
																			if v357 != 0 {
																				v633 = v357
																			} else {
																				v393 = v14 + int32(128)
																				F_sc_reduce(m, v393)
																				mBase = m.M
																				v396 = v14 + int32(204)
																				F_ge_scalarmult_base(m, v396, v393)
																				mBase = m.M
																				v403 = m.G0
																				v404 = int32(144)
																				v405 = v403 - v404
																				m.G0 = v405
																				v408 = v405 + int32(96)
																				F_fe_invert(m, v408, v14+int32(284))
																				mBase = m.M
																				v413 = v405 + int32(48)
																				F_fe_mul(m, v413, v396, v408)
																				mBase = m.M
																				F_fe_mul(m, v405, v14+int32(244), v408)
																				mBase = m.M
																				F_fe_tobytes(m, l2, v405)
																				mBase = m.M
																				v425 = F_fe_isnegative(m, v413)
																				mBase = m.M
																				v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
																				v429 = v425<<(uint(int32(7))%32) ^ v428
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))) = uint8(v429)
																				m.G0 = v405 + v404
																				v435 = v14 + int32(368)
																				v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
																				if v435 == int32(0) {
																					v465 = int32(-173)
																				} else {
																					v445 = int32(0)
																					base.MemoryFill(m, v435-int32(-64), v445, int32(160))
																					v448, v448__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																					base.Simd_p_v128_store(m, v435, int32(48), v448, v448__h)
																					v451, v451__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																					base.Simd_p_v128_store(m, v435, int32(32), v451, v451__h)
																					v454, v454__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																					base.Simd_p_v128_store(m, v435, int32(16), v454, v454__h)
																					v457, v457__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																					base.Simd_p_v128_store(m, v435, v445, v457, v457__h)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 216, 4))) = v438
																					v461, v461__h = 0x0, 0x0
																					base.Simd_p_v128_store(m, v435, int32(200), v461, v461__h)
																					v465 = v445
																				}
																				if v465 != 0 {
																					v507 = v465
																					v509 = v14 + int32(368)
																					if v509 != 0 {
																						v512 = base.AtomicFence(m)
																						v514 = v509 & int32(3)
																						if v514 == int32(0) {
																							base.MemoryFill(m, v509, int32(0), int32(224))
																						} else {
																							v521 = int32(4) - v514
																							if v521 != 0 {
																								base.MemoryFill(m, v509, int32(0), v521)
																							} else {
																							}
																							v524 = v509 + v521
																							v525 = int32(0)
																							base.MemoryFill(m, v524, v525, int32(220))
																							if v514 == v525 {
																							} else {
																								if v514 == int32(0) {
																								} else {
																									base.MemoryFill(m, v524+int32(220), int32(0), v514)
																								}
																							}
																						}
																						v538 = base.AtomicFence(m)
																					} else {
																					}
																					v633 = v507
																				} else {
																					v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 367, 1))))
																					if base.Ui32(v466) <= base.Ui32(int32(1)) {
																						v473 = F_wc_Sha512Update(m, v14+int32(368), int32(15956608), int32(32))
																						mBase = m.M
																						if v473 != 0 {
																							v507 = v473
																							v509 = v14 + int32(368)
																							if v509 != 0 {
																								v512 = base.AtomicFence(m)
																								v514 = v509 & int32(3)
																								if v514 == int32(0) {
																									base.MemoryFill(m, v509, int32(0), int32(224))
																								} else {
																									v521 = int32(4) - v514
																									if v521 != 0 {
																										base.MemoryFill(m, v509, int32(0), v521)
																									} else {
																									}
																									v524 = v509 + v521
																									v525 = int32(0)
																									base.MemoryFill(m, v524, v525, int32(220))
																									if v514 == v525 {
																									} else {
																										if v514 == int32(0) {
																										} else {
																											base.MemoryFill(m, v524+int32(220), int32(0), v514)
																										}
																									}
																								}
																								v538 = base.AtomicFence(m)
																							} else {
																							}
																							v633 = v507
																						} else {
																							v479 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(367), int32(1))
																							mBase = m.M
																							if v479 != 0 {
																								v507 = v479
																								v509 = v14 + int32(368)
																								if v509 != 0 {
																									v512 = base.AtomicFence(m)
																									v514 = v509 & int32(3)
																									if v514 == int32(0) {
																										base.MemoryFill(m, v509, int32(0), int32(224))
																									} else {
																										v521 = int32(4) - v514
																										if v521 != 0 {
																											base.MemoryFill(m, v509, int32(0), v521)
																										} else {
																										}
																										v524 = v509 + v521
																										v525 = int32(0)
																										base.MemoryFill(m, v524, v525, int32(220))
																										if v514 == v525 {
																										} else {
																											if v514 == int32(0) {
																											} else {
																												base.MemoryFill(m, v524+int32(220), int32(0), v514)
																											}
																										}
																									}
																									v538 = base.AtomicFence(m)
																								} else {
																								}
																								v633 = v507
																							} else {
																								v485 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(366), int32(1))
																								mBase = m.M
																								if l6 == int32(0) {
																									v492 = v485
																								} else {
																									if v485 != 0 {
																										v492 = v485
																									} else {
																										v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 366, 1))))
																										v491 = F_wc_Sha512Update(m, v14+int32(368), l6, v490)
																										mBase = m.M
																										v492 = v491
																									}
																								}
																								if v492 != 0 {
																									v507 = v492
																									v509 = v14 + int32(368)
																									if v509 != 0 {
																										v512 = base.AtomicFence(m)
																										v514 = v509 & int32(3)
																										if v514 == int32(0) {
																											base.MemoryFill(m, v509, int32(0), int32(224))
																										} else {
																											v521 = int32(4) - v514
																											if v521 != 0 {
																												base.MemoryFill(m, v509, int32(0), v521)
																											} else {
																											}
																											v524 = v509 + v521
																											v525 = int32(0)
																											base.MemoryFill(m, v524, v525, int32(220))
																											if v514 == v525 {
																											} else {
																												if v514 == int32(0) {
																												} else {
																													base.MemoryFill(m, v524+int32(220), int32(0), v514)
																												}
																											}
																										}
																										v538 = base.AtomicFence(m)
																									} else {
																									}
																									v633 = v507
																								} else {
																									v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																									mBase = m.M
																									if v497 != 0 {
																										v507 = v497
																										v509 = v14 + int32(368)
																										if v509 != 0 {
																											v512 = base.AtomicFence(m)
																											v514 = v509 & int32(3)
																											if v514 == int32(0) {
																												base.MemoryFill(m, v509, int32(0), int32(224))
																											} else {
																												v521 = int32(4) - v514
																												if v521 != 0 {
																													base.MemoryFill(m, v509, int32(0), v521)
																												} else {
																												}
																												v524 = v509 + v521
																												v525 = int32(0)
																												base.MemoryFill(m, v524, v525, int32(220))
																												if v514 == v525 {
																												} else {
																													if v514 == int32(0) {
																													} else {
																														base.MemoryFill(m, v524+int32(220), int32(0), v514)
																													}
																												}
																											}
																											v538 = base.AtomicFence(m)
																										} else {
																										}
																										v633 = v507
																									} else {
																										v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																										mBase = m.M
																										if v501 != 0 {
																											v507 = v501
																											v509 = v14 + int32(368)
																											if v509 != 0 {
																												v512 = base.AtomicFence(m)
																												v514 = v509 & int32(3)
																												if v514 == int32(0) {
																													base.MemoryFill(m, v509, int32(0), int32(224))
																												} else {
																													v521 = int32(4) - v514
																													if v521 != 0 {
																														base.MemoryFill(m, v509, int32(0), v521)
																													} else {
																													}
																													v524 = v509 + v521
																													v525 = int32(0)
																													base.MemoryFill(m, v524, v525, int32(220))
																													if v514 == v525 {
																													} else {
																														if v514 == int32(0) {
																														} else {
																															base.MemoryFill(m, v524+int32(220), int32(0), v514)
																														}
																													}
																												}
																												v538 = base.AtomicFence(m)
																											} else {
																											}
																											v633 = v507
																										} else {
																											v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																											mBase = m.M
																											if v504 == int32(0) {
																												v543 = v14 + int32(368)
																												v545 = v14 - int32(-64)
																												v547 = int32(-173)
																												if v543 == int32(0) {
																													v587 = v547
																												} else {
																													if v545 == int32(0) {
																														v587 = v547
																													} else {
																														v552 = F_Sha512Final(m, v543)
																														mBase = m.M
																														if v552 != 0 {
																															v587 = v552
																														} else {
																															v553 = int32(48)
																															v557 = int32(32)
																															v561 = int32(16)
																															v565 = int32(0)
																															v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																															v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																															v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																															v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																															v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																															v584, v584__h = 0x0, 0x0
																															base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																															v587 = v565
																														}
																													}
																												}
																												v589 = v14 + int32(368)
																												if v589 != 0 {
																													v592 = base.AtomicFence(m)
																													v594 = v589 & int32(3)
																													if v594 == int32(0) {
																														base.MemoryFill(m, v589, int32(0), int32(224))
																													} else {
																														v601 = int32(4) - v594
																														if v601 != 0 {
																															base.MemoryFill(m, v589, int32(0), v601)
																														} else {
																														}
																														v604 = v589 + v601
																														v605 = int32(0)
																														base.MemoryFill(m, v604, v605, int32(220))
																														if v594 == v605 {
																														} else {
																															if v594 == int32(0) {
																															} else {
																																base.MemoryFill(m, v604+int32(220), int32(0), v594)
																															}
																														}
																													}
																													v618 = base.AtomicFence(m)
																												} else {
																												}
																												if v587 != 0 {
																													v633 = v587
																												} else {
																													v623 = v14 - int32(-64)
																													F_sc_reduce(m, v623)
																													mBase = m.M
																													F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																													mBase = m.M
																													v633 = int32(0)
																												}
																											} else {
																												v507 = v504
																												v509 = v14 + int32(368)
																												if v509 != 0 {
																													v512 = base.AtomicFence(m)
																													v514 = v509 & int32(3)
																													if v514 == int32(0) {
																														base.MemoryFill(m, v509, int32(0), int32(224))
																													} else {
																														v521 = int32(4) - v514
																														if v521 != 0 {
																															base.MemoryFill(m, v509, int32(0), v521)
																														} else {
																														}
																														v524 = v509 + v521
																														v525 = int32(0)
																														base.MemoryFill(m, v524, v525, int32(220))
																														if v514 == v525 {
																														} else {
																															if v514 == int32(0) {
																															} else {
																																base.MemoryFill(m, v524+int32(220), int32(0), v514)
																															}
																														}
																													}
																													v538 = base.AtomicFence(m)
																												} else {
																												}
																												v633 = v507
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																						mBase = m.M
																						if v497 != 0 {
																							v507 = v497
																							v509 = v14 + int32(368)
																							if v509 != 0 {
																								v512 = base.AtomicFence(m)
																								v514 = v509 & int32(3)
																								if v514 == int32(0) {
																									base.MemoryFill(m, v509, int32(0), int32(224))
																								} else {
																									v521 = int32(4) - v514
																									if v521 != 0 {
																										base.MemoryFill(m, v509, int32(0), v521)
																									} else {
																									}
																									v524 = v509 + v521
																									v525 = int32(0)
																									base.MemoryFill(m, v524, v525, int32(220))
																									if v514 == v525 {
																									} else {
																										if v514 == int32(0) {
																										} else {
																											base.MemoryFill(m, v524+int32(220), int32(0), v514)
																										}
																									}
																								}
																								v538 = base.AtomicFence(m)
																							} else {
																							}
																							v633 = v507
																						} else {
																							v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																							mBase = m.M
																							if v501 != 0 {
																								v507 = v501
																								v509 = v14 + int32(368)
																								if v509 != 0 {
																									v512 = base.AtomicFence(m)
																									v514 = v509 & int32(3)
																									if v514 == int32(0) {
																										base.MemoryFill(m, v509, int32(0), int32(224))
																									} else {
																										v521 = int32(4) - v514
																										if v521 != 0 {
																											base.MemoryFill(m, v509, int32(0), v521)
																										} else {
																										}
																										v524 = v509 + v521
																										v525 = int32(0)
																										base.MemoryFill(m, v524, v525, int32(220))
																										if v514 == v525 {
																										} else {
																											if v514 == int32(0) {
																											} else {
																												base.MemoryFill(m, v524+int32(220), int32(0), v514)
																											}
																										}
																									}
																									v538 = base.AtomicFence(m)
																								} else {
																								}
																								v633 = v507
																							} else {
																								v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																								mBase = m.M
																								if v504 == int32(0) {
																									v543 = v14 + int32(368)
																									v545 = v14 - int32(-64)
																									v547 = int32(-173)
																									if v543 == int32(0) {
																										v587 = v547
																									} else {
																										if v545 == int32(0) {
																											v587 = v547
																										} else {
																											v552 = F_Sha512Final(m, v543)
																											mBase = m.M
																											if v552 != 0 {
																												v587 = v552
																											} else {
																												v553 = int32(48)
																												v557 = int32(32)
																												v561 = int32(16)
																												v565 = int32(0)
																												v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																												v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																												v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																												v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																												v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																												v584, v584__h = 0x0, 0x0
																												base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																												v587 = v565
																											}
																										}
																									}
																									v589 = v14 + int32(368)
																									if v589 != 0 {
																										v592 = base.AtomicFence(m)
																										v594 = v589 & int32(3)
																										if v594 == int32(0) {
																											base.MemoryFill(m, v589, int32(0), int32(224))
																										} else {
																											v601 = int32(4) - v594
																											if v601 != 0 {
																												base.MemoryFill(m, v589, int32(0), v601)
																											} else {
																											}
																											v604 = v589 + v601
																											v605 = int32(0)
																											base.MemoryFill(m, v604, v605, int32(220))
																											if v594 == v605 {
																											} else {
																												if v594 == int32(0) {
																												} else {
																													base.MemoryFill(m, v604+int32(220), int32(0), v594)
																												}
																											}
																										}
																										v618 = base.AtomicFence(m)
																									} else {
																									}
																									if v587 != 0 {
																										v633 = v587
																									} else {
																										v623 = v14 - int32(-64)
																										F_sc_reduce(m, v623)
																										mBase = m.M
																										F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																										mBase = m.M
																										v633 = int32(0)
																									}
																								} else {
																									v507 = v504
																									v509 = v14 + int32(368)
																									if v509 != 0 {
																										v512 = base.AtomicFence(m)
																										v514 = v509 & int32(3)
																										if v514 == int32(0) {
																											base.MemoryFill(m, v509, int32(0), int32(224))
																										} else {
																											v521 = int32(4) - v514
																											if v521 != 0 {
																												base.MemoryFill(m, v509, int32(0), v521)
																											} else {
																											}
																											v524 = v509 + v521
																											v525 = int32(0)
																											base.MemoryFill(m, v524, v525, int32(220))
																											if v514 == v525 {
																											} else {
																												if v514 == int32(0) {
																												} else {
																													base.MemoryFill(m, v524+int32(220), int32(0), v514)
																												}
																											}
																										}
																										v538 = base.AtomicFence(m)
																									} else {
																									}
																									v633 = v507
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v277 = v274
																			v279 = v14 + int32(368)
																			if v279 != 0 {
																				v282 = base.AtomicFence(m)
																				v284 = v279 & int32(3)
																				if v284 == int32(0) {
																					base.MemoryFill(m, v279, int32(0), int32(224))
																				} else {
																					v291 = int32(4) - v284
																					if v291 != 0 {
																						base.MemoryFill(m, v279, int32(0), v291)
																					} else {
																					}
																					v294 = v279 + v291
																					v295 = int32(0)
																					base.MemoryFill(m, v294, v295, int32(220))
																					if v284 == v295 {
																					} else {
																						if v284 == int32(0) {
																						} else {
																							base.MemoryFill(m, v294+int32(220), int32(0), v284)
																						}
																					}
																				}
																				v308 = base.AtomicFence(m)
																			} else {
																			}
																			v633 = v277
																		}
																	}
																}
															}
														}
													} else {
														v268 = int32(32)
														v271 = F_wc_Sha512Update(m, v14+int32(368), v14+v268, v268)
														mBase = m.M
														if v271 != 0 {
															v277 = v271
															v279 = v14 + int32(368)
															if v279 != 0 {
																v282 = base.AtomicFence(m)
																v284 = v279 & int32(3)
																if v284 == int32(0) {
																	base.MemoryFill(m, v279, int32(0), int32(224))
																} else {
																	v291 = int32(4) - v284
																	if v291 != 0 {
																		base.MemoryFill(m, v279, int32(0), v291)
																	} else {
																	}
																	v294 = v279 + v291
																	v295 = int32(0)
																	base.MemoryFill(m, v294, v295, int32(220))
																	if v284 == v295 {
																	} else {
																		if v284 == int32(0) {
																		} else {
																			base.MemoryFill(m, v294+int32(220), int32(0), v284)
																		}
																	}
																}
																v308 = base.AtomicFence(m)
															} else {
															}
															v633 = v277
														} else {
															v274 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
															mBase = m.M
															if v274 == int32(0) {
																v313 = v14 + int32(368)
																v315 = v14 + int32(128)
																v317 = int32(-173)
																if v313 == int32(0) {
																	v357 = v317
																} else {
																	if v315 == int32(0) {
																		v357 = v317
																	} else {
																		v322 = F_Sha512Final(m, v313)
																		mBase = m.M
																		if v322 != 0 {
																			v357 = v322
																		} else {
																			v323 = int32(48)
																			v327 = int32(32)
																			v331 = int32(16)
																			v335 = int32(0)
																			v339, v339__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																			v342, v342__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																			v345, v345__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																			v348, v348__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																			v324, v324__h, v328, v328__h, v332, v332__h, v336, v336__h = base.Simd_p_fx513(m, v313, v323, v315, v327, v331, v335, v339, v339__h, v342, v342__h, v345, v345__h, v348, v348__h)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 192, 4))) = v335
																			v354, v354__h = 0x0, 0x0
																			base.Simd_p_v128_store(m, v313, int32(200), v354, v354__h)
																			v357 = v335
																		}
																	}
																}
																v359 = v14 + int32(368)
																if v359 != 0 {
																	v362 = base.AtomicFence(m)
																	v364 = v359 & int32(3)
																	if v364 == int32(0) {
																		base.MemoryFill(m, v359, int32(0), int32(224))
																	} else {
																		v371 = int32(4) - v364
																		if v371 != 0 {
																			base.MemoryFill(m, v359, int32(0), v371)
																		} else {
																		}
																		v374 = v359 + v371
																		v375 = int32(0)
																		base.MemoryFill(m, v374, v375, int32(220))
																		if v364 == v375 {
																		} else {
																			if v364 == int32(0) {
																			} else {
																				base.MemoryFill(m, v374+int32(220), int32(0), v364)
																			}
																		}
																	}
																	v388 = base.AtomicFence(m)
																} else {
																}
																if v357 != 0 {
																	v633 = v357
																} else {
																	v393 = v14 + int32(128)
																	F_sc_reduce(m, v393)
																	mBase = m.M
																	v396 = v14 + int32(204)
																	F_ge_scalarmult_base(m, v396, v393)
																	mBase = m.M
																	v403 = m.G0
																	v404 = int32(144)
																	v405 = v403 - v404
																	m.G0 = v405
																	v408 = v405 + int32(96)
																	F_fe_invert(m, v408, v14+int32(284))
																	mBase = m.M
																	v413 = v405 + int32(48)
																	F_fe_mul(m, v413, v396, v408)
																	mBase = m.M
																	F_fe_mul(m, v405, v14+int32(244), v408)
																	mBase = m.M
																	F_fe_tobytes(m, l2, v405)
																	mBase = m.M
																	v425 = F_fe_isnegative(m, v413)
																	mBase = m.M
																	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
																	v429 = v425<<(uint(int32(7))%32) ^ v428
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))) = uint8(v429)
																	m.G0 = v405 + v404
																	v435 = v14 + int32(368)
																	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
																	if v435 == int32(0) {
																		v465 = int32(-173)
																	} else {
																		v445 = int32(0)
																		base.MemoryFill(m, v435-int32(-64), v445, int32(160))
																		v448, v448__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																		base.Simd_p_v128_store(m, v435, int32(48), v448, v448__h)
																		v451, v451__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																		base.Simd_p_v128_store(m, v435, int32(32), v451, v451__h)
																		v454, v454__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																		base.Simd_p_v128_store(m, v435, int32(16), v454, v454__h)
																		v457, v457__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																		base.Simd_p_v128_store(m, v435, v445, v457, v457__h)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 216, 4))) = v438
																		v461, v461__h = 0x0, 0x0
																		base.Simd_p_v128_store(m, v435, int32(200), v461, v461__h)
																		v465 = v445
																	}
																	if v465 != 0 {
																		v507 = v465
																		v509 = v14 + int32(368)
																		if v509 != 0 {
																			v512 = base.AtomicFence(m)
																			v514 = v509 & int32(3)
																			if v514 == int32(0) {
																				base.MemoryFill(m, v509, int32(0), int32(224))
																			} else {
																				v521 = int32(4) - v514
																				if v521 != 0 {
																					base.MemoryFill(m, v509, int32(0), v521)
																				} else {
																				}
																				v524 = v509 + v521
																				v525 = int32(0)
																				base.MemoryFill(m, v524, v525, int32(220))
																				if v514 == v525 {
																				} else {
																					if v514 == int32(0) {
																					} else {
																						base.MemoryFill(m, v524+int32(220), int32(0), v514)
																					}
																				}
																			}
																			v538 = base.AtomicFence(m)
																		} else {
																		}
																		v633 = v507
																	} else {
																		v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 367, 1))))
																		if base.Ui32(v466) <= base.Ui32(int32(1)) {
																			v473 = F_wc_Sha512Update(m, v14+int32(368), int32(15956608), int32(32))
																			mBase = m.M
																			if v473 != 0 {
																				v507 = v473
																				v509 = v14 + int32(368)
																				if v509 != 0 {
																					v512 = base.AtomicFence(m)
																					v514 = v509 & int32(3)
																					if v514 == int32(0) {
																						base.MemoryFill(m, v509, int32(0), int32(224))
																					} else {
																						v521 = int32(4) - v514
																						if v521 != 0 {
																							base.MemoryFill(m, v509, int32(0), v521)
																						} else {
																						}
																						v524 = v509 + v521
																						v525 = int32(0)
																						base.MemoryFill(m, v524, v525, int32(220))
																						if v514 == v525 {
																						} else {
																							if v514 == int32(0) {
																							} else {
																								base.MemoryFill(m, v524+int32(220), int32(0), v514)
																							}
																						}
																					}
																					v538 = base.AtomicFence(m)
																				} else {
																				}
																				v633 = v507
																			} else {
																				v479 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(367), int32(1))
																				mBase = m.M
																				if v479 != 0 {
																					v507 = v479
																					v509 = v14 + int32(368)
																					if v509 != 0 {
																						v512 = base.AtomicFence(m)
																						v514 = v509 & int32(3)
																						if v514 == int32(0) {
																							base.MemoryFill(m, v509, int32(0), int32(224))
																						} else {
																							v521 = int32(4) - v514
																							if v521 != 0 {
																								base.MemoryFill(m, v509, int32(0), v521)
																							} else {
																							}
																							v524 = v509 + v521
																							v525 = int32(0)
																							base.MemoryFill(m, v524, v525, int32(220))
																							if v514 == v525 {
																							} else {
																								if v514 == int32(0) {
																								} else {
																									base.MemoryFill(m, v524+int32(220), int32(0), v514)
																								}
																							}
																						}
																						v538 = base.AtomicFence(m)
																					} else {
																					}
																					v633 = v507
																				} else {
																					v485 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(366), int32(1))
																					mBase = m.M
																					if l6 == int32(0) {
																						v492 = v485
																					} else {
																						if v485 != 0 {
																							v492 = v485
																						} else {
																							v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 366, 1))))
																							v491 = F_wc_Sha512Update(m, v14+int32(368), l6, v490)
																							mBase = m.M
																							v492 = v491
																						}
																					}
																					if v492 != 0 {
																						v507 = v492
																						v509 = v14 + int32(368)
																						if v509 != 0 {
																							v512 = base.AtomicFence(m)
																							v514 = v509 & int32(3)
																							if v514 == int32(0) {
																								base.MemoryFill(m, v509, int32(0), int32(224))
																							} else {
																								v521 = int32(4) - v514
																								if v521 != 0 {
																									base.MemoryFill(m, v509, int32(0), v521)
																								} else {
																								}
																								v524 = v509 + v521
																								v525 = int32(0)
																								base.MemoryFill(m, v524, v525, int32(220))
																								if v514 == v525 {
																								} else {
																									if v514 == int32(0) {
																									} else {
																										base.MemoryFill(m, v524+int32(220), int32(0), v514)
																									}
																								}
																							}
																							v538 = base.AtomicFence(m)
																						} else {
																						}
																						v633 = v507
																					} else {
																						v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																						mBase = m.M
																						if v497 != 0 {
																							v507 = v497
																							v509 = v14 + int32(368)
																							if v509 != 0 {
																								v512 = base.AtomicFence(m)
																								v514 = v509 & int32(3)
																								if v514 == int32(0) {
																									base.MemoryFill(m, v509, int32(0), int32(224))
																								} else {
																									v521 = int32(4) - v514
																									if v521 != 0 {
																										base.MemoryFill(m, v509, int32(0), v521)
																									} else {
																									}
																									v524 = v509 + v521
																									v525 = int32(0)
																									base.MemoryFill(m, v524, v525, int32(220))
																									if v514 == v525 {
																									} else {
																										if v514 == int32(0) {
																										} else {
																											base.MemoryFill(m, v524+int32(220), int32(0), v514)
																										}
																									}
																								}
																								v538 = base.AtomicFence(m)
																							} else {
																							}
																							v633 = v507
																						} else {
																							v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																							mBase = m.M
																							if v501 != 0 {
																								v507 = v501
																								v509 = v14 + int32(368)
																								if v509 != 0 {
																									v512 = base.AtomicFence(m)
																									v514 = v509 & int32(3)
																									if v514 == int32(0) {
																										base.MemoryFill(m, v509, int32(0), int32(224))
																									} else {
																										v521 = int32(4) - v514
																										if v521 != 0 {
																											base.MemoryFill(m, v509, int32(0), v521)
																										} else {
																										}
																										v524 = v509 + v521
																										v525 = int32(0)
																										base.MemoryFill(m, v524, v525, int32(220))
																										if v514 == v525 {
																										} else {
																											if v514 == int32(0) {
																											} else {
																												base.MemoryFill(m, v524+int32(220), int32(0), v514)
																											}
																										}
																									}
																									v538 = base.AtomicFence(m)
																								} else {
																								}
																								v633 = v507
																							} else {
																								v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																								mBase = m.M
																								if v504 == int32(0) {
																									v543 = v14 + int32(368)
																									v545 = v14 - int32(-64)
																									v547 = int32(-173)
																									if v543 == int32(0) {
																										v587 = v547
																									} else {
																										if v545 == int32(0) {
																											v587 = v547
																										} else {
																											v552 = F_Sha512Final(m, v543)
																											mBase = m.M
																											if v552 != 0 {
																												v587 = v552
																											} else {
																												v553 = int32(48)
																												v557 = int32(32)
																												v561 = int32(16)
																												v565 = int32(0)
																												v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																												v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																												v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																												v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																												v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																												v584, v584__h = 0x0, 0x0
																												base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																												v587 = v565
																											}
																										}
																									}
																									v589 = v14 + int32(368)
																									if v589 != 0 {
																										v592 = base.AtomicFence(m)
																										v594 = v589 & int32(3)
																										if v594 == int32(0) {
																											base.MemoryFill(m, v589, int32(0), int32(224))
																										} else {
																											v601 = int32(4) - v594
																											if v601 != 0 {
																												base.MemoryFill(m, v589, int32(0), v601)
																											} else {
																											}
																											v604 = v589 + v601
																											v605 = int32(0)
																											base.MemoryFill(m, v604, v605, int32(220))
																											if v594 == v605 {
																											} else {
																												if v594 == int32(0) {
																												} else {
																													base.MemoryFill(m, v604+int32(220), int32(0), v594)
																												}
																											}
																										}
																										v618 = base.AtomicFence(m)
																									} else {
																									}
																									if v587 != 0 {
																										v633 = v587
																									} else {
																										v623 = v14 - int32(-64)
																										F_sc_reduce(m, v623)
																										mBase = m.M
																										F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																										mBase = m.M
																										v633 = int32(0)
																									}
																								} else {
																									v507 = v504
																									v509 = v14 + int32(368)
																									if v509 != 0 {
																										v512 = base.AtomicFence(m)
																										v514 = v509 & int32(3)
																										if v514 == int32(0) {
																											base.MemoryFill(m, v509, int32(0), int32(224))
																										} else {
																											v521 = int32(4) - v514
																											if v521 != 0 {
																												base.MemoryFill(m, v509, int32(0), v521)
																											} else {
																											}
																											v524 = v509 + v521
																											v525 = int32(0)
																											base.MemoryFill(m, v524, v525, int32(220))
																											if v514 == v525 {
																											} else {
																												if v514 == int32(0) {
																												} else {
																													base.MemoryFill(m, v524+int32(220), int32(0), v514)
																												}
																											}
																										}
																										v538 = base.AtomicFence(m)
																									} else {
																									}
																									v633 = v507
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																			mBase = m.M
																			if v497 != 0 {
																				v507 = v497
																				v509 = v14 + int32(368)
																				if v509 != 0 {
																					v512 = base.AtomicFence(m)
																					v514 = v509 & int32(3)
																					if v514 == int32(0) {
																						base.MemoryFill(m, v509, int32(0), int32(224))
																					} else {
																						v521 = int32(4) - v514
																						if v521 != 0 {
																							base.MemoryFill(m, v509, int32(0), v521)
																						} else {
																						}
																						v524 = v509 + v521
																						v525 = int32(0)
																						base.MemoryFill(m, v524, v525, int32(220))
																						if v514 == v525 {
																						} else {
																							if v514 == int32(0) {
																							} else {
																								base.MemoryFill(m, v524+int32(220), int32(0), v514)
																							}
																						}
																					}
																					v538 = base.AtomicFence(m)
																				} else {
																				}
																				v633 = v507
																			} else {
																				v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																				mBase = m.M
																				if v501 != 0 {
																					v507 = v501
																					v509 = v14 + int32(368)
																					if v509 != 0 {
																						v512 = base.AtomicFence(m)
																						v514 = v509 & int32(3)
																						if v514 == int32(0) {
																							base.MemoryFill(m, v509, int32(0), int32(224))
																						} else {
																							v521 = int32(4) - v514
																							if v521 != 0 {
																								base.MemoryFill(m, v509, int32(0), v521)
																							} else {
																							}
																							v524 = v509 + v521
																							v525 = int32(0)
																							base.MemoryFill(m, v524, v525, int32(220))
																							if v514 == v525 {
																							} else {
																								if v514 == int32(0) {
																								} else {
																									base.MemoryFill(m, v524+int32(220), int32(0), v514)
																								}
																							}
																						}
																						v538 = base.AtomicFence(m)
																					} else {
																					}
																					v633 = v507
																				} else {
																					v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																					mBase = m.M
																					if v504 == int32(0) {
																						v543 = v14 + int32(368)
																						v545 = v14 - int32(-64)
																						v547 = int32(-173)
																						if v543 == int32(0) {
																							v587 = v547
																						} else {
																							if v545 == int32(0) {
																								v587 = v547
																							} else {
																								v552 = F_Sha512Final(m, v543)
																								mBase = m.M
																								if v552 != 0 {
																									v587 = v552
																								} else {
																									v553 = int32(48)
																									v557 = int32(32)
																									v561 = int32(16)
																									v565 = int32(0)
																									v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																									v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																									v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																									v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																									v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																									v584, v584__h = 0x0, 0x0
																									base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																									v587 = v565
																								}
																							}
																						}
																						v589 = v14 + int32(368)
																						if v589 != 0 {
																							v592 = base.AtomicFence(m)
																							v594 = v589 & int32(3)
																							if v594 == int32(0) {
																								base.MemoryFill(m, v589, int32(0), int32(224))
																							} else {
																								v601 = int32(4) - v594
																								if v601 != 0 {
																									base.MemoryFill(m, v589, int32(0), v601)
																								} else {
																								}
																								v604 = v589 + v601
																								v605 = int32(0)
																								base.MemoryFill(m, v604, v605, int32(220))
																								if v594 == v605 {
																								} else {
																									if v594 == int32(0) {
																									} else {
																										base.MemoryFill(m, v604+int32(220), int32(0), v594)
																									}
																								}
																							}
																							v618 = base.AtomicFence(m)
																						} else {
																						}
																						if v587 != 0 {
																							v633 = v587
																						} else {
																							v623 = v14 - int32(-64)
																							F_sc_reduce(m, v623)
																							mBase = m.M
																							F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																							mBase = m.M
																							v633 = int32(0)
																						}
																					} else {
																						v507 = v504
																						v509 = v14 + int32(368)
																						if v509 != 0 {
																							v512 = base.AtomicFence(m)
																							v514 = v509 & int32(3)
																							if v514 == int32(0) {
																								base.MemoryFill(m, v509, int32(0), int32(224))
																							} else {
																								v521 = int32(4) - v514
																								if v521 != 0 {
																									base.MemoryFill(m, v509, int32(0), v521)
																								} else {
																								}
																								v524 = v509 + v521
																								v525 = int32(0)
																								base.MemoryFill(m, v524, v525, int32(220))
																								if v514 == v525 {
																								} else {
																									if v514 == int32(0) {
																									} else {
																										base.MemoryFill(m, v524+int32(220), int32(0), v514)
																									}
																								}
																							}
																							v538 = base.AtomicFence(m)
																						} else {
																						}
																						v633 = v507
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v277 = v274
																v279 = v14 + int32(368)
																if v279 != 0 {
																	v282 = base.AtomicFence(m)
																	v284 = v279 & int32(3)
																	if v284 == int32(0) {
																		base.MemoryFill(m, v279, int32(0), int32(224))
																	} else {
																		v291 = int32(4) - v284
																		if v291 != 0 {
																			base.MemoryFill(m, v279, int32(0), v291)
																		} else {
																		}
																		v294 = v279 + v291
																		v295 = int32(0)
																		base.MemoryFill(m, v294, v295, int32(220))
																		if v284 == v295 {
																		} else {
																			if v284 == int32(0) {
																			} else {
																				base.MemoryFill(m, v294+int32(220), int32(0), v284)
																			}
																		}
																	}
																	v308 = base.AtomicFence(m)
																} else {
																}
																v633 = v277
															}
														}
													}
												}
											}
										}
									}
									v634 = base.AtomicFence(m)
									v635, v635__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v14, int32(48), v635, v635__h)
									base.Simd_p_v128_store(m, v14, int32(32), v11, v11__h)
									base.Simd_p_v128_store(m, v14, int32(16), v11, v11__h)
									base.Simd_p_v128_store(m, v14, int32(0), v11, v11__h)
									v644 = base.AtomicFence(m)
									base.Simd_p_v128_store(m, v14, int32(176), v11, v11__h)
									base.Simd_p_v128_store(m, v14, int32(160), v11, v11__h)
									base.Simd_p_v128_store(m, v14, int32(144), v11, v11__h)
									base.Simd_p_v128_store(m, v14, int32(128), v11, v11__h)
									v653 = base.AtomicFence(m)
									v655 = v633
								}
							}
						} else {
							if v6 != int32(1) {
								v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
								v37 = int32(3)
								if v36&v37 != v37 {
									v655 = v18
								} else {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v42 = int32(64)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
									if base.Ui32(v41) < base.Ui32(v42) {
										v655 = int32(-132)
									} else {
										v48 = v14 + int32(368)
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
										if v48 == int32(0) {
											v78 = int32(-173)
										} else {
											v58 = int32(0)
											base.MemoryFill(m, v48-int32(-64), v58, int32(160))
											v61, v61__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
											base.Simd_p_v128_store(m, v48, int32(48), v61, v61__h)
											v64, v64__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
											base.Simd_p_v128_store(m, v48, int32(32), v64, v64__h)
											v67, v67__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
											base.Simd_p_v128_store(m, v48, int32(16), v67, v67__h)
											v70, v70__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
											base.Simd_p_v128_store(m, v48, v58, v70, v70__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 216, 4))) = v51
											v74, v74__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v48, int32(200), v74, v74__h)
											v78 = v58
										}
										if v78 != 0 {
											v633 = v78
										} else {
											v81 = int32(32)
											v84 = F_wc_Sha512Update(m, v14+int32(368), l4+v81, v81)
											mBase = m.M
											if v84 != 0 {
												v86 = v14 + int32(368)
												if v86 != 0 {
													v89 = base.AtomicFence(m)
													v91 = v86 & int32(3)
													if v91 == int32(0) {
														base.MemoryFill(m, v86, int32(0), int32(224))
													} else {
														v98 = int32(4) - v91
														if v98 != 0 {
															base.MemoryFill(m, v86, int32(0), v98)
														} else {
														}
														v101 = v86 + v98
														v102 = int32(0)
														base.MemoryFill(m, v101, v102, int32(220))
														if v91 == v102 {
														} else {
															if v91 == int32(0) {
															} else {
																base.MemoryFill(m, v101+int32(220), int32(0), v91)
															}
														}
													}
													v115 = base.AtomicFence(m)
												} else {
												}
												v633 = v84
											} else {
												v120 = v14 + int32(368)
												v122 = int32(-173)
												if v120 == int32(0) {
													v162 = v122
												} else {
													if v14 == int32(0) {
														v162 = v122
													} else {
														v127 = F_Sha512Final(m, v120)
														mBase = m.M
														if v127 != 0 {
															v162 = v127
														} else {
															v128 = int32(48)
															v132 = int32(32)
															v136 = int32(16)
															v140 = int32(0)
															v144, v144__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
															v147, v147__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
															v150, v150__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
															v153, v153__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
															v129, v129__h, v133, v133__h, v137, v137__h, v141, v141__h = base.Simd_p_fx513(m, v120, v128, v14, v132, v136, v140, v144, v144__h, v147, v147__h, v150, v150__h, v153, v153__h)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 192, 4))) = v140
															v159, v159__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v120, int32(200), v159, v159__h)
															v162 = v140
														}
													}
												}
												v164 = v14 + int32(368)
												if v164 != 0 {
													v167 = base.AtomicFence(m)
													v169 = v164 & int32(3)
													if v169 == int32(0) {
														base.MemoryFill(m, v164, int32(0), int32(224))
													} else {
														v176 = int32(4) - v169
														if v176 != 0 {
															base.MemoryFill(m, v164, int32(0), v176)
														} else {
														}
														v179 = v164 + v176
														v180 = int32(0)
														base.MemoryFill(m, v179, v180, int32(220))
														if v169 == v180 {
														} else {
															if v169 == int32(0) {
															} else {
																base.MemoryFill(m, v179+int32(220), int32(0), v169)
															}
														}
													}
													v193 = base.AtomicFence(m)
												} else {
												}
												if v162 != 0 {
													v633 = v162
												} else {
													v198 = v14 + int32(368)
													v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
													if v198 == int32(0) {
														v228 = int32(-173)
													} else {
														v208 = int32(0)
														base.MemoryFill(m, v198-int32(-64), v208, int32(160))
														v211, v211__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
														base.Simd_p_v128_store(m, v198, int32(48), v211, v211__h)
														v214, v214__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
														base.Simd_p_v128_store(m, v198, int32(32), v214, v214__h)
														v217, v217__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
														base.Simd_p_v128_store(m, v198, int32(16), v217, v217__h)
														v220, v220__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
														base.Simd_p_v128_store(m, v198, v208, v220, v220__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 216, 4))) = v201
														v224, v224__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v198, int32(200), v224, v224__h)
														v228 = v208
													}
													v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
													v231 = v229 & int32(248)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v231)
													v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))))
													v237 = v233&int32(63) | int32(64)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))) = uint8(v237)
													if v228 != 0 {
														v277 = v228
														v279 = v14 + int32(368)
														if v279 != 0 {
															v282 = base.AtomicFence(m)
															v284 = v279 & int32(3)
															if v284 == int32(0) {
																base.MemoryFill(m, v279, int32(0), int32(224))
															} else {
																v291 = int32(4) - v284
																if v291 != 0 {
																	base.MemoryFill(m, v279, int32(0), v291)
																} else {
																}
																v294 = v279 + v291
																v295 = int32(0)
																base.MemoryFill(m, v294, v295, int32(220))
																if v284 == v295 {
																} else {
																	if v284 == int32(0) {
																	} else {
																		base.MemoryFill(m, v294+int32(220), int32(0), v284)
																	}
																}
															}
															v308 = base.AtomicFence(m)
														} else {
														}
														v633 = v277
													} else {
														if base.Ui32(v6) <= base.Ui32(int32(1)) {
															v245 = F_wc_Sha512Update(m, v14+int32(368), int32(15956608), int32(32))
															mBase = m.M
															if v245 != 0 {
																v277 = v245
																v279 = v14 + int32(368)
																if v279 != 0 {
																	v282 = base.AtomicFence(m)
																	v284 = v279 & int32(3)
																	if v284 == int32(0) {
																		base.MemoryFill(m, v279, int32(0), int32(224))
																	} else {
																		v291 = int32(4) - v284
																		if v291 != 0 {
																			base.MemoryFill(m, v279, int32(0), v291)
																		} else {
																		}
																		v294 = v279 + v291
																		v295 = int32(0)
																		base.MemoryFill(m, v294, v295, int32(220))
																		if v284 == v295 {
																		} else {
																			if v284 == int32(0) {
																			} else {
																				base.MemoryFill(m, v294+int32(220), int32(0), v284)
																			}
																		}
																	}
																	v308 = base.AtomicFence(m)
																} else {
																}
																v633 = v277
															} else {
																v251 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(367), int32(1))
																mBase = m.M
																if v251 != 0 {
																	v277 = v251
																	v279 = v14 + int32(368)
																	if v279 != 0 {
																		v282 = base.AtomicFence(m)
																		v284 = v279 & int32(3)
																		if v284 == int32(0) {
																			base.MemoryFill(m, v279, int32(0), int32(224))
																		} else {
																			v291 = int32(4) - v284
																			if v291 != 0 {
																				base.MemoryFill(m, v279, int32(0), v291)
																			} else {
																			}
																			v294 = v279 + v291
																			v295 = int32(0)
																			base.MemoryFill(m, v294, v295, int32(220))
																			if v284 == v295 {
																			} else {
																				if v284 == int32(0) {
																				} else {
																					base.MemoryFill(m, v294+int32(220), int32(0), v284)
																				}
																			}
																		}
																		v308 = base.AtomicFence(m)
																	} else {
																	}
																	v633 = v277
																} else {
																	v257 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(366), int32(1))
																	mBase = m.M
																	if l6 == int32(0) {
																		v264 = v257
																	} else {
																		if v257 != 0 {
																			v264 = v257
																		} else {
																			v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 366, 1))))
																			v263 = F_wc_Sha512Update(m, v14+int32(368), l6, v262)
																			mBase = m.M
																			v264 = v263
																		}
																	}
																	if v264 != 0 {
																		v277 = v264
																		v279 = v14 + int32(368)
																		if v279 != 0 {
																			v282 = base.AtomicFence(m)
																			v284 = v279 & int32(3)
																			if v284 == int32(0) {
																				base.MemoryFill(m, v279, int32(0), int32(224))
																			} else {
																				v291 = int32(4) - v284
																				if v291 != 0 {
																					base.MemoryFill(m, v279, int32(0), v291)
																				} else {
																				}
																				v294 = v279 + v291
																				v295 = int32(0)
																				base.MemoryFill(m, v294, v295, int32(220))
																				if v284 == v295 {
																				} else {
																					if v284 == int32(0) {
																					} else {
																						base.MemoryFill(m, v294+int32(220), int32(0), v284)
																					}
																				}
																			}
																			v308 = base.AtomicFence(m)
																		} else {
																		}
																		v633 = v277
																	} else {
																		v268 = int32(32)
																		v271 = F_wc_Sha512Update(m, v14+int32(368), v14+v268, v268)
																		mBase = m.M
																		if v271 != 0 {
																			v277 = v271
																			v279 = v14 + int32(368)
																			if v279 != 0 {
																				v282 = base.AtomicFence(m)
																				v284 = v279 & int32(3)
																				if v284 == int32(0) {
																					base.MemoryFill(m, v279, int32(0), int32(224))
																				} else {
																					v291 = int32(4) - v284
																					if v291 != 0 {
																						base.MemoryFill(m, v279, int32(0), v291)
																					} else {
																					}
																					v294 = v279 + v291
																					v295 = int32(0)
																					base.MemoryFill(m, v294, v295, int32(220))
																					if v284 == v295 {
																					} else {
																						if v284 == int32(0) {
																						} else {
																							base.MemoryFill(m, v294+int32(220), int32(0), v284)
																						}
																					}
																				}
																				v308 = base.AtomicFence(m)
																			} else {
																			}
																			v633 = v277
																		} else {
																			v274 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																			mBase = m.M
																			if v274 == int32(0) {
																				v313 = v14 + int32(368)
																				v315 = v14 + int32(128)
																				v317 = int32(-173)
																				if v313 == int32(0) {
																					v357 = v317
																				} else {
																					if v315 == int32(0) {
																						v357 = v317
																					} else {
																						v322 = F_Sha512Final(m, v313)
																						mBase = m.M
																						if v322 != 0 {
																							v357 = v322
																						} else {
																							v323 = int32(48)
																							v327 = int32(32)
																							v331 = int32(16)
																							v335 = int32(0)
																							v339, v339__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																							v342, v342__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																							v345, v345__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																							v348, v348__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																							v324, v324__h, v328, v328__h, v332, v332__h, v336, v336__h = base.Simd_p_fx513(m, v313, v323, v315, v327, v331, v335, v339, v339__h, v342, v342__h, v345, v345__h, v348, v348__h)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 192, 4))) = v335
																							v354, v354__h = 0x0, 0x0
																							base.Simd_p_v128_store(m, v313, int32(200), v354, v354__h)
																							v357 = v335
																						}
																					}
																				}
																				v359 = v14 + int32(368)
																				if v359 != 0 {
																					v362 = base.AtomicFence(m)
																					v364 = v359 & int32(3)
																					if v364 == int32(0) {
																						base.MemoryFill(m, v359, int32(0), int32(224))
																					} else {
																						v371 = int32(4) - v364
																						if v371 != 0 {
																							base.MemoryFill(m, v359, int32(0), v371)
																						} else {
																						}
																						v374 = v359 + v371
																						v375 = int32(0)
																						base.MemoryFill(m, v374, v375, int32(220))
																						if v364 == v375 {
																						} else {
																							if v364 == int32(0) {
																							} else {
																								base.MemoryFill(m, v374+int32(220), int32(0), v364)
																							}
																						}
																					}
																					v388 = base.AtomicFence(m)
																				} else {
																				}
																				if v357 != 0 {
																					v633 = v357
																				} else {
																					v393 = v14 + int32(128)
																					F_sc_reduce(m, v393)
																					mBase = m.M
																					v396 = v14 + int32(204)
																					F_ge_scalarmult_base(m, v396, v393)
																					mBase = m.M
																					v403 = m.G0
																					v404 = int32(144)
																					v405 = v403 - v404
																					m.G0 = v405
																					v408 = v405 + int32(96)
																					F_fe_invert(m, v408, v14+int32(284))
																					mBase = m.M
																					v413 = v405 + int32(48)
																					F_fe_mul(m, v413, v396, v408)
																					mBase = m.M
																					F_fe_mul(m, v405, v14+int32(244), v408)
																					mBase = m.M
																					F_fe_tobytes(m, l2, v405)
																					mBase = m.M
																					v425 = F_fe_isnegative(m, v413)
																					mBase = m.M
																					v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
																					v429 = v425<<(uint(int32(7))%32) ^ v428
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))) = uint8(v429)
																					m.G0 = v405 + v404
																					v435 = v14 + int32(368)
																					v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
																					if v435 == int32(0) {
																						v465 = int32(-173)
																					} else {
																						v445 = int32(0)
																						base.MemoryFill(m, v435-int32(-64), v445, int32(160))
																						v448, v448__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																						base.Simd_p_v128_store(m, v435, int32(48), v448, v448__h)
																						v451, v451__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																						base.Simd_p_v128_store(m, v435, int32(32), v451, v451__h)
																						v454, v454__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																						base.Simd_p_v128_store(m, v435, int32(16), v454, v454__h)
																						v457, v457__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																						base.Simd_p_v128_store(m, v435, v445, v457, v457__h)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 216, 4))) = v438
																						v461, v461__h = 0x0, 0x0
																						base.Simd_p_v128_store(m, v435, int32(200), v461, v461__h)
																						v465 = v445
																					}
																					if v465 != 0 {
																						v507 = v465
																						v509 = v14 + int32(368)
																						if v509 != 0 {
																							v512 = base.AtomicFence(m)
																							v514 = v509 & int32(3)
																							if v514 == int32(0) {
																								base.MemoryFill(m, v509, int32(0), int32(224))
																							} else {
																								v521 = int32(4) - v514
																								if v521 != 0 {
																									base.MemoryFill(m, v509, int32(0), v521)
																								} else {
																								}
																								v524 = v509 + v521
																								v525 = int32(0)
																								base.MemoryFill(m, v524, v525, int32(220))
																								if v514 == v525 {
																								} else {
																									if v514 == int32(0) {
																									} else {
																										base.MemoryFill(m, v524+int32(220), int32(0), v514)
																									}
																								}
																							}
																							v538 = base.AtomicFence(m)
																						} else {
																						}
																						v633 = v507
																					} else {
																						v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 367, 1))))
																						if base.Ui32(v466) <= base.Ui32(int32(1)) {
																							v473 = F_wc_Sha512Update(m, v14+int32(368), int32(15956608), int32(32))
																							mBase = m.M
																							if v473 != 0 {
																								v507 = v473
																								v509 = v14 + int32(368)
																								if v509 != 0 {
																									v512 = base.AtomicFence(m)
																									v514 = v509 & int32(3)
																									if v514 == int32(0) {
																										base.MemoryFill(m, v509, int32(0), int32(224))
																									} else {
																										v521 = int32(4) - v514
																										if v521 != 0 {
																											base.MemoryFill(m, v509, int32(0), v521)
																										} else {
																										}
																										v524 = v509 + v521
																										v525 = int32(0)
																										base.MemoryFill(m, v524, v525, int32(220))
																										if v514 == v525 {
																										} else {
																											if v514 == int32(0) {
																											} else {
																												base.MemoryFill(m, v524+int32(220), int32(0), v514)
																											}
																										}
																									}
																									v538 = base.AtomicFence(m)
																								} else {
																								}
																								v633 = v507
																							} else {
																								v479 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(367), int32(1))
																								mBase = m.M
																								if v479 != 0 {
																									v507 = v479
																									v509 = v14 + int32(368)
																									if v509 != 0 {
																										v512 = base.AtomicFence(m)
																										v514 = v509 & int32(3)
																										if v514 == int32(0) {
																											base.MemoryFill(m, v509, int32(0), int32(224))
																										} else {
																											v521 = int32(4) - v514
																											if v521 != 0 {
																												base.MemoryFill(m, v509, int32(0), v521)
																											} else {
																											}
																											v524 = v509 + v521
																											v525 = int32(0)
																											base.MemoryFill(m, v524, v525, int32(220))
																											if v514 == v525 {
																											} else {
																												if v514 == int32(0) {
																												} else {
																													base.MemoryFill(m, v524+int32(220), int32(0), v514)
																												}
																											}
																										}
																										v538 = base.AtomicFence(m)
																									} else {
																									}
																									v633 = v507
																								} else {
																									v485 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(366), int32(1))
																									mBase = m.M
																									if l6 == int32(0) {
																										v492 = v485
																									} else {
																										if v485 != 0 {
																											v492 = v485
																										} else {
																											v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 366, 1))))
																											v491 = F_wc_Sha512Update(m, v14+int32(368), l6, v490)
																											mBase = m.M
																											v492 = v491
																										}
																									}
																									if v492 != 0 {
																										v507 = v492
																										v509 = v14 + int32(368)
																										if v509 != 0 {
																											v512 = base.AtomicFence(m)
																											v514 = v509 & int32(3)
																											if v514 == int32(0) {
																												base.MemoryFill(m, v509, int32(0), int32(224))
																											} else {
																												v521 = int32(4) - v514
																												if v521 != 0 {
																													base.MemoryFill(m, v509, int32(0), v521)
																												} else {
																												}
																												v524 = v509 + v521
																												v525 = int32(0)
																												base.MemoryFill(m, v524, v525, int32(220))
																												if v514 == v525 {
																												} else {
																													if v514 == int32(0) {
																													} else {
																														base.MemoryFill(m, v524+int32(220), int32(0), v514)
																													}
																												}
																											}
																											v538 = base.AtomicFence(m)
																										} else {
																										}
																										v633 = v507
																									} else {
																										v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																										mBase = m.M
																										if v497 != 0 {
																											v507 = v497
																											v509 = v14 + int32(368)
																											if v509 != 0 {
																												v512 = base.AtomicFence(m)
																												v514 = v509 & int32(3)
																												if v514 == int32(0) {
																													base.MemoryFill(m, v509, int32(0), int32(224))
																												} else {
																													v521 = int32(4) - v514
																													if v521 != 0 {
																														base.MemoryFill(m, v509, int32(0), v521)
																													} else {
																													}
																													v524 = v509 + v521
																													v525 = int32(0)
																													base.MemoryFill(m, v524, v525, int32(220))
																													if v514 == v525 {
																													} else {
																														if v514 == int32(0) {
																														} else {
																															base.MemoryFill(m, v524+int32(220), int32(0), v514)
																														}
																													}
																												}
																												v538 = base.AtomicFence(m)
																											} else {
																											}
																											v633 = v507
																										} else {
																											v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																											mBase = m.M
																											if v501 != 0 {
																												v507 = v501
																												v509 = v14 + int32(368)
																												if v509 != 0 {
																													v512 = base.AtomicFence(m)
																													v514 = v509 & int32(3)
																													if v514 == int32(0) {
																														base.MemoryFill(m, v509, int32(0), int32(224))
																													} else {
																														v521 = int32(4) - v514
																														if v521 != 0 {
																															base.MemoryFill(m, v509, int32(0), v521)
																														} else {
																														}
																														v524 = v509 + v521
																														v525 = int32(0)
																														base.MemoryFill(m, v524, v525, int32(220))
																														if v514 == v525 {
																														} else {
																															if v514 == int32(0) {
																															} else {
																																base.MemoryFill(m, v524+int32(220), int32(0), v514)
																															}
																														}
																													}
																													v538 = base.AtomicFence(m)
																												} else {
																												}
																												v633 = v507
																											} else {
																												v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																												mBase = m.M
																												if v504 == int32(0) {
																													v543 = v14 + int32(368)
																													v545 = v14 - int32(-64)
																													v547 = int32(-173)
																													if v543 == int32(0) {
																														v587 = v547
																													} else {
																														if v545 == int32(0) {
																															v587 = v547
																														} else {
																															v552 = F_Sha512Final(m, v543)
																															mBase = m.M
																															if v552 != 0 {
																																v587 = v552
																															} else {
																																v553 = int32(48)
																																v557 = int32(32)
																																v561 = int32(16)
																																v565 = int32(0)
																																v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																																v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																																v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																																v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																																v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																																v584, v584__h = 0x0, 0x0
																																base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																																v587 = v565
																															}
																														}
																													}
																													v589 = v14 + int32(368)
																													if v589 != 0 {
																														v592 = base.AtomicFence(m)
																														v594 = v589 & int32(3)
																														if v594 == int32(0) {
																															base.MemoryFill(m, v589, int32(0), int32(224))
																														} else {
																															v601 = int32(4) - v594
																															if v601 != 0 {
																																base.MemoryFill(m, v589, int32(0), v601)
																															} else {
																															}
																															v604 = v589 + v601
																															v605 = int32(0)
																															base.MemoryFill(m, v604, v605, int32(220))
																															if v594 == v605 {
																															} else {
																																if v594 == int32(0) {
																																} else {
																																	base.MemoryFill(m, v604+int32(220), int32(0), v594)
																																}
																															}
																														}
																														v618 = base.AtomicFence(m)
																													} else {
																													}
																													if v587 != 0 {
																														v633 = v587
																													} else {
																														v623 = v14 - int32(-64)
																														F_sc_reduce(m, v623)
																														mBase = m.M
																														F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																														mBase = m.M
																														v633 = int32(0)
																													}
																												} else {
																													v507 = v504
																													v509 = v14 + int32(368)
																													if v509 != 0 {
																														v512 = base.AtomicFence(m)
																														v514 = v509 & int32(3)
																														if v514 == int32(0) {
																															base.MemoryFill(m, v509, int32(0), int32(224))
																														} else {
																															v521 = int32(4) - v514
																															if v521 != 0 {
																																base.MemoryFill(m, v509, int32(0), v521)
																															} else {
																															}
																															v524 = v509 + v521
																															v525 = int32(0)
																															base.MemoryFill(m, v524, v525, int32(220))
																															if v514 == v525 {
																															} else {
																																if v514 == int32(0) {
																																} else {
																																	base.MemoryFill(m, v524+int32(220), int32(0), v514)
																																}
																															}
																														}
																														v538 = base.AtomicFence(m)
																													} else {
																													}
																													v633 = v507
																												}
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																							mBase = m.M
																							if v497 != 0 {
																								v507 = v497
																								v509 = v14 + int32(368)
																								if v509 != 0 {
																									v512 = base.AtomicFence(m)
																									v514 = v509 & int32(3)
																									if v514 == int32(0) {
																										base.MemoryFill(m, v509, int32(0), int32(224))
																									} else {
																										v521 = int32(4) - v514
																										if v521 != 0 {
																											base.MemoryFill(m, v509, int32(0), v521)
																										} else {
																										}
																										v524 = v509 + v521
																										v525 = int32(0)
																										base.MemoryFill(m, v524, v525, int32(220))
																										if v514 == v525 {
																										} else {
																											if v514 == int32(0) {
																											} else {
																												base.MemoryFill(m, v524+int32(220), int32(0), v514)
																											}
																										}
																									}
																									v538 = base.AtomicFence(m)
																								} else {
																								}
																								v633 = v507
																							} else {
																								v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																								mBase = m.M
																								if v501 != 0 {
																									v507 = v501
																									v509 = v14 + int32(368)
																									if v509 != 0 {
																										v512 = base.AtomicFence(m)
																										v514 = v509 & int32(3)
																										if v514 == int32(0) {
																											base.MemoryFill(m, v509, int32(0), int32(224))
																										} else {
																											v521 = int32(4) - v514
																											if v521 != 0 {
																												base.MemoryFill(m, v509, int32(0), v521)
																											} else {
																											}
																											v524 = v509 + v521
																											v525 = int32(0)
																											base.MemoryFill(m, v524, v525, int32(220))
																											if v514 == v525 {
																											} else {
																												if v514 == int32(0) {
																												} else {
																													base.MemoryFill(m, v524+int32(220), int32(0), v514)
																												}
																											}
																										}
																										v538 = base.AtomicFence(m)
																									} else {
																									}
																									v633 = v507
																								} else {
																									v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																									mBase = m.M
																									if v504 == int32(0) {
																										v543 = v14 + int32(368)
																										v545 = v14 - int32(-64)
																										v547 = int32(-173)
																										if v543 == int32(0) {
																											v587 = v547
																										} else {
																											if v545 == int32(0) {
																												v587 = v547
																											} else {
																												v552 = F_Sha512Final(m, v543)
																												mBase = m.M
																												if v552 != 0 {
																													v587 = v552
																												} else {
																													v553 = int32(48)
																													v557 = int32(32)
																													v561 = int32(16)
																													v565 = int32(0)
																													v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																													v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																													v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																													v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																													v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																													v584, v584__h = 0x0, 0x0
																													base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																													v587 = v565
																												}
																											}
																										}
																										v589 = v14 + int32(368)
																										if v589 != 0 {
																											v592 = base.AtomicFence(m)
																											v594 = v589 & int32(3)
																											if v594 == int32(0) {
																												base.MemoryFill(m, v589, int32(0), int32(224))
																											} else {
																												v601 = int32(4) - v594
																												if v601 != 0 {
																													base.MemoryFill(m, v589, int32(0), v601)
																												} else {
																												}
																												v604 = v589 + v601
																												v605 = int32(0)
																												base.MemoryFill(m, v604, v605, int32(220))
																												if v594 == v605 {
																												} else {
																													if v594 == int32(0) {
																													} else {
																														base.MemoryFill(m, v604+int32(220), int32(0), v594)
																													}
																												}
																											}
																											v618 = base.AtomicFence(m)
																										} else {
																										}
																										if v587 != 0 {
																											v633 = v587
																										} else {
																											v623 = v14 - int32(-64)
																											F_sc_reduce(m, v623)
																											mBase = m.M
																											F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																											mBase = m.M
																											v633 = int32(0)
																										}
																									} else {
																										v507 = v504
																										v509 = v14 + int32(368)
																										if v509 != 0 {
																											v512 = base.AtomicFence(m)
																											v514 = v509 & int32(3)
																											if v514 == int32(0) {
																												base.MemoryFill(m, v509, int32(0), int32(224))
																											} else {
																												v521 = int32(4) - v514
																												if v521 != 0 {
																													base.MemoryFill(m, v509, int32(0), v521)
																												} else {
																												}
																												v524 = v509 + v521
																												v525 = int32(0)
																												base.MemoryFill(m, v524, v525, int32(220))
																												if v514 == v525 {
																												} else {
																													if v514 == int32(0) {
																													} else {
																														base.MemoryFill(m, v524+int32(220), int32(0), v514)
																													}
																												}
																											}
																											v538 = base.AtomicFence(m)
																										} else {
																										}
																										v633 = v507
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v277 = v274
																				v279 = v14 + int32(368)
																				if v279 != 0 {
																					v282 = base.AtomicFence(m)
																					v284 = v279 & int32(3)
																					if v284 == int32(0) {
																						base.MemoryFill(m, v279, int32(0), int32(224))
																					} else {
																						v291 = int32(4) - v284
																						if v291 != 0 {
																							base.MemoryFill(m, v279, int32(0), v291)
																						} else {
																						}
																						v294 = v279 + v291
																						v295 = int32(0)
																						base.MemoryFill(m, v294, v295, int32(220))
																						if v284 == v295 {
																						} else {
																							if v284 == int32(0) {
																							} else {
																								base.MemoryFill(m, v294+int32(220), int32(0), v284)
																							}
																						}
																					}
																					v308 = base.AtomicFence(m)
																				} else {
																				}
																				v633 = v277
																			}
																		}
																	}
																}
															}
														} else {
															v268 = int32(32)
															v271 = F_wc_Sha512Update(m, v14+int32(368), v14+v268, v268)
															mBase = m.M
															if v271 != 0 {
																v277 = v271
																v279 = v14 + int32(368)
																if v279 != 0 {
																	v282 = base.AtomicFence(m)
																	v284 = v279 & int32(3)
																	if v284 == int32(0) {
																		base.MemoryFill(m, v279, int32(0), int32(224))
																	} else {
																		v291 = int32(4) - v284
																		if v291 != 0 {
																			base.MemoryFill(m, v279, int32(0), v291)
																		} else {
																		}
																		v294 = v279 + v291
																		v295 = int32(0)
																		base.MemoryFill(m, v294, v295, int32(220))
																		if v284 == v295 {
																		} else {
																			if v284 == int32(0) {
																			} else {
																				base.MemoryFill(m, v294+int32(220), int32(0), v284)
																			}
																		}
																	}
																	v308 = base.AtomicFence(m)
																} else {
																}
																v633 = v277
															} else {
																v274 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																mBase = m.M
																if v274 == int32(0) {
																	v313 = v14 + int32(368)
																	v315 = v14 + int32(128)
																	v317 = int32(-173)
																	if v313 == int32(0) {
																		v357 = v317
																	} else {
																		if v315 == int32(0) {
																			v357 = v317
																		} else {
																			v322 = F_Sha512Final(m, v313)
																			mBase = m.M
																			if v322 != 0 {
																				v357 = v322
																			} else {
																				v323 = int32(48)
																				v327 = int32(32)
																				v331 = int32(16)
																				v335 = int32(0)
																				v339, v339__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																				v342, v342__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																				v345, v345__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																				v348, v348__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																				v324, v324__h, v328, v328__h, v332, v332__h, v336, v336__h = base.Simd_p_fx513(m, v313, v323, v315, v327, v331, v335, v339, v339__h, v342, v342__h, v345, v345__h, v348, v348__h)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 192, 4))) = v335
																				v354, v354__h = 0x0, 0x0
																				base.Simd_p_v128_store(m, v313, int32(200), v354, v354__h)
																				v357 = v335
																			}
																		}
																	}
																	v359 = v14 + int32(368)
																	if v359 != 0 {
																		v362 = base.AtomicFence(m)
																		v364 = v359 & int32(3)
																		if v364 == int32(0) {
																			base.MemoryFill(m, v359, int32(0), int32(224))
																		} else {
																			v371 = int32(4) - v364
																			if v371 != 0 {
																				base.MemoryFill(m, v359, int32(0), v371)
																			} else {
																			}
																			v374 = v359 + v371
																			v375 = int32(0)
																			base.MemoryFill(m, v374, v375, int32(220))
																			if v364 == v375 {
																			} else {
																				if v364 == int32(0) {
																				} else {
																					base.MemoryFill(m, v374+int32(220), int32(0), v364)
																				}
																			}
																		}
																		v388 = base.AtomicFence(m)
																	} else {
																	}
																	if v357 != 0 {
																		v633 = v357
																	} else {
																		v393 = v14 + int32(128)
																		F_sc_reduce(m, v393)
																		mBase = m.M
																		v396 = v14 + int32(204)
																		F_ge_scalarmult_base(m, v396, v393)
																		mBase = m.M
																		v403 = m.G0
																		v404 = int32(144)
																		v405 = v403 - v404
																		m.G0 = v405
																		v408 = v405 + int32(96)
																		F_fe_invert(m, v408, v14+int32(284))
																		mBase = m.M
																		v413 = v405 + int32(48)
																		F_fe_mul(m, v413, v396, v408)
																		mBase = m.M
																		F_fe_mul(m, v405, v14+int32(244), v408)
																		mBase = m.M
																		F_fe_tobytes(m, l2, v405)
																		mBase = m.M
																		v425 = F_fe_isnegative(m, v413)
																		mBase = m.M
																		v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))))
																		v429 = v425<<(uint(int32(7))%32) ^ v428
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 1))) = uint8(v429)
																		m.G0 = v405 + v404
																		v435 = v14 + int32(368)
																		v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(100))), 0, 4)))
																		if v435 == int32(0) {
																			v465 = int32(-173)
																		} else {
																			v445 = int32(0)
																			base.MemoryFill(m, v435-int32(-64), v445, int32(160))
																			v448, v448__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																			base.Simd_p_v128_store(m, v435, int32(48), v448, v448__h)
																			v451, v451__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																			base.Simd_p_v128_store(m, v435, int32(32), v451, v451__h)
																			v454, v454__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																			base.Simd_p_v128_store(m, v435, int32(16), v454, v454__h)
																			v457, v457__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																			base.Simd_p_v128_store(m, v435, v445, v457, v457__h)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 216, 4))) = v438
																			v461, v461__h = 0x0, 0x0
																			base.Simd_p_v128_store(m, v435, int32(200), v461, v461__h)
																			v465 = v445
																		}
																		if v465 != 0 {
																			v507 = v465
																			v509 = v14 + int32(368)
																			if v509 != 0 {
																				v512 = base.AtomicFence(m)
																				v514 = v509 & int32(3)
																				if v514 == int32(0) {
																					base.MemoryFill(m, v509, int32(0), int32(224))
																				} else {
																					v521 = int32(4) - v514
																					if v521 != 0 {
																						base.MemoryFill(m, v509, int32(0), v521)
																					} else {
																					}
																					v524 = v509 + v521
																					v525 = int32(0)
																					base.MemoryFill(m, v524, v525, int32(220))
																					if v514 == v525 {
																					} else {
																						if v514 == int32(0) {
																						} else {
																							base.MemoryFill(m, v524+int32(220), int32(0), v514)
																						}
																					}
																				}
																				v538 = base.AtomicFence(m)
																			} else {
																			}
																			v633 = v507
																		} else {
																			v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 367, 1))))
																			if base.Ui32(v466) <= base.Ui32(int32(1)) {
																				v473 = F_wc_Sha512Update(m, v14+int32(368), int32(15956608), int32(32))
																				mBase = m.M
																				if v473 != 0 {
																					v507 = v473
																					v509 = v14 + int32(368)
																					if v509 != 0 {
																						v512 = base.AtomicFence(m)
																						v514 = v509 & int32(3)
																						if v514 == int32(0) {
																							base.MemoryFill(m, v509, int32(0), int32(224))
																						} else {
																							v521 = int32(4) - v514
																							if v521 != 0 {
																								base.MemoryFill(m, v509, int32(0), v521)
																							} else {
																							}
																							v524 = v509 + v521
																							v525 = int32(0)
																							base.MemoryFill(m, v524, v525, int32(220))
																							if v514 == v525 {
																							} else {
																								if v514 == int32(0) {
																								} else {
																									base.MemoryFill(m, v524+int32(220), int32(0), v514)
																								}
																							}
																						}
																						v538 = base.AtomicFence(m)
																					} else {
																					}
																					v633 = v507
																				} else {
																					v479 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(367), int32(1))
																					mBase = m.M
																					if v479 != 0 {
																						v507 = v479
																						v509 = v14 + int32(368)
																						if v509 != 0 {
																							v512 = base.AtomicFence(m)
																							v514 = v509 & int32(3)
																							if v514 == int32(0) {
																								base.MemoryFill(m, v509, int32(0), int32(224))
																							} else {
																								v521 = int32(4) - v514
																								if v521 != 0 {
																									base.MemoryFill(m, v509, int32(0), v521)
																								} else {
																								}
																								v524 = v509 + v521
																								v525 = int32(0)
																								base.MemoryFill(m, v524, v525, int32(220))
																								if v514 == v525 {
																								} else {
																									if v514 == int32(0) {
																									} else {
																										base.MemoryFill(m, v524+int32(220), int32(0), v514)
																									}
																								}
																							}
																							v538 = base.AtomicFence(m)
																						} else {
																						}
																						v633 = v507
																					} else {
																						v485 = F_wc_Sha512Update(m, v14+int32(368), v14+int32(366), int32(1))
																						mBase = m.M
																						if l6 == int32(0) {
																							v492 = v485
																						} else {
																							if v485 != 0 {
																								v492 = v485
																							} else {
																								v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 366, 1))))
																								v491 = F_wc_Sha512Update(m, v14+int32(368), l6, v490)
																								mBase = m.M
																								v492 = v491
																							}
																						}
																						if v492 != 0 {
																							v507 = v492
																							v509 = v14 + int32(368)
																							if v509 != 0 {
																								v512 = base.AtomicFence(m)
																								v514 = v509 & int32(3)
																								if v514 == int32(0) {
																									base.MemoryFill(m, v509, int32(0), int32(224))
																								} else {
																									v521 = int32(4) - v514
																									if v521 != 0 {
																										base.MemoryFill(m, v509, int32(0), v521)
																									} else {
																									}
																									v524 = v509 + v521
																									v525 = int32(0)
																									base.MemoryFill(m, v524, v525, int32(220))
																									if v514 == v525 {
																									} else {
																										if v514 == int32(0) {
																										} else {
																											base.MemoryFill(m, v524+int32(220), int32(0), v514)
																										}
																									}
																								}
																								v538 = base.AtomicFence(m)
																							} else {
																							}
																							v633 = v507
																						} else {
																							v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																							mBase = m.M
																							if v497 != 0 {
																								v507 = v497
																								v509 = v14 + int32(368)
																								if v509 != 0 {
																									v512 = base.AtomicFence(m)
																									v514 = v509 & int32(3)
																									if v514 == int32(0) {
																										base.MemoryFill(m, v509, int32(0), int32(224))
																									} else {
																										v521 = int32(4) - v514
																										if v521 != 0 {
																											base.MemoryFill(m, v509, int32(0), v521)
																										} else {
																										}
																										v524 = v509 + v521
																										v525 = int32(0)
																										base.MemoryFill(m, v524, v525, int32(220))
																										if v514 == v525 {
																										} else {
																											if v514 == int32(0) {
																											} else {
																												base.MemoryFill(m, v524+int32(220), int32(0), v514)
																											}
																										}
																									}
																									v538 = base.AtomicFence(m)
																								} else {
																								}
																								v633 = v507
																							} else {
																								v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																								mBase = m.M
																								if v501 != 0 {
																									v507 = v501
																									v509 = v14 + int32(368)
																									if v509 != 0 {
																										v512 = base.AtomicFence(m)
																										v514 = v509 & int32(3)
																										if v514 == int32(0) {
																											base.MemoryFill(m, v509, int32(0), int32(224))
																										} else {
																											v521 = int32(4) - v514
																											if v521 != 0 {
																												base.MemoryFill(m, v509, int32(0), v521)
																											} else {
																											}
																											v524 = v509 + v521
																											v525 = int32(0)
																											base.MemoryFill(m, v524, v525, int32(220))
																											if v514 == v525 {
																											} else {
																												if v514 == int32(0) {
																												} else {
																													base.MemoryFill(m, v524+int32(220), int32(0), v514)
																												}
																											}
																										}
																										v538 = base.AtomicFence(m)
																									} else {
																									}
																									v633 = v507
																								} else {
																									v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																									mBase = m.M
																									if v504 == int32(0) {
																										v543 = v14 + int32(368)
																										v545 = v14 - int32(-64)
																										v547 = int32(-173)
																										if v543 == int32(0) {
																											v587 = v547
																										} else {
																											if v545 == int32(0) {
																												v587 = v547
																											} else {
																												v552 = F_Sha512Final(m, v543)
																												mBase = m.M
																												if v552 != 0 {
																													v587 = v552
																												} else {
																													v553 = int32(48)
																													v557 = int32(32)
																													v561 = int32(16)
																													v565 = int32(0)
																													v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																													v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																													v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																													v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																													v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																													v584, v584__h = 0x0, 0x0
																													base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																													v587 = v565
																												}
																											}
																										}
																										v589 = v14 + int32(368)
																										if v589 != 0 {
																											v592 = base.AtomicFence(m)
																											v594 = v589 & int32(3)
																											if v594 == int32(0) {
																												base.MemoryFill(m, v589, int32(0), int32(224))
																											} else {
																												v601 = int32(4) - v594
																												if v601 != 0 {
																													base.MemoryFill(m, v589, int32(0), v601)
																												} else {
																												}
																												v604 = v589 + v601
																												v605 = int32(0)
																												base.MemoryFill(m, v604, v605, int32(220))
																												if v594 == v605 {
																												} else {
																													if v594 == int32(0) {
																													} else {
																														base.MemoryFill(m, v604+int32(220), int32(0), v594)
																													}
																												}
																											}
																											v618 = base.AtomicFence(m)
																										} else {
																										}
																										if v587 != 0 {
																											v633 = v587
																										} else {
																											v623 = v14 - int32(-64)
																											F_sc_reduce(m, v623)
																											mBase = m.M
																											F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																											mBase = m.M
																											v633 = int32(0)
																										}
																									} else {
																										v507 = v504
																										v509 = v14 + int32(368)
																										if v509 != 0 {
																											v512 = base.AtomicFence(m)
																											v514 = v509 & int32(3)
																											if v514 == int32(0) {
																												base.MemoryFill(m, v509, int32(0), int32(224))
																											} else {
																												v521 = int32(4) - v514
																												if v521 != 0 {
																													base.MemoryFill(m, v509, int32(0), v521)
																												} else {
																												}
																												v524 = v509 + v521
																												v525 = int32(0)
																												base.MemoryFill(m, v524, v525, int32(220))
																												if v514 == v525 {
																												} else {
																													if v514 == int32(0) {
																													} else {
																														base.MemoryFill(m, v524+int32(220), int32(0), v514)
																													}
																												}
																											}
																											v538 = base.AtomicFence(m)
																										} else {
																										}
																										v633 = v507
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v497 = F_wc_Sha512Update(m, v14+int32(368), l2, int32(32))
																				mBase = m.M
																				if v497 != 0 {
																					v507 = v497
																					v509 = v14 + int32(368)
																					if v509 != 0 {
																						v512 = base.AtomicFence(m)
																						v514 = v509 & int32(3)
																						if v514 == int32(0) {
																							base.MemoryFill(m, v509, int32(0), int32(224))
																						} else {
																							v521 = int32(4) - v514
																							if v521 != 0 {
																								base.MemoryFill(m, v509, int32(0), v521)
																							} else {
																							}
																							v524 = v509 + v521
																							v525 = int32(0)
																							base.MemoryFill(m, v524, v525, int32(220))
																							if v514 == v525 {
																							} else {
																								if v514 == int32(0) {
																								} else {
																									base.MemoryFill(m, v524+int32(220), int32(0), v514)
																								}
																							}
																						}
																						v538 = base.AtomicFence(m)
																					} else {
																					}
																					v633 = v507
																				} else {
																					v501 = F_wc_Sha512Update(m, v14+int32(368), l4, int32(32))
																					mBase = m.M
																					if v501 != 0 {
																						v507 = v501
																						v509 = v14 + int32(368)
																						if v509 != 0 {
																							v512 = base.AtomicFence(m)
																							v514 = v509 & int32(3)
																							if v514 == int32(0) {
																								base.MemoryFill(m, v509, int32(0), int32(224))
																							} else {
																								v521 = int32(4) - v514
																								if v521 != 0 {
																									base.MemoryFill(m, v509, int32(0), v521)
																								} else {
																								}
																								v524 = v509 + v521
																								v525 = int32(0)
																								base.MemoryFill(m, v524, v525, int32(220))
																								if v514 == v525 {
																								} else {
																									if v514 == int32(0) {
																									} else {
																										base.MemoryFill(m, v524+int32(220), int32(0), v514)
																									}
																								}
																							}
																							v538 = base.AtomicFence(m)
																						} else {
																						}
																						v633 = v507
																					} else {
																						v504 = F_wc_Sha512Update(m, v14+int32(368), l0, l1)
																						mBase = m.M
																						if v504 == int32(0) {
																							v543 = v14 + int32(368)
																							v545 = v14 - int32(-64)
																							v547 = int32(-173)
																							if v543 == int32(0) {
																								v587 = v547
																							} else {
																								if v545 == int32(0) {
																									v587 = v547
																								} else {
																									v552 = F_Sha512Final(m, v543)
																									mBase = m.M
																									if v552 != 0 {
																										v587 = v552
																									} else {
																										v553 = int32(48)
																										v557 = int32(32)
																										v561 = int32(16)
																										v565 = int32(0)
																										v569, v569__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
																										v572, v572__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
																										v575, v575__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
																										v578, v578__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
																										v554, v554__h, v558, v558__h, v562, v562__h, v566, v566__h = base.Simd_p_fx513(m, v543, v553, v545, v557, v561, v565, v569, v569__h, v572, v572__h, v575, v575__h, v578, v578__h)
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v565
																										v584, v584__h = 0x0, 0x0
																										base.Simd_p_v128_store(m, v543, int32(200), v584, v584__h)
																										v587 = v565
																									}
																								}
																							}
																							v589 = v14 + int32(368)
																							if v589 != 0 {
																								v592 = base.AtomicFence(m)
																								v594 = v589 & int32(3)
																								if v594 == int32(0) {
																									base.MemoryFill(m, v589, int32(0), int32(224))
																								} else {
																									v601 = int32(4) - v594
																									if v601 != 0 {
																										base.MemoryFill(m, v589, int32(0), v601)
																									} else {
																									}
																									v604 = v589 + v601
																									v605 = int32(0)
																									base.MemoryFill(m, v604, v605, int32(220))
																									if v594 == v605 {
																									} else {
																										if v594 == int32(0) {
																										} else {
																											base.MemoryFill(m, v604+int32(220), int32(0), v594)
																										}
																									}
																								}
																								v618 = base.AtomicFence(m)
																							} else {
																							}
																							if v587 != 0 {
																								v633 = v587
																							} else {
																								v623 = v14 - int32(-64)
																								F_sc_reduce(m, v623)
																								mBase = m.M
																								F_sc_muladd(m, l2+int32(32), v623, v14, v14+int32(128))
																								mBase = m.M
																								v633 = int32(0)
																							}
																						} else {
																							v507 = v504
																							v509 = v14 + int32(368)
																							if v509 != 0 {
																								v512 = base.AtomicFence(m)
																								v514 = v509 & int32(3)
																								if v514 == int32(0) {
																									base.MemoryFill(m, v509, int32(0), int32(224))
																								} else {
																									v521 = int32(4) - v514
																									if v521 != 0 {
																										base.MemoryFill(m, v509, int32(0), v521)
																									} else {
																									}
																									v524 = v509 + v521
																									v525 = int32(0)
																									base.MemoryFill(m, v524, v525, int32(220))
																									if v514 == v525 {
																									} else {
																										if v514 == int32(0) {
																										} else {
																											base.MemoryFill(m, v524+int32(220), int32(0), v514)
																										}
																									}
																								}
																								v538 = base.AtomicFence(m)
																							} else {
																							}
																							v633 = v507
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v277 = v274
																	v279 = v14 + int32(368)
																	if v279 != 0 {
																		v282 = base.AtomicFence(m)
																		v284 = v279 & int32(3)
																		if v284 == int32(0) {
																			base.MemoryFill(m, v279, int32(0), int32(224))
																		} else {
																			v291 = int32(4) - v284
																			if v291 != 0 {
																				base.MemoryFill(m, v279, int32(0), v291)
																			} else {
																			}
																			v294 = v279 + v291
																			v295 = int32(0)
																			base.MemoryFill(m, v294, v295, int32(220))
																			if v284 == v295 {
																			} else {
																				if v284 == int32(0) {
																				} else {
																					base.MemoryFill(m, v294+int32(220), int32(0), v284)
																				}
																			}
																		}
																		v308 = base.AtomicFence(m)
																	} else {
																	}
																	v633 = v277
																}
															}
														}
													}
												}
											}
										}
										v634 = base.AtomicFence(m)
										v635, v635__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v14, int32(48), v635, v635__h)
										base.Simd_p_v128_store(m, v14, int32(32), v11, v11__h)
										base.Simd_p_v128_store(m, v14, int32(16), v11, v11__h)
										base.Simd_p_v128_store(m, v14, int32(0), v11, v11__h)
										v644 = base.AtomicFence(m)
										base.Simd_p_v128_store(m, v14, int32(176), v11, v11__h)
										base.Simd_p_v128_store(m, v14, int32(160), v11, v11__h)
										base.Simd_p_v128_store(m, v14, int32(144), v11, v11__h)
										base.Simd_p_v128_store(m, v14, int32(128), v11, v11__h)
										v653 = base.AtomicFence(m)
										v655 = v633
									}
								}
							} else {
								v655 = int32(-279)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v14 + int32(592)
	return v655
}
