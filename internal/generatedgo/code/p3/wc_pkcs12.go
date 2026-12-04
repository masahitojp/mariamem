package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_PKCS12_create_cert_bag(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int64
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int64
	_ = v171
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v526 int32
	_ = v526
	v4 = l3
	if l0 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4 + int32(55)
		return int32(-202)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if base.Ui32(v4+int32(55)) <= base.Ui32(v17) {
			v21 = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v21)
			v23 = int32(11)
			v25 = l0 + int32(7)
			if v25 == int32(0) {
				v82 = int32(1)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v23)
				v82 = int32(1)
			}
			v83 = l0 + v82
			v86 = int32(15988518)
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15988518, 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(14))), 0, 4))) = v87
			v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988518, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(7))), 0, 8))) = v91
			v95 = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(30))), 0, 1))) = uint8(v95)
			v99 = int32(160)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(18))), 0, 1))) = uint8(v99)
			v101 = int32(10)
			v103 = v83 + int32(31)
			if v103 == int32(0) {
				v160 = int32(1)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v101)
				v160 = int32(1)
			}
			v161 = v82 + v160
			v162 = l0 + v161
			v165 = int32(15988529)
			v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15988529, 8, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(39))), 0, 2))) = uint16(v167)
			v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15988529, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(31))), 0, 8))) = v171
			v175 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(47))), 0, 1))) = uint8(v175)
			v179 = int32(160)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(41))), 0, 1))) = uint8(v179)
			v182 = v161 + int32(48)
			v183 = l0 + v182
			if base.Ui32(v4) <= base.Ui32(int32(127)) {
				if v183 == int32(0) {
					v232 = int32(1)
					v240 = v232
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))) = uint8(v4)
					v240 = int32(1)
				}
			} else {
				if base.Ui32(int32(16777215)) < base.Ui32(v4) {
					v204 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v4) {
						v204 = int32(3)
					} else {
						if base.Ui32(v4) < base.Ui32(int32(256)) {
							v203 = int32(1)
						} else {
							v203 = int32(2)
						}
						v204 = v203
					}
				}
				if v183 == int32(0) {
					v240 = v204 + int32(1)
				} else {
					v208 = v204 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))) = uint8(v208)
					v213 = int32(1)
					v214 = v204
					for {
						v216 = int32(255)
						v222 = int32(base.Ui32(v4) >> (uint(v214&v216<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v213)), 0, 1))) = uint8(v222)
						v224 = int32(1)
						v225 = v213 + v224
						v227 = v214 - v224
						if v227&v216 != 0 {
							v213 = v225
							v214 = v227
							continue
						} else {
							break
						}
						break
					}
					v232 = v225
					v240 = v232
				}
			}
			v241 = v240 + v182
			if v4 != 0 {
				base.MemoryCopy(m, l0+v241, l2, v4)
			} else {
			}
			v246 = v4 + v240 + int32(1)
			v250 = v4 + v241 - v246 - int32(5)
			v251 = l0 + v250
			if base.Ui32(v246) <= base.Ui32(int32(127)) {
				if v251 == int32(0) {
					v300 = int32(1)
					v308 = v300
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))) = uint8(v246)
					v308 = int32(1)
				}
			} else {
				if base.Ui32(int32(16777215)) < base.Ui32(v246) {
					v272 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v246) {
						v272 = int32(3)
					} else {
						if base.Ui32(v246) < base.Ui32(int32(256)) {
							v271 = int32(1)
						} else {
							v271 = int32(2)
						}
						v272 = v271
					}
				}
				if v251 == int32(0) {
					v308 = v272 + int32(1)
				} else {
					v276 = v272 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))) = uint8(v276)
					v281 = int32(1)
					v282 = v272
					for {
						v284 = int32(255)
						v290 = int32(base.Ui32(v246) >> (uint(v282&v284<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v281)), 0, 1))) = uint8(v290)
						v292 = int32(1)
						v293 = v281 + v292
						v295 = v282 - v292
						if v295&v284 != 0 {
							v281 = v293
							v282 = v295
							continue
						} else {
							break
						}
						break
					}
					v300 = v293
					v308 = v300
				}
			}
			if v246 != 0 {
				base.MemoryCopy(m, v308+v251, v251+int32(5), v246)
			} else {
			}
			v313 = v246 + v308
			v316 = v160 + v313 + int32(12)
			v319 = v313 + v250 - v316 + l0
			v321 = v319 - int32(6)
			v322 = int32(0)
			if v321 == v322 {
				v327 = int32(1)
				if base.Ui32(v316) < base.Ui32(int32(128)) {
					v379 = v327
				} else {
					v338 = v327
					v339 = v322
					if base.Ui32(int32(16777215)) < base.Ui32(v316) {
						v351 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v316) {
							v351 = int32(3)
						} else {
							if base.Ui32(v316) < base.Ui32(int32(256)) {
								v350 = int32(1)
							} else {
								v350 = int32(2)
							}
							v351 = v350
						}
					}
					if v321 != 0 {
						v353 = v351 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v353)
						v357 = v338
						v358 = v351
						for {
							v361 = int32(255)
							v367 = int32(base.Ui32(v316) >> (uint(v358&v361<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v339)), 0, 1))) = uint8(v367)
							v369 = int32(1)
							v370 = v357 + v369
							v372 = v358 - v369
							if v372&v361 != 0 {
								v357 = v370
								v358 = v372
								continue
							} else {
								break
							}
							break
						}
						v379 = v370
					} else {
						v379 = v351 + int32(1)
					}
				}
			} else {
				v330 = int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))) = uint8(v330)
				v332 = int32(1)
				v334 = v321 + v332
				if base.Ui32(int32(127)) < base.Ui32(v316) {
					v338 = v332
					v339 = v334
					if base.Ui32(int32(16777215)) < base.Ui32(v316) {
						v351 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v316) {
							v351 = int32(3)
						} else {
							if base.Ui32(v316) < base.Ui32(int32(256)) {
								v350 = int32(1)
							} else {
								v350 = int32(2)
							}
							v351 = v350
						}
					}
					if v321 != 0 {
						v353 = v351 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v353)
						v357 = v338
						v358 = v351
						for {
							v361 = int32(255)
							v367 = int32(base.Ui32(v316) >> (uint(v358&v361<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v339)), 0, 1))) = uint8(v367)
							v369 = int32(1)
							v370 = v357 + v369
							v372 = v358 - v369
							if v372&v361 != 0 {
								v357 = v370
								v358 = v372
								continue
							} else {
								break
							}
							break
						}
						v379 = v370
					} else {
						v379 = v351 + int32(1)
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))) = uint8(v316)
					v379 = v332
				}
			}
			v383 = v379 + int32(1)
			if v316 != 0 {
				base.MemoryCopy(m, v383+v321, v319, v316)
			} else {
			}
			v386 = v383 + v316
			v388 = v319 - int32(11)
			if base.Ui32(v386) <= base.Ui32(int32(127)) {
				if v388 == int32(0) {
					v437 = int32(1)
					v445 = v437
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))) = uint8(v386)
					v445 = int32(1)
				}
			} else {
				if base.Ui32(int32(16777215)) < base.Ui32(v386) {
					v409 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v386) {
						v409 = int32(3)
					} else {
						if base.Ui32(v386) < base.Ui32(int32(256)) {
							v408 = int32(1)
						} else {
							v408 = int32(2)
						}
						v409 = v408
					}
				}
				if v388 == int32(0) {
					v445 = v409 + int32(1)
				} else {
					v413 = v409 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))) = uint8(v413)
					v418 = int32(1)
					v419 = v409
					for {
						v421 = int32(255)
						v427 = int32(base.Ui32(v386) >> (uint(v419&v421<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+v418)), 0, 1))) = uint8(v427)
						v429 = int32(1)
						v430 = v418 + v429
						v432 = v419 - v429
						if v432&v421 != 0 {
							v418 = v430
							v419 = v432
							continue
						} else {
							break
						}
						break
					}
					v437 = v430
					v445 = v437
				}
			}
			if v386 != 0 {
				base.MemoryCopy(m, v445+v388, v321, v386)
			} else {
			}
			v451 = v386 + v82 + v445 + int32(13)
			v452 = int32(0)
			if l0 == v452 {
				v457 = int32(1)
				if base.Ui32(v451) < base.Ui32(int32(128)) {
					v509 = v457
				} else {
					v468 = v457
					v469 = v452
					if base.Ui32(int32(16777215)) < base.Ui32(v451) {
						v481 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v451) {
							v481 = int32(3)
						} else {
							if base.Ui32(v451) < base.Ui32(int32(256)) {
								v480 = int32(1)
							} else {
								v480 = int32(2)
							}
							v481 = v480
						}
					}
					if l0 != 0 {
						v483 = v481 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 1))) = uint8(v483)
						v487 = v468
						v488 = v481
						for {
							v491 = int32(255)
							v497 = int32(base.Ui32(v451) >> (uint(v488&v491<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+v469)), 0, 1))) = uint8(v497)
							v499 = int32(1)
							v500 = v487 + v499
							v502 = v488 - v499
							if v502&v491 != 0 {
								v487 = v500
								v488 = v502
								continue
							} else {
								break
							}
							break
						}
						v509 = v500
					} else {
						v509 = v481 + int32(1)
					}
				}
			} else {
				v460 = int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v460)
				v462 = int32(1)
				v464 = l0 + v462
				if base.Ui32(int32(127)) < base.Ui32(v451) {
					v468 = v462
					v469 = v464
					if base.Ui32(int32(16777215)) < base.Ui32(v451) {
						v481 = int32(4)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v451) {
							v481 = int32(3)
						} else {
							if base.Ui32(v451) < base.Ui32(int32(256)) {
								v480 = int32(1)
							} else {
								v480 = int32(2)
							}
							v481 = v480
						}
					}
					if l0 != 0 {
						v483 = v481 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 1))) = uint8(v483)
						v487 = v468
						v488 = v481
						for {
							v491 = int32(255)
							v497 = int32(base.Ui32(v451) >> (uint(v488&v491<<(uint(int32(3))%32)-int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+v469)), 0, 1))) = uint8(v497)
							v499 = int32(1)
							v500 = v487 + v499
							v502 = v488 - v499
							if v502&v491 != 0 {
								v487 = v500
								v488 = v502
								continue
							} else {
								break
							}
							break
						}
						v509 = v500
					} else {
						v509 = v481 + int32(1)
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))) = uint8(v451)
					v509 = v462
				}
			}
			v513 = v509 + int32(1)
			if v451 != 0 {
				base.MemoryCopy(m, l0+v513, l0+int32(6), v451)
			} else {
			}
			v526 = v513 + v451
		} else {
			v526 = int32(-132)
		}
		return v526
	}
}
func F_wc_PKCS12_create_mac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v64 int32
	_ = v64
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	v7 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(880)
	m.G0 = v18
	v20 = int32(-173)
	if l1 == v7 {
		v378 = v20
		m.G0 = v18 + int32(880)
		return v378
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v23 == int32(0) {
			v378 = v20
			m.G0 = v18 + int32(880)
			return v378
		} else {
			if base.Ui32(l4<<(uint(int32(1))%32)-int32(255)) < base.Ui32(int32(-257)) {
				v378 = int32(-175)
				m.G0 = v18 + int32(880)
				return v378
			} else {
				v33 = int32(0)
				if l4 == v33 {
					v130 = v33
				} else {
					if base.Ui32(int32(16)) <= base.Ui32(l4) {
						v39 = l4 & int32(-16)
						v41 = v39 << (uint(int32(1)) % 32)
						v52 = v18 - int32(-64)
						v53 = l3
						v56 = v39
						for {
							v60 = int32(0)
							v64 = int32(16)
							base.Simd_p_fx525(m, v53, v52, 0x0, 0x0, 0x0, 0x0)
							v75 = v56 - v64
							if v75 != 0 {
								v52 = v52 + int32(32)
								v53 = v53 + v64
								v56 = v75
								continue
							} else {
								break
							}
							break
						}
						if l4 == v39 {
							v130 = v41
						} else {
							v83 = v41
							v87 = v39
							v100 = v83
							v102 = l3 + v87
							v103 = l4 - v87
							for {
								v111 = v18 - int32(-64) + v100
								v112 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v112)
								v114 = int32(1)
								v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v114)), 0, 1))) = uint8(v116)
								v121 = v100 + int32(2)
								v123 = v103 - v114
								if v123 != 0 {
									v100 = v121
									v102 = v102 + v114
									v103 = v123
									continue
								} else {
									break
								}
								break
							}
							v130 = v121
						}
					} else {
						v83 = v33
						v87 = v7
						v100 = v83
						v102 = l3 + v87
						v103 = l4 - v87
						for {
							v111 = v18 - int32(-64) + v100
							v112 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v112)
							v114 = int32(1)
							v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v114)), 0, 1))) = uint8(v116)
							v121 = v100 + int32(2)
							v123 = v103 - v114
							if v123 != 0 {
								v100 = v121
								v102 = v102 + v114
								v103 = v123
								continue
							} else {
								break
							}
							break
						}
						v130 = v121
					}
				}
				v142 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18-int32(-64)+v130)), 0, 2))) = uint16(v142)
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
				switch v144 - int32(2092137208) {
				case 0:
					v158 = int32(7)
				case 1:
					v158 = int32(8)
				case 2, 4, 5:
					v158 = int32(0)
				case 3:
					v158 = int32(6)
				case 6:
					v158 = int32(5)
				default:
					if v144 == int32(55217117) {
						v158 = int32(3)
					} else {
						if v144 != int32(2097410353) {
							v158 = int32(0)
						} else {
							v158 = int32(4)
						}
					}
				}
				if v158 == int32(0) {
					v161 = base.AtomicFence(m)
					base.MemoryFill(m, v18-int32(-64), int32(0), int32(256))
					v370 = base.AtomicFence(m)
					v378 = int32(-173)
					m.G0 = v18 + int32(880)
					return v378
				} else {
					v170 = v158 - int32(1)
					if base.Ui32(v170) <= base.Ui32(int32(19)) {
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170<<(uint(int32(2))%32)+int32(15990304))), 0, 4)))
						v178 = v177
					} else {
						v178 = int32(-173)
					}
					if base.Ui32(int32(65)) <= base.Ui32(v178) {
						v181 = base.AtomicFence(m)
						base.MemoryFill(m, v18-int32(-64), int32(0), int32(256))
						v370 = base.AtomicFence(m)
						v378 = int32(-173)
						m.G0 = v18 + int32(880)
						return v378
					} else {
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
						v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v196 = F_wc_PKCS12_PBKDF_ex(m, v18, v18-int32(-64), v130+int32(2), v191, v192, v193, v178, v158, int32(3), v195)
						mBase = m.M
						v199 = m.ExcPending
						if v199 != 0 {
							return int32(0)
						} else {
							v200 = base.AtomicFence(m)
							v203 = int32(0)
							base.MemoryFill(m, v18-int32(-64), v203, int32(256))
							v206 = base.AtomicFence(m)
							if v196 < v203 {
								v378 = v196
							} else {
								v210 = v18 + int32(328)
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v210 == int32(0) {
									v221 = int32(-173)
								} else {
									v216 = int32(0)
									base.MemoryFill(m, v210, v216, int32(552))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 544, 4))) = v211
									v221 = v216
								}
								if v221 != 0 {
									v378 = v221
								} else {
									v225 = F_wc_HmacSetKey_ex(m, v18+int32(328), v158, v18, v178, int32(1))
									mBase = m.M
									if v225 != 0 {
										v353 = v225
									} else {
										v227 = v18 + int32(328)
										v229 = int32(-173)
										if v227 == int32(0) {
											v259 = v229
											v261 = v259
										} else {
											if l2 != 0 {
												v233 = l1
											} else {
												v233 = int32(1)
											}
											if v233 == int32(0) {
												v259 = v229
												v261 = v259
											} else {
												v236 = int32(0)
												if l2 == v236 {
													v259 = v236
													v261 = v259
												} else {
													v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 549, 1))))
													if v239 == int32(0) {
														v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 548, 1))))
														v245 = F_HmacKeyHashUpdate(m, v242, v227, v18+int32(552))
														mBase = m.M
														if v245 != 0 {
															v259 = v245
															v261 = v259
														} else {
															v246 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 549, 1))) = uint8(v246)
															v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 548, 1))))
															switch v250 - int32(3) {
															case 0:
																v253 = F_wc_Md5Update(m, v227, l1, l2)
																mBase = m.M
																v261 = v253
															case 1:
																v254 = F_wc_ShaUpdate(m, v227, l1, l2)
																mBase = m.M
																v261 = v254
															case 2:
																v255 = F_wc_Sha256Update(m, v227, l1, l2)
																mBase = m.M
																v261 = v255
															case 3:
																v256 = F_wc_Sha256Update(m, v227, l1, l2)
																mBase = m.M
																v261 = v256
															case 4:
																v257 = F_wc_Sha512Update(m, v227, l1, l2)
																mBase = m.M
																v261 = v257
															case 5:
																v258 = F_wc_Sha512Update(m, v227, l1, l2)
																mBase = m.M
																v259 = v258
																v261 = v259
															default:
																v259 = int32(0)
																v261 = v259
															}
														}
													} else {
														v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 548, 1))))
														switch v250 - int32(3) {
														case 0:
															v253 = F_wc_Md5Update(m, v227, l1, l2)
															mBase = m.M
															v261 = v253
														case 1:
															v254 = F_wc_ShaUpdate(m, v227, l1, l2)
															mBase = m.M
															v261 = v254
														case 2:
															v255 = F_wc_Sha256Update(m, v227, l1, l2)
															mBase = m.M
															v261 = v255
														case 3:
															v256 = F_wc_Sha256Update(m, v227, l1, l2)
															mBase = m.M
															v261 = v256
														case 4:
															v257 = F_wc_Sha512Update(m, v227, l1, l2)
															mBase = m.M
															v261 = v257
														case 5:
															v258 = F_wc_Sha512Update(m, v227, l1, l2)
															mBase = m.M
															v259 = v258
															v261 = v259
														default:
															v259 = int32(0)
															v261 = v259
														}
													}
												}
											}
										}
										if v261 != 0 {
											v353 = v261
										} else {
											v263 = v18 + int32(328)
											v266 = int32(-173)
											if v263 == int32(0) {
												v351 = v266
											} else {
												if l5 == int32(0) {
													v351 = v266
												} else {
													v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))))
													if v271 == int32(0) {
														v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 548, 1))))
														v277 = F_HmacKeyHashUpdate(m, v274, v263, v18+int32(552))
														mBase = m.M
														if v277 != 0 {
															v351 = v277
														} else {
															v278 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v278)
															v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 548, 1))))
															switch v282 - int32(3) {
															case 0:
																v286 = v18 + int32(808)
																v287 = F_wc_Md5Final(m, v263, v286)
																mBase = m.M
																if v287 != 0 {
																	v351 = v287
																} else {
																	v291 = F_wc_Md5Update(m, v263, v18+int32(680), int32(64))
																	mBase = m.M
																	if v291 != 0 {
																		v351 = v291
																	} else {
																		v293 = F_wc_Md5Update(m, v263, v286, int32(16))
																		mBase = m.M
																		if v293 != 0 {
																			v351 = v293
																		} else {
																			v294 = F_wc_Md5Final(m, v263, l5)
																			mBase = m.M
																			v347 = v294
																			if v347 != 0 {
																				v351 = v347
																			} else {
																				v348 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																				v351 = v348
																			}
																		}
																	}
																}
															case 1:
																v296 = v18 + int32(808)
																v297 = F_wc_ShaFinal(m, v263, v296)
																mBase = m.M
																if v297 != 0 {
																	v351 = v297
																} else {
																	v301 = F_wc_ShaUpdate(m, v263, v18+int32(680), int32(64))
																	mBase = m.M
																	if v301 != 0 {
																		v351 = v301
																	} else {
																		v303 = F_wc_ShaUpdate(m, v263, v296, int32(20))
																		mBase = m.M
																		if v303 != 0 {
																			v351 = v303
																		} else {
																			v304 = F_wc_ShaFinal(m, v263, l5)
																			mBase = m.M
																			v347 = v304
																			if v347 != 0 {
																				v351 = v347
																			} else {
																				v348 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																				v351 = v348
																			}
																		}
																	}
																}
															case 2:
																v306 = v18 + int32(808)
																v307 = F_wc_Sha224Final(m, v263, v306)
																mBase = m.M
																if v307 != 0 {
																	v351 = v307
																} else {
																	v311 = F_wc_Sha256Update(m, v263, v18+int32(680), int32(64))
																	mBase = m.M
																	if v311 != 0 {
																		v351 = v311
																	} else {
																		v313 = F_wc_Sha256Update(m, v263, v306, int32(28))
																		mBase = m.M
																		if v313 != 0 {
																			v351 = v313
																		} else {
																			v314 = F_wc_Sha224Final(m, v263, l5)
																			mBase = m.M
																			v347 = v314
																			if v347 != 0 {
																				v351 = v347
																			} else {
																				v348 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																				v351 = v348
																			}
																		}
																	}
																}
															case 3:
																v316 = v18 + int32(808)
																v317 = F_wc_Sha256Final(m, v263, v316)
																mBase = m.M
																if v317 != 0 {
																	v351 = v317
																} else {
																	v321 = F_wc_Sha256Update(m, v263, v18+int32(680), int32(64))
																	mBase = m.M
																	if v321 != 0 {
																		v351 = v321
																	} else {
																		v323 = F_wc_Sha256Update(m, v263, v316, int32(32))
																		mBase = m.M
																		if v323 != 0 {
																			v351 = v323
																		} else {
																			v324 = F_wc_Sha256Final(m, v263, l5)
																			mBase = m.M
																			v347 = v324
																			if v347 != 0 {
																				v351 = v347
																			} else {
																				v348 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																				v351 = v348
																			}
																		}
																	}
																}
															case 4:
																v326 = v18 + int32(808)
																v327 = F_wc_Sha384Final(m, v263, v326)
																mBase = m.M
																if v327 != 0 {
																	v351 = v327
																} else {
																	v331 = F_wc_Sha512Update(m, v263, v18+int32(680), int32(128))
																	mBase = m.M
																	if v331 != 0 {
																		v351 = v331
																	} else {
																		v333 = F_wc_Sha512Update(m, v263, v326, int32(48))
																		mBase = m.M
																		if v333 != 0 {
																			v351 = v333
																		} else {
																			v334 = F_wc_Sha384Final(m, v263, l5)
																			mBase = m.M
																			v347 = v334
																			if v347 != 0 {
																				v351 = v347
																			} else {
																				v348 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																				v351 = v348
																			}
																		}
																	}
																}
															case 5:
																v336 = v18 + int32(808)
																v337 = F_wc_Sha512Final(m, v263, v336)
																mBase = m.M
																if v337 != 0 {
																	v351 = v337
																} else {
																	v341 = F_wc_Sha512Update(m, v263, v18+int32(680), int32(128))
																	mBase = m.M
																	if v341 != 0 {
																		v351 = v341
																	} else {
																		v343 = F_wc_Sha512Update(m, v263, v336, int32(64))
																		mBase = m.M
																		if v343 != 0 {
																			v351 = v343
																		} else {
																			v344 = F_wc_Sha512Final(m, v263, l5)
																			mBase = m.M
																			v347 = v344
																			if v347 != 0 {
																				v351 = v347
																			} else {
																				v348 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																				v351 = v348
																			}
																		}
																	}
																}
															default:
																v351 = int32(-173)
															}
														}
													} else {
														v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 548, 1))))
														switch v282 - int32(3) {
														case 0:
															v286 = v18 + int32(808)
															v287 = F_wc_Md5Final(m, v263, v286)
															mBase = m.M
															if v287 != 0 {
																v351 = v287
															} else {
																v291 = F_wc_Md5Update(m, v263, v18+int32(680), int32(64))
																mBase = m.M
																if v291 != 0 {
																	v351 = v291
																} else {
																	v293 = F_wc_Md5Update(m, v263, v286, int32(16))
																	mBase = m.M
																	if v293 != 0 {
																		v351 = v293
																	} else {
																		v294 = F_wc_Md5Final(m, v263, l5)
																		mBase = m.M
																		v347 = v294
																		if v347 != 0 {
																			v351 = v347
																		} else {
																			v348 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																			v351 = v348
																		}
																	}
																}
															}
														case 1:
															v296 = v18 + int32(808)
															v297 = F_wc_ShaFinal(m, v263, v296)
															mBase = m.M
															if v297 != 0 {
																v351 = v297
															} else {
																v301 = F_wc_ShaUpdate(m, v263, v18+int32(680), int32(64))
																mBase = m.M
																if v301 != 0 {
																	v351 = v301
																} else {
																	v303 = F_wc_ShaUpdate(m, v263, v296, int32(20))
																	mBase = m.M
																	if v303 != 0 {
																		v351 = v303
																	} else {
																		v304 = F_wc_ShaFinal(m, v263, l5)
																		mBase = m.M
																		v347 = v304
																		if v347 != 0 {
																			v351 = v347
																		} else {
																			v348 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																			v351 = v348
																		}
																	}
																}
															}
														case 2:
															v306 = v18 + int32(808)
															v307 = F_wc_Sha224Final(m, v263, v306)
															mBase = m.M
															if v307 != 0 {
																v351 = v307
															} else {
																v311 = F_wc_Sha256Update(m, v263, v18+int32(680), int32(64))
																mBase = m.M
																if v311 != 0 {
																	v351 = v311
																} else {
																	v313 = F_wc_Sha256Update(m, v263, v306, int32(28))
																	mBase = m.M
																	if v313 != 0 {
																		v351 = v313
																	} else {
																		v314 = F_wc_Sha224Final(m, v263, l5)
																		mBase = m.M
																		v347 = v314
																		if v347 != 0 {
																			v351 = v347
																		} else {
																			v348 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																			v351 = v348
																		}
																	}
																}
															}
														case 3:
															v316 = v18 + int32(808)
															v317 = F_wc_Sha256Final(m, v263, v316)
															mBase = m.M
															if v317 != 0 {
																v351 = v317
															} else {
																v321 = F_wc_Sha256Update(m, v263, v18+int32(680), int32(64))
																mBase = m.M
																if v321 != 0 {
																	v351 = v321
																} else {
																	v323 = F_wc_Sha256Update(m, v263, v316, int32(32))
																	mBase = m.M
																	if v323 != 0 {
																		v351 = v323
																	} else {
																		v324 = F_wc_Sha256Final(m, v263, l5)
																		mBase = m.M
																		v347 = v324
																		if v347 != 0 {
																			v351 = v347
																		} else {
																			v348 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																			v351 = v348
																		}
																	}
																}
															}
														case 4:
															v326 = v18 + int32(808)
															v327 = F_wc_Sha384Final(m, v263, v326)
															mBase = m.M
															if v327 != 0 {
																v351 = v327
															} else {
																v331 = F_wc_Sha512Update(m, v263, v18+int32(680), int32(128))
																mBase = m.M
																if v331 != 0 {
																	v351 = v331
																} else {
																	v333 = F_wc_Sha512Update(m, v263, v326, int32(48))
																	mBase = m.M
																	if v333 != 0 {
																		v351 = v333
																	} else {
																		v334 = F_wc_Sha384Final(m, v263, l5)
																		mBase = m.M
																		v347 = v334
																		if v347 != 0 {
																			v351 = v347
																		} else {
																			v348 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																			v351 = v348
																		}
																	}
																}
															}
														case 5:
															v336 = v18 + int32(808)
															v337 = F_wc_Sha512Final(m, v263, v336)
															mBase = m.M
															if v337 != 0 {
																v351 = v337
															} else {
																v341 = F_wc_Sha512Update(m, v263, v18+int32(680), int32(128))
																mBase = m.M
																if v341 != 0 {
																	v351 = v341
																} else {
																	v343 = F_wc_Sha512Update(m, v263, v336, int32(64))
																	mBase = m.M
																	if v343 != 0 {
																		v351 = v343
																	} else {
																		v344 = F_wc_Sha512Final(m, v263, l5)
																		mBase = m.M
																		v347 = v344
																		if v347 != 0 {
																			v351 = v347
																		} else {
																			v348 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 549, 1))) = uint8(v348)
																			v351 = v348
																		}
																	}
																}
															}
														default:
															v351 = int32(-173)
														}
													}
												}
											}
											v353 = v351
										}
									}
									if v353 != 0 {
										v354 = v353
									} else {
										v354 = v178
									}
									v356 = v18 + int32(328)
									if v356 != 0 {
										v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 548, 1))))
										switch v357 - int32(5) {
										case 0:
											F_wc_Sha224Free(m, v356)
											mBase = m.M
										case 1:
											F_wc_Sha224Free(m, v356)
											mBase = m.M
										case 2:
											F_wc_Sha512Free(m, v356)
											mBase = m.M
										case 3:
											F_wc_Sha512Free(m, v356)
											mBase = m.M
										default:
										}
										v364 = base.AtomicFence(m)
										base.MemoryFill(m, v356, int32(0), int32(552))
										v368 = base.AtomicFence(m)
									} else {
									}
									v378 = v354
								}
							}
							m.G0 = v18 + int32(880)
							return v378
						}
					}
				}
			}
		}
	}
}
