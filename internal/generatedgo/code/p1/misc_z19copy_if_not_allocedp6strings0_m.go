package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z19copy_if_not_allocedP6StringS0_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	v4 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v21 == v4 {
		if l0 == l1 {
			v67 = l2 + int32(1)
			if base.Ui32(v67) <= base.Ui32(v21) {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v117 = v69
				v124 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
				return l1
			} else {
				v73 = v67&int32(-8) + int32(8)
				if base.Ui32(v73) <= base.Ui32(v67) {
					return l1
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
					if v78 == int32(1) {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
						v83 = int32(16)
						v87 = F_my_realloc(m, v81, v73, v82<<(uint(v83)%32)|v83)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							if v87 != 0 {
								v110 = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v73
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v110
								v117 = v110
								v124 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
								return l1
							} else {
								return l1
							}
						}
					} else {
						v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
						v91 = int32(16)
						v95 = F_my_malloc(m, v73, v90<<(uint(v91)%32)|v91)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							if v95 == int32(0) {
								return l1
							} else {
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								if v100 != 0 {
									if v100 != 0 {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										base.MemoryCopy(m, v95, v101, v100)
									} else {
									}
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v104 = v103
								} else {
									v104 = v4
								}
								v106 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v95)), 0, 1))) = uint8(v106)
								v108 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v108)
								v110 = v95
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v73
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v110
								v117 = v110
								v124 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
								return l1
							}
						}
					}
				}
			}
		} else {
			v128 = l0 + int32(4)
			v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
			if v129 != int32(1) {
				v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v375 != 0 {
					v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
				} else {
					v378 = int32(0)
				}
				if v378 == int32(0) {
					v384 = l2&int32(-8) + int32(8)
					if base.Ui32(v384) <= base.Ui32(l2) {
						return l1
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
						if base.Ui32(v384) <= base.Ui32(v375) {
							v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
							v412 = v390
							v415 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if base.Ui32(v421) < base.Ui32(l2) {
								v423 = v421
							} else {
								v423 = l2
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
							if v423 == int32(0) {
							} else {
								if v423 == int32(0) {
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									base.MemoryCopy(m, v429, v430, v423)
								}
							}
							v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
							return l0
						} else {
							if v129 != 0 {
								v391 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v391)
								v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								F_my_free(m, v393)
								mBase = m.M
								v395 = m.ExcPending
								if v395 != 0 {
									return int32(0)
								} else {
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
									v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
									v399 = int32(16)
									v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
									mBase = m.M
									v404 = m.ExcPending
									if v404 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
										if v403 == int32(0) {
											return l1
										} else {
											v409 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
											v412 = v403
											v415 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
											v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if base.Ui32(v421) < base.Ui32(l2) {
												v423 = v421
											} else {
												v423 = l2
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
											if v423 == int32(0) {
											} else {
												if v423 == int32(0) {
												} else {
													v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
													v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													base.MemoryCopy(m, v429, v430, v423)
												}
											}
											v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
											return l0
										}
									}
								}
							} else {
								v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
								v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
								v399 = int32(16)
								v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
								mBase = m.M
								v404 = m.ExcPending
								if v404 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
									if v403 == int32(0) {
										return l1
									} else {
										v409 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
										v412 = v403
										v415 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
										v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										if base.Ui32(v421) < base.Ui32(l2) {
											v423 = v421
										} else {
											v423 = l2
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
										if v423 == int32(0) {
										} else {
											if v423 == int32(0) {
											} else {
												v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												base.MemoryCopy(m, v429, v430, v423)
											}
										}
										v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
										return l0
									}
								}
							}
						}
					}
				} else {
					v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if base.Ui32(v421) < base.Ui32(l2) {
						v423 = v421
					} else {
						v423 = l2
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
					if v423 == int32(0) {
					} else {
						if v423 == int32(0) {
						} else {
							v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
							v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							base.MemoryCopy(m, v429, v430, v423)
						}
					}
					v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
					return l0
				}
			} else {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
				if base.Ui32(v132) < base.Ui32(v133) {
					v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v375 != 0 {
						v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
					} else {
						v378 = int32(0)
					}
					if v378 == int32(0) {
						v384 = l2&int32(-8) + int32(8)
						if base.Ui32(v384) <= base.Ui32(l2) {
							return l1
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							if base.Ui32(v384) <= base.Ui32(v375) {
								v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
								v412 = v390
								v415 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								if base.Ui32(v421) < base.Ui32(l2) {
									v423 = v421
								} else {
									v423 = l2
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
								if v423 == int32(0) {
								} else {
									if v423 == int32(0) {
									} else {
										v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										base.MemoryCopy(m, v429, v430, v423)
									}
								}
								v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
								return l0
							} else {
								if v129 != 0 {
									v391 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v391)
									v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									F_my_free(m, v393)
									mBase = m.M
									v395 = m.ExcPending
									if v395 != 0 {
										return int32(0)
									} else {
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
										v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v399 = int32(16)
										v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
										mBase = m.M
										v404 = m.ExcPending
										if v404 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
											if v403 == int32(0) {
												return l1
											} else {
												v409 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
												v412 = v403
												v415 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
												v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												if base.Ui32(v421) < base.Ui32(l2) {
													v423 = v421
												} else {
													v423 = l2
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
												if v423 == int32(0) {
												} else {
													if v423 == int32(0) {
													} else {
														v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														base.MemoryCopy(m, v429, v430, v423)
													}
												}
												v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
												return l0
											}
										}
									}
								} else {
									v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
									v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
									v399 = int32(16)
									v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
									mBase = m.M
									v404 = m.ExcPending
									if v404 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
										if v403 == int32(0) {
											return l1
										} else {
											v409 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
											v412 = v403
											v415 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
											v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if base.Ui32(v421) < base.Ui32(l2) {
												v423 = v421
											} else {
												v423 = l2
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
											if v423 == int32(0) {
											} else {
												if v423 == int32(0) {
												} else {
													v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
													v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													base.MemoryCopy(m, v429, v430, v423)
												}
											}
											v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
											return l0
										}
									}
								}
							}
						}
					} else {
						v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if base.Ui32(v421) < base.Ui32(l2) {
							v423 = v421
						} else {
							v423 = l2
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
						if v423 == int32(0) {
						} else {
							if v423 == int32(0) {
							} else {
								v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
								v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								base.MemoryCopy(m, v429, v430, v423)
							}
						}
						v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
						return l0
					}
				} else {
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if base.Ui32(v133+v135) <= base.Ui32(v132) {
						v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v375 != 0 {
							v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
						} else {
							v378 = int32(0)
						}
						if v378 == int32(0) {
							v384 = l2&int32(-8) + int32(8)
							if base.Ui32(v384) <= base.Ui32(l2) {
								return l1
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								if base.Ui32(v384) <= base.Ui32(v375) {
									v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v412 = v390
									v415 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if base.Ui32(v421) < base.Ui32(l2) {
										v423 = v421
									} else {
										v423 = l2
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
									if v423 == int32(0) {
									} else {
										if v423 == int32(0) {
										} else {
											v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											base.MemoryCopy(m, v429, v430, v423)
										}
									}
									v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
									return l0
								} else {
									if v129 != 0 {
										v391 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v391)
										v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										F_my_free(m, v393)
										mBase = m.M
										v395 = m.ExcPending
										if v395 != 0 {
											return int32(0)
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v399 = int32(16)
											v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
											mBase = m.M
											v404 = m.ExcPending
											if v404 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
												if v403 == int32(0) {
													return l1
												} else {
													v409 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
													v412 = v403
													v415 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
													v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													if base.Ui32(v421) < base.Ui32(l2) {
														v423 = v421
													} else {
														v423 = l2
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
													if v423 == int32(0) {
													} else {
														if v423 == int32(0) {
														} else {
															v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
															v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															base.MemoryCopy(m, v429, v430, v423)
														}
													}
													v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
													return l0
												}
											}
										}
									} else {
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
										v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v399 = int32(16)
										v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
										mBase = m.M
										v404 = m.ExcPending
										if v404 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
											if v403 == int32(0) {
												return l1
											} else {
												v409 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
												v412 = v403
												v415 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
												v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												if base.Ui32(v421) < base.Ui32(l2) {
													v423 = v421
												} else {
													v423 = l2
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
												if v423 == int32(0) {
												} else {
													if v423 == int32(0) {
													} else {
														v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														base.MemoryCopy(m, v429, v430, v423)
													}
												}
												v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
												return l0
											}
										}
									}
								}
							}
						} else {
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if base.Ui32(v421) < base.Ui32(l2) {
								v423 = v421
							} else {
								v423 = l2
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
							if v423 == int32(0) {
							} else {
								if v423 == int32(0) {
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									base.MemoryCopy(m, v429, v430, v423)
								}
							}
							v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
							return l0
						}
					} else {
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v143 = v132 + v138 - (v133 + v140) + v140
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v143
						v145 = v132 - v133
						if base.Ui32(v143) < base.Ui32(v145) {
							v302 = l2 + int32(1)
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if base.Ui32(v302) <= base.Ui32(v303) {
								v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
								v352 = v305
								v360 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
								v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
								return l0
							} else {
								v309 = v302&int32(-8) + int32(8)
								if base.Ui32(v309) <= base.Ui32(v302) {
									v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
									return l0
								} else {
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
									v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
									if v313 == int32(1) {
										v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v318 = int32(16)
										v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
										mBase = m.M
										v323 = m.ExcPending
										if v323 != 0 {
											return int32(0)
										} else {
											if v322 != 0 {
												v344 = v322
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
												v352 = v344
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											} else {
											}
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
											return l0
										}
									} else {
										v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v325 = int32(16)
										v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
										mBase = m.M
										v330 = m.ExcPending
										if v330 != 0 {
											return int32(0)
										} else {
											if v329 == int32(0) {
											} else {
												v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v334 != 0 {
													if v334 != 0 {
														v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														base.MemoryCopy(m, v329, v335, v334)
													} else {
													}
													v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													v338 = v337
												} else {
													v338 = int32(0)
												}
												v340 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
												v342 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
												v344 = v329
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
												v352 = v344
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											}
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
											return l0
										}
									}
								}
							}
						} else {
							if int32(0) < v145 {
								v149 = v143 - v145
								if v149 == int32(0) {
								} else {
									base.MemoryCopy(m, v133, v133+v145, v149)
								}
								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
								v302 = l2 + int32(1)
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if base.Ui32(v302) <= base.Ui32(v303) {
									v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v352 = v305
									v360 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
									v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
									return l0
								} else {
									v309 = v302&int32(-8) + int32(8)
									if base.Ui32(v309) <= base.Ui32(v302) {
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
										return l0
									} else {
										v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
										v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
										if v313 == int32(1) {
											v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v318 = int32(16)
											v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
											mBase = m.M
											v323 = m.ExcPending
											if v323 != 0 {
												return int32(0)
											} else {
												if v322 != 0 {
													v344 = v322
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
													v352 = v344
													v360 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												} else {
												}
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
												return l0
											}
										} else {
											v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v325 = int32(16)
											v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
											mBase = m.M
											v330 = m.ExcPending
											if v330 != 0 {
												return int32(0)
											} else {
												if v329 == int32(0) {
												} else {
													v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													if v334 != 0 {
														if v334 != 0 {
															v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															base.MemoryCopy(m, v329, v335, v334)
														} else {
														}
														v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														v338 = v337
													} else {
														v338 = int32(0)
													}
													v340 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
													v342 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
													v344 = v329
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
													v352 = v344
													v360 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												}
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
												return l0
											}
										}
									}
								}
							} else {
								if v133 == v132 {
									v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
									v302 = l2 + int32(1)
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if base.Ui32(v302) <= base.Ui32(v303) {
										v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v352 = v305
										v360 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
										return l0
									} else {
										v309 = v302&int32(-8) + int32(8)
										if base.Ui32(v309) <= base.Ui32(v302) {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
											return l0
										} else {
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
											if v313 == int32(1) {
												v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v318 = int32(16)
												v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
												mBase = m.M
												v323 = m.ExcPending
												if v323 != 0 {
													return int32(0)
												} else {
													if v322 != 0 {
														v344 = v322
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													} else {
													}
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
													return l0
												}
											} else {
												v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v325 = int32(16)
												v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
												mBase = m.M
												v330 = m.ExcPending
												if v330 != 0 {
													return int32(0)
												} else {
													if v329 == int32(0) {
													} else {
														v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if v334 != 0 {
															if v334 != 0 {
																v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																base.MemoryCopy(m, v329, v335, v334)
															} else {
															}
															v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															v338 = v337
														} else {
															v338 = int32(0)
														}
														v340 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
														v342 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
														v344 = v329
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													}
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
													return l0
												}
											}
										}
									}
								} else {
									v155 = v143 - v145
									if base.Ui32(v155) < base.Ui32(v135) {
										v158 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v155)), 0, 1))) = uint8(v158)
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v164 = v162 + v163
										v165 = v164 - v145
										v166 = v162 - v145
										if v166 == int32(0) {
										} else {
											if base.Ui32(v166) < base.Ui32(int32(16)) {
												v208 = v165
												v209 = v164
												v213 = v166
												v219 = v213 & int32(3)
												if v219 != 0 {
													v222 = v208
													v223 = v209
													v225 = v219
													for {
														v230 = int32(1)
														v231 = v222 - v230
														v233 = v223 - v230
														v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
														v237 = v225 - v230
														if v237 != 0 {
															v222 = v231
															v223 = v233
															v225 = v237
															continue
														} else {
															break
														}
														break
													}
													v238 = v231
													v239 = v233
													v243 = v213 & int32(-4)
												} else {
													v238 = v208
													v239 = v209
													v243 = v213
												}
												if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v248 = int32(4)
													v255 = v238 - v248
													v256 = v239 - v248
													v257 = v243
													for {
														v260 = int32(3)
														v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
														v266 = int32(2)
														v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
														v272 = int32(1)
														v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
														v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
														v280 = int32(4)
														v285 = v257 - v280
														if v285 != 0 {
															v255 = v255 - v280
															v256 = v256 - v280
															v257 = v285
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
													v208 = v165
													v209 = v164
													v213 = v166
													v219 = v213 & int32(3)
													if v219 != 0 {
														v222 = v208
														v223 = v209
														v225 = v219
														for {
															v230 = int32(1)
															v231 = v222 - v230
															v233 = v223 - v230
															v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
															v237 = v225 - v230
															if v237 != 0 {
																v222 = v231
																v223 = v233
																v225 = v237
																continue
															} else {
																break
															}
															break
														}
														v238 = v231
														v239 = v233
														v243 = v213 & int32(-4)
													} else {
														v238 = v208
														v239 = v209
														v243 = v213
													}
													if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
													} else {
														v248 = int32(4)
														v255 = v238 - v248
														v256 = v239 - v248
														v257 = v243
														for {
															v260 = int32(3)
															v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
															v266 = int32(2)
															v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
															v272 = int32(1)
															v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
															v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
															v280 = int32(4)
															v285 = v257 - v280
															if v285 != 0 {
																v255 = v255 - v280
																v256 = v256 - v280
																v257 = v285
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													v179 = int32(16)
													v186 = v166 & int32(-16)
													v192 = v164 - v179
													v193 = v165 - v179
													v196 = v186
													for {
														v197 = int32(0)
														v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
														v201 = int32(16)
														v206 = v196 - v201
														if v206 != 0 {
															v192 = v192 - v201
															v193 = v193 - v201
															v196 = v206
															continue
														} else {
															break
														}
														break
													}
													if v166 == v186 {
													} else {
														v208 = v165 - v186
														v209 = v164 - v186
														v213 = v166 & int32(15)
														v219 = v213 & int32(3)
														if v219 != 0 {
															v222 = v208
															v223 = v209
															v225 = v219
															for {
																v230 = int32(1)
																v231 = v222 - v230
																v233 = v223 - v230
																v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																v237 = v225 - v230
																if v237 != 0 {
																	v222 = v231
																	v223 = v233
																	v225 = v237
																	continue
																} else {
																	break
																}
																break
															}
															v238 = v231
															v239 = v233
															v243 = v213 & int32(-4)
														} else {
															v238 = v208
															v239 = v209
															v243 = v213
														}
														if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v248 = int32(4)
															v255 = v238 - v248
															v256 = v239 - v248
															v257 = v243
															for {
																v260 = int32(3)
																v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																v266 = int32(2)
																v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																v272 = int32(1)
																v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																v280 = int32(4)
																v285 = v257 - v280
																if v285 != 0 {
																	v255 = v255 - v280
																	v256 = v256 - v280
																	v257 = v285
																	continue
																} else {
																	break
																}
																break
															}
														}
													}
												}
											}
										}
										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
										v302 = l2 + int32(1)
										v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if base.Ui32(v302) <= base.Ui32(v303) {
											v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v352 = v305
											v360 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
											return l0
										} else {
											v309 = v302&int32(-8) + int32(8)
											if base.Ui32(v309) <= base.Ui32(v302) {
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
												return l0
											} else {
												v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
												v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
												if v313 == int32(1) {
													v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v318 = int32(16)
													v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
													mBase = m.M
													v323 = m.ExcPending
													if v323 != 0 {
														return int32(0)
													} else {
														if v322 != 0 {
															v344 = v322
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														} else {
														}
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
														return l0
													}
												} else {
													v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v325 = int32(16)
													v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
													mBase = m.M
													v330 = m.ExcPending
													if v330 != 0 {
														return int32(0)
													} else {
														if v329 == int32(0) {
														} else {
															v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															if v334 != 0 {
																if v334 != 0 {
																	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	base.MemoryCopy(m, v329, v335, v334)
																} else {
																}
																v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																v338 = v337
															} else {
																v338 = int32(0)
															}
															v340 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
															v342 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
															v344 = v329
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														}
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
														return l0
													}
												}
											}
										}
									} else {
										v160 = F__ZN13Binary_string18realloc_with_extraEm(m, v128, v155)
										mBase = m.M
										v161 = m.ExcPending
										if v161 != 0 {
											return int32(0)
										} else {
											if v160 != 0 {
											} else {
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v164 = v162 + v163
												v165 = v164 - v145
												v166 = v162 - v145
												if v166 == int32(0) {
												} else {
													if base.Ui32(v166) < base.Ui32(int32(16)) {
														v208 = v165
														v209 = v164
														v213 = v166
														v219 = v213 & int32(3)
														if v219 != 0 {
															v222 = v208
															v223 = v209
															v225 = v219
															for {
																v230 = int32(1)
																v231 = v222 - v230
																v233 = v223 - v230
																v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																v237 = v225 - v230
																if v237 != 0 {
																	v222 = v231
																	v223 = v233
																	v225 = v237
																	continue
																} else {
																	break
																}
																break
															}
															v238 = v231
															v239 = v233
															v243 = v213 & int32(-4)
														} else {
															v238 = v208
															v239 = v209
															v243 = v213
														}
														if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v248 = int32(4)
															v255 = v238 - v248
															v256 = v239 - v248
															v257 = v243
															for {
																v260 = int32(3)
																v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																v266 = int32(2)
																v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																v272 = int32(1)
																v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																v280 = int32(4)
																v285 = v257 - v280
																if v285 != 0 {
																	v255 = v255 - v280
																	v256 = v256 - v280
																	v257 = v285
																	continue
																} else {
																	break
																}
																break
															}
														}
													} else {
														if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
															v208 = v165
															v209 = v164
															v213 = v166
															v219 = v213 & int32(3)
															if v219 != 0 {
																v222 = v208
																v223 = v209
																v225 = v219
																for {
																	v230 = int32(1)
																	v231 = v222 - v230
																	v233 = v223 - v230
																	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																	v237 = v225 - v230
																	if v237 != 0 {
																		v222 = v231
																		v223 = v233
																		v225 = v237
																		continue
																	} else {
																		break
																	}
																	break
																}
																v238 = v231
																v239 = v233
																v243 = v213 & int32(-4)
															} else {
																v238 = v208
																v239 = v209
																v243 = v213
															}
															if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
															} else {
																v248 = int32(4)
																v255 = v238 - v248
																v256 = v239 - v248
																v257 = v243
																for {
																	v260 = int32(3)
																	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																	v266 = int32(2)
																	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																	v272 = int32(1)
																	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																	v280 = int32(4)
																	v285 = v257 - v280
																	if v285 != 0 {
																		v255 = v255 - v280
																		v256 = v256 - v280
																		v257 = v285
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v179 = int32(16)
															v186 = v166 & int32(-16)
															v192 = v164 - v179
															v193 = v165 - v179
															v196 = v186
															for {
																v197 = int32(0)
																v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
																v201 = int32(16)
																v206 = v196 - v201
																if v206 != 0 {
																	v192 = v192 - v201
																	v193 = v193 - v201
																	v196 = v206
																	continue
																} else {
																	break
																}
																break
															}
															if v166 == v186 {
															} else {
																v208 = v165 - v186
																v209 = v164 - v186
																v213 = v166 & int32(15)
																v219 = v213 & int32(3)
																if v219 != 0 {
																	v222 = v208
																	v223 = v209
																	v225 = v219
																	for {
																		v230 = int32(1)
																		v231 = v222 - v230
																		v233 = v223 - v230
																		v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																		v237 = v225 - v230
																		if v237 != 0 {
																			v222 = v231
																			v223 = v233
																			v225 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v238 = v231
																	v239 = v233
																	v243 = v213 & int32(-4)
																} else {
																	v238 = v208
																	v239 = v209
																	v243 = v213
																}
																if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																} else {
																	v248 = int32(4)
																	v255 = v238 - v248
																	v256 = v239 - v248
																	v257 = v243
																	for {
																		v260 = int32(3)
																		v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																		v266 = int32(2)
																		v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																		v272 = int32(1)
																		v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																		v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																		v280 = int32(4)
																		v285 = v257 - v280
																		if v285 != 0 {
																			v255 = v255 - v280
																			v256 = v256 - v280
																			v257 = v285
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															}
														}
													}
												}
												v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
											}
											v302 = l2 + int32(1)
											v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if base.Ui32(v302) <= base.Ui32(v303) {
												v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v352 = v305
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
												return l0
											} else {
												v309 = v302&int32(-8) + int32(8)
												if base.Ui32(v309) <= base.Ui32(v302) {
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
													return l0
												} else {
													v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
													v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
													if v313 == int32(1) {
														v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v318 = int32(16)
														v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
														mBase = m.M
														v323 = m.ExcPending
														if v323 != 0 {
															return int32(0)
														} else {
															if v322 != 0 {
																v344 = v322
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															} else {
															}
															v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
															return l0
														}
													} else {
														v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v325 = int32(16)
														v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
														mBase = m.M
														v330 = m.ExcPending
														if v330 != 0 {
															return int32(0)
														} else {
															if v329 == int32(0) {
															} else {
																v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v334 != 0 {
																	if v334 != 0 {
																		v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		base.MemoryCopy(m, v329, v335, v334)
																	} else {
																	}
																	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	v338 = v337
																} else {
																	v338 = int32(0)
																}
																v340 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																v342 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
																v344 = v329
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															}
															v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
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
	} else {
		if base.Ui32(l2) <= base.Ui32(v21) {
			return l1
		} else {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
			if v26 != int32(1) {
				if l0 == l1 {
					v67 = l2 + int32(1)
					if base.Ui32(v67) <= base.Ui32(v21) {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v117 = v69
						v124 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
						return l1
					} else {
						v73 = v67&int32(-8) + int32(8)
						if base.Ui32(v73) <= base.Ui32(v67) {
							return l1
						} else {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
							if v78 == int32(1) {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
								v83 = int32(16)
								v87 = F_my_realloc(m, v81, v73, v82<<(uint(v83)%32)|v83)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									if v87 != 0 {
										v110 = v87
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v73
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v110
										v117 = v110
										v124 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
										return l1
									} else {
										return l1
									}
								}
							} else {
								v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
								v91 = int32(16)
								v95 = F_my_malloc(m, v73, v90<<(uint(v91)%32)|v91)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									if v95 == int32(0) {
										return l1
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										if v100 != 0 {
											if v100 != 0 {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												base.MemoryCopy(m, v95, v101, v100)
											} else {
											}
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											v104 = v103
										} else {
											v104 = v4
										}
										v106 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v95)), 0, 1))) = uint8(v106)
										v108 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v108)
										v110 = v95
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v73
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v110
										v117 = v110
										v124 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+l2)), 0, 1))) = uint8(v124)
										return l1
									}
								}
							}
						}
					}
				} else {
					v128 = l0 + int32(4)
					v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
					if v129 != int32(1) {
						v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v375 != 0 {
							v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
						} else {
							v378 = int32(0)
						}
						if v378 == int32(0) {
							v384 = l2&int32(-8) + int32(8)
							if base.Ui32(v384) <= base.Ui32(l2) {
								return l1
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								if base.Ui32(v384) <= base.Ui32(v375) {
									v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v412 = v390
									v415 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if base.Ui32(v421) < base.Ui32(l2) {
										v423 = v421
									} else {
										v423 = l2
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
									if v423 == int32(0) {
									} else {
										if v423 == int32(0) {
										} else {
											v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											base.MemoryCopy(m, v429, v430, v423)
										}
									}
									v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
									return l0
								} else {
									if v129 != 0 {
										v391 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v391)
										v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										F_my_free(m, v393)
										mBase = m.M
										v395 = m.ExcPending
										if v395 != 0 {
											return int32(0)
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v399 = int32(16)
											v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
											mBase = m.M
											v404 = m.ExcPending
											if v404 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
												if v403 == int32(0) {
													return l1
												} else {
													v409 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
													v412 = v403
													v415 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
													v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													if base.Ui32(v421) < base.Ui32(l2) {
														v423 = v421
													} else {
														v423 = l2
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
													if v423 == int32(0) {
													} else {
														if v423 == int32(0) {
														} else {
															v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
															v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															base.MemoryCopy(m, v429, v430, v423)
														}
													}
													v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
													return l0
												}
											}
										}
									} else {
										v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
										v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v399 = int32(16)
										v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
										mBase = m.M
										v404 = m.ExcPending
										if v404 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
											if v403 == int32(0) {
												return l1
											} else {
												v409 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
												v412 = v403
												v415 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
												v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												if base.Ui32(v421) < base.Ui32(l2) {
													v423 = v421
												} else {
													v423 = l2
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
												if v423 == int32(0) {
												} else {
													if v423 == int32(0) {
													} else {
														v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														base.MemoryCopy(m, v429, v430, v423)
													}
												}
												v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
												return l0
											}
										}
									}
								}
							}
						} else {
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if base.Ui32(v421) < base.Ui32(l2) {
								v423 = v421
							} else {
								v423 = l2
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
							if v423 == int32(0) {
							} else {
								if v423 == int32(0) {
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
									v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									base.MemoryCopy(m, v429, v430, v423)
								}
							}
							v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
							return l0
						}
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
						if base.Ui32(v132) < base.Ui32(v133) {
							v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v375 != 0 {
								v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
							} else {
								v378 = int32(0)
							}
							if v378 == int32(0) {
								v384 = l2&int32(-8) + int32(8)
								if base.Ui32(v384) <= base.Ui32(l2) {
									return l1
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									if base.Ui32(v384) <= base.Ui32(v375) {
										v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v412 = v390
										v415 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
										v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										if base.Ui32(v421) < base.Ui32(l2) {
											v423 = v421
										} else {
											v423 = l2
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
										if v423 == int32(0) {
										} else {
											if v423 == int32(0) {
											} else {
												v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												base.MemoryCopy(m, v429, v430, v423)
											}
										}
										v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
										return l0
									} else {
										if v129 != 0 {
											v391 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v391)
											v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											F_my_free(m, v393)
											mBase = m.M
											v395 = m.ExcPending
											if v395 != 0 {
												return int32(0)
											} else {
												v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
												v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v399 = int32(16)
												v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
												mBase = m.M
												v404 = m.ExcPending
												if v404 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
													if v403 == int32(0) {
														return l1
													} else {
														v409 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
														v412 = v403
														v415 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
														v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
														if base.Ui32(v421) < base.Ui32(l2) {
															v423 = v421
														} else {
															v423 = l2
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
														if v423 == int32(0) {
														} else {
															if v423 == int32(0) {
															} else {
																v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																base.MemoryCopy(m, v429, v430, v423)
															}
														}
														v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
														return l0
													}
												}
											}
										} else {
											v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v399 = int32(16)
											v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
											mBase = m.M
											v404 = m.ExcPending
											if v404 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
												if v403 == int32(0) {
													return l1
												} else {
													v409 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
													v412 = v403
													v415 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
													v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													if base.Ui32(v421) < base.Ui32(l2) {
														v423 = v421
													} else {
														v423 = l2
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
													if v423 == int32(0) {
													} else {
														if v423 == int32(0) {
														} else {
															v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
															v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															base.MemoryCopy(m, v429, v430, v423)
														}
													}
													v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
													return l0
												}
											}
										}
									}
								}
							} else {
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								if base.Ui32(v421) < base.Ui32(l2) {
									v423 = v421
								} else {
									v423 = l2
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
								if v423 == int32(0) {
								} else {
									if v423 == int32(0) {
									} else {
										v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										base.MemoryCopy(m, v429, v430, v423)
									}
								}
								v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
								return l0
							}
						} else {
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if base.Ui32(v133+v135) <= base.Ui32(v132) {
								v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v375 != 0 {
									v378 = base.B2i32(base.Ui32(l2) <= base.Ui32(v375))
								} else {
									v378 = int32(0)
								}
								if v378 == int32(0) {
									v384 = l2&int32(-8) + int32(8)
									if base.Ui32(v384) <= base.Ui32(l2) {
										return l1
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
										if base.Ui32(v384) <= base.Ui32(v375) {
											v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v412 = v390
											v415 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
											v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if base.Ui32(v421) < base.Ui32(l2) {
												v423 = v421
											} else {
												v423 = l2
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
											if v423 == int32(0) {
											} else {
												if v423 == int32(0) {
												} else {
													v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
													v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													base.MemoryCopy(m, v429, v430, v423)
												}
											}
											v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
											return l0
										} else {
											if v129 != 0 {
												v391 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v391)
												v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												F_my_free(m, v393)
												mBase = m.M
												v395 = m.ExcPending
												if v395 != 0 {
													return int32(0)
												} else {
													v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
													v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v399 = int32(16)
													v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
													mBase = m.M
													v404 = m.ExcPending
													if v404 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
														if v403 == int32(0) {
															return l1
														} else {
															v409 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
															v412 = v403
															v415 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
															v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
															if base.Ui32(v421) < base.Ui32(l2) {
																v423 = v421
															} else {
																v423 = l2
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
															if v423 == int32(0) {
															} else {
																if v423 == int32(0) {
																} else {
																	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	base.MemoryCopy(m, v429, v430, v423)
																}
															}
															v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
															return l0
														}
													}
												}
											} else {
												v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
												v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v399 = int32(16)
												v403 = F_my_malloc(m, v384, v398<<(uint(v399)%32)|v399)
												mBase = m.M
												v404 = m.ExcPending
												if v404 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v403
													if v403 == int32(0) {
														return l1
													} else {
														v409 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v409)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v384
														v412 = v403
														v415 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v415)
														v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
														if base.Ui32(v421) < base.Ui32(l2) {
															v423 = v421
														} else {
															v423 = l2
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
														if v423 == int32(0) {
														} else {
															if v423 == int32(0) {
															} else {
																v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
																v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																base.MemoryCopy(m, v429, v430, v423)
															}
														}
														v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
														return l0
													}
												}
											}
										}
									}
								} else {
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if base.Ui32(v421) < base.Ui32(l2) {
										v423 = v421
									} else {
										v423 = l2
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v423
									if v423 == int32(0) {
									} else {
										if v423 == int32(0) {
										} else {
											v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											base.MemoryCopy(m, v429, v430, v423)
										}
									}
									v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
									return l0
								}
							} else {
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v143 = v132 + v138 - (v133 + v140) + v140
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v143
								v145 = v132 - v133
								if base.Ui32(v143) < base.Ui32(v145) {
									v302 = l2 + int32(1)
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if base.Ui32(v302) <= base.Ui32(v303) {
										v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
										v352 = v305
										v360 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
										return l0
									} else {
										v309 = v302&int32(-8) + int32(8)
										if base.Ui32(v309) <= base.Ui32(v302) {
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
											return l0
										} else {
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
											if v313 == int32(1) {
												v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v318 = int32(16)
												v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
												mBase = m.M
												v323 = m.ExcPending
												if v323 != 0 {
													return int32(0)
												} else {
													if v322 != 0 {
														v344 = v322
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													} else {
													}
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
													return l0
												}
											} else {
												v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v325 = int32(16)
												v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
												mBase = m.M
												v330 = m.ExcPending
												if v330 != 0 {
													return int32(0)
												} else {
													if v329 == int32(0) {
													} else {
														v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if v334 != 0 {
															if v334 != 0 {
																v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																base.MemoryCopy(m, v329, v335, v334)
															} else {
															}
															v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															v338 = v337
														} else {
															v338 = int32(0)
														}
														v340 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
														v342 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
														v344 = v329
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
														v352 = v344
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													}
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
													return l0
												}
											}
										}
									}
								} else {
									if int32(0) < v145 {
										v149 = v143 - v145
										if v149 == int32(0) {
										} else {
											base.MemoryCopy(m, v133, v133+v145, v149)
										}
										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
										v302 = l2 + int32(1)
										v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if base.Ui32(v302) <= base.Ui32(v303) {
											v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
											v352 = v305
											v360 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
											v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
											return l0
										} else {
											v309 = v302&int32(-8) + int32(8)
											if base.Ui32(v309) <= base.Ui32(v302) {
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
												return l0
											} else {
												v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
												v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
												if v313 == int32(1) {
													v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v318 = int32(16)
													v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
													mBase = m.M
													v323 = m.ExcPending
													if v323 != 0 {
														return int32(0)
													} else {
														if v322 != 0 {
															v344 = v322
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														} else {
														}
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
														return l0
													}
												} else {
													v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
													v325 = int32(16)
													v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
													mBase = m.M
													v330 = m.ExcPending
													if v330 != 0 {
														return int32(0)
													} else {
														if v329 == int32(0) {
														} else {
															v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															if v334 != 0 {
																if v334 != 0 {
																	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	base.MemoryCopy(m, v329, v335, v334)
																} else {
																}
																v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																v338 = v337
															} else {
																v338 = int32(0)
															}
															v340 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
															v342 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
															v344 = v329
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
															v352 = v344
															v360 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														}
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
														return l0
													}
												}
											}
										}
									} else {
										if v133 == v132 {
											v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
											v302 = l2 + int32(1)
											v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if base.Ui32(v302) <= base.Ui32(v303) {
												v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
												v352 = v305
												v360 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
												v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
												return l0
											} else {
												v309 = v302&int32(-8) + int32(8)
												if base.Ui32(v309) <= base.Ui32(v302) {
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
													return l0
												} else {
													v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
													v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
													if v313 == int32(1) {
														v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v318 = int32(16)
														v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
														mBase = m.M
														v323 = m.ExcPending
														if v323 != 0 {
															return int32(0)
														} else {
															if v322 != 0 {
																v344 = v322
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															} else {
															}
															v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
															return l0
														}
													} else {
														v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
														v325 = int32(16)
														v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
														mBase = m.M
														v330 = m.ExcPending
														if v330 != 0 {
															return int32(0)
														} else {
															if v329 == int32(0) {
															} else {
																v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v334 != 0 {
																	if v334 != 0 {
																		v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		base.MemoryCopy(m, v329, v335, v334)
																	} else {
																	}
																	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	v338 = v337
																} else {
																	v338 = int32(0)
																}
																v340 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																v342 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
																v344 = v329
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																v352 = v344
																v360 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
															}
															v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
															return l0
														}
													}
												}
											}
										} else {
											v155 = v143 - v145
											if base.Ui32(v155) < base.Ui32(v135) {
												v158 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v155)), 0, 1))) = uint8(v158)
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v164 = v162 + v163
												v165 = v164 - v145
												v166 = v162 - v145
												if v166 == int32(0) {
												} else {
													if base.Ui32(v166) < base.Ui32(int32(16)) {
														v208 = v165
														v209 = v164
														v213 = v166
														v219 = v213 & int32(3)
														if v219 != 0 {
															v222 = v208
															v223 = v209
															v225 = v219
															for {
																v230 = int32(1)
																v231 = v222 - v230
																v233 = v223 - v230
																v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																v237 = v225 - v230
																if v237 != 0 {
																	v222 = v231
																	v223 = v233
																	v225 = v237
																	continue
																} else {
																	break
																}
																break
															}
															v238 = v231
															v239 = v233
															v243 = v213 & int32(-4)
														} else {
															v238 = v208
															v239 = v209
															v243 = v213
														}
														if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v248 = int32(4)
															v255 = v238 - v248
															v256 = v239 - v248
															v257 = v243
															for {
																v260 = int32(3)
																v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																v266 = int32(2)
																v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																v272 = int32(1)
																v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																v280 = int32(4)
																v285 = v257 - v280
																if v285 != 0 {
																	v255 = v255 - v280
																	v256 = v256 - v280
																	v257 = v285
																	continue
																} else {
																	break
																}
																break
															}
														}
													} else {
														if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
															v208 = v165
															v209 = v164
															v213 = v166
															v219 = v213 & int32(3)
															if v219 != 0 {
																v222 = v208
																v223 = v209
																v225 = v219
																for {
																	v230 = int32(1)
																	v231 = v222 - v230
																	v233 = v223 - v230
																	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																	v237 = v225 - v230
																	if v237 != 0 {
																		v222 = v231
																		v223 = v233
																		v225 = v237
																		continue
																	} else {
																		break
																	}
																	break
																}
																v238 = v231
																v239 = v233
																v243 = v213 & int32(-4)
															} else {
																v238 = v208
																v239 = v209
																v243 = v213
															}
															if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
															} else {
																v248 = int32(4)
																v255 = v238 - v248
																v256 = v239 - v248
																v257 = v243
																for {
																	v260 = int32(3)
																	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																	v266 = int32(2)
																	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																	v272 = int32(1)
																	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																	v280 = int32(4)
																	v285 = v257 - v280
																	if v285 != 0 {
																		v255 = v255 - v280
																		v256 = v256 - v280
																		v257 = v285
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v179 = int32(16)
															v186 = v166 & int32(-16)
															v192 = v164 - v179
															v193 = v165 - v179
															v196 = v186
															for {
																v197 = int32(0)
																v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
																v201 = int32(16)
																v206 = v196 - v201
																if v206 != 0 {
																	v192 = v192 - v201
																	v193 = v193 - v201
																	v196 = v206
																	continue
																} else {
																	break
																}
																break
															}
															if v166 == v186 {
															} else {
																v208 = v165 - v186
																v209 = v164 - v186
																v213 = v166 & int32(15)
																v219 = v213 & int32(3)
																if v219 != 0 {
																	v222 = v208
																	v223 = v209
																	v225 = v219
																	for {
																		v230 = int32(1)
																		v231 = v222 - v230
																		v233 = v223 - v230
																		v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																		v237 = v225 - v230
																		if v237 != 0 {
																			v222 = v231
																			v223 = v233
																			v225 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v238 = v231
																	v239 = v233
																	v243 = v213 & int32(-4)
																} else {
																	v238 = v208
																	v239 = v209
																	v243 = v213
																}
																if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																} else {
																	v248 = int32(4)
																	v255 = v238 - v248
																	v256 = v239 - v248
																	v257 = v243
																	for {
																		v260 = int32(3)
																		v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																		v266 = int32(2)
																		v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																		v272 = int32(1)
																		v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																		v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																		v280 = int32(4)
																		v285 = v257 - v280
																		if v285 != 0 {
																			v255 = v255 - v280
																			v256 = v256 - v280
																			v257 = v285
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															}
														}
													}
												}
												v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
												v302 = l2 + int32(1)
												v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												if base.Ui32(v302) <= base.Ui32(v303) {
													v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
													v352 = v305
													v360 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
													v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
													return l0
												} else {
													v309 = v302&int32(-8) + int32(8)
													if base.Ui32(v309) <= base.Ui32(v302) {
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
														return l0
													} else {
														v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
														v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
														if v313 == int32(1) {
															v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
															v318 = int32(16)
															v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
															mBase = m.M
															v323 = m.ExcPending
															if v323 != 0 {
																return int32(0)
															} else {
																if v322 != 0 {
																	v344 = v322
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																	v352 = v344
																	v360 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																} else {
																}
																v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
																return l0
															}
														} else {
															v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
															v325 = int32(16)
															v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
															mBase = m.M
															v330 = m.ExcPending
															if v330 != 0 {
																return int32(0)
															} else {
																if v329 == int32(0) {
																} else {
																	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	if v334 != 0 {
																		if v334 != 0 {
																			v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																			base.MemoryCopy(m, v329, v335, v334)
																		} else {
																		}
																		v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		v338 = v337
																	} else {
																		v338 = int32(0)
																	}
																	v340 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																	v342 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
																	v344 = v329
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																	v352 = v344
																	v360 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																}
																v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
																return l0
															}
														}
													}
												}
											} else {
												v160 = F__ZN13Binary_string18realloc_with_extraEm(m, v128, v155)
												mBase = m.M
												v161 = m.ExcPending
												if v161 != 0 {
													return int32(0)
												} else {
													if v160 != 0 {
													} else {
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v164 = v162 + v163
														v165 = v164 - v145
														v166 = v162 - v145
														if v166 == int32(0) {
														} else {
															if base.Ui32(v166) < base.Ui32(int32(16)) {
																v208 = v165
																v209 = v164
																v213 = v166
																v219 = v213 & int32(3)
																if v219 != 0 {
																	v222 = v208
																	v223 = v209
																	v225 = v219
																	for {
																		v230 = int32(1)
																		v231 = v222 - v230
																		v233 = v223 - v230
																		v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																		v237 = v225 - v230
																		if v237 != 0 {
																			v222 = v231
																			v223 = v233
																			v225 = v237
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v238 = v231
																	v239 = v233
																	v243 = v213 & int32(-4)
																} else {
																	v238 = v208
																	v239 = v209
																	v243 = v213
																}
																if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																} else {
																	v248 = int32(4)
																	v255 = v238 - v248
																	v256 = v239 - v248
																	v257 = v243
																	for {
																		v260 = int32(3)
																		v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																		v266 = int32(2)
																		v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																		v272 = int32(1)
																		v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																		v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																		v280 = int32(4)
																		v285 = v257 - v280
																		if v285 != 0 {
																			v255 = v255 - v280
																			v256 = v256 - v280
																			v257 = v285
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															} else {
																if base.Ui32(int32(-16)) < base.Ui32(v165-v164) {
																	v208 = v165
																	v209 = v164
																	v213 = v166
																	v219 = v213 & int32(3)
																	if v219 != 0 {
																		v222 = v208
																		v223 = v209
																		v225 = v219
																		for {
																			v230 = int32(1)
																			v231 = v222 - v230
																			v233 = v223 - v230
																			v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																			v237 = v225 - v230
																			if v237 != 0 {
																				v222 = v231
																				v223 = v233
																				v225 = v237
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v238 = v231
																		v239 = v233
																		v243 = v213 & int32(-4)
																	} else {
																		v238 = v208
																		v239 = v209
																		v243 = v213
																	}
																	if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																	} else {
																		v248 = int32(4)
																		v255 = v238 - v248
																		v256 = v239 - v248
																		v257 = v243
																		for {
																			v260 = int32(3)
																			v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																			v266 = int32(2)
																			v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																			v272 = int32(1)
																			v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																			v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																			v280 = int32(4)
																			v285 = v257 - v280
																			if v285 != 0 {
																				v255 = v255 - v280
																				v256 = v256 - v280
																				v257 = v285
																				continue
																			} else {
																				break
																			}
																			break
																		}
																	}
																} else {
																	v179 = int32(16)
																	v186 = v166 & int32(-16)
																	v192 = v164 - v179
																	v193 = v165 - v179
																	v196 = v186
																	for {
																		v197 = int32(0)
																		v198, v198__h = base.Simd_p_fx119(m, v192, v197, v193)
																		v201 = int32(16)
																		v206 = v196 - v201
																		if v206 != 0 {
																			v192 = v192 - v201
																			v193 = v193 - v201
																			v196 = v206
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	if v166 == v186 {
																	} else {
																		v208 = v165 - v186
																		v209 = v164 - v186
																		v213 = v166 & int32(15)
																		v219 = v213 & int32(3)
																		if v219 != 0 {
																			v222 = v208
																			v223 = v209
																			v225 = v219
																			for {
																				v230 = int32(1)
																				v231 = v222 - v230
																				v233 = v223 - v230
																				v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v234)
																				v237 = v225 - v230
																				if v237 != 0 {
																					v222 = v231
																					v223 = v233
																					v225 = v237
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v238 = v231
																			v239 = v233
																			v243 = v213 & int32(-4)
																		} else {
																			v238 = v208
																			v239 = v209
																			v243 = v213
																		}
																		if base.Ui32(v213-int32(1)) < base.Ui32(int32(3)) {
																		} else {
																			v248 = int32(4)
																			v255 = v238 - v248
																			v256 = v239 - v248
																			v257 = v243
																			for {
																				v260 = int32(3)
																				v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v260)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v260)), 0, 1))) = uint8(v264)
																				v266 = int32(2)
																				v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v266)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v266)), 0, 1))) = uint8(v270)
																				v272 = int32(1)
																				v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v272)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v272)), 0, 1))) = uint8(v276)
																				v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v278)
																				v280 = int32(4)
																				v285 = v257 - v280
																				if v285 != 0 {
																					v255 = v255 - v280
																					v256 = v256 - v280
																					v257 = v285
																					continue
																				} else {
																					break
																				}
																				break
																			}
																		}
																	}
																}
															}
														}
														v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v296 - v145
													}
													v302 = l2 + int32(1)
													v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													if base.Ui32(v302) <= base.Ui32(v303) {
														v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
														v352 = v305
														v360 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
														v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
														return l0
													} else {
														v309 = v302&int32(-8) + int32(8)
														if base.Ui32(v309) <= base.Ui32(v302) {
															v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
															return l0
														} else {
															v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
															v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
															if v313 == int32(1) {
																v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
																v318 = int32(16)
																v322 = F_my_realloc(m, v316, v309, v317<<(uint(v318)%32)|v318)
																mBase = m.M
																v323 = m.ExcPending
																if v323 != 0 {
																	return int32(0)
																} else {
																	if v322 != 0 {
																		v344 = v322
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																		v352 = v344
																		v360 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																	} else {
																	}
																	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
																	return l0
																}
															} else {
																v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
																v325 = int32(16)
																v329 = F_my_malloc(m, v309, v324<<(uint(v325)%32)|v325)
																mBase = m.M
																v330 = m.ExcPending
																if v330 != 0 {
																	return int32(0)
																} else {
																	if v329 == int32(0) {
																	} else {
																		v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		if v334 != 0 {
																			if v334 != 0 {
																				v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				base.MemoryCopy(m, v329, v335, v334)
																			} else {
																			}
																			v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			v338 = v337
																		} else {
																			v338 = int32(0)
																		}
																		v340 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v329)), 0, 1))) = uint8(v340)
																		v342 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v342)
																		v344 = v329
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v309
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v344
																		v352 = v344
																		v360 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v352)), 0, 1))) = uint8(v360)
																	}
																	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v369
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
			} else {
				v30 = l2 + int32(1)
				if base.Ui32(v30) <= base.Ui32(v21) {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v56 = v32
					v62 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+l2)), 0, 1))) = uint8(v62)
					return l1
				} else {
					v36 = v30&int32(-8) + int32(8)
					if base.Ui32(v36) <= base.Ui32(v30) {
						return l1
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
						v43 = int32(16)
						v47 = F_my_realloc(m, v41, v36, v42<<(uint(v43)%32)|v43)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v47 == int32(0) {
								return l1
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v36
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v47
								v56 = v47
								v62 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+l2)), 0, 1))) = uint8(v62)
								return l1
							}
						}
					}
				}
			}
		}
	}
}
