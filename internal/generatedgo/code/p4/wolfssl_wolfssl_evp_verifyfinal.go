package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_VerifyFinal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = l1
	if l0 == v5 {
		v482 = v5
		m.G0 = v9 + int32(96)
		return v482
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v15 != 0 {
			v28 = int32(8796163)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v19 = v17 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v19) {
				v28 = int32(0)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19<<(uint(int32(2))%32)+int32(18534248))), 0, 4)))
				v28 = v26
			}
		}
		v29 = int32(0)
		if v28 == v29 {
			v111 = v29
		} else {
			v36 = F_strcmp(m, v28, int32(8811604))
			mBase = m.M
			if v36 == int32(0) {
				v109 = int32(18524560)
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				v111 = v110
			} else {
				v42 = F_strcmp(m, v28, int32(8817347))
				mBase = m.M
				if v42 == int32(0) {
					v109 = int32(18524572)
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
					v111 = v110
				} else {
					v48 = F_strcmp(m, v28, int32(8799805))
					mBase = m.M
					if v48 == int32(0) {
						v109 = int32(18524584)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
						v111 = v110
					} else {
						v54 = F_strcmp(m, v28, int32(8813221))
						mBase = m.M
						if v54 == int32(0) {
							v109 = int32(18524596)
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
							v111 = v110
						} else {
							v60 = F_strcmp(m, v28, int32(8810609))
							mBase = m.M
							if v60 == int32(0) {
								v109 = int32(18524608)
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
								v111 = v110
							} else {
								v66 = F_strcmp(m, v28, int32(8812810))
								mBase = m.M
								if v66 == int32(0) {
									v109 = int32(18524620)
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
									v111 = v110
								} else {
									v72 = F_strcmp(m, v28, int32(8816124))
									mBase = m.M
									if v72 == int32(0) {
										v109 = int32(18524632)
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
										v111 = v110
									} else {
										v78 = F_strcmp(m, v28, int32(8813249))
										mBase = m.M
										if v78 == int32(0) {
											v109 = int32(18524644)
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
											v111 = v110
										} else {
											v84 = F_strcmp(m, v28, int32(8810708))
											mBase = m.M
											if v84 == int32(0) {
												v109 = int32(18524656)
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
												v111 = v110
											} else {
												v90 = F_strcmp(m, v28, int32(8813240))
												mBase = m.M
												if v90 == int32(0) {
													v109 = int32(18524668)
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
													v111 = v110
												} else {
													v96 = F_strcmp(m, v28, int32(8810699))
													mBase = m.M
													if v96 == int32(0) {
														v109 = int32(18524680)
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
														v111 = v110
													} else {
														v102 = F_strcmp(m, v28, int32(8812829))
														mBase = m.M
														if v102 == int32(0) {
															v109 = int32(18524692)
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
															v111 = v110
														} else {
															v106 = F_strcmp(m, v28, int32(8816145))
															mBase = m.M
															if v106 != 0 {
																v111 = v29
															} else {
																v109 = int32(18524704)
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
																v111 = v110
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
			}
		}
		if base.Ui32(v111) < base.Ui32(int32(18)) {
			v118 = v9 + int32(16)
			v120 = v9 + int32(12)
			switch v111 - int32(3) {
			case 0:
				v124 = F_wc_Md5Final(m, l0, v118)
				mBase = m.M
				v125 = int32(0)
				v126 = base.B2i32(v124 == v125)
				if v120 == v125 {
					v187 = v126
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(16)
					v189 = v126
				}
			case 1:
				v131 = F_wc_ShaFinal(m, l0, v118)
				mBase = m.M
				v132 = int32(0)
				v133 = base.B2i32(v131 == v132)
				if v120 == v132 {
					v187 = v133
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(20)
					v189 = v133
				}
			case 2:
				v138 = F_wc_Sha224Final(m, l0, v118)
				mBase = m.M
				F_wc_Sha224Free(m, l0)
				mBase = m.M
				v140 = int32(0)
				v141 = base.B2i32(v138 == v140)
				if v120 == v140 {
					v187 = v141
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(28)
					v189 = v141
				}
			case 3:
				v146 = F_wc_Sha256Final(m, l0, v118)
				mBase = m.M
				F_wc_Sha224Free(m, l0)
				mBase = m.M
				v148 = int32(0)
				v149 = base.B2i32(v146 == v148)
				if v120 == v148 {
					v187 = v149
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(32)
					v189 = v149
				}
			case 4:
				v154 = F_wc_Sha384Final(m, l0, v118)
				mBase = m.M
				F_wc_Sha512Free(m, l0)
				mBase = m.M
				v156 = int32(0)
				v157 = base.B2i32(v154 == v156)
				if v120 == v156 {
					v187 = v157
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(48)
					v189 = v157
				}
			case 5:
				v162 = F_wc_Sha512Final(m, l0, v118)
				mBase = m.M
				F_wc_Sha512Free(m, l0)
				mBase = m.M
				v164 = int32(0)
				v165 = base.B2i32(v162 == v164)
				if v120 == v164 {
					v187 = v165
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(64)
					v189 = v165
				}
			default:
				v187 = int32(0)
				v189 = v187
			case 11, 12, 15, 16, 17:
				v187 = int32(-174)
				v189 = v187
			case 13:
				v170 = F_wc_Sha512_224Final(m, l0, v118)
				mBase = m.M
				F_wc_Sha512_224Free(m, l0)
				mBase = m.M
				v172 = int32(0)
				v173 = base.B2i32(v170 == v172)
				if v120 == v172 {
					v187 = v173
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(28)
					v189 = v173
				}
			case 14:
				v178 = F_wc_Sha512_256Final(m, l0, v118)
				mBase = m.M
				F_wc_Sha512_224Free(m, l0)
				mBase = m.M
				v180 = int32(0)
				v181 = base.B2i32(v178 == v180)
				if v120 == v180 {
					v187 = v181
					v189 = v187
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(32)
					v189 = v181
				}
			}
			if v189 <= int32(0) {
				v482 = v189
				m.G0 = v9 + int32(96)
				return v482
			} else {
				v192 = int32(0)
				v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				switch v193 - int32(16) {
				case 0:
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
					if v196 != 0 {
						v215 = int32(8796163)
						v216 = int32(0)
						if v215 == v216 {
							v298 = v216
						} else {
							v223 = F_strcmp(m, v215, int32(8811604))
							mBase = m.M
							if v223 == int32(0) {
								v296 = int32(18524560)
								v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
								v298 = v297
							} else {
								v229 = F_strcmp(m, v215, int32(8817347))
								mBase = m.M
								if v229 == int32(0) {
									v296 = int32(18524572)
									v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
									v298 = v297
								} else {
									v235 = F_strcmp(m, v215, int32(8799805))
									mBase = m.M
									if v235 == int32(0) {
										v296 = int32(18524584)
										v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
										v298 = v297
									} else {
										v241 = F_strcmp(m, v215, int32(8813221))
										mBase = m.M
										if v241 == int32(0) {
											v296 = int32(18524596)
											v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
											v298 = v297
										} else {
											v247 = F_strcmp(m, v215, int32(8810609))
											mBase = m.M
											if v247 == int32(0) {
												v296 = int32(18524608)
												v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
												v298 = v297
											} else {
												v253 = F_strcmp(m, v215, int32(8812810))
												mBase = m.M
												if v253 == int32(0) {
													v296 = int32(18524620)
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
													v298 = v297
												} else {
													v259 = F_strcmp(m, v215, int32(8816124))
													mBase = m.M
													if v259 == int32(0) {
														v296 = int32(18524632)
														v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
														v298 = v297
													} else {
														v265 = F_strcmp(m, v215, int32(8813249))
														mBase = m.M
														if v265 == int32(0) {
															v296 = int32(18524644)
															v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
															v298 = v297
														} else {
															v271 = F_strcmp(m, v215, int32(8810708))
															mBase = m.M
															if v271 == int32(0) {
																v296 = int32(18524656)
																v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																v298 = v297
															} else {
																v277 = F_strcmp(m, v215, int32(8813240))
																mBase = m.M
																if v277 == int32(0) {
																	v296 = int32(18524668)
																	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																	v298 = v297
																} else {
																	v283 = F_strcmp(m, v215, int32(8810699))
																	mBase = m.M
																	if v283 == int32(0) {
																		v296 = int32(18524680)
																		v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																		v298 = v297
																	} else {
																		v289 = F_strcmp(m, v215, int32(8812829))
																		mBase = m.M
																		if v289 == int32(0) {
																			v296 = int32(18524692)
																			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																			v298 = v297
																		} else {
																			v293 = F_strcmp(m, v215, int32(8816145))
																			mBase = m.M
																			if v293 != 0 {
																				v298 = v216
																			} else {
																				v296 = int32(18524704)
																				v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																				v298 = v297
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
							}
						}
						if v298 < int32(0) {
							v482 = v192
							m.G0 = v9 + int32(96)
							return v482
						} else {
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
							v307 = F_wolfSSL_RSA_verify_mgf(m, v298, v9+int32(16), v303, l1, l2, v304, int32(0), v298, int32(-1))
							mBase = m.M
							v310 = m.ExcPending
							if v310 != 0 {
								return int32(0)
							} else {
								v482 = v307
								m.G0 = v9 + int32(96)
								return v482
							}
						}
					} else {
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
						v200 = v198 - int32(3)
						if base.Ui32(int32(14)) < base.Ui32(v200) {
							v482 = v192
							m.G0 = v9 + int32(96)
							return v482
						} else {
							if int32(base.Ui32(int32(26559))>>(uint(v200)%32))&int32(1) == int32(0) {
								v482 = v192
								m.G0 = v9 + int32(96)
								return v482
							} else {
								v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200<<(uint(int32(2))%32)+int32(18533724))), 0, 4)))
								v215 = v213
								v216 = int32(0)
								if v215 == v216 {
									v298 = v216
								} else {
									v223 = F_strcmp(m, v215, int32(8811604))
									mBase = m.M
									if v223 == int32(0) {
										v296 = int32(18524560)
										v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
										v298 = v297
									} else {
										v229 = F_strcmp(m, v215, int32(8817347))
										mBase = m.M
										if v229 == int32(0) {
											v296 = int32(18524572)
											v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
											v298 = v297
										} else {
											v235 = F_strcmp(m, v215, int32(8799805))
											mBase = m.M
											if v235 == int32(0) {
												v296 = int32(18524584)
												v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
												v298 = v297
											} else {
												v241 = F_strcmp(m, v215, int32(8813221))
												mBase = m.M
												if v241 == int32(0) {
													v296 = int32(18524596)
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
													v298 = v297
												} else {
													v247 = F_strcmp(m, v215, int32(8810609))
													mBase = m.M
													if v247 == int32(0) {
														v296 = int32(18524608)
														v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
														v298 = v297
													} else {
														v253 = F_strcmp(m, v215, int32(8812810))
														mBase = m.M
														if v253 == int32(0) {
															v296 = int32(18524620)
															v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
															v298 = v297
														} else {
															v259 = F_strcmp(m, v215, int32(8816124))
															mBase = m.M
															if v259 == int32(0) {
																v296 = int32(18524632)
																v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																v298 = v297
															} else {
																v265 = F_strcmp(m, v215, int32(8813249))
																mBase = m.M
																if v265 == int32(0) {
																	v296 = int32(18524644)
																	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																	v298 = v297
																} else {
																	v271 = F_strcmp(m, v215, int32(8810708))
																	mBase = m.M
																	if v271 == int32(0) {
																		v296 = int32(18524656)
																		v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																		v298 = v297
																	} else {
																		v277 = F_strcmp(m, v215, int32(8813240))
																		mBase = m.M
																		if v277 == int32(0) {
																			v296 = int32(18524668)
																			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																			v298 = v297
																		} else {
																			v283 = F_strcmp(m, v215, int32(8810699))
																			mBase = m.M
																			if v283 == int32(0) {
																				v296 = int32(18524680)
																				v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																				v298 = v297
																			} else {
																				v289 = F_strcmp(m, v215, int32(8812829))
																				mBase = m.M
																				if v289 == int32(0) {
																					v296 = int32(18524692)
																					v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																					v298 = v297
																				} else {
																					v293 = F_strcmp(m, v215, int32(8816145))
																					mBase = m.M
																					if v293 != 0 {
																						v298 = v216
																					} else {
																						v296 = int32(18524704)
																						v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																						v298 = v297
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
									}
								}
								if v298 < int32(0) {
									v482 = v192
									m.G0 = v9 + int32(96)
									return v482
								} else {
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
									v307 = F_wolfSSL_RSA_verify_mgf(m, v298, v9+int32(16), v303, l1, l2, v304, int32(0), v298, int32(-1))
									mBase = m.M
									v310 = m.ExcPending
									if v310 != 0 {
										return int32(0)
									} else {
										v482 = v307
										m.G0 = v9 + int32(96)
										return v482
									}
								}
							}
						}
					}
				default:
					v482 = v192
					m.G0 = v9 + int32(96)
					return v482
				case 2:
					v314 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v9+int32(88), l2)
					mBase = m.M
					v315 = m.ExcPending
					if v315 != 0 {
						return int32(0)
					} else {
						if v314 == int32(0) {
							v482 = v192
							m.G0 = v9 + int32(96)
							return v482
						} else {
							v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
							v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v320 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = v320
							v322 = int32(-1)
							if v318 == v320 {
								v467 = v322
								v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
								if v468 != 0 {
									v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
									F_wolfSSL_Free(m, v468)
									mBase = m.M
									v471 = m.ExcPending
									if v471 != 0 {
										return int32(0)
									} else {
										v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
										if v472 != 0 {
											v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
											F_wolfSSL_Free(m, v472)
											mBase = m.M
											v475 = m.ExcPending
											if v475 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v314)
												mBase = m.M
												v477 = m.ExcPending
												if v477 != 0 {
													return int32(0)
												} else {
													v482 = v467
													m.G0 = v9 + int32(96)
													return v482
												}
											}
										} else {
											F_wolfSSL_Free(m, v314)
											mBase = m.M
											v477 = m.ExcPending
											if v477 != 0 {
												return int32(0)
											} else {
												v482 = v467
												m.G0 = v9 + int32(96)
												return v482
											}
										}
									}
								} else {
									v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
									if v472 != 0 {
										v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
										F_wolfSSL_Free(m, v472)
										mBase = m.M
										v475 = m.ExcPending
										if v475 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v314)
											mBase = m.M
											v477 = m.ExcPending
											if v477 != 0 {
												return int32(0)
											} else {
												v482 = v467
												m.G0 = v9 + int32(96)
												return v482
											}
										}
									} else {
										F_wolfSSL_Free(m, v314)
										mBase = m.M
										v477 = m.ExcPending
										if v477 != 0 {
											return int32(0)
										} else {
											v482 = v467
											m.G0 = v9 + int32(96)
											return v482
										}
									}
								}
							} else {
								if base.Ui32(v319-int32(65)) < base.Ui32(int32(-49)) {
									v467 = v322
									v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
									if v468 != 0 {
										v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
										F_wolfSSL_Free(m, v468)
										mBase = m.M
										v471 = m.ExcPending
										if v471 != 0 {
											return int32(0)
										} else {
											v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
											if v472 != 0 {
												v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
												F_wolfSSL_Free(m, v472)
												mBase = m.M
												v475 = m.ExcPending
												if v475 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v314)
													mBase = m.M
													v477 = m.ExcPending
													if v477 != 0 {
														return int32(0)
													} else {
														v482 = v467
														m.G0 = v9 + int32(96)
														return v482
													}
												}
											} else {
												F_wolfSSL_Free(m, v314)
												mBase = m.M
												v477 = m.ExcPending
												if v477 != 0 {
													return int32(0)
												} else {
													v482 = v467
													m.G0 = v9 + int32(96)
													return v482
												}
											}
										}
									} else {
										v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
										if v472 != 0 {
											v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
											F_wolfSSL_Free(m, v472)
											mBase = m.M
											v475 = m.ExcPending
											if v475 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v314)
												mBase = m.M
												v477 = m.ExcPending
												if v477 != 0 {
													return int32(0)
												} else {
													v482 = v467
													m.G0 = v9 + int32(96)
													return v482
												}
											}
										} else {
											F_wolfSSL_Free(m, v314)
											mBase = m.M
											v477 = m.ExcPending
											if v477 != 0 {
												return int32(0)
											} else {
												v482 = v467
												m.G0 = v9 + int32(96)
												return v482
											}
										}
									}
								} else {
									v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
									if v329 == int32(0) {
										v467 = v322
										v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
										if v468 != 0 {
											v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
											F_wolfSSL_Free(m, v468)
											mBase = m.M
											v471 = m.ExcPending
											if v471 != 0 {
												return int32(0)
											} else {
												v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
												if v472 != 0 {
													v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
													F_wolfSSL_Free(m, v472)
													mBase = m.M
													v475 = m.ExcPending
													if v475 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v314)
														mBase = m.M
														v477 = m.ExcPending
														if v477 != 0 {
															return int32(0)
														} else {
															v482 = v467
															m.G0 = v9 + int32(96)
															return v482
														}
													}
												} else {
													F_wolfSSL_Free(m, v314)
													mBase = m.M
													v477 = m.ExcPending
													if v477 != 0 {
														return int32(0)
													} else {
														v482 = v467
														m.G0 = v9 + int32(96)
														return v482
													}
												}
											}
										} else {
											v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
											if v472 != 0 {
												v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
												F_wolfSSL_Free(m, v472)
												mBase = m.M
												v475 = m.ExcPending
												if v475 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v314)
													mBase = m.M
													v477 = m.ExcPending
													if v477 != 0 {
														return int32(0)
													} else {
														v482 = v467
														m.G0 = v9 + int32(96)
														return v482
													}
												}
											} else {
												F_wolfSSL_Free(m, v314)
												mBase = m.M
												v477 = m.ExcPending
												if v477 != 0 {
													return int32(0)
												} else {
													v482 = v467
													m.G0 = v9 + int32(96)
													return v482
												}
											}
										}
									} else {
										v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 24, 1))))
										if v332&int32(1) == int32(0) {
											v337 = int32(0)
											v343 = int32(-1)
											if v318 == v337 {
												v447 = v343
											} else {
												v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
												if v346 == int32(0) {
													v447 = v343
												} else {
													v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
													if v349 == int32(0) {
														v447 = v343
													} else {
														v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
														if v352 < int32(0) {
															v436 = v343
															v437 = v337
														} else {
															v355 = F_wc_ecc_is_valid_idx(m, v352)
															mBase = m.M
															if v355 == int32(0) {
																v436 = v343
																v437 = v337
															} else {
																v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
																v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4))) = v359
																v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 16, 4))) = v361*int32(52) + int32(18535264)
																v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																if v367 != 0 {
																	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 12, 4)))
																	if v368 == int32(0) {
																		v436 = v343
																		v437 = v337
																	} else {
																		v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
																		if v371 != 0 {
																			v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4)))
																			if v372 == int32(0) {
																				v397 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																				v436 = v343
																				v437 = v337
																			} else {
																				v375 = F_sp_copy(m, v372, v368)
																				mBase = m.M
																				if v375 != 0 {
																					v397 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																					v436 = v343
																					v437 = v337
																				} else {
																					v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
																					if v377 != 0 {
																						v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 4, 4)))
																						if v378 == int32(0) {
																							v397 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																							v436 = v343
																							v437 = v337
																						} else {
																							v383 = F_sp_copy(m, v378, v368+int32(2060))
																							mBase = m.M
																							if v383 != 0 {
																								v397 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																								v436 = v343
																								v437 = v337
																							} else {
																								v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																								if v385 == int32(0) {
																									v400 = int32(1)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																									v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																									v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																									v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																									mBase = m.M
																									if v406 != 0 {
																										v436 = v343
																										v437 = v337
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																										v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																										if v411 == int32(0) {
																											v431 = int32(1)
																											v436 = v431
																											v437 = v431
																										} else {
																											v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																											if v414 == int32(0) {
																												v436 = v343
																												v437 = v337
																											} else {
																												v418 = v346 + int32(6208)
																												v419 = F_sp_copy(m, v414, v418)
																												mBase = m.M
																												if v419 != 0 {
																													v436 = v343
																													v437 = v337
																												} else {
																													v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																													if v420 == int32(0) {
																														v431 = int32(1)
																														v436 = v431
																														v437 = v431
																													} else {
																														if v367 != 0 {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																															v431 = int32(1)
																															v436 = v431
																															v437 = v431
																														} else {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																															v427 = int32(1)
																															v436 = v427
																															v437 = v427
																														}
																													}
																												}
																											}
																										}
																									}
																								} else {
																									v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																									if v388 == int32(0) {
																										v397 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																										v436 = v343
																										v437 = v337
																									} else {
																										v393 = F_sp_copy(m, v388, v368+int32(4120))
																										mBase = m.M
																										if v393 == int32(0) {
																											v400 = int32(1)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																											v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																											v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																											v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																											mBase = m.M
																											if v406 != 0 {
																												v436 = v343
																												v437 = v337
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																												v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																												if v411 == int32(0) {
																													v431 = int32(1)
																													v436 = v431
																													v437 = v431
																												} else {
																													v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																													if v414 == int32(0) {
																														v436 = v343
																														v437 = v337
																													} else {
																														v418 = v346 + int32(6208)
																														v419 = F_sp_copy(m, v414, v418)
																														mBase = m.M
																														if v419 != 0 {
																															v436 = v343
																															v437 = v337
																														} else {
																															v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																															if v420 == int32(0) {
																																v431 = int32(1)
																																v436 = v431
																																v437 = v431
																															} else {
																																if v367 != 0 {
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																																	v431 = int32(1)
																																	v436 = v431
																																	v437 = v431
																																} else {
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																																	v427 = int32(1)
																																	v436 = v427
																																	v437 = v427
																																}
																															}
																														}
																													}
																												}
																											}
																										} else {
																											v397 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																											v436 = v343
																											v437 = v337
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																						if v385 == int32(0) {
																							v400 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																							v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																							v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																							v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																							mBase = m.M
																							if v406 != 0 {
																								v436 = v343
																								v437 = v337
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																								v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																								if v411 == int32(0) {
																									v431 = int32(1)
																									v436 = v431
																									v437 = v431
																								} else {
																									v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																									if v414 == int32(0) {
																										v436 = v343
																										v437 = v337
																									} else {
																										v418 = v346 + int32(6208)
																										v419 = F_sp_copy(m, v414, v418)
																										mBase = m.M
																										if v419 != 0 {
																											v436 = v343
																											v437 = v337
																										} else {
																											v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																											if v420 == int32(0) {
																												v431 = int32(1)
																												v436 = v431
																												v437 = v431
																											} else {
																												if v367 != 0 {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																													v431 = int32(1)
																													v436 = v431
																													v437 = v431
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																													v427 = int32(1)
																													v436 = v427
																													v437 = v427
																												}
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																							if v388 == int32(0) {
																								v397 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																								v436 = v343
																								v437 = v337
																							} else {
																								v393 = F_sp_copy(m, v388, v368+int32(4120))
																								mBase = m.M
																								if v393 == int32(0) {
																									v400 = int32(1)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																									v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																									v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																									v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																									mBase = m.M
																									if v406 != 0 {
																										v436 = v343
																										v437 = v337
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																										v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																										if v411 == int32(0) {
																											v431 = int32(1)
																											v436 = v431
																											v437 = v431
																										} else {
																											v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																											if v414 == int32(0) {
																												v436 = v343
																												v437 = v337
																											} else {
																												v418 = v346 + int32(6208)
																												v419 = F_sp_copy(m, v414, v418)
																												mBase = m.M
																												if v419 != 0 {
																													v436 = v343
																													v437 = v337
																												} else {
																													v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																													if v420 == int32(0) {
																														v431 = int32(1)
																														v436 = v431
																														v437 = v431
																													} else {
																														if v367 != 0 {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																															v431 = int32(1)
																															v436 = v431
																															v437 = v431
																														} else {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																															v427 = int32(1)
																															v436 = v427
																															v437 = v427
																														}
																													}
																												}
																											}
																										}
																									}
																								} else {
																									v397 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																									v436 = v343
																									v437 = v337
																								}
																							}
																						}
																					}
																				}
																			}
																		} else {
																			v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
																			if v377 != 0 {
																				v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 4, 4)))
																				if v378 == int32(0) {
																					v397 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																					v436 = v343
																					v437 = v337
																				} else {
																					v383 = F_sp_copy(m, v378, v368+int32(2060))
																					mBase = m.M
																					if v383 != 0 {
																						v397 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																						v436 = v343
																						v437 = v337
																					} else {
																						v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																						if v385 == int32(0) {
																							v400 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																							v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																							v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																							v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																							mBase = m.M
																							if v406 != 0 {
																								v436 = v343
																								v437 = v337
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																								v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																								if v411 == int32(0) {
																									v431 = int32(1)
																									v436 = v431
																									v437 = v431
																								} else {
																									v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																									if v414 == int32(0) {
																										v436 = v343
																										v437 = v337
																									} else {
																										v418 = v346 + int32(6208)
																										v419 = F_sp_copy(m, v414, v418)
																										mBase = m.M
																										if v419 != 0 {
																											v436 = v343
																											v437 = v337
																										} else {
																											v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																											if v420 == int32(0) {
																												v431 = int32(1)
																												v436 = v431
																												v437 = v431
																											} else {
																												if v367 != 0 {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																													v431 = int32(1)
																													v436 = v431
																													v437 = v431
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																													v427 = int32(1)
																													v436 = v427
																													v437 = v427
																												}
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																							if v388 == int32(0) {
																								v397 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																								v436 = v343
																								v437 = v337
																							} else {
																								v393 = F_sp_copy(m, v388, v368+int32(4120))
																								mBase = m.M
																								if v393 == int32(0) {
																									v400 = int32(1)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																									v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																									v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																									v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																									mBase = m.M
																									if v406 != 0 {
																										v436 = v343
																										v437 = v337
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																										v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																										if v411 == int32(0) {
																											v431 = int32(1)
																											v436 = v431
																											v437 = v431
																										} else {
																											v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																											if v414 == int32(0) {
																												v436 = v343
																												v437 = v337
																											} else {
																												v418 = v346 + int32(6208)
																												v419 = F_sp_copy(m, v414, v418)
																												mBase = m.M
																												if v419 != 0 {
																													v436 = v343
																													v437 = v337
																												} else {
																													v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																													if v420 == int32(0) {
																														v431 = int32(1)
																														v436 = v431
																														v437 = v431
																													} else {
																														if v367 != 0 {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																															v431 = int32(1)
																															v436 = v431
																															v437 = v431
																														} else {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																															v427 = int32(1)
																															v436 = v427
																															v437 = v427
																														}
																													}
																												}
																											}
																										}
																									}
																								} else {
																									v397 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																									v436 = v343
																									v437 = v337
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																				if v385 == int32(0) {
																					v400 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																					v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																					v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																					v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																					mBase = m.M
																					if v406 != 0 {
																						v436 = v343
																						v437 = v337
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																						v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																						if v411 == int32(0) {
																							v431 = int32(1)
																							v436 = v431
																							v437 = v431
																						} else {
																							v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																							if v414 == int32(0) {
																								v436 = v343
																								v437 = v337
																							} else {
																								v418 = v346 + int32(6208)
																								v419 = F_sp_copy(m, v414, v418)
																								mBase = m.M
																								if v419 != 0 {
																									v436 = v343
																									v437 = v337
																								} else {
																									v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																									if v420 == int32(0) {
																										v431 = int32(1)
																										v436 = v431
																										v437 = v431
																									} else {
																										if v367 != 0 {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																											v431 = int32(1)
																											v436 = v431
																											v437 = v431
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																											v427 = int32(1)
																											v436 = v427
																											v437 = v427
																										}
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																					if v388 == int32(0) {
																						v397 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																						v436 = v343
																						v437 = v337
																					} else {
																						v393 = F_sp_copy(m, v388, v368+int32(4120))
																						mBase = m.M
																						if v393 == int32(0) {
																							v400 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																							v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																							v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																							v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																							mBase = m.M
																							if v406 != 0 {
																								v436 = v343
																								v437 = v337
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																								v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																								if v411 == int32(0) {
																									v431 = int32(1)
																									v436 = v431
																									v437 = v431
																								} else {
																									v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																									if v414 == int32(0) {
																										v436 = v343
																										v437 = v337
																									} else {
																										v418 = v346 + int32(6208)
																										v419 = F_sp_copy(m, v414, v418)
																										mBase = m.M
																										if v419 != 0 {
																											v436 = v343
																											v437 = v337
																										} else {
																											v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																											if v420 == int32(0) {
																												v431 = int32(1)
																												v436 = v431
																												v437 = v431
																											} else {
																												if v367 != 0 {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																													v431 = int32(1)
																													v436 = v431
																													v437 = v431
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																													v427 = int32(1)
																													v436 = v427
																													v437 = v427
																												}
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v397 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																							v436 = v343
																							v437 = v337
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																	if v411 == int32(0) {
																		v431 = int32(1)
																		v436 = v431
																		v437 = v431
																	} else {
																		v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																		if v414 == int32(0) {
																			v436 = v343
																			v437 = v337
																		} else {
																			v418 = v346 + int32(6208)
																			v419 = F_sp_copy(m, v414, v418)
																			mBase = m.M
																			if v419 != 0 {
																				v436 = v343
																				v437 = v337
																			} else {
																				v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																				if v420 == int32(0) {
																					v431 = int32(1)
																					v436 = v431
																					v437 = v431
																				} else {
																					if v367 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																						v431 = int32(1)
																						v436 = v431
																						v437 = v431
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																						v427 = int32(1)
																						v436 = v427
																						v437 = v427
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
														v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 24, 1))))
														v441 = v438&int32(254) | v437
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 24, 1))) = uint8(v441)
														v447 = v436
													}
												}
											}
											if v447 != int32(1) {
												v467 = v322
												v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
												if v468 != 0 {
													v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
													F_wolfSSL_Free(m, v468)
													mBase = m.M
													v471 = m.ExcPending
													if v471 != 0 {
														return int32(0)
													} else {
														v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
														if v472 != 0 {
															v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
															F_wolfSSL_Free(m, v472)
															mBase = m.M
															v475 = m.ExcPending
															if v475 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
															}
														}
													}
												} else {
													v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
													if v472 != 0 {
														v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
														F_wolfSSL_Free(m, v472)
														mBase = m.M
														v475 = m.ExcPending
														if v475 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
															}
														}
													} else {
														F_wolfSSL_Free(m, v314)
														mBase = m.M
														v477 = m.ExcPending
														if v477 != 0 {
															return int32(0)
														} else {
															v482 = v467
															m.G0 = v9 + int32(96)
															return v482
														}
													}
												}
											} else {
												v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
												v452 = v451
												v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
												v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
												v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
												v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4)))
												v461 = F_wc_ecc_verify_hash_ex(m, v454, v456, v9+int32(16), v319, v9+int32(92), v452)
												mBase = m.M
												v462 = m.ExcPending
												if v462 != 0 {
													return int32(0)
												} else {
													if v461 != 0 {
														v467 = v322
													} else {
														v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
														v467 = base.B2i32(v463 != int32(0))
													}
													v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
													if v468 != 0 {
														v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
														F_wolfSSL_Free(m, v468)
														mBase = m.M
														v471 = m.ExcPending
														if v471 != 0 {
															return int32(0)
														} else {
															v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
															if v472 != 0 {
																v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
																F_wolfSSL_Free(m, v472)
																mBase = m.M
																v475 = m.ExcPending
																if v475 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v314)
																	mBase = m.M
																	v477 = m.ExcPending
																	if v477 != 0 {
																		return int32(0)
																	} else {
																		v482 = v467
																		m.G0 = v9 + int32(96)
																		return v482
																	}
																}
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														}
													} else {
														v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
														if v472 != 0 {
															v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
															F_wolfSSL_Free(m, v472)
															mBase = m.M
															v475 = m.ExcPending
															if v475 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
															}
														}
													}
												}
											}
										} else {
											v452 = v329
											v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
											v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
											v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
											v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4)))
											v461 = F_wc_ecc_verify_hash_ex(m, v454, v456, v9+int32(16), v319, v9+int32(92), v452)
											mBase = m.M
											v462 = m.ExcPending
											if v462 != 0 {
												return int32(0)
											} else {
												if v461 != 0 {
													v467 = v322
												} else {
													v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
													v467 = base.B2i32(v463 != int32(0))
												}
												v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
												if v468 != 0 {
													v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
													F_wolfSSL_Free(m, v468)
													mBase = m.M
													v471 = m.ExcPending
													if v471 != 0 {
														return int32(0)
													} else {
														v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
														if v472 != 0 {
															v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
															F_wolfSSL_Free(m, v472)
															mBase = m.M
															v475 = m.ExcPending
															if v475 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
															}
														}
													}
												} else {
													v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
													if v472 != 0 {
														v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
														F_wolfSSL_Free(m, v472)
														mBase = m.M
														v475 = m.ExcPending
														if v475 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
															}
														}
													} else {
														F_wolfSSL_Free(m, v314)
														mBase = m.M
														v477 = m.ExcPending
														if v477 != 0 {
															return int32(0)
														} else {
															v482 = v467
															m.G0 = v9 + int32(96)
															return v482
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
		} else {
			if v111 == int32(20) {
				v118 = v9 + int32(16)
				v120 = v9 + int32(12)
				switch v111 - int32(3) {
				case 0:
					v124 = F_wc_Md5Final(m, l0, v118)
					mBase = m.M
					v125 = int32(0)
					v126 = base.B2i32(v124 == v125)
					if v120 == v125 {
						v187 = v126
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(16)
						v189 = v126
					}
				case 1:
					v131 = F_wc_ShaFinal(m, l0, v118)
					mBase = m.M
					v132 = int32(0)
					v133 = base.B2i32(v131 == v132)
					if v120 == v132 {
						v187 = v133
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(20)
						v189 = v133
					}
				case 2:
					v138 = F_wc_Sha224Final(m, l0, v118)
					mBase = m.M
					F_wc_Sha224Free(m, l0)
					mBase = m.M
					v140 = int32(0)
					v141 = base.B2i32(v138 == v140)
					if v120 == v140 {
						v187 = v141
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(28)
						v189 = v141
					}
				case 3:
					v146 = F_wc_Sha256Final(m, l0, v118)
					mBase = m.M
					F_wc_Sha224Free(m, l0)
					mBase = m.M
					v148 = int32(0)
					v149 = base.B2i32(v146 == v148)
					if v120 == v148 {
						v187 = v149
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(32)
						v189 = v149
					}
				case 4:
					v154 = F_wc_Sha384Final(m, l0, v118)
					mBase = m.M
					F_wc_Sha512Free(m, l0)
					mBase = m.M
					v156 = int32(0)
					v157 = base.B2i32(v154 == v156)
					if v120 == v156 {
						v187 = v157
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(48)
						v189 = v157
					}
				case 5:
					v162 = F_wc_Sha512Final(m, l0, v118)
					mBase = m.M
					F_wc_Sha512Free(m, l0)
					mBase = m.M
					v164 = int32(0)
					v165 = base.B2i32(v162 == v164)
					if v120 == v164 {
						v187 = v165
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(64)
						v189 = v165
					}
				default:
					v187 = int32(0)
					v189 = v187
				case 11, 12, 15, 16, 17:
					v187 = int32(-174)
					v189 = v187
				case 13:
					v170 = F_wc_Sha512_224Final(m, l0, v118)
					mBase = m.M
					F_wc_Sha512_224Free(m, l0)
					mBase = m.M
					v172 = int32(0)
					v173 = base.B2i32(v170 == v172)
					if v120 == v172 {
						v187 = v173
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(28)
						v189 = v173
					}
				case 14:
					v178 = F_wc_Sha512_256Final(m, l0, v118)
					mBase = m.M
					F_wc_Sha512_224Free(m, l0)
					mBase = m.M
					v180 = int32(0)
					v181 = base.B2i32(v178 == v180)
					if v120 == v180 {
						v187 = v181
						v189 = v187
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(32)
						v189 = v181
					}
				}
				if v189 <= int32(0) {
					v482 = v189
					m.G0 = v9 + int32(96)
					return v482
				} else {
					v192 = int32(0)
					v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
					switch v193 - int32(16) {
					case 0:
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
						if v196 != 0 {
							v215 = int32(8796163)
							v216 = int32(0)
							if v215 == v216 {
								v298 = v216
							} else {
								v223 = F_strcmp(m, v215, int32(8811604))
								mBase = m.M
								if v223 == int32(0) {
									v296 = int32(18524560)
									v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
									v298 = v297
								} else {
									v229 = F_strcmp(m, v215, int32(8817347))
									mBase = m.M
									if v229 == int32(0) {
										v296 = int32(18524572)
										v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
										v298 = v297
									} else {
										v235 = F_strcmp(m, v215, int32(8799805))
										mBase = m.M
										if v235 == int32(0) {
											v296 = int32(18524584)
											v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
											v298 = v297
										} else {
											v241 = F_strcmp(m, v215, int32(8813221))
											mBase = m.M
											if v241 == int32(0) {
												v296 = int32(18524596)
												v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
												v298 = v297
											} else {
												v247 = F_strcmp(m, v215, int32(8810609))
												mBase = m.M
												if v247 == int32(0) {
													v296 = int32(18524608)
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
													v298 = v297
												} else {
													v253 = F_strcmp(m, v215, int32(8812810))
													mBase = m.M
													if v253 == int32(0) {
														v296 = int32(18524620)
														v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
														v298 = v297
													} else {
														v259 = F_strcmp(m, v215, int32(8816124))
														mBase = m.M
														if v259 == int32(0) {
															v296 = int32(18524632)
															v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
															v298 = v297
														} else {
															v265 = F_strcmp(m, v215, int32(8813249))
															mBase = m.M
															if v265 == int32(0) {
																v296 = int32(18524644)
																v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																v298 = v297
															} else {
																v271 = F_strcmp(m, v215, int32(8810708))
																mBase = m.M
																if v271 == int32(0) {
																	v296 = int32(18524656)
																	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																	v298 = v297
																} else {
																	v277 = F_strcmp(m, v215, int32(8813240))
																	mBase = m.M
																	if v277 == int32(0) {
																		v296 = int32(18524668)
																		v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																		v298 = v297
																	} else {
																		v283 = F_strcmp(m, v215, int32(8810699))
																		mBase = m.M
																		if v283 == int32(0) {
																			v296 = int32(18524680)
																			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																			v298 = v297
																		} else {
																			v289 = F_strcmp(m, v215, int32(8812829))
																			mBase = m.M
																			if v289 == int32(0) {
																				v296 = int32(18524692)
																				v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																				v298 = v297
																			} else {
																				v293 = F_strcmp(m, v215, int32(8816145))
																				mBase = m.M
																				if v293 != 0 {
																					v298 = v216
																				} else {
																					v296 = int32(18524704)
																					v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																					v298 = v297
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
								}
							}
							if v298 < int32(0) {
								v482 = v192
								m.G0 = v9 + int32(96)
								return v482
							} else {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
								v307 = F_wolfSSL_RSA_verify_mgf(m, v298, v9+int32(16), v303, l1, l2, v304, int32(0), v298, int32(-1))
								mBase = m.M
								v310 = m.ExcPending
								if v310 != 0 {
									return int32(0)
								} else {
									v482 = v307
									m.G0 = v9 + int32(96)
									return v482
								}
							}
						} else {
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
							v200 = v198 - int32(3)
							if base.Ui32(int32(14)) < base.Ui32(v200) {
								v482 = v192
								m.G0 = v9 + int32(96)
								return v482
							} else {
								if int32(base.Ui32(int32(26559))>>(uint(v200)%32))&int32(1) == int32(0) {
									v482 = v192
									m.G0 = v9 + int32(96)
									return v482
								} else {
									v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200<<(uint(int32(2))%32)+int32(18533724))), 0, 4)))
									v215 = v213
									v216 = int32(0)
									if v215 == v216 {
										v298 = v216
									} else {
										v223 = F_strcmp(m, v215, int32(8811604))
										mBase = m.M
										if v223 == int32(0) {
											v296 = int32(18524560)
											v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
											v298 = v297
										} else {
											v229 = F_strcmp(m, v215, int32(8817347))
											mBase = m.M
											if v229 == int32(0) {
												v296 = int32(18524572)
												v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
												v298 = v297
											} else {
												v235 = F_strcmp(m, v215, int32(8799805))
												mBase = m.M
												if v235 == int32(0) {
													v296 = int32(18524584)
													v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
													v298 = v297
												} else {
													v241 = F_strcmp(m, v215, int32(8813221))
													mBase = m.M
													if v241 == int32(0) {
														v296 = int32(18524596)
														v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
														v298 = v297
													} else {
														v247 = F_strcmp(m, v215, int32(8810609))
														mBase = m.M
														if v247 == int32(0) {
															v296 = int32(18524608)
															v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
															v298 = v297
														} else {
															v253 = F_strcmp(m, v215, int32(8812810))
															mBase = m.M
															if v253 == int32(0) {
																v296 = int32(18524620)
																v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																v298 = v297
															} else {
																v259 = F_strcmp(m, v215, int32(8816124))
																mBase = m.M
																if v259 == int32(0) {
																	v296 = int32(18524632)
																	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																	v298 = v297
																} else {
																	v265 = F_strcmp(m, v215, int32(8813249))
																	mBase = m.M
																	if v265 == int32(0) {
																		v296 = int32(18524644)
																		v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																		v298 = v297
																	} else {
																		v271 = F_strcmp(m, v215, int32(8810708))
																		mBase = m.M
																		if v271 == int32(0) {
																			v296 = int32(18524656)
																			v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																			v298 = v297
																		} else {
																			v277 = F_strcmp(m, v215, int32(8813240))
																			mBase = m.M
																			if v277 == int32(0) {
																				v296 = int32(18524668)
																				v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																				v298 = v297
																			} else {
																				v283 = F_strcmp(m, v215, int32(8810699))
																				mBase = m.M
																				if v283 == int32(0) {
																					v296 = int32(18524680)
																					v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																					v298 = v297
																				} else {
																					v289 = F_strcmp(m, v215, int32(8812829))
																					mBase = m.M
																					if v289 == int32(0) {
																						v296 = int32(18524692)
																						v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																						v298 = v297
																					} else {
																						v293 = F_strcmp(m, v215, int32(8816145))
																						mBase = m.M
																						if v293 != 0 {
																							v298 = v216
																						} else {
																							v296 = int32(18524704)
																							v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
																							v298 = v297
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
										}
									}
									if v298 < int32(0) {
										v482 = v192
										m.G0 = v9 + int32(96)
										return v482
									} else {
										v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
										v307 = F_wolfSSL_RSA_verify_mgf(m, v298, v9+int32(16), v303, l1, l2, v304, int32(0), v298, int32(-1))
										mBase = m.M
										v310 = m.ExcPending
										if v310 != 0 {
											return int32(0)
										} else {
											v482 = v307
											m.G0 = v9 + int32(96)
											return v482
										}
									}
								}
							}
						}
					default:
						v482 = v192
						m.G0 = v9 + int32(96)
						return v482
					case 2:
						v314 = F_wolfSSL_d2i_ECDSA_SIG(m, int32(0), v9+int32(88), l2)
						mBase = m.M
						v315 = m.ExcPending
						if v315 != 0 {
							return int32(0)
						} else {
							if v314 == int32(0) {
								v482 = v192
								m.G0 = v9 + int32(96)
								return v482
							} else {
								v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
								v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v320 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = v320
								v322 = int32(-1)
								if v318 == v320 {
									v467 = v322
									v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
									if v468 != 0 {
										v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
										F_wolfSSL_Free(m, v468)
										mBase = m.M
										v471 = m.ExcPending
										if v471 != 0 {
											return int32(0)
										} else {
											v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
											if v472 != 0 {
												v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
												F_wolfSSL_Free(m, v472)
												mBase = m.M
												v475 = m.ExcPending
												if v475 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v314)
													mBase = m.M
													v477 = m.ExcPending
													if v477 != 0 {
														return int32(0)
													} else {
														v482 = v467
														m.G0 = v9 + int32(96)
														return v482
													}
												}
											} else {
												F_wolfSSL_Free(m, v314)
												mBase = m.M
												v477 = m.ExcPending
												if v477 != 0 {
													return int32(0)
												} else {
													v482 = v467
													m.G0 = v9 + int32(96)
													return v482
												}
											}
										}
									} else {
										v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
										if v472 != 0 {
											v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
											F_wolfSSL_Free(m, v472)
											mBase = m.M
											v475 = m.ExcPending
											if v475 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v314)
												mBase = m.M
												v477 = m.ExcPending
												if v477 != 0 {
													return int32(0)
												} else {
													v482 = v467
													m.G0 = v9 + int32(96)
													return v482
												}
											}
										} else {
											F_wolfSSL_Free(m, v314)
											mBase = m.M
											v477 = m.ExcPending
											if v477 != 0 {
												return int32(0)
											} else {
												v482 = v467
												m.G0 = v9 + int32(96)
												return v482
											}
										}
									}
								} else {
									if base.Ui32(v319-int32(65)) < base.Ui32(int32(-49)) {
										v467 = v322
										v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
										if v468 != 0 {
											v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
											F_wolfSSL_Free(m, v468)
											mBase = m.M
											v471 = m.ExcPending
											if v471 != 0 {
												return int32(0)
											} else {
												v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
												if v472 != 0 {
													v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
													F_wolfSSL_Free(m, v472)
													mBase = m.M
													v475 = m.ExcPending
													if v475 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v314)
														mBase = m.M
														v477 = m.ExcPending
														if v477 != 0 {
															return int32(0)
														} else {
															v482 = v467
															m.G0 = v9 + int32(96)
															return v482
														}
													}
												} else {
													F_wolfSSL_Free(m, v314)
													mBase = m.M
													v477 = m.ExcPending
													if v477 != 0 {
														return int32(0)
													} else {
														v482 = v467
														m.G0 = v9 + int32(96)
														return v482
													}
												}
											}
										} else {
											v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
											if v472 != 0 {
												v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
												F_wolfSSL_Free(m, v472)
												mBase = m.M
												v475 = m.ExcPending
												if v475 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v314)
													mBase = m.M
													v477 = m.ExcPending
													if v477 != 0 {
														return int32(0)
													} else {
														v482 = v467
														m.G0 = v9 + int32(96)
														return v482
													}
												}
											} else {
												F_wolfSSL_Free(m, v314)
												mBase = m.M
												v477 = m.ExcPending
												if v477 != 0 {
													return int32(0)
												} else {
													v482 = v467
													m.G0 = v9 + int32(96)
													return v482
												}
											}
										}
									} else {
										v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
										if v329 == int32(0) {
											v467 = v322
											v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
											if v468 != 0 {
												v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
												F_wolfSSL_Free(m, v468)
												mBase = m.M
												v471 = m.ExcPending
												if v471 != 0 {
													return int32(0)
												} else {
													v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
													if v472 != 0 {
														v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
														F_wolfSSL_Free(m, v472)
														mBase = m.M
														v475 = m.ExcPending
														if v475 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
															}
														}
													} else {
														F_wolfSSL_Free(m, v314)
														mBase = m.M
														v477 = m.ExcPending
														if v477 != 0 {
															return int32(0)
														} else {
															v482 = v467
															m.G0 = v9 + int32(96)
															return v482
														}
													}
												}
											} else {
												v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
												if v472 != 0 {
													v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
													F_wolfSSL_Free(m, v472)
													mBase = m.M
													v475 = m.ExcPending
													if v475 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v314)
														mBase = m.M
														v477 = m.ExcPending
														if v477 != 0 {
															return int32(0)
														} else {
															v482 = v467
															m.G0 = v9 + int32(96)
															return v482
														}
													}
												} else {
													F_wolfSSL_Free(m, v314)
													mBase = m.M
													v477 = m.ExcPending
													if v477 != 0 {
														return int32(0)
													} else {
														v482 = v467
														m.G0 = v9 + int32(96)
														return v482
													}
												}
											}
										} else {
											v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 24, 1))))
											if v332&int32(1) == int32(0) {
												v337 = int32(0)
												v343 = int32(-1)
												if v318 == v337 {
													v447 = v343
												} else {
													v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
													if v346 == int32(0) {
														v447 = v343
													} else {
														v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
														if v349 == int32(0) {
															v447 = v343
														} else {
															v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
															if v352 < int32(0) {
																v436 = v343
																v437 = v337
															} else {
																v355 = F_wc_ecc_is_valid_idx(m, v352)
																mBase = m.M
																if v355 == int32(0) {
																	v436 = v343
																	v437 = v337
																} else {
																	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
																	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4))) = v359
																	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 16, 4))) = v361*int32(52) + int32(18535264)
																	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																	if v367 != 0 {
																		v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 12, 4)))
																		if v368 == int32(0) {
																			v436 = v343
																			v437 = v337
																		} else {
																			v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 4)))
																			if v371 != 0 {
																				v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4)))
																				if v372 == int32(0) {
																					v397 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																					v436 = v343
																					v437 = v337
																				} else {
																					v375 = F_sp_copy(m, v372, v368)
																					mBase = m.M
																					if v375 != 0 {
																						v397 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																						v436 = v343
																						v437 = v337
																					} else {
																						v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
																						if v377 != 0 {
																							v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 4, 4)))
																							if v378 == int32(0) {
																								v397 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																								v436 = v343
																								v437 = v337
																							} else {
																								v383 = F_sp_copy(m, v378, v368+int32(2060))
																								mBase = m.M
																								if v383 != 0 {
																									v397 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																									v436 = v343
																									v437 = v337
																								} else {
																									v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																									if v385 == int32(0) {
																										v400 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																										v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																										v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																										v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																										mBase = m.M
																										if v406 != 0 {
																											v436 = v343
																											v437 = v337
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																											v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																											if v411 == int32(0) {
																												v431 = int32(1)
																												v436 = v431
																												v437 = v431
																											} else {
																												v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																												if v414 == int32(0) {
																													v436 = v343
																													v437 = v337
																												} else {
																													v418 = v346 + int32(6208)
																													v419 = F_sp_copy(m, v414, v418)
																													mBase = m.M
																													if v419 != 0 {
																														v436 = v343
																														v437 = v337
																													} else {
																														v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																														if v420 == int32(0) {
																															v431 = int32(1)
																															v436 = v431
																															v437 = v431
																														} else {
																															if v367 != 0 {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																																v431 = int32(1)
																																v436 = v431
																																v437 = v431
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																																v427 = int32(1)
																																v436 = v427
																																v437 = v427
																															}
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																										if v388 == int32(0) {
																											v397 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																											v436 = v343
																											v437 = v337
																										} else {
																											v393 = F_sp_copy(m, v388, v368+int32(4120))
																											mBase = m.M
																											if v393 == int32(0) {
																												v400 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																												v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																												v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																												v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																												mBase = m.M
																												if v406 != 0 {
																													v436 = v343
																													v437 = v337
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																													v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																													if v411 == int32(0) {
																														v431 = int32(1)
																														v436 = v431
																														v437 = v431
																													} else {
																														v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																														if v414 == int32(0) {
																															v436 = v343
																															v437 = v337
																														} else {
																															v418 = v346 + int32(6208)
																															v419 = F_sp_copy(m, v414, v418)
																															mBase = m.M
																															if v419 != 0 {
																																v436 = v343
																																v437 = v337
																															} else {
																																v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																																if v420 == int32(0) {
																																	v431 = int32(1)
																																	v436 = v431
																																	v437 = v431
																																} else {
																																	if v367 != 0 {
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																																		v431 = int32(1)
																																		v436 = v431
																																		v437 = v431
																																	} else {
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																																		v427 = int32(1)
																																		v436 = v427
																																		v437 = v427
																																	}
																																}
																															}
																														}
																													}
																												}
																											} else {
																												v397 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																												v436 = v343
																												v437 = v337
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																							if v385 == int32(0) {
																								v400 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																								v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																								v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																								v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																								mBase = m.M
																								if v406 != 0 {
																									v436 = v343
																									v437 = v337
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																									v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																									if v411 == int32(0) {
																										v431 = int32(1)
																										v436 = v431
																										v437 = v431
																									} else {
																										v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																										if v414 == int32(0) {
																											v436 = v343
																											v437 = v337
																										} else {
																											v418 = v346 + int32(6208)
																											v419 = F_sp_copy(m, v414, v418)
																											mBase = m.M
																											if v419 != 0 {
																												v436 = v343
																												v437 = v337
																											} else {
																												v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																												if v420 == int32(0) {
																													v431 = int32(1)
																													v436 = v431
																													v437 = v431
																												} else {
																													if v367 != 0 {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																														v431 = int32(1)
																														v436 = v431
																														v437 = v431
																													} else {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																														v427 = int32(1)
																														v436 = v427
																														v437 = v427
																													}
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																								if v388 == int32(0) {
																									v397 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																									v436 = v343
																									v437 = v337
																								} else {
																									v393 = F_sp_copy(m, v388, v368+int32(4120))
																									mBase = m.M
																									if v393 == int32(0) {
																										v400 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																										v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																										v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																										v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																										mBase = m.M
																										if v406 != 0 {
																											v436 = v343
																											v437 = v337
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																											v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																											if v411 == int32(0) {
																												v431 = int32(1)
																												v436 = v431
																												v437 = v431
																											} else {
																												v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																												if v414 == int32(0) {
																													v436 = v343
																													v437 = v337
																												} else {
																													v418 = v346 + int32(6208)
																													v419 = F_sp_copy(m, v414, v418)
																													mBase = m.M
																													if v419 != 0 {
																														v436 = v343
																														v437 = v337
																													} else {
																														v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																														if v420 == int32(0) {
																															v431 = int32(1)
																															v436 = v431
																															v437 = v431
																														} else {
																															if v367 != 0 {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																																v431 = int32(1)
																																v436 = v431
																																v437 = v431
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																																v427 = int32(1)
																																v436 = v427
																																v437 = v427
																															}
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v397 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																										v436 = v343
																										v437 = v337
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
																				if v377 != 0 {
																					v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 4, 4)))
																					if v378 == int32(0) {
																						v397 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																						v436 = v343
																						v437 = v337
																					} else {
																						v383 = F_sp_copy(m, v378, v368+int32(2060))
																						mBase = m.M
																						if v383 != 0 {
																							v397 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																							v436 = v343
																							v437 = v337
																						} else {
																							v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																							if v385 == int32(0) {
																								v400 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																								v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																								v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																								v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																								mBase = m.M
																								if v406 != 0 {
																									v436 = v343
																									v437 = v337
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																									v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																									if v411 == int32(0) {
																										v431 = int32(1)
																										v436 = v431
																										v437 = v431
																									} else {
																										v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																										if v414 == int32(0) {
																											v436 = v343
																											v437 = v337
																										} else {
																											v418 = v346 + int32(6208)
																											v419 = F_sp_copy(m, v414, v418)
																											mBase = m.M
																											if v419 != 0 {
																												v436 = v343
																												v437 = v337
																											} else {
																												v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																												if v420 == int32(0) {
																													v431 = int32(1)
																													v436 = v431
																													v437 = v431
																												} else {
																													if v367 != 0 {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																														v431 = int32(1)
																														v436 = v431
																														v437 = v431
																													} else {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																														v427 = int32(1)
																														v436 = v427
																														v437 = v427
																													}
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																								if v388 == int32(0) {
																									v397 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																									v436 = v343
																									v437 = v337
																								} else {
																									v393 = F_sp_copy(m, v388, v368+int32(4120))
																									mBase = m.M
																									if v393 == int32(0) {
																										v400 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																										v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																										v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																										v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																										mBase = m.M
																										if v406 != 0 {
																											v436 = v343
																											v437 = v337
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																											v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																											if v411 == int32(0) {
																												v431 = int32(1)
																												v436 = v431
																												v437 = v431
																											} else {
																												v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																												if v414 == int32(0) {
																													v436 = v343
																													v437 = v337
																												} else {
																													v418 = v346 + int32(6208)
																													v419 = F_sp_copy(m, v414, v418)
																													mBase = m.M
																													if v419 != 0 {
																														v436 = v343
																														v437 = v337
																													} else {
																														v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																														if v420 == int32(0) {
																															v431 = int32(1)
																															v436 = v431
																															v437 = v431
																														} else {
																															if v367 != 0 {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																																v431 = int32(1)
																																v436 = v431
																																v437 = v431
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																																v427 = int32(1)
																																v436 = v427
																																v437 = v427
																															}
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v397 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																										v436 = v343
																										v437 = v337
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4)))
																					if v385 == int32(0) {
																						v400 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																						v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																						v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																						v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																						mBase = m.M
																						if v406 != 0 {
																							v436 = v343
																							v437 = v337
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																							v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																							if v411 == int32(0) {
																								v431 = int32(1)
																								v436 = v431
																								v437 = v431
																							} else {
																								v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																								if v414 == int32(0) {
																									v436 = v343
																									v437 = v337
																								} else {
																									v418 = v346 + int32(6208)
																									v419 = F_sp_copy(m, v414, v418)
																									mBase = m.M
																									if v419 != 0 {
																										v436 = v343
																										v437 = v337
																									} else {
																										v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																										if v420 == int32(0) {
																											v431 = int32(1)
																											v436 = v431
																											v437 = v431
																										} else {
																											if v367 != 0 {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																												v431 = int32(1)
																												v436 = v431
																												v437 = v431
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																												v427 = int32(1)
																												v436 = v427
																												v437 = v427
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4)))
																						if v388 == int32(0) {
																							v397 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																							v436 = v343
																							v437 = v337
																						} else {
																							v393 = F_sp_copy(m, v388, v368+int32(4120))
																							mBase = m.M
																							if v393 == int32(0) {
																								v400 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v400)
																								v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
																								v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 12, 4)))
																								v406 = F_wc_ecc_copy_point(m, v403, v346+int32(24))
																								mBase = m.M
																								if v406 != 0 {
																									v436 = v343
																									v437 = v337
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(1)
																									v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																									if v411 == int32(0) {
																										v431 = int32(1)
																										v436 = v431
																										v437 = v431
																									} else {
																										v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																										if v414 == int32(0) {
																											v436 = v343
																											v437 = v337
																										} else {
																											v418 = v346 + int32(6208)
																											v419 = F_sp_copy(m, v414, v418)
																											mBase = m.M
																											if v419 != 0 {
																												v436 = v343
																												v437 = v337
																											} else {
																												v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																												if v420 == int32(0) {
																													v431 = int32(1)
																													v436 = v431
																													v437 = v431
																												} else {
																													if v367 != 0 {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																														v431 = int32(1)
																														v436 = v431
																														v437 = v431
																													} else {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																														v427 = int32(1)
																														v436 = v427
																														v437 = v427
																													}
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v397 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 1))) = uint8(v397)
																								v436 = v343
																								v437 = v337
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
																		if v411 == int32(0) {
																			v431 = int32(1)
																			v436 = v431
																			v437 = v431
																		} else {
																			v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
																			if v414 == int32(0) {
																				v436 = v343
																				v437 = v337
																			} else {
																				v418 = v346 + int32(6208)
																				v419 = F_sp_copy(m, v414, v418)
																				mBase = m.M
																				if v419 != 0 {
																					v436 = v343
																					v437 = v337
																				} else {
																					v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 2))))
																					if v420 == int32(0) {
																						v431 = int32(1)
																						v436 = v431
																						v437 = v431
																					} else {
																						if v367 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(2)
																							v431 = int32(1)
																							v436 = v431
																							v437 = v431
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(3)
																							v427 = int32(1)
																							v436 = v427
																							v437 = v427
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
															v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 24, 1))))
															v441 = v438&int32(254) | v437
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 24, 1))) = uint8(v441)
															v447 = v436
														}
													}
												}
												if v447 != int32(1) {
													v467 = v322
													v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
													if v468 != 0 {
														v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
														F_wolfSSL_Free(m, v468)
														mBase = m.M
														v471 = m.ExcPending
														if v471 != 0 {
															return int32(0)
														} else {
															v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
															if v472 != 0 {
																v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
																F_wolfSSL_Free(m, v472)
																mBase = m.M
																v475 = m.ExcPending
																if v475 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v314)
																	mBase = m.M
																	v477 = m.ExcPending
																	if v477 != 0 {
																		return int32(0)
																	} else {
																		v482 = v467
																		m.G0 = v9 + int32(96)
																		return v482
																	}
																}
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														}
													} else {
														v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
														if v472 != 0 {
															v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
															F_wolfSSL_Free(m, v472)
															mBase = m.M
															v475 = m.ExcPending
															if v475 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
															}
														}
													}
												} else {
													v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 12, 4)))
													v452 = v451
													v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
													v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
													v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
													v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4)))
													v461 = F_wc_ecc_verify_hash_ex(m, v454, v456, v9+int32(16), v319, v9+int32(92), v452)
													mBase = m.M
													v462 = m.ExcPending
													if v462 != 0 {
														return int32(0)
													} else {
														if v461 != 0 {
															v467 = v322
														} else {
															v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
															v467 = base.B2i32(v463 != int32(0))
														}
														v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
														if v468 != 0 {
															v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
															F_wolfSSL_Free(m, v468)
															mBase = m.M
															v471 = m.ExcPending
															if v471 != 0 {
																return int32(0)
															} else {
																v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
																if v472 != 0 {
																	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
																	F_wolfSSL_Free(m, v472)
																	mBase = m.M
																	v475 = m.ExcPending
																	if v475 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, v314)
																		mBase = m.M
																		v477 = m.ExcPending
																		if v477 != 0 {
																			return int32(0)
																		} else {
																			v482 = v467
																			m.G0 = v9 + int32(96)
																			return v482
																		}
																	}
																} else {
																	F_wolfSSL_Free(m, v314)
																	mBase = m.M
																	v477 = m.ExcPending
																	if v477 != 0 {
																		return int32(0)
																	} else {
																		v482 = v467
																		m.G0 = v9 + int32(96)
																		return v482
																	}
																}
															}
														} else {
															v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
															if v472 != 0 {
																v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
																F_wolfSSL_Free(m, v472)
																mBase = m.M
																v475 = m.ExcPending
																if v475 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v314)
																	mBase = m.M
																	v477 = m.ExcPending
																	if v477 != 0 {
																		return int32(0)
																	} else {
																		v482 = v467
																		m.G0 = v9 + int32(96)
																		return v482
																	}
																}
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														}
													}
												}
											} else {
												v452 = v329
												v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
												v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
												v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
												v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4)))
												v461 = F_wc_ecc_verify_hash_ex(m, v454, v456, v9+int32(16), v319, v9+int32(92), v452)
												mBase = m.M
												v462 = m.ExcPending
												if v462 != 0 {
													return int32(0)
												} else {
													if v461 != 0 {
														v467 = v322
													} else {
														v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
														v467 = base.B2i32(v463 != int32(0))
													}
													v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
													if v468 != 0 {
														v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
														F_wolfSSL_Free(m, v468)
														mBase = m.M
														v471 = m.ExcPending
														if v471 != 0 {
															return int32(0)
														} else {
															v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
															if v472 != 0 {
																v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
																F_wolfSSL_Free(m, v472)
																mBase = m.M
																v475 = m.ExcPending
																if v475 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v314)
																	mBase = m.M
																	v477 = m.ExcPending
																	if v477 != 0 {
																		return int32(0)
																	} else {
																		v482 = v467
																		m.G0 = v9 + int32(96)
																		return v482
																	}
																}
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														}
													} else {
														v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
														if v472 != 0 {
															v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
															F_wolfSSL_Free(m, v472)
															mBase = m.M
															v475 = m.ExcPending
															if v475 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v314)
																mBase = m.M
																v477 = m.ExcPending
																if v477 != 0 {
																	return int32(0)
																} else {
																	v482 = v467
																	m.G0 = v9 + int32(96)
																	return v482
																}
															}
														} else {
															F_wolfSSL_Free(m, v314)
															mBase = m.M
															v477 = m.ExcPending
															if v477 != 0 {
																return int32(0)
															} else {
																v482 = v467
																m.G0 = v9 + int32(96)
																return v482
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
			} else {
				v482 = int32(0)
				m.G0 = v9 + int32(96)
				return v482
			}
		}
	}
}
