package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL26create_json_schema_maximumP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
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
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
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
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16746900)
		} else {
		}
		return v7
	}
}
func F__ZL26do_outer_field_to_null_strPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v4 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v7 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v24)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			if v26 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v27, v28, v26)
			} else {
			}
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
			if v10&v11 == int32(0) {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v24 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v24)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				if v26 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					base.MemoryCopy(m, v27, v28, v26)
				} else {
				}
				return
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				if v16 != 0 {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					base.MemoryFill(m, v17, int32(0), v16)
				} else {
				}
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v21 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v21)
				return
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if v16 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			base.MemoryFill(m, v17, int32(0), v16)
		} else {
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v21 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v21)
		return
	}
}
func F__ZL26get_schema_triggers_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v139 int64
	_ = v139
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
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
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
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
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v249 int32
	_ = v249
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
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
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int64
	_ = v382
	var v383 int64
	_ = v383
	var v384 int32
	_ = v384
	var v388 int64
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v396 int64
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int64
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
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
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int64
	_ = v503
	var v505 int64
	_ = v505
	var v507 int32
	_ = v507
	var v508 int64
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v531 int64
	_ = v531
	var v532 int64
	_ = v532
	var v537 int64
	_ = v537
	var v540 int64
	_ = v540
	var v547 int32
	_ = v547
	var v548 int64
	_ = v548
	var v549 int64
	_ = v549
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int64
	_ = v563
	var v567 int64
	_ = v567
	var v568 int64
	_ = v568
	var v570 int64
	_ = v570
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v596 int32
	_ = v596
	var v597 int64
	_ = v597
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v667 int32
	_ = v667
	var v693 int32
	_ = v693
	var v699 int32
	_ = v699
	v7 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(832)
	m.G0 = v24
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v27 != 0 {
		v699 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v24 + int32(832)
	return v699
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 140, 4)))
	if v29 == int32(0) {
		v699 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v33 = l0 + int32(5244)
	v49 = v7
	goto L4
L4:
	;
	v59 = int32(1)
	v67 = int32(0)
	v79 = v59
	goto L6
L5:
	;
	v699 = int32(0)
	goto L1
L6:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v49<<(uint(int32(3))%32)+v67<<(uint(int32(2))%32))), 0, 4)))
	if v90 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v693 = v49 + int32(1)
	if v693 != int32(3) {
		v49 = v693
		goto L4
	} else {
		goto L148
	}
L8:
	;
	v99 = v90
	goto L11
L9:
	;
	goto L10
L10:
	;
	if v79 != 0 {
		v67 = int32(1)
		v79 = int32(0)
		goto L6
	} else {
		goto L147
	}
L11:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 160, 1))))
	if v59<<(uint(v49)%32) != v112&(int32(0)-v112) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v49<<(uint(int32(2))%32))), 8, 4)))
	if v667 != 0 {
		v99 = v667
		goto L11
	} else {
		goto L146
	}
L14:
	;
	v117 = int32(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4))) = v24 + int32(128)
	v126 = v24 + int32(104)
	v128 = v24 + int32(120)
	v130 = m.G0
	v132 = v130 - int32(16)
	m.G0 = v132
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(112))), 0, 8))) = v134
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	if v136 == v117 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 424, 4)))
	if v172 != 0 {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	m.G0 = v132 + int32(16)
	goto L15
L17:
	;
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v139
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784336, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = v142
	goto L16
L18:
	;
	goto L19
L19:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 420, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 236, 4)))
	if v147 == int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784336, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = v151
	goto L16
L21:
	;
	goto L22
L22:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 436, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = int32(8799994)
	v161 = F_strxmov(m, v154, v153, v132)
	mBase = m.M
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v161 - v162
	goto L16
L23:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 288, 4)))
	base.MemoryCopy(m, v173, v174, v172)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 48, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32, int32, int32) int32)(m, v177, int32(8609833), int32(3), v119)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return int32(0)
L27:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 48, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int32, int32, int32) int32)(m, v187, v188, v189, v119)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 8, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 24, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 48, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32, int32, int32) int32)(m, v195, v196, v197, v119)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4)))
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 160, 1))))
	v206 = v204 << (uint(int32(3)) % 32)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 16834432, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 16834436, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 48, 4)))
	v211 = m.T0[v210].(func(*base.Module, int32, int32, int32, int32) int32)(m, v203, v207, v208, v119)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 48, 4)))
	v219 = m.T0[v218].(func(*base.Module, int32, int32, int32, int32) int32)(m, v214, int32(8609833), int32(3), v119)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 48, 4)))
	v227 = m.T0[v226].(func(*base.Module, int32, int32, int32, int32) int32)(m, v222, v223, v224, v119)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 24, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 48, 4)))
	v235 = m.T0[v234].(func(*base.Module, int32, int32, int32, int32) int32)(m, v230, v231, v232, v119)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v237 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v24 + int32(22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 2))) = uint16(v237)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = int64(343597383680)
	goto L36
L34:
	;
	v626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 1))))
	if v626 == int32(1) {
		goto L137
	} else {
		goto L138
	}
L35:
	;
	v625 = int32(0)
	goto L34
L36:
	;
	v249 = v117
	goto L39
L37:
	;
	if v588 == int32(0) {
		goto L35
	} else {
		goto L136
	}
L38:
	;
	v596 = int32(m.ExcTag)
	v597 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 1))))
	if v600 == int32(1) {
		goto L128
	} else {
		goto L129
	}
L39:
	;
	if base.Ui32(v249) <= base.Ui32(int32(2)) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 36, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 8, 4)))
	if v301 != 0 {
		goto L53
	} else {
		goto L54
	}
L41:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v274 = v99 + int32(168) + v249<<(uint(int32(2))%32)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	if v275 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	if v271 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v289 = v271
	goto L46
L46:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 28, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 48, 4)))
	v295 = m.T0[v294].(func(*base.Module, int32, int32, int32, int32) int32)(m, v291, v292, v289, v119)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L38
	} else {
		goto L52
	}
L47:
	;
	v276 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 831, 1))) = uint8(v276)
	v281 = F__ZN6String6appendEPKcm(m, v24, v24+int32(831), int32(1))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L38
	} else {
		goto L50
	}
L48:
	;
	v284 = v275
	goto L49
L49:
	;
	v286 = F__ZN13Binary_string15append_longlongEx(m, v24+int32(4), base.I64_extend_i32_u(v284))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L38
	} else {
		goto L51
	}
L50:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v284 = v283
	goto L49
L51:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v289 = v288
	goto L46
L52:
	;
	v249 = v249 + int32(1)
	goto L39
L53:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 102, 1))))
	v306 = v302 & (v303 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v306)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v309 = v308
	goto L55
L54:
	;
	v309 = v299
	goto L55
L55:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 72, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 4)))
	if v311 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 102, 1))))
	v316 = v312 & (v313 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))) = uint8(v316)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v319 = v318
	goto L58
L57:
	;
	v319 = v309
	goto L58
L58:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 36, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 108, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 48, 4)))
	v325 = m.T0[v324].(func(*base.Module, int32, int32, int32, int32) int32)(m, v320, v321, v322, v119)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L38
	} else {
		goto L59
	}
L59:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 72, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 124, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 48, 4)))
	v333 = m.T0[v332].(func(*base.Module, int32, int32, int32, int32) int32)(m, v328, v329, v330, v119)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L38
	} else {
		goto L60
	}
L60:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 40, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 48, 4)))
	v341 = m.T0[v340].(func(*base.Module, int32, int32, int32, int32) int32)(m, v336, int32(8721690), int32(3), v119)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L38
	} else {
		goto L61
	}
L61:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 44, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 164, 4)))
	v347 = v345 << (uint(int32(3)) % 32)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16835792, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 16835796, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 48, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32, int32, int32, int32) int32)(m, v344, v348, v349, v119)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L38
	} else {
		goto L62
	}
L62:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 56, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 48, 4)))
	v360 = m.T0[v359].(func(*base.Module, int32, int32, int32, int32) int32)(m, v355, int32(8786445), int32(3), v119)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L38
	} else {
		goto L63
	}
L63:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 60, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 48, 4)))
	v368 = m.T0[v367].(func(*base.Module, int32, int32, int32, int32) int32)(m, v363, int32(8721833), int32(3), v119)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L38
	} else {
		goto L64
	}
L64:
	;
	v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 144, 8)))
	if v370 != int64(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 64, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 4)))
	if v375 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 136, 8)))
	F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string(m, l0, v410, v24+int32(820))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L38
	} else {
		goto L73
	}
L68:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 102, 1))))
	v380 = v376 & (v377 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v380)
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 144, 8)))
	v383 = v382
	goto L70
L69:
	;
	v383 = v370
	goto L70
L70:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
	v388 = base.I64_div_u_s(v383, int64(1000000))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
	m.T0[v391].(func(*base.Module, int32, int32, int32))(m, v384, v24+int32(784), base.I32_wrap_i64(v388))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L38
	} else {
		goto L71
	}
L71:
	;
	v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 144, 8)))
	v396 = base.I64_rem_u_s(v394, int64(1000000))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 808, 4))) = uint32(v396)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 64, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 80, 4)))
	v405 = m.T0[v404].(func(*base.Module, int32, int32, int32) int32)(m, v399, v24+int32(784), int32(2))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L38
	} else {
		goto L72
	}
L72:
	;
	goto L67
L73:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 68, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 820, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 824, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 48, 4)))
	v421 = m.T0[v420].(func(*base.Module, int32, int32, int32, int32) int32)(m, v416, v417, v418, v119)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L38
	} else {
		goto L74
	}
L74:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 76, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 52, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 56, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 48, 4)))
	v429 = m.T0[v428].(func(*base.Module, int32, int32, int32, int32) int32)(m, v424, v425, v426, v119)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L38
	} else {
		goto L75
	}
L75:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 80, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 60, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 64, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 48, 4)))
	v437 = m.T0[v436].(func(*base.Module, int32, int32, int32, int32) int32)(m, v432, v433, v434, v119)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L38
	} else {
		goto L76
	}
L76:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 84, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 68, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 72, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 48, 4)))
	v445 = m.T0[v444].(func(*base.Module, int32, int32, int32, int32) int32)(m, v440, v441, v442, v119)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L38
	} else {
		goto L77
	}
L77:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v447 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v448 = F___pthread_mutex_lock(m, v33)
	mBase = m.M
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v450 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	goto L80
L80:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 3568, 4))) = v497 + int32(1)
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 32, 4)))
	v503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 10112, 8)))
	v505 = v503 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 10112, 8))) = v505
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 48, 4)))
	v508 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 4544, 8)))
	if base.Ui64(v508) < base.Ui64(v505) {
		goto L103
	} else {
		goto L104
	}
L81:
	;
	if v467 != 0 {
		goto L95
	} else {
		goto L96
	}
L82:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v467 = v451
	goto L81
L83:
	;
	goto L84
L84:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v453 - int32(4) {
	case 0, 1:
		goto L91
	default:
		goto L86
	case 4, 5:
		goto L90
	case 6:
		goto L88
	case 8, 9, 10, 11:
		v465 = int32(1927)
		goto L85
	case 12, 13:
		goto L89
	case 14, 15:
		goto L87
	}
L85:
	;
	v467 = v465
	goto L81
L86:
	;
	v465 = int32(0)
	goto L85
L87:
	;
	v467 = int32(1159)
	goto L81
L88:
	;
	v467 = int32(4052)
	goto L81
L89:
	;
	v467 = int32(1053)
	goto L81
L90:
	;
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v459 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v467 = int32(1317)
	goto L81
L92:
	;
	v460 = int32(4192)
	goto L94
L93:
	;
	v460 = int32(1969)
	goto L94
L94:
	;
	v467 = v460
	goto L81
L95:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v468 != 0 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	v491 = F___pthread_mutex_unlock(m, v33)
	mBase = m.M
	v625 = int32(1)
	goto L34
L98:
	;
	F_my_message(m, v467, v486, int32(0))
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L38
	} else {
		goto L102
	}
L99:
	;
	v486 = v468 + int32(4)
	goto L98
L100:
	;
	goto L101
L101:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v472 = int32(1000)
	v475 = base.I32_div_s(v467-v472, v472)
	v476 = int32(2)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+v475<<(uint(v476)%32))), 0, 4)))
	v481 = base.I32_rem_s(v467, v472)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479+v481<<(uint(v476)%32))), 0, 4)))
	v486 = v485
	goto L98
L102:
	;
	goto L97
L103:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v502)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L38
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 1064, 4)))
	if v512 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L105
L107:
	;
	if v576 == int32(0) {
		goto L35
	} else {
		goto L126
	}
L108:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 648, 4)))
	v517 = m.T0[v516].(func(*base.Module, int32, int32) int32)(m, v494, v493)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L38
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 32, 4)))
	v523 = m.G0
	v525 = v523 - int32(16)
	m.G0 = v525
	v528 = F_gettimeofday(m, v525)
	mBase = m.M
	if v528 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L111:
	;
	v576 = v517
	goto L107
L112:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 16, 8))) = v540
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 10640, 4)))
	if v547 != 0 {
		goto L118
	} else {
		goto L119
	}
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v540
	m.G0 = v525 + int32(16)
	goto L112
L114:
	;
	v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 8, 8)))
	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 8)))
	v540 = v531 + v532*int64(1000000)
	goto L113
L115:
	;
	goto L116
L116:
	;
	v537 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v540 = v537 + int64(1)
	goto L113
L117:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 648, 4)))
	v557 = m.T0[v556].(func(*base.Module, int32, int32) int32)(m, v494, v493)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L38
	} else {
		goto L121
	}
L118:
	;
	v548 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 8)))
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 8))) = v548 + (v540 - v549)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 10640, 4))) = int32(0)
	goto L120
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 1064, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 32, 4)))
	v563 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 8))) = v563 + int64(1)
	v567 = F_my_timer_microseconds(m)
	mBase = m.M
	v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 16, 8)))
	v570 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 8, 8))) = v567 - v568 + v570
	F__Z24process_gap_time_trackerP3THDy(m, v561, v567)
	mBase = m.M
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 24, 4)))
	if v574 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v576 = v557
	goto L107
L123:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v561, v574, v567)
	mBase = m.M
	goto L125
L124:
	;
	goto L125
L125:
	;
	goto L122
L126:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 236, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 40, 4)))
	v586 = int32(0)
	v588 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, l0, l2, v583, v582+int32(36), v576, v586, v586)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L38
	} else {
		goto L127
	}
L127:
	;
	goto L37
L128:
	;
	v603 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 1))) = uint8(v603)
	goto L131
L129:
	;
	goto L130
L130:
	;
	{
		m.ExcTag = uint32(v596)
		m.ExcVals[0] = uint64(v597)
		m.ExcPending = 1
	}
	goto L26
L131:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	F_my_free(m, v605)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L130
L133:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L26
	} else {
		goto L135
	}
L134:
	;
	goto L132
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L136:
	;
	v625 = int32(1)
	goto L34
L137:
	;
	v629 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 1))) = uint8(v629)
	goto L140
L138:
	;
	goto L139
L139:
	;
	if v625 == int32(0) {
		goto L13
	} else {
		goto L145
	}
L140:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	F_my_free(m, v631)
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	goto L139
L142:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L26
	} else {
		goto L144
	}
L143:
	;
	goto L141
L144:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L145:
	;
	v699 = int32(1)
	goto L1
L146:
	;
	goto L12
L147:
	;
	goto L7
L148:
	;
	goto L5
}
func F__ZL26list_contains_unique_indexP5TABLEPFbP5FieldPvES3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 644, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = v8
	v15 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 684, 4)))
	if v18 != v15 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v77 = v15 + int32(1)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 644, 4)))
	if base.Ui32(v77) < base.Ui32(v78) {
		v14 = v73
		v15 = v77
		goto L4
	} else {
		goto L24
	}
L7:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v15*int32(120))), 0, 1))))
	if v23&int32(1) == int32(0) {
		v73 = v14
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v30 = v17 + v15*int32(120)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	v35 = v31 + v32*int32(28)
	if v32 == int32(0) {
		v62 = v31
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L9
L11:
	;
	if v62 == v35 {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v42 = v31
	goto L13
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	if v46 != 0 {
		v62 = v42
		goto L11
	} else {
		goto L15
	}
L14:
	;
	v62 = v56
	goto L11
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 484, 4)))
	if v48 != 0 {
		v62 = v42
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v49 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v45, l2)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	if v49 == int32(0) {
		v62 = v42
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v56 = v42 + int32(28)
	if base.Ui32(v56) < base.Ui32(v35) {
		v42 = v56
		goto L13
	} else {
		goto L20
	}
L20:
	;
	goto L14
L21:
	;
	return int32(1)
L22:
	;
	goto L23
L23:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v73 = v68
	goto L6
L24:
	;
	goto L5
}
func F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v59 int32
	_ = v59
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int64
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v298 int64
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v368 int64
	_ = v368
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v401 int64
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int64
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v502 int32
	_ = v502
	var v507 int32
	_ = v507
	var v510 int64
	_ = v510
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int64
	_ = v532
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v556 int64
	_ = v556
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v808 int32
	_ = v808
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v842 int32
	_ = v842
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v870 int32
	_ = v870
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v895 int32
	_ = v895
	var v907 int32
	_ = v907
	var v914 int32
	_ = v914
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v952 int32
	_ = v952
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v986 int32
	_ = v986
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1011 int32
	_ = v1011
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int64
	_ = v1026
	var v1032 int32
	_ = v1032
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1069 int32
	_ = v1069
	var v1083 int32
	_ = v1083
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1119 int32
	_ = v1119
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1136 int32
	_ = v1136
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1213 int32
	_ = v1213
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1228 int32
	_ = v1228
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1251 int32
	_ = v1251
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1264 int32
	_ = v1264
	var v1267 int32
	_ = v1267
	var v1302 int32
	_ = v1302
	var v1306 int32
	_ = v1306
	var v1340 int32
	_ = v1340
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1357 int32
	_ = v1357
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1385 int32
	_ = v1385
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1413 int32
	_ = v1413
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1427 int32
	_ = v1427
	var v1439 int32
	_ = v1439
	v33 = m.G0
	v35 = v33 - int32(48)
	m.G0 = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v39 == v40 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v35 + int32(48)
	return v1439
L2:
	;
	v1439 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v46 = l4 & int32(-501)
	if l5 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v59 = int32(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 28, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 192, 4)))
	if v159&int32(16) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L8:
	;
	v87 = base.AtomicRmwCmpxchg32(m, v42, int32(284), v59, v59+int32(1))
	v88 = base.B2i32(v87 == v59)
	if v88 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v95 = v42 + int32(160)
	if v88 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	if int32(0) <= v87 {
		v59 = v87
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	goto L12
L14:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v95)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 28, 4)))
	if base.Ui32(v103) <= base.Ui32(v102) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	return int32(0)
L18:
	;
	goto L16
L19:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l6+int32(20), l6+int32(32), int32(8))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	v113 = v102
	goto L21
L21:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
	v117 = v114 + v113<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v95
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4))) = v121 + int32(1)
	goto L7
L22:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	v113 = v112
	goto L21
L23:
	;
	goto L26
L24:
	;
	goto L25
L25:
	;
	v175 = l1 - int32(14)
	v183 = l4 & int32(-497)
	if v46 == int32(10) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	v186 = int32(8)
	goto L31
L30:
	;
	v186 = v183
	goto L31
L31:
	;
	v189 = base.B2i32(l1 == int32(13)) & base.B2i32(v46 == int32(10))
	v193 = v37 + int32(12)
	v196 = int32(27585408)
	v199 = int32(0)
	v209 = v199
	v212 = v199
	goto L32
L32:
	;
	v233 = F___pthread_mutex_lock(m, v193)
	mBase = m.M
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235-int32(24))), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235-int32(28))), 0, 4)))
	v243 = v235 - int32(32)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4))) = v243
	if v209&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v1378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1385 = v1378&(v1380-int32(1)) - int32(99)
	if base.Ui32(int32(17)) < base.Ui32(v1385) {
		goto L274
	} else {
		goto L275
	}
L34:
	;
	v445 = F___pthread_mutex_unlock(m, v193)
	mBase = m.M
	if v238 != 0 {
		goto L73
	} else {
		goto L74
	}
L35:
	;
	if v212|(v189^int32(1)) != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250-int32(16))), 0, 4)))
	if v253 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 92, 4)))
	if v254 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v302 = v250
	v303 = v249
	goto L39
L39:
	;
	v304 = int32(24)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302-v304)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4))) = v302 - int32(32)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311-v304)), 0, 4)))
	if base.Ui32(v314) <= base.Ui32(v306) {
		goto L34
	} else {
		goto L52
	}
L40:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 40, 4)))
	if v267 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	F_dlfree(m, v254)
	mBase = m.M
	goto L40
L42:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v258 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v262 = F_malloc_usable_size(m, v254)
	mBase = m.M
	v265 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v262))
	goto L41
L44:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v267, int32(1))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L17
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v271 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 48, 4))) = v271
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 40, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 80, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 12, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4))) = v271
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284-int32(16))), 0, 4)))
	if v287 == v271 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L46
L48:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4)))
	v302 = v301
	v303 = v300
	goto L39
L49:
	;
	F_dlfree(m, v287)
	mBase = m.M
	goto L48
L50:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v291 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v295 = F_malloc_usable_size(m, v287)
	mBase = m.M
	v298 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v295))
	goto L49
L52:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if v316 == v311 {
		goto L34
	} else {
		goto L53
	}
L53:
	;
	v325 = v311
	v326 = v310
	goto L54
L54:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325-int32(20))), 0, 4)))
	if v352 == v244 {
		goto L34
	} else {
		goto L56
	}
L55:
	;
	goto L34
L56:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325-int32(16))), 0, 4)))
	if v356 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 92, 4)))
	if v357 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v404 = v326
	goto L59
L59:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4))) = v405 - int32(32)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 4, 4)))
	if v410 != v411 {
		v325 = v411
		v326 = v409
		goto L54
	} else {
		goto L72
	}
L60:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 40, 4)))
	if v370 != 0 {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	F_dlfree(m, v357)
	mBase = m.M
	goto L60
L62:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v361 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v365 = F_malloc_usable_size(m, v357)
	mBase = m.M
	v368 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v365))
	goto L61
L64:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v370, int32(1))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L17
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v374 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 48, 4))) = v374
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 40, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 80, 4))) = v374
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 12, 4))) = v374
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 4))) = v374
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 4, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387-int32(16))), 0, 4)))
	if v390 == v374 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L66
L68:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v404 = v403
	goto L59
L69:
	;
	F_dlfree(m, v390)
	mBase = m.M
	goto L68
L70:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v394 == int32(0) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v398 = F_malloc_usable_size(m, v390)
	mBase = m.M
	v401 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v398))
	goto L69
L72:
	;
	goto L55
L73:
	;
	v447 = int32(2)
	goto L75
L74:
	;
	v447 = v186
	goto L75
L75:
	;
	if v183 == int32(2) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l6, int32(1), v451)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L17
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	v457 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 32, 4))))
	v461 = int32(0)
	v464 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v244)|v457<<(uint(int64(32))%64), v447, v461, int32(10), l6, v461)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L17
	} else {
		goto L81
	}
L79:
	;
	goto L78
L80:
	;
	goto L33
L81:
	;
	if v464 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v1357 = int32(0)
	goto L80
L83:
	;
	goto L84
L84:
	;
	v473 = base.AtomicLoad32_16u(m, v464, int32(30))
	if v473 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 168, 4)))
	v510 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+int32(26))), 0, 8)))
	v528 = base.I32_wrap_i64(int64(base.Ui64(v510)>>(uint(int64(8))%64))&int64(4278190080) | int64(base.Ui64(v510)>>(uint(int64(24))%64))&int64(16711680) | (int64(base.Ui64(v510)>>(uint(int64(40))%64))&int64(65280) | int64(base.Ui64(v510)>>(uint(int64(56))%64))))
	if base.Ui32(v528) <= base.Ui32(v241) {
		goto L101
	} else {
		goto L102
	}
L86:
	;
	v478 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, v464, int32(30), v478)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v482 = base.AtomicLoad32_16u(m, v464, int32(178))
	if v482&int32(16) != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	goto L85
L90:
	;
	v487 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
	if v487 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v489 = base.AtomicLoad32_16u(m, v464, int32(30))
	if v489 == int32(0) {
		goto L89
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v502 = base.AtomicRmwOr32_16u(m, v464, int32(178), int32(16))
	goto L89
L94:
	;
	v494 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	if base.Ui32((v494-v489)&int32(65535)) <= base.Ui32(v487) {
		goto L89
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v1343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 4)))
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 4, 4)))
	if v1343 != v1344 {
		v209 = base.B2i32(base.Ui32(v241) < base.Ui32(v528))
		v212 = v1340
		goto L32
	} else {
		goto L273
	}
L97:
	;
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l6, v1302-int32(1), v1302)
	mBase = m.M
	v1306 = m.ExcPending
	if v1306 != 0 {
		goto L17
	} else {
		goto L272
	}
L98:
	;
	if l3 != v238 {
		v1340 = int32(1)
		goto L96
	} else {
		goto L258
	}
L99:
	;
	if base.B2i32(base.Ui32(v175) < base.Ui32(int32(-2)))&base.B2i32(int32(6) < l1) == int32(0) {
		goto L145
	} else {
		goto L146
	}
L100:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v788 = F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m, v464, v42, l0, l1, l2, v787)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L17
	} else {
		goto L144
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
	if l1 != int32(13) {
		goto L100
	} else {
		goto L107
	}
L102:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 12, 4)))
	v532 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8))) = v532
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 8))) = v532
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v241
	v538 = int32(16)
	v543 = int32(8)
	v547 = int32(base.Ui32((v531^base.I32_rotr(v531, v538))&int32(-16711936))>>(uint(v543)%32)) ^ base.I32_rotr(v531, v543)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v547
	F__ZNSt3__26vectorI12node_visit_t12ut_allocatorIS1_Lb1EEE9push_backB8ne200100ERKS1_(m, v530, v35+v538)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L17
	} else {
		goto L103
	}
L103:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v175) {
		goto L101
	} else {
		goto L104
	}
L104:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v554 != 0 {
		goto L101
	} else {
		goto L105
	}
L105:
	;
	v556 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 4, 4))))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 72, 4)))
	F__Z25lock_place_prdt_page_lock9page_id_tP12dict_index_tP9que_thr_t(m, base.I64_extend_i32_u(v547)|v556<<(uint(int64(32))%64), v42, v560)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L17
	} else {
		goto L106
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
	goto L100
L107:
	;
	if l3|v238 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v574 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 2))) = uint16(v574)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 2))) = uint16(v574)
	v583 = F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m, l0, int32(4), v35+int32(12), v35+int32(16), l2)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L17
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	if l3 == v238 {
		goto L118
	} else {
		goto L119
	}
L111:
	;
	if v583 != 0 {
		goto L97
	} else {
		goto L112
	}
L112:
	;
	v585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 2))))
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 2))))
	if v585 != v588 {
		goto L97
	} else {
		goto L113
	}
L113:
	;
	if l4&int32(384) == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 2))) = uint16(v585)
	goto L98
L115:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 36, 4)))
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592+v594&int32(1)-int32(6))), 0, 1))))
	if v600&int32(32) == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v606 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 88, 1))) = uint8(v606)
	goto L97
L117:
	;
	v784 = F___pthread_mutex_unlock(m, v625+int32(12))
	mBase = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L118:
	;
	v612 = int32(14)
	goto L120
L119:
	;
	v612 = int32(13)
	goto L120
L120:
	;
	if l3 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v614 = v612
	goto L123
L122:
	;
	v614 = int32(13)
	goto L123
L123:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v616 = F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m, v464, v42, l0, v614, l2, v615)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L17
	} else {
		goto L124
	}
L124:
	;
	if v189&v616 == int32(1) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v624 = F___pthread_mutex_lock(m, v621+int32(12))
	mBase = m.M
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 4, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 4, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 4)))
	if v627 == v628 {
		goto L117
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	if v616 != 0 {
		goto L98
	} else {
		goto L143
	}
L128:
	;
	v642 = v627 - int32(24)
	v644 = (v627 - v628) >> (uint(int32(5)) % 32)
	goto L129
L129:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 4)))
	if v238 != v667 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v675 = F___pthread_mutex_unlock(m, v625+int32(12))
	mBase = m.M
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 80, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 12, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 4, 4))) = v676
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 44, 4))) = v183
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v679)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L17
	} else {
		goto L135
	}
L131:
	;
	v672 = v644 - int32(1)
	if v672 != 0 {
		v642 = v642 - int32(32)
		v644 = v672
		goto L129
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	goto L130
L134:
	;
	goto L117
L135:
	;
	v687 = int32(1)
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 4, 4)))
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 4, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
	if v690 == v691 {
		v808 = v687
		goto L99
	} else {
		goto L136
	}
L136:
	;
	v693 = v690 - v691
	v707 = v693 - int32(24)
	v712 = v693 >> (uint(int32(5)) % 32)
	goto L137
L137:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 4, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	v733 = v732 + v707
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 0, 4)))
	if base.Ui32(v238) < base.Ui32(v734) {
		v808 = v687
		goto L99
	} else {
		goto L139
	}
L138:
	;
	v808 = v687
	goto L99
L139:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 44, 4))) = v447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 80, 4))) = int32(3)
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 12, 4)))
	if v742 != v464 {
		v808 = v687
		goto L99
	} else {
		goto L140
	}
L140:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v738)
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		goto L17
	} else {
		goto L141
	}
L141:
	;
	v749 = v712 - int32(1)
	if v749 != 0 {
		v707 = v707 - int32(32)
		v712 = v749
		goto L137
	} else {
		goto L142
	}
L142:
	;
	goto L138
L143:
	;
	goto L97
L144:
	;
	v808 = v788
	goto L99
L145:
	;
	if v808 == int32(0) {
		goto L97
	} else {
		goto L257
	}
L146:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 84, 1))))
	if v825 != int32(1) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 72, 4)))
	v829 = int32(40)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+v829)), 0, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+v829)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v834
	goto L148
L148:
	;
	goto L154
L149:
	;
	if v856 != 0 {
		goto L158
	} else {
		goto L159
	}
L151:
	;
	goto L149
L152:
	;
	v856 = v854
	goto L151
L153:
	;
	v854 = int32(10)
	goto L152
L154:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	switch v842&int32(2147483647) - int32(2147483646) {
	case 0:
		v854 = int32(6)
		goto L152
	case 1:
		goto L153
	default:
		goto L156
	}
L155:
	;
	v856 = int32(0)
	goto L151
L156:
	;
	v850 = base.AtomicRmwCmpxchg32(m, v196, int32(0), v842, v842+int32(1))
	if v850 != v842 {
		goto L154
	} else {
		goto L157
	}
L157:
	;
	goto L155
L158:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v196)
	mBase = m.M
	v861 = m.ExcPending
	if v861 != 0 {
		goto L17
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	goto L162
L161:
	;
	goto L160
L162:
	;
	v863 = v834 + int32(88)
	v870 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 0, 1))))
	if v870&int32(15) == int32(0) {
		goto L166
	} else {
		goto L167
	}
L163:
	;
	if v1011 != 0 {
		goto L212
	} else {
		goto L213
	}
L165:
	;
	goto L163
L166:
	;
	v876 = int32(10)
	v878 = base.AtomicRmwCmpxchg32(m, v863, int32(4), int32(0), v876)
	v1011 = v878 & v876
	goto L165
L167:
	;
	goto L168
L168:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 0, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 4, 4)))
	v884 = v882 & int32(1073741823)
	v885 = m.G1
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885+int32(4))), 0, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 20, 4)))
	if v884 != v889 {
		goto L173
	} else {
		goto L174
	}
L169:
	;
	v1011 = v1004
	goto L165
L170:
	;
	v1004 = v998
	goto L169
L171:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 16, 4))) = v974
	v977 = v888 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 12, 4))) = v977
	v980 = v834 + int32(104)
	if v974 != v977 {
		goto L208
	} else {
		goto L209
	}
L172:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 8, 4)))
	if v961 == int32(0) {
		v971 = v958
		goto L171
	} else {
		goto L204
	}
L173:
	;
	v914 = int32(56)
	if v884 == int32(1073741822) {
		v998 = v914
		goto L170
	} else {
		goto L180
	}
L174:
	;
	if v881&int32(8) == int32(0) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	if v881&int32(3) != int32(1) {
		goto L173
	} else {
		goto L178
	}
L176:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 20, 4)))
	if int32(0) <= v895 {
		goto L175
	} else {
		goto L177
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 20, 4))) = int32(0)
	v958 = v882 & int32(1073741824)
	goto L172
L178:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v907) {
		v998 = int32(6)
		goto L170
	} else {
		goto L179
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 20, 4))) = v907 + int32(1)
	v1004 = int32(0)
	goto L169
L180:
	;
	if v884 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if v881&int32(128) != 0 {
		goto L187
	} else {
		goto L188
	}
L182:
	;
	if v882 == int32(0) {
		goto L181
	} else {
		goto L185
	}
L183:
	;
	goto L184
L184:
	;
	v1004 = int32(10)
	goto L169
L185:
	;
	if v881&int32(4) != 0 {
		goto L181
	} else {
		goto L186
	}
L186:
	;
	goto L184
L187:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 76, 4)))
	if v926 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	v939 = v889
	goto L189
L189:
	;
	v944 = base.AtomicRmwCmpxchg32(m, v863, int32(4), v882, v939|v882&int32(1073741824))
	if v882 != v944 {
		goto L196
	} else {
		goto L197
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 76, 4))) = int32(-12)
	goto L192
L191:
	;
	goto L192
L192:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 80, 4))) = v834 + int32(104)
	if v931 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v937 = v889 | int32(-2147483648)
	goto L195
L194:
	;
	v937 = v889
	goto L195
L195:
	;
	v939 = v937
	goto L189
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 80, 4))) = int32(0)
	v948 = int32(12)
	if v881&v948 == v948 {
		goto L199
	} else {
		goto L200
	}
L197:
	;
	goto L198
L198:
	;
	if v881&int32(8) == int32(0) {
		v971 = v882
		goto L171
	} else {
		goto L203
	}
L199:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 8, 4)))
	if v952 != 0 {
		v998 = v914
		goto L170
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v1004 = int32(10)
	goto L169
L202:
	;
	goto L201
L203:
	;
	v958 = v882
	goto L172
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 80, 4))) = int32(0)
	if v881&int32(4) != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v970 = int32(56)
	goto L207
L206:
	;
	v970 = int32(10)
	goto L207
L207:
	;
	v1004 = v970
	goto L169
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974-int32(4))), 0, 4))) = v980
	goto L210
L209:
	;
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 72, 4))) = v980
	v986 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 80, 4))) = v986
	if v971 == v986 {
		v998 = v986
		goto L170
	} else {
		goto L211
	}
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 20, 4))) = int32(0)
	v998 = int32(62)
	goto L170
L212:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v863)
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L17
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	goto L216
L215:
	;
	goto L214
L216:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 1280, 4)))
	F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t(m, v35+int32(16), v1019+int32(40), l1, v1022)
	mBase = m.M
	v1024 = m.ExcPending
	if v1024 != 0 {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	goto L221
L218:
	;
	v1025 = int32(m.ExcTag)
	v1026 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v35
	F__ZN14TMLockTrxGuardD2Ev(m, v35+int32(12))
	mBase = m.M
	v1032 = m.ExcPending
	if v1032 != 0 {
		goto L17
	} else {
		goto L220
	}
L219:
	;
	goto L217
L220:
	;
	{
		m.ExcTag = uint32(v1025)
		m.ExcVals[0] = uint64(v1026)
		m.ExcPending = 1
	}
	goto L17
L221:
	;
	goto L225
L222:
	;
	goto L237
L224:
	;
	goto L222
L225:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v1045 = int32(1)
	v1049 = v1044 & int32(2147483647)
	if v1049 != v1045 {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	if v1056 != 0 {
		goto L234
	} else {
		goto L235
	}
L227:
	;
	v1052 = v1044 - v1045
	goto L229
L228:
	;
	v1052 = int32(0)
	goto L229
L229:
	;
	if v1049 != int32(2147483647) {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v1056 = v1052
	goto L232
L231:
	;
	v1056 = int32(0)
	goto L232
L232:
	;
	v1058 = base.AtomicRmwCmpxchg32(m, v196, int32(0), v1044, v1056)
	if v1058 != v1044 {
		goto L225
	} else {
		goto L233
	}
L233:
	;
	goto L226
L234:
	;
	goto L224
L235:
	;
	v1060 = int32(0)
	if base.B2i32(v1043 == v1060)&base.B2i32(v1060 <= v1044) != 0 {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	F___wasilibc_futex_wake_wasix(m, v196, v1049)
	mBase = m.M
	goto L234
L237:
	;
	v1069 = F___pthread_mutex_unlock(m, v863)
	mBase = m.M
	goto L238
L238:
	;
	if v447 == int32(8) {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v1083 = int32(0)
	goto L243
L241:
	;
	goto L242
L242:
	;
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 72, 4)))
	F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t(m, v464, v35+int32(16), v42, v1140)
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		goto L17
	} else {
		goto L256
	}
L243:
	;
	v1111 = base.AtomicRmwCmpxchg32(m, v464, int32(156), v1083, v1083+int32(1))
	v1112 = base.B2i32(v1111 == v1083)
	if v1112 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	v1119 = v464 + int32(32)
	if v1112 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L245:
	;
	if int32(0) <= v1111 {
		v1083 = v1111
		goto L243
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	goto L244
L248:
	;
	goto L247
L249:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v1119)
	mBase = m.M
	v1123 = m.ExcPending
	if v1123 != 0 {
		goto L17
	} else {
		goto L252
	}
L250:
	;
	goto L251
L251:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 72, 4)))
	F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t(m, v464, v35+int32(16), v42, v1127)
	mBase = m.M
	v1129 = m.ExcPending
	if v1129 != 0 {
		goto L17
	} else {
		goto L253
	}
L252:
	;
	goto L251
L253:
	;
	v1132 = base.AtomicRmwSub32(m, v464, int32(156), int32(1))
	if v1132 != int32(-2147483647) {
		goto L145
	} else {
		goto L254
	}
L254:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v1119)
	mBase = m.M
	v1136 = m.ExcPending
	if v1136 != 0 {
		goto L17
	} else {
		goto L255
	}
L255:
	;
	goto L145
L256:
	;
	goto L145
L257:
	;
	goto L98
L258:
	;
	if v183 != int32(10) {
		goto L261
	} else {
		goto L262
	}
L259:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 2))) = uint16(v1267)
	v1357 = int32(1)
	goto L80
L260:
	;
	v1264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 2))))
	v1267 = v1264
	goto L259
L261:
	;
	if v238 != 0 {
		v1267 = int32(2)
		goto L259
	} else {
		goto L271
	}
L262:
	;
	if v238 != 0 {
		goto L261
	} else {
		goto L263
	}
L263:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213+v454<<(uint(int32(3))%32))), 0, 4)))
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 168, 4)))
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 8, 4)))
	if v1219 != int32(-1) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1228 = int32(8)
	v1234 = int32(0)
	v1236 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v1222, int32(base.Ui32((v1219^base.I32_rotr(v1219, int32(16)))&int32(-16711936))>>(uint(v1228)%32))^base.I32_rotr(v1219, v1228), int32(2), l6, v1234, v1234)
	mBase = m.M
	v1237 = m.ExcPending
	if v1237 != 0 {
		goto L17
	} else {
		goto L267
	}
L265:
	;
	goto L266
L266:
	;
	F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m, l6, v454, int32(2))
	mBase = m.M
	v1240 = m.ExcPending
	if v1240 != 0 {
		goto L17
	} else {
		goto L268
	}
L267:
	;
	goto L266
L268:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1217)), 168, 4)))
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 12, 4)))
	if v1242 == int32(-1) {
		goto L260
	} else {
		goto L269
	}
L269:
	;
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1251 = int32(8)
	v1257 = int32(0)
	v1259 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v1245, int32(base.Ui32((v1242^base.I32_rotr(v1242, int32(16)))&int32(-16711936))>>(uint(v1251)%32))^base.I32_rotr(v1242, v1251), int32(2), l6, v1257, v1257)
	mBase = m.M
	v1260 = m.ExcPending
	if v1260 != 0 {
		goto L17
	} else {
		goto L270
	}
L270:
	;
	goto L260
L271:
	;
	goto L260
L272:
	;
	v1340 = int32(0)
	goto L96
L273:
	;
	v1357 = v1340
	goto L80
L274:
	;
	if l5 != 0 {
		v1439 = v1357
		goto L1
	} else {
		goto L279
	}
L275:
	;
	if int32(1)<<(uint(v1385)%32)&int32(139269) == int32(0) {
		goto L274
	} else {
		goto L276
	}
L276:
	;
	F__ZN5mtr_t6commitEv(m, l6)
	mBase = m.M
	v1395 = m.ExcPending
	if v1395 != 0 {
		goto L17
	} else {
		goto L277
	}
L277:
	;
	v1396 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 688, 4))) = v1396
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 160, 4))) = v1396
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 2))) = uint16(v1396)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v1396
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = v1396
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 712, 4))) = v1396
	v1413 = l6 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 176, 4))) = v1413
	v1416 = l6 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 168, 4))) = v1416
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 164, 4))) = v1416
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 172, 4))) = v1413
	v1420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	v1422 = v1420 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v1422)
	goto L278
L278:
	;
	v1439 = v1357
	goto L1
L279:
	;
	F__ZN5mtr_t7releaseEPKv(m, l6, v42+int32(160))
	mBase = m.M
	v1427 = m.ExcPending
	if v1427 != 0 {
		goto L17
	} else {
		goto L280
	}
L280:
	;
	v1439 = v1357
	goto L1
}
func F__ZL26update_checkpoint_intervalP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	F_ma_checkpoint_end(m)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v7
		v9 = F_ma_checkpoint_init(m, v7)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
