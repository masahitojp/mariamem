package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___addtf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v30 int32
	_ = v30
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v140 int64
	_ = v140
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v158 int32
	_ = v158
	var v159 int64
	_ = v159
	var v160 int64
	_ = v160
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v171 int64
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v186 int64
	_ = v186
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v201 int64
	_ = v201
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v207 int64
	_ = v207
	var v209 int64
	_ = v209
	var v213 int64
	_ = v213
	var v220 int64
	_ = v220
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v242 int64
	_ = v242
	var v250 int64
	_ = v250
	var v251 int64
	_ = v251
	var v256 int32
	_ = v256
	var v271 int64
	_ = v271
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v280 int64
	_ = v280
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v288 int64
	_ = v288
	var v289 int64
	_ = v289
	var v290 int64
	_ = v290
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v298 int64
	_ = v298
	var v305 int64
	_ = v305
	var v309 int64
	_ = v309
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int64
	_ = v316
	var v320 int64
	_ = v320
	var v324 int32
	_ = v324
	var v335 int64
	_ = v335
	var v343 int64
	_ = v343
	var v344 int64
	_ = v344
	var v349 int64
	_ = v349
	var v350 int64
	_ = v350
	var v351 int64
	_ = v351
	var v355 int64
	_ = v355
	var v360 int64
	_ = v360
	var v372 int64
	_ = v372
	var v374 int64
	_ = v374
	var v375 int32
	_ = v375
	var v378 int64
	_ = v378
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v401 int64
	_ = v401
	var v409 int64
	_ = v409
	var v410 int64
	_ = v410
	var v415 int32
	_ = v415
	var v430 int64
	_ = v430
	var v434 int64
	_ = v434
	var v435 int64
	_ = v435
	var v439 int64
	_ = v439
	var v440 int64
	_ = v440
	var v441 int64
	_ = v441
	var v447 int64
	_ = v447
	var v448 int64
	_ = v448
	var v449 int64
	_ = v449
	var v450 int32
	_ = v450
	var v453 int64
	_ = v453
	var v455 int64
	_ = v455
	var v464 int64
	_ = v464
	var v467 int32
	_ = v467
	var v473 int64
	_ = v473
	var v476 int64
	_ = v476
	var v479 int64
	_ = v479
	var v485 int64
	_ = v485
	var v486 int64
	_ = v486
	var v490 int64
	_ = v490
	var v491 int64
	_ = v491
	v6 = int64(0)
	v14 = m.G0
	v16 = v14 - int32(112)
	m.G0 = v16
	v18 = int64(9223372036854775807)
	v19 = l4 & v18
	v21 = base.B2i32(l1 == v6)
	v23 = l2 & v18
	if v23 == v6 {
		v30 = v21
	} else {
		v30 = base.B2i32(base.Ui64(v23-int64(9223090561878065152)) < base.Ui64(int64(-9223090561878065152)))
	}
	if v30 == int32(0) {
		v36 = v19 - int64(9223090561878065152)
		v37 = int64(-9223090561878065152)
		if v36 == v37 {
			v41 = base.B2i32(l3 != int64(0))
		} else {
			v41 = base.B2i32(base.Ui64(v37) < base.Ui64(v36))
		}
		if v41 != 0 {
			if v23 == v19 {
				v99 = base.B2i32(base.Ui64(l1) < base.Ui64(l3))
			} else {
				v99 = base.B2i32(base.Ui64(v23) < base.Ui64(v19))
			}
			if v99 != 0 {
				v100 = l3
			} else {
				v100 = l1
			}
			if v99 != 0 {
				v101 = l4
			} else {
				v101 = l2
			}
			v103 = v101 & int64(281474976710655)
			if v99 != 0 {
				v104 = l2
			} else {
				v104 = l4
			}
			v105 = int64(48)
			v108 = int32(32767)
			v109 = base.I32_wrap_i64(int64(base.Ui64(v104)>>(uint(v105)%64))) & v108
			v114 = base.I32_wrap_i64(int64(base.Ui64(v101)>>(uint(v105)%64))) & v108
			if v114 == int32(0) {
				v118 = v16 + int32(96)
				v120 = base.B2i32(v103 == int64(0))
				if v103 == int64(0) {
					v121 = v100
				} else {
					v121 = v103
				}
				if v103 == int64(0) {
					v125 = int64(64)
				} else {
					v125 = int64(0)
				}
				v127 = base.I32_wrap_i64(base.I64_clz(v121) + v125)
				v129 = v127 - int32(15)
				if v129&int32(64) != 0 {
					v148 = int64(0)
					v149 = v100 << (uint(base.I64_extend_i32_u(v129+int32(-64))) % 64)
				} else {
					if v129 == int32(0) {
						v148 = v100
						v149 = v103
					} else {
						v140 = base.I64_extend_i32_u(v129)
						v148 = v100 << (uint(v140) % 64)
						v149 = v103<<(uint(v140)%64) | int64(base.Ui64(v100)>>(uint(base.I64_extend_i32_u(int32(64)-v129))%64))
					}
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = v148
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8))) = v149
				v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
				v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 8)))
				v157 = v156
				v158 = int32(16) - v127
				v159 = v155
			} else {
				v157 = v103
				v158 = v114
				v159 = v100
			}
			if v99 != 0 {
				v160 = l1
			} else {
				v160 = l3
			}
			v162 = v104 & int64(281474976710655)
			if v109 != 0 {
				v203 = v160
				v205 = v109
				v206 = v162
			} else {
				v164 = v16 + int32(80)
				v166 = base.B2i32(v162 == int64(0))
				if v162 == int64(0) {
					v167 = v160
				} else {
					v167 = v162
				}
				if v162 == int64(0) {
					v171 = int64(64)
				} else {
					v171 = int64(0)
				}
				v173 = base.I32_wrap_i64(base.I64_clz(v167) + v171)
				v175 = v173 - int32(15)
				if v175&int32(64) != 0 {
					v194 = int64(0)
					v195 = v160 << (uint(base.I64_extend_i32_u(v175+int32(-64))) % 64)
				} else {
					if v175 == int32(0) {
						v194 = v160
						v195 = v162
					} else {
						v186 = base.I64_extend_i32_u(v175)
						v194 = v160 << (uint(v186) % 64)
						v195 = v162<<(uint(v186)%64) | int64(base.Ui64(v160)>>(uint(base.I64_extend_i32_u(int32(64)-v175))%64))
					}
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8))) = v194
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 8))) = v195
				v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 8)))
				v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8)))
				v203 = v201
				v205 = int32(16) - v173
				v206 = v202
			}
			v207 = int64(3)
			v209 = int64(61)
			v213 = v206<<(uint(v207)%64) | int64(base.Ui64(v203)>>(uint(v209)%64)) | int64(2251799813685248)
			v220 = v203 << (uint(v207) % 64)
			if v158 == v205 {
				v289 = v213
				v290 = v220
			} else {
				v223 = v158 - v205
				if base.Ui32(int32(127)) < base.Ui32(v223) {
					v289 = int64(0)
					v290 = int64(1)
				} else {
					v229 = v16 - int32(-64)
					v231 = int32(128) - v223
					if v231&int32(64) != 0 {
						v250 = int64(0)
						v251 = v220 << (uint(base.I64_extend_i32_u(v231+int32(-64))) % 64)
					} else {
						if v231 == int32(0) {
							v250 = v220
							v251 = v213
						} else {
							v242 = base.I64_extend_i32_u(v231)
							v250 = v220 << (uint(v242) % 64)
							v251 = v213<<(uint(v242)%64) | int64(base.Ui64(v220)>>(uint(base.I64_extend_i32_u(int32(64)-v231))%64))
						}
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8))) = v250
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 8))) = v251
					v256 = v16 + int32(48)
					if v223&int32(64) != 0 {
						v275 = int64(base.Ui64(v213) >> (uint(base.I64_extend_i32_u(v223+int32(-64))) % 64))
						v276 = int64(0)
					} else {
						if v223 == int32(0) {
							v275 = v220
							v276 = v213
						} else {
							v271 = base.I64_extend_i32_u(v223)
							v275 = v213<<(uint(base.I64_extend_i32_u(int32(64)-v223))%64) | int64(base.Ui64(v220)>>(uint(v271)%64))
							v276 = int64(base.Ui64(v213) >> (uint(v271) % 64))
						}
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 8))) = v275
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 8))) = v276
					v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8)))
					v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8)))
					v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
					v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8)))
					v289 = v288
					v290 = v280 | base.I64_extend_i32_u(base.B2i32(v281|v282 != int64(0)))
				}
			}
			v293 = v157<<(uint(v207)%64) | int64(base.Ui64(v159)>>(uint(v209)%64)) | int64(2251799813685248)
			v295 = v159 << (uint(int64(3)) % 64)
			if l2^l4 < int64(0) {
				v298 = int64(0)
				if v290^v295|(v289^v293) == v298 {
					v490 = v298
					v491 = v298
				} else {
					v305 = v295 - v290
					v309 = v293 - v289 - base.I64_extend_i32_u(base.B2i32(base.Ui64(v295) < base.Ui64(v290)))
					if base.Ui64(int64(2251799813685247)) < base.Ui64(v309) {
						v372 = v305
						v374 = v309
						v375 = v158
					} else {
						v313 = v16 + int32(32)
						v315 = base.B2i32(v309 == int64(0))
						if v309 == int64(0) {
							v316 = v305
						} else {
							v316 = v309
						}
						if v309 == int64(0) {
							v320 = int64(64)
						} else {
							v320 = int64(0)
						}
						v324 = base.I32_wrap_i64(base.I64_clz(v316)+v320) - int32(12)
						if v324&int32(64) != 0 {
							v343 = int64(0)
							v344 = v305 << (uint(base.I64_extend_i32_u(v324+int32(-64))) % 64)
						} else {
							if v324 == int32(0) {
								v343 = v305
								v344 = v309
							} else {
								v335 = base.I64_extend_i32_u(v324)
								v343 = v305 << (uint(v335) % 64)
								v344 = v309<<(uint(v335)%64) | int64(base.Ui64(v305)>>(uint(base.I64_extend_i32_u(int32(64)-v324))%64))
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 8))) = v343
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 8))) = v344
						v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
						v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
						v372 = v350
						v374 = v349
						v375 = v158 - v324
					}
					v378 = v101 & int64(-9223372036854775807-1)
					if int32(32767) <= v375 {
						v490 = int64(0)
						v491 = v378 | int64(9223090561878065152)
					} else {
						v384 = int32(0)
						if v384 < v375 {
							v448 = v372
							v449 = v374
							v450 = v375
						} else {
							v388 = v16 + int32(16)
							v390 = v375 + int32(127)
							if v390&int32(64) != 0 {
								v409 = int64(0)
								v410 = v372 << (uint(base.I64_extend_i32_u(v375+int32(63))) % 64)
							} else {
								if v390 == int32(0) {
									v409 = v372
									v410 = v374
								} else {
									v401 = base.I64_extend_i32_u(v390)
									v409 = v372 << (uint(v401) % 64)
									v410 = v374<<(uint(v401)%64) | int64(base.Ui64(v372)>>(uint(base.I64_extend_i32_u(int32(64)-v390))%64))
								}
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 8))) = v409
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 8))) = v410
							v415 = int32(1) - v375
							if v415&int32(64) != 0 {
								v434 = int64(base.Ui64(v374) >> (uint(base.I64_extend_i32_u(v415+int32(-64))) % 64))
								v435 = int64(0)
							} else {
								if v415 == int32(0) {
									v434 = v372
									v435 = v374
								} else {
									v430 = base.I64_extend_i32_u(v415)
									v434 = v374<<(uint(base.I64_extend_i32_u(int32(64)-v415))%64) | int64(base.Ui64(v372)>>(uint(v430)%64))
									v435 = int64(base.Ui64(v374) >> (uint(v430) % 64))
								}
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v434
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v435
							v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
							v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
							v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
							v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
							v448 = v439 | base.I64_extend_i32_u(base.B2i32(v440|v441 != int64(0)))
							v449 = v447
							v450 = v384
						}
						v453 = int64(3)
						v455 = v449<<(uint(int64(61))%64) | int64(base.Ui64(v448)>>(uint(v453)%64))
						v464 = int64(base.Ui64(v449)>>(uint(v453)%64))&int64(281474976710655) | base.I64_extend_i32_u(v450)<<(uint(int64(48))%64) | v378
						v467 = base.I32_wrap_i64(v448) & int32(7)
						if v467 != int32(4) {
							v473 = v455 + base.I64_extend_i32_u(base.B2i32(base.Ui32(int32(4)) < base.Ui32(v467)))
							v476 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v473) < base.Ui64(v455)))
							if v467 == int32(0) {
								v490 = v473
								v491 = v476
							} else {
								v485 = v473
								v486 = v476
								v490 = v485
								v491 = v486
							}
						} else {
							v479 = v455 + v455&int64(1)
							v485 = v479
							v486 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v479) < base.Ui64(v455)))
							v490 = v485
							v491 = v486
						}
					}
				}
			} else {
				v351 = v290 + v295
				v355 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v351) < base.Ui64(v290))) + (v289 + v293)
				if v355&int64(4503599627370496) == int64(0) {
					v372 = v351
					v374 = v355
					v375 = v158
				} else {
					v360 = int64(1)
					v372 = v290&v360 | (v355<<(uint(int64(63))%64) | int64(base.Ui64(v351)>>(uint(v360)%64)))
					v374 = int64(base.Ui64(v355) >> (uint(v360) % 64))
					v375 = v158 + int32(1)
				}
				v378 = v101 & int64(-9223372036854775807-1)
				if int32(32767) <= v375 {
					v490 = int64(0)
					v491 = v378 | int64(9223090561878065152)
				} else {
					v384 = int32(0)
					if v384 < v375 {
						v448 = v372
						v449 = v374
						v450 = v375
					} else {
						v388 = v16 + int32(16)
						v390 = v375 + int32(127)
						if v390&int32(64) != 0 {
							v409 = int64(0)
							v410 = v372 << (uint(base.I64_extend_i32_u(v375+int32(63))) % 64)
						} else {
							if v390 == int32(0) {
								v409 = v372
								v410 = v374
							} else {
								v401 = base.I64_extend_i32_u(v390)
								v409 = v372 << (uint(v401) % 64)
								v410 = v374<<(uint(v401)%64) | int64(base.Ui64(v372)>>(uint(base.I64_extend_i32_u(int32(64)-v390))%64))
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 8))) = v409
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 8))) = v410
						v415 = int32(1) - v375
						if v415&int32(64) != 0 {
							v434 = int64(base.Ui64(v374) >> (uint(base.I64_extend_i32_u(v415+int32(-64))) % 64))
							v435 = int64(0)
						} else {
							if v415 == int32(0) {
								v434 = v372
								v435 = v374
							} else {
								v430 = base.I64_extend_i32_u(v415)
								v434 = v374<<(uint(base.I64_extend_i32_u(int32(64)-v415))%64) | int64(base.Ui64(v372)>>(uint(v430)%64))
								v435 = int64(base.Ui64(v374) >> (uint(v430) % 64))
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v434
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v435
						v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
						v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
						v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
						v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
						v448 = v439 | base.I64_extend_i32_u(base.B2i32(v440|v441 != int64(0)))
						v449 = v447
						v450 = v384
					}
					v453 = int64(3)
					v455 = v449<<(uint(int64(61))%64) | int64(base.Ui64(v448)>>(uint(v453)%64))
					v464 = int64(base.Ui64(v449)>>(uint(v453)%64))&int64(281474976710655) | base.I64_extend_i32_u(v450)<<(uint(int64(48))%64) | v378
					v467 = base.I32_wrap_i64(v448) & int32(7)
					if v467 != int32(4) {
						v473 = v455 + base.I64_extend_i32_u(base.B2i32(base.Ui32(int32(4)) < base.Ui32(v467)))
						v476 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v473) < base.Ui64(v455)))
						if v467 == int32(0) {
							v490 = v473
							v491 = v476
						} else {
							v485 = v473
							v486 = v476
							v490 = v485
							v491 = v486
						}
					} else {
						v479 = v455 + v455&int64(1)
						v485 = v479
						v486 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v479) < base.Ui64(v455)))
						v490 = v485
						v491 = v486
					}
				}
			}
		} else {
			v43 = int64(9223090561878065152)
			if v23 == v43 {
				v47 = v21
			} else {
				v47 = base.B2i32(base.Ui64(v23) < base.Ui64(v43))
			}
			if v47 == int32(0) {
				v490 = l1
				v491 = l2 | int64(140737488355328)
			} else {
				v54 = int64(9223090561878065152)
				if v19 == v54 {
					v58 = base.B2i32(l3 == int64(0))
				} else {
					v58 = base.B2i32(base.Ui64(v19) < base.Ui64(v54))
				}
				if v58 == int32(0) {
					v490 = l3
					v491 = l4 | int64(140737488355328)
				} else {
					if l1|(v23^int64(9223090561878065152)) == int64(0) {
						v75 = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == int64(0))
						if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == int64(0) {
							v76 = int64(9223231299366420480)
						} else {
							v76 = l2
						}
						if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == int64(0) {
							v78 = int64(0)
						} else {
							v78 = l1
						}
						v490 = v78
						v491 = v76
					} else {
						if l3|(v19^int64(9223090561878065152)) == int64(0) {
							v490 = l3
							v491 = l4
						} else {
							if l1|v23 == int64(0) {
								if l3|v19 != int64(0) {
									v490 = l3
									v491 = l4
								} else {
									v490 = l1 & l3
									v491 = l2 & l4
								}
							} else {
								if l3|v19 != int64(0) {
									if v23 == v19 {
										v99 = base.B2i32(base.Ui64(l1) < base.Ui64(l3))
									} else {
										v99 = base.B2i32(base.Ui64(v23) < base.Ui64(v19))
									}
									if v99 != 0 {
										v100 = l3
									} else {
										v100 = l1
									}
									if v99 != 0 {
										v101 = l4
									} else {
										v101 = l2
									}
									v103 = v101 & int64(281474976710655)
									if v99 != 0 {
										v104 = l2
									} else {
										v104 = l4
									}
									v105 = int64(48)
									v108 = int32(32767)
									v109 = base.I32_wrap_i64(int64(base.Ui64(v104)>>(uint(v105)%64))) & v108
									v114 = base.I32_wrap_i64(int64(base.Ui64(v101)>>(uint(v105)%64))) & v108
									if v114 == int32(0) {
										v118 = v16 + int32(96)
										v120 = base.B2i32(v103 == int64(0))
										if v103 == int64(0) {
											v121 = v100
										} else {
											v121 = v103
										}
										if v103 == int64(0) {
											v125 = int64(64)
										} else {
											v125 = int64(0)
										}
										v127 = base.I32_wrap_i64(base.I64_clz(v121) + v125)
										v129 = v127 - int32(15)
										if v129&int32(64) != 0 {
											v148 = int64(0)
											v149 = v100 << (uint(base.I64_extend_i32_u(v129+int32(-64))) % 64)
										} else {
											if v129 == int32(0) {
												v148 = v100
												v149 = v103
											} else {
												v140 = base.I64_extend_i32_u(v129)
												v148 = v100 << (uint(v140) % 64)
												v149 = v103<<(uint(v140)%64) | int64(base.Ui64(v100)>>(uint(base.I64_extend_i32_u(int32(64)-v129))%64))
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = v148
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8))) = v149
										v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
										v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 8)))
										v157 = v156
										v158 = int32(16) - v127
										v159 = v155
									} else {
										v157 = v103
										v158 = v114
										v159 = v100
									}
									if v99 != 0 {
										v160 = l1
									} else {
										v160 = l3
									}
									v162 = v104 & int64(281474976710655)
									if v109 != 0 {
										v203 = v160
										v205 = v109
										v206 = v162
									} else {
										v164 = v16 + int32(80)
										v166 = base.B2i32(v162 == int64(0))
										if v162 == int64(0) {
											v167 = v160
										} else {
											v167 = v162
										}
										if v162 == int64(0) {
											v171 = int64(64)
										} else {
											v171 = int64(0)
										}
										v173 = base.I32_wrap_i64(base.I64_clz(v167) + v171)
										v175 = v173 - int32(15)
										if v175&int32(64) != 0 {
											v194 = int64(0)
											v195 = v160 << (uint(base.I64_extend_i32_u(v175+int32(-64))) % 64)
										} else {
											if v175 == int32(0) {
												v194 = v160
												v195 = v162
											} else {
												v186 = base.I64_extend_i32_u(v175)
												v194 = v160 << (uint(v186) % 64)
												v195 = v162<<(uint(v186)%64) | int64(base.Ui64(v160)>>(uint(base.I64_extend_i32_u(int32(64)-v175))%64))
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8))) = v194
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 8))) = v195
										v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 8)))
										v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8)))
										v203 = v201
										v205 = int32(16) - v173
										v206 = v202
									}
									v207 = int64(3)
									v209 = int64(61)
									v213 = v206<<(uint(v207)%64) | int64(base.Ui64(v203)>>(uint(v209)%64)) | int64(2251799813685248)
									v220 = v203 << (uint(v207) % 64)
									if v158 == v205 {
										v289 = v213
										v290 = v220
									} else {
										v223 = v158 - v205
										if base.Ui32(int32(127)) < base.Ui32(v223) {
											v289 = int64(0)
											v290 = int64(1)
										} else {
											v229 = v16 - int32(-64)
											v231 = int32(128) - v223
											if v231&int32(64) != 0 {
												v250 = int64(0)
												v251 = v220 << (uint(base.I64_extend_i32_u(v231+int32(-64))) % 64)
											} else {
												if v231 == int32(0) {
													v250 = v220
													v251 = v213
												} else {
													v242 = base.I64_extend_i32_u(v231)
													v250 = v220 << (uint(v242) % 64)
													v251 = v213<<(uint(v242)%64) | int64(base.Ui64(v220)>>(uint(base.I64_extend_i32_u(int32(64)-v231))%64))
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8))) = v250
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 8))) = v251
											v256 = v16 + int32(48)
											if v223&int32(64) != 0 {
												v275 = int64(base.Ui64(v213) >> (uint(base.I64_extend_i32_u(v223+int32(-64))) % 64))
												v276 = int64(0)
											} else {
												if v223 == int32(0) {
													v275 = v220
													v276 = v213
												} else {
													v271 = base.I64_extend_i32_u(v223)
													v275 = v213<<(uint(base.I64_extend_i32_u(int32(64)-v223))%64) | int64(base.Ui64(v220)>>(uint(v271)%64))
													v276 = int64(base.Ui64(v213) >> (uint(v271) % 64))
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 8))) = v275
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 8))) = v276
											v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8)))
											v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8)))
											v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
											v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8)))
											v289 = v288
											v290 = v280 | base.I64_extend_i32_u(base.B2i32(v281|v282 != int64(0)))
										}
									}
									v293 = v157<<(uint(v207)%64) | int64(base.Ui64(v159)>>(uint(v209)%64)) | int64(2251799813685248)
									v295 = v159 << (uint(int64(3)) % 64)
									if l2^l4 < int64(0) {
										v298 = int64(0)
										if v290^v295|(v289^v293) == v298 {
											v490 = v298
											v491 = v298
										} else {
											v305 = v295 - v290
											v309 = v293 - v289 - base.I64_extend_i32_u(base.B2i32(base.Ui64(v295) < base.Ui64(v290)))
											if base.Ui64(int64(2251799813685247)) < base.Ui64(v309) {
												v372 = v305
												v374 = v309
												v375 = v158
											} else {
												v313 = v16 + int32(32)
												v315 = base.B2i32(v309 == int64(0))
												if v309 == int64(0) {
													v316 = v305
												} else {
													v316 = v309
												}
												if v309 == int64(0) {
													v320 = int64(64)
												} else {
													v320 = int64(0)
												}
												v324 = base.I32_wrap_i64(base.I64_clz(v316)+v320) - int32(12)
												if v324&int32(64) != 0 {
													v343 = int64(0)
													v344 = v305 << (uint(base.I64_extend_i32_u(v324+int32(-64))) % 64)
												} else {
													if v324 == int32(0) {
														v343 = v305
														v344 = v309
													} else {
														v335 = base.I64_extend_i32_u(v324)
														v343 = v305 << (uint(v335) % 64)
														v344 = v309<<(uint(v335)%64) | int64(base.Ui64(v305)>>(uint(base.I64_extend_i32_u(int32(64)-v324))%64))
													}
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 8))) = v343
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 8))) = v344
												v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
												v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
												v372 = v350
												v374 = v349
												v375 = v158 - v324
											}
											v378 = v101 & int64(-9223372036854775807-1)
											if int32(32767) <= v375 {
												v490 = int64(0)
												v491 = v378 | int64(9223090561878065152)
											} else {
												v384 = int32(0)
												if v384 < v375 {
													v448 = v372
													v449 = v374
													v450 = v375
												} else {
													v388 = v16 + int32(16)
													v390 = v375 + int32(127)
													if v390&int32(64) != 0 {
														v409 = int64(0)
														v410 = v372 << (uint(base.I64_extend_i32_u(v375+int32(63))) % 64)
													} else {
														if v390 == int32(0) {
															v409 = v372
															v410 = v374
														} else {
															v401 = base.I64_extend_i32_u(v390)
															v409 = v372 << (uint(v401) % 64)
															v410 = v374<<(uint(v401)%64) | int64(base.Ui64(v372)>>(uint(base.I64_extend_i32_u(int32(64)-v390))%64))
														}
													}
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 8))) = v409
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 8))) = v410
													v415 = int32(1) - v375
													if v415&int32(64) != 0 {
														v434 = int64(base.Ui64(v374) >> (uint(base.I64_extend_i32_u(v415+int32(-64))) % 64))
														v435 = int64(0)
													} else {
														if v415 == int32(0) {
															v434 = v372
															v435 = v374
														} else {
															v430 = base.I64_extend_i32_u(v415)
															v434 = v374<<(uint(base.I64_extend_i32_u(int32(64)-v415))%64) | int64(base.Ui64(v372)>>(uint(v430)%64))
															v435 = int64(base.Ui64(v374) >> (uint(v430) % 64))
														}
													}
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v434
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v435
													v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
													v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
													v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
													v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
													v448 = v439 | base.I64_extend_i32_u(base.B2i32(v440|v441 != int64(0)))
													v449 = v447
													v450 = v384
												}
												v453 = int64(3)
												v455 = v449<<(uint(int64(61))%64) | int64(base.Ui64(v448)>>(uint(v453)%64))
												v464 = int64(base.Ui64(v449)>>(uint(v453)%64))&int64(281474976710655) | base.I64_extend_i32_u(v450)<<(uint(int64(48))%64) | v378
												v467 = base.I32_wrap_i64(v448) & int32(7)
												if v467 != int32(4) {
													v473 = v455 + base.I64_extend_i32_u(base.B2i32(base.Ui32(int32(4)) < base.Ui32(v467)))
													v476 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v473) < base.Ui64(v455)))
													if v467 == int32(0) {
														v490 = v473
														v491 = v476
													} else {
														v485 = v473
														v486 = v476
														v490 = v485
														v491 = v486
													}
												} else {
													v479 = v455 + v455&int64(1)
													v485 = v479
													v486 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v479) < base.Ui64(v455)))
													v490 = v485
													v491 = v486
												}
											}
										}
									} else {
										v351 = v290 + v295
										v355 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v351) < base.Ui64(v290))) + (v289 + v293)
										if v355&int64(4503599627370496) == int64(0) {
											v372 = v351
											v374 = v355
											v375 = v158
										} else {
											v360 = int64(1)
											v372 = v290&v360 | (v355<<(uint(int64(63))%64) | int64(base.Ui64(v351)>>(uint(v360)%64)))
											v374 = int64(base.Ui64(v355) >> (uint(v360) % 64))
											v375 = v158 + int32(1)
										}
										v378 = v101 & int64(-9223372036854775807-1)
										if int32(32767) <= v375 {
											v490 = int64(0)
											v491 = v378 | int64(9223090561878065152)
										} else {
											v384 = int32(0)
											if v384 < v375 {
												v448 = v372
												v449 = v374
												v450 = v375
											} else {
												v388 = v16 + int32(16)
												v390 = v375 + int32(127)
												if v390&int32(64) != 0 {
													v409 = int64(0)
													v410 = v372 << (uint(base.I64_extend_i32_u(v375+int32(63))) % 64)
												} else {
													if v390 == int32(0) {
														v409 = v372
														v410 = v374
													} else {
														v401 = base.I64_extend_i32_u(v390)
														v409 = v372 << (uint(v401) % 64)
														v410 = v374<<(uint(v401)%64) | int64(base.Ui64(v372)>>(uint(base.I64_extend_i32_u(int32(64)-v390))%64))
													}
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 8))) = v409
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 8))) = v410
												v415 = int32(1) - v375
												if v415&int32(64) != 0 {
													v434 = int64(base.Ui64(v374) >> (uint(base.I64_extend_i32_u(v415+int32(-64))) % 64))
													v435 = int64(0)
												} else {
													if v415 == int32(0) {
														v434 = v372
														v435 = v374
													} else {
														v430 = base.I64_extend_i32_u(v415)
														v434 = v374<<(uint(base.I64_extend_i32_u(int32(64)-v415))%64) | int64(base.Ui64(v372)>>(uint(v430)%64))
														v435 = int64(base.Ui64(v374) >> (uint(v430) % 64))
													}
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v434
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v435
												v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
												v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
												v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
												v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
												v448 = v439 | base.I64_extend_i32_u(base.B2i32(v440|v441 != int64(0)))
												v449 = v447
												v450 = v384
											}
											v453 = int64(3)
											v455 = v449<<(uint(int64(61))%64) | int64(base.Ui64(v448)>>(uint(v453)%64))
											v464 = int64(base.Ui64(v449)>>(uint(v453)%64))&int64(281474976710655) | base.I64_extend_i32_u(v450)<<(uint(int64(48))%64) | v378
											v467 = base.I32_wrap_i64(v448) & int32(7)
											if v467 != int32(4) {
												v473 = v455 + base.I64_extend_i32_u(base.B2i32(base.Ui32(int32(4)) < base.Ui32(v467)))
												v476 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v473) < base.Ui64(v455)))
												if v467 == int32(0) {
													v490 = v473
													v491 = v476
												} else {
													v485 = v473
													v486 = v476
													v490 = v485
													v491 = v486
												}
											} else {
												v479 = v455 + v455&int64(1)
												v485 = v479
												v486 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v479) < base.Ui64(v455)))
												v490 = v485
												v491 = v486
											}
										}
									}
								} else {
									v490 = l1
									v491 = l2
								}
							}
						}
					}
				}
			}
		}
	} else {
		v43 = int64(9223090561878065152)
		if v23 == v43 {
			v47 = v21
		} else {
			v47 = base.B2i32(base.Ui64(v23) < base.Ui64(v43))
		}
		if v47 == int32(0) {
			v490 = l1
			v491 = l2 | int64(140737488355328)
		} else {
			v54 = int64(9223090561878065152)
			if v19 == v54 {
				v58 = base.B2i32(l3 == int64(0))
			} else {
				v58 = base.B2i32(base.Ui64(v19) < base.Ui64(v54))
			}
			if v58 == int32(0) {
				v490 = l3
				v491 = l4 | int64(140737488355328)
			} else {
				if l1|(v23^int64(9223090561878065152)) == int64(0) {
					v75 = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == int64(0))
					if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == int64(0) {
						v76 = int64(9223231299366420480)
					} else {
						v76 = l2
					}
					if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == int64(0) {
						v78 = int64(0)
					} else {
						v78 = l1
					}
					v490 = v78
					v491 = v76
				} else {
					if l3|(v19^int64(9223090561878065152)) == int64(0) {
						v490 = l3
						v491 = l4
					} else {
						if l1|v23 == int64(0) {
							if l3|v19 != int64(0) {
								v490 = l3
								v491 = l4
							} else {
								v490 = l1 & l3
								v491 = l2 & l4
							}
						} else {
							if l3|v19 != int64(0) {
								if v23 == v19 {
									v99 = base.B2i32(base.Ui64(l1) < base.Ui64(l3))
								} else {
									v99 = base.B2i32(base.Ui64(v23) < base.Ui64(v19))
								}
								if v99 != 0 {
									v100 = l3
								} else {
									v100 = l1
								}
								if v99 != 0 {
									v101 = l4
								} else {
									v101 = l2
								}
								v103 = v101 & int64(281474976710655)
								if v99 != 0 {
									v104 = l2
								} else {
									v104 = l4
								}
								v105 = int64(48)
								v108 = int32(32767)
								v109 = base.I32_wrap_i64(int64(base.Ui64(v104)>>(uint(v105)%64))) & v108
								v114 = base.I32_wrap_i64(int64(base.Ui64(v101)>>(uint(v105)%64))) & v108
								if v114 == int32(0) {
									v118 = v16 + int32(96)
									v120 = base.B2i32(v103 == int64(0))
									if v103 == int64(0) {
										v121 = v100
									} else {
										v121 = v103
									}
									if v103 == int64(0) {
										v125 = int64(64)
									} else {
										v125 = int64(0)
									}
									v127 = base.I32_wrap_i64(base.I64_clz(v121) + v125)
									v129 = v127 - int32(15)
									if v129&int32(64) != 0 {
										v148 = int64(0)
										v149 = v100 << (uint(base.I64_extend_i32_u(v129+int32(-64))) % 64)
									} else {
										if v129 == int32(0) {
											v148 = v100
											v149 = v103
										} else {
											v140 = base.I64_extend_i32_u(v129)
											v148 = v100 << (uint(v140) % 64)
											v149 = v103<<(uint(v140)%64) | int64(base.Ui64(v100)>>(uint(base.I64_extend_i32_u(int32(64)-v129))%64))
										}
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = v148
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8))) = v149
									v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
									v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 8)))
									v157 = v156
									v158 = int32(16) - v127
									v159 = v155
								} else {
									v157 = v103
									v158 = v114
									v159 = v100
								}
								if v99 != 0 {
									v160 = l1
								} else {
									v160 = l3
								}
								v162 = v104 & int64(281474976710655)
								if v109 != 0 {
									v203 = v160
									v205 = v109
									v206 = v162
								} else {
									v164 = v16 + int32(80)
									v166 = base.B2i32(v162 == int64(0))
									if v162 == int64(0) {
										v167 = v160
									} else {
										v167 = v162
									}
									if v162 == int64(0) {
										v171 = int64(64)
									} else {
										v171 = int64(0)
									}
									v173 = base.I32_wrap_i64(base.I64_clz(v167) + v171)
									v175 = v173 - int32(15)
									if v175&int32(64) != 0 {
										v194 = int64(0)
										v195 = v160 << (uint(base.I64_extend_i32_u(v175+int32(-64))) % 64)
									} else {
										if v175 == int32(0) {
											v194 = v160
											v195 = v162
										} else {
											v186 = base.I64_extend_i32_u(v175)
											v194 = v160 << (uint(v186) % 64)
											v195 = v162<<(uint(v186)%64) | int64(base.Ui64(v160)>>(uint(base.I64_extend_i32_u(int32(64)-v175))%64))
										}
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8))) = v194
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 8))) = v195
									v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 8)))
									v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8)))
									v203 = v201
									v205 = int32(16) - v173
									v206 = v202
								}
								v207 = int64(3)
								v209 = int64(61)
								v213 = v206<<(uint(v207)%64) | int64(base.Ui64(v203)>>(uint(v209)%64)) | int64(2251799813685248)
								v220 = v203 << (uint(v207) % 64)
								if v158 == v205 {
									v289 = v213
									v290 = v220
								} else {
									v223 = v158 - v205
									if base.Ui32(int32(127)) < base.Ui32(v223) {
										v289 = int64(0)
										v290 = int64(1)
									} else {
										v229 = v16 - int32(-64)
										v231 = int32(128) - v223
										if v231&int32(64) != 0 {
											v250 = int64(0)
											v251 = v220 << (uint(base.I64_extend_i32_u(v231+int32(-64))) % 64)
										} else {
											if v231 == int32(0) {
												v250 = v220
												v251 = v213
											} else {
												v242 = base.I64_extend_i32_u(v231)
												v250 = v220 << (uint(v242) % 64)
												v251 = v213<<(uint(v242)%64) | int64(base.Ui64(v220)>>(uint(base.I64_extend_i32_u(int32(64)-v231))%64))
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8))) = v250
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 8))) = v251
										v256 = v16 + int32(48)
										if v223&int32(64) != 0 {
											v275 = int64(base.Ui64(v213) >> (uint(base.I64_extend_i32_u(v223+int32(-64))) % 64))
											v276 = int64(0)
										} else {
											if v223 == int32(0) {
												v275 = v220
												v276 = v213
											} else {
												v271 = base.I64_extend_i32_u(v223)
												v275 = v213<<(uint(base.I64_extend_i32_u(int32(64)-v223))%64) | int64(base.Ui64(v220)>>(uint(v271)%64))
												v276 = int64(base.Ui64(v213) >> (uint(v271) % 64))
											}
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 8))) = v275
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 8))) = v276
										v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8)))
										v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8)))
										v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
										v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8)))
										v289 = v288
										v290 = v280 | base.I64_extend_i32_u(base.B2i32(v281|v282 != int64(0)))
									}
								}
								v293 = v157<<(uint(v207)%64) | int64(base.Ui64(v159)>>(uint(v209)%64)) | int64(2251799813685248)
								v295 = v159 << (uint(int64(3)) % 64)
								if l2^l4 < int64(0) {
									v298 = int64(0)
									if v290^v295|(v289^v293) == v298 {
										v490 = v298
										v491 = v298
									} else {
										v305 = v295 - v290
										v309 = v293 - v289 - base.I64_extend_i32_u(base.B2i32(base.Ui64(v295) < base.Ui64(v290)))
										if base.Ui64(int64(2251799813685247)) < base.Ui64(v309) {
											v372 = v305
											v374 = v309
											v375 = v158
										} else {
											v313 = v16 + int32(32)
											v315 = base.B2i32(v309 == int64(0))
											if v309 == int64(0) {
												v316 = v305
											} else {
												v316 = v309
											}
											if v309 == int64(0) {
												v320 = int64(64)
											} else {
												v320 = int64(0)
											}
											v324 = base.I32_wrap_i64(base.I64_clz(v316)+v320) - int32(12)
											if v324&int32(64) != 0 {
												v343 = int64(0)
												v344 = v305 << (uint(base.I64_extend_i32_u(v324+int32(-64))) % 64)
											} else {
												if v324 == int32(0) {
													v343 = v305
													v344 = v309
												} else {
													v335 = base.I64_extend_i32_u(v324)
													v343 = v305 << (uint(v335) % 64)
													v344 = v309<<(uint(v335)%64) | int64(base.Ui64(v305)>>(uint(base.I64_extend_i32_u(int32(64)-v324))%64))
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 8))) = v343
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 8))) = v344
											v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
											v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
											v372 = v350
											v374 = v349
											v375 = v158 - v324
										}
										v378 = v101 & int64(-9223372036854775807-1)
										if int32(32767) <= v375 {
											v490 = int64(0)
											v491 = v378 | int64(9223090561878065152)
										} else {
											v384 = int32(0)
											if v384 < v375 {
												v448 = v372
												v449 = v374
												v450 = v375
											} else {
												v388 = v16 + int32(16)
												v390 = v375 + int32(127)
												if v390&int32(64) != 0 {
													v409 = int64(0)
													v410 = v372 << (uint(base.I64_extend_i32_u(v375+int32(63))) % 64)
												} else {
													if v390 == int32(0) {
														v409 = v372
														v410 = v374
													} else {
														v401 = base.I64_extend_i32_u(v390)
														v409 = v372 << (uint(v401) % 64)
														v410 = v374<<(uint(v401)%64) | int64(base.Ui64(v372)>>(uint(base.I64_extend_i32_u(int32(64)-v390))%64))
													}
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 8))) = v409
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 8))) = v410
												v415 = int32(1) - v375
												if v415&int32(64) != 0 {
													v434 = int64(base.Ui64(v374) >> (uint(base.I64_extend_i32_u(v415+int32(-64))) % 64))
													v435 = int64(0)
												} else {
													if v415 == int32(0) {
														v434 = v372
														v435 = v374
													} else {
														v430 = base.I64_extend_i32_u(v415)
														v434 = v374<<(uint(base.I64_extend_i32_u(int32(64)-v415))%64) | int64(base.Ui64(v372)>>(uint(v430)%64))
														v435 = int64(base.Ui64(v374) >> (uint(v430) % 64))
													}
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v434
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v435
												v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
												v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
												v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
												v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
												v448 = v439 | base.I64_extend_i32_u(base.B2i32(v440|v441 != int64(0)))
												v449 = v447
												v450 = v384
											}
											v453 = int64(3)
											v455 = v449<<(uint(int64(61))%64) | int64(base.Ui64(v448)>>(uint(v453)%64))
											v464 = int64(base.Ui64(v449)>>(uint(v453)%64))&int64(281474976710655) | base.I64_extend_i32_u(v450)<<(uint(int64(48))%64) | v378
											v467 = base.I32_wrap_i64(v448) & int32(7)
											if v467 != int32(4) {
												v473 = v455 + base.I64_extend_i32_u(base.B2i32(base.Ui32(int32(4)) < base.Ui32(v467)))
												v476 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v473) < base.Ui64(v455)))
												if v467 == int32(0) {
													v490 = v473
													v491 = v476
												} else {
													v485 = v473
													v486 = v476
													v490 = v485
													v491 = v486
												}
											} else {
												v479 = v455 + v455&int64(1)
												v485 = v479
												v486 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v479) < base.Ui64(v455)))
												v490 = v485
												v491 = v486
											}
										}
									}
								} else {
									v351 = v290 + v295
									v355 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v351) < base.Ui64(v290))) + (v289 + v293)
									if v355&int64(4503599627370496) == int64(0) {
										v372 = v351
										v374 = v355
										v375 = v158
									} else {
										v360 = int64(1)
										v372 = v290&v360 | (v355<<(uint(int64(63))%64) | int64(base.Ui64(v351)>>(uint(v360)%64)))
										v374 = int64(base.Ui64(v355) >> (uint(v360) % 64))
										v375 = v158 + int32(1)
									}
									v378 = v101 & int64(-9223372036854775807-1)
									if int32(32767) <= v375 {
										v490 = int64(0)
										v491 = v378 | int64(9223090561878065152)
									} else {
										v384 = int32(0)
										if v384 < v375 {
											v448 = v372
											v449 = v374
											v450 = v375
										} else {
											v388 = v16 + int32(16)
											v390 = v375 + int32(127)
											if v390&int32(64) != 0 {
												v409 = int64(0)
												v410 = v372 << (uint(base.I64_extend_i32_u(v375+int32(63))) % 64)
											} else {
												if v390 == int32(0) {
													v409 = v372
													v410 = v374
												} else {
													v401 = base.I64_extend_i32_u(v390)
													v409 = v372 << (uint(v401) % 64)
													v410 = v374<<(uint(v401)%64) | int64(base.Ui64(v372)>>(uint(base.I64_extend_i32_u(int32(64)-v390))%64))
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 8))) = v409
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 8, 8))) = v410
											v415 = int32(1) - v375
											if v415&int32(64) != 0 {
												v434 = int64(base.Ui64(v374) >> (uint(base.I64_extend_i32_u(v415+int32(-64))) % 64))
												v435 = int64(0)
											} else {
												if v415 == int32(0) {
													v434 = v372
													v435 = v374
												} else {
													v430 = base.I64_extend_i32_u(v415)
													v434 = v374<<(uint(base.I64_extend_i32_u(int32(64)-v415))%64) | int64(base.Ui64(v372)>>(uint(v430)%64))
													v435 = int64(base.Ui64(v374) >> (uint(v430) % 64))
												}
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v434
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v435
											v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
											v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
											v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
											v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
											v448 = v439 | base.I64_extend_i32_u(base.B2i32(v440|v441 != int64(0)))
											v449 = v447
											v450 = v384
										}
										v453 = int64(3)
										v455 = v449<<(uint(int64(61))%64) | int64(base.Ui64(v448)>>(uint(v453)%64))
										v464 = int64(base.Ui64(v449)>>(uint(v453)%64))&int64(281474976710655) | base.I64_extend_i32_u(v450)<<(uint(int64(48))%64) | v378
										v467 = base.I32_wrap_i64(v448) & int32(7)
										if v467 != int32(4) {
											v473 = v455 + base.I64_extend_i32_u(base.B2i32(base.Ui32(int32(4)) < base.Ui32(v467)))
											v476 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v473) < base.Ui64(v455)))
											if v467 == int32(0) {
												v490 = v473
												v491 = v476
											} else {
												v485 = v473
												v486 = v476
												v490 = v485
												v491 = v486
											}
										} else {
											v479 = v455 + v455&int64(1)
											v485 = v479
											v486 = v464 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v479) < base.Ui64(v455)))
											v490 = v485
											v491 = v486
										}
									}
								}
							} else {
								v490 = l1
								v491 = l2
							}
						}
					}
				}
			}
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v490
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v491
	m.G0 = v16 + int32(112)
	return
}
func F_addrcmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	return v3 - v4
}
func F_aria_get_capabilities(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v105 int64
	_ = v105
	var v142 int64
	_ = v142
	var v179 int64
	_ = v179
	var v216 int64
	_ = v216
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v277 int32
	_ = v277
	var v289 int32
	_ = v289
	var v301 int32
	_ = v301
	var v313 int32
	_ = v313
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v477 int64
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v650 int32
	_ = v650
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(4304)
	m.G0 = v11
	base.MemoryFill(m, l2, v4, int32(560))
	base.MemoryFill(m, v11, v4, int32(2152))
	v19 = int32(130)
	v23 = F_my_pread(m, l0, v11, int32(24), int64(0), int32(4))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(4304)
	return v650
L2:
	;
	return int32(0)
L3:
	;
	if v23 != 0 {
		v650 = v19
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545236, 0, 4)))
	if v27 != v29 {
		v650 = v19
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 5, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))))
	v33 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1356, 4))) = v31 | v32<<(uint(v33)%32)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 1))))
	v43 = v39 | v40<<(uint(v33)%32)
	v45 = F_my_malloc(m, v43, int32(16))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if v45 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v650 = int32(48)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v52 = F_my_pread(m, l0, v45, v43, int64(0), int32(4))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L2
	} else {
		goto L13
	}
L10:
	;
	v650 = int32(0)
	goto L1
L11:
	;
	F_my_free(m, v45)
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		goto L2
	} else {
		goto L59
	}
L12:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v631 == int32(0) {
		v650 = v628
		goto L1
	} else {
		goto L57
	}
L13:
	;
	if v52 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v56 = int32(8)
	v59 = v45 + v37<<(uint(v56)%32) + v38
	v61 = v11 + int32(784)
	base.Simd_p_fx399(m, v59, v61)
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 8)))
	v69 = int64(56)
	v71 = int64(65280)
	v73 = int64(40)
	v76 = int64(16711680)
	v78 = int64(24)
	v80 = int64(4278190080)
	v82 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8))) = v68<<(uint(v69)%64) | v68&v71<<(uint(v73)%64) | (v68&v76<<(uint(v78)%64) | v68&v80<<(uint(v82)%64)) | (int64(base.Ui64(v68)>>(uint(v82)%64))&v80 | int64(base.Ui64(v68)>>(uint(v78)%64))&v76 | (int64(base.Ui64(v68)>>(uint(v73)%64))&v71 | int64(base.Ui64(v68)>>(uint(v69)%64))))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8))) = v105<<(uint(v69)%64) | v105&v71<<(uint(v73)%64) | (v105&v76<<(uint(v78)%64) | v105&v80<<(uint(v82)%64)) | (int64(base.Ui64(v105)>>(uint(v82)%64))&v80 | int64(base.Ui64(v105)>>(uint(v78)%64))&v76 | (int64(base.Ui64(v105)>>(uint(v73)%64))&v71 | int64(base.Ui64(v105)>>(uint(v69)%64))))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 8))) = v142<<(uint(v69)%64) | v142&v71<<(uint(v73)%64) | (v142&v76<<(uint(v78)%64) | v142&v80<<(uint(v82)%64)) | (int64(base.Ui64(v142)>>(uint(v82)%64))&v80 | int64(base.Ui64(v142)>>(uint(v78)%64))&v76 | (int64(base.Ui64(v142)>>(uint(v73)%64))&v71 | int64(base.Ui64(v142)>>(uint(v69)%64))))
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 8))) = v179<<(uint(v69)%64) | v179&v71<<(uint(v73)%64) | (v179&v76<<(uint(v78)%64) | v179&v80<<(uint(v82)%64)) | (int64(base.Ui64(v179)>>(uint(v82)%64))&v80 | int64(base.Ui64(v179)>>(uint(v78)%64))&v76 | (int64(base.Ui64(v179)>>(uint(v73)%64))&v71 | int64(base.Ui64(v179)>>(uint(v69)%64))))
	v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 8))) = v216<<(uint(v69)%64) | v216&v71<<(uint(v73)%64) | (v216&v76<<(uint(v78)%64) | v216&v80<<(uint(v82)%64)) | (int64(base.Ui64(v216)>>(uint(v82)%64))&v80 | int64(base.Ui64(v216)>>(uint(v78)%64))&v76 | (int64(base.Ui64(v216)>>(uint(v73)%64))&v71 | int64(base.Ui64(v216)>>(uint(v69)%64))))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 56, 4)))
	v254 = int32(16)
	v257 = int32(-16711936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 48, 4))) = int32(base.Ui32((v253^base.I32_rotr(v253, v254))&v257)>>(uint(v56)%32)) ^ base.I32_rotr(v253, v56)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 52, 4))) = int32(base.Ui32((v265^base.I32_rotr(v265, v254))&v257)>>(uint(v56)%32)) ^ base.I32_rotr(v265, v56)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 56, 4))) = int32(base.Ui32((v277^base.I32_rotr(v277, v254))&v257)>>(uint(v56)%32)) ^ base.I32_rotr(v277, v56)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 60, 4))) = int32(base.Ui32((v289^base.I32_rotr(v289, v254))&v257)>>(uint(v56)%32)) ^ base.I32_rotr(v289, v56)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 64, 4))) = int32(base.Ui32((v301^base.I32_rotr(v301, v254))&v257)>>(uint(v56)%32)) ^ base.I32_rotr(v301, v56)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4))) = int32(base.Ui32((v313^base.I32_rotr(v313, v254))&v257)>>(uint(v56)%32)) ^ base.I32_rotr(v313, v56)
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 81, 1))))
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 80, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 76, 4))) = v325 | v326<<(uint(v56)%32)
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 83, 1))))
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 82, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 80, 4))) = v331 | v332<<(uint(v56)%32)
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 85, 1))))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 84, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 84, 4))) = v337 | v338<<(uint(v56)%32)
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 87, 1))))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 86, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 88, 4))) = v343 | v344<<(uint(v56)%32)
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 89, 1))))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 88, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 92, 4))) = v349 | v350<<(uint(v56)%32)
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 91, 1))))
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 90, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 172, 4))) = v355 | v356<<(uint(v56)%32)
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 93, 1))))
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 92, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 128, 4))) = v361 | v362<<(uint(v56)%32)
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 95, 1))))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 94, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 124, 4))) = v367 | v368<<(uint(v56)%32)
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 97, 1))))
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 96, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 132, 4))) = v373 | v374<<(uint(v56)%32)
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 99, 1))))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 98, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 176, 4))) = v379 | v380<<(uint(v56)%32)
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 101, 1))))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 100, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 160, 4))) = v385 | v386<<(uint(v56)%32)
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 102, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 100, 4))) = v391
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 103, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 4))) = v393
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 104, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 108, 4))) = v395
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 105, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 112, 4))) = v397
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 106, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 208, 1))) = uint8(v399)
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 107, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 180, 4))) = v401
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 109, 1))))
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 108, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 120, 4))) = v403 | v404<<(uint(v56)%32)
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 111, 1))))
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 110, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 116, 4))) = v409 | v410<<(uint(v56)%32)
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 113, 1))))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 112, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 136, 4))) = v415 | v416<<(uint(v56)%32)
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 115, 1))))
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 114, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 140, 4))) = v421 | v422<<(uint(v56)%32)
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 117, 1))))
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 116, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 144, 4))) = v427 | v428<<(uint(v56)%32)
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 118, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 148, 4))) = v433
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 121, 1))))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 120, 1))))
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 119, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 4))) = v435 | v436<<(uint(v56)%32) | v440<<(uint(v254)%32)
	goto L17
L15:
	;
	goto L16
L16:
	;
	v618 = m.G1
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618+int32(368))), 0, 4)))
	goto L54
L17:
	;
	goto L20
L18:
	;
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 992, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 33, 1))) = uint8(v475)
	v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v477
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 944, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v479
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 22, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v481
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 856, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4))) = v483
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 964, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 1))) = uint8(v485)
	if v475 != 0 {
		goto L27
	} else {
		goto L28
	}
L19:
	;
	goto L18
L20:
	;
	v451 = l2 + int32(41)
	v452 = l1
	v453 = int32(511)
	goto L23
L22:
	;
	v469 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))) = uint8(v469)
	goto L19
L23:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v455)
	if v455 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	v459 = int32(1)
	v460 = v451 + v459
	v464 = v453 - v459
	if v464 != 0 {
		v451 = v460
		v452 = v452 + v459
		v453 = v464
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v489 = int32(17)
	goto L29
L28:
	;
	v489 = int32(4)
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v489
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 956, 1))))
	v492 = int32(1)
	v493 = v491 & v492
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 34, 1))) = uint8(v493)
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1356, 4)))
	v499 = int32(base.Ui32(v497) >> (uint(int32(11)) % 32))
	v500 = base.B2i32(v475 != int32(0)) & v499
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 35, 1))) = uint8(v500)
	v503 = v499 & v492
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 1))) = uint8(v503)
	if v493 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	F_my_free(m, v45)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L2
	} else {
		goto L53
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2132, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1164, 4))) = l1
	v508 = m.G0
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 1))))
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 1))))
	v511 = int32(8)
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 18, 1))))
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 19, 1))))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 860, 4)))
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 17, 1))))
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 1))))
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 1))))
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))))
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
	v546 = v514*int32(12) + v517<<(uint(int32(2))%32) + v521*int32(22) + (v525|v526<<(uint(v511)%32)+(v530|v531<<(uint(v511)%32)))*int32(18) + (v539 | v540<<(uint(v511)%32)) + int32(135)
	v547 = v509 | v510<<(uint(v511)%32) - v546
	if base.Ui32(int32(1025)) <= base.Ui32(v547) {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v594 = v481
	goto L33
L33:
	;
	if v594 == int32(3) {
		goto L49
	} else {
		goto L50
	}
L34:
	;
	m.G0 = v508
	if v574 != 0 {
		v615 = int32(192)
		goto L30
	} else {
		goto L44
	}
L35:
	;
	v574 = int32(1)
	goto L34
L36:
	;
	v550 = m.G1
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550+int32(368))), 0, 4)))
	goto L39
L37:
	;
	goto L38
L38:
	;
	v560 = v508 - (v547+int32(15))&int32(-16)
	m.G0 = v560
	v564 = F_my_pread(m, l0, v560, v547, base.I64_extend_i32_u(v546), int32(18))
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L2
	} else {
		goto L40
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 4))) = int32(130)
	goto L35
L40:
	;
	if v564 != 0 {
		goto L35
	} else {
		goto L41
	}
L41:
	;
	v566 = int32(0)
	v569 = F_ma_crypt_read(m, v11, v560, v566, int32(1))
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L2
	} else {
		goto L42
	}
L42:
	;
	if v569 != 0 {
		v574 = v566
		goto L34
	} else {
		goto L43
	}
L43:
	;
	goto L35
L44:
	;
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 992, 1))))
	if v580 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v582
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v581 + v584
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(4)
	v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 22, 1))))
	v594 = v589
	goto L33
L46:
	;
	v581 = int32(4)
	goto L48
L47:
	;
	v581 = int32(11)
	goto L48
L48:
	;
	goto L45
L49:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v598 = int32(4)
	v601 = base.I32_div_u_s(v597-v598, int32(6))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v601<<(uint(v598)%32) | int32(1)
	goto L11
L50:
	;
	goto L51
L51:
	;
	v607 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 35, 1))))
	if v607 == int32(0) {
		goto L11
	} else {
		goto L52
	}
L52:
	;
	v615 = int32(130)
	goto L30
L53:
	;
	v628 = v615
	goto L12
L54:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4)))
	F_my_free(m, v45)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L2
	} else {
		goto L55
	}
L55:
	;
	if v622 == int32(0) {
		goto L10
	} else {
		goto L56
	}
L56:
	;
	v628 = v622
	goto L12
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4284, 4))) = v631
	F_ma_crypt_free(m, v11+int32(2152))
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L2
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	v650 = v628
	goto L1
L59:
	;
	goto L10
}
func F_atan(m *base.Module, l0 float64) float64 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v13 int32
	_ = v13
	var v25 float64
	_ = v25
	var v56 float64
	_ = v56
	var v57 int32
	_ = v57
	var v58 float64
	_ = v58
	var v59 float64
	_ = v59
	var v73 float64
	_ = v73
	var v90 float64
	_ = v90
	var v98 int32
	_ = v98
	var v99 float64
	_ = v99
	var v102 float64
	_ = v102
	var v105 float64
	_ = v105
	var v109 float64
	_ = v109
	var v110 float64
	_ = v110
	v8 = base.I64_reinterpret_f64(l0)
	v13 = base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(int64(32))%64))) & int32(2147483647)
	if base.Ui32(int32(1141899264)) <= base.Ui32(v13) {
		if base.F64_ne(l0, l0) != 0 {
			v110 = l0
			return v110
		} else {
			return base.F64_copysign(float64(1.5707963267948966), l0)
		}
	} else {
		if base.Ui32(v13) <= base.Ui32(int32(1071382527)) {
			if base.Ui32(int32(1044381696)) <= base.Ui32(v13) {
				v56 = l0
				v57 = int32(-1)
				v58 = base.F64_mul(v56, v56)
				v59 = base.F64_mul(v58, v58)
				v73 = base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
				v90 = base.F64_mul(v58, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
				if base.Ui32(v13) <= base.Ui32(int32(1071382527)) {
					return base.F64_sub(v56, base.F64_mul(v56, base.F64_add(v73, v90)))
				} else {
					v98 = v57 << (uint(int32(3)) % 32)
					v99 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16356096, 8)))
					v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16356128, 8)))
					v105 = base.F64_sub(v99, base.F64_sub(base.F64_sub(base.F64_mul(v56, base.F64_add(v73, v90)), v102), v56))
					if v8 < int64(0) {
						v109 = base.F64_neg(v105)
					} else {
						v109 = v105
					}
					v110 = v109
					return v110
				}
			} else {
				v110 = l0
				return v110
			}
		} else {
			v25 = base.F64_abs(l0)
			if base.Ui32(v13) <= base.Ui32(int32(1072889855)) {
				if base.Ui32(v13) <= base.Ui32(int32(1072037887)) {
					v56 = base.F64_div(base.F64_add(base.F64_add(v25, v25), float64(-1)), base.F64_add(v25, float64(2)))
					v57 = int32(0)
				} else {
					v56 = base.F64_div(base.F64_add(v25, float64(-1)), base.F64_add(v25, float64(1)))
					v57 = int32(1)
				}
			} else {
				if base.Ui32(v13) <= base.Ui32(int32(1073971199)) {
					v56 = base.F64_div(base.F64_add(v25, float64(-1.5)), base.F64_add(base.F64_mul(v25, float64(1.5)), float64(1)))
					v57 = int32(2)
				} else {
					v56 = base.F64_div(float64(-1), v25)
					v57 = int32(3)
				}
			}
			v58 = base.F64_mul(v56, v56)
			v59 = base.F64_mul(v58, v58)
			v73 = base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
			v90 = base.F64_mul(v58, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, base.F64_add(base.F64_mul(v59, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
			if base.Ui32(v13) <= base.Ui32(int32(1071382527)) {
				return base.F64_sub(v56, base.F64_mul(v56, base.F64_add(v73, v90)))
			} else {
				v98 = v57 << (uint(int32(3)) % 32)
				v99 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16356096, 8)))
				v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16356128, 8)))
				v105 = base.F64_sub(v99, base.F64_sub(base.F64_sub(base.F64_mul(v56, base.F64_add(v73, v90)), v102), v56))
				if v8 < int64(0) {
					v109 = base.F64_neg(v105)
				} else {
					v109 = v105
				}
				v110 = v109
				return v110
			}
		}
	}
}
