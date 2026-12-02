package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_old_password_auth_client(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v301 int32
	_ = v301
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
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v328 float64
	_ = v328
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v356 float64
	_ = v356
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v384 float64
	_ = v384
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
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
	var v412 float64
	_ = v412
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v440 float64
	_ = v440
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v468 float64
	_ = v468
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v496 float64
	_ = v496
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v524 float64
	_ = v524
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v552 float64
	_ = v552
	var v554 int32
	_ = v554
	var v555, v555__h uint64
	_, _ = v555, v555__h
	var v573 int32
	_ = v573
	var v581 int32
	_ = v581
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v621 int32
	_ = v621
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v19 != 0 {
		v21 = l1 + int32(902)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v21
		v46 = v21
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 632, 4)))
		v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
		if v48 != 0 {
			v50 = v17 + int32(3)
			v51 = m.G0
			v53 = v51 - int32(32)
			m.G0 = v53
			if v47 == int32(0) {
				v573 = v50
			} else {
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
				if v57 == int32(0) {
					v573 = v50
				} else {
					v60 = int32(1345345333)
					v61 = int32(305419889)
					v64 = F_strlen(m, v47)
					mBase = m.M
					if v64 != 0 {
						v69 = v47
						v70 = int32(305419889)
						v76 = v60
						v79 = int32(7)
						for {
							v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
							if v82 == int32(9) {
								v100 = v70
								v101 = v76
								v102 = v79
							} else {
								if v82 == int32(32) {
									v100 = v70
									v101 = v76
									v102 = v79
								} else {
									v91 = int32(8)
									v94 = (v79+v76&int32(63))*v82 + v76<<(uint(v91)%32) ^ v76
									v100 = v94 ^ v70<<(uint(v91)%32) + v70
									v101 = v94
									v102 = v82 + v79
								}
							}
							v104 = v69 + int32(1)
							if base.Ui32(v104) < base.Ui32(v47+v64) {
								v69 = v104
								v70 = v100
								v76 = v101
								v79 = v102
								continue
							} else {
								break
							}
							break
						}
						v106 = int32(2147483647)
						v118 = v101 & v106
						v120 = v100 & v106
					} else {
						v118 = v60
						v120 = v61
					}
					v124 = int32(7)
					v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
					if v125 == int32(9) {
						v142 = v124
						v144 = v60
						v145 = v61
					} else {
						if v125 == int32(32) {
							v142 = v124
							v144 = v60
							v145 = v61
						} else {
							v135 = v125*int32(60) + int32(811021568)
							v142 = v125 + int32(7)
							v144 = v135 ^ int32(1345345333)
							v145 = v135 ^ int32(1684416053) + int32(305419889)
						}
					}
					v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
					if v146 == int32(9) {
						v164 = v142
						v165 = v144
						v166 = v145
					} else {
						if v146 == int32(32) {
							v164 = v142
							v165 = v144
							v166 = v145
						} else {
							v155 = int32(8)
							v158 = (v142+v144&int32(63))*v146 + v144<<(uint(v155)%32) ^ v144
							v164 = v142 + v146
							v165 = v158
							v166 = v158 ^ v145<<(uint(v155)%32) + v145
						}
					}
					v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2, 1))))
					if v167 == int32(9) {
						v185 = v164
						v186 = v165
						v187 = v166
					} else {
						if v167 == int32(32) {
							v185 = v164
							v186 = v165
							v187 = v166
						} else {
							v176 = int32(8)
							v179 = (v164+v165&int32(63))*v167 + v165<<(uint(v176)%32) ^ v165
							v185 = v164 + v167
							v186 = v179
							v187 = v179 ^ v166<<(uint(v176)%32) + v166
						}
					}
					v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 3, 1))))
					if v188 == int32(9) {
						v206 = v185
						v207 = v186
						v208 = v187
					} else {
						if v188 == int32(32) {
							v206 = v185
							v207 = v186
							v208 = v187
						} else {
							v197 = int32(8)
							v200 = (v185+v186&int32(63))*v188 + v186<<(uint(v197)%32) ^ v186
							v206 = v185 + v188
							v207 = v200
							v208 = v200 ^ v187<<(uint(v197)%32) + v187
						}
					}
					v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))))
					if v209 == int32(9) {
						v227 = v206
						v228 = v207
						v229 = v208
					} else {
						if v209 == int32(32) {
							v227 = v206
							v228 = v207
							v229 = v208
						} else {
							v218 = int32(8)
							v221 = (v206+v207&int32(63))*v209 + v207<<(uint(v218)%32) ^ v207
							v227 = v206 + v209
							v228 = v221
							v229 = v221 ^ v208<<(uint(v218)%32) + v208
						}
					}
					v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 5, 1))))
					if v230 == int32(9) {
						v248 = v227
						v249 = v228
						v250 = v229
					} else {
						if v230 == int32(32) {
							v248 = v227
							v249 = v228
							v250 = v229
						} else {
							v239 = int32(8)
							v242 = (v227+v228&int32(63))*v230 + v228<<(uint(v239)%32) ^ v228
							v248 = v227 + v230
							v249 = v242
							v250 = v242 ^ v229<<(uint(v239)%32) + v229
						}
					}
					v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 1))))
					if v251 == int32(9) {
						v269 = v248
						v270 = v249
						v271 = v250
					} else {
						if v251 == int32(32) {
							v269 = v248
							v270 = v249
							v271 = v250
						} else {
							v260 = int32(8)
							v263 = (v248+v249&int32(63))*v251 + v249<<(uint(v260)%32) ^ v249
							v269 = v248 + v251
							v270 = v263
							v271 = v263 ^ v250<<(uint(v260)%32) + v250
						}
					}
					v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 7, 1))))
					if v272 == int32(9) {
						v289 = v270
						v290 = v271
					} else {
						if v272 == int32(32) {
							v289 = v270
							v290 = v271
						} else {
							v281 = int32(8)
							v284 = (v269+v270&int32(63))*v272 + v270<<(uint(v281)%32) ^ v270
							v289 = v284
							v290 = v284 ^ v271<<(uint(v281)%32) + v271
						}
					}
					v292 = v53 + int32(8)
					v293 = int32(2147483647)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 8))) = int64(4742290407612743680)
					v301 = int32(1073741823)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4))) = v301
					v304 = base.I32_rem_u_s(v290&v293^v120, v301)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4))) = v304
					v307 = base.I32_rem_u_s(v289&v293^v118, v301)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v307
					v310 = v53 + int32(8)
					v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
					v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
					v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 4)))
					v320 = base.I32_rem_u_s(v314+v315*int32(3), v319)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4))) = v320
					v325 = base.I32_rem_u_s(v320+v314+int32(33), v319)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4))) = v325
					v328 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 16, 8)))
					v335 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v320), v328), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v335)
					v338 = v53 + int32(8)
					v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 4)))
					v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
					v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 8, 4)))
					v348 = base.I32_rem_u_s(v342+v343*int32(3), v347)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))) = v348
					v353 = base.I32_rem_u_s(v348+v342+int32(33), v347)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 4))) = v353
					v356 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16, 8)))
					v363 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v348), v356), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))) = uint8(v363)
					v366 = v53 + int32(8)
					v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
					v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
					v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4)))
					v376 = base.I32_rem_u_s(v370+v371*int32(3), v375)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v376
					v381 = base.I32_rem_u_s(v376+v370+int32(33), v375)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4))) = v381
					v384 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 16, 8)))
					v391 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v376), v384), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))) = uint8(v391)
					v394 = v53 + int32(8)
					v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4)))
					v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
					v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
					v404 = base.I32_rem_u_s(v398+v399*int32(3), v403)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v404
					v409 = base.I32_rem_u_s(v404+v398+int32(33), v403)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4))) = v409
					v412 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 8)))
					v419 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v404), v412), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))) = uint8(v419)
					v422 = v53 + int32(8)
					v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 4)))
					v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
					v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 8, 4)))
					v432 = base.I32_rem_u_s(v426+v427*int32(3), v431)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v432
					v437 = base.I32_rem_u_s(v432+v426+int32(33), v431)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 4))) = v437
					v440 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 8)))
					v447 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v432), v440), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))) = uint8(v447)
					v450 = v53 + int32(8)
					v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4)))
					v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
					v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 8, 4)))
					v460 = base.I32_rem_u_s(v454+v455*int32(3), v459)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = v460
					v465 = base.I32_rem_u_s(v460+v454+int32(33), v459)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4))) = v465
					v468 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 16, 8)))
					v475 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v460), v468), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 5, 1))) = uint8(v475)
					v478 = v53 + int32(8)
					v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 4)))
					v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
					v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 8, 4)))
					v488 = base.I32_rem_u_s(v482+v483*int32(3), v487)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = v488
					v493 = base.I32_rem_u_s(v488+v482+int32(33), v487)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 4))) = v493
					v496 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16, 8)))
					v503 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v488), v496), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 6, 1))) = uint8(v503)
					v506 = v53 + int32(8)
					v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
					v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
					v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4)))
					v516 = base.I32_rem_u_s(v510+v511*int32(3), v515)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = v516
					v521 = base.I32_rem_u_s(v516+v510+int32(33), v515)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v521
					v524 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 16, 8)))
					v531 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v516), v524), float64(31))), float64(64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 7, 1))) = uint8(v531)
					v534 = v53 + int32(8)
					v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 4, 4)))
					v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
					v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 8, 4)))
					v544 = base.I32_rem_u_s(v538+v539*int32(3), v543)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4))) = v544
					v549 = base.I32_rem_u_s(v544+v538+int32(33), v543)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 4, 4))) = v549
					v552 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 16, 8)))
					v554 = int32(0)
					v555, v555__h = base.Simd_p_v128_load64_zero(m, v50, v554)
					__sv1, __sv1__h = base.Simd_p_fx107(m, base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v544), v552), float64(31)))), v555, v555__h)
					base.Simd_p_v128_store64_lane(m, v50, v554, v554, __sv1, __sv1__h)
					v573 = v17 + int32(11)
				}
			}
			v581 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v581)
			m.G0 = v53 + int32(32)
			v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v590 = m.T0[v589].(func(*base.Module, int32, int32, int32) int32)(m, l0, v17+int32(3), int32(9))
			mBase = m.M
			v591 = m.ExcPending
			if v591 != 0 {
				return int32(0)
			} else {
				if v590 == int32(0) {
					v621 = int32(-1)
				} else {
					v621 = int32(0)
				}
				m.G0 = v17 + int32(16)
				return v621
			}
		} else {
			v595 = int32(0)
			v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v599 = m.T0[v598].(func(*base.Module, int32, int32, int32) int32)(m, l0, v595, v595)
			mBase = m.M
			v600 = m.ExcPending
			if v600 != 0 {
				return int32(0)
			} else {
				if v599 != 0 {
					v621 = v595
				} else {
					v621 = int32(-1)
				}
				m.G0 = v17 + int32(16)
				return v621
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v26 = m.T0[v25].(func(*base.Module, int32, int32) int32)(m, l0, v17+int32(12))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			if v26 < int32(0) {
				v621 = int32(0)
				m.G0 = v17 + int32(16)
				return v621
			} else {
				switch v26 - int32(9) {
				case 0, 12:
					v36 = l1 + int32(902)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v39 = v26 - int32(1)
					if v39 != 0 {
						base.MemoryCopy(m, v36, v37, v39)
					} else {
					}
					v42 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v36)), 0, 1))) = uint8(v42)
					v46 = v37
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 632, 4)))
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
					if v48 != 0 {
						v50 = v17 + int32(3)
						v51 = m.G0
						v53 = v51 - int32(32)
						m.G0 = v53
						if v47 == int32(0) {
							v573 = v50
						} else {
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
							if v57 == int32(0) {
								v573 = v50
							} else {
								v60 = int32(1345345333)
								v61 = int32(305419889)
								v64 = F_strlen(m, v47)
								mBase = m.M
								if v64 != 0 {
									v69 = v47
									v70 = int32(305419889)
									v76 = v60
									v79 = int32(7)
									for {
										v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
										if v82 == int32(9) {
											v100 = v70
											v101 = v76
											v102 = v79
										} else {
											if v82 == int32(32) {
												v100 = v70
												v101 = v76
												v102 = v79
											} else {
												v91 = int32(8)
												v94 = (v79+v76&int32(63))*v82 + v76<<(uint(v91)%32) ^ v76
												v100 = v94 ^ v70<<(uint(v91)%32) + v70
												v101 = v94
												v102 = v82 + v79
											}
										}
										v104 = v69 + int32(1)
										if base.Ui32(v104) < base.Ui32(v47+v64) {
											v69 = v104
											v70 = v100
											v76 = v101
											v79 = v102
											continue
										} else {
											break
										}
										break
									}
									v106 = int32(2147483647)
									v118 = v101 & v106
									v120 = v100 & v106
								} else {
									v118 = v60
									v120 = v61
								}
								v124 = int32(7)
								v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
								if v125 == int32(9) {
									v142 = v124
									v144 = v60
									v145 = v61
								} else {
									if v125 == int32(32) {
										v142 = v124
										v144 = v60
										v145 = v61
									} else {
										v135 = v125*int32(60) + int32(811021568)
										v142 = v125 + int32(7)
										v144 = v135 ^ int32(1345345333)
										v145 = v135 ^ int32(1684416053) + int32(305419889)
									}
								}
								v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
								if v146 == int32(9) {
									v164 = v142
									v165 = v144
									v166 = v145
								} else {
									if v146 == int32(32) {
										v164 = v142
										v165 = v144
										v166 = v145
									} else {
										v155 = int32(8)
										v158 = (v142+v144&int32(63))*v146 + v144<<(uint(v155)%32) ^ v144
										v164 = v142 + v146
										v165 = v158
										v166 = v158 ^ v145<<(uint(v155)%32) + v145
									}
								}
								v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2, 1))))
								if v167 == int32(9) {
									v185 = v164
									v186 = v165
									v187 = v166
								} else {
									if v167 == int32(32) {
										v185 = v164
										v186 = v165
										v187 = v166
									} else {
										v176 = int32(8)
										v179 = (v164+v165&int32(63))*v167 + v165<<(uint(v176)%32) ^ v165
										v185 = v164 + v167
										v186 = v179
										v187 = v179 ^ v166<<(uint(v176)%32) + v166
									}
								}
								v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 3, 1))))
								if v188 == int32(9) {
									v206 = v185
									v207 = v186
									v208 = v187
								} else {
									if v188 == int32(32) {
										v206 = v185
										v207 = v186
										v208 = v187
									} else {
										v197 = int32(8)
										v200 = (v185+v186&int32(63))*v188 + v186<<(uint(v197)%32) ^ v186
										v206 = v185 + v188
										v207 = v200
										v208 = v200 ^ v187<<(uint(v197)%32) + v187
									}
								}
								v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))))
								if v209 == int32(9) {
									v227 = v206
									v228 = v207
									v229 = v208
								} else {
									if v209 == int32(32) {
										v227 = v206
										v228 = v207
										v229 = v208
									} else {
										v218 = int32(8)
										v221 = (v206+v207&int32(63))*v209 + v207<<(uint(v218)%32) ^ v207
										v227 = v206 + v209
										v228 = v221
										v229 = v221 ^ v208<<(uint(v218)%32) + v208
									}
								}
								v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 5, 1))))
								if v230 == int32(9) {
									v248 = v227
									v249 = v228
									v250 = v229
								} else {
									if v230 == int32(32) {
										v248 = v227
										v249 = v228
										v250 = v229
									} else {
										v239 = int32(8)
										v242 = (v227+v228&int32(63))*v230 + v228<<(uint(v239)%32) ^ v228
										v248 = v227 + v230
										v249 = v242
										v250 = v242 ^ v229<<(uint(v239)%32) + v229
									}
								}
								v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 1))))
								if v251 == int32(9) {
									v269 = v248
									v270 = v249
									v271 = v250
								} else {
									if v251 == int32(32) {
										v269 = v248
										v270 = v249
										v271 = v250
									} else {
										v260 = int32(8)
										v263 = (v248+v249&int32(63))*v251 + v249<<(uint(v260)%32) ^ v249
										v269 = v248 + v251
										v270 = v263
										v271 = v263 ^ v250<<(uint(v260)%32) + v250
									}
								}
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 7, 1))))
								if v272 == int32(9) {
									v289 = v270
									v290 = v271
								} else {
									if v272 == int32(32) {
										v289 = v270
										v290 = v271
									} else {
										v281 = int32(8)
										v284 = (v269+v270&int32(63))*v272 + v270<<(uint(v281)%32) ^ v270
										v289 = v284
										v290 = v284 ^ v271<<(uint(v281)%32) + v271
									}
								}
								v292 = v53 + int32(8)
								v293 = int32(2147483647)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 8))) = int64(4742290407612743680)
								v301 = int32(1073741823)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4))) = v301
								v304 = base.I32_rem_u_s(v290&v293^v120, v301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4))) = v304
								v307 = base.I32_rem_u_s(v289&v293^v118, v301)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v307
								v310 = v53 + int32(8)
								v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
								v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
								v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 4)))
								v320 = base.I32_rem_u_s(v314+v315*int32(3), v319)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4))) = v320
								v325 = base.I32_rem_u_s(v320+v314+int32(33), v319)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4))) = v325
								v328 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 16, 8)))
								v335 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v320), v328), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v335)
								v338 = v53 + int32(8)
								v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 4)))
								v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
								v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 8, 4)))
								v348 = base.I32_rem_u_s(v342+v343*int32(3), v347)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))) = v348
								v353 = base.I32_rem_u_s(v348+v342+int32(33), v347)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 4, 4))) = v353
								v356 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16, 8)))
								v363 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v348), v356), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))) = uint8(v363)
								v366 = v53 + int32(8)
								v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4)))
								v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
								v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4)))
								v376 = base.I32_rem_u_s(v370+v371*int32(3), v375)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v376
								v381 = base.I32_rem_u_s(v376+v370+int32(33), v375)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4))) = v381
								v384 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 16, 8)))
								v391 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v376), v384), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))) = uint8(v391)
								v394 = v53 + int32(8)
								v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4)))
								v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
								v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
								v404 = base.I32_rem_u_s(v398+v399*int32(3), v403)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v404
								v409 = base.I32_rem_u_s(v404+v398+int32(33), v403)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4))) = v409
								v412 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 8)))
								v419 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v404), v412), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))) = uint8(v419)
								v422 = v53 + int32(8)
								v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 4)))
								v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
								v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 8, 4)))
								v432 = base.I32_rem_u_s(v426+v427*int32(3), v431)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v432
								v437 = base.I32_rem_u_s(v432+v426+int32(33), v431)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 4))) = v437
								v440 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 8)))
								v447 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v432), v440), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))) = uint8(v447)
								v450 = v53 + int32(8)
								v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4)))
								v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
								v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 8, 4)))
								v460 = base.I32_rem_u_s(v454+v455*int32(3), v459)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = v460
								v465 = base.I32_rem_u_s(v460+v454+int32(33), v459)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4))) = v465
								v468 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 16, 8)))
								v475 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v460), v468), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 5, 1))) = uint8(v475)
								v478 = v53 + int32(8)
								v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 4)))
								v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
								v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 8, 4)))
								v488 = base.I32_rem_u_s(v482+v483*int32(3), v487)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4))) = v488
								v493 = base.I32_rem_u_s(v488+v482+int32(33), v487)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 4, 4))) = v493
								v496 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16, 8)))
								v503 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v488), v496), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 6, 1))) = uint8(v503)
								v506 = v53 + int32(8)
								v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
								v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
								v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4)))
								v516 = base.I32_rem_u_s(v510+v511*int32(3), v515)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = v516
								v521 = base.I32_rem_u_s(v516+v510+int32(33), v515)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v521
								v524 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 16, 8)))
								v531 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v516), v524), float64(31))), float64(64)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 7, 1))) = uint8(v531)
								v534 = v53 + int32(8)
								v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 4, 4)))
								v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
								v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 8, 4)))
								v544 = base.I32_rem_u_s(v538+v539*int32(3), v543)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4))) = v544
								v549 = base.I32_rem_u_s(v544+v538+int32(33), v543)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 4, 4))) = v549
								v552 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 16, 8)))
								v554 = int32(0)
								v555, v555__h = base.Simd_p_v128_load64_zero(m, v50, v554)
								__sv2, __sv2__h = base.Simd_p_fx107(m, base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v544), v552), float64(31)))), v555, v555__h)
								base.Simd_p_v128_store64_lane(m, v50, v554, v554, __sv2, __sv2__h)
								v573 = v17 + int32(11)
							}
						}
						v581 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v581)
						m.G0 = v53 + int32(32)
						v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v590 = m.T0[v589].(func(*base.Module, int32, int32, int32) int32)(m, l0, v17+int32(3), int32(9))
						mBase = m.M
						v591 = m.ExcPending
						if v591 != 0 {
							return int32(0)
						} else {
							if v590 == int32(0) {
								v621 = int32(-1)
							} else {
								v621 = int32(0)
							}
							m.G0 = v17 + int32(16)
							return v621
						}
					} else {
						v595 = int32(0)
						v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v599 = m.T0[v598].(func(*base.Module, int32, int32, int32) int32)(m, l0, v595, v595)
						mBase = m.M
						v600 = m.ExcPending
						if v600 != 0 {
							return int32(0)
						} else {
							if v599 != 0 {
								v621 = v595
							} else {
								v621 = int32(-1)
							}
							m.G0 = v17 + int32(16)
							return v621
						}
					}
				default:
					v621 = int32(2012)
					m.G0 = v17 + int32(16)
					return v621
				}
			}
		}
	}
}
