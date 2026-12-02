package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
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
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v588 int32
	_ = v588
	v7 = int32(0)
	v15 = int32(17)
	v16 = int32(1)
	if l2 == v7 {
		v30 = l5
		v31 = v15
		v33 = v16
		v34 = v7
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if l2 != v21 {
			v30 = l5
			v31 = v15
			v33 = v16
			v34 = int32(0)
		} else {
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
			if base.Ui32(l5) < base.Ui32(v24) {
				v30 = l5
				v31 = v15
				v33 = v16
				v34 = int32(0)
			} else {
				v30 = l5 - v24
				v31 = int32(7)
				v33 = int32(0)
				v34 = int32(128)
			}
		}
	}
	if l4 != 0 {
		v36 = l3
	} else {
		v36 = int32(0)
	}
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 516, 4)))
	if base.Ui32(int32(509)) <= base.Ui32(v31+v36+v39) {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		if v43 == int32(0) {
			v46 = int32(0)
			v49 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v46, int32(520), v46)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				if v49 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v49
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v49
				v62 = v49
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(24))), 0, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
				v71 = v69 + int32(520)
				if base.Ui32(v66) < base.Ui32(v71) {
					v74 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v62, int32(520))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(36))), 0, 4)))
						v81 = v74
						v82 = v78 + int32(520)
						v83 = v78
						v84 = v81 + v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(36))), 0, 4))) = v82
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = l0 + int32(164)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v90
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4)))
						v99 = v84
						v102 = v97
						v103 = v102 + v99
						v105 = v103 + int32(9)
						v107 = v103 + int32(8)
						if v33 != 0 {
							v111 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v168 = v111
								v171 = int32(1)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v117 = int32(128)
									v118 = v111 - v117
									v122 = int32(base.Ui32(v118)>>(uint(int32(8))%32)) | v117
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v122)
									v168 = v118
									v171 = int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v128 = v111 - int32(16512)
										v132 = int32(base.Ui32(v128)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v132)
										v159 = v128
										v160 = int32(1)
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v138 = v111 - int32(2113664)
											v151 = v138
											v152 = int32(base.Ui32(v138)>>(uint(int32(24))%32)) | int32(-32)
											v153 = int32(2)
										} else {
											v145 = v111 - int32(270549120)
											v147 = int32(base.Ui32(v145) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v147)
											v151 = v145
											v152 = int32(240)
											v153 = int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v152)
										v157 = int32(base.Ui32(v151) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v153)), 0, 1))) = uint8(v157)
										v159 = v151
										v160 = v153
									}
									v164 = int32(base.Ui32(v159) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v160)), 1, 1))) = uint8(v164)
									v168 = v159
									v171 = v160 + int32(2)
								}
							}
							v172 = v171 + v107
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v168)
							v175 = v171 + int32(1)
							v176 = base.I32_wrap_i64(l1)
							if base.Ui32(v176) < base.Ui32(int32(128)) {
								v235 = v176
								v237 = v175
							} else {
								v179 = v175 + v107
								if base.Ui32(v176) <= base.Ui32(int32(16511)) {
									v182 = int32(128)
									v183 = v176 - v182
									v187 = int32(base.Ui32(v183)>>(uint(int32(8))%32)) | v182
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v187)
									v235 = v183
									v237 = v171 + int32(2)
								} else {
									if base.Ui32(v176) <= base.Ui32(int32(2113663)) {
										v194 = v176 - int32(16512)
										v198 = int32(base.Ui32(v194)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v198)
										v226 = v175
										v227 = v194
									} else {
										if base.Ui32(v176) <= base.Ui32(int32(270549119)) {
											v205 = v176 - int32(2113664)
											v218 = v171 + int32(2)
											v219 = v205
											v220 = int32(base.Ui32(v205)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v211 = v176 - int32(270549120)
											v213 = int32(base.Ui32(v211) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 1))) = uint8(v213)
											v218 = v171 + int32(3)
											v219 = v211
											v220 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v220)
										v224 = int32(base.Ui32(v219) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v107)), 0, 1))) = uint8(v224)
										v226 = v218
										v227 = v219
									}
									v230 = int32(base.Ui32(v227) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v107)), 1, 1))) = uint8(v230)
									v235 = v227
									v237 = v226 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v237)), 0, 1))) = uint8(v235)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
							v243 = v237 + int32(1)
						} else {
							v243 = int32(1)
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v306 = v30
							v308 = v243
						} else {
							v250 = v243 + v107
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v253 = int32(128)
								v254 = v30 - v253
								v258 = int32(base.Ui32(v254)>>(uint(int32(8))%32)) | v253
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v258)
								v306 = v254
								v308 = v243 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v265 = v30 - int32(16512)
									v269 = int32(base.Ui32(v265)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v269)
									v297 = v265
									v298 = v243
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v274 = v30 - int32(2113664)
										v289 = v274
										v290 = int32(base.Ui32(v274)>>(uint(int32(24))%32)) | int32(-32)
										v291 = v243 + int32(1)
									} else {
										v282 = v30 - int32(270549120)
										v284 = int32(base.Ui32(v282) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))) = uint8(v284)
										v289 = v282
										v290 = int32(240)
										v291 = v243 + int32(2)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v290)
									v295 = int32(base.Ui32(v289) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v107)), 0, 1))) = uint8(v295)
									v297 = v289
									v298 = v291
								}
								v302 = int32(base.Ui32(v297) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v107)), 1, 1))) = uint8(v302)
								v306 = v297
								v308 = v298 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v107)), 0, 1))) = uint8(v306)
						v313 = v308 + int32(1)
						if int32(17) <= v313+l3 {
							v318 = v34 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v318)
							v323 = l3 + v308 - int32(14)
							if base.Ui32(int32(16510)) < base.Ui32(v323) {
								v328 = int32(2)
							} else {
								v328 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v323))
							}
							v329 = v328 + v323
							if base.Ui32(v329) < base.Ui32(int32(128)) {
								v384 = v329
								v386 = v105
							} else {
								if base.Ui32(v329) <= base.Ui32(int32(16511)) {
									v334 = int32(128)
									v335 = v329 - v334
									v339 = int32(base.Ui32(v335)>>(uint(int32(8))%32)) | v334
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v339)
									v384 = v335
									v386 = v103 + int32(10)
								} else {
									if base.Ui32(v329) <= base.Ui32(int32(2113663)) {
										v346 = v329 - int32(16512)
										v350 = int32(base.Ui32(v346)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v350)
										v377 = v346
										v378 = v105
									} else {
										if base.Ui32(v329) <= base.Ui32(int32(270549119)) {
											v357 = v329 - int32(2113664)
											v370 = v357
											v371 = v103 + int32(10)
											v372 = int32(base.Ui32(v357)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v363 = v329 - int32(270549120)
											v365 = int32(base.Ui32(v363) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v365)
											v370 = v363
											v371 = v103 + int32(11)
											v372 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v372)
										v375 = int32(base.Ui32(v370) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v375)
										v377 = v370
										v378 = v371
									}
									v380 = int32(base.Ui32(v377) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 1, 1))) = uint8(v380)
									v384 = v377
									v386 = v378 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v384)
							v389 = v386 + int32(1)
							if v33 != 0 {
								v392 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
								if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
									v450 = v392
									v451 = v389
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
										v397 = int32(128)
										v398 = v392 - v397
										v402 = int32(base.Ui32(v398)>>(uint(int32(8))%32)) | v397
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 1, 1))) = uint8(v402)
										v450 = v398
										v451 = v386 + int32(2)
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
											v409 = v392 - int32(16512)
											v413 = int32(base.Ui32(v409)>>(uint(int32(16))%32)) | int32(192)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v413)
											v440 = v389
											v442 = v409
										} else {
											if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
												v418 = v392 - int32(2113664)
												v433 = int32(base.Ui32(v418)>>(uint(int32(24))%32)) | int32(-32)
												v434 = v418
												v435 = v386 + int32(2)
											} else {
												v426 = v392 - int32(270549120)
												v428 = int32(base.Ui32(v426) >> (uint(int32(24)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 2, 1))) = uint8(v428)
												v433 = int32(240)
												v434 = v426
												v435 = v386 + int32(3)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v433)
											v438 = int32(base.Ui32(v434) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))) = uint8(v438)
											v440 = v435
											v442 = v434
										}
										v444 = int32(base.Ui32(v442) >> (uint(int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 1, 1))) = uint8(v444)
										v450 = v442
										v451 = v440 + int32(2)
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v450)
								v454 = v451 + int32(1)
								v455 = base.I32_wrap_i64(l1)
								if base.Ui32(v455) < base.Ui32(int32(128)) {
									v510 = v455
									v512 = v454
								} else {
									if base.Ui32(v455) <= base.Ui32(int32(16511)) {
										v460 = int32(128)
										v461 = v455 - v460
										v465 = int32(base.Ui32(v461)>>(uint(int32(8))%32)) | v460
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 1, 1))) = uint8(v465)
										v510 = v461
										v512 = v451 + int32(2)
									} else {
										if base.Ui32(v455) <= base.Ui32(int32(2113663)) {
											v472 = v455 - int32(16512)
											v476 = int32(base.Ui32(v472)>>(uint(int32(16))%32)) | int32(192)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v476)
											v503 = v472
											v504 = v454
										} else {
											if base.Ui32(v455) <= base.Ui32(int32(270549119)) {
												v483 = v455 - int32(2113664)
												v496 = v483
												v497 = v451 + int32(2)
												v498 = int32(base.Ui32(v483)>>(uint(int32(24))%32)) | int32(-32)
											} else {
												v489 = v455 - int32(270549120)
												v491 = int32(base.Ui32(v489) >> (uint(int32(24)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 2, 1))) = uint8(v491)
												v496 = v489
												v497 = v451 + int32(3)
												v498 = int32(240)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v498)
											v501 = int32(base.Ui32(v496) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))) = uint8(v501)
											v503 = v496
											v504 = v497
										}
										v506 = int32(base.Ui32(v503) >> (uint(int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 1, 1))) = uint8(v506)
										v510 = v503
										v512 = v504 + int32(2)
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v510)
								v519 = v512 + int32(1)
							} else {
								v519 = v389
							}
							if base.Ui32(v30) < base.Ui32(int32(128)) {
								v575 = v30
								v576 = v519
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(16511)) {
									v524 = int32(128)
									v525 = v30 - v524
									v529 = int32(base.Ui32(v525)>>(uint(int32(8))%32)) | v524
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v529)
									v575 = v525
									v576 = v519 + int32(1)
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
										v536 = v30 - int32(16512)
										v540 = int32(base.Ui32(v536)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v540)
										v567 = v519
										v568 = v536
									} else {
										if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
											v547 = v30 - int32(2113664)
											v560 = v519 + int32(1)
											v561 = v547
											v562 = int32(base.Ui32(v547)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v553 = v30 - int32(270549120)
											v555 = int32(base.Ui32(v553) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 1, 1))) = uint8(v555)
											v560 = v519 + int32(2)
											v561 = v553
											v562 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v562)
										v565 = int32(base.Ui32(v561) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))) = uint8(v565)
										v567 = v560
										v568 = v561
									}
									v570 = int32(base.Ui32(v568) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 1, 1))) = uint8(v570)
									v575 = v568
									v576 = v567 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))) = uint8(v575)
							return v576 + int32(1)
						} else {
							v581 = v313 + v107
							v588 = v581 + l3 + (v107 ^ int32(-1)) | v34 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v588)
							return v581
						}
					}
				} else {
					v81 = v63
					v82 = v71
					v83 = v69
					v84 = v81 + v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(36))), 0, 4))) = v82
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = l0 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v90
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4)))
					v99 = v84
					v102 = v97
					v103 = v102 + v99
					v105 = v103 + int32(9)
					v107 = v103 + int32(8)
					if v33 != 0 {
						v111 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v168 = v111
							v171 = int32(1)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v117 = int32(128)
								v118 = v111 - v117
								v122 = int32(base.Ui32(v118)>>(uint(int32(8))%32)) | v117
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v122)
								v168 = v118
								v171 = int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v128 = v111 - int32(16512)
									v132 = int32(base.Ui32(v128)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v132)
									v159 = v128
									v160 = int32(1)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v138 = v111 - int32(2113664)
										v151 = v138
										v152 = int32(base.Ui32(v138)>>(uint(int32(24))%32)) | int32(-32)
										v153 = int32(2)
									} else {
										v145 = v111 - int32(270549120)
										v147 = int32(base.Ui32(v145) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v147)
										v151 = v145
										v152 = int32(240)
										v153 = int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v152)
									v157 = int32(base.Ui32(v151) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v153)), 0, 1))) = uint8(v157)
									v159 = v151
									v160 = v153
								}
								v164 = int32(base.Ui32(v159) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v160)), 1, 1))) = uint8(v164)
								v168 = v159
								v171 = v160 + int32(2)
							}
						}
						v172 = v171 + v107
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v168)
						v175 = v171 + int32(1)
						v176 = base.I32_wrap_i64(l1)
						if base.Ui32(v176) < base.Ui32(int32(128)) {
							v235 = v176
							v237 = v175
						} else {
							v179 = v175 + v107
							if base.Ui32(v176) <= base.Ui32(int32(16511)) {
								v182 = int32(128)
								v183 = v176 - v182
								v187 = int32(base.Ui32(v183)>>(uint(int32(8))%32)) | v182
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v187)
								v235 = v183
								v237 = v171 + int32(2)
							} else {
								if base.Ui32(v176) <= base.Ui32(int32(2113663)) {
									v194 = v176 - int32(16512)
									v198 = int32(base.Ui32(v194)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v198)
									v226 = v175
									v227 = v194
								} else {
									if base.Ui32(v176) <= base.Ui32(int32(270549119)) {
										v205 = v176 - int32(2113664)
										v218 = v171 + int32(2)
										v219 = v205
										v220 = int32(base.Ui32(v205)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v211 = v176 - int32(270549120)
										v213 = int32(base.Ui32(v211) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 1))) = uint8(v213)
										v218 = v171 + int32(3)
										v219 = v211
										v220 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v220)
									v224 = int32(base.Ui32(v219) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v107)), 0, 1))) = uint8(v224)
									v226 = v218
									v227 = v219
								}
								v230 = int32(base.Ui32(v227) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v107)), 1, 1))) = uint8(v230)
								v235 = v227
								v237 = v226 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v237)), 0, 1))) = uint8(v235)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
						v243 = v237 + int32(1)
					} else {
						v243 = int32(1)
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v306 = v30
						v308 = v243
					} else {
						v250 = v243 + v107
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v253 = int32(128)
							v254 = v30 - v253
							v258 = int32(base.Ui32(v254)>>(uint(int32(8))%32)) | v253
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v258)
							v306 = v254
							v308 = v243 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v265 = v30 - int32(16512)
								v269 = int32(base.Ui32(v265)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v269)
								v297 = v265
								v298 = v243
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v274 = v30 - int32(2113664)
									v289 = v274
									v290 = int32(base.Ui32(v274)>>(uint(int32(24))%32)) | int32(-32)
									v291 = v243 + int32(1)
								} else {
									v282 = v30 - int32(270549120)
									v284 = int32(base.Ui32(v282) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))) = uint8(v284)
									v289 = v282
									v290 = int32(240)
									v291 = v243 + int32(2)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v290)
								v295 = int32(base.Ui32(v289) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v107)), 0, 1))) = uint8(v295)
								v297 = v289
								v298 = v291
							}
							v302 = int32(base.Ui32(v297) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v107)), 1, 1))) = uint8(v302)
							v306 = v297
							v308 = v298 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v107)), 0, 1))) = uint8(v306)
					v313 = v308 + int32(1)
					if int32(17) <= v313+l3 {
						v318 = v34 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v318)
						v323 = l3 + v308 - int32(14)
						if base.Ui32(int32(16510)) < base.Ui32(v323) {
							v328 = int32(2)
						} else {
							v328 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v323))
						}
						v329 = v328 + v323
						if base.Ui32(v329) < base.Ui32(int32(128)) {
							v384 = v329
							v386 = v105
						} else {
							if base.Ui32(v329) <= base.Ui32(int32(16511)) {
								v334 = int32(128)
								v335 = v329 - v334
								v339 = int32(base.Ui32(v335)>>(uint(int32(8))%32)) | v334
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v339)
								v384 = v335
								v386 = v103 + int32(10)
							} else {
								if base.Ui32(v329) <= base.Ui32(int32(2113663)) {
									v346 = v329 - int32(16512)
									v350 = int32(base.Ui32(v346)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v350)
									v377 = v346
									v378 = v105
								} else {
									if base.Ui32(v329) <= base.Ui32(int32(270549119)) {
										v357 = v329 - int32(2113664)
										v370 = v357
										v371 = v103 + int32(10)
										v372 = int32(base.Ui32(v357)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v363 = v329 - int32(270549120)
										v365 = int32(base.Ui32(v363) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v365)
										v370 = v363
										v371 = v103 + int32(11)
										v372 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v372)
									v375 = int32(base.Ui32(v370) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v375)
									v377 = v370
									v378 = v371
								}
								v380 = int32(base.Ui32(v377) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 1, 1))) = uint8(v380)
								v384 = v377
								v386 = v378 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v384)
						v389 = v386 + int32(1)
						if v33 != 0 {
							v392 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v450 = v392
								v451 = v389
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v397 = int32(128)
									v398 = v392 - v397
									v402 = int32(base.Ui32(v398)>>(uint(int32(8))%32)) | v397
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 1, 1))) = uint8(v402)
									v450 = v398
									v451 = v386 + int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v409 = v392 - int32(16512)
										v413 = int32(base.Ui32(v409)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v413)
										v440 = v389
										v442 = v409
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v418 = v392 - int32(2113664)
											v433 = int32(base.Ui32(v418)>>(uint(int32(24))%32)) | int32(-32)
											v434 = v418
											v435 = v386 + int32(2)
										} else {
											v426 = v392 - int32(270549120)
											v428 = int32(base.Ui32(v426) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 2, 1))) = uint8(v428)
											v433 = int32(240)
											v434 = v426
											v435 = v386 + int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v433)
										v438 = int32(base.Ui32(v434) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))) = uint8(v438)
										v440 = v435
										v442 = v434
									}
									v444 = int32(base.Ui32(v442) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 1, 1))) = uint8(v444)
									v450 = v442
									v451 = v440 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v450)
							v454 = v451 + int32(1)
							v455 = base.I32_wrap_i64(l1)
							if base.Ui32(v455) < base.Ui32(int32(128)) {
								v510 = v455
								v512 = v454
							} else {
								if base.Ui32(v455) <= base.Ui32(int32(16511)) {
									v460 = int32(128)
									v461 = v455 - v460
									v465 = int32(base.Ui32(v461)>>(uint(int32(8))%32)) | v460
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 1, 1))) = uint8(v465)
									v510 = v461
									v512 = v451 + int32(2)
								} else {
									if base.Ui32(v455) <= base.Ui32(int32(2113663)) {
										v472 = v455 - int32(16512)
										v476 = int32(base.Ui32(v472)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v476)
										v503 = v472
										v504 = v454
									} else {
										if base.Ui32(v455) <= base.Ui32(int32(270549119)) {
											v483 = v455 - int32(2113664)
											v496 = v483
											v497 = v451 + int32(2)
											v498 = int32(base.Ui32(v483)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v489 = v455 - int32(270549120)
											v491 = int32(base.Ui32(v489) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 2, 1))) = uint8(v491)
											v496 = v489
											v497 = v451 + int32(3)
											v498 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v498)
										v501 = int32(base.Ui32(v496) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))) = uint8(v501)
										v503 = v496
										v504 = v497
									}
									v506 = int32(base.Ui32(v503) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 1, 1))) = uint8(v506)
									v510 = v503
									v512 = v504 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v510)
							v519 = v512 + int32(1)
						} else {
							v519 = v389
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v575 = v30
							v576 = v519
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v524 = int32(128)
								v525 = v30 - v524
								v529 = int32(base.Ui32(v525)>>(uint(int32(8))%32)) | v524
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v529)
								v575 = v525
								v576 = v519 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v536 = v30 - int32(16512)
									v540 = int32(base.Ui32(v536)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v540)
									v567 = v519
									v568 = v536
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v547 = v30 - int32(2113664)
										v560 = v519 + int32(1)
										v561 = v547
										v562 = int32(base.Ui32(v547)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v553 = v30 - int32(270549120)
										v555 = int32(base.Ui32(v553) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 1, 1))) = uint8(v555)
										v560 = v519 + int32(2)
										v561 = v553
										v562 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v562)
									v565 = int32(base.Ui32(v561) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))) = uint8(v565)
									v567 = v560
									v568 = v561
								}
								v570 = int32(base.Ui32(v568) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 1, 1))) = uint8(v570)
								v575 = v568
								v576 = v567 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))) = uint8(v575)
						return v576 + int32(1)
					} else {
						v581 = v313 + v107
						v588 = v581 + l3 + (v107 ^ int32(-1)) | v34 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v588)
						return v581
					}
				}
			}
		} else {
			v62 = v43
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(24))), 0, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
			v71 = v69 + int32(520)
			if base.Ui32(v66) < base.Ui32(v71) {
				v74 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v62, int32(520))
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return int32(0)
				} else {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(36))), 0, 4)))
					v81 = v74
					v82 = v78 + int32(520)
					v83 = v78
					v84 = v81 + v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(36))), 0, 4))) = v82
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = l0 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v90
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4)))
					v99 = v84
					v102 = v97
					v103 = v102 + v99
					v105 = v103 + int32(9)
					v107 = v103 + int32(8)
					if v33 != 0 {
						v111 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v168 = v111
							v171 = int32(1)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v117 = int32(128)
								v118 = v111 - v117
								v122 = int32(base.Ui32(v118)>>(uint(int32(8))%32)) | v117
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v122)
								v168 = v118
								v171 = int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v128 = v111 - int32(16512)
									v132 = int32(base.Ui32(v128)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v132)
									v159 = v128
									v160 = int32(1)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v138 = v111 - int32(2113664)
										v151 = v138
										v152 = int32(base.Ui32(v138)>>(uint(int32(24))%32)) | int32(-32)
										v153 = int32(2)
									} else {
										v145 = v111 - int32(270549120)
										v147 = int32(base.Ui32(v145) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v147)
										v151 = v145
										v152 = int32(240)
										v153 = int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v152)
									v157 = int32(base.Ui32(v151) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v153)), 0, 1))) = uint8(v157)
									v159 = v151
									v160 = v153
								}
								v164 = int32(base.Ui32(v159) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v160)), 1, 1))) = uint8(v164)
								v168 = v159
								v171 = v160 + int32(2)
							}
						}
						v172 = v171 + v107
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v168)
						v175 = v171 + int32(1)
						v176 = base.I32_wrap_i64(l1)
						if base.Ui32(v176) < base.Ui32(int32(128)) {
							v235 = v176
							v237 = v175
						} else {
							v179 = v175 + v107
							if base.Ui32(v176) <= base.Ui32(int32(16511)) {
								v182 = int32(128)
								v183 = v176 - v182
								v187 = int32(base.Ui32(v183)>>(uint(int32(8))%32)) | v182
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v187)
								v235 = v183
								v237 = v171 + int32(2)
							} else {
								if base.Ui32(v176) <= base.Ui32(int32(2113663)) {
									v194 = v176 - int32(16512)
									v198 = int32(base.Ui32(v194)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v198)
									v226 = v175
									v227 = v194
								} else {
									if base.Ui32(v176) <= base.Ui32(int32(270549119)) {
										v205 = v176 - int32(2113664)
										v218 = v171 + int32(2)
										v219 = v205
										v220 = int32(base.Ui32(v205)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v211 = v176 - int32(270549120)
										v213 = int32(base.Ui32(v211) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 1))) = uint8(v213)
										v218 = v171 + int32(3)
										v219 = v211
										v220 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v220)
									v224 = int32(base.Ui32(v219) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v107)), 0, 1))) = uint8(v224)
									v226 = v218
									v227 = v219
								}
								v230 = int32(base.Ui32(v227) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v107)), 1, 1))) = uint8(v230)
								v235 = v227
								v237 = v226 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v237)), 0, 1))) = uint8(v235)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
						v243 = v237 + int32(1)
					} else {
						v243 = int32(1)
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v306 = v30
						v308 = v243
					} else {
						v250 = v243 + v107
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v253 = int32(128)
							v254 = v30 - v253
							v258 = int32(base.Ui32(v254)>>(uint(int32(8))%32)) | v253
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v258)
							v306 = v254
							v308 = v243 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v265 = v30 - int32(16512)
								v269 = int32(base.Ui32(v265)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v269)
								v297 = v265
								v298 = v243
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v274 = v30 - int32(2113664)
									v289 = v274
									v290 = int32(base.Ui32(v274)>>(uint(int32(24))%32)) | int32(-32)
									v291 = v243 + int32(1)
								} else {
									v282 = v30 - int32(270549120)
									v284 = int32(base.Ui32(v282) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))) = uint8(v284)
									v289 = v282
									v290 = int32(240)
									v291 = v243 + int32(2)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v290)
								v295 = int32(base.Ui32(v289) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v107)), 0, 1))) = uint8(v295)
								v297 = v289
								v298 = v291
							}
							v302 = int32(base.Ui32(v297) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v107)), 1, 1))) = uint8(v302)
							v306 = v297
							v308 = v298 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v107)), 0, 1))) = uint8(v306)
					v313 = v308 + int32(1)
					if int32(17) <= v313+l3 {
						v318 = v34 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v318)
						v323 = l3 + v308 - int32(14)
						if base.Ui32(int32(16510)) < base.Ui32(v323) {
							v328 = int32(2)
						} else {
							v328 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v323))
						}
						v329 = v328 + v323
						if base.Ui32(v329) < base.Ui32(int32(128)) {
							v384 = v329
							v386 = v105
						} else {
							if base.Ui32(v329) <= base.Ui32(int32(16511)) {
								v334 = int32(128)
								v335 = v329 - v334
								v339 = int32(base.Ui32(v335)>>(uint(int32(8))%32)) | v334
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v339)
								v384 = v335
								v386 = v103 + int32(10)
							} else {
								if base.Ui32(v329) <= base.Ui32(int32(2113663)) {
									v346 = v329 - int32(16512)
									v350 = int32(base.Ui32(v346)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v350)
									v377 = v346
									v378 = v105
								} else {
									if base.Ui32(v329) <= base.Ui32(int32(270549119)) {
										v357 = v329 - int32(2113664)
										v370 = v357
										v371 = v103 + int32(10)
										v372 = int32(base.Ui32(v357)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v363 = v329 - int32(270549120)
										v365 = int32(base.Ui32(v363) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v365)
										v370 = v363
										v371 = v103 + int32(11)
										v372 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v372)
									v375 = int32(base.Ui32(v370) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v375)
									v377 = v370
									v378 = v371
								}
								v380 = int32(base.Ui32(v377) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 1, 1))) = uint8(v380)
								v384 = v377
								v386 = v378 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v384)
						v389 = v386 + int32(1)
						if v33 != 0 {
							v392 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v450 = v392
								v451 = v389
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v397 = int32(128)
									v398 = v392 - v397
									v402 = int32(base.Ui32(v398)>>(uint(int32(8))%32)) | v397
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 1, 1))) = uint8(v402)
									v450 = v398
									v451 = v386 + int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v409 = v392 - int32(16512)
										v413 = int32(base.Ui32(v409)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v413)
										v440 = v389
										v442 = v409
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v418 = v392 - int32(2113664)
											v433 = int32(base.Ui32(v418)>>(uint(int32(24))%32)) | int32(-32)
											v434 = v418
											v435 = v386 + int32(2)
										} else {
											v426 = v392 - int32(270549120)
											v428 = int32(base.Ui32(v426) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 2, 1))) = uint8(v428)
											v433 = int32(240)
											v434 = v426
											v435 = v386 + int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v433)
										v438 = int32(base.Ui32(v434) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))) = uint8(v438)
										v440 = v435
										v442 = v434
									}
									v444 = int32(base.Ui32(v442) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 1, 1))) = uint8(v444)
									v450 = v442
									v451 = v440 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v450)
							v454 = v451 + int32(1)
							v455 = base.I32_wrap_i64(l1)
							if base.Ui32(v455) < base.Ui32(int32(128)) {
								v510 = v455
								v512 = v454
							} else {
								if base.Ui32(v455) <= base.Ui32(int32(16511)) {
									v460 = int32(128)
									v461 = v455 - v460
									v465 = int32(base.Ui32(v461)>>(uint(int32(8))%32)) | v460
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 1, 1))) = uint8(v465)
									v510 = v461
									v512 = v451 + int32(2)
								} else {
									if base.Ui32(v455) <= base.Ui32(int32(2113663)) {
										v472 = v455 - int32(16512)
										v476 = int32(base.Ui32(v472)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v476)
										v503 = v472
										v504 = v454
									} else {
										if base.Ui32(v455) <= base.Ui32(int32(270549119)) {
											v483 = v455 - int32(2113664)
											v496 = v483
											v497 = v451 + int32(2)
											v498 = int32(base.Ui32(v483)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v489 = v455 - int32(270549120)
											v491 = int32(base.Ui32(v489) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 2, 1))) = uint8(v491)
											v496 = v489
											v497 = v451 + int32(3)
											v498 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v498)
										v501 = int32(base.Ui32(v496) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))) = uint8(v501)
										v503 = v496
										v504 = v497
									}
									v506 = int32(base.Ui32(v503) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 1, 1))) = uint8(v506)
									v510 = v503
									v512 = v504 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v510)
							v519 = v512 + int32(1)
						} else {
							v519 = v389
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v575 = v30
							v576 = v519
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v524 = int32(128)
								v525 = v30 - v524
								v529 = int32(base.Ui32(v525)>>(uint(int32(8))%32)) | v524
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v529)
								v575 = v525
								v576 = v519 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v536 = v30 - int32(16512)
									v540 = int32(base.Ui32(v536)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v540)
									v567 = v519
									v568 = v536
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v547 = v30 - int32(2113664)
										v560 = v519 + int32(1)
										v561 = v547
										v562 = int32(base.Ui32(v547)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v553 = v30 - int32(270549120)
										v555 = int32(base.Ui32(v553) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 1, 1))) = uint8(v555)
										v560 = v519 + int32(2)
										v561 = v553
										v562 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v562)
									v565 = int32(base.Ui32(v561) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))) = uint8(v565)
									v567 = v560
									v568 = v561
								}
								v570 = int32(base.Ui32(v568) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 1, 1))) = uint8(v570)
								v575 = v568
								v576 = v567 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))) = uint8(v575)
						return v576 + int32(1)
					} else {
						v581 = v313 + v107
						v588 = v581 + l3 + (v107 ^ int32(-1)) | v34 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v588)
						return v581
					}
				}
			} else {
				v81 = v63
				v82 = v71
				v83 = v69
				v84 = v81 + v83
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(36))), 0, 4))) = v82
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v84
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v84
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = l0 + int32(164)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v90
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 516, 4)))
				v99 = v84
				v102 = v97
				v103 = v102 + v99
				v105 = v103 + int32(9)
				v107 = v103 + int32(8)
				if v33 != 0 {
					v111 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
					if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
						v168 = v111
						v171 = int32(1)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
							v117 = int32(128)
							v118 = v111 - v117
							v122 = int32(base.Ui32(v118)>>(uint(int32(8))%32)) | v117
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v122)
							v168 = v118
							v171 = int32(2)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
								v128 = v111 - int32(16512)
								v132 = int32(base.Ui32(v128)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v132)
								v159 = v128
								v160 = int32(1)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
									v138 = v111 - int32(2113664)
									v151 = v138
									v152 = int32(base.Ui32(v138)>>(uint(int32(24))%32)) | int32(-32)
									v153 = int32(2)
								} else {
									v145 = v111 - int32(270549120)
									v147 = int32(base.Ui32(v145) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v147)
									v151 = v145
									v152 = int32(240)
									v153 = int32(3)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v152)
								v157 = int32(base.Ui32(v151) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v153)), 0, 1))) = uint8(v157)
								v159 = v151
								v160 = v153
							}
							v164 = int32(base.Ui32(v159) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v160)), 1, 1))) = uint8(v164)
							v168 = v159
							v171 = v160 + int32(2)
						}
					}
					v172 = v171 + v107
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v168)
					v175 = v171 + int32(1)
					v176 = base.I32_wrap_i64(l1)
					if base.Ui32(v176) < base.Ui32(int32(128)) {
						v235 = v176
						v237 = v175
					} else {
						v179 = v175 + v107
						if base.Ui32(v176) <= base.Ui32(int32(16511)) {
							v182 = int32(128)
							v183 = v176 - v182
							v187 = int32(base.Ui32(v183)>>(uint(int32(8))%32)) | v182
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v187)
							v235 = v183
							v237 = v171 + int32(2)
						} else {
							if base.Ui32(v176) <= base.Ui32(int32(2113663)) {
								v194 = v176 - int32(16512)
								v198 = int32(base.Ui32(v194)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v198)
								v226 = v175
								v227 = v194
							} else {
								if base.Ui32(v176) <= base.Ui32(int32(270549119)) {
									v205 = v176 - int32(2113664)
									v218 = v171 + int32(2)
									v219 = v205
									v220 = int32(base.Ui32(v205)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v211 = v176 - int32(270549120)
									v213 = int32(base.Ui32(v211) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 1))) = uint8(v213)
									v218 = v171 + int32(3)
									v219 = v211
									v220 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v220)
								v224 = int32(base.Ui32(v219) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v107)), 0, 1))) = uint8(v224)
								v226 = v218
								v227 = v219
							}
							v230 = int32(base.Ui32(v227) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v107)), 1, 1))) = uint8(v230)
							v235 = v227
							v237 = v226 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v237)), 0, 1))) = uint8(v235)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
					v243 = v237 + int32(1)
				} else {
					v243 = int32(1)
				}
				if base.Ui32(v30) < base.Ui32(int32(128)) {
					v306 = v30
					v308 = v243
				} else {
					v250 = v243 + v107
					if base.Ui32(v30) <= base.Ui32(int32(16511)) {
						v253 = int32(128)
						v254 = v30 - v253
						v258 = int32(base.Ui32(v254)>>(uint(int32(8))%32)) | v253
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v258)
						v306 = v254
						v308 = v243 + int32(1)
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
							v265 = v30 - int32(16512)
							v269 = int32(base.Ui32(v265)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v269)
							v297 = v265
							v298 = v243
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
								v274 = v30 - int32(2113664)
								v289 = v274
								v290 = int32(base.Ui32(v274)>>(uint(int32(24))%32)) | int32(-32)
								v291 = v243 + int32(1)
							} else {
								v282 = v30 - int32(270549120)
								v284 = int32(base.Ui32(v282) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))) = uint8(v284)
								v289 = v282
								v290 = int32(240)
								v291 = v243 + int32(2)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v290)
							v295 = int32(base.Ui32(v289) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v107)), 0, 1))) = uint8(v295)
							v297 = v289
							v298 = v291
						}
						v302 = int32(base.Ui32(v297) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v107)), 1, 1))) = uint8(v302)
						v306 = v297
						v308 = v298 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v107)), 0, 1))) = uint8(v306)
				v313 = v308 + int32(1)
				if int32(17) <= v313+l3 {
					v318 = v34 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v318)
					v323 = l3 + v308 - int32(14)
					if base.Ui32(int32(16510)) < base.Ui32(v323) {
						v328 = int32(2)
					} else {
						v328 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v323))
					}
					v329 = v328 + v323
					if base.Ui32(v329) < base.Ui32(int32(128)) {
						v384 = v329
						v386 = v105
					} else {
						if base.Ui32(v329) <= base.Ui32(int32(16511)) {
							v334 = int32(128)
							v335 = v329 - v334
							v339 = int32(base.Ui32(v335)>>(uint(int32(8))%32)) | v334
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v339)
							v384 = v335
							v386 = v103 + int32(10)
						} else {
							if base.Ui32(v329) <= base.Ui32(int32(2113663)) {
								v346 = v329 - int32(16512)
								v350 = int32(base.Ui32(v346)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v350)
								v377 = v346
								v378 = v105
							} else {
								if base.Ui32(v329) <= base.Ui32(int32(270549119)) {
									v357 = v329 - int32(2113664)
									v370 = v357
									v371 = v103 + int32(10)
									v372 = int32(base.Ui32(v357)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v363 = v329 - int32(270549120)
									v365 = int32(base.Ui32(v363) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v365)
									v370 = v363
									v371 = v103 + int32(11)
									v372 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v372)
								v375 = int32(base.Ui32(v370) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v375)
								v377 = v370
								v378 = v371
							}
							v380 = int32(base.Ui32(v377) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 1, 1))) = uint8(v380)
							v384 = v377
							v386 = v378 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v384)
					v389 = v386 + int32(1)
					if v33 != 0 {
						v392 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v450 = v392
							v451 = v389
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v397 = int32(128)
								v398 = v392 - v397
								v402 = int32(base.Ui32(v398)>>(uint(int32(8))%32)) | v397
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 1, 1))) = uint8(v402)
								v450 = v398
								v451 = v386 + int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v409 = v392 - int32(16512)
									v413 = int32(base.Ui32(v409)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v413)
									v440 = v389
									v442 = v409
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v418 = v392 - int32(2113664)
										v433 = int32(base.Ui32(v418)>>(uint(int32(24))%32)) | int32(-32)
										v434 = v418
										v435 = v386 + int32(2)
									} else {
										v426 = v392 - int32(270549120)
										v428 = int32(base.Ui32(v426) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 2, 1))) = uint8(v428)
										v433 = int32(240)
										v434 = v426
										v435 = v386 + int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v433)
									v438 = int32(base.Ui32(v434) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))) = uint8(v438)
									v440 = v435
									v442 = v434
								}
								v444 = int32(base.Ui32(v442) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 1, 1))) = uint8(v444)
								v450 = v442
								v451 = v440 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v450)
						v454 = v451 + int32(1)
						v455 = base.I32_wrap_i64(l1)
						if base.Ui32(v455) < base.Ui32(int32(128)) {
							v510 = v455
							v512 = v454
						} else {
							if base.Ui32(v455) <= base.Ui32(int32(16511)) {
								v460 = int32(128)
								v461 = v455 - v460
								v465 = int32(base.Ui32(v461)>>(uint(int32(8))%32)) | v460
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 1, 1))) = uint8(v465)
								v510 = v461
								v512 = v451 + int32(2)
							} else {
								if base.Ui32(v455) <= base.Ui32(int32(2113663)) {
									v472 = v455 - int32(16512)
									v476 = int32(base.Ui32(v472)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v476)
									v503 = v472
									v504 = v454
								} else {
									if base.Ui32(v455) <= base.Ui32(int32(270549119)) {
										v483 = v455 - int32(2113664)
										v496 = v483
										v497 = v451 + int32(2)
										v498 = int32(base.Ui32(v483)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v489 = v455 - int32(270549120)
										v491 = int32(base.Ui32(v489) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 2, 1))) = uint8(v491)
										v496 = v489
										v497 = v451 + int32(3)
										v498 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v498)
									v501 = int32(base.Ui32(v496) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))) = uint8(v501)
									v503 = v496
									v504 = v497
								}
								v506 = int32(base.Ui32(v503) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 1, 1))) = uint8(v506)
								v510 = v503
								v512 = v504 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v510)
						v519 = v512 + int32(1)
					} else {
						v519 = v389
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v575 = v30
						v576 = v519
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v524 = int32(128)
							v525 = v30 - v524
							v529 = int32(base.Ui32(v525)>>(uint(int32(8))%32)) | v524
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v529)
							v575 = v525
							v576 = v519 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v536 = v30 - int32(16512)
								v540 = int32(base.Ui32(v536)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v540)
								v567 = v519
								v568 = v536
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v547 = v30 - int32(2113664)
									v560 = v519 + int32(1)
									v561 = v547
									v562 = int32(base.Ui32(v547)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v553 = v30 - int32(270549120)
									v555 = int32(base.Ui32(v553) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 1, 1))) = uint8(v555)
									v560 = v519 + int32(2)
									v561 = v553
									v562 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v562)
								v565 = int32(base.Ui32(v561) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))) = uint8(v565)
								v567 = v560
								v568 = v561
							}
							v570 = int32(base.Ui32(v568) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 1, 1))) = uint8(v570)
							v575 = v568
							v576 = v567 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))) = uint8(v575)
					return v576 + int32(1)
				} else {
					v581 = v313 + v107
					v588 = v581 + l3 + (v107 ^ int32(-1)) | v34 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v588)
					return v581
				}
			}
		}
	} else {
		v99 = v38
		v102 = v39
		v103 = v102 + v99
		v105 = v103 + int32(9)
		v107 = v103 + int32(8)
		if v33 != 0 {
			v111 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
			if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
				v168 = v111
				v171 = int32(1)
			} else {
				if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
					v117 = int32(128)
					v118 = v111 - v117
					v122 = int32(base.Ui32(v118)>>(uint(int32(8))%32)) | v117
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v122)
					v168 = v118
					v171 = int32(2)
				} else {
					if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
						v128 = v111 - int32(16512)
						v132 = int32(base.Ui32(v128)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v132)
						v159 = v128
						v160 = int32(1)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
							v138 = v111 - int32(2113664)
							v151 = v138
							v152 = int32(base.Ui32(v138)>>(uint(int32(24))%32)) | int32(-32)
							v153 = int32(2)
						} else {
							v145 = v111 - int32(270549120)
							v147 = int32(base.Ui32(v145) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v147)
							v151 = v145
							v152 = int32(240)
							v153 = int32(3)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v152)
						v157 = int32(base.Ui32(v151) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v153)), 0, 1))) = uint8(v157)
						v159 = v151
						v160 = v153
					}
					v164 = int32(base.Ui32(v159) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v160)), 1, 1))) = uint8(v164)
					v168 = v159
					v171 = v160 + int32(2)
				}
			}
			v172 = v171 + v107
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v168)
			v175 = v171 + int32(1)
			v176 = base.I32_wrap_i64(l1)
			if base.Ui32(v176) < base.Ui32(int32(128)) {
				v235 = v176
				v237 = v175
			} else {
				v179 = v175 + v107
				if base.Ui32(v176) <= base.Ui32(int32(16511)) {
					v182 = int32(128)
					v183 = v176 - v182
					v187 = int32(base.Ui32(v183)>>(uint(int32(8))%32)) | v182
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v187)
					v235 = v183
					v237 = v171 + int32(2)
				} else {
					if base.Ui32(v176) <= base.Ui32(int32(2113663)) {
						v194 = v176 - int32(16512)
						v198 = int32(base.Ui32(v194)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v198)
						v226 = v175
						v227 = v194
					} else {
						if base.Ui32(v176) <= base.Ui32(int32(270549119)) {
							v205 = v176 - int32(2113664)
							v218 = v171 + int32(2)
							v219 = v205
							v220 = int32(base.Ui32(v205)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v211 = v176 - int32(270549120)
							v213 = int32(base.Ui32(v211) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 2, 1))) = uint8(v213)
							v218 = v171 + int32(3)
							v219 = v211
							v220 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v220)
						v224 = int32(base.Ui32(v219) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v107)), 0, 1))) = uint8(v224)
						v226 = v218
						v227 = v219
					}
					v230 = int32(base.Ui32(v227) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v107)), 1, 1))) = uint8(v230)
					v235 = v227
					v237 = v226 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v237)), 0, 1))) = uint8(v235)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
			v243 = v237 + int32(1)
		} else {
			v243 = int32(1)
		}
		if base.Ui32(v30) < base.Ui32(int32(128)) {
			v306 = v30
			v308 = v243
		} else {
			v250 = v243 + v107
			if base.Ui32(v30) <= base.Ui32(int32(16511)) {
				v253 = int32(128)
				v254 = v30 - v253
				v258 = int32(base.Ui32(v254)>>(uint(int32(8))%32)) | v253
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v258)
				v306 = v254
				v308 = v243 + int32(1)
			} else {
				if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
					v265 = v30 - int32(16512)
					v269 = int32(base.Ui32(v265)>>(uint(int32(16))%32)) | int32(192)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v269)
					v297 = v265
					v298 = v243
				} else {
					if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
						v274 = v30 - int32(2113664)
						v289 = v274
						v290 = int32(base.Ui32(v274)>>(uint(int32(24))%32)) | int32(-32)
						v291 = v243 + int32(1)
					} else {
						v282 = v30 - int32(270549120)
						v284 = int32(base.Ui32(v282) >> (uint(int32(24)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))) = uint8(v284)
						v289 = v282
						v290 = int32(240)
						v291 = v243 + int32(2)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v290)
					v295 = int32(base.Ui32(v289) >> (uint(int32(16)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v107)), 0, 1))) = uint8(v295)
					v297 = v289
					v298 = v291
				}
				v302 = int32(base.Ui32(v297) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v107)), 1, 1))) = uint8(v302)
				v306 = v297
				v308 = v298 + int32(2)
			}
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v107)), 0, 1))) = uint8(v306)
		v313 = v308 + int32(1)
		if int32(17) <= v313+l3 {
			v318 = v34 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v318)
			v323 = l3 + v308 - int32(14)
			if base.Ui32(int32(16510)) < base.Ui32(v323) {
				v328 = int32(2)
			} else {
				v328 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v323))
			}
			v329 = v328 + v323
			if base.Ui32(v329) < base.Ui32(int32(128)) {
				v384 = v329
				v386 = v105
			} else {
				if base.Ui32(v329) <= base.Ui32(int32(16511)) {
					v334 = int32(128)
					v335 = v329 - v334
					v339 = int32(base.Ui32(v335)>>(uint(int32(8))%32)) | v334
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))) = uint8(v339)
					v384 = v335
					v386 = v103 + int32(10)
				} else {
					if base.Ui32(v329) <= base.Ui32(int32(2113663)) {
						v346 = v329 - int32(16512)
						v350 = int32(base.Ui32(v346)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v350)
						v377 = v346
						v378 = v105
					} else {
						if base.Ui32(v329) <= base.Ui32(int32(270549119)) {
							v357 = v329 - int32(2113664)
							v370 = v357
							v371 = v103 + int32(10)
							v372 = int32(base.Ui32(v357)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v363 = v329 - int32(270549120)
							v365 = int32(base.Ui32(v363) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2, 1))) = uint8(v365)
							v370 = v363
							v371 = v103 + int32(11)
							v372 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v372)
						v375 = int32(base.Ui32(v370) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v375)
						v377 = v370
						v378 = v371
					}
					v380 = int32(base.Ui32(v377) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 1, 1))) = uint8(v380)
					v384 = v377
					v386 = v378 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v384)
			v389 = v386 + int32(1)
			if v33 != 0 {
				v392 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
				if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
					v450 = v392
					v451 = v389
				} else {
					if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
						v397 = int32(128)
						v398 = v392 - v397
						v402 = int32(base.Ui32(v398)>>(uint(int32(8))%32)) | v397
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 1, 1))) = uint8(v402)
						v450 = v398
						v451 = v386 + int32(2)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
							v409 = v392 - int32(16512)
							v413 = int32(base.Ui32(v409)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v413)
							v440 = v389
							v442 = v409
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
								v418 = v392 - int32(2113664)
								v433 = int32(base.Ui32(v418)>>(uint(int32(24))%32)) | int32(-32)
								v434 = v418
								v435 = v386 + int32(2)
							} else {
								v426 = v392 - int32(270549120)
								v428 = int32(base.Ui32(v426) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 2, 1))) = uint8(v428)
								v433 = int32(240)
								v434 = v426
								v435 = v386 + int32(3)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))) = uint8(v433)
							v438 = int32(base.Ui32(v434) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))) = uint8(v438)
							v440 = v435
							v442 = v434
						}
						v444 = int32(base.Ui32(v442) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 1, 1))) = uint8(v444)
						v450 = v442
						v451 = v440 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))) = uint8(v450)
				v454 = v451 + int32(1)
				v455 = base.I32_wrap_i64(l1)
				if base.Ui32(v455) < base.Ui32(int32(128)) {
					v510 = v455
					v512 = v454
				} else {
					if base.Ui32(v455) <= base.Ui32(int32(16511)) {
						v460 = int32(128)
						v461 = v455 - v460
						v465 = int32(base.Ui32(v461)>>(uint(int32(8))%32)) | v460
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 1, 1))) = uint8(v465)
						v510 = v461
						v512 = v451 + int32(2)
					} else {
						if base.Ui32(v455) <= base.Ui32(int32(2113663)) {
							v472 = v455 - int32(16512)
							v476 = int32(base.Ui32(v472)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v476)
							v503 = v472
							v504 = v454
						} else {
							if base.Ui32(v455) <= base.Ui32(int32(270549119)) {
								v483 = v455 - int32(2113664)
								v496 = v483
								v497 = v451 + int32(2)
								v498 = int32(base.Ui32(v483)>>(uint(int32(24))%32)) | int32(-32)
							} else {
								v489 = v455 - int32(270549120)
								v491 = int32(base.Ui32(v489) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 2, 1))) = uint8(v491)
								v496 = v489
								v497 = v451 + int32(3)
								v498 = int32(240)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v498)
							v501 = int32(base.Ui32(v496) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))) = uint8(v501)
							v503 = v496
							v504 = v497
						}
						v506 = int32(base.Ui32(v503) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 1, 1))) = uint8(v506)
						v510 = v503
						v512 = v504 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))) = uint8(v510)
				v519 = v512 + int32(1)
			} else {
				v519 = v389
			}
			if base.Ui32(v30) < base.Ui32(int32(128)) {
				v575 = v30
				v576 = v519
			} else {
				if base.Ui32(v30) <= base.Ui32(int32(16511)) {
					v524 = int32(128)
					v525 = v30 - v524
					v529 = int32(base.Ui32(v525)>>(uint(int32(8))%32)) | v524
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v529)
					v575 = v525
					v576 = v519 + int32(1)
				} else {
					if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
						v536 = v30 - int32(16512)
						v540 = int32(base.Ui32(v536)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v540)
						v567 = v519
						v568 = v536
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
							v547 = v30 - int32(2113664)
							v560 = v519 + int32(1)
							v561 = v547
							v562 = int32(base.Ui32(v547)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v553 = v30 - int32(270549120)
							v555 = int32(base.Ui32(v553) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 1, 1))) = uint8(v555)
							v560 = v519 + int32(2)
							v561 = v553
							v562 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))) = uint8(v562)
						v565 = int32(base.Ui32(v561) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))) = uint8(v565)
						v567 = v560
						v568 = v561
					}
					v570 = int32(base.Ui32(v568) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 1, 1))) = uint8(v570)
					v575 = v568
					v576 = v567 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))) = uint8(v575)
			return v576 + int32(1)
		} else {
			v581 = v313 + v107
			v588 = v581 + l3 + (v107 ^ int32(-1)) | v34 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))) = uint8(v588)
			return v581
		}
	}
}
