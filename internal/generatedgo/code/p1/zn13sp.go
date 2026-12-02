package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13sp_instr_hpop12get_psi_infoEv(m *base.Module, l0 int32) int32 {
	return int32(18769228)
}
func F__ZN13sp_instr_hpop7executeEP3THDPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v6 != 0 {
		v8 = v5 + int32(40)
		v12 = v6
		for {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			if v14 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v14 - int32(1)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
			}
			v28 = v12 - int32(1)
			if v28 != 0 {
				v12 = v28
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33 + int32(1)
	return int32(0)
}
func F__ZN13sp_instr_jump8opt_moveEjP4ListI17sp_instr_opt_metaE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v7) < base.Ui32(v6) {
		v9 = m.G1
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
		v14 = F_thd_alloc(m, v12, int32(8))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v14 == int32(0) {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = l0 + int32(36)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(18584248)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v14
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v42 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
				return
			}
		}
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v22 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v23
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
		return
	}
}
func F__ZN13sp_instr_jump9backpatchEjP11sp_pcontext(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l1
	return
}
func F__ZN13sp_instr_stmt10invalidateEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 1))) = uint8(v2)
	return
}
func F__ZN13sp_instr_stmt7executeEP3THDPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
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
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v316 int64
	_ = v316
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v325 int64
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v342 int64
	_ = v342
	var v347 int32
	_ = v347
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v383 int64
	_ = v383
	var v391 int64
	_ = v391
	var v393 int64
	_ = v393
	var v394 int64
	_ = v394
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v423 int64
	_ = v423
	var v425 int64
	_ = v425
	var v426 int64
	_ = v426
	var v429 int64
	_ = v429
	var v430 int64
	_ = v430
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int64
	_ = v445
	var v446 int64
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int64
	_ = v453
	var v454 int64
	_ = v454
	var v456 int64
	_ = v456
	var v458 int32
	_ = v458
	var v461 int64
	_ = v461
	var v462 int64
	_ = v462
	var v465 int64
	_ = v465
	var v466 int64
	_ = v466
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v475 int64
	_ = v475
	var v476 int64
	_ = v476
	var v479 int64
	_ = v479
	var v480 int64
	_ = v480
	var v483 int64
	_ = v483
	var v484 int64
	_ = v484
	var v487 int64
	_ = v487
	var v488 int64
	_ = v488
	var v491 int64
	_ = v491
	var v492 int64
	_ = v492
	var v495 int64
	_ = v495
	var v496 int64
	_ = v496
	var v499 int64
	_ = v499
	var v500 int64
	_ = v500
	var v503 int64
	_ = v503
	var v504 int64
	_ = v504
	var v507 int64
	_ = v507
	var v508 int64
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v558 int64
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int64
	_ = v567
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v603 int32
	_ = v603
	var v604 int64
	_ = v604
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v632 int64
	_ = v632
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v660 int32
	_ = v660
	var v667 int32
	_ = v667
	var v671 int32
	_ = v671
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v692 int64
	_ = v692
	v4 = int32(0)
	v13 = int64(0)
	v14 = m.G0
	v16 = v14 - int32(880)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 304, 4))) = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 296, 8))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = v13
	v26, v26__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(8), v26, v26__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 256, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 8))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v4
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))))
	goto L2
L1:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	if v667 != 0 {
		goto L139
	} else {
		goto L140
	}
L2:
	;
	v37 = v16 + int32(8)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 152, 8))) = v38
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 8))) = v40
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10248, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 160, 8))) = v42
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10096, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 128, 8))) = v44
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 144, 8))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 268, 4))) = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 264, 4))) = v50
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 120, 8))) = v52
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10088, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 136, 8))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 260, 4))) = v56
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10240, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 256, 4))) = v60
	base.MemoryCopy(m, v16+int32(184), l1+int32(5112), int32(76))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v70 = F__Z11alloc_queryP3THDPKcm(m, l1, v68, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 556, 4)))
	v660 = base.B2i32(v651 == int32(5))
	goto L1
L4:
	;
	v603 = int32(m.ExcTag)
	v604 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	if v607 != 0 {
		goto L128
	} else {
		goto L129
	}
L5:
	;
	if v70 != 0 {
		v660 = int32(1)
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v73 = int32(0)
	v78 = int32(16)
	v81 = F_init_dynamic_array2(m, v73, v16+int32(852), int32(4), v73, v78, v78, v73)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v84 = l1 - int32(-64)
	v85 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 332, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 316, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 2))) = uint16(v85)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 324, 8))) = int64(2199023255552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 320, 4))) = v16 + int32(338)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	goto L9
L8:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 1))))
	if v275 == int32(1) {
		goto L54
	} else {
		goto L55
	}
L9:
	;
	v103 = l0 + int32(4)
	goto L12
L10:
	;
	v269 = v205
	goto L8
L11:
	;
	v233 = int32(m.ExcTag)
	v234 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 1))))
	if v237 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L12:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	if v113 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
	F_my_qsort(m, v135, v116, int32(4), int32(16703))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L11
	} else {
		goto L24
	}
L14:
	;
	goto L13
L15:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 856, 4)))
	if v116 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 788, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32) int32)(m, v113)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L11
	} else {
		goto L19
	}
L18:
	;
	v269 = v4
	goto L8
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 312, 4))) = v119
	if v119 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v103 = v113 + int32(24)
	goto L12
L21:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v124 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v131 = F_insert_dynamic(m, v16+int32(852), v16+int32(312))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	goto L20
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 856, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10480, 4))) = v140
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
	v147 = v140
	v149 = v143
	v150 = int32(0)
	v151 = v143
	goto L25
L25:
	;
	if base.Ui32(v149) <= base.Ui32(v151+v147<<(uint(int32(2))%32)-int32(4)) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v189 = F__ZN6String6appendEPKcm(m, v16+int32(316), v150+v99, v98-v150)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L11
	} else {
		goto L34
	}
L27:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	v169 = F__ZN6String6appendEPKcm(m, v16+int32(316), v150+v99, v167-v150)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L11
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v171 = int32(1)
	if v169 != 0 {
		v269 = v171
		goto L8
	} else {
		goto L31
	}
L31:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32) int32)(m, v166, l1, v16+int32(316))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	if v176 != 0 {
		v269 = v171
		goto L8
	} else {
		goto L33
	}
L33:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 856, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
	v147 = v183
	v149 = v149 + int32(4)
	v150 = v180 + v181
	v151 = v184
	goto L25
L34:
	;
	v191 = int32(1)
	if v189 != 0 {
		v269 = v191
		goto L8
	} else {
		goto L35
	}
L35:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 324, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v198 = F_alloc_root(m, v192, v193+v194+int32(76))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L11
	} else {
		goto L36
	}
L36:
	;
	if v198 == int32(0) {
		v269 = v191
		goto L8
	} else {
		goto L37
	}
L37:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 324, 4)))
	if v202 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 320, 4)))
	base.MemoryCopy(m, v198, v203, v202)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v205 = int32(0)
	v206 = v198 + v202
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))) = uint8(v205)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1, 2))) = uint16(v209)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 324, 4)))
	v214 = l1 + int32(5216)
	v215 = F___pthread_mutex_lock(m, v214)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v198
	v219 = F___pthread_mutex_unlock(m, v214)
	mBase = m.M
	goto L10
L41:
	;
	v240 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 1))) = uint8(v240)
	goto L44
L42:
	;
	goto L43
L43:
	;
	goto L49
L44:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 320, 4)))
	F_my_free(m, v242)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L4
	} else {
		goto L48
	}
L47:
	;
	goto L45
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	F_delete_dynamic(m, v16+int32(852))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	{
		m.ExcTag = uint32(v233)
		m.ExcVals[0] = uint64(v234)
		m.ExcPending = 1
	}
	goto L4
L51:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L4
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 1))) = uint8(v278)
	goto L57
L55:
	;
	goto L56
L56:
	;
	goto L62
L57:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 320, 4)))
	F_my_free(m, v280)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L56
L59:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L4
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	F_delete_dynamic(m, v16+int32(852))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v299 = int32(1)
	if v269 != 0 {
		v660 = v299
		goto L1
	} else {
		goto L67
	}
L64:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L4
	} else {
		goto L66
	}
L65:
	;
	goto L63
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	F__Z17general_log_writeP3THD19enum_server_commandPKcm(m, l1, int32(3), v301, v302)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L4
	} else {
		goto L68
	}
L68:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v307 = F__ZN11Query_cache21send_result_to_clientEP3THDPcj(m, l1, v305, v306)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L4
	} else {
		goto L70
	}
L69:
	;
	v554 = l1 + int32(5216)
	v555 = F___pthread_mutex_lock(m, v554)
	mBase = m.M
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = v556
	v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 296, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8))) = v558
	v560 = F___pthread_mutex_unlock(m, v554)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10480, 4))) = int32(0)
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 556, 4)))
	if v564 == int32(5) {
		v660 = v299
		goto L1
	} else {
		goto L120
	}
L70:
	;
	if v307 <= int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v312 = v16 + int32(8)
	v313, v313__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1, int32(10256), v313, v313__h)
	v316 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10096, 8))) = v316
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10240, 8))) = v316
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8))) = v316
	v322, v322__h = 0x100, 0x0
	base.Simd_p_v128_store(m, l1, int32(10220), v322, v322__h)
	v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3792, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10248, 8))) = v325
	if v312 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	goto L73
L73:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4))) = int32(0)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2792, 4))) = v515 + int32(1)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 4, 4)))
	if v521 == int32(162) {
		goto L111
	} else {
		goto L112
	}
L74:
	;
	v360 = F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr(m, l0+int32(36), l1, l2, int32(0), l0)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L4
	} else {
		goto L83
	}
L75:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1928, 1))))
	if v347&int32(41) != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	v332 = int32(0)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4396, 4)))
	v338 = base.B2i32(v329&int32(3) == v332) & base.B2i32(v335 != v332)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 278, 1))) = uint8(v338)
	if v338 == v332 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v342 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10088, 8))) = v342
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10104, 8))) = v342
	goto L75
L78:
	;
	base.MemoryFill(m, l1+int32(5112), int32(0), int32(80))
	goto L74
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5184, 4))) = int32(0)
	goto L74
L81:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 556, 4)))
	if v404 == int32(2) {
		goto L91
	} else {
		goto L92
	}
L82:
	;
	v376 = m.G0
	v377 = int32(16)
	v378 = v376 - v377
	m.G0 = v378
	v381 = F___clock_gettime(m, int32(1), v378)
	mBase = m.M
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 8)))
	v383 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4))))
	m.G0 = v378 + v377
	goto L89
L83:
	;
	if v360 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))))
	if v365 != 0 {
		v372 = int32(1)
		goto L82
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v367 = int32(0)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 556, 4)))
	if v369 != int32(2) {
		v401 = v367
		goto L81
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v372 = v367
	goto L82
L89:
	;
	v391 = base.I64_div_u_s(v383+v382*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7464, 8))) = v391
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1840, 8)))
	v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7456, 8)))
	if base.Ui64(v391) < base.Ui64(v393+v394) {
		v401 = v372
		goto L81
	} else {
		goto L90
	}
L90:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v397 | int32(2048)
	v401 = v372
	goto L81
L91:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1212, 4)))
	F__ZN8Protocol13end_statementEv(m, v407)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L4
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	F__ZN11Query_cache13end_of_resultEP3THD(m, l1)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L4
	} else {
		goto L95
	}
L94:
	;
	goto L93
L95:
	;
	if v401 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	F__Z18log_slow_statementP3THD(m, l1)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L4
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))) = uint8(v35)
	v416 = v16 + int32(8)
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8)))
	v420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8))) = v419 + v420
	v423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10248, 8))) = v423
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10096, 8)))
	v426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10096, 8))) = v425 + v426
	v429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
	v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8))) = v429 + v430
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10220, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10220, 4))) = v433 | v434
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10224, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10224, 4))) = v437 + v438
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10232, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10232, 4))) = v441 + v442
	v445 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10240, 8)))
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10240, 8))) = v445 + v446
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10228, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10228, 4))) = v449 + v450
	v453 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10264, 8)))
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 168, 8)))
	if base.Ui64(v454) < base.Ui64(v453) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L98
L100:
	;
	goto L69
L101:
	;
	v456 = v453
	goto L103
L102:
	;
	v456 = v454
	goto L103
L103:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10264, 8))) = v456
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 278, 1))))
	if v458 == int32(1) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v461 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10104, 8)))
	v462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10104, 8))) = v461 + v462
	v465 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10088, 8)))
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 136, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10088, 8))) = v465 + v466
	goto L106
L105:
	;
	goto L106
L106:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5184, 4)))
	if v469 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	goto L100
L108:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 248, 4)))
	if v472 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5112, 8)))
	v476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5112, 8))) = v475 + v476
	v479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5120, 8)))
	v480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5120, 8))) = v479 + v480
	v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5128, 8)))
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5128, 8))) = v483 + v484
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5136, 8)))
	v488 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5136, 8))) = v487 + v488
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5144, 8)))
	v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 208, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5144, 8))) = v491 + v492
	v495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5152, 8)))
	v496 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 216, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5152, 8))) = v495 + v496
	v499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5160, 8)))
	v500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 224, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5160, 8))) = v499 + v500
	v503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5168, 8)))
	v504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 232, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5168, 8))) = v503 + v504
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5176, 8)))
	v508 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 240, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5176, 8))) = v507 + v508
	goto L107
L110:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 4, 4))) = v512
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v546 + int32(1)
	goto L69
L111:
	;
	goto L110
L112:
	;
	if v521 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10504, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10504, 4))) = v526 + int32(1)
	goto L110
L114:
	;
	goto L115
L115:
	;
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521<<(uint(int32(2))%32))), 27473744, 1))))
	if v532&int32(4) != 0 {
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v535 = F__Z15is_update_query16enum_sql_command(m, v521)
	mBase = m.M
	if v535 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10508, 4))) = v536 + int32(1)
	goto L110
L118:
	;
	goto L119
L119:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10512, 4))) = v540 + int32(1)
	goto L111
L120:
	;
	v567 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 544, 8))) = v567
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 8, 8))) = v567
	v571 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 17, 2))) = uint16(v571)
	v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 564, 1))))
	if v573 == v571 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L3
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 536, 8))) = int64(0)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 688, 4)))
	v581 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 80, 4))) = v581
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 16, 1))) = uint8(v581)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 560, 4)))
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 564, 1))))
	if v587 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v588 = v585
	goto L127
L126:
	;
	v588 = v581
	goto L127
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 556, 4))) = v588
	goto L121
L128:
	;
	v611 = v607
	goto L131
L129:
	;
	goto L130
L130:
	;
	{
		m.ExcTag = uint32(v603)
		m.ExcVals[0] = uint64(v604)
		m.ExcPending = 1
	}
	goto L138
L131:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 24, 4)))
	if v611 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L130
L133:
	;
	if v621 != 0 {
		v611 = v621
		goto L131
	} else {
		goto L137
	}
L134:
	;
	F_dlfree(m, v611)
	mBase = m.M
	goto L133
L135:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v625 == int32(0) {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v629 = F_malloc_usable_size(m, v611)
	mBase = m.M
	v632 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v629))
	goto L134
L137:
	;
	goto L132
L138:
	;
	return int32(0)
L139:
	;
	v671 = v667
	goto L142
L140:
	;
	goto L141
L141:
	;
	m.G0 = v16 + int32(880)
	return v660
L142:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 24, 4)))
	if v671 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L141
L144:
	;
	if v681 != 0 {
		v671 = v681
		goto L142
	} else {
		goto L148
	}
L145:
	;
	F_dlfree(m, v671)
	mBase = m.M
	goto L144
L146:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v685 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v689 = F_malloc_usable_size(m, v671)
	mBase = m.M
	v692 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v689))
	goto L145
L148:
	;
	goto L143
}
func F__ZN13sp_lex_cursor11query_arenaEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(4808)
}
func F__ZN13sp_lex_cursorC2EP3THDPK3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v62 int64
	_ = v62
	v5 = m.G0
	v6 = F__ZN3LEXC2Ev(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = int32(18584248)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4804, 4))) = v10
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4792, 4))) = v10
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4800, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16767932)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4796, 4))) = v6 + int32(4792)
		F__ZN3LEX5startEP3THD(m, v6, l1)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			v23 = int32(m.ExcTag)
			v24 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			v27 = F__ZN3LEXD2Ev(m, v6)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
			} else {
				{
					m.ExcTag = uint32(v23)
					m.ExcVals[0] = uint64(v24)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4396, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4396, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4444, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4444, 4))) = v32
			v34 = int32(4476)
			v38 = int32(4492)
			base.Simd_p_fx348(m, l2, v6)
			v42 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4057, 1))) = uint8(v42)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4396, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4824, 2))) = uint16(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4820, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4812, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(17582320)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4816, 4))) = v45 + int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4808, 4))) = int32(17582348)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4836, 8))) = int64(0)
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4828, 8))) = v62
			return v6
		}
	}
}
