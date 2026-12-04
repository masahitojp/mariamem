package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7Manager15captureCompleteERK5Frame(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int64
	_ = v74
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int64
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v166 int64
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int64
	_ = v242
	var v248 int32
	_ = v248
	var v249 int64
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int64
	_ = v267
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int64
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v314 int64
	_ = v314
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v348 int64
	_ = v348
	var v357 int32
	_ = v357
	var v358 int64
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v376 int64
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int64
	_ = v388
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int64
	_ = v408
	var v417 int32
	_ = v417
	var v418 int64
	_ = v418
	var v424 int32
	_ = v424
	var v432 int32
	_ = v432
	var v433 int64
	_ = v433
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v452 int64
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v469 int64
	_ = v469
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(176)
	m.G0 = v12
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 8)))
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 8)))
		if v18 != v19 {
			v21 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 1))) = uint8(v21)
		} else {
		}
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
		if v23 == int32(0) {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 1))))
			if v26 != 0 {
				v32 = int32(14)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8))) = int64(0)
				v38 = v32 | int32(7) + int32(1)
				v39 = F__Znwm(m, v38)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					v385 = v3
					v387 = int32(m.ExcTag)
					v388 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					if v23 == int32(0) {
					} else {
						if int32(0) <= base.I32_extend8_s(v385) {
						} else {
							v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
							v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
							if v397 == int32(0) {
							} else {
								v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v401 == int32(0) {
								} else {
									v405 = F_malloc_usable_size(m, v397)
									mBase = m.M
									v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
								}
							}
							F_dlfree(m, v397)
							mBase = m.M
						}
					}
					{
						m.ExcTag = uint32(v387)
						m.ExcVals[0] = uint64(v388)
						m.ExcPending = 1
					}
					v417 = int32(m.ExcTag)
					v418 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
					mBase = m.M
					v424 = m.ExcPending
					if v424 != 0 {
					} else {
						{
							m.ExcTag = uint32(v417)
							m.ExcVals[0] = uint64(v418)
							m.ExcPending = 1
						}
					}
					v432 = int32(m.ExcTag)
					v433 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F__ZNSt3__25mutex6unlockEv(m, l0)
					mBase = m.M
					v437 = m.ExcPending
					if v437 != 0 {
					} else {
						{
							m.ExcTag = uint32(v432)
							m.ExcVals[0] = uint64(v433)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4))) = v32
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v38 | int32(-2147483648)
					if v32 != 0 {
						if v26 != 0 {
							v48 = int32(8683119)
						} else {
							v48 = int32(8674617)
						}
						base.MemoryCopy(m, v39, v48, v32)
					} else {
					}
					v51 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v39)), 0, 1))) = uint8(v51)
					v74 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 8))) = v74
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 8))) = v74
					v78, v78__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v12, int32(128), v78, v78__h)
					v81 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v81
					v83 = int32(105)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 1))) = uint8(v83)
					v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8))) = v85
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v81
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 8))) = v74
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4)))
					v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 1))) = uint8(v81)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v12 + int32(156)
					v102 = base.B2i32(v93 < v81)
					if v93 < v81 {
						v103 = v92
					} else {
						v103 = v93
					}
					if v103 == int32(0) {
						v322 = v81
						v323 = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
						F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
						mBase = m.M
						v330 = m.ExcPending
						if v330 != 0 {
							v331 = int32(m.ExcTag)
							v332 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
							if v335 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
								v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
								if v335 == int32(0) {
								} else {
									v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v341 == int32(0) {
									} else {
										v345 = F_malloc_usable_size(m, v335)
										mBase = m.M
										v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
									}
								}
								F_dlfree(m, v335)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v331)
								m.ExcVals[0] = uint64(v332)
								m.ExcPending = 1
							}
							v357 = int32(m.ExcTag)
							v358 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
							if v23 != 0 {
								v379 = v361
							} else {
								if int32(0) <= v361 {
									v379 = v361
								} else {
									v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v365 == int32(0) {
									} else {
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v369 == int32(0) {
										} else {
											v373 = F_malloc_usable_size(m, v365)
											mBase = m.M
											v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
										}
									}
									F_dlfree(m, v365)
									mBase = m.M
									v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									v379 = v378
								}
							}
							{
								m.ExcTag = uint32(v357)
								m.ExcVals[0] = uint64(v358)
								m.ExcPending = 1
							}
							v385 = v379
							v387 = int32(m.ExcTag)
							v388 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if v23 == int32(0) {
							} else {
								if int32(0) <= base.I32_extend8_s(v385) {
								} else {
									v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v397 == int32(0) {
									} else {
										v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v401 == int32(0) {
										} else {
											v405 = F_malloc_usable_size(m, v397)
											mBase = m.M
											v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
										}
									}
									F_dlfree(m, v397)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v387)
								m.ExcVals[0] = uint64(v388)
								m.ExcPending = 1
							}
							v417 = int32(m.ExcTag)
							v418 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
							mBase = m.M
							v424 = m.ExcPending
							if v424 != 0 {
							} else {
								{
									m.ExcTag = uint32(v417)
									m.ExcVals[0] = uint64(v418)
									m.ExcPending = 1
								}
							}
							v432 = int32(m.ExcTag)
							v433 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v437 = m.ExcPending
							if v437 != 0 {
							} else {
								{
									m.ExcTag = uint32(v432)
									m.ExcVals[0] = uint64(v433)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
							if v439 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
								v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
								if v439 == int32(0) {
								} else {
									v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v445 == int32(0) {
									} else {
										v449 = F_malloc_usable_size(m, v439)
										mBase = m.M
										v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
									}
								}
								F_dlfree(m, v439)
								mBase = m.M
							} else {
							}
							v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
							if v454 < int32(0) {
								v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
								v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
								if v458 == int32(0) {
								} else {
									v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v462 == int32(0) {
									} else {
										v466 = F_malloc_usable_size(m, v458)
										mBase = m.M
										v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
									}
								}
								F_dlfree(m, v458)
								mBase = m.M
							} else {
							}
							v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
							if v471 == int32(0) {
								v490 = int32(0)
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v492 = m.ExcPending
								if v492 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(176)
									return v490
								}
							} else {
								v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
								if v476 != 0 {
									v490 = int32(0)
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v492 = m.ExcPending
									if v492 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(176)
										return v490
									}
								} else {
									v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
									v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
									m.T0[v478].(func(*base.Module, int32))(m, v471)
									mBase = m.M
									v480 = m.ExcPending
									if v480 != 0 {
										return int32(0)
									} else {
										F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
										mBase = m.M
										v482 = m.ExcPending
										if v482 != 0 {
											return int32(0)
										} else {
											v490 = int32(0)
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v492 = m.ExcPending
											if v492 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(176)
												return v490
											}
										}
									}
								}
							}
						}
					} else {
						if v103 < int32(0) {
							F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								v112 = int32(m.ExcTag)
								v113 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v117 = v12 + int32(168)
								v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
								if v120 != 0 {
								} else {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
									if v122 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
										F___wrap_free(m, v127)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v112)
									m.ExcVals[0] = uint64(v113)
									m.ExcPending = 1
								}
								v357 = int32(m.ExcTag)
								v358 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v23 != 0 {
									v379 = v361
								} else {
									if int32(0) <= v361 {
										v379 = v361
									} else {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v365 == int32(0) {
										} else {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v369 == int32(0) {
											} else {
												v373 = F_malloc_usable_size(m, v365)
												mBase = m.M
												v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
											}
										}
										F_dlfree(m, v365)
										mBase = m.M
										v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										v379 = v378
									}
								}
								{
									m.ExcTag = uint32(v357)
									m.ExcVals[0] = uint64(v358)
									m.ExcPending = 1
								}
								v385 = v379
								v387 = int32(m.ExcTag)
								v388 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v23 == int32(0) {
								} else {
									if int32(0) <= base.I32_extend8_s(v385) {
									} else {
										v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v397 == int32(0) {
										} else {
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v401 == int32(0) {
											} else {
												v405 = F_malloc_usable_size(m, v397)
												mBase = m.M
												v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
											}
										}
										F_dlfree(m, v397)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v387)
									m.ExcVals[0] = uint64(v388)
									m.ExcPending = 1
								}
								v417 = int32(m.ExcTag)
								v418 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
								mBase = m.M
								v424 = m.ExcPending
								if v424 != 0 {
								} else {
									{
										m.ExcTag = uint32(v417)
										m.ExcVals[0] = uint64(v418)
										m.ExcPending = 1
									}
								}
								v432 = int32(m.ExcTag)
								v433 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v437 = m.ExcPending
								if v437 != 0 {
								} else {
									{
										m.ExcTag = uint32(v432)
										m.ExcVals[0] = uint64(v433)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v110 = F__Znwm(m, v103)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								v112 = int32(m.ExcTag)
								v113 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v117 = v12 + int32(168)
								v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
								if v120 != 0 {
								} else {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
									if v122 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
										F___wrap_free(m, v127)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v112)
									m.ExcVals[0] = uint64(v113)
									m.ExcPending = 1
								}
								v357 = int32(m.ExcTag)
								v358 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v23 != 0 {
									v379 = v361
								} else {
									if int32(0) <= v361 {
										v379 = v361
									} else {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v365 == int32(0) {
										} else {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v369 == int32(0) {
											} else {
												v373 = F_malloc_usable_size(m, v365)
												mBase = m.M
												v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
											}
										}
										F_dlfree(m, v365)
										mBase = m.M
										v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										v379 = v378
									}
								}
								{
									m.ExcTag = uint32(v357)
									m.ExcVals[0] = uint64(v358)
									m.ExcPending = 1
								}
								v385 = v379
								v387 = int32(m.ExcTag)
								v388 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v23 == int32(0) {
								} else {
									if int32(0) <= base.I32_extend8_s(v385) {
									} else {
										v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v397 == int32(0) {
										} else {
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v401 == int32(0) {
											} else {
												v405 = F_malloc_usable_size(m, v397)
												mBase = m.M
												v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
											}
										}
										F_dlfree(m, v397)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v387)
									m.ExcVals[0] = uint64(v388)
									m.ExcPending = 1
								}
								v417 = int32(m.ExcTag)
								v418 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
								mBase = m.M
								v424 = m.ExcPending
								if v424 != 0 {
								} else {
									{
										m.ExcTag = uint32(v417)
										m.ExcVals[0] = uint64(v418)
										m.ExcPending = 1
									}
								}
								v432 = int32(m.ExcTag)
								v433 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v437 = m.ExcPending
								if v437 != 0 {
								} else {
									{
										m.ExcTag = uint32(v432)
										m.ExcVals[0] = uint64(v433)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v103 != 0 {
									if v93 < v81 {
										v319 = v91
									} else {
										v319 = v12 + int32(72)
									}
									base.MemoryCopy(m, v110, v319, v103)
								} else {
								}
								v322 = v110
								v323 = v103 + v110
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
								F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
								mBase = m.M
								v330 = m.ExcPending
								if v330 != 0 {
									v331 = int32(m.ExcTag)
									v332 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
									if v335 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
										v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
										if v335 == int32(0) {
										} else {
											v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v341 == int32(0) {
											} else {
												v345 = F_malloc_usable_size(m, v335)
												mBase = m.M
												v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
											}
										}
										F_dlfree(m, v335)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v331)
										m.ExcVals[0] = uint64(v332)
										m.ExcPending = 1
									}
									v357 = int32(m.ExcTag)
									v358 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									if v23 != 0 {
										v379 = v361
									} else {
										if int32(0) <= v361 {
											v379 = v361
										} else {
											v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v365 == int32(0) {
											} else {
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v369 == int32(0) {
												} else {
													v373 = F_malloc_usable_size(m, v365)
													mBase = m.M
													v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
												}
											}
											F_dlfree(m, v365)
											mBase = m.M
											v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
											v379 = v378
										}
									}
									{
										m.ExcTag = uint32(v357)
										m.ExcVals[0] = uint64(v358)
										m.ExcPending = 1
									}
									v385 = v379
									v387 = int32(m.ExcTag)
									v388 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									if v23 == int32(0) {
									} else {
										if int32(0) <= base.I32_extend8_s(v385) {
										} else {
											v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v397 == int32(0) {
											} else {
												v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v401 == int32(0) {
												} else {
													v405 = F_malloc_usable_size(m, v397)
													mBase = m.M
													v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
												}
											}
											F_dlfree(m, v397)
											mBase = m.M
										}
									}
									{
										m.ExcTag = uint32(v387)
										m.ExcVals[0] = uint64(v388)
										m.ExcPending = 1
									}
									v417 = int32(m.ExcTag)
									v418 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
									mBase = m.M
									v424 = m.ExcPending
									if v424 != 0 {
									} else {
										{
											m.ExcTag = uint32(v417)
											m.ExcVals[0] = uint64(v418)
											m.ExcPending = 1
										}
									}
									v432 = int32(m.ExcTag)
									v433 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v437 = m.ExcPending
									if v437 != 0 {
									} else {
										{
											m.ExcTag = uint32(v432)
											m.ExcVals[0] = uint64(v433)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
									if v439 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
										v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
										if v439 == int32(0) {
										} else {
											v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v445 == int32(0) {
											} else {
												v449 = F_malloc_usable_size(m, v439)
												mBase = m.M
												v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
											}
										}
										F_dlfree(m, v439)
										mBase = m.M
									} else {
									}
									v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									if v454 < int32(0) {
										v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v458 == int32(0) {
										} else {
											v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v462 == int32(0) {
											} else {
												v466 = F_malloc_usable_size(m, v458)
												mBase = m.M
												v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
											}
										}
										F_dlfree(m, v458)
										mBase = m.M
									} else {
									}
									v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
									if v471 == int32(0) {
										v490 = int32(0)
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v492 = m.ExcPending
										if v492 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(176)
											return v490
										}
									} else {
										v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
										if v476 != 0 {
											v490 = int32(0)
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v492 = m.ExcPending
											if v492 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(176)
												return v490
											}
										} else {
											v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
											v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
											m.T0[v478].(func(*base.Module, int32))(m, v471)
											mBase = m.M
											v480 = m.ExcPending
											if v480 != 0 {
												return int32(0)
											} else {
												F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
												mBase = m.M
												v482 = m.ExcPending
												if v482 != 0 {
													return int32(0)
												} else {
													v490 = int32(0)
													F__ZNSt3__25mutex6unlockEv(m, l0)
													mBase = m.M
													v492 = m.ExcPending
													if v492 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(176)
														return v490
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
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
				if v28 != int32(2) {
					v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 8)))
					if v134 != v18 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8562871)
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
						v141 = F_fprintf(m, v139, int32(8935197), v12)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							v357 = int32(m.ExcTag)
							v358 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
							if v23 != 0 {
								v379 = v361
							} else {
								if int32(0) <= v361 {
									v379 = v361
								} else {
									v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v365 == int32(0) {
									} else {
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v369 == int32(0) {
										} else {
											v373 = F_malloc_usable_size(m, v365)
											mBase = m.M
											v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
										}
									}
									F_dlfree(m, v365)
									mBase = m.M
									v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									v379 = v378
								}
							}
							{
								m.ExcTag = uint32(v357)
								m.ExcVals[0] = uint64(v358)
								m.ExcPending = 1
							}
							v385 = v379
							v387 = int32(m.ExcTag)
							v388 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if v23 == int32(0) {
							} else {
								if int32(0) <= base.I32_extend8_s(v385) {
								} else {
									v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v397 == int32(0) {
									} else {
										v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v401 == int32(0) {
										} else {
											v405 = F_malloc_usable_size(m, v397)
											mBase = m.M
											v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
										}
									}
									F_dlfree(m, v397)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v387)
								m.ExcVals[0] = uint64(v388)
								m.ExcPending = 1
							}
							v417 = int32(m.ExcTag)
							v418 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
							mBase = m.M
							v424 = m.ExcPending
							if v424 != 0 {
							} else {
								{
									m.ExcTag = uint32(v417)
									m.ExcVals[0] = uint64(v418)
									m.ExcPending = 1
								}
							}
							v432 = int32(m.ExcTag)
							v433 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v437 = m.ExcPending
							if v437 != 0 {
							} else {
								{
									m.ExcTag = uint32(v432)
									m.ExcVals[0] = uint64(v433)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							F_exit(m, int32(2))
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								v432 = int32(m.ExcTag)
								v433 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v437 = m.ExcPending
								if v437 != 0 {
								} else {
									{
										m.ExcTag = uint32(v432)
										m.ExcVals[0] = uint64(v433)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					} else {
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8))) = int64(0)
						v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 8)))
						F__ZN7Manager13statsUnlockedEv(m, v12+int32(4), l0)
						mBase = m.M
						v153 = m.ExcPending
						if v153 != 0 {
							v275 = int32(m.ExcTag)
							v276 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
							mBase = m.M
							v282 = m.ExcPending
							if v282 != 0 {
								v357 = int32(m.ExcTag)
								v358 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v23 != 0 {
									v379 = v361
								} else {
									if int32(0) <= v361 {
										v379 = v361
									} else {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v365 == int32(0) {
										} else {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v369 == int32(0) {
											} else {
												v373 = F_malloc_usable_size(m, v365)
												mBase = m.M
												v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
											}
										}
										F_dlfree(m, v365)
										mBase = m.M
										v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										v379 = v378
									}
								}
								{
									m.ExcTag = uint32(v357)
									m.ExcVals[0] = uint64(v358)
									m.ExcPending = 1
								}
								v385 = v379
								v387 = int32(m.ExcTag)
								v388 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v23 == int32(0) {
								} else {
									if int32(0) <= base.I32_extend8_s(v385) {
									} else {
										v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v397 == int32(0) {
										} else {
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v401 == int32(0) {
											} else {
												v405 = F_malloc_usable_size(m, v397)
												mBase = m.M
												v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
											}
										}
										F_dlfree(m, v397)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v387)
									m.ExcVals[0] = uint64(v388)
									m.ExcPending = 1
								}
								v417 = int32(m.ExcTag)
								v418 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
								mBase = m.M
								v424 = m.ExcPending
								if v424 != 0 {
								} else {
									{
										m.ExcTag = uint32(v417)
										m.ExcVals[0] = uint64(v418)
										m.ExcPending = 1
									}
								}
							} else {
								{
									m.ExcTag = uint32(v275)
									m.ExcVals[0] = uint64(v276)
									m.ExcPending = 1
								}
							}
							v432 = int32(m.ExcTag)
							v433 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v437 = m.ExcPending
							if v437 != 0 {
							} else {
								{
									m.ExcTag = uint32(v432)
									m.ExcVals[0] = uint64(v433)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v154 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = v154
							v156 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v156
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8))) = v154
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v156
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 8))) = v149
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v146
							v164 = int32(114)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))) = uint8(v164)
							v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v166
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v156
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 8))) = v154
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							v174 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 1))) = uint8(v156)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v12 + int32(156)
							v181 = base.B2i32(v174 < int32(0))
							if v174 < int32(0) {
								v182 = v173
							} else {
								v182 = v174
							}
							if v182 != 0 {
								if v182 < int32(0) {
									F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
									mBase = m.M
									v186 = m.ExcPending
									if v186 != 0 {
										v189 = int32(m.ExcTag)
										v190 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v194 = v12 + int32(168)
										v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 1))))
										if v197 != 0 {
										} else {
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
											if v199 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4))) = v199
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
												v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
												v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4)))
												F___wrap_free(m, v204)
												mBase = m.M
											}
										}
										{
											m.ExcTag = uint32(v189)
											m.ExcVals[0] = uint64(v190)
											m.ExcPending = 1
										}
										v248 = int32(m.ExcTag)
										v249 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
										if v252 < int32(0) {
											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
											if v256 == int32(0) {
											} else {
												v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v260 == int32(0) {
												} else {
													v264 = F_malloc_usable_size(m, v256)
													mBase = m.M
													v267 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v264))
												}
											}
											F_dlfree(m, v256)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v248)
											m.ExcVals[0] = uint64(v249)
											m.ExcPending = 1
										}
										v275 = int32(m.ExcTag)
										v276 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
										mBase = m.M
										v282 = m.ExcPending
										if v282 != 0 {
											v357 = int32(m.ExcTag)
											v358 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
											if v23 != 0 {
												v379 = v361
											} else {
												if int32(0) <= v361 {
													v379 = v361
												} else {
													v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
													v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
													if v365 == int32(0) {
													} else {
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v369 == int32(0) {
														} else {
															v373 = F_malloc_usable_size(m, v365)
															mBase = m.M
															v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
														}
													}
													F_dlfree(m, v365)
													mBase = m.M
													v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
													v379 = v378
												}
											}
											{
												m.ExcTag = uint32(v357)
												m.ExcVals[0] = uint64(v358)
												m.ExcPending = 1
											}
											v385 = v379
											v387 = int32(m.ExcTag)
											v388 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											if v23 == int32(0) {
											} else {
												if int32(0) <= base.I32_extend8_s(v385) {
												} else {
													v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
													v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
													if v397 == int32(0) {
													} else {
														v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v401 == int32(0) {
														} else {
															v405 = F_malloc_usable_size(m, v397)
															mBase = m.M
															v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
														}
													}
													F_dlfree(m, v397)
													mBase = m.M
												}
											}
											{
												m.ExcTag = uint32(v387)
												m.ExcVals[0] = uint64(v388)
												m.ExcPending = 1
											}
											v417 = int32(m.ExcTag)
											v418 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
											mBase = m.M
											v424 = m.ExcPending
											if v424 != 0 {
											} else {
												{
													m.ExcTag = uint32(v417)
													m.ExcVals[0] = uint64(v418)
													m.ExcPending = 1
												}
											}
										} else {
											{
												m.ExcTag = uint32(v275)
												m.ExcVals[0] = uint64(v276)
												m.ExcPending = 1
											}
										}
										v432 = int32(m.ExcTag)
										v433 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v437 = m.ExcPending
										if v437 != 0 {
										} else {
											{
												m.ExcTag = uint32(v432)
												m.ExcVals[0] = uint64(v433)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v187 = F__Znwm(m, v182)
									mBase = m.M
									v188 = m.ExcPending
									if v188 != 0 {
										v189 = int32(m.ExcTag)
										v190 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v194 = v12 + int32(168)
										v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 1))))
										if v197 != 0 {
										} else {
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
											if v199 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4))) = v199
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
												v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
												v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4)))
												F___wrap_free(m, v204)
												mBase = m.M
											}
										}
										{
											m.ExcTag = uint32(v189)
											m.ExcVals[0] = uint64(v190)
											m.ExcPending = 1
										}
										v248 = int32(m.ExcTag)
										v249 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
										if v252 < int32(0) {
											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
											if v256 == int32(0) {
											} else {
												v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v260 == int32(0) {
												} else {
													v264 = F_malloc_usable_size(m, v256)
													mBase = m.M
													v267 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v264))
												}
											}
											F_dlfree(m, v256)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v248)
											m.ExcVals[0] = uint64(v249)
											m.ExcPending = 1
										}
										v275 = int32(m.ExcTag)
										v276 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
										mBase = m.M
										v282 = m.ExcPending
										if v282 != 0 {
											v357 = int32(m.ExcTag)
											v358 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
											if v23 != 0 {
												v379 = v361
											} else {
												if int32(0) <= v361 {
													v379 = v361
												} else {
													v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
													v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
													if v365 == int32(0) {
													} else {
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v369 == int32(0) {
														} else {
															v373 = F_malloc_usable_size(m, v365)
															mBase = m.M
															v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
														}
													}
													F_dlfree(m, v365)
													mBase = m.M
													v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
													v379 = v378
												}
											}
											{
												m.ExcTag = uint32(v357)
												m.ExcVals[0] = uint64(v358)
												m.ExcPending = 1
											}
											v385 = v379
											v387 = int32(m.ExcTag)
											v388 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											if v23 == int32(0) {
											} else {
												if int32(0) <= base.I32_extend8_s(v385) {
												} else {
													v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
													v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
													if v397 == int32(0) {
													} else {
														v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v401 == int32(0) {
														} else {
															v405 = F_malloc_usable_size(m, v397)
															mBase = m.M
															v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
														}
													}
													F_dlfree(m, v397)
													mBase = m.M
												}
											}
											{
												m.ExcTag = uint32(v387)
												m.ExcVals[0] = uint64(v388)
												m.ExcPending = 1
											}
											v417 = int32(m.ExcTag)
											v418 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
											mBase = m.M
											v424 = m.ExcPending
											if v424 != 0 {
											} else {
												{
													m.ExcTag = uint32(v417)
													m.ExcVals[0] = uint64(v418)
													m.ExcPending = 1
												}
											}
										} else {
											{
												m.ExcTag = uint32(v275)
												m.ExcVals[0] = uint64(v276)
												m.ExcPending = 1
											}
										}
										v432 = int32(m.ExcTag)
										v433 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v437 = m.ExcPending
										if v437 != 0 {
										} else {
											{
												m.ExcTag = uint32(v432)
												m.ExcVals[0] = uint64(v433)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										if v182 != 0 {
											if v174 < int32(0) {
												v213 = v172
											} else {
												v213 = v12 + int32(4)
											}
											base.MemoryCopy(m, v187, v213, v182)
										} else {
										}
										v216 = v187
										v217 = v182 + v187
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v217
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v217
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v216
										F__ZN7Manager4emitE5Frame(m, l0, v12+int32(16))
										mBase = m.M
										v224 = m.ExcPending
										if v224 != 0 {
											v225 = int32(m.ExcTag)
											v226 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
											if v229 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v229
												v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
												if v229 == int32(0) {
												} else {
													v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v235 == int32(0) {
													} else {
														v239 = F_malloc_usable_size(m, v229)
														mBase = m.M
														v242 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v239))
													}
												}
												F_dlfree(m, v229)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v225)
												m.ExcVals[0] = uint64(v226)
												m.ExcPending = 1
											}
											v248 = int32(m.ExcTag)
											v249 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
											if v252 < int32(0) {
												v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
												if v256 == int32(0) {
												} else {
													v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v260 == int32(0) {
													} else {
														v264 = F_malloc_usable_size(m, v256)
														mBase = m.M
														v267 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v264))
													}
												}
												F_dlfree(m, v256)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v248)
												m.ExcVals[0] = uint64(v249)
												m.ExcPending = 1
											}
											v275 = int32(m.ExcTag)
											v276 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
											mBase = m.M
											v282 = m.ExcPending
											if v282 != 0 {
												v357 = int32(m.ExcTag)
												v358 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
												if v23 != 0 {
													v379 = v361
												} else {
													if int32(0) <= v361 {
														v379 = v361
													} else {
														v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
														v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
														if v365 == int32(0) {
														} else {
															v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v369 == int32(0) {
															} else {
																v373 = F_malloc_usable_size(m, v365)
																mBase = m.M
																v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
															}
														}
														F_dlfree(m, v365)
														mBase = m.M
														v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
														v379 = v378
													}
												}
												{
													m.ExcTag = uint32(v357)
													m.ExcVals[0] = uint64(v358)
													m.ExcPending = 1
												}
												v385 = v379
												v387 = int32(m.ExcTag)
												v388 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												if v23 == int32(0) {
												} else {
													if int32(0) <= base.I32_extend8_s(v385) {
													} else {
														v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
														v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
														if v397 == int32(0) {
														} else {
															v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v401 == int32(0) {
															} else {
																v405 = F_malloc_usable_size(m, v397)
																mBase = m.M
																v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
															}
														}
														F_dlfree(m, v397)
														mBase = m.M
													}
												}
												{
													m.ExcTag = uint32(v387)
													m.ExcVals[0] = uint64(v388)
													m.ExcPending = 1
												}
												v417 = int32(m.ExcTag)
												v418 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
												mBase = m.M
												v424 = m.ExcPending
												if v424 != 0 {
												} else {
													{
														m.ExcTag = uint32(v417)
														m.ExcVals[0] = uint64(v418)
														m.ExcPending = 1
													}
												}
											} else {
												{
													m.ExcTag = uint32(v275)
													m.ExcVals[0] = uint64(v276)
													m.ExcPending = 1
												}
											}
											v432 = int32(m.ExcTag)
											v433 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v437 = m.ExcPending
											if v437 != 0 {
											} else {
												{
													m.ExcTag = uint32(v432)
													m.ExcVals[0] = uint64(v433)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
											if v284 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v284
												v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
												if v284 == int32(0) {
												} else {
													v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v290 == int32(0) {
													} else {
														v294 = F_malloc_usable_size(m, v284)
														mBase = m.M
														v297 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v294))
													}
												}
												F_dlfree(m, v284)
												mBase = m.M
											} else {
											}
											v299 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
											if v299 < int32(0) {
												v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
												if v303 == int32(0) {
												} else {
													v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v307 == int32(0) {
													} else {
														v311 = F_malloc_usable_size(m, v303)
														mBase = m.M
														v314 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v311))
													}
												}
												F_dlfree(m, v303)
												mBase = m.M
											} else {
											}
											v490 = int32(1)
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v492 = m.ExcPending
											if v492 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(176)
												return v490
											}
										}
									}
								}
							} else {
								v216 = v3
								v217 = v3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v217
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v217
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v216
								F__ZN7Manager4emitE5Frame(m, l0, v12+int32(16))
								mBase = m.M
								v224 = m.ExcPending
								if v224 != 0 {
									v225 = int32(m.ExcTag)
									v226 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
									if v229 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v229
										v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
										if v229 == int32(0) {
										} else {
											v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v235 == int32(0) {
											} else {
												v239 = F_malloc_usable_size(m, v229)
												mBase = m.M
												v242 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v239))
											}
										}
										F_dlfree(m, v229)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v225)
										m.ExcVals[0] = uint64(v226)
										m.ExcPending = 1
									}
									v248 = int32(m.ExcTag)
									v249 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
									if v252 < int32(0) {
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
										if v256 == int32(0) {
										} else {
											v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v260 == int32(0) {
											} else {
												v264 = F_malloc_usable_size(m, v256)
												mBase = m.M
												v267 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v264))
											}
										}
										F_dlfree(m, v256)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v248)
										m.ExcVals[0] = uint64(v249)
										m.ExcPending = 1
									}
									v275 = int32(m.ExcTag)
									v276 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
									mBase = m.M
									v282 = m.ExcPending
									if v282 != 0 {
										v357 = int32(m.ExcTag)
										v358 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										if v23 != 0 {
											v379 = v361
										} else {
											if int32(0) <= v361 {
												v379 = v361
											} else {
												v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
												v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
												if v365 == int32(0) {
												} else {
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v369 == int32(0) {
													} else {
														v373 = F_malloc_usable_size(m, v365)
														mBase = m.M
														v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
													}
												}
												F_dlfree(m, v365)
												mBase = m.M
												v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
												v379 = v378
											}
										}
										{
											m.ExcTag = uint32(v357)
											m.ExcVals[0] = uint64(v358)
											m.ExcPending = 1
										}
										v385 = v379
										v387 = int32(m.ExcTag)
										v388 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										if v23 == int32(0) {
										} else {
											if int32(0) <= base.I32_extend8_s(v385) {
											} else {
												v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
												v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
												if v397 == int32(0) {
												} else {
													v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v401 == int32(0) {
													} else {
														v405 = F_malloc_usable_size(m, v397)
														mBase = m.M
														v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
													}
												}
												F_dlfree(m, v397)
												mBase = m.M
											}
										}
										{
											m.ExcTag = uint32(v387)
											m.ExcVals[0] = uint64(v388)
											m.ExcPending = 1
										}
										v417 = int32(m.ExcTag)
										v418 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
										mBase = m.M
										v424 = m.ExcPending
										if v424 != 0 {
										} else {
											{
												m.ExcTag = uint32(v417)
												m.ExcVals[0] = uint64(v418)
												m.ExcPending = 1
											}
										}
									} else {
										{
											m.ExcTag = uint32(v275)
											m.ExcVals[0] = uint64(v276)
											m.ExcPending = 1
										}
									}
									v432 = int32(m.ExcTag)
									v433 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v437 = m.ExcPending
									if v437 != 0 {
									} else {
										{
											m.ExcTag = uint32(v432)
											m.ExcVals[0] = uint64(v433)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
									if v284 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = v284
										v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
										if v284 == int32(0) {
										} else {
											v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v290 == int32(0) {
											} else {
												v294 = F_malloc_usable_size(m, v284)
												mBase = m.M
												v297 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v294))
											}
										}
										F_dlfree(m, v284)
										mBase = m.M
									} else {
									}
									v299 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
									if v299 < int32(0) {
										v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
										if v303 == int32(0) {
										} else {
											v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v307 == int32(0) {
											} else {
												v311 = F_malloc_usable_size(m, v303)
												mBase = m.M
												v314 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v311))
											}
										}
										F_dlfree(m, v303)
										mBase = m.M
									} else {
									}
									v490 = int32(1)
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v492 = m.ExcPending
									if v492 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(176)
										return v490
									}
								}
							}
						}
					}
				} else {
					v32 = int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8))) = int64(0)
					v38 = v32 | int32(7) + int32(1)
					v39 = F__Znwm(m, v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						v385 = v3
						v387 = int32(m.ExcTag)
						v388 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						if v23 == int32(0) {
						} else {
							if int32(0) <= base.I32_extend8_s(v385) {
							} else {
								v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
								v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
								if v397 == int32(0) {
								} else {
									v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v401 == int32(0) {
									} else {
										v405 = F_malloc_usable_size(m, v397)
										mBase = m.M
										v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
									}
								}
								F_dlfree(m, v397)
								mBase = m.M
							}
						}
						{
							m.ExcTag = uint32(v387)
							m.ExcVals[0] = uint64(v388)
							m.ExcPending = 1
						}
						v417 = int32(m.ExcTag)
						v418 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
						mBase = m.M
						v424 = m.ExcPending
						if v424 != 0 {
						} else {
							{
								m.ExcTag = uint32(v417)
								m.ExcVals[0] = uint64(v418)
								m.ExcPending = 1
							}
						}
						v432 = int32(m.ExcTag)
						v433 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F__ZNSt3__25mutex6unlockEv(m, l0)
						mBase = m.M
						v437 = m.ExcPending
						if v437 != 0 {
						} else {
							{
								m.ExcTag = uint32(v432)
								m.ExcVals[0] = uint64(v433)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4))) = v32
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v38 | int32(-2147483648)
						if v32 != 0 {
							if v26 != 0 {
								v48 = int32(8683119)
							} else {
								v48 = int32(8674617)
							}
							base.MemoryCopy(m, v39, v48, v32)
						} else {
						}
						v51 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v39)), 0, 1))) = uint8(v51)
						v74 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 8))) = v74
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 8))) = v74
						v78, v78__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v12, int32(128), v78, v78__h)
						v81 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v81
						v83 = int32(105)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 1))) = uint8(v83)
						v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8))) = v85
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v81
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 8))) = v74
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4)))
						v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 1))) = uint8(v81)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v12 + int32(156)
						v102 = base.B2i32(v93 < v81)
						if v93 < v81 {
							v103 = v92
						} else {
							v103 = v93
						}
						if v103 == int32(0) {
							v322 = v81
							v323 = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
							F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
							mBase = m.M
							v330 = m.ExcPending
							if v330 != 0 {
								v331 = int32(m.ExcTag)
								v332 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
								if v335 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
									v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
									if v335 == int32(0) {
									} else {
										v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v341 == int32(0) {
										} else {
											v345 = F_malloc_usable_size(m, v335)
											mBase = m.M
											v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
										}
									}
									F_dlfree(m, v335)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v331)
									m.ExcVals[0] = uint64(v332)
									m.ExcPending = 1
								}
								v357 = int32(m.ExcTag)
								v358 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v23 != 0 {
									v379 = v361
								} else {
									if int32(0) <= v361 {
										v379 = v361
									} else {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v365 == int32(0) {
										} else {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v369 == int32(0) {
											} else {
												v373 = F_malloc_usable_size(m, v365)
												mBase = m.M
												v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
											}
										}
										F_dlfree(m, v365)
										mBase = m.M
										v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										v379 = v378
									}
								}
								{
									m.ExcTag = uint32(v357)
									m.ExcVals[0] = uint64(v358)
									m.ExcPending = 1
								}
								v385 = v379
								v387 = int32(m.ExcTag)
								v388 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v23 == int32(0) {
								} else {
									if int32(0) <= base.I32_extend8_s(v385) {
									} else {
										v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v397 == int32(0) {
										} else {
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v401 == int32(0) {
											} else {
												v405 = F_malloc_usable_size(m, v397)
												mBase = m.M
												v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
											}
										}
										F_dlfree(m, v397)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v387)
									m.ExcVals[0] = uint64(v388)
									m.ExcPending = 1
								}
								v417 = int32(m.ExcTag)
								v418 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
								mBase = m.M
								v424 = m.ExcPending
								if v424 != 0 {
								} else {
									{
										m.ExcTag = uint32(v417)
										m.ExcVals[0] = uint64(v418)
										m.ExcPending = 1
									}
								}
								v432 = int32(m.ExcTag)
								v433 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v437 = m.ExcPending
								if v437 != 0 {
								} else {
									{
										m.ExcTag = uint32(v432)
										m.ExcVals[0] = uint64(v433)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
								if v439 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
									v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
									if v439 == int32(0) {
									} else {
										v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v445 == int32(0) {
										} else {
											v449 = F_malloc_usable_size(m, v439)
											mBase = m.M
											v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
										}
									}
									F_dlfree(m, v439)
									mBase = m.M
								} else {
								}
								v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v454 < int32(0) {
									v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v458 == int32(0) {
									} else {
										v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v462 == int32(0) {
										} else {
											v466 = F_malloc_usable_size(m, v458)
											mBase = m.M
											v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
										}
									}
									F_dlfree(m, v458)
									mBase = m.M
								} else {
								}
								v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
								if v471 == int32(0) {
									v490 = int32(0)
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v492 = m.ExcPending
									if v492 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(176)
										return v490
									}
								} else {
									v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
									if v476 != 0 {
										v490 = int32(0)
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v492 = m.ExcPending
										if v492 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(176)
											return v490
										}
									} else {
										v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
										v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
										m.T0[v478].(func(*base.Module, int32))(m, v471)
										mBase = m.M
										v480 = m.ExcPending
										if v480 != 0 {
											return int32(0)
										} else {
											F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
											mBase = m.M
											v482 = m.ExcPending
											if v482 != 0 {
												return int32(0)
											} else {
												v490 = int32(0)
												F__ZNSt3__25mutex6unlockEv(m, l0)
												mBase = m.M
												v492 = m.ExcPending
												if v492 != 0 {
													return int32(0)
												} else {
													m.G0 = v12 + int32(176)
													return v490
												}
											}
										}
									}
								}
							}
						} else {
							if v103 < int32(0) {
								F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									v112 = int32(m.ExcTag)
									v113 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v117 = v12 + int32(168)
									v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
									if v120 != 0 {
									} else {
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
										if v122 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
											v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
											F___wrap_free(m, v127)
											mBase = m.M
										}
									}
									{
										m.ExcTag = uint32(v112)
										m.ExcVals[0] = uint64(v113)
										m.ExcPending = 1
									}
									v357 = int32(m.ExcTag)
									v358 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									if v23 != 0 {
										v379 = v361
									} else {
										if int32(0) <= v361 {
											v379 = v361
										} else {
											v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v365 == int32(0) {
											} else {
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v369 == int32(0) {
												} else {
													v373 = F_malloc_usable_size(m, v365)
													mBase = m.M
													v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
												}
											}
											F_dlfree(m, v365)
											mBase = m.M
											v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
											v379 = v378
										}
									}
									{
										m.ExcTag = uint32(v357)
										m.ExcVals[0] = uint64(v358)
										m.ExcPending = 1
									}
									v385 = v379
									v387 = int32(m.ExcTag)
									v388 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									if v23 == int32(0) {
									} else {
										if int32(0) <= base.I32_extend8_s(v385) {
										} else {
											v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v397 == int32(0) {
											} else {
												v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v401 == int32(0) {
												} else {
													v405 = F_malloc_usable_size(m, v397)
													mBase = m.M
													v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
												}
											}
											F_dlfree(m, v397)
											mBase = m.M
										}
									}
									{
										m.ExcTag = uint32(v387)
										m.ExcVals[0] = uint64(v388)
										m.ExcPending = 1
									}
									v417 = int32(m.ExcTag)
									v418 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
									mBase = m.M
									v424 = m.ExcPending
									if v424 != 0 {
									} else {
										{
											m.ExcTag = uint32(v417)
											m.ExcVals[0] = uint64(v418)
											m.ExcPending = 1
										}
									}
									v432 = int32(m.ExcTag)
									v433 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v437 = m.ExcPending
									if v437 != 0 {
									} else {
										{
											m.ExcTag = uint32(v432)
											m.ExcVals[0] = uint64(v433)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v110 = F__Znwm(m, v103)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									v112 = int32(m.ExcTag)
									v113 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v117 = v12 + int32(168)
									v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
									if v120 != 0 {
									} else {
										v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
										if v122 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
											v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
											F___wrap_free(m, v127)
											mBase = m.M
										}
									}
									{
										m.ExcTag = uint32(v112)
										m.ExcVals[0] = uint64(v113)
										m.ExcPending = 1
									}
									v357 = int32(m.ExcTag)
									v358 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									if v23 != 0 {
										v379 = v361
									} else {
										if int32(0) <= v361 {
											v379 = v361
										} else {
											v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v365 == int32(0) {
											} else {
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v369 == int32(0) {
												} else {
													v373 = F_malloc_usable_size(m, v365)
													mBase = m.M
													v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
												}
											}
											F_dlfree(m, v365)
											mBase = m.M
											v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
											v379 = v378
										}
									}
									{
										m.ExcTag = uint32(v357)
										m.ExcVals[0] = uint64(v358)
										m.ExcPending = 1
									}
									v385 = v379
									v387 = int32(m.ExcTag)
									v388 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									if v23 == int32(0) {
									} else {
										if int32(0) <= base.I32_extend8_s(v385) {
										} else {
											v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v397 == int32(0) {
											} else {
												v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v401 == int32(0) {
												} else {
													v405 = F_malloc_usable_size(m, v397)
													mBase = m.M
													v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
												}
											}
											F_dlfree(m, v397)
											mBase = m.M
										}
									}
									{
										m.ExcTag = uint32(v387)
										m.ExcVals[0] = uint64(v388)
										m.ExcPending = 1
									}
									v417 = int32(m.ExcTag)
									v418 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
									mBase = m.M
									v424 = m.ExcPending
									if v424 != 0 {
									} else {
										{
											m.ExcTag = uint32(v417)
											m.ExcVals[0] = uint64(v418)
											m.ExcPending = 1
										}
									}
									v432 = int32(m.ExcTag)
									v433 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v437 = m.ExcPending
									if v437 != 0 {
									} else {
										{
											m.ExcTag = uint32(v432)
											m.ExcVals[0] = uint64(v433)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v103 != 0 {
										if v93 < v81 {
											v319 = v91
										} else {
											v319 = v12 + int32(72)
										}
										base.MemoryCopy(m, v110, v319, v103)
									} else {
									}
									v322 = v110
									v323 = v103 + v110
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
									F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
									mBase = m.M
									v330 = m.ExcPending
									if v330 != 0 {
										v331 = int32(m.ExcTag)
										v332 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
										if v335 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
											v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
											if v335 == int32(0) {
											} else {
												v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v341 == int32(0) {
												} else {
													v345 = F_malloc_usable_size(m, v335)
													mBase = m.M
													v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
												}
											}
											F_dlfree(m, v335)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v331)
											m.ExcVals[0] = uint64(v332)
											m.ExcPending = 1
										}
										v357 = int32(m.ExcTag)
										v358 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										if v23 != 0 {
											v379 = v361
										} else {
											if int32(0) <= v361 {
												v379 = v361
											} else {
												v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
												v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
												if v365 == int32(0) {
												} else {
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v369 == int32(0) {
													} else {
														v373 = F_malloc_usable_size(m, v365)
														mBase = m.M
														v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
													}
												}
												F_dlfree(m, v365)
												mBase = m.M
												v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
												v379 = v378
											}
										}
										{
											m.ExcTag = uint32(v357)
											m.ExcVals[0] = uint64(v358)
											m.ExcPending = 1
										}
										v385 = v379
										v387 = int32(m.ExcTag)
										v388 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										if v23 == int32(0) {
										} else {
											if int32(0) <= base.I32_extend8_s(v385) {
											} else {
												v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
												v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
												if v397 == int32(0) {
												} else {
													v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v401 == int32(0) {
													} else {
														v405 = F_malloc_usable_size(m, v397)
														mBase = m.M
														v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
													}
												}
												F_dlfree(m, v397)
												mBase = m.M
											}
										}
										{
											m.ExcTag = uint32(v387)
											m.ExcVals[0] = uint64(v388)
											m.ExcPending = 1
										}
										v417 = int32(m.ExcTag)
										v418 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
										mBase = m.M
										v424 = m.ExcPending
										if v424 != 0 {
										} else {
											{
												m.ExcTag = uint32(v417)
												m.ExcVals[0] = uint64(v418)
												m.ExcPending = 1
											}
										}
										v432 = int32(m.ExcTag)
										v433 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v437 = m.ExcPending
										if v437 != 0 {
										} else {
											{
												m.ExcTag = uint32(v432)
												m.ExcVals[0] = uint64(v433)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
										if v439 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
											v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
											if v439 == int32(0) {
											} else {
												v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v445 == int32(0) {
												} else {
													v449 = F_malloc_usable_size(m, v439)
													mBase = m.M
													v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
												}
											}
											F_dlfree(m, v439)
											mBase = m.M
										} else {
										}
										v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										if v454 < int32(0) {
											v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v458 == int32(0) {
											} else {
												v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v462 == int32(0) {
												} else {
													v466 = F_malloc_usable_size(m, v458)
													mBase = m.M
													v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
												}
											}
											F_dlfree(m, v458)
											mBase = m.M
										} else {
										}
										v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
										if v471 == int32(0) {
											v490 = int32(0)
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v492 = m.ExcPending
											if v492 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(176)
												return v490
											}
										} else {
											v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
											if v476 != 0 {
												v490 = int32(0)
												F__ZNSt3__25mutex6unlockEv(m, l0)
												mBase = m.M
												v492 = m.ExcPending
												if v492 != 0 {
													return int32(0)
												} else {
													m.G0 = v12 + int32(176)
													return v490
												}
											} else {
												v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
												v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
												m.T0[v478].(func(*base.Module, int32))(m, v471)
												mBase = m.M
												v480 = m.ExcPending
												if v480 != 0 {
													return int32(0)
												} else {
													F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
													mBase = m.M
													v482 = m.ExcPending
													if v482 != 0 {
														return int32(0)
													} else {
														v490 = int32(0)
														F__ZNSt3__25mutex6unlockEv(m, l0)
														mBase = m.M
														v492 = m.ExcPending
														if v492 != 0 {
															return int32(0)
														} else {
															m.G0 = v12 + int32(176)
															return v490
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
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8))) = int64(0)
			v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
			if int32(0) <= v55 {
				v59 = l0 + int32(536)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v60
				v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 8))) = v62
				v74 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 8))) = v74
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 8))) = v74
				v78, v78__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v12, int32(128), v78, v78__h)
				v81 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v81
				v83 = int32(105)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 1))) = uint8(v83)
				v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8))) = v85
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v81
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 8))) = v74
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4)))
				v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 1))) = uint8(v81)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v12 + int32(156)
				v102 = base.B2i32(v93 < v81)
				if v93 < v81 {
					v103 = v92
				} else {
					v103 = v93
				}
				if v103 == int32(0) {
					v322 = v81
					v323 = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
					F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
					mBase = m.M
					v330 = m.ExcPending
					if v330 != 0 {
						v331 = int32(m.ExcTag)
						v332 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
						if v335 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
							v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
							if v335 == int32(0) {
							} else {
								v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v341 == int32(0) {
								} else {
									v345 = F_malloc_usable_size(m, v335)
									mBase = m.M
									v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
								}
							}
							F_dlfree(m, v335)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v331)
							m.ExcVals[0] = uint64(v332)
							m.ExcPending = 1
						}
						v357 = int32(m.ExcTag)
						v358 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
						if v23 != 0 {
							v379 = v361
						} else {
							if int32(0) <= v361 {
								v379 = v361
							} else {
								v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
								v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
								if v365 == int32(0) {
								} else {
									v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v369 == int32(0) {
									} else {
										v373 = F_malloc_usable_size(m, v365)
										mBase = m.M
										v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
									}
								}
								F_dlfree(m, v365)
								mBase = m.M
								v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								v379 = v378
							}
						}
						{
							m.ExcTag = uint32(v357)
							m.ExcVals[0] = uint64(v358)
							m.ExcPending = 1
						}
						v385 = v379
						v387 = int32(m.ExcTag)
						v388 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						if v23 == int32(0) {
						} else {
							if int32(0) <= base.I32_extend8_s(v385) {
							} else {
								v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
								v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
								if v397 == int32(0) {
								} else {
									v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v401 == int32(0) {
									} else {
										v405 = F_malloc_usable_size(m, v397)
										mBase = m.M
										v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
									}
								}
								F_dlfree(m, v397)
								mBase = m.M
							}
						}
						{
							m.ExcTag = uint32(v387)
							m.ExcVals[0] = uint64(v388)
							m.ExcPending = 1
						}
						v417 = int32(m.ExcTag)
						v418 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
						mBase = m.M
						v424 = m.ExcPending
						if v424 != 0 {
						} else {
							{
								m.ExcTag = uint32(v417)
								m.ExcVals[0] = uint64(v418)
								m.ExcPending = 1
							}
						}
						v432 = int32(m.ExcTag)
						v433 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F__ZNSt3__25mutex6unlockEv(m, l0)
						mBase = m.M
						v437 = m.ExcPending
						if v437 != 0 {
						} else {
							{
								m.ExcTag = uint32(v432)
								m.ExcVals[0] = uint64(v433)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
						if v439 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
							v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
							if v439 == int32(0) {
							} else {
								v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v445 == int32(0) {
								} else {
									v449 = F_malloc_usable_size(m, v439)
									mBase = m.M
									v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
								}
							}
							F_dlfree(m, v439)
							mBase = m.M
						} else {
						}
						v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
						if v454 < int32(0) {
							v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
							v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
							if v458 == int32(0) {
							} else {
								v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v462 == int32(0) {
								} else {
									v466 = F_malloc_usable_size(m, v458)
									mBase = m.M
									v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
								}
							}
							F_dlfree(m, v458)
							mBase = m.M
						} else {
						}
						v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
						if v471 == int32(0) {
							v490 = int32(0)
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v492 = m.ExcPending
							if v492 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(176)
								return v490
							}
						} else {
							v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
							if v476 != 0 {
								v490 = int32(0)
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v492 = m.ExcPending
								if v492 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(176)
									return v490
								}
							} else {
								v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
								v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
								m.T0[v478].(func(*base.Module, int32))(m, v471)
								mBase = m.M
								v480 = m.ExcPending
								if v480 != 0 {
									return int32(0)
								} else {
									F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
									mBase = m.M
									v482 = m.ExcPending
									if v482 != 0 {
										return int32(0)
									} else {
										v490 = int32(0)
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v492 = m.ExcPending
										if v492 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(176)
											return v490
										}
									}
								}
							}
						}
					}
				} else {
					if v103 < int32(0) {
						F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
						mBase = m.M
						v109 = m.ExcPending
						if v109 != 0 {
							v112 = int32(m.ExcTag)
							v113 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v117 = v12 + int32(168)
							v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
							if v120 != 0 {
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
								if v122 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
									F___wrap_free(m, v127)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v112)
								m.ExcVals[0] = uint64(v113)
								m.ExcPending = 1
							}
							v357 = int32(m.ExcTag)
							v358 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
							if v23 != 0 {
								v379 = v361
							} else {
								if int32(0) <= v361 {
									v379 = v361
								} else {
									v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v365 == int32(0) {
									} else {
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v369 == int32(0) {
										} else {
											v373 = F_malloc_usable_size(m, v365)
											mBase = m.M
											v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
										}
									}
									F_dlfree(m, v365)
									mBase = m.M
									v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									v379 = v378
								}
							}
							{
								m.ExcTag = uint32(v357)
								m.ExcVals[0] = uint64(v358)
								m.ExcPending = 1
							}
							v385 = v379
							v387 = int32(m.ExcTag)
							v388 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if v23 == int32(0) {
							} else {
								if int32(0) <= base.I32_extend8_s(v385) {
								} else {
									v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v397 == int32(0) {
									} else {
										v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v401 == int32(0) {
										} else {
											v405 = F_malloc_usable_size(m, v397)
											mBase = m.M
											v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
										}
									}
									F_dlfree(m, v397)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v387)
								m.ExcVals[0] = uint64(v388)
								m.ExcPending = 1
							}
							v417 = int32(m.ExcTag)
							v418 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
							mBase = m.M
							v424 = m.ExcPending
							if v424 != 0 {
							} else {
								{
									m.ExcTag = uint32(v417)
									m.ExcVals[0] = uint64(v418)
									m.ExcPending = 1
								}
							}
							v432 = int32(m.ExcTag)
							v433 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v437 = m.ExcPending
							if v437 != 0 {
							} else {
								{
									m.ExcTag = uint32(v432)
									m.ExcVals[0] = uint64(v433)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v110 = F__Znwm(m, v103)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							v112 = int32(m.ExcTag)
							v113 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v117 = v12 + int32(168)
							v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
							if v120 != 0 {
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
								if v122 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
									F___wrap_free(m, v127)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v112)
								m.ExcVals[0] = uint64(v113)
								m.ExcPending = 1
							}
							v357 = int32(m.ExcTag)
							v358 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
							if v23 != 0 {
								v379 = v361
							} else {
								if int32(0) <= v361 {
									v379 = v361
								} else {
									v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v365 == int32(0) {
									} else {
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v369 == int32(0) {
										} else {
											v373 = F_malloc_usable_size(m, v365)
											mBase = m.M
											v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
										}
									}
									F_dlfree(m, v365)
									mBase = m.M
									v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									v379 = v378
								}
							}
							{
								m.ExcTag = uint32(v357)
								m.ExcVals[0] = uint64(v358)
								m.ExcPending = 1
							}
							v385 = v379
							v387 = int32(m.ExcTag)
							v388 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if v23 == int32(0) {
							} else {
								if int32(0) <= base.I32_extend8_s(v385) {
								} else {
									v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v397 == int32(0) {
									} else {
										v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v401 == int32(0) {
										} else {
											v405 = F_malloc_usable_size(m, v397)
											mBase = m.M
											v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
										}
									}
									F_dlfree(m, v397)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v387)
								m.ExcVals[0] = uint64(v388)
								m.ExcPending = 1
							}
							v417 = int32(m.ExcTag)
							v418 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
							mBase = m.M
							v424 = m.ExcPending
							if v424 != 0 {
							} else {
								{
									m.ExcTag = uint32(v417)
									m.ExcVals[0] = uint64(v418)
									m.ExcPending = 1
								}
							}
							v432 = int32(m.ExcTag)
							v433 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v437 = m.ExcPending
							if v437 != 0 {
							} else {
								{
									m.ExcTag = uint32(v432)
									m.ExcVals[0] = uint64(v433)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v103 != 0 {
								if v93 < v81 {
									v319 = v91
								} else {
									v319 = v12 + int32(72)
								}
								base.MemoryCopy(m, v110, v319, v103)
							} else {
							}
							v322 = v110
							v323 = v103 + v110
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
							F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
							mBase = m.M
							v330 = m.ExcPending
							if v330 != 0 {
								v331 = int32(m.ExcTag)
								v332 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
								if v335 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
									v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
									if v335 == int32(0) {
									} else {
										v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v341 == int32(0) {
										} else {
											v345 = F_malloc_usable_size(m, v335)
											mBase = m.M
											v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
										}
									}
									F_dlfree(m, v335)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v331)
									m.ExcVals[0] = uint64(v332)
									m.ExcPending = 1
								}
								v357 = int32(m.ExcTag)
								v358 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v23 != 0 {
									v379 = v361
								} else {
									if int32(0) <= v361 {
										v379 = v361
									} else {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v365 == int32(0) {
										} else {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v369 == int32(0) {
											} else {
												v373 = F_malloc_usable_size(m, v365)
												mBase = m.M
												v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
											}
										}
										F_dlfree(m, v365)
										mBase = m.M
										v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										v379 = v378
									}
								}
								{
									m.ExcTag = uint32(v357)
									m.ExcVals[0] = uint64(v358)
									m.ExcPending = 1
								}
								v385 = v379
								v387 = int32(m.ExcTag)
								v388 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v23 == int32(0) {
								} else {
									if int32(0) <= base.I32_extend8_s(v385) {
									} else {
										v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v397 == int32(0) {
										} else {
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v401 == int32(0) {
											} else {
												v405 = F_malloc_usable_size(m, v397)
												mBase = m.M
												v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
											}
										}
										F_dlfree(m, v397)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v387)
									m.ExcVals[0] = uint64(v388)
									m.ExcPending = 1
								}
								v417 = int32(m.ExcTag)
								v418 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
								mBase = m.M
								v424 = m.ExcPending
								if v424 != 0 {
								} else {
									{
										m.ExcTag = uint32(v417)
										m.ExcVals[0] = uint64(v418)
										m.ExcPending = 1
									}
								}
								v432 = int32(m.ExcTag)
								v433 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v437 = m.ExcPending
								if v437 != 0 {
								} else {
									{
										m.ExcTag = uint32(v432)
										m.ExcVals[0] = uint64(v433)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
								if v439 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
									v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
									if v439 == int32(0) {
									} else {
										v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v445 == int32(0) {
										} else {
											v449 = F_malloc_usable_size(m, v439)
											mBase = m.M
											v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
										}
									}
									F_dlfree(m, v439)
									mBase = m.M
								} else {
								}
								v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v454 < int32(0) {
									v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v458 == int32(0) {
									} else {
										v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v462 == int32(0) {
										} else {
											v466 = F_malloc_usable_size(m, v458)
											mBase = m.M
											v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
										}
									}
									F_dlfree(m, v458)
									mBase = m.M
								} else {
								}
								v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
								if v471 == int32(0) {
									v490 = int32(0)
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v492 = m.ExcPending
									if v492 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(176)
										return v490
									}
								} else {
									v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
									if v476 != 0 {
										v490 = int32(0)
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v492 = m.ExcPending
										if v492 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(176)
											return v490
										}
									} else {
										v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
										v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
										m.T0[v478].(func(*base.Module, int32))(m, v471)
										mBase = m.M
										v480 = m.ExcPending
										if v480 != 0 {
											return int32(0)
										} else {
											F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
											mBase = m.M
											v482 = m.ExcPending
											if v482 != 0 {
												return int32(0)
											} else {
												v490 = int32(0)
												F__ZNSt3__25mutex6unlockEv(m, l0)
												mBase = m.M
												v492 = m.ExcPending
												if v492 != 0 {
													return int32(0)
												} else {
													m.G0 = v12 + int32(176)
													return v490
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
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
				F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v12+int32(72), v66, v67)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					v417 = int32(m.ExcTag)
					v418 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
					mBase = m.M
					v424 = m.ExcPending
					if v424 != 0 {
					} else {
						{
							m.ExcTag = uint32(v417)
							m.ExcVals[0] = uint64(v418)
							m.ExcPending = 1
						}
					}
					v432 = int32(m.ExcTag)
					v433 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F__ZNSt3__25mutex6unlockEv(m, l0)
					mBase = m.M
					v437 = m.ExcPending
					if v437 != 0 {
					} else {
						{
							m.ExcTag = uint32(v432)
							m.ExcVals[0] = uint64(v433)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v74 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 8))) = v74
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 8))) = v74
					v78, v78__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v12, int32(128), v78, v78__h)
					v81 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v81
					v83 = int32(105)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 1))) = uint8(v83)
					v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8))) = v85
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = v81
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 8))) = v74
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4)))
					v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 172, 1))) = uint8(v81)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 168, 4))) = v12 + int32(156)
					v102 = base.B2i32(v93 < v81)
					if v93 < v81 {
						v103 = v92
					} else {
						v103 = v93
					}
					if v103 == int32(0) {
						v322 = v81
						v323 = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
						F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
						mBase = m.M
						v330 = m.ExcPending
						if v330 != 0 {
							v331 = int32(m.ExcTag)
							v332 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
							if v335 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
								v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
								if v335 == int32(0) {
								} else {
									v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v341 == int32(0) {
									} else {
										v345 = F_malloc_usable_size(m, v335)
										mBase = m.M
										v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
									}
								}
								F_dlfree(m, v335)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v331)
								m.ExcVals[0] = uint64(v332)
								m.ExcPending = 1
							}
							v357 = int32(m.ExcTag)
							v358 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
							if v23 != 0 {
								v379 = v361
							} else {
								if int32(0) <= v361 {
									v379 = v361
								} else {
									v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v365 == int32(0) {
									} else {
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v369 == int32(0) {
										} else {
											v373 = F_malloc_usable_size(m, v365)
											mBase = m.M
											v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
										}
									}
									F_dlfree(m, v365)
									mBase = m.M
									v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									v379 = v378
								}
							}
							{
								m.ExcTag = uint32(v357)
								m.ExcVals[0] = uint64(v358)
								m.ExcPending = 1
							}
							v385 = v379
							v387 = int32(m.ExcTag)
							v388 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if v23 == int32(0) {
							} else {
								if int32(0) <= base.I32_extend8_s(v385) {
								} else {
									v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
									if v397 == int32(0) {
									} else {
										v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v401 == int32(0) {
										} else {
											v405 = F_malloc_usable_size(m, v397)
											mBase = m.M
											v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
										}
									}
									F_dlfree(m, v397)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v387)
								m.ExcVals[0] = uint64(v388)
								m.ExcPending = 1
							}
							v417 = int32(m.ExcTag)
							v418 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
							mBase = m.M
							v424 = m.ExcPending
							if v424 != 0 {
							} else {
								{
									m.ExcTag = uint32(v417)
									m.ExcVals[0] = uint64(v418)
									m.ExcPending = 1
								}
							}
							v432 = int32(m.ExcTag)
							v433 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v437 = m.ExcPending
							if v437 != 0 {
							} else {
								{
									m.ExcTag = uint32(v432)
									m.ExcVals[0] = uint64(v433)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
							if v439 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
								v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
								if v439 == int32(0) {
								} else {
									v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v445 == int32(0) {
									} else {
										v449 = F_malloc_usable_size(m, v439)
										mBase = m.M
										v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
									}
								}
								F_dlfree(m, v439)
								mBase = m.M
							} else {
							}
							v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
							if v454 < int32(0) {
								v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
								v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
								if v458 == int32(0) {
								} else {
									v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v462 == int32(0) {
									} else {
										v466 = F_malloc_usable_size(m, v458)
										mBase = m.M
										v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
									}
								}
								F_dlfree(m, v458)
								mBase = m.M
							} else {
							}
							v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
							if v471 == int32(0) {
								v490 = int32(0)
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v492 = m.ExcPending
								if v492 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(176)
									return v490
								}
							} else {
								v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
								if v476 != 0 {
									v490 = int32(0)
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v492 = m.ExcPending
									if v492 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(176)
										return v490
									}
								} else {
									v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
									v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
									m.T0[v478].(func(*base.Module, int32))(m, v471)
									mBase = m.M
									v480 = m.ExcPending
									if v480 != 0 {
										return int32(0)
									} else {
										F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
										mBase = m.M
										v482 = m.ExcPending
										if v482 != 0 {
											return int32(0)
										} else {
											v490 = int32(0)
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v492 = m.ExcPending
											if v492 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(176)
												return v490
											}
										}
									}
								}
							}
						}
					} else {
						if v103 < int32(0) {
							F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								v112 = int32(m.ExcTag)
								v113 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v117 = v12 + int32(168)
								v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
								if v120 != 0 {
								} else {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
									if v122 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
										F___wrap_free(m, v127)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v112)
									m.ExcVals[0] = uint64(v113)
									m.ExcPending = 1
								}
								v357 = int32(m.ExcTag)
								v358 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v23 != 0 {
									v379 = v361
								} else {
									if int32(0) <= v361 {
										v379 = v361
									} else {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v365 == int32(0) {
										} else {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v369 == int32(0) {
											} else {
												v373 = F_malloc_usable_size(m, v365)
												mBase = m.M
												v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
											}
										}
										F_dlfree(m, v365)
										mBase = m.M
										v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										v379 = v378
									}
								}
								{
									m.ExcTag = uint32(v357)
									m.ExcVals[0] = uint64(v358)
									m.ExcPending = 1
								}
								v385 = v379
								v387 = int32(m.ExcTag)
								v388 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v23 == int32(0) {
								} else {
									if int32(0) <= base.I32_extend8_s(v385) {
									} else {
										v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v397 == int32(0) {
										} else {
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v401 == int32(0) {
											} else {
												v405 = F_malloc_usable_size(m, v397)
												mBase = m.M
												v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
											}
										}
										F_dlfree(m, v397)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v387)
									m.ExcVals[0] = uint64(v388)
									m.ExcPending = 1
								}
								v417 = int32(m.ExcTag)
								v418 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
								mBase = m.M
								v424 = m.ExcPending
								if v424 != 0 {
								} else {
									{
										m.ExcTag = uint32(v417)
										m.ExcVals[0] = uint64(v418)
										m.ExcPending = 1
									}
								}
								v432 = int32(m.ExcTag)
								v433 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v437 = m.ExcPending
								if v437 != 0 {
								} else {
									{
										m.ExcTag = uint32(v432)
										m.ExcVals[0] = uint64(v433)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v110 = F__Znwm(m, v103)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								v112 = int32(m.ExcTag)
								v113 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v117 = v12 + int32(168)
								v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))))
								if v120 != 0 {
								} else {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
									if v122 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v122
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
										F___wrap_free(m, v127)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v112)
									m.ExcVals[0] = uint64(v113)
									m.ExcPending = 1
								}
								v357 = int32(m.ExcTag)
								v358 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
								if v23 != 0 {
									v379 = v361
								} else {
									if int32(0) <= v361 {
										v379 = v361
									} else {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v365 == int32(0) {
										} else {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v369 == int32(0) {
											} else {
												v373 = F_malloc_usable_size(m, v365)
												mBase = m.M
												v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
											}
										}
										F_dlfree(m, v365)
										mBase = m.M
										v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
										v379 = v378
									}
								}
								{
									m.ExcTag = uint32(v357)
									m.ExcVals[0] = uint64(v358)
									m.ExcPending = 1
								}
								v385 = v379
								v387 = int32(m.ExcTag)
								v388 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v23 == int32(0) {
								} else {
									if int32(0) <= base.I32_extend8_s(v385) {
									} else {
										v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v397 == int32(0) {
										} else {
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v401 == int32(0) {
											} else {
												v405 = F_malloc_usable_size(m, v397)
												mBase = m.M
												v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
											}
										}
										F_dlfree(m, v397)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v387)
									m.ExcVals[0] = uint64(v388)
									m.ExcPending = 1
								}
								v417 = int32(m.ExcTag)
								v418 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
								mBase = m.M
								v424 = m.ExcPending
								if v424 != 0 {
								} else {
									{
										m.ExcTag = uint32(v417)
										m.ExcVals[0] = uint64(v418)
										m.ExcPending = 1
									}
								}
								v432 = int32(m.ExcTag)
								v433 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v437 = m.ExcPending
								if v437 != 0 {
								} else {
									{
										m.ExcTag = uint32(v432)
										m.ExcVals[0] = uint64(v433)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v103 != 0 {
									if v93 < v81 {
										v319 = v91
									} else {
										v319 = v12 + int32(72)
									}
									base.MemoryCopy(m, v110, v319, v103)
								} else {
								}
								v322 = v110
								v323 = v103 + v110
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v323
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v323
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v322
								F__ZN7Manager4emitE5Frame(m, l0, v12+int32(96))
								mBase = m.M
								v330 = m.ExcPending
								if v330 != 0 {
									v331 = int32(m.ExcTag)
									v332 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
									if v335 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v335
										v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
										if v335 == int32(0) {
										} else {
											v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v341 == int32(0) {
											} else {
												v345 = F_malloc_usable_size(m, v335)
												mBase = m.M
												v348 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v345))
											}
										}
										F_dlfree(m, v335)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v331)
										m.ExcVals[0] = uint64(v332)
										m.ExcPending = 1
									}
									v357 = int32(m.ExcTag)
									v358 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									if v23 != 0 {
										v379 = v361
									} else {
										if int32(0) <= v361 {
											v379 = v361
										} else {
											v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v365 == int32(0) {
											} else {
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v369 == int32(0) {
												} else {
													v373 = F_malloc_usable_size(m, v365)
													mBase = m.M
													v376 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v373))
												}
											}
											F_dlfree(m, v365)
											mBase = m.M
											v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
											v379 = v378
										}
									}
									{
										m.ExcTag = uint32(v357)
										m.ExcVals[0] = uint64(v358)
										m.ExcPending = 1
									}
									v385 = v379
									v387 = int32(m.ExcTag)
									v388 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									if v23 == int32(0) {
									} else {
										if int32(0) <= base.I32_extend8_s(v385) {
										} else {
											v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
											if v397 == int32(0) {
											} else {
												v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v401 == int32(0) {
												} else {
													v405 = F_malloc_usable_size(m, v397)
													mBase = m.M
													v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
												}
											}
											F_dlfree(m, v397)
											mBase = m.M
										}
									}
									{
										m.ExcTag = uint32(v387)
										m.ExcVals[0] = uint64(v388)
										m.ExcPending = 1
									}
									v417 = int32(m.ExcTag)
									v418 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v12+int32(88))
									mBase = m.M
									v424 = m.ExcPending
									if v424 != 0 {
									} else {
										{
											m.ExcTag = uint32(v417)
											m.ExcVals[0] = uint64(v418)
											m.ExcPending = 1
										}
									}
									v432 = int32(m.ExcTag)
									v433 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v437 = m.ExcPending
									if v437 != 0 {
									} else {
										{
											m.ExcTag = uint32(v432)
											m.ExcVals[0] = uint64(v433)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4)))
									if v439 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = v439
										v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4)))
										if v439 == int32(0) {
										} else {
											v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v445 == int32(0) {
											} else {
												v449 = F_malloc_usable_size(m, v439)
												mBase = m.M
												v452 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v449))
											}
										}
										F_dlfree(m, v439)
										mBase = m.M
									} else {
									}
									v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 83, 1))))
									if v454 < int32(0) {
										v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
										v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
										if v458 == int32(0) {
										} else {
											v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v462 == int32(0) {
											} else {
												v466 = F_malloc_usable_size(m, v458)
												mBase = m.M
												v469 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v466))
											}
										}
										F_dlfree(m, v458)
										mBase = m.M
									} else {
									}
									v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
									if v471 == int32(0) {
										v490 = int32(0)
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v492 = m.ExcPending
										if v492 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(176)
											return v490
										}
									} else {
										v476 = base.AtomicRmwAdd32(m, v471, int32(4), int32(-1))
										if v476 != 0 {
											v490 = int32(0)
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v492 = m.ExcPending
											if v492 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(176)
												return v490
											}
										} else {
											v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
											v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4)))
											m.T0[v478].(func(*base.Module, int32))(m, v471)
											mBase = m.M
											v480 = m.ExcPending
											if v480 != 0 {
												return int32(0)
											} else {
												F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v471)
												mBase = m.M
												v482 = m.ExcPending
												if v482 != 0 {
													return int32(0)
												} else {
													v490 = int32(0)
													F__ZNSt3__25mutex6unlockEv(m, l0)
													mBase = m.M
													v492 = m.ExcPending
													if v492 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(176)
														return v490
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
