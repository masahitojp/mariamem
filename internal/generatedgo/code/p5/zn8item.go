package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8Item_int11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v64 int32
	_ = v64
	var v68 int64
	_ = v68
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v119 int64
	_ = v119
	var v125 int64
	_ = v125
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v165 int64
	_ = v165
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v208 int32
	_ = v208
	var v213 int64
	_ = v213
	var v214 int64
	_ = v214
	var v217 int64
	_ = v217
	var v218 int64
	_ = v218
	var v224 int64
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v236 int64
	_ = v236
	var v242 int32
	_ = v242
	var v243 int64
	_ = v243
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int64
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v283 int64
	_ = v283
	var v290 int32
	_ = v290
	var v294 int64
	_ = v294
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v317 int64
	_ = v317
	var v320 int64
	_ = v320
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v326 int32
	_ = v326
	var v333 int32
	_ = v333
	var v336 int64
	_ = v336
	var v337 int32
	_ = v337
	var v342 int64
	_ = v342
	var v344 int64
	_ = v344
	var v345 int64
	_ = v345
	var v347 int64
	_ = v347
	var v353 int64
	_ = v353
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int64
	_ = v368
	var v375 int64
	_ = v375
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v384 int64
	_ = v384
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v408 int64
	_ = v408
	var v415 int32
	_ = v415
	var v419 int64
	_ = v419
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v442 int32
	_ = v442
	var v444 int64
	_ = v444
	var v447 int64
	_ = v447
	var v451 int32
	_ = v451
	var v452 int64
	_ = v452
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v462 int64
	_ = v462
	var v464 int32
	_ = v464
	var v469 int64
	_ = v469
	var v471 int64
	_ = v471
	var v472 int64
	_ = v472
	var v474 int64
	_ = v474
	var v480 int64
	_ = v480
	var v485 int32
	_ = v485
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v506 int32
	_ = v506
	var v509 int64
	_ = v509
	var v517 int64
	_ = v517
	var v520 int64
	_ = v520
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	if v5 != 0 {
		v6 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v6)
		if v4 != int64(0) {
			v16 = int32(1)
			if base.Ui64(int64(1000000000)) <= base.Ui64(v4) {
				v22 = v16
				v23 = v4
				for {
					v28 = base.I64_div_u_s(v23, int64(1000000000))
					v30 = v22 + int32(1)
					if base.Ui64(int64(999999999999999999)) < base.Ui64(v23) {
						v22 = v30
						v23 = v28
						continue
					} else {
						break
					}
					break
				}
				v36 = v30
				v37 = v28
			} else {
				v36 = v16
				v37 = v4
			}
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v41 < v36 {
				v44 = v41
				v45 = int32(2)
			} else {
				v44 = v36
				v45 = v6
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			v48 = int32(9)
			v51 = v44*v48 - v48
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v51
			if v37 != int64(0) {
				v57 = v51
				v59 = v37
				for {
					v64 = v57 + int32(1)
					v68 = base.I64_div_u_s(v59, int64(10))
					if base.Ui64(int64(9)) < base.Ui64(v59) {
						v57 = v64
						v59 = v68
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v64
			} else {
			}
			if v44 == int32(0) {
			} else {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v83 = v80 + v44<<(uint(int32(2))%32)
				if v44&int32(1) == int32(0) {
					v98 = v83
					v99 = v4
					v100 = v44
				} else {
					v89 = v83 - int32(4)
					v91 = base.I64_div_u_s(v4, int64(1000000000))
					v94 = v91*int64(3294967296) + v4
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = uint32(v94)
					v98 = v89
					v99 = v91
					v100 = v44 - int32(1)
				}
				if v44 == int32(1) {
				} else {
					v107 = v98 - int32(8)
					v109 = v99
					v110 = v100
					for {
						v114 = base.I64_div_u_s(v109, int64(1000000000))
						v116 = base.I64_div_u_s(v109, int64(1000000000000000000))
						v117 = int64(3294967296)
						v119 = v114 + v116*v117
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = uint32(v119)
						v125 = v114*v117 + v109
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(4))), 0, 4))) = uint32(v125)
						v130 = v110 - int32(2)
						if v130 != 0 {
							v107 = v107 - int32(8)
							v109 = v116
							v110 = v130
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v155 = v45
		} else {
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v140 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = v140
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v140)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
			v155 = v140
		}
		v533 = v155
	} else {
		v156 = int32(0)
		v165 = int64(base.Ui64(v4) >> (uint(int64(63)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v165)
		if v4 < int64(0) {
			if v4 == int64(-9223372036854775807-1) {
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v172 <= int32(2) {
					v176 = v172
					v177 = int32(2)
				} else {
					v176 = int32(3)
					v177 = v156
				}
				v178 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v178
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v176*int32(9) - int32(8)
				if v176 == v178 {
					v493 = v177
					v532 = v493
				} else {
					v188 = v176 << (uint(int32(2)) % 32)
					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v176 == int32(1) {
						v506 = v189 + v188
						v509 = int64(-9223372036854775807 - 1)
						v517 = base.I64_div_u_s(v509, int64(1000000000))
						v520 = v517*int64(3294967296) + v509
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506-int32(4))), 0, 4))) = uint32(v520)
						v532 = v177
					} else {
						v204 = v189 + v188 - int32(8)
						v207 = int64(-9223372036854775807 - 1)
						v208 = v176 & int32(-2)
						for {
							v213 = base.I64_div_u_s(v207, int64(1000000000000000000))
							v214 = int64(3294967296)
							v217 = base.I64_div_u_s(v207, int64(1000000000))
							v218 = v213*v214 + v217
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = uint32(v218)
							v224 = v207 + v217*v214
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+int32(4))), 0, 4))) = uint32(v224)
							v227 = v204 - int32(8)
							v229 = v208 - int32(2)
							if v229 != 0 {
								v204 = v227
								v207 = v213
								v208 = v229
								continue
							} else {
								break
							}
							break
						}
						if v176&int32(1) == int32(0) {
							v493 = v177
							v532 = v493
						} else {
							v506 = v227 + int32(8)
							v509 = v213
							v517 = base.I64_div_u_s(v509, int64(1000000000))
							v520 = v517*int64(3294967296) + v509
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506-int32(4))), 0, 4))) = uint32(v520)
							v532 = v177
						}
					}
				}
			} else {
				v234 = int32(1)
				v236 = int64(0) - v4
				if base.Ui64(int64(1000000000)) <= base.Ui64(v236) {
					v242 = v234
					v243 = v236
					for {
						v250 = base.I64_div_u_s(v243, int64(1000000000))
						v252 = v242 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v243) {
							v242 = v252
							v243 = v250
							continue
						} else {
							break
						}
						break
					}
					v258 = v252
					v259 = v250
				} else {
					v258 = v234
					v259 = v236
				}
				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v265 < v258 {
					v268 = v265
					v269 = int32(2)
				} else {
					v268 = v258
					v269 = v156
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v272 = int32(9)
				v275 = v268*v272 - v272
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v275
				if v259 != int64(0) {
					v281 = v275
					v283 = v259
					for {
						v290 = v281 + int32(1)
						v294 = base.I64_div_u_s(v283, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v283) {
							v281 = v290
							v283 = v294
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v290
				} else {
				}
				if v268 == int32(0) {
					v493 = v269
				} else {
					v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v311 = v308 + v268<<(uint(int32(2))%32)
					if v268&int32(1) != 0 {
						v315 = v311 - int32(4)
						v317 = base.I64_div_u_s(v236, int64(1000000000))
						v320 = v317*int64(3294967296) - v4
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = uint32(v320)
						v324 = v315
						v325 = v317
						v326 = v268 - int32(1)
					} else {
						v324 = v311
						v325 = v236
						v326 = v268
					}
					if v268 == int32(1) {
						v493 = v269
					} else {
						v333 = v324 - int32(8)
						v336 = v325
						v337 = v326
						for {
							v342 = base.I64_div_u_s(v336, int64(1000000000))
							v344 = base.I64_div_u_s(v336, int64(1000000000000000000))
							v345 = int64(3294967296)
							v347 = v342 + v344*v345
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4))) = uint32(v347)
							v353 = v342*v345 + v336
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+int32(4))), 0, 4))) = uint32(v353)
							v358 = v337 - int32(2)
							if v358 != 0 {
								v333 = v333 - int32(8)
								v336 = v344
								v337 = v358
								continue
							} else {
								break
							}
							break
						}
						v493 = v269
					}
				}
				v532 = v493
			}
		} else {
			if v4 == int64(0) {
				v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v497 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4))) = v497
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v497)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v532 = v497
			} else {
				v361 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(v4) {
					v367 = v361
					v368 = v4
					for {
						v375 = base.I64_div_u_s(v368, int64(1000000000))
						v377 = v367 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v368) {
							v367 = v377
							v368 = v375
							continue
						} else {
							break
						}
						break
					}
					v383 = v377
					v384 = v375
				} else {
					v383 = v361
					v384 = v4
				}
				v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v390 < v383 {
					v393 = v390
					v394 = int32(2)
				} else {
					v393 = v383
					v394 = v156
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v397 = int32(9)
				v400 = v393*v397 - v397
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v400
				if v384 != int64(0) {
					v406 = v400
					v408 = v384
					for {
						v415 = v406 + int32(1)
						v419 = base.I64_div_u_s(v408, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v408) {
							v406 = v415
							v408 = v419
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v415
				} else {
				}
				if v393 == int32(0) {
					v493 = v394
				} else {
					v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v436 = v433 + v393<<(uint(int32(2))%32)
					if v393&int32(1) == int32(0) {
						v451 = v436
						v452 = v4
						v453 = v393
					} else {
						v442 = v436 - int32(4)
						v444 = base.I64_div_u_s(v4, int64(1000000000))
						v447 = v444*int64(3294967296) + v4
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = uint32(v447)
						v451 = v442
						v452 = v444
						v453 = v393 - int32(1)
					}
					if v393 == int32(1) {
						v493 = v394
					} else {
						v460 = v451 - int32(8)
						v462 = v452
						v464 = v453
						for {
							v469 = base.I64_div_u_s(v462, int64(1000000000))
							v471 = base.I64_div_u_s(v462, int64(1000000000000000000))
							v472 = int64(3294967296)
							v474 = v469 + v471*v472
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4))) = uint32(v474)
							v480 = v469*v472 + v462
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+int32(4))), 0, 4))) = uint32(v480)
							v485 = v464 - int32(2)
							if v485 != 0 {
								v460 = v460 - int32(8)
								v462 = v471
								v464 = v485
								continue
							} else {
								break
							}
							break
						}
						v493 = v394
					}
				}
				v532 = v493
			}
		}
		v533 = v532
	}
	if v533&int32(30) != 0 {
		v538 = F__Z25decimal_operation_resultsiPKcS0_(m, v533, int32(8953159), int32(8763149))
		mBase = m.M
		v541 = m.ExcPending
		if v541 != 0 {
			return int32(0)
		} else {
			return l1
		}
	} else {
		return l1
	}
}
func F__ZN8Item_ref17no_rows_in_resultEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 380, 4)))
	m.T0[v5].(func(*base.Module, int32))(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN8Item_ref19val_datetime_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v68 int64
	_ = v68
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	v4 = int64(0)
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461124, 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461148, 0, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v21&int32(4) != 0 {
		v24 = int32(64)
	} else {
		v24 = int32(32)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v11, l1, v8+int32(44), v15|v17|v24)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int64(0)
	} else {
		if v28 != 0 {
			v81 = v4
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
			v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v84)
			m.G0 = v8 + int32(80)
			return v81
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
			if v32 != int32(2) {
				v49 = v8 + int32(44)
				v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))))
				v53 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))))
				v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))))
				v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))))
				v56 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))))
				v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))))
				v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))))
				v68 = int64(60)
				v76 = v52 + (v53+(v54+(v55+(v56+(v57+v58*int64(13))<<(uint(int64(5))%64))*int64(24))*v68)*v68)*int64(1000000)
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 1))))
				if v78 != 0 {
					v79 = int64(0) - v76
				} else {
					v79 = v76
				}
				v81 = v79
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v84)
				m.G0 = v8 + int32(80)
				return v81
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461120, 0, 4)))
				v43 = F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m, l1, v8+int32(44), v8+int32(8), v42)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int64(0)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 74, 1))) = uint8(v43)
					if v43 != 0 {
						v81 = v4
					} else {
						v49 = v8 + int32(8)
						v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))))
						v53 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))))
						v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4))))
						v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))))
						v56 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))))
						v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))))
						v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))))
						v68 = int64(60)
						v76 = v52 + (v53+(v54+(v55+(v56+(v57+v58*int64(13))<<(uint(int64(5))%64))*int64(24))*v68)*v68)*int64(1000000)
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 1))))
						if v78 != 0 {
							v79 = int64(0) - v76
						} else {
							v79 = v76
						}
						v81 = v79
					}
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v84)
					m.G0 = v8 + int32(80)
					return v81
				}
			}
		}
	}
}
func F__ZN8Item_ref25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3 | int32(32)
	if base.Ui32(v3) <= base.Ui32(int32(31)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(8609829)
	} else {
	}
	return int32(0)
}
func F__ZN8Item_ref7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 216, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v5, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
		return v8
	}
}
func F__ZN8Item_ref8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 224, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v13)
		return v7
	}
}
func F__ZN8Item_ref9real_itemEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 396, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			v12 = v7
			return v12
		}
	} else {
		v12 = l0
		return v12
	}
}
func F__ZN8Item_ref9transformEP3THDM4ItemFPS2_S1_PhES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v16
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 412, 4)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v22
	v24 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32) int32)(m, v15, l1, v12, l3)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 != 0 {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			if v24 != v29 {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
				if v32 != int32(3) {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), v28, v29, v37)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v24
						v41 = int32(1)
						v43 = l0 + v17>>(uint(v41)%32)
						if v17&v41 != 0 {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v16)), 0, 4)))
							v49 = v48
						} else {
							v49 = v16
						}
						v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v43, l1, l3)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v56 = v50
							m.G0 = v12 + int32(16)
							return v56
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v24
					v41 = int32(1)
					v43 = l0 + v17>>(uint(v41)%32)
					if v17&v41 != 0 {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v16)), 0, 4)))
						v49 = v48
					} else {
						v49 = v16
					}
					v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v43, l1, l3)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						v56 = v50
						m.G0 = v12 + int32(16)
						return v56
					}
				}
			} else {
				v41 = int32(1)
				v43 = l0 + v17>>(uint(v41)%32)
				if v17&v41 != 0 {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v16)), 0, 4)))
					v49 = v48
				} else {
					v49 = v16
				}
				v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v43, l1, l3)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v56 = v50
					m.G0 = v12 + int32(16)
					return v56
				}
			}
		} else {
			v56 = int32(0)
			m.G0 = v12 + int32(16)
			return v56
		}
	}
}
func F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v89 int64
	_ = v89
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	v7 = l6
	v9 = int32(0)
	v12 = m.G0
	v13 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v9)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v13
	v29, v29__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v29, v29__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v9)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v36 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v36)
	if v22&int32(4096) != 0 {
		v42 = int32(223)
	} else {
		v42 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2320, 4)))
	if v52 == int32(0) {
	} else {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 560, 4)))
		v56 = int32(1)
		if base.Ui32(v56) < base.Ui32(v55-v56) {
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4))) = v60 + int32(1)
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16261360)
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v66
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v70 = v68 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v70)
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8))) = v73
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8))) = v75
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v73
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l2
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v81
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = int64(0)
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 147, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16272464)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v66)
	if l3 == v66 {
		v145 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v145)
		return l0
	} else {
		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		if v99 == int32(0) {
			v145 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v145)
			return l0
		} else {
			v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 68, 2))))
			v104 = v102 & int32(4)
			v106 = int32(base.Ui32(v104) >> (uint(int32(2)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v106)
			if v104 == int32(0) {
				return l0
			} else {
				v110 = int32(4)
				v111 = l0 + v110
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4))) = v113
				base.Simd_p_fx608(m, v112, v111)
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 70, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v120)
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
				v128 = v68 | v123&int32(1) | v110
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v128)
				if v7 != 0 {
					return l0
				} else {
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
					v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 112, 4)))
					v133 = m.T0[v132].(func(*base.Module, int32) int32)(m, v130)
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						v135 = int32(m.ExcTag)
						v136 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v139 = F__ZN16Item_basic_valueD2Ev(m, l0)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
						} else {
							{
								m.ExcTag = uint32(v135)
								m.ExcVals[0] = uint64(v136)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v133 != 0 {
							v154 = int32(1)
						} else {
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
							v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 147, 1))))
							v154 = v153
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 147, 1))) = uint8(v154)
						return l0
					}
				}
			}
		}
	}
}
func F__ZN8Item_row13element_indexEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+l1<<(uint(int32(2))%32))), 0, 4)))
	return v7
}
func F__ZN8Item_row4addrEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	return v3 + l1<<(uint(int32(2))%32)
}
func F__ZN8Item_sum11result_itemEP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(176))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN10Item_fieldC2EP3THDP5Field(m, v7, l1, l2)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v7
			}
		} else {
			return v7
		}
	}
}
func F__ZN8Item_sum14check_sum_funcEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	v13 = m.G0
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	if v14&int32(2) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 296, 4)))
	F_my_message(m, int32(4074), v20, int32(0))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 122, 1))))
	if v29 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	return int32(1)
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 3112, 4))) = v32
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2320, 4)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 656, 8)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4064, 8)))
	v39 = v37 & v38
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	v42 = base.I64_extend8_s(base.I64_extend_i32_u(v40))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 142, 1))))
	if v43 == v40 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v287 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L10:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 444, 4)))
	F_my_message(m, int32(1111), v281, int32(0))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L4
	} else {
		goto L60
	}
L11:
	;
	v256 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))))
	if v256 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L12:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v39)>>(uint(v42)%64))&int64(1)) != 0 {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v39)>>(uint(v42)%64)))&int32(1)&base.B2i32(base.I32_extend8_s(v43) < int32(0)) != 0 {
		goto L11
	} else {
		goto L16
	}
L15:
	;
	goto L10
L16:
	;
	v57 = m.G0
	v59 = v57 - int32(32)
	m.G0 = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2320, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 4)))
	if v63 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))))
	if v122 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
	if v66 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4064, 8)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))))
	v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 142, 1))))
	v76 = v66
	v80 = v70
	goto L20
L20:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 608, 4)))
	if v71 < v84 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if int64(base.Ui64(v69)>>(uint(base.I64_extend_i32_u(v84))%64))&int64(1) == int64(0) {
		goto L17
	} else {
		goto L30
	}
L22:
	;
	if int32(0) <= base.I32_extend8_s(v80) {
		v97 = v80
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 44, 4)))
	if v98 == int32(0) {
		goto L17
	} else {
		goto L28
	}
L26:
	;
	if int64(base.Ui64(v69)>>(uint(base.I64_extend_i32_u(v84))%64))&int64(1) == int64(0) {
		v97 = v80
		goto L25
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v76
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))) = uint8(v84)
	v97 = v84
	goto L25
L28:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 20, 4)))
	if v101 != 0 {
		v76 = v101
		v80 = v97
		goto L20
	} else {
		goto L29
	}
L29:
	;
	goto L17
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v76
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))) = uint8(v84)
	goto L17
L31:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v184 != 0 {
		goto L44
	} else {
		goto L45
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = l2
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 136, 4)))
	if v127 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 136, 4))) = l0
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 496, 4))) = v139 | int32(8)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2320, 4)))
	if v144 == int32(0) {
		goto L31
	} else {
		goto L37
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l0
	v136 = v126
	goto L33
L35:
	;
	goto L36
L36:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 128, 4))) = l0
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v136 = v135
	goto L33
L37:
	;
	v151 = v144
	goto L38
L38:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v151 == v159 {
		goto L31
	} else {
		goto L40
	}
L39:
	;
	goto L31
L40:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1408, 4)))
	if v162 == int32(0) {
		goto L31
	} else {
		goto L41
	}
L41:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 70, 2))))
	v167 = v165 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 70, 2))) = uint16(v167)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	if v170 != 0 {
		v151 = v170
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	m.G0 = v59 + int32(32)
	v227 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))))
	if int32(0) <= v227 {
		goto L11
	} else {
		goto L52
	}
L44:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 2320, 4)))
	v187 = F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m, v185, l1, v184, int32(0))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L4
	} else {
		goto L47
	}
L45:
	;
	v190 = v183
	goto L46
L46:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4160, 1))))
	if v191&int32(2) == int32(0) {
		goto L43
	} else {
		goto L48
	}
L47:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v190 = v189
	goto L46
L48:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v196 == int32(0) {
		goto L43
	} else {
		goto L49
	}
L49:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 3924, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 860, 4)))
	m.T0[v205].(func(*base.Module, int32, int32))(m, v59+int32(24), l0)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L4
	} else {
		goto L50
	}
L50:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2320, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 588, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v208
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1981), v201, v59)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	goto L43
L52:
	;
	v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if int64(base.Ui64(v39)>>(uint(base.I64_extend_i32_u(v230))%64))&int64(1) == int64(0) {
		goto L10
	} else {
		goto L53
	}
L53:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1882, 1))))
	if v237&int32(4) == int32(0) {
		goto L11
	} else {
		goto L54
	}
L54:
	;
	v242 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 142, 1))))
	if v242 < v230 {
		goto L10
	} else {
		goto L55
	}
L55:
	;
	goto L11
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v36
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))) = uint8(v260)
	v262 = v260
	goto L58
L57:
	;
	v262 = v256
	goto L58
L58:
	;
	v263 = base.I32_extend8_s(v262)
	v264 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 143, 1))))
	if v264 < v263 {
		goto L9
	} else {
		goto L59
	}
L59:
	;
	goto L10
L60:
	;
	return int32(1)
L61:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v305 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	v290 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 140, 1))))
	if v290 < v263 {
		v297 = v287
		v298 = v264
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v299 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 143, 1))))
	if base.I32_extend8_s(v298) <= v299 {
		goto L61
	} else {
		goto L66
	}
L64:
	;
	v292 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 143, 1))))
	if v263 <= v292 {
		v297 = v287
		v298 = v264
		goto L63
	} else {
		goto L65
	}
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 143, 1))) = uint8(v262)
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 143, 1))))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v297 = v296
	v298 = v295
	goto L63
L66:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 143, 1))) = uint8(v298)
	goto L61
L67:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 496, 4))) = v458 | int32(4194304)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 868, 4)))
	v464 = m.T0[v463].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L4
	} else {
		goto L111
	}
L68:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 4)))
	if v309 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v315 = v308
	v317 = v309
	goto L70
L70:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 152, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 12, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 144, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 240, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 608, 4)))
	v329 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))))
	if v328 < v329 {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	goto L67
L72:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 4, 4)))
	if v444 != 0 {
		v315 = v443
		v317 = v444
		goto L70
	} else {
		goto L110
	}
L73:
	;
	if v336 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L74:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 496, 4))) = v390 | int32(2097152)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 144, 4)))
	if v394 == int32(0) {
		goto L72
	} else {
		goto L98
	}
L75:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v331 == int32(0) {
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	if v328 <= v329 {
		goto L72
	} else {
		goto L84
	}
L78:
	;
	goto L79
L79:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v336 = F_alloc_root(m, v334, int32(8))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L4
	} else {
		goto L83
	}
L82:
	;
	goto L73
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 498, 1))))
	if v345&int32(64) == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 144, 4)))
	if v360 == int32(0) {
		goto L72
	} else {
		goto L89
	}
L86:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 332, 4)))
	if v350 != 0 {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 560, 4)))
	F_my_message(m, int32(1140), v354, int32(0))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L4
	} else {
		goto L88
	}
L88:
	;
	return int32(1)
L89:
	;
	goto L90
L90:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v365 = F_alloc_root(m, v363, int32(8))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v365 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L4
	} else {
		goto L94
	}
L93:
	;
	goto L91
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4))) = int32(0)
	goto L72
L96:
	;
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4))) = int32(18586424)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v365
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 12, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 12, 4))) = v384
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 16, 4))) = v386 + int32(1)
	goto L72
L98:
	;
	goto L99
L99:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v399 = F_alloc_root(m, v397, int32(8))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v399 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L4
	} else {
		goto L103
	}
L102:
	;
	goto L100
L103:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L104:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4))) = int32(0)
	goto L72
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 4, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = int32(18586424)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4))) = v399
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4))) = v418
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4))) = v420 + int32(1)
	goto L72
L107:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4))) = int32(0)
	goto L72
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = int32(18586424)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4))) = v336
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 152, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 152, 4))) = v435
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 156, 4))) = v437 + int32(1)
	goto L72
L110:
	;
	goto L71
L111:
	;
	if v464 == int32(26) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 496, 4))) = v469 | int32(8388608)
	goto L114
L113:
	;
	goto L114
L114:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 300, 4)))
	m.T0[v475].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L4
	} else {
		goto L115
	}
L115:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 3112, 4))) = v479
	return int32(0)
}
func F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v8 == int32(0) {
		switch l2 {
		case 0:
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v59 = F_alloc_root(m, v57, int32(8))
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v59 == int32(0) {
					v73 = v59
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(16618884)
					v71 = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = l0
					v73 = v71
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v73
				return base.B2i32(v73 == int32(0))
			}
		case 1:
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v39 = F_alloc_root(m, v37, int32(36))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v39 == int32(0) {
					v73 = v39
				} else {
					v49 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 2))) = uint16(v49)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16615904)
					v71 = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = l0
					v73 = v71
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v73
				return base.B2i32(v73 == int32(0))
			}
		default:
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			return base.B2i32(v33 == int32(0))
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			if l2 == v13 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
				m.T0[v20].(func(*base.Module, int32))(m, v17)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				if v17 == int32(0) {
					switch l2 {
					case 0:
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v59 = F_alloc_root(m, v57, int32(8))
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v59 == int32(0) {
								v73 = v59
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(16618884)
								v71 = v59
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = l0
								v73 = v71
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v73
							return base.B2i32(v73 == int32(0))
						}
					case 1:
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v39 = F_alloc_root(m, v37, int32(36))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v39 == int32(0) {
								v73 = v39
							} else {
								v49 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 2))) = uint16(v49)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16615904)
								v71 = v39
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = l0
								v73 = v71
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v73
							return base.B2i32(v73 == int32(0))
						}
					default:
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
						return base.B2i32(v33 == int32(0))
					}
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
					m.T0[v28].(func(*base.Module, int32))(m, v17)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						switch l2 {
						case 0:
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v59 = F_alloc_root(m, v57, int32(8))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v59 == int32(0) {
									v73 = v59
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = int32(16618884)
									v71 = v59
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = l0
									v73 = v71
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v73
								return base.B2i32(v73 == int32(0))
							}
						case 1:
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v39 = F_alloc_root(m, v37, int32(36))
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v39 == int32(0) {
									v73 = v39
								} else {
									v49 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 2))) = uint16(v49)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v49
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16615904)
									v71 = v39
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = l0
									v73 = v71
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v73
								return base.B2i32(v73 == int32(0))
							}
						default:
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
							return base.B2i32(v33 == int32(0))
						}
					}
				}
			}
		}
	}
}
func F__ZN8Item_sum7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		m.T0[v5].(func(*base.Module, int32))(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(0)
			v10 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v10)
			v12 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v12)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			if v14 != 0 {
				v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v15
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v21 = v19 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v21)
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v23)
			return
		}
	} else {
		v10 = int32(61)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v10)
		v12 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v12)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if v14 != 0 {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v15
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v21 = v19 & int32(65531)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v21)
		v23 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v23)
		return
	}
}
