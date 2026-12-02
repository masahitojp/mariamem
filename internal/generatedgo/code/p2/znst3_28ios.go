package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__28ios_base4InitC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int64
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int64
	_ = v250
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v336 int32
	_ = v336
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int64
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int64
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v462 int32
	_ = v462
	var v463 int64
	_ = v463
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	v9 = m.G0
	v12 = base.AtomicLoad32_8u(m, int32(27586692), int32(0))
	if v12&int32(1) != 0 {
		return l0
	} else {
		v16 = F___cxa_guard_acquire(m, int32(27586692))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				return l0
			} else {
				v22 = m.G0
				v24 = v22 - int32(16)
				m.G0 = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586336, 0, 4))) = int32(16853556)
				v30 = F__ZNSt3__26localeC2Ev(m, int32(27586340))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					v462 = int32(m.ExcTag)
					v463 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F___cxa_guard_abort(m, int32(27586692))
					mBase = m.M
					v468 = m.ExcPending
					if v468 != 0 {
					} else {
						{
							m.ExcTag = uint32(v462)
							m.ExcVals[0] = uint64(v463)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v33 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586360, 0, 8))) = v33
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586352, 0, 8))) = v33
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586344, 0, 8))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586384, 0, 4))) = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586376, 0, 4))) = int32(27586392)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13678160, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586368, 0, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586336, 0, 4))) = int32(16872636)
					v55 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586388, 0, 1))) = uint8(v55)
					v59 = v24 + int32(8)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586340, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v61
					if v61 != int32(27462352) {
						v67 = base.AtomicRmwAdd32(m, v61, int32(4), int32(1))
					} else {
					}
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586336, 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
					m.T0[v70].(func(*base.Module, int32, int32))(m, int32(27586336), v59)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						v73 = int32(m.ExcTag)
						v74 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v24
						v77 = F__ZNSt3__26localeD1Ev(m, v59)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586336, 0, 4))) = int32(16853556)
							v83 = F__ZNSt3__26localeD1Ev(m, int32(27586340))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
						}
						v462 = int32(m.ExcTag)
						v463 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F___cxa_guard_abort(m, int32(27586692))
						mBase = m.M
						v468 = m.ExcPending
						if v468 != 0 {
						} else {
							{
								m.ExcTag = uint32(v462)
								m.ExcVals[0] = uint64(v463)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v86 = F__ZNSt3__26localeD1Ev(m, v59)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							v462 = int32(m.ExcTag)
							v463 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F___cxa_guard_abort(m, int32(27586692))
							mBase = m.M
							v468 = m.ExcPending
							if v468 != 0 {
							} else {
								{
									m.ExcTag = uint32(v462)
									m.ExcVals[0] = uint64(v463)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v89 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585656, 0, 4))) = v89
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585628, 0, 4))) = int32(16853644)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585620, 0, 4))) = int32(16853624)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585624, 0, 4))) = v89
							F__ZNSt3__28ios_base4initEPv(m, int32(27585628), int32(27586336))
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								v104 = int32(m.ExcTag)
								v105 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v24
								v109 = F__ZNSt3__28ios_baseD2Ev(m, int32(27585628))
								mBase = m.M
								v110 = m.ExcPending
								if v110 != 0 {
								} else {
									{
										m.ExcTag = uint32(v104)
										m.ExcVals[0] = uint64(v105)
										m.ExcPending = 1
									}
								}
								v462 = int32(m.ExcTag)
								v463 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F___cxa_guard_abort(m, int32(27586692))
								mBase = m.M
								v468 = m.ExcPending
								if v468 != 0 {
								} else {
									{
										m.ExcTag = uint32(v462)
										m.ExcVals[0] = uint64(v463)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v113 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27585708, 0, 1))) = uint8(v113)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585700, 0, 8))) = int64(-4294967296)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
								F__ZNSt3__211__stdoutbufIcEC2EP8_IO_FILEP11__mbstate_t(m, int32(27586400), v120, int32(27586448))
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									v462 = int32(m.ExcTag)
									v463 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F___cxa_guard_abort(m, int32(27586692))
									mBase = m.M
									v468 = m.ExcPending
									if v468 != 0 {
									} else {
										{
											m.ExcTag = uint32(v462)
											m.ExcVals[0] = uint64(v463)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585808, 0, 4))) = int32(16853692)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585804, 0, 4))) = int32(16853672)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585836, 0, 4))) = int32(0)
									F__ZNSt3__28ios_base4initEPv(m, int32(27585808), int32(27586400))
									mBase = m.M
									v136 = m.ExcPending
									if v136 != 0 {
										v137 = int32(m.ExcTag)
										v138 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v24
										v142 = F__ZNSt3__28ios_baseD2Ev(m, int32(27585808))
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
										} else {
											{
												m.ExcTag = uint32(v137)
												m.ExcVals[0] = uint64(v138)
												m.ExcPending = 1
											}
										}
										v462 = int32(m.ExcTag)
										v463 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F___cxa_guard_abort(m, int32(27586692))
										mBase = m.M
										v468 = m.ExcPending
										if v468 != 0 {
										} else {
											{
												m.ExcTag = uint32(v462)
												m.ExcVals[0] = uint64(v463)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v146 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27585888, 0, 1))) = uint8(v146)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585880, 0, 8))) = int64(-4294967296)
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
										F__ZNSt3__211__stdoutbufIcEC2EP8_IO_FILEP11__mbstate_t(m, int32(27586456), v153, int32(27586504))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											v462 = int32(m.ExcTag)
											v463 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F___cxa_guard_abort(m, int32(27586692))
											mBase = m.M
											v468 = m.ExcPending
											if v468 != 0 {
											} else {
												{
													m.ExcTag = uint32(v462)
													m.ExcVals[0] = uint64(v463)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585984, 0, 4))) = int32(16853692)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585980, 0, 4))) = int32(16853672)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586012, 0, 4))) = int32(0)
											F__ZNSt3__28ios_base4initEPv(m, int32(27585984), int32(27586456))
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												v170 = int32(m.ExcTag)
												v171 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v24
												v175 = F__ZNSt3__28ios_baseD2Ev(m, int32(27585984))
												mBase = m.M
												v176 = m.ExcPending
												if v176 != 0 {
												} else {
													{
														m.ExcTag = uint32(v170)
														m.ExcVals[0] = uint64(v171)
														m.ExcPending = 1
													}
												}
												v462 = int32(m.ExcTag)
												v463 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F___cxa_guard_abort(m, int32(27586692))
												mBase = m.M
												v468 = m.ExcPending
												if v468 != 0 {
												} else {
													{
														m.ExcTag = uint32(v462)
														m.ExcVals[0] = uint64(v463)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v179 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586064, 0, 1))) = uint8(v179)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586056, 0, 8))) = int64(-4294967296)
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585980, 0, 4)))
												v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185-int32(12))), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586188, 0, 4))) = v179
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586160, 0, 4))) = int32(16853692)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586156, 0, 4))) = int32(16853672)
												v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(27585980))), 24, 4)))
												F__ZNSt3__28ios_base4initEPv(m, int32(27586160), v201)
												mBase = m.M
												v203 = m.ExcPending
												if v203 != 0 {
													v204 = int32(m.ExcTag)
													v205 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v24
													v209 = F__ZNSt3__28ios_baseD2Ev(m, int32(27586160))
													mBase = m.M
													v210 = m.ExcPending
													if v210 != 0 {
													} else {
														{
															m.ExcTag = uint32(v204)
															m.ExcVals[0] = uint64(v205)
															m.ExcPending = 1
														}
													}
													v462 = int32(m.ExcTag)
													v463 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F___cxa_guard_abort(m, int32(27586692))
													mBase = m.M
													v468 = m.ExcPending
													if v468 != 0 {
													} else {
														{
															m.ExcTag = uint32(v462)
															m.ExcVals[0] = uint64(v463)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v213 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586240, 0, 1))) = uint8(v213)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586232, 0, 8))) = int64(-4294967296)
													v218 = int32(27585620)
													v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585620, 0, 4)))
													v220 = int32(12)
													v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219-v220)), 0, 4)))
													v225 = int32(27585804)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v218)), 72, 4))) = v225
													v227 = int32(27585980)
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585980, 0, 4)))
													v230 = v228 - v220
													v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
													v233 = v231 + v227
													v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))) = v234 | int32(8192)
													v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586512, 0, 4))) = int32(16853804)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v227)), 72, 4))) = v225
													v247 = F__ZNSt3__26localeC2Ev(m, int32(27586516))
													mBase = m.M
													v248 = m.ExcPending
													if v248 != 0 {
														v462 = int32(m.ExcTag)
														v463 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														F___cxa_guard_abort(m, int32(27586692))
														mBase = m.M
														v468 = m.ExcPending
														if v468 != 0 {
														} else {
															{
																m.ExcTag = uint32(v462)
																m.ExcVals[0] = uint64(v463)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v250 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586536, 0, 8))) = v250
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586528, 0, 8))) = v250
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586520, 0, 8))) = v250
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586560, 0, 4))) = int32(-1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586552, 0, 4))) = int32(27586568)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586544, 0, 4))) = v49
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586512, 0, 4))) = int32(16872840)
														v270 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586564, 0, 1))) = uint8(v270)
														v274 = v24 + int32(12)
														v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586516, 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = v276
														if v276 != int32(27462352) {
															v282 = base.AtomicRmwAdd32(m, v276, int32(4), int32(1))
														} else {
														}
														v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586512, 0, 4)))
														v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 8, 4)))
														m.T0[v285].(func(*base.Module, int32, int32))(m, int32(27586512), v274)
														mBase = m.M
														v287 = m.ExcPending
														if v287 != 0 {
															v288 = int32(m.ExcTag)
															v289 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v24
															v292 = F__ZNSt3__26localeD1Ev(m, v274)
															mBase = m.M
															v293 = m.ExcPending
															if v293 != 0 {
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586512, 0, 4))) = int32(16853804)
																v298 = F__ZNSt3__26localeD1Ev(m, int32(27586516))
																mBase = m.M
																v299 = m.ExcPending
																if v299 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v288)
																		m.ExcVals[0] = uint64(v289)
																		m.ExcPending = 1
																	}
																}
															}
															v462 = int32(m.ExcTag)
															v463 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F___cxa_guard_abort(m, int32(27586692))
															mBase = m.M
															v468 = m.ExcPending
															if v468 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v462)
																	m.ExcVals[0] = uint64(v463)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v301 = F__ZNSt3__26localeD1Ev(m, v274)
															mBase = m.M
															v302 = m.ExcPending
															if v302 != 0 {
																v462 = int32(m.ExcTag)
																v463 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F___cxa_guard_abort(m, int32(27586692))
																mBase = m.M
																v468 = m.ExcPending
																if v468 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v462)
																		m.ExcVals[0] = uint64(v463)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v304 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585748, 0, 4))) = v304
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585720, 0, 4))) = int32(16853892)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585712, 0, 4))) = int32(16853872)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585716, 0, 4))) = v304
																F__ZNSt3__28ios_base4initEPv(m, int32(27585720), int32(27586512))
																mBase = m.M
																v318 = m.ExcPending
																if v318 != 0 {
																	v319 = int32(m.ExcTag)
																	v320 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v24
																	v324 = F__ZNSt3__28ios_baseD2Ev(m, int32(27585720))
																	mBase = m.M
																	v325 = m.ExcPending
																	if v325 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v319)
																			m.ExcVals[0] = uint64(v320)
																			m.ExcPending = 1
																		}
																	}
																	v462 = int32(m.ExcTag)
																	v463 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	F___cxa_guard_abort(m, int32(27586692))
																	mBase = m.M
																	v468 = m.ExcPending
																	if v468 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v462)
																			m.ExcVals[0] = uint64(v463)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v328 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27585800, 0, 1))) = uint8(v328)
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585792, 0, 8))) = int64(-4294967296)
																	F__ZNSt3__211__stdoutbufIwEC2EP8_IO_FILEP11__mbstate_t(m, int32(27586576), v120, int32(27586624))
																	mBase = m.M
																	v336 = m.ExcPending
																	if v336 != 0 {
																		v462 = int32(m.ExcTag)
																		v463 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v9
																		F___cxa_guard_abort(m, int32(27586692))
																		mBase = m.M
																		v468 = m.ExcPending
																		if v468 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v462)
																				m.ExcVals[0] = uint64(v463)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585896, 0, 4))) = int32(16853940)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585892, 0, 4))) = int32(16853920)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585924, 0, 4))) = int32(0)
																		F__ZNSt3__28ios_base4initEPv(m, int32(27585896), int32(27586576))
																		mBase = m.M
																		v349 = m.ExcPending
																		if v349 != 0 {
																			v350 = int32(m.ExcTag)
																			v351 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v24
																			v355 = F__ZNSt3__28ios_baseD2Ev(m, int32(27585896))
																			mBase = m.M
																			v356 = m.ExcPending
																			if v356 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v350)
																					m.ExcVals[0] = uint64(v351)
																					m.ExcPending = 1
																				}
																			}
																			v462 = int32(m.ExcTag)
																			v463 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v9
																			F___cxa_guard_abort(m, int32(27586692))
																			mBase = m.M
																			v468 = m.ExcPending
																			if v468 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v462)
																					m.ExcVals[0] = uint64(v463)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v359 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27585976, 0, 1))) = uint8(v359)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27585968, 0, 8))) = int64(-4294967296)
																			F__ZNSt3__211__stdoutbufIwEC2EP8_IO_FILEP11__mbstate_t(m, int32(27586632), v153, int32(27586680))
																			mBase = m.M
																			v367 = m.ExcPending
																			if v367 != 0 {
																				v462 = int32(m.ExcTag)
																				v463 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v9
																				F___cxa_guard_abort(m, int32(27586692))
																				mBase = m.M
																				v468 = m.ExcPending
																				if v468 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v462)
																						m.ExcVals[0] = uint64(v463)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586072, 0, 4))) = int32(16853940)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586068, 0, 4))) = int32(16853920)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586100, 0, 4))) = int32(0)
																				F__ZNSt3__28ios_base4initEPv(m, int32(27586072), int32(27586632))
																				mBase = m.M
																				v380 = m.ExcPending
																				if v380 != 0 {
																					v381 = int32(m.ExcTag)
																					v382 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v24
																					v386 = F__ZNSt3__28ios_baseD2Ev(m, int32(27586072))
																					mBase = m.M
																					v387 = m.ExcPending
																					if v387 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v381)
																							m.ExcVals[0] = uint64(v382)
																							m.ExcPending = 1
																						}
																					}
																					v462 = int32(m.ExcTag)
																					v463 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v9
																					F___cxa_guard_abort(m, int32(27586692))
																					mBase = m.M
																					v468 = m.ExcPending
																					if v468 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v462)
																							m.ExcVals[0] = uint64(v463)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					v390 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586152, 0, 1))) = uint8(v390)
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586144, 0, 8))) = int64(-4294967296)
																					v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586068, 0, 4)))
																					v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396-int32(12))), 0, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586276, 0, 4))) = v390
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586248, 0, 4))) = int32(16853940)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586244, 0, 4))) = int32(16853920)
																					v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399+int32(27586068))), 24, 4)))
																					F__ZNSt3__28ios_base4initEPv(m, int32(27586248), v412)
																					mBase = m.M
																					v414 = m.ExcPending
																					if v414 != 0 {
																						v415 = int32(m.ExcTag)
																						v416 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v24
																						v420 = F__ZNSt3__28ios_baseD2Ev(m, int32(27586248))
																						mBase = m.M
																						v421 = m.ExcPending
																						if v421 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v415)
																								m.ExcVals[0] = uint64(v416)
																								m.ExcPending = 1
																							}
																						}
																						v462 = int32(m.ExcTag)
																						v463 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v9
																						F___cxa_guard_abort(m, int32(27586692))
																						mBase = m.M
																						v468 = m.ExcPending
																						if v468 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v462)
																								m.ExcVals[0] = uint64(v463)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						v424 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586328, 0, 1))) = uint8(v424)
																						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27586320, 0, 8))) = int64(-4294967296)
																						v429 = int32(27585712)
																						v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585712, 0, 4)))
																						v431 = int32(12)
																						v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430-v431)), 0, 4)))
																						v436 = int32(27585892)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433+v429)), 72, 4))) = v436
																						v438 = int32(27586068)
																						v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586068, 0, 4)))
																						v441 = v439 - v431
																						v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
																						v444 = v442 + v438
																						v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4))) = v445 | int32(8192)
																						v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+v438)), 72, 4))) = v436
																						m.G0 = v24 + int32(16)
																						F___cxa_atexit(m, int32(12440))
																						mBase = m.M
																						v472 = m.ExcPending
																						if v472 != 0 {
																							return int32(0)
																						} else {
																							F___cxa_guard_release(m, int32(27586692))
																							mBase = m.M
																							v475 = m.ExcPending
																							if v475 != 0 {
																								return int32(0)
																							} else {
																								return l0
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
		}
	}
}
func F__ZNSt3__28ios_base5iwordEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	v12 = l1 + int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(v12) <= base.Ui32(v13) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v73 = v15
		v75 = v16
		if base.Ui32(v12) < base.Ui32(v75) {
			v81 = v75
		} else {
			v81 = v12
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v81
		return v73 + l1<<(uint(int32(2))%32)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v20 = v13 << (uint(int32(1)) % 32)
		if base.Ui32(v12) < base.Ui32(v20) {
			v22 = v20
		} else {
			v22 = v12
		}
		if base.Ui32(int32(536870911)) <= base.Ui32(v12) {
			v25 = int32(1073741823)
		} else {
			v25 = v22
		}
		v27 = v25 << (uint(int32(2)) % 32)
		v28 = F___wrap_realloc(m, v17, v27)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v28 == int32(0) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v36 = v34 | int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v38&v36 != 0 {
					F__ZNSt3__215__throw_failureB8ne200100EPKc(m)
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v40 = int32(27462048)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462048, 0, 4))) = int32(0)
					return v40
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v28
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				if base.Ui32(v25) <= base.Ui32(v46) {
				} else {
					v51 = v46 << (uint(int32(2)) % 32)
					v52 = v28 + v51
					v54 = v52 + int32(4)
					v55 = v28 + v27
					if base.Ui32(v55) < base.Ui32(v54) {
						v57 = v54
					} else {
						v57 = v55
					}
					v63 = (v28^int32(-1)+v57-v51)&int32(-4) + int32(4)
					if v63 == int32(0) {
					} else {
						base.MemoryFill(m, v52, int32(0), v63)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v25
				v73 = v28
				v75 = v46
				if base.Ui32(v12) < base.Ui32(v75) {
					v81 = v75
				} else {
					v81 = v12
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v81
				return v73 + l1<<(uint(int32(2))%32)
			}
		}
	}
}
