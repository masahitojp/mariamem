package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z18buf_zip_decompressP11buf_block_tb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	v9 = m.G0
	v11 = v9 - int32(160)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v15 = base.AtomicLoad32_16u(m, l0, int32(178))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = F__ZN11fil_space_t3getEj(m, v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 26, 4)))
		v27 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4))) = int32(base.Ui32((v21^base.I32_rotr(v21, int32(16)))&int32(-16711936))>>(uint(v27)%32)) ^ base.I32_rotr(v21, v27)
		v33 = int32(0)
		if v17 == v33 {
			v51 = v33
		} else {
			v36 = int32(0)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
			if v37 == v36 {
				v51 = v36
			} else {
				v40 = int32(0)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4)))
				if v41 == v40 {
					v51 = v40
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589024, 0, 4)))
					v51 = base.B2i32(v44|v46 != int32(0))
				}
			}
		}
		v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		if base.Ui64(v52) <= base.Ui64(int64(4294967295)) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825890), int32(8704841), int32(2558))
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v431 = m.ExcPending
				if v431 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if l1 == int32(0) {
				v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))))
				v280 = int32(8)
				v286 = (v279<<(uint(v280)%32) | int32(base.Ui32(v279)>>(uint(v280)%32))) & int32(65535)
				if base.Ui32(int32(12)) < base.Ui32(v286) {
					if base.Ui32(int32(2)) <= base.Ui32(v286-int32(17854)) {
						v351 = v11 + int32(12)
						base.MemoryFill(m, v351, int32(0), int32(140))
						v357 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v351)
						mBase = m.M
						v358 = m.ExcPending
						if v358 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v431 = m.ExcPending
							if v431 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8923296)
							v363 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v357, v11+int32(156))
							mBase = m.M
							v364 = m.ExcPending
							if v364 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v431 = m.ExcPending
								if v431 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))))
								v366 = int32(8)
								v370 = v365<<(uint(v366)%32) | int32(base.Ui32(v365)>>(uint(v366)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))) = uint16(v370)
								v374 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v363, v11+v366)
								mBase = m.M
								v375 = m.ExcPending
								if v375 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v431 = m.ExcPending
									if v431 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921872)
									v380 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v374, v11+int32(156))
									mBase = m.M
									v381 = m.ExcPending
									if v381 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v17 != 0 {
											v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
											v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
											v385 = v383
										} else {
											v385 = int32(8953159)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v385
										v389 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v380, v11+int32(156))
										mBase = m.M
										v390 = m.ExcPending
										if v390 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v391 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v389, l0)
											mBase = m.M
											v392 = m.ExcPending
											if v392 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												F__ZN2ib5errorD2Ev(m, v357)
												mBase = m.M
												v394 = m.ExcPending
												if v394 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v51 == int32(0) {
														v435 = int32(0)
														if v17 == v435 {
															v447 = v435
														} else {
															v438 = v435
															v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
															v447 = v438
														}
														m.G0 = v11 + int32(160)
														return v447
													} else {
														v403 = v11 + int32(12)
														base.MemoryFill(m, v403, int32(0), int32(140))
														v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
														mBase = m.M
														v410 = m.ExcPending
														if v410 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v431 = m.ExcPending
															if v431 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
															v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
															mBase = m.M
															v416 = m.ExcPending
															if v416 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v431 = m.ExcPending
																if v431 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																mBase = m.M
																v420 = m.ExcPending
																if v420 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	F__ZN2ib4infoD2Ev(m, v409)
																	mBase = m.M
																	v433 = m.ExcPending
																	if v433 != 0 {
																		return int32(0)
																	} else {
																		v435 = int32(0)
																		if v17 == v435 {
																			v447 = v435
																		} else {
																			v438 = v435
																			v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																			v447 = v438
																		}
																		m.G0 = v11 + int32(160)
																		return v447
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
						v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						v315 = F__Z19page_zip_decompressP14page_zip_des_tPhm(m, l0+int32(172), v313, int32(1))
						mBase = m.M
						v316 = m.ExcPending
						if v316 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v431 = m.ExcPending
							if v431 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v315 == int32(0) {
								v323 = v11 + int32(12)
								base.MemoryFill(m, v323, int32(0), int32(140))
								v329 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v323)
								mBase = m.M
								v330 = m.ExcPending
								if v330 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v431 = m.ExcPending
									if v431 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8918562)
									v335 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v329, v11+int32(156))
									mBase = m.M
									v336 = m.ExcPending
									if v336 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v17 != 0 {
											v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
											v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
											v340 = v338
										} else {
											v340 = int32(8953159)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v340
										v344 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v335, v11+int32(156))
										mBase = m.M
										v345 = m.ExcPending
										if v345 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v346 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v344, l0)
											mBase = m.M
											v347 = m.ExcPending
											if v347 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												F__ZN2ib5errorD2Ev(m, v329)
												mBase = m.M
												v349 = m.ExcPending
												if v349 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v51 == int32(0) {
														v435 = int32(0)
														if v17 == v435 {
															v447 = v435
														} else {
															v438 = v435
															v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
															v447 = v438
														}
														m.G0 = v11 + int32(160)
														return v447
													} else {
														v403 = v11 + int32(12)
														base.MemoryFill(m, v403, int32(0), int32(140))
														v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
														mBase = m.M
														v410 = m.ExcPending
														if v410 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v431 = m.ExcPending
															if v431 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
															v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
															mBase = m.M
															v416 = m.ExcPending
															if v416 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v431 = m.ExcPending
																if v431 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																mBase = m.M
																v420 = m.ExcPending
																if v420 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	F__ZN2ib4infoD2Ev(m, v409)
																	mBase = m.M
																	v433 = m.ExcPending
																	if v433 != 0 {
																		return int32(0)
																	} else {
																		v435 = int32(0)
																		if v17 == v435 {
																			v447 = v435
																		} else {
																			v438 = v435
																			v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																			v447 = v438
																		}
																		m.G0 = v11 + int32(160)
																		return v447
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
								v321 = int32(1)
								if v17 != 0 {
									v438 = v321
									v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
									v447 = v438
								} else {
									v447 = v321
								}
								m.G0 = v11 + int32(160)
								return v447
							}
						}
					}
				} else {
					if int32(1)<<(uint(v286)%32)&int32(6953) == int32(0) {
						if base.Ui32(int32(2)) <= base.Ui32(v286-int32(17854)) {
							v351 = v11 + int32(12)
							base.MemoryFill(m, v351, int32(0), int32(140))
							v357 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v351)
							mBase = m.M
							v358 = m.ExcPending
							if v358 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v431 = m.ExcPending
								if v431 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8923296)
								v363 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v357, v11+int32(156))
								mBase = m.M
								v364 = m.ExcPending
								if v364 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v431 = m.ExcPending
									if v431 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))))
									v366 = int32(8)
									v370 = v365<<(uint(v366)%32) | int32(base.Ui32(v365)>>(uint(v366)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))) = uint16(v370)
									v374 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v363, v11+v366)
									mBase = m.M
									v375 = m.ExcPending
									if v375 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921872)
										v380 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v374, v11+int32(156))
										mBase = m.M
										v381 = m.ExcPending
										if v381 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v17 != 0 {
												v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
												v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
												v385 = v383
											} else {
												v385 = int32(8953159)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v385
											v389 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v380, v11+int32(156))
											mBase = m.M
											v390 = m.ExcPending
											if v390 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v391 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v389, l0)
												mBase = m.M
												v392 = m.ExcPending
												if v392 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN2ib5errorD2Ev(m, v357)
													mBase = m.M
													v394 = m.ExcPending
													if v394 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v431 = m.ExcPending
														if v431 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v51 == int32(0) {
															v435 = int32(0)
															if v17 == v435 {
																v447 = v435
															} else {
																v438 = v435
																v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																v447 = v438
															}
															m.G0 = v11 + int32(160)
															return v447
														} else {
															v403 = v11 + int32(12)
															base.MemoryFill(m, v403, int32(0), int32(140))
															v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
															mBase = m.M
															v410 = m.ExcPending
															if v410 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v431 = m.ExcPending
																if v431 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
																v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
																mBase = m.M
																v416 = m.ExcPending
																if v416 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																	mBase = m.M
																	v420 = m.ExcPending
																	if v420 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v431 = m.ExcPending
																		if v431 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		F__ZN2ib4infoD2Ev(m, v409)
																		mBase = m.M
																		v433 = m.ExcPending
																		if v433 != 0 {
																			return int32(0)
																		} else {
																			v435 = int32(0)
																			if v17 == v435 {
																				v447 = v435
																			} else {
																				v438 = v435
																				v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																				v447 = v438
																			}
																			m.G0 = v11 + int32(160)
																			return v447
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
							v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v315 = F__Z19page_zip_decompressP14page_zip_des_tPhm(m, l0+int32(172), v313, int32(1))
							mBase = m.M
							v316 = m.ExcPending
							if v316 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v431 = m.ExcPending
								if v431 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v315 == int32(0) {
									v323 = v11 + int32(12)
									base.MemoryFill(m, v323, int32(0), int32(140))
									v329 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v323)
									mBase = m.M
									v330 = m.ExcPending
									if v330 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8918562)
										v335 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v329, v11+int32(156))
										mBase = m.M
										v336 = m.ExcPending
										if v336 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v17 != 0 {
												v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
												v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
												v340 = v338
											} else {
												v340 = int32(8953159)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v340
											v344 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v335, v11+int32(156))
											mBase = m.M
											v345 = m.ExcPending
											if v345 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v346 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v344, l0)
												mBase = m.M
												v347 = m.ExcPending
												if v347 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN2ib5errorD2Ev(m, v329)
													mBase = m.M
													v349 = m.ExcPending
													if v349 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v431 = m.ExcPending
														if v431 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v51 == int32(0) {
															v435 = int32(0)
															if v17 == v435 {
																v447 = v435
															} else {
																v438 = v435
																v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																v447 = v438
															}
															m.G0 = v11 + int32(160)
															return v447
														} else {
															v403 = v11 + int32(12)
															base.MemoryFill(m, v403, int32(0), int32(140))
															v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
															mBase = m.M
															v410 = m.ExcPending
															if v410 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v431 = m.ExcPending
																if v431 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
																v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
																mBase = m.M
																v416 = m.ExcPending
																if v416 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																	mBase = m.M
																	v420 = m.ExcPending
																	if v420 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v431 = m.ExcPending
																		if v431 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		F__ZN2ib4infoD2Ev(m, v409)
																		mBase = m.M
																		v433 = m.ExcPending
																		if v433 != 0 {
																			return int32(0)
																		} else {
																			v435 = int32(0)
																			if v17 == v435 {
																				v447 = v435
																			} else {
																				v438 = v435
																				v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																				v447 = v438
																			}
																			m.G0 = v11 + int32(160)
																			return v447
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
									v321 = int32(1)
									if v17 != 0 {
										v438 = v321
										v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
										v447 = v438
									} else {
										v447 = v321
									}
									m.G0 = v11 + int32(160)
									return v447
								}
							}
						}
					} else {
						v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						v298 = base.AtomicLoad32_16u(m, l0, int32(178))
						v300 = v298 & int32(7)
						if v300 != 0 {
							v303 = int32(512) << (uint(v300) % 32)
						} else {
							v303 = int32(0)
						}
						if v303 == int32(0) {
						} else {
							base.MemoryCopy(m, v295, v13, v303)
						}
						v321 = int32(1)
						if v17 != 0 {
							v438 = v321
							v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
							v447 = v438
						} else {
							v447 = v321
						}
						m.G0 = v11 + int32(160)
						return v447
					}
				}
			} else {
				v64 = v15 & int32(7)
				if v64 != 0 {
					v67 = int32(512) << (uint(v64) % 32)
				} else {
					v67 = int32(0)
				}
				v74 = m.G0
				v76 = v74 - int32(16)
				m.G0 = v76
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = v67
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v13
				v82 = F__Z13buf_is_zeroesN3st_4spanIKhEE(m, v76+int32(8))
				mBase = m.M
				if v82 != 0 {
					v131 = int32(1)
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					v90 = int32(8)
					v94 = int32(base.Ui32((v84^base.I32_rotr(v84, int32(16)))&int32(-16711936))>>(uint(v90)%32)) ^ base.I32_rotr(v84, v90)
					v95 = int32(0)
					v97 = v13 + int32(4)
					v99 = F_my_crc32c(m, v95, v97, int32(12))
					mBase = m.M
					v102 = v13 + int32(24)
					v104 = F_my_crc32c(m, v95, v102, int32(2))
					mBase = m.M
					v107 = int32(34)
					v108 = v13 + v107
					v110 = v67 - v107
					v111 = F_my_crc32c(m, v95, v108, v110)
					mBase = m.M
					if v94 == v99^v104^v111 {
						v131 = int32(1)
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621300, 0, 4)))
						switch v116 - int32(1) {
						case 0, 2:
							v131 = int32(0)
						default:
							if v84 == int32(-272716322) {
								v131 = int32(1)
							} else {
								v124 = F_adler32(m, int32(0), v97, int32(12))
								mBase = m.M
								v126 = F_adler32(m, v124, v102, int32(2))
								mBase = m.M
								v127 = F_adler32(m, v126, v108, v110)
								mBase = m.M
								v131 = base.B2i32(v127 == v94)
							}
						}
					}
				}
				m.G0 = v76 + int32(16)
				if v131 != 0 {
					v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))))
					v280 = int32(8)
					v286 = (v279<<(uint(v280)%32) | int32(base.Ui32(v279)>>(uint(v280)%32))) & int32(65535)
					if base.Ui32(int32(12)) < base.Ui32(v286) {
						if base.Ui32(int32(2)) <= base.Ui32(v286-int32(17854)) {
							v351 = v11 + int32(12)
							base.MemoryFill(m, v351, int32(0), int32(140))
							v357 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v351)
							mBase = m.M
							v358 = m.ExcPending
							if v358 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v431 = m.ExcPending
								if v431 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8923296)
								v363 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v357, v11+int32(156))
								mBase = m.M
								v364 = m.ExcPending
								if v364 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v431 = m.ExcPending
									if v431 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))))
									v366 = int32(8)
									v370 = v365<<(uint(v366)%32) | int32(base.Ui32(v365)>>(uint(v366)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))) = uint16(v370)
									v374 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v363, v11+v366)
									mBase = m.M
									v375 = m.ExcPending
									if v375 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921872)
										v380 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v374, v11+int32(156))
										mBase = m.M
										v381 = m.ExcPending
										if v381 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v17 != 0 {
												v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
												v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
												v385 = v383
											} else {
												v385 = int32(8953159)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v385
											v389 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v380, v11+int32(156))
											mBase = m.M
											v390 = m.ExcPending
											if v390 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v391 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v389, l0)
												mBase = m.M
												v392 = m.ExcPending
												if v392 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN2ib5errorD2Ev(m, v357)
													mBase = m.M
													v394 = m.ExcPending
													if v394 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v431 = m.ExcPending
														if v431 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v51 == int32(0) {
															v435 = int32(0)
															if v17 == v435 {
																v447 = v435
															} else {
																v438 = v435
																v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																v447 = v438
															}
															m.G0 = v11 + int32(160)
															return v447
														} else {
															v403 = v11 + int32(12)
															base.MemoryFill(m, v403, int32(0), int32(140))
															v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
															mBase = m.M
															v410 = m.ExcPending
															if v410 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v431 = m.ExcPending
																if v431 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
																v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
																mBase = m.M
																v416 = m.ExcPending
																if v416 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																	mBase = m.M
																	v420 = m.ExcPending
																	if v420 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v431 = m.ExcPending
																		if v431 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		F__ZN2ib4infoD2Ev(m, v409)
																		mBase = m.M
																		v433 = m.ExcPending
																		if v433 != 0 {
																			return int32(0)
																		} else {
																			v435 = int32(0)
																			if v17 == v435 {
																				v447 = v435
																			} else {
																				v438 = v435
																				v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																				v447 = v438
																			}
																			m.G0 = v11 + int32(160)
																			return v447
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
							v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v315 = F__Z19page_zip_decompressP14page_zip_des_tPhm(m, l0+int32(172), v313, int32(1))
							mBase = m.M
							v316 = m.ExcPending
							if v316 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v431 = m.ExcPending
								if v431 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v315 == int32(0) {
									v323 = v11 + int32(12)
									base.MemoryFill(m, v323, int32(0), int32(140))
									v329 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v323)
									mBase = m.M
									v330 = m.ExcPending
									if v330 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8918562)
										v335 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v329, v11+int32(156))
										mBase = m.M
										v336 = m.ExcPending
										if v336 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v17 != 0 {
												v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
												v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
												v340 = v338
											} else {
												v340 = int32(8953159)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v340
											v344 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v335, v11+int32(156))
											mBase = m.M
											v345 = m.ExcPending
											if v345 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v346 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v344, l0)
												mBase = m.M
												v347 = m.ExcPending
												if v347 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN2ib5errorD2Ev(m, v329)
													mBase = m.M
													v349 = m.ExcPending
													if v349 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v431 = m.ExcPending
														if v431 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v51 == int32(0) {
															v435 = int32(0)
															if v17 == v435 {
																v447 = v435
															} else {
																v438 = v435
																v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																v447 = v438
															}
															m.G0 = v11 + int32(160)
															return v447
														} else {
															v403 = v11 + int32(12)
															base.MemoryFill(m, v403, int32(0), int32(140))
															v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
															mBase = m.M
															v410 = m.ExcPending
															if v410 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v431 = m.ExcPending
																if v431 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
																v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
																mBase = m.M
																v416 = m.ExcPending
																if v416 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																	mBase = m.M
																	v420 = m.ExcPending
																	if v420 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v431 = m.ExcPending
																		if v431 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		F__ZN2ib4infoD2Ev(m, v409)
																		mBase = m.M
																		v433 = m.ExcPending
																		if v433 != 0 {
																			return int32(0)
																		} else {
																			v435 = int32(0)
																			if v17 == v435 {
																				v447 = v435
																			} else {
																				v438 = v435
																				v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																				v447 = v438
																			}
																			m.G0 = v11 + int32(160)
																			return v447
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
									v321 = int32(1)
									if v17 != 0 {
										v438 = v321
										v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
										v447 = v438
									} else {
										v447 = v321
									}
									m.G0 = v11 + int32(160)
									return v447
								}
							}
						}
					} else {
						if int32(1)<<(uint(v286)%32)&int32(6953) == int32(0) {
							if base.Ui32(int32(2)) <= base.Ui32(v286-int32(17854)) {
								v351 = v11 + int32(12)
								base.MemoryFill(m, v351, int32(0), int32(140))
								v357 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v351)
								mBase = m.M
								v358 = m.ExcPending
								if v358 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v431 = m.ExcPending
									if v431 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8923296)
									v363 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v357, v11+int32(156))
									mBase = m.M
									v364 = m.ExcPending
									if v364 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 2))))
										v366 = int32(8)
										v370 = v365<<(uint(v366)%32) | int32(base.Ui32(v365)>>(uint(v366)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))) = uint16(v370)
										v374 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v363, v11+v366)
										mBase = m.M
										v375 = m.ExcPending
										if v375 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921872)
											v380 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v374, v11+int32(156))
											mBase = m.M
											v381 = m.ExcPending
											if v381 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v17 != 0 {
													v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
													v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
													v385 = v383
												} else {
													v385 = int32(8953159)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v385
												v389 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v380, v11+int32(156))
												mBase = m.M
												v390 = m.ExcPending
												if v390 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v391 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v389, l0)
													mBase = m.M
													v392 = m.ExcPending
													if v392 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v431 = m.ExcPending
														if v431 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														F__ZN2ib5errorD2Ev(m, v357)
														mBase = m.M
														v394 = m.ExcPending
														if v394 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v431 = m.ExcPending
															if v431 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v51 == int32(0) {
																v435 = int32(0)
																if v17 == v435 {
																	v447 = v435
																} else {
																	v438 = v435
																	v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																	v447 = v438
																}
																m.G0 = v11 + int32(160)
																return v447
															} else {
																v403 = v11 + int32(12)
																base.MemoryFill(m, v403, int32(0), int32(140))
																v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
																mBase = m.M
																v410 = m.ExcPending
																if v410 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
																	v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
																	mBase = m.M
																	v416 = m.ExcPending
																	if v416 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v431 = m.ExcPending
																		if v431 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																		mBase = m.M
																		v420 = m.ExcPending
																		if v420 != 0 {
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v431 = m.ExcPending
																			if v431 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			F__ZN2ib4infoD2Ev(m, v409)
																			mBase = m.M
																			v433 = m.ExcPending
																			if v433 != 0 {
																				return int32(0)
																			} else {
																				v435 = int32(0)
																				if v17 == v435 {
																					v447 = v435
																				} else {
																					v438 = v435
																					v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																					v447 = v438
																				}
																				m.G0 = v11 + int32(160)
																				return v447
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
								v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
								v315 = F__Z19page_zip_decompressP14page_zip_des_tPhm(m, l0+int32(172), v313, int32(1))
								mBase = m.M
								v316 = m.ExcPending
								if v316 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v431 = m.ExcPending
									if v431 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v315 == int32(0) {
										v323 = v11 + int32(12)
										base.MemoryFill(m, v323, int32(0), int32(140))
										v329 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v323)
										mBase = m.M
										v330 = m.ExcPending
										if v330 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8918562)
											v335 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v329, v11+int32(156))
											mBase = m.M
											v336 = m.ExcPending
											if v336 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v17 != 0 {
													v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
													v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
													v340 = v338
												} else {
													v340 = int32(8953159)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v340
												v344 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v335, v11+int32(156))
												mBase = m.M
												v345 = m.ExcPending
												if v345 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v346 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v344, l0)
													mBase = m.M
													v347 = m.ExcPending
													if v347 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v431 = m.ExcPending
														if v431 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														F__ZN2ib5errorD2Ev(m, v329)
														mBase = m.M
														v349 = m.ExcPending
														if v349 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v431 = m.ExcPending
															if v431 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v51 == int32(0) {
																v435 = int32(0)
																if v17 == v435 {
																	v447 = v435
																} else {
																	v438 = v435
																	v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																	v447 = v438
																}
																m.G0 = v11 + int32(160)
																return v447
															} else {
																v403 = v11 + int32(12)
																base.MemoryFill(m, v403, int32(0), int32(140))
																v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
																mBase = m.M
																v410 = m.ExcPending
																if v410 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v431 = m.ExcPending
																	if v431 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
																	v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
																	mBase = m.M
																	v416 = m.ExcPending
																	if v416 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v431 = m.ExcPending
																		if v431 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																		mBase = m.M
																		v420 = m.ExcPending
																		if v420 != 0 {
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v431 = m.ExcPending
																			if v431 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			F__ZN2ib4infoD2Ev(m, v409)
																			mBase = m.M
																			v433 = m.ExcPending
																			if v433 != 0 {
																				return int32(0)
																			} else {
																				v435 = int32(0)
																				if v17 == v435 {
																					v447 = v435
																				} else {
																					v438 = v435
																					v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																					v447 = v438
																				}
																				m.G0 = v11 + int32(160)
																				return v447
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
										v321 = int32(1)
										if v17 != 0 {
											v438 = v321
											v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
											v447 = v438
										} else {
											v447 = v321
										}
										m.G0 = v11 + int32(160)
										return v447
									}
								}
							}
						} else {
							v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v298 = base.AtomicLoad32_16u(m, l0, int32(178))
							v300 = v298 & int32(7)
							if v300 != 0 {
								v303 = int32(512) << (uint(v300) % 32)
							} else {
								v303 = int32(0)
							}
							if v303 == int32(0) {
							} else {
								base.MemoryCopy(m, v295, v13, v303)
							}
							v321 = int32(1)
							if v17 != 0 {
								v438 = v321
								v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
								v447 = v438
							} else {
								v447 = v321
							}
							m.G0 = v11 + int32(160)
							return v447
						}
					}
				} else {
					v140 = v11 + int32(12)
					base.MemoryFill(m, v140, int32(0), int32(140))
					v146 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v140)
					mBase = m.M
					v147 = m.ExcPending
					if v147 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v431 = m.ExcPending
						if v431 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8920366)
						v152 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v146, v11+int32(156))
						mBase = m.M
						v153 = m.ExcPending
						if v153 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v431 = m.ExcPending
							if v431 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v17 != 0 {
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
								v157 = v155
							} else {
								v157 = int32(8953159)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v157
							v161 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v152, v11+int32(8))
							mBase = m.M
							v162 = m.ExcPending
							if v162 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v431 = m.ExcPending
								if v431 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v163 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v161, l0)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v431 = m.ExcPending
									if v431 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8929664)
									v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v163, v11+int32(156))
									mBase = m.M
									v170 = m.ExcPending
									if v170 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v431 = m.ExcPending
										if v431 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
										v177 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(base.Ui32((v171^base.I32_rotr(v171, int32(16)))&int32(-16711936))>>(uint(v177)%32)) ^ base.I32_rotr(v171, v177)
										v185 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v169, v11+int32(4))
										mBase = m.M
										v186 = m.ExcPending
										if v186 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v431 = m.ExcPending
											if v431 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8929794)
											v191 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v185, v11+int32(156))
											mBase = m.M
											v192 = m.ExcPending
											if v192 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v431 = m.ExcPending
												if v431 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v202 = int32(0)
												v204 = F_my_crc32c(m, v202, v13+int32(4), int32(12))
												mBase = m.M
												v207 = F_my_crc32c(m, v202, v13+int32(24), int32(2))
												mBase = m.M
												v210 = int32(34)
												v214 = F_my_crc32c(m, v202, v13+v210, v67-v210)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v204 ^ v207 ^ v214
												v228 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v191, v11)
												mBase = m.M
												v229 = m.ExcPending
												if v229 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v431 = m.ExcPending
													if v431 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8929783)
													v234 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v228, v11+int32(156))
													mBase = m.M
													v235 = m.ExcPending
													if v235 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v431 = m.ExcPending
														if v431 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v261 = F_adler32(m, int32(0), v13+int32(4), int32(12))
														mBase = m.M
														v263 = F_adler32(m, v261, v13+int32(24), int32(2))
														mBase = m.M
														v264 = int32(34)
														v268 = F_adler32(m, v263, v13+v264, v67-v264)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = v268
														v273 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v234, v11+int32(156))
														mBase = m.M
														v274 = m.ExcPending
														if v274 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v431 = m.ExcPending
															if v431 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															F__ZN2ib5errorD2Ev(m, v146)
															mBase = m.M
															v276 = m.ExcPending
															if v276 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v431 = m.ExcPending
																if v431 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v51 == int32(0) {
																	v435 = int32(0)
																	if v17 == v435 {
																		v447 = v435
																	} else {
																		v438 = v435
																		v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																		v447 = v438
																	}
																	m.G0 = v11 + int32(160)
																	return v447
																} else {
																	v403 = v11 + int32(12)
																	base.MemoryFill(m, v403, int32(0), int32(140))
																	v409 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v403)
																	mBase = m.M
																	v410 = m.ExcPending
																	if v410 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v431 = m.ExcPending
																		if v431 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 156, 4))) = int32(8921134)
																		v415 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v409, v11+int32(156))
																		mBase = m.M
																		v416 = m.ExcPending
																		if v416 != 0 {
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v431 = m.ExcPending
																			if v431 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			v419 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v415, v11+int32(152))
																			mBase = m.M
																			v420 = m.ExcPending
																			if v420 != 0 {
																				m.ExcPending = 0
																				m.G0 = v11
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v431 = m.ExcPending
																				if v431 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				F__ZN2ib4infoD2Ev(m, v409)
																				mBase = m.M
																				v433 = m.ExcPending
																				if v433 != 0 {
																					return int32(0)
																				} else {
																					v435 = int32(0)
																					if v17 == v435 {
																						v447 = v435
																					} else {
																						v438 = v435
																						v446 = base.AtomicRmwSub32(m, v17, int32(92), int32(1))
																						v447 = v438
																					}
																					m.G0 = v11 + int32(160)
																					return v447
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
						}
					}
				}
			}
		}
	}
}
func F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v9
	return v61
L2:
	;
	v17 = v12
	v20 = v13
	v21 = int32(1)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v61 = int32(0)
	goto L1
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v30 = v21
	goto L7
L6:
	;
	goto L4
L7:
	;
	v33 = v30 << (uint(int32(1)) % 32)
	if v30&v23 != 0 {
		v30 = v33
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v35 = int32(1)
	v36 = F__ZN9store_key4copyEP3THD(m, v20, l0)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	if v36&int32(1) != 0 {
		v61 = v35
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v42&v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 1))))
	if v45 != 0 {
		v61 = v35
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v48 != 0 {
		v17 = v17 + int32(4)
		v20 = v48
		v21 = v33
		goto L5
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	goto L6
}
func F__Z18fts_doc_ids_createv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v1 = int32(0)
	v9 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1, int32(512), v1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v25 = v16
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9
			v25 = v9
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4)))
		v30 = v28 + int32(8)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(24))), 0, 4)))
		if base.Ui32(v33) < base.Ui32(v30) {
			v37 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(8))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				if v37 == int32(0) {
					v56 = int32(0)
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(36))), 0, 4)))
					v46 = v37
					v47 = v43
					v48 = v43 + int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4))) = v48
					v56 = v46 + v47
				}
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(24))), 0, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4)))
				v65 = v63 + int32(16)
				if base.Ui32(v60) < base.Ui32(v65) {
					v69 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(16))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						if v69 == int32(0) {
							v88 = int32(0)
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(36))), 0, 4)))
							v78 = v69
							v79 = v75
							v80 = v75 + int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4))) = v80
							v88 = v78 + v79
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = int32(12399)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = int32(12400)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(12401)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v88
						v99 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v88, int32(8), int32(32))
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v99
							return v56
						}
					}
				} else {
					v78 = v57
					v79 = v63
					v80 = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4))) = v80
					v88 = v78 + v79
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = int32(12399)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = int32(12400)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(12401)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v88
					v99 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v88, int32(8), int32(32))
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v99
						return v56
					}
				}
			}
		} else {
			v46 = v25
			v47 = v28
			v48 = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4))) = v48
			v56 = v46 + v47
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(24))), 0, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4)))
			v65 = v63 + int32(16)
			if base.Ui32(v60) < base.Ui32(v65) {
				v69 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(16))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					if v69 == int32(0) {
						v88 = int32(0)
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(36))), 0, 4)))
						v78 = v69
						v79 = v75
						v80 = v75 + int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4))) = v80
						v88 = v78 + v79
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = int32(12399)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = int32(12400)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(12401)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v88
					v99 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v88, int32(8), int32(32))
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v99
						return v56
					}
				}
			} else {
				v78 = v57
				v79 = v63
				v80 = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4))) = v80
				v88 = v78 + v79
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = int32(12399)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = int32(12400)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(12401)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v88
				v99 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v88, int32(8), int32(32))
				mBase = m.M
				v100 = m.ExcPending
				if v100 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v99
					return v56
				}
			}
		}
	}
}
func F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v14 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v5, int32(512), v5)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v14
	goto L5
L4:
	;
	goto L5
L5:
	;
	v26 = F__Z15sel_node_createP16mem_block_info_t(m, v14)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v29 = F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m, v26, l1, v14, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4))) = int32(1)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(56))), 0, 4)))
	if l3 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 4)))
	F__Z14que_graph_freeP10que_fork_t(m, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L60
	}
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4))) = v39
	goto L12
L10:
	;
	goto L11
L11:
	;
	goto L18
L12:
	;
	v52 = F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m, l0, int32(0), l2, v39)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v52
	if v52 == int32(0) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4))) = v52
	v61 = F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m, v9+int32(12), l1, v39, int32(0))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v61 == int32(0) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4))) = v39
	goto L12
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4))) = v39
	v78 = F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m, l0, int32(0), l2, v39)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L25
L20:
	;
	goto L19
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v78
	switch v78 {
	case 0:
		goto L8
	default:
		goto L22
	case 15:
		goto L20
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4))) = v78
	v85 = F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m, v9+int32(12), l1, v39, int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	if v85 != 0 {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	goto L8
L25:
	;
	v89 = int32(0)
	v93 = base.AtomicRmwCmpxchg32(m, int32(27587584), v89, v89, int32(2147483647))
	goto L29
L26:
	;
	if v93 != 0 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	goto L26
L29:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L36
L35:
	;
	goto L34
L36:
	;
	v102 = F___pthread_mutex_lock(m, int32(27587712))
	mBase = m.M
	v104 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(128), 4)))))
	if v104 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L8
L38:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L1
	} else {
		goto L59
	}
L39:
	;
	goto L43
L40:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 57, 1))))
	if v107&int32(1) == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m, v104)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	v114 = int32(27587584)
	goto L47
L44:
	;
	v151 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	goto L37
L46:
	;
	goto L44
L47:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v126 = int32(1)
	v130 = v125 & int32(2147483647)
	if v130 != v126 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v137 != 0 {
		goto L56
	} else {
		goto L57
	}
L49:
	;
	v133 = v125 - v126
	goto L51
L50:
	;
	v133 = int32(0)
	goto L51
L51:
	;
	if v130 != int32(2147483647) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v137 = v133
	goto L54
L53:
	;
	v137 = int32(0)
	goto L54
L54:
	;
	v139 = base.AtomicRmwCmpxchg32(m, v114, int32(0), v125, v137)
	if v139 != v125 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	goto L48
L56:
	;
	goto L46
L57:
	;
	v141 = int32(0)
	if base.B2i32(v124 == v141)&base.B2i32(v141 <= v125) != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	F___wasilibc_futex_wake_wasix(m, v114, v130)
	mBase = m.M
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1428, 4))) = int32(8953159)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	m.G0 = v9 + int32(16)
	return v169
}
func F__Z18resolve_const_itemP3THDPP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 248, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		if v14 != 0 {
			m.G0 = v9 + int32(16)
			return
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v18)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v22
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
					v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v11)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 116, 4)))
						v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v29)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return
						} else {
							v35 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m, v9+int32(12), v33)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return
							} else {
								if v35 != 0 {
									m.G0 = v9 + int32(16)
									return
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 500, 4)))
									v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, v37, l0, v11, l2)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return
									} else {
										if v40 == int32(0) {
											m.G0 = v9 + int32(16)
											return
										} else {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
											if v45 != int32(3) {
												v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l0+int32(184), l1, v50, v51)
												mBase = m.M
												v53 = m.ExcPending
												if v53 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v40
													m.G0 = v9 + int32(16)
													return
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v40
												m.G0 = v9 + int32(16)
												return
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
