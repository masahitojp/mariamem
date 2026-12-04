package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_remove_key_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v54 int64
	_ = v54
	var v62 int64
	_ = v62
	var v68 int64
	_ = v68
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v87 int64
	_ = v87
	var v98 int64
	_ = v98
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v203 int64
	_ = v203
	var v204 int64
	_ = v204
	var v213 int64
	_ = v213
	var v221 int64
	_ = v221
	var v227 int64
	_ = v227
	var v235 int64
	_ = v235
	var v236 int64
	_ = v236
	var v246 int64
	_ = v246
	var v257 int64
	_ = v257
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v294 int64
	_ = v294
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	var v308 int64
	_ = v308
	var v309 int64
	_ = v309
	var v310 int64
	_ = v310
	var v314 int64
	_ = v314
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int64
	_ = v333
	var v336 int64
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v562 int32
	_ = v562
	var v575 int32
	_ = v575
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 48, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = l3
	if l1&int32(2) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l0
		v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		v186 = m.T0[v185].(func(*base.Module, int32, int32, int32, int32) int32)(m, v20+int32(8), l1, l2, v20+int32(28))
		mBase = m.M
		v189 = m.ExcPending
		if v189 != 0 {
			return int32(0)
		} else {
			if v186 == int32(0) {
				v593 = int32(0)
			} else {
				if l2 == int32(0) {
				} else {
					if l6 == int32(0) {
					} else {
						v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
						v198 = v196 - l2
						switch l2 - int32(1) {
						case 0:
							v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
							v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
							v333 = base.I64_extend_i32_u(v329 * v330)
							v336 = v333
						case 1:
							v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
							v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1, 1))))
							v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
							v336 = base.I64_extend_i32_u(v320 * (v321 | v322<<(uint(int32(8))%32)))
						case 2:
							v308 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
							v309 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 2, 1))))
							v310 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1, 1))))
							v314 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
							v336 = v308 * (v309 | v310<<(uint(int64(8))%64) | v314<<(uint(int64(16))%64))
						case 3:
							v292 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
							v293 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 3, 1))))
							v294 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 2, 1))))
							v298 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1, 1))))
							v302 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
							v336 = v292 * (v293 | v294<<(uint(int64(8))%64) | v298<<(uint(int64(16))%64) | v302<<(uint(int64(24))%64))
						case 4:
							v271 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
							v272 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
							v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(1))), 0, 4)))
							v283 = int32(8)
							v336 = v271 * (v272<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v277^base.I32_rotr(v277, int32(16)))&int32(-16711936))>>(uint(v283)%32))^base.I32_rotr(v277, v283)))
						case 5:
							v235 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
							v236 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))))
							v246 = int64(8)
							v257 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(4))), 0, 2))))
							v336 = v235 * (v236<<(uint(int64(40))%64)&int64(280375465082880) | v236<<(uint(int64(24))%64)&int64(1095216660480) | (v236<<(uint(v246)%64)&int64(4278190080) | int64(base.Ui64(v236)>>(uint(v246)%64))&int64(16711680) | (v257<<(uint(v246)%64)&int64(65280) | int64(base.Ui64(v257<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
						case 6:
							v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
							v204 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))))
							v213 = int64(16)
							v221 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 2))))
							v227 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 6, 1))))
							v336 = v203 * (v204<<(uint(int64(48))%64)&int64(71776119061217280) | (v204<<(uint(int64(32))%64)&int64(280375465082880) | v204<<(uint(v213)%64)&int64(1095216660480)) | (v204&int64(4278190080) | v221<<(uint(v213)%64)&int64(16711680) | (v227 | v221&int64(65280))))
						default:
							v333 = int64(-1)
							v336 = v333
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v336
					}
				}
				v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
				if l5 == v338 {
					v562 = l5
				} else {
					v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
					if v340&int32(32) != 0 {
						v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
						if v343 != int32(255) {
							v346 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v338 + v346
							v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
							v357 = v346
							v358 = v350
						} else {
							v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 2, 1))))
							v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
							v357 = int32(3)
							v358 = v352 | v353<<(uint(int32(8))%32)
						}
						v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
						if v359 != int32(255) {
							v369 = v359
							v370 = int32(1)
						} else {
							v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
							v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
							v369 = v363 | v364<<(uint(int32(8))%32)
							v370 = int32(3)
						}
						if base.Ui32(v358) <= base.Ui32(v369) {
							v562 = v338
						} else {
							v373 = v358 - v369
							v374 = v373 + v370
							v375 = v338 + v357 - v374
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v375
							if base.Ui32(v369) <= base.Ui32(int32(254)) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v369)
							} else {
								v380 = int32(255)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v380)
								v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 2, 1))) = uint8(v369)
								v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
								v386 = int32(base.Ui32(v369) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v386)
							}
							if v373 != 0 {
								v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
								base.MemoryCopy(m, v388+v370, v369+l4, v373)
							} else {
							}
							v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
							v548 = v392
							v552 = v374
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 48, 4))) = v552
							v562 = v548
						}
					} else {
						v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
						v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 14, 2))))
						if v394&int32(2) == int32(0) {
							v562 = v338
						} else {
							v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
							v400 = base.I32_extend8_s(v399)
							if int32(0) <= v400 {
								v562 = v338
							} else {
								v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 16, 2))))
								if base.Ui32(int32(127)) <= base.Ui32(v403) {
									v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
									v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
									v412 = v406 | v407<<(uint(int32(8))%32)&int32(32512)
									if v412 == int32(0) {
										v562 = v338
									} else {
										v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
										v430 = v415 | v399<<(uint(int32(8))%32)&int32(32512)
										v431 = v407
										v432 = v412
										v433 = int32(2)
										v434 = v433 + v338
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v434
										v436 = base.I32_extend8_s(v431)
										v439 = int32(1)
										v444 = l4 + int32(base.Ui32(v394)>>(uint(int32(4))%32))&v439
										v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
										if v445 == int32(255) {
											v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 2, 1))))
											v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1, 1))))
											v454 = v449 | v450<<(uint(int32(8))%32)
											v455 = int32(3)
										} else {
											v454 = v445
											v455 = v439
										}
										if int32(0) <= v436 {
											v457 = int32(0)
										} else {
											v457 = v432
										}
										if v430 == int32(0) {
											v479 = v454
											v480 = v434
											v481 = int32(0)
										} else {
											v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
											if v461 != int32(255) {
												v465 = v434 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v465
												v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
												v477 = v465
												v478 = v467
											} else {
												v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 2, 1))))
												v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 1, 1))))
												v471 = v434 + int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v471
												v477 = v471
												v478 = v468 | v469<<(uint(int32(8))%32)
											}
											v479 = v430
											v480 = v477
											v481 = v478
										}
										if base.Ui32(v479) < base.Ui32(v457) {
											v562 = v338
										} else {
											v483 = v479 - v457
											if v483 != 0 {
												base.MemoryCopy(m, v480-v483, v444+v455+v457, v483)
											} else {
											}
											v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
											v493 = v483 + v481
											if base.Ui32(int32(254)) < base.Ui32(v493) {
												v496 = int32(3)
											} else {
												v496 = int32(1)
											}
											v498 = base.B2i32(int32(0) <= v436)
											if int32(0) <= v436 {
												v499 = int32(0)
											} else {
												v499 = v496
											}
											v500 = v483 + v433 + v499
											v501 = v488 - v500
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501
											if v498 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501 + int32(1)
												v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v508)
												if base.Ui32(int32(127)) <= base.Ui32(v403) {
													v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v512 + int32(1)
													v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v516)
												} else {
												}
												if base.Ui32(v493) <= base.Ui32(int32(254)) {
													v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))) = uint8(v493)
													v548 = v501
													v552 = v500
												} else {
													v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													v524 = int32(255)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))) = uint8(v524)
													v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 2, 1))) = uint8(v493)
													v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													v530 = int32(base.Ui32(v493) >> (uint(int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 1, 1))) = uint8(v530)
													v548 = v501
													v552 = v500
												}
											} else {
												v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
												v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 14, 2))))
												v538 = v493 + int32(base.Ui32(v533)>>(uint(int32(4))%32))&int32(1)
												if base.Ui32(int32(127)) <= base.Ui32(v403) {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 1, 1))) = uint8(v538)
													v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													v544 = int32(base.Ui32(v538) >> (uint(int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v544)
													v548 = v501
													v552 = v500
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v538)
													v548 = v501
													v552 = v500
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 48, 4))) = v552
											v562 = v548
										}
									}
								} else {
									v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
									v424 = v422 & int32(127)
									if v424 == int32(0) {
										v562 = v338
									} else {
										v430 = v400 & int32(127)
										v431 = v422
										v432 = v424
										v433 = int32(1)
										v434 = v433 + v338
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v434
										v436 = base.I32_extend8_s(v431)
										v439 = int32(1)
										v444 = l4 + int32(base.Ui32(v394)>>(uint(int32(4))%32))&v439
										v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
										if v445 == int32(255) {
											v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 2, 1))))
											v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1, 1))))
											v454 = v449 | v450<<(uint(int32(8))%32)
											v455 = int32(3)
										} else {
											v454 = v445
											v455 = v439
										}
										if int32(0) <= v436 {
											v457 = int32(0)
										} else {
											v457 = v432
										}
										if v430 == int32(0) {
											v479 = v454
											v480 = v434
											v481 = int32(0)
										} else {
											v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
											if v461 != int32(255) {
												v465 = v434 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v465
												v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
												v477 = v465
												v478 = v467
											} else {
												v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 2, 1))))
												v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 1, 1))))
												v471 = v434 + int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v471
												v477 = v471
												v478 = v468 | v469<<(uint(int32(8))%32)
											}
											v479 = v430
											v480 = v477
											v481 = v478
										}
										if base.Ui32(v479) < base.Ui32(v457) {
											v562 = v338
										} else {
											v483 = v479 - v457
											if v483 != 0 {
												base.MemoryCopy(m, v480-v483, v444+v455+v457, v483)
											} else {
											}
											v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
											v493 = v483 + v481
											if base.Ui32(int32(254)) < base.Ui32(v493) {
												v496 = int32(3)
											} else {
												v496 = int32(1)
											}
											v498 = base.B2i32(int32(0) <= v436)
											if int32(0) <= v436 {
												v499 = int32(0)
											} else {
												v499 = v496
											}
											v500 = v483 + v433 + v499
											v501 = v488 - v500
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501
											if v498 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501 + int32(1)
												v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v508)
												if base.Ui32(int32(127)) <= base.Ui32(v403) {
													v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v512 + int32(1)
													v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v516)
												} else {
												}
												if base.Ui32(v493) <= base.Ui32(int32(254)) {
													v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))) = uint8(v493)
													v548 = v501
													v552 = v500
												} else {
													v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													v524 = int32(255)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))) = uint8(v524)
													v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 2, 1))) = uint8(v493)
													v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													v530 = int32(base.Ui32(v493) >> (uint(int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 1, 1))) = uint8(v530)
													v548 = v501
													v552 = v500
												}
											} else {
												v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
												v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 14, 2))))
												v538 = v493 + int32(base.Ui32(v533)>>(uint(int32(4))%32))&int32(1)
												if base.Ui32(int32(127)) <= base.Ui32(v403) {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 1, 1))) = uint8(v538)
													v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
													v544 = int32(base.Ui32(v538) >> (uint(int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v544)
													v548 = v501
													v552 = v500
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v538)
													v548 = v501
													v552 = v500
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 48, 4))) = v552
											v562 = v548
										}
									}
								}
							}
						}
					}
				}
				v575 = v562 - l3
				v588 = v575 + l3
				v589 = l5 - v588
				if v589 != 0 {
					base.MemoryCopy(m, l3, v588, v589)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 52, 4))) = v575
				v593 = v575
			}
			m.G0 = v20 + int32(32)
			return v593
		}
	} else {
		v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 2))))
		if v28&int32(46) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l0
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v186 = m.T0[v185].(func(*base.Module, int32, int32, int32, int32) int32)(m, v20+int32(8), l1, l2, v20+int32(28))
			mBase = m.M
			v189 = m.ExcPending
			if v189 != 0 {
				return int32(0)
			} else {
				if v186 == int32(0) {
					v593 = int32(0)
				} else {
					if l2 == int32(0) {
					} else {
						if l6 == int32(0) {
						} else {
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
							v198 = v196 - l2
							switch l2 - int32(1) {
							case 0:
								v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
								v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
								v333 = base.I64_extend_i32_u(v329 * v330)
								v336 = v333
							case 1:
								v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
								v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1, 1))))
								v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
								v336 = base.I64_extend_i32_u(v320 * (v321 | v322<<(uint(int32(8))%32)))
							case 2:
								v308 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
								v309 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 2, 1))))
								v310 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1, 1))))
								v314 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
								v336 = v308 * (v309 | v310<<(uint(int64(8))%64) | v314<<(uint(int64(16))%64))
							case 3:
								v292 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
								v293 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 3, 1))))
								v294 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 2, 1))))
								v298 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1, 1))))
								v302 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
								v336 = v292 * (v293 | v294<<(uint(int64(8))%64) | v298<<(uint(int64(16))%64) | v302<<(uint(int64(24))%64))
							case 4:
								v271 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
								v272 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
								v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(1))), 0, 4)))
								v283 = int32(8)
								v336 = v271 * (v272<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v277^base.I32_rotr(v277, int32(16)))&int32(-16711936))>>(uint(v283)%32))^base.I32_rotr(v277, v283)))
							case 5:
								v235 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
								v236 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))))
								v246 = int64(8)
								v257 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(4))), 0, 2))))
								v336 = v235 * (v236<<(uint(int64(40))%64)&int64(280375465082880) | v236<<(uint(int64(24))%64)&int64(1095216660480) | (v236<<(uint(v246)%64)&int64(4278190080) | int64(base.Ui64(v236)>>(uint(v246)%64))&int64(16711680) | (v257<<(uint(v246)%64)&int64(65280) | int64(base.Ui64(v257<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
							case 6:
								v203 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
								v204 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))))
								v213 = int64(16)
								v221 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 2))))
								v227 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 6, 1))))
								v336 = v203 * (v204<<(uint(int64(48))%64)&int64(71776119061217280) | (v204<<(uint(int64(32))%64)&int64(280375465082880) | v204<<(uint(v213)%64)&int64(1095216660480)) | (v204&int64(4278190080) | v221<<(uint(v213)%64)&int64(16711680) | (v227 | v221&int64(65280))))
							default:
								v333 = int64(-1)
								v336 = v333
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v336
						}
					}
					v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
					if l5 == v338 {
						v562 = l5
					} else {
						v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
						if v340&int32(32) != 0 {
							v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
							if v343 != int32(255) {
								v346 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v338 + v346
								v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
								v357 = v346
								v358 = v350
							} else {
								v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 2, 1))))
								v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
								v357 = int32(3)
								v358 = v352 | v353<<(uint(int32(8))%32)
							}
							v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
							if v359 != int32(255) {
								v369 = v359
								v370 = int32(1)
							} else {
								v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
								v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
								v369 = v363 | v364<<(uint(int32(8))%32)
								v370 = int32(3)
							}
							if base.Ui32(v358) <= base.Ui32(v369) {
								v562 = v338
							} else {
								v373 = v358 - v369
								v374 = v373 + v370
								v375 = v338 + v357 - v374
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v375
								if base.Ui32(v369) <= base.Ui32(int32(254)) {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v369)
								} else {
									v380 = int32(255)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v380)
									v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 2, 1))) = uint8(v369)
									v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
									v386 = int32(base.Ui32(v369) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v386)
								}
								if v373 != 0 {
									v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
									base.MemoryCopy(m, v388+v370, v369+l4, v373)
								} else {
								}
								v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
								v548 = v392
								v552 = v374
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 48, 4))) = v552
								v562 = v548
							}
						} else {
							v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
							v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 14, 2))))
							if v394&int32(2) == int32(0) {
								v562 = v338
							} else {
								v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
								v400 = base.I32_extend8_s(v399)
								if int32(0) <= v400 {
									v562 = v338
								} else {
									v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 16, 2))))
									if base.Ui32(int32(127)) <= base.Ui32(v403) {
										v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
										v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
										v412 = v406 | v407<<(uint(int32(8))%32)&int32(32512)
										if v412 == int32(0) {
											v562 = v338
										} else {
											v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 1, 1))))
											v430 = v415 | v399<<(uint(int32(8))%32)&int32(32512)
											v431 = v407
											v432 = v412
											v433 = int32(2)
											v434 = v433 + v338
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v434
											v436 = base.I32_extend8_s(v431)
											v439 = int32(1)
											v444 = l4 + int32(base.Ui32(v394)>>(uint(int32(4))%32))&v439
											v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
											if v445 == int32(255) {
												v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 2, 1))))
												v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1, 1))))
												v454 = v449 | v450<<(uint(int32(8))%32)
												v455 = int32(3)
											} else {
												v454 = v445
												v455 = v439
											}
											if int32(0) <= v436 {
												v457 = int32(0)
											} else {
												v457 = v432
											}
											if v430 == int32(0) {
												v479 = v454
												v480 = v434
												v481 = int32(0)
											} else {
												v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
												if v461 != int32(255) {
													v465 = v434 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v465
													v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
													v477 = v465
													v478 = v467
												} else {
													v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 2, 1))))
													v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 1, 1))))
													v471 = v434 + int32(3)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v471
													v477 = v471
													v478 = v468 | v469<<(uint(int32(8))%32)
												}
												v479 = v430
												v480 = v477
												v481 = v478
											}
											if base.Ui32(v479) < base.Ui32(v457) {
												v562 = v338
											} else {
												v483 = v479 - v457
												if v483 != 0 {
													base.MemoryCopy(m, v480-v483, v444+v455+v457, v483)
												} else {
												}
												v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
												v493 = v483 + v481
												if base.Ui32(int32(254)) < base.Ui32(v493) {
													v496 = int32(3)
												} else {
													v496 = int32(1)
												}
												v498 = base.B2i32(int32(0) <= v436)
												if int32(0) <= v436 {
													v499 = int32(0)
												} else {
													v499 = v496
												}
												v500 = v483 + v433 + v499
												v501 = v488 - v500
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501
												if v498 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501 + int32(1)
													v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v508)
													if base.Ui32(int32(127)) <= base.Ui32(v403) {
														v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v512 + int32(1)
														v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v516)
													} else {
													}
													if base.Ui32(v493) <= base.Ui32(int32(254)) {
														v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))) = uint8(v493)
														v548 = v501
														v552 = v500
													} else {
														v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														v524 = int32(255)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))) = uint8(v524)
														v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 2, 1))) = uint8(v493)
														v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														v530 = int32(base.Ui32(v493) >> (uint(int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 1, 1))) = uint8(v530)
														v548 = v501
														v552 = v500
													}
												} else {
													v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
													v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 14, 2))))
													v538 = v493 + int32(base.Ui32(v533)>>(uint(int32(4))%32))&int32(1)
													if base.Ui32(int32(127)) <= base.Ui32(v403) {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 1, 1))) = uint8(v538)
														v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														v544 = int32(base.Ui32(v538) >> (uint(int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v544)
														v548 = v501
														v552 = v500
													} else {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v538)
														v548 = v501
														v552 = v500
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 48, 4))) = v552
												v562 = v548
											}
										}
									} else {
										v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
										v424 = v422 & int32(127)
										if v424 == int32(0) {
											v562 = v338
										} else {
											v430 = v400 & int32(127)
											v431 = v422
											v432 = v424
											v433 = int32(1)
											v434 = v433 + v338
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v434
											v436 = base.I32_extend8_s(v431)
											v439 = int32(1)
											v444 = l4 + int32(base.Ui32(v394)>>(uint(int32(4))%32))&v439
											v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
											if v445 == int32(255) {
												v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 2, 1))))
												v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1, 1))))
												v454 = v449 | v450<<(uint(int32(8))%32)
												v455 = int32(3)
											} else {
												v454 = v445
												v455 = v439
											}
											if int32(0) <= v436 {
												v457 = int32(0)
											} else {
												v457 = v432
											}
											if v430 == int32(0) {
												v479 = v454
												v480 = v434
												v481 = int32(0)
											} else {
												v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
												if v461 != int32(255) {
													v465 = v434 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v465
													v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
													v477 = v465
													v478 = v467
												} else {
													v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 2, 1))))
													v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 1, 1))))
													v471 = v434 + int32(3)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v471
													v477 = v471
													v478 = v468 | v469<<(uint(int32(8))%32)
												}
												v479 = v430
												v480 = v477
												v481 = v478
											}
											if base.Ui32(v479) < base.Ui32(v457) {
												v562 = v338
											} else {
												v483 = v479 - v457
												if v483 != 0 {
													base.MemoryCopy(m, v480-v483, v444+v455+v457, v483)
												} else {
												}
												v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
												v493 = v483 + v481
												if base.Ui32(int32(254)) < base.Ui32(v493) {
													v496 = int32(3)
												} else {
													v496 = int32(1)
												}
												v498 = base.B2i32(int32(0) <= v436)
												if int32(0) <= v436 {
													v499 = int32(0)
												} else {
													v499 = v496
												}
												v500 = v483 + v433 + v499
												v501 = v488 - v500
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501
												if v498 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v501 + int32(1)
													v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v508)
													if base.Ui32(int32(127)) <= base.Ui32(v403) {
														v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v512 + int32(1)
														v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v516)
													} else {
													}
													if base.Ui32(v493) <= base.Ui32(int32(254)) {
														v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))) = uint8(v493)
														v548 = v501
														v552 = v500
													} else {
														v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														v524 = int32(255)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))) = uint8(v524)
														v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 2, 1))) = uint8(v493)
														v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														v530 = int32(base.Ui32(v493) >> (uint(int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 1, 1))) = uint8(v530)
														v548 = v501
														v552 = v500
													}
												} else {
													v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
													v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 14, 2))))
													v538 = v493 + int32(base.Ui32(v533)>>(uint(int32(4))%32))&int32(1)
													if base.Ui32(int32(127)) <= base.Ui32(v403) {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 1, 1))) = uint8(v538)
														v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
														v544 = int32(base.Ui32(v538) >> (uint(int32(8)) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))) = uint8(v544)
														v548 = v501
														v552 = v500
													} else {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 1))) = uint8(v538)
														v548 = v501
														v552 = v500
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 48, 4))) = v552
												v562 = v548
											}
										}
									}
								}
							}
						}
					}
					v575 = v562 - l3
					v588 = v575 + l3
					v589 = l5 - v588
					if v589 != 0 {
						base.MemoryCopy(m, l3, v588, v589)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 52, 4))) = v575
					v593 = v575
				}
				m.G0 = v20 + int32(32)
				return v593
			}
		} else {
			v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 50, 2))))
			v32 = l2 + v31
			if l2 == int32(0) {
				v575 = v32
			} else {
				if l6 == int32(0) {
					v575 = v32
				} else {
					v39 = v32 + l3 - l2
					switch l2 - int32(1) {
					case 0:
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
						v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
						v174 = base.I64_extend_i32_u(v170 * v171)
						v177 = v174
					case 1:
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
						v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
						v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
						v177 = base.I64_extend_i32_u(v161 * (v162 | v163<<(uint(int32(8))%32)))
					case 2:
						v149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
						v150 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
						v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
						v155 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
						v177 = v149 * (v150 | v151<<(uint(int64(8))%64) | v155<<(uint(int64(16))%64))
					case 3:
						v133 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
						v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 1))))
						v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
						v139 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
						v143 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
						v177 = v133 * (v134 | v135<<(uint(int64(8))%64) | v139<<(uint(int64(16))%64) | v143<<(uint(int64(24))%64))
					case 4:
						v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
						v113 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(1))), 0, 4)))
						v124 = int32(8)
						v177 = v112 * (v113<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v118^base.I32_rotr(v118, int32(16)))&int32(-16711936))>>(uint(v124)%32))^base.I32_rotr(v118, v124)))
					case 5:
						v76 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
						v77 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))))
						v87 = int64(8)
						v98 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(4))), 0, 2))))
						v177 = v76 * (v77<<(uint(int64(40))%64)&int64(280375465082880) | v77<<(uint(int64(24))%64)&int64(1095216660480) | (v77<<(uint(v87)%64)&int64(4278190080) | int64(base.Ui64(v77)>>(uint(v87)%64))&int64(16711680) | (v98<<(uint(v87)%64)&int64(65280) | int64(base.Ui64(v98<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
					case 6:
						v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
						v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))))
						v54 = int64(16)
						v62 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 2))))
						v68 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 6, 1))))
						v177 = v44 * (v45<<(uint(int64(48))%64)&int64(71776119061217280) | (v45<<(uint(int64(32))%64)&int64(280375465082880) | v45<<(uint(v54)%64)&int64(1095216660480)) | (v45&int64(4278190080) | v62<<(uint(v54)%64)&int64(16711680) | (v68 | v62&int64(65280))))
					default:
						v174 = int64(-1)
						v177 = v174
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v177
					v575 = v32
				}
			}
			v588 = v575 + l3
			v589 = l5 - v588
			if v589 != 0 {
				base.MemoryCopy(m, l3, v588, v589)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 52, 4))) = v575
			v593 = v575
			m.G0 = v20 + int32(32)
			return v593
		}
	}
}
func F_setup_key_functions_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	v14 = base.B2i32(v12 == int32(2))
	if v12 == int32(2) {
		v15 = int32(1263)
	} else {
		v15 = int32(1264)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v15
	if v12 == int32(2) {
		v19 = int32(1265)
	} else {
		v19 = int32(1266)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v19
	if v12 == int32(2) {
		v23 = int32(1267)
	} else {
		v23 = int32(1268)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v23
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 2))))
	if v25&int32(32) != 0 {
		v73 = int32(1273)
		v74 = int32(1271)
		v75 = int32(1272)
		v76 = int32(1269)
		v77 = int32(1270)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v75
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v73
		v82 = v74
		v83 = int32(92)
		v84 = v76
		v85 = v77
	} else {
		if v25&int32(8) == int32(0) {
			v73 = int32(1278)
			v74 = int32(1276)
			v75 = int32(1277)
			v76 = int32(1274)
			v77 = int32(1275)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v75
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v73
			v82 = v74
			v83 = int32(92)
			v84 = v76
			v85 = v77
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(1279)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(1280)
			v46 = int32(1273)
			v47 = int32(84)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 14, 2))))
			if v49&int32(2) == int32(0) {
				v82 = v46
				v83 = v47
				v84 = int32(1274)
				v85 = int32(1281)
			} else {
				v56 = int32(1282)
				v57 = int32(1283)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				if v58 == int32(0) {
					v82 = v46
					v83 = v47
					v84 = v56
					v85 = v57
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
					if v61&int32(64)|v49&int32(16) != 0 {
						v82 = v46
						v83 = v47
						v84 = v56
						v85 = v57
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 84, 4)))
						if base.Ui32(int32(1)) < base.Ui32(v69) {
							v72 = int32(1273)
						} else {
							v72 = int32(1284)
						}
						v82 = v72
						v83 = v47
						v84 = v56
						v85 = v57
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v83)), 0, 4))) = v82
	if v25&int32(512) != 0 {
		v107 = int32(131080)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v107
		return
	} else {
		if v25&int32(1) != 0 {
			if v25&int32(2048) != 0 {
				v100 = int32(163905)
			} else {
				v100 = int32(131137)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v100
			return
		} else {
			if v12 == int32(4) {
				v106 = int32(131137)
			} else {
				v106 = int32(131076)
			}
			v107 = v106
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v107
			return
		}
	}
}
func F_sort_key_read_1(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
	v13 = F_sort_get_next_record_1(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v48 = v13
			m.G0 = v9 + int32(16)
			return v48
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 8)))
			if v18 == v19 {
				v21 = m.G1
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(127)
				v27 = int32(1)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v29 + v27
				F_mi_check_print_error(m, v28, int32(8616550), v9)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v48 = v27
					m.G0 = v9 + int32(16)
					return v48
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 576, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8)))
				v41 = F__mi_make_key(m, v12, v38, l1, v39, v40)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 4))) = v37 + v41
					v45 = F_sort_write_record(m, l0)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v48 = v45
						m.G0 = v9 + int32(16)
						return v48
					}
				}
			}
		}
	}
}
