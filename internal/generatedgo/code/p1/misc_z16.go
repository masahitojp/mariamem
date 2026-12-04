package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z16crc32_pread_page13pfs_os_file_tPhjm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int64
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v68 int64
	_ = v68
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v101 int64
	_ = v101
	var v106 int64
	_ = v106
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v119 int64
	_ = v119
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v132 int64
	_ = v132
	var v139 int64
	_ = v139
	var v140 int64
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v277 int64
	_ = v277
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v364 int64
	_ = v364
	var v365 int32
	_ = v365
	var v367 int64
	_ = v367
	var v374 int64
	_ = v374
	var v377 int64
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int64
	_ = v385
	var v391 int32
	_ = v391
	var v394 int64
	_ = v394
	var v397 int64
	_ = v397
	var v398 int64
	_ = v398
	var v402 int32
	_ = v402
	var v404 int64
	_ = v404
	var v405 int64
	_ = v405
	var v407 int64
	_ = v407
	var v412 int64
	_ = v412
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v425 int64
	_ = v425
	var v432 int64
	_ = v432
	var v433 int64
	_ = v433
	var v438 int64
	_ = v438
	var v445 int64
	_ = v445
	var v446 int64
	_ = v446
	var v448 int32
	_ = v448
	var v453 int64
	_ = v453
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4))))
	v22 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16875532), l0, l1, base.I64_extend_i32_u(l2)<<(uint(v18)%64), v12, v9+int32(12))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v520
L2:
	;
	return int32(0)
L3:
	;
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v520 = int32(-1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if base.Ui32(v27) < base.Ui32(v12) {
		v520 = v4
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v32 = v30 - int32(4)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v32)), 0, 4)))
	goto L9
L8:
	;
	v520 = v517
	goto L1
L9:
	;
	v41 = base.I64_extend_i32_u(int32(-1))
	v42 = l1 + v32
	v46 = (l1 + int32(15)) & int32(-16)
	if base.Ui32(v42) < base.Ui32(v46) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v517 = int32(-1)
	goto L8
L11:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L2
	} else {
		goto L72
	}
L12:
	;
	v459 = int32(1)
	if base.I32_wrap_i64(v453)^int32(-1) == v34 {
		v517 = v459
		goto L8
	} else {
		goto L56
	}
L13:
	;
	v150 = v42 - v146
	if int32(16) <= v150 {
		goto L31
	} else {
		goto L32
	}
L14:
	;
	v146 = l1
	v147 = v41
	goto L13
L15:
	;
	goto L16
L16:
	;
	if l1 == v46 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v146 = l1
	v147 = v41
	goto L13
L18:
	;
	goto L19
L19:
	;
	v49 = int32(0)
	v52 = (v49 - l1) & int32(3)
	if v52 == v49 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if base.Ui32(int32(-4)) < base.Ui32(l1-v46) {
		v146 = v46
		v147 = v79
		goto L13
	} else {
		goto L27
	}
L21:
	;
	v76 = l1
	v79 = v41
	goto L20
L22:
	;
	goto L23
L23:
	;
	v55 = l1
	v58 = v41
	v59 = v52
	goto L24
L24:
	;
	v61 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v61^v58&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v71 = v68 ^ int64(base.Ui64(v58)>>(uint(int64(8))%64))
	v72 = int32(1)
	v73 = v55 + v72
	v75 = v59 - v72
	if v75 != 0 {
		v55 = v73
		v58 = v71
		v59 = v75
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v76 = v73
	v79 = v71
	goto L20
L26:
	;
	goto L25
L27:
	;
	v85 = v76
	v88 = v79
	goto L28
L28:
	;
	v91 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v92 = int64(255)
	v96 = int32(2)
	v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v91^v88&v92)<<(uint(v96)%32))), 16323072, 4))))
	v99 = int64(8)
	v101 = v98 ^ int64(base.Ui64(v88)>>(uint(v99)%64))
	v106 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(1))), 0, 1))))
	v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v106^v101&v92)<<(uint(v96)%32))), 16323072, 4))))
	v114 = int64(base.Ui64(v101)>>(uint(v99)%64)) ^ v113
	v119 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v96)), 0, 1))))
	v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v119^v114&v92)<<(uint(v96)%32))), 16323072, 4))))
	v127 = int64(base.Ui64(v114)>>(uint(v99)%64)) ^ v126
	v132 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(3))), 0, 1))))
	v139 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v132^v127&v92)<<(uint(v96)%32))), 16323072, 4))))
	v140 = int64(base.Ui64(v127)>>(uint(v99)%64)) ^ v139
	v142 = v85 + int32(4)
	if v142 != v46 {
		v85 = v142
		v88 = v140
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v146 = v46
	v147 = v140
	goto L13
L30:
	;
	goto L29
L31:
	;
	v155 = base.I32_wrap_i64(v147)
	v157 = v146
	v159 = v42 - v146
	goto L34
L32:
	;
	v276 = v146
	v277 = v147
	v278 = v150
	goto L33
L33:
	;
	if int32(8) <= v278 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(12))), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(8))), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(4))), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v171 = v170 ^ v155
	v172 = int32(6)
	v174 = int32(1020)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v171)>>(uint(v172)%32))&v174)), 16325120, 4)))
	v177 = int32(255)
	v179 = int32(2)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&v177<<(uint(v179)%32))), 16324096, 4)))
	v183 = int32(14)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v171)>>(uint(v183)%32))&v174)), 16326144, 4)))
	v189 = int32(22)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v171)>>(uint(v189)%32))&v174)), 16323072, 4)))
	v195 = v169 ^ (v176 ^ v181 ^ v187 ^ v193)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v195)>>(uint(v172)%32))&v174)), 16325120, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195&v177<<(uint(v179)%32))), 16324096, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v195)>>(uint(v183)%32))&v174)), 16326144, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v195)>>(uint(v189)%32))&v174)), 16323072, 4)))
	v219 = v166 ^ (v200 ^ v205 ^ v211 ^ v217)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v219)>>(uint(v172)%32))&v174)), 16325120, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219&v177<<(uint(v179)%32))), 16324096, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v219)>>(uint(v183)%32))&v174)), 16326144, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v219)>>(uint(v189)%32))&v174)), 16323072, 4)))
	v243 = v163 ^ (v224 ^ v229 ^ v235 ^ v241)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v243)>>(uint(v172)%32))&v174)), 16325120, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243&v177<<(uint(v179)%32))), 16324096, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v243)>>(uint(v183)%32))&v174)), 16326144, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v243)>>(uint(v189)%32))&v174)), 16323072, 4)))
	v266 = v248 ^ v253 ^ v259 ^ v265
	v267 = int32(16)
	v268 = v157 + v267
	v270 = v159 - v267
	if int32(15) < v270 {
		v155 = v266
		v157 = v268
		v159 = v270
		goto L34
	} else {
		goto L36
	}
L35:
	;
	v276 = v268
	v277 = base.I64_extend_i32_u(v266)
	v278 = v270
	goto L33
L36:
	;
	goto L35
L37:
	;
	v284 = base.I32_wrap_i64(v277)
	v286 = v276
	v288 = v42 - v276
	goto L40
L38:
	;
	v351 = v276
	v352 = v277
	goto L39
L39:
	;
	if v351 == v42 {
		v453 = v352
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+int32(4))), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	v294 = v293 ^ v284
	v295 = int32(6)
	v297 = int32(1020)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v294)>>(uint(v295)%32))&v297)), 16325120, 4)))
	v300 = int32(255)
	v302 = int32(2)
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294&v300<<(uint(v302)%32))), 16324096, 4)))
	v306 = int32(14)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v294)>>(uint(v306)%32))&v297)), 16326144, 4)))
	v312 = int32(22)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v294)>>(uint(v312)%32))&v297)), 16323072, 4)))
	v318 = v292 ^ (v299 ^ v304 ^ v310 ^ v316)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v318)>>(uint(v295)%32))&v297)), 16325120, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318&v300<<(uint(v302)%32))), 16324096, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v318)>>(uint(v306)%32))&v297)), 16326144, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v318)>>(uint(v312)%32))&v297)), 16323072, 4)))
	v341 = v323 ^ v328 ^ v334 ^ v340
	v342 = int32(8)
	v343 = v286 + v342
	v345 = v288 - v342
	if int32(7) < v345 {
		v284 = v341
		v286 = v343
		v288 = v345
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v351 = v343
	v352 = base.I64_extend_i32_u(v341)
	goto L39
L42:
	;
	goto L41
L43:
	;
	goto L12
L44:
	;
	v358 = (v42 - v351) & int32(3)
	if v358 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v351-v42) {
		v453 = v385
		goto L43
	} else {
		goto L52
	}
L46:
	;
	v382 = v351
	v385 = v352
	goto L45
L47:
	;
	goto L48
L48:
	;
	v361 = v351
	v364 = v352
	v365 = v358
	goto L49
L49:
	;
	v367 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	v374 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v367^v364&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v377 = v374 ^ int64(base.Ui64(v364)>>(uint(int64(8))%64))
	v378 = int32(1)
	v379 = v361 + v378
	v381 = v365 - v378
	if v381 != 0 {
		v361 = v379
		v364 = v377
		v365 = v381
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v382 = v379
	v385 = v377
	goto L45
L51:
	;
	goto L50
L52:
	;
	v391 = v382
	v394 = v385
	goto L53
L53:
	;
	v397 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	v398 = int64(255)
	v402 = int32(2)
	v404 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v397^v394&v398)<<(uint(v402)%32))), 16323072, 4))))
	v405 = int64(8)
	v407 = v404 ^ int64(base.Ui64(v394)>>(uint(v405)%64))
	v412 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+int32(1))), 0, 1))))
	v419 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v412^v407&v398)<<(uint(v402)%32))), 16323072, 4))))
	v420 = int64(base.Ui64(v407)>>(uint(v405)%64)) ^ v419
	v425 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+v402)), 0, 1))))
	v432 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v425^v420&v398)<<(uint(v402)%32))), 16323072, 4))))
	v433 = int64(base.Ui64(v420)>>(uint(v405)%64)) ^ v432
	v438 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+int32(3))), 0, 1))))
	v445 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v438^v433&v398)<<(uint(v402)%32))), 16323072, 4))))
	v446 = int64(base.Ui64(v433)>>(uint(v405)%64)) ^ v445
	v448 = v391 + int32(4)
	if v448 != v42 {
		v391 = v448
		v394 = v446
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v453 = v446
	goto L43
L55:
	;
	goto L54
L56:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v461 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v464 = int32(1)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v469 = v467 - v464
	v470 = int32(0)
	if v469 == v470 {
		v494 = v470
		goto L61
	} else {
		goto L62
	}
L58:
	;
	goto L59
L59:
	;
	v499 = m.G1
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499+int32(368))), 0, 4)))
	goto L70
L60:
	;
	if v494 == int32(0) {
		v517 = v459
		goto L8
	} else {
		goto L69
	}
L61:
	;
	goto L60
L62:
	;
	v475 = l1
	v476 = l1 + v464
	v477 = v469
	goto L63
L63:
	;
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))))
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 1))))
	if v481 == v482 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v494 = v481 - v482
	goto L61
L65:
	;
	v484 = int32(1)
	v489 = v477 - v484
	if v489 != 0 {
		v475 = v475 + v484
		v476 = v476 + v484
		v477 = v489
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v494 = v470
	goto L61
L69:
	;
	goto L59
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4))) = int32(29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l2
	F__Z15sql_print_errorPKcz(m, int32(8885522), v9)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L11
	} else {
		goto L71
	}
L71:
	;
	goto L10
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z16get_lookup_valueP3THDP9Item_funcP10TABLE_LISTP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int64
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int64
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(800)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 224, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v20 = int32(8953159)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	if v5 <= v22 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = v19 + v22*int32(40)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v30 = v29
	v31 = v28
	goto L3
L2:
	;
	v30 = v5
	v31 = v20
	goto L3
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	if int32(0) <= v32 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v37 = v19 + v32*int32(40)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v41 = v39
	v42 = v38
	goto L6
L5:
	;
	v41 = v5
	v42 = v20
	goto L6
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 872, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	m.G0 = v16 + int32(800)
	return v249 & int32(1)
L8:
	;
	v249 = int32(0)
	goto L7
L9:
	;
	return int32(0)
L10:
	;
	if v45 != int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 872, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v58
	v60 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v60
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 2))) = uint16(v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v16 + int32(32)
	goto L19
L14:
	;
	if v53 != int32(2) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v226 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L17:
	;
	v222 = v218
	v223 = int32(1)
	goto L16
L18:
	;
	if v209 != 0 {
		goto L62
	} else {
		goto L63
	}
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 396, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L21
	} else {
		goto L24
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v181
	v209 = v181
	v210 = v180
	v212 = int32(12)
	goto L18
L21:
	;
	v188 = int32(m.ExcTag)
	v189 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v192 == int32(1) {
		goto L54
	} else {
		goto L55
	}
L22:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v115<<(uint(int32(2))%32))), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 396, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, v120)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L21
	} else {
		goto L38
	}
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 396, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L21
	} else {
		goto L29
	}
L24:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v73)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	if v77 != 0 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 284, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	if v83 == int32(0) {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v113 = int32(1)
	v115 = int32(0)
	goto L22
L29:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 112, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	if v98 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v100 = int32(0)
	v222 = v100
	v223 = v100
	goto L16
L32:
	;
	goto L33
L33:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 284, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L21
	} else {
		goto L34
	}
L34:
	;
	v108 = int32(0)
	if v106 == v108 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v222 = v108
	v223 = int32(0)
	goto L16
L36:
	;
	goto L37
L37:
	;
	v113 = v108
	v115 = int32(1)
	goto L22
L38:
	;
	v125 = int32(0)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 152, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
	if v126 != v128 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v222 = int32(0)
	v223 = v125
	goto L16
L40:
	;
	goto L41
L41:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v113<<(uint(int32(2))%32))), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 148, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int32) int32)(m, v135, v16+int32(8))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L21
	} else {
		goto L42
	}
L42:
	;
	if v140 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v222 = int32(1)
	v223 = v125
	goto L16
L44:
	;
	goto L45
L45:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 128, 8)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v146), base.I32_wrap_i64(int64(base.Ui64(v146)>>(uint(int64(32))%64))), v31, v30, int32(0))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L21
	} else {
		goto L46
	}
L46:
	;
	if v155 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4)))
	v162 = F_strmake_root(m, v159, v160, v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L21
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 128, 8)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v167), base.I32_wrap_i64(int64(base.Ui64(v167)>>(uint(int64(32))%64))), v42, v41, int32(0))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L21
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v162
	v209 = v162
	v210 = v161
	v212 = int32(4)
	goto L18
L51:
	;
	if v176 != 0 {
		v218 = v176
		goto L17
	} else {
		goto L52
	}
L52:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4)))
	v181 = F_strmake_root(m, v178, v179, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L21
	} else {
		goto L53
	}
L53:
	;
	goto L20
L54:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v195)
	goto L57
L55:
	;
	goto L56
L56:
	;
	{
		m.ExcTag = uint32(v188)
		m.ExcVals[0] = uint64(v189)
		m.ExcPending = 1
	}
	goto L9
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F_my_free(m, v197)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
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
	v205 = m.ExcPending
	if v205 != 0 {
		goto L9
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
	v215 = v210
	goto L64
L63:
	;
	v215 = int32(0)
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+l3)), 0, 4))) = v215
	v218 = v210
	goto L17
L65:
	;
	v229 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v229)
	goto L68
L66:
	;
	goto L67
L67:
	;
	if v223 == int32(0) {
		v249 = v222
		goto L7
	} else {
		goto L73
	}
L68:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F_my_free(m, v231)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L9
	} else {
		goto L72
	}
L71:
	;
	goto L69
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	goto L8
}
func F__Z16ib_list_add_lastP9ib_list_tPvP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(24))), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(36))), 0, 4)))
	v19 = v17 + int32(16)
	if base.Ui32(v14) < base.Ui32(v19) {
		v22 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(12))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(36))), 0, 4)))
			v29 = v22
			v30 = v26 + int32(16)
			v31 = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(36))), 0, 4))) = v30
			v35 = v29 + v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = l1
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v37 == int32(0) {
				if v10 != 0 {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8655903), int32(8702031), int32(75))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
					return
				}
			} else {
				if v10 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(0)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v10
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v35
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
					if v58 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v35
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v35
						return
					}
				}
			}
		}
	} else {
		v29 = v11
		v30 = v19
		v31 = v17
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(36))), 0, 4))) = v30
		v35 = v29 + v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = l1
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v37 == int32(0) {
			if v10 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8655903), int32(8702031), int32(75))
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
				return
			}
		} else {
			if v10 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(0)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v10
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v35
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
				if v58 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v35
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v35
					return
				}
			}
		}
	}
}
func F__Z16ib_vector_resizeP11ib_vector_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v12 = v10 << (uint(int32(1)) % 32)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, v5, v6, v7*v8, v7*v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v15
		return
	}
}
func F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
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
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v171 int32
	_ = v171
	var v173 int64
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int64
	_ = v334
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v345 int32
	_ = v345
	var v346 int64
	_ = v346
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
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	v7 = l6
	v9 = int32(0)
	if l4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 208, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 216, 4)))
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v24 = v9
	v25 = v9
	goto L3
L3:
	;
	base.MemoryFill(m, l0+int32(4), int32(0), int32(92))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))))
	v20 = v18
	goto L6
L5:
	;
	v20 = int32(0)
	goto L6
L6:
	;
	v24 = base.B2i32(v14 != int32(0))
	v25 = v20 & int32(1)
	goto L3
L7:
	;
	if v24 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 552, 4)))
	if v35 != int32(3) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 340, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32) int32)(m, v38, int32(33))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	goto L7
L12:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(9888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 472, 4))) = int32(0)
	if l3 != 0 {
		goto L27
	} else {
		goto L28
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 208, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 208, 4)))
	v72 = v50 + int32(12)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 424, 4)))
	if v54 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 288, 4)))
	base.MemoryCopy(m, v55, v56, v54)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 576, 4)))
	if v59 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v72 = v67 + int32(396)
	goto L12
L20:
	;
	if v59 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 188, 4)))
	base.MemoryFill(m, v64, int32(255), v59)
	goto L19
L22:
	;
	return v359
L23:
	;
	v330 = int32(0)
	if l3 == v330 {
		v359 = v330
		goto L22
	} else {
		goto L117
	}
L24:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 392, 4)))
	if base.Ui32(v266) <= base.Ui32(int32(63)) {
		goto L99
	} else {
		goto L100
	}
L25:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 212, 4)))
	if v225 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L26:
	;
	if v24 != 0 {
		goto L45
	} else {
		goto L46
	}
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(40))), 0, 4)))
	if l4 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L28:
	;
	goto L29
L29:
	;
	if l4 == int32(0) {
		goto L24
	} else {
		goto L42
	}
L30:
	;
	if l4 == int32(0) {
		goto L24
	} else {
		goto L41
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9893)
	goto L23
L32:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v99 == int32(0) {
		goto L30
	} else {
		goto L40
	}
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v98 != 0 {
		goto L31
	} else {
		goto L39
	}
L34:
	;
	if v83 == int32(0) {
		goto L32
	} else {
		goto L38
	}
L35:
	;
	if v83 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4-int32(-64))), 0, 4)))
	if v88 == int32(0) {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v97 = l4 + int32(40)
	goto L33
L38:
	;
	v97 = l3 + int32(16)
	goto L33
L39:
	;
	v116 = v97
	goto L26
L40:
	;
	goto L31
L41:
	;
	goto L25
L42:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4-int32(-64))), 0, 4)))
	if v111 == int32(0) {
		goto L25
	} else {
		goto L43
	}
L43:
	;
	v116 = l4 + int32(40)
	goto L26
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v116
	v129 = int32(1)
	v133 = F_reinit_io_cache(m, v116, v129, int64(0), int32(0))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L10
	} else {
		goto L51
	}
L45:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 208, 4)))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 1))))
	if v119 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9896)
	goto L44
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9894)
	goto L44
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9895)
	goto L44
L51:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v136
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 404, 4)))
	if v139 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v143 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v138, int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L10
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	if l7|v24 != 0 {
		goto L23
	} else {
		goto L57
	}
L55:
	;
	if v143 != 0 {
		v359 = v129
		goto L22
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2256, 4)))
	if v146 == int32(0) {
		goto L23
	} else {
		goto L58
	}
L58:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 16, 1))))
	if v150&int32(32) != 0 {
		goto L23
	} else {
		goto L59
	}
L59:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 476, 1))))
	if v153&int32(16) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 552, 4)))
	if int32(6) < v158 {
		goto L23
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 200, 8)))
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 192, 8)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v165 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 428, 4))))
	if base.Ui64((v161+v162)*v165) < base.Ui64(int64(10485761)) {
		goto L23
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 8)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v173 = base.I64_div_u_s(v170, base.I64_extend_i32_u(v171))
	if base.Ui64(v173*v165) < base.Ui64(int64(101)) {
		goto L23
	} else {
		goto L65
	}
L65:
	;
	if base.Ui32(int32(8)) < base.Ui32(v171) {
		goto L23
	} else {
		goto L66
	}
L66:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 608, 4)))
	if v179 != 0 {
		goto L23
	} else {
		goto L67
	}
L67:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 428, 4)))
	v187 = v183&int32(-8) + int32(8)
	if base.Ui32(v187) < base.Ui32(int32(11)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v190 = int32(16)
	goto L70
L69:
	;
	v190 = v187
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 428, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v193
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2256, 4)))
	v197 = v190 + int32(11)
	v198 = base.I32_div_u_s(v195, v197)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v198 * v199
	v202 = int32(1)
	if base.Ui32(v198) < base.Ui32(int32(3)) {
		v221 = v202
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if v221 != 0 {
		goto L23
	} else {
		goto L75
	}
L72:
	;
	v209 = F_my_malloc(m, v198*v197+int32(1), int32(65536))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L10
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v209
	if v209 == int32(0) {
		v221 = v202
		goto L71
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v209 + v198*v190
	v221 = int32(0)
	goto L71
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9897)
	goto L23
L76:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 220, 1))))
	if v228&int32(1) == int32(0) {
		goto L24
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v235 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v233, int32(0))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L10
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	if v235 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	return int32(1)
L82:
	;
	goto L83
L83:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v239
	if v24 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 208, 4)))
	if v243 != 0 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9902)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v239 + v257*v260
	goto L23
L87:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 1))))
	v246 = v244
	goto L89
L88:
	;
	v246 = int32(0)
	goto L89
L89:
	;
	if v246&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	if v25 != 0 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	if v25 != 0 {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	v251 = int32(9898)
	goto L95
L94:
	;
	v251 = int32(9899)
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v251
	goto L23
L96:
	;
	v255 = int32(9900)
	goto L98
L97:
	;
	v255 = int32(9901)
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v255
	goto L23
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9890)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 404, 4)))
	if v272 != 0 {
		goto L23
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9903)
	v292 = int32(1)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v295 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v293, v292)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L10
	} else {
		goto L107
	}
L102:
	;
	v273 = int32(1)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 392, 4)))
	v276 = F__ZN7handler13ha_index_initEjb(m, v271, v274, v273)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L10
	} else {
		goto L103
	}
L103:
	;
	if v276 == int32(0) {
		goto L23
	} else {
		goto L104
	}
L104:
	;
	if v7 == int32(0) {
		v359 = v273
		goto L22
	} else {
		goto L105
	}
L105:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 40, 4)))
	m.T0[v285].(func(*base.Module, int32, int32, int32))(m, v282, v276, int32(0))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L10
	} else {
		goto L106
	}
L106:
	;
	return int32(1)
L107:
	;
	if v295 != 0 {
		v359 = v292
		goto L22
	} else {
		goto L108
	}
L108:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 522, 1))))
	if v297 != 0 {
		goto L23
	} else {
		goto L109
	}
L109:
	;
	if int32(0) < l5 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2252, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 344, 4)))
	v320 = m.T0[v319].(func(*base.Module, int32, int32, int32) int32)(m, v315, int32(3), v317)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L10
	} else {
		goto L116
	}
L111:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 552, 4)))
	if v300 < int32(6) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 672, 1))))
	if v304&int32(1) == int32(0) {
		goto L110
	} else {
		goto L113
	}
L113:
	;
	if int32(0) <= l5 {
		goto L23
	} else {
		goto L114
	}
L114:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 18, 1))))
	if v312&int32(4) != 0 {
		goto L23
	} else {
		goto L115
	}
L115:
	;
	goto L110
L116:
	;
	goto L23
L117:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 16, 8)))
	if v334&int64(4398046511104) == int64(0) {
		v359 = v330
		goto L22
	} else {
		goto L118
	}
L118:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v339 == int32(0) {
		v359 = v330
		goto L22
	} else {
		goto L119
	}
L119:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 236, 4)))
	v344 = m.T0[v343].(func(*base.Module, int32) int64)(m, v339)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L10
	} else {
		goto L120
	}
L120:
	;
	v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 440, 8)))
	if v344&v346 == int64(0) {
		v359 = v330
		goto L22
	} else {
		goto L121
	}
L121:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 412, 4)))
	if v351 != 0 {
		v359 = v330
		goto L22
	} else {
		goto L122
	}
L122:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 540, 4)))
	v355 = m.T0[v354].(func(*base.Module, int32, int32) int32)(m, v350, v352)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L10
	} else {
		goto L123
	}
L123:
	;
	v359 = v330
	goto L22
}
func F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(864)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 448, 4))) = v3
	v10 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 432, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v10
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v16 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 768, 4)))
		F_my_message(m, int32(1192), v20, int32(0))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v83 = int32(1)
			m.G0 = v6 + int32(864)
			return v83
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10352, 4)))
		if v27 != int32(5) {
			F__ZN3THD21give_protection_errorEv(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v83 = int32(1)
				m.G0 = v6 + int32(864)
				return v83
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9940, 4)))
			if v30 != 0 {
				F__ZN3THD21give_protection_errorEv(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v83 = int32(1)
					m.G0 = v6 + int32(864)
					return v83
				}
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
				if v31 == int32(0) {
					v39 = int32(0)
					v40 = int32(8953159)
					F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v6+int32(432), v39, v40, v40, int32(10), v39, int32(8704477), int32(947))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v50 = int32(1)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v6+int32(8), v50, v51, int32(8953159), int32(9), v50, int32(8704477), int32(949))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v6 + int32(440)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 444, 4))) = v6 + int32(860)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 856, 4))) = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 440, 4))) = v6 + int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 860, 4))) = v6 + int32(432)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
							v81 = F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m, l0+int32(296), v6+int32(856), base.F64_convert_i32_u(v79))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								v83 = v81
								m.G0 = v6 + int32(864)
								return v83
							}
						}
					}
				} else {
					F__ZN3THD21give_protection_errorEv(m, l0)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v83 = int32(1)
						m.G0 = v6 + int32(864)
						return v83
					}
				}
			}
		}
	}
}
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 float64
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	v7 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(448)
	m.G0 = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 440, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(-1)
	if l2 == v7 {
		v269 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(448)
	return v269
L2:
	;
	if l2 == l3 {
		v269 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v29 = v17 + int32(444)
	v38 = v7
	v40 = l2
	v42 = v7
	goto L4
L4:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 756, 4)))
	if v46 < int32(5) {
		v133 = v38
		v135 = v42
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v133 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L6:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if l3 != v136 {
		goto L40
	} else {
		goto L41
	}
L7:
	;
	if v46 == int32(6) {
		v133 = v38
		v135 = v42
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 616, 4)))
	switch v51 {
	case 0:
		goto L10
	case 1:
		v133 = v38
		v135 = v42
		goto L6
	default:
		goto L9
	}
L9:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
	if v62 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 244, 4)))
	if v52 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 224, 4)))
	if v53 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	if v54 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v57 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 552, 4)))
	if v60 != 0 {
		v133 = v38
		v135 = v42
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L9
L16:
	;
	v66 = int32(0)
	F_my_error(m, int32(1792), v66, v66)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if l5&int32(4096) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	return int32(0)
L20:
	;
	v269 = int32(1)
	goto L1
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 768, 4))) = v29
	v128 = v40 + int32(756)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 444, 4))) = v128
	v131 = v125 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 440, 4))) = v131
	v133 = v128
	v135 = v131
	goto L6
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = v121
	v125 = v120
	goto L21
L23:
	;
	if v77 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L24:
	;
	goto L27
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 764, 4))) = v38
	if v38 == int32(0) {
		v125 = v42
		goto L21
	} else {
		goto L32
	}
L27:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v77 = F_alloc_root(m, v75, int32(424))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L19
	} else {
		goto L31
	}
L30:
	;
	goto L23
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v118 = v38
	v120 = v42
	v121 = v40 + int32(764)
	goto L22
L33:
	;
	v269 = int32(1)
	goto L1
L34:
	;
	goto L35
L35:
	;
	v93 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = int32(-1)
	v97 = int32(1)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v77, v97, v98, int32(8953159), v93, v97, int32(8705034), int32(4517))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L19
	} else {
		goto L36
	}
L36:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = v106
	if v106 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4))) = v77 + int32(8)
	goto L39
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 764, 4))) = v77
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 440, 4)))
	v118 = v77
	v120 = v113 + int32(1)
	v121 = v40 + int32(764)
	goto L22
L40:
	;
	v139 = v136
	goto L42
L41:
	;
	v139 = int32(0)
	goto L42
L42:
	;
	if v139 != 0 {
		v38 = v133
		v40 = v136
		v42 = v135
		goto L4
	} else {
		goto L43
	}
L43:
	;
	goto L5
L44:
	;
	v269 = int32(0)
	goto L1
L45:
	;
	goto L46
L46:
	;
	if l5&int32(4096) != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v261 = F__ZL26upgrade_lock_if_not_existsP3THDRK14DDL_options_stP10TABLE_LISTm(m, l0, l1, l2, l4)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L19
	} else {
		goto L83
	}
L48:
	;
	v150 = F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m, l0+int32(296), v17+int32(440), base.F64_convert_i32_u(l4))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L19
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10352, 4)))
	if v155 != int32(5) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	if v150 == int32(0) {
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v269 = int32(1)
	goto L1
L53:
	;
	v167 = int32(0)
	v168 = int32(8953159)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v17+int32(16), v167, v168, v168, int32(10), v167, int32(8705034), int32(4540))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L19
	} else {
		goto L59
	}
L54:
	;
	F__ZN3THD21give_protection_errorEv(m, l0)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L19
	} else {
		goto L58
	}
L55:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9940, 4)))
	if v158 != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	if v159 == int32(0) {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	goto L54
L58:
	;
	v269 = int32(1)
	goto L1
L59:
	;
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v176
	v178 = int32(1)
	v180 = l0 + int32(296)
	v183 = base.F64_convert_i32_u(l4)
	v184 = F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m, v180, v17+int32(440), v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L19
	} else {
		goto L60
	}
L60:
	;
	if v184 != 0 {
		v269 = v178
		goto L1
	} else {
		goto L61
	}
L61:
	;
	goto L62
L62:
	;
	v200 = F__ZL26upgrade_lock_if_not_existsP3THDRK14DDL_options_stP10TABLE_LISTm(m, l0, l1, l2, l4)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L19
	} else {
		goto L64
	}
L63:
	;
	v269 = v178
	goto L1
L64:
	;
	if v200 != 0 {
		v269 = v178
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v204 = F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m, v180, v17+int32(16))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L19
	} else {
		goto L66
	}
L66:
	;
	if v204 != 0 {
		v269 = v178
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	if v206 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = v206
	v269 = int32(0)
	goto L1
L69:
	;
	goto L70
L70:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v180, v17+int32(8))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L19
	} else {
		goto L71
	}
L71:
	;
	v215 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v180, v17+int32(16), v183)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L19
	} else {
		goto L72
	}
L72:
	;
	if v215 != 0 {
		v269 = v178
		goto L1
	} else {
		goto L73
	}
L73:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v180, v17+int32(8))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L19
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = int32(0)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 444, 4)))
	if v223 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v232 = v223
	goto L78
L76:
	;
	goto L77
L77:
	;
	v257 = F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m, v180, v17+int32(440), v183)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L19
	} else {
		goto L81
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = int32(0)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	if v240 != 0 {
		v232 = v240
		goto L78
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	goto L79
L81:
	;
	if v257 == int32(0) {
		goto L62
	} else {
		goto L82
	}
L82:
	;
	goto L63
L83:
	;
	v269 = v261
	goto L1
}
func F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v11 = l2
	v12 = l3
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v17 = v12 ^ base.B2i32(v11 == l4)
	if v17&int32(1) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v70 != 0 {
		v11 = v70
		v12 = v17
		goto L4
	} else {
		goto L27
	}
L7:
	;
	goto L19
L8:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 481, 1))))
	if v22&int32(4) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 244, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 180, 4)))
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 324, 4)))
	F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_(m, l0, l1, v38, int32(1), l4)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	v32 = v28 + int32(120)
	goto L13
L12:
	;
	v32 = v31
	goto L13
L13:
	;
	if v32 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v37 = int32(0)
	goto L10
L15:
	;
	goto L16
L16:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v37 = v36
	goto L10
L17:
	;
	return
L18:
	;
	goto L6
L19:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v44 = F_alloc_root(m, v42, int32(8))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v44 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(0)
	goto L6
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(18586424)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v44
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v65 + int32(1)
	goto L6
L27:
	;
	goto L5
}
func F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(36))), 0, 4)))
	v18 = l2&int32(-8) + int32(8)
	v19 = v14 + v18
	if base.Ui32(v11) < base.Ui32(v19) {
		v24 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l0, l2+int32(1))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v24 == int32(0) {
				v44 = int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(36))), 0, 4)))
				v34 = v24
				v35 = v32 + v18
				v36 = v32
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4))) = v35
				v44 = v34 + v36
			}
			v46 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+l2)), 0, 1))) = uint8(v46)
			if l2 != 0 {
				base.MemoryCopy(m, v44, l1, l2)
			} else {
			}
			return v44
		}
	} else {
		v34 = v8
		v35 = v19
		v36 = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4))) = v35
		v44 = v34 + v36
		v46 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+l2)), 0, 1))) = uint8(v46)
		if l2 != 0 {
			base.MemoryCopy(m, v44, l1, l2)
		} else {
		}
		return v44
	}
}
