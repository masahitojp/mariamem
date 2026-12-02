package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13select_create12store_valuesER4ListI4ItemEPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v8 = F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb(m, v4, v5, v6, l1, int32(1), l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN13select_insert7prepareER4ListI4ItemEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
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
	var v135 int64
	_ = v135
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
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
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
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
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int64
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v326 int64
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int64
	_ = v347
	var v351, v351__h uint64
	_, _ = v351, v351__h
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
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
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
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
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v530 int32
	_ = v530
	v18, v18__h = 0x0, 0x0
	v19 = m.G0
	v21 = v19 - int32(128)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2320, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 8))) = int64(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v33 = F__Z22setup_returning_fieldsP3THDP10TABLE_LIST(m, v31, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v21 + int32(128)
	return v530
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2320, 4))) = v25
	v530 = int32(1)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v33 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v37 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 8))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8))) = v37
	v45 = int32(0)
	v49 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, v39, v21+int32(24), l1, int32(2), v45, v45, v45, int32(7))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v49 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	v57 = int32(1)
	v62 = F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy(m, v51, v52, v53, l1, (v54^int32(-1))&v57, v57, v21+int32(96))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v62 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v69 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v74 = v71
	goto L12
L11:
	;
	v74 = v21 - int32(-64)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4))) = v68
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 4))) = v77
	if v65 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v81 = v67
	goto L15
L14:
	;
	v81 = v21 + int32(76)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v81
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4058, 4)))
	v85 = v83 & int32(4096)
	if v65 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
	if v114 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 124, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4))) = v69
	if v69 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 148, 4)))
	v111 = F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb(m, v106, v21-int32(-64), base.B2i32(v85 != int32(0)))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L3
	} else {
		goto L25
	}
L20:
	;
	v93 = v71
	goto L22
L21:
	;
	v93 = v21 + int32(104)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4))) = v93
	v101 = F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b(m, v21+int32(116), v21+int32(104), base.B2i32(v85 != int32(0)))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	if v101 == int32(0) {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	goto L2
L25:
	;
	if v111 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	goto L16
L27:
	;
	if v141 != 0 {
		v297 = v141
		goto L38
	} else {
		goto L39
	}
L28:
	;
	v141 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 10460, 1))))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v121 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v127 = int32(0)
	goto L33
L32:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1882, 1))))
	v127 = base.B2i32(v122&int32(96) != int32(0))
	goto L33
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 10460, 1))) = uint8(v127)
	goto L34
L34:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 148, 4)))
	v132 = F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST(m, v129, v131, v130)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 10460, 1))) = uint8(v120)
	v141 = v132
	goto L27
L36:
	;
	v134 = int32(m.ExcTag)
	v135 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 10460, 1))) = uint8(v120)
	{
		m.ExcTag = uint32(v134)
		m.ExcVals[0] = uint64(v135)
		m.ExcPending = 1
	}
	goto L3
L37:
	;
	goto L35
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2320, 4))) = v25
	if v297 != 0 {
		v530 = int32(1)
		goto L1
	} else {
		goto L62
	}
L39:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v144 != int32(2) {
		v297 = v141
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 76, 1))))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 52, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 48, 4)))
	v153 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v153
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 140, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 76, 1))) = uint8(v153)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 48, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 52, 4))) = v156
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 496, 4))) = v162 | int32(131072)
	v166 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 48, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v174 = F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy(m, v167, v168, v169, v170, v166, v21+int32(96))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 496, 4))) = v177 & int32(-131073)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 332, 4)))
	if v182 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	if v174 != 0 {
		v273 = v166
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 496, 1))))
	if v183&int32(8) != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 140, 4))) = v151
	goto L42
L45:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 140, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4))) = v148
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 76, 1))) = uint8(v150)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 52, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 48, 4))) = v152
	v297 = v273
	goto L38
L46:
	;
	v188 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 8))) = v188
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = v188
	v197 = int32(0)
	v201 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, v191, v21+int32(16), v190, int32(2), v197, v197, v197, int32(13))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	if v201 != 0 {
		v273 = v166
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4))) = v207
	if v204 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v214 = v206
	goto L51
L50:
	;
	v214 = v21 + int32(44)
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = v214
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v216
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	if v209 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v221 = v218
	goto L54
L53:
	;
	v221 = v21 + int32(32)
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4))) = v221
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4058, 4)))
	v232 = F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b(m, v21+int32(44), v21+int32(32), int32(base.Ui32(v227&int32(4096))>>(uint(int32(12))%32)))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L3
	} else {
		goto L55
	}
L55:
	;
	if v232 != 0 {
		v273 = v166
		goto L45
	} else {
		goto L56
	}
L56:
	;
	v234 = int32(0)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	if v237 == v234 {
		v273 = v234
		goto L45
	} else {
		goto L57
	}
L57:
	;
	v245 = v237
	v246 = v236
	goto L58
L58:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2320, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v260 = int64(4294968016)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 8))) = v260
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 412, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = v260
	v268 = m.T0[v263].(func(*base.Module, int32, int32, int32, int32) int32)(m, v245, v259, v21+int32(8), v258)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L3
	} else {
		goto L60
	}
L59:
	;
	v273 = v234
	goto L45
L60:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4)))
	if v271 != 0 {
		v245 = v271
		v246 = v270
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v317
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	v322 = F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m, v319, v316, v320, int32(0))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L3
	} else {
		goto L63
	}
L63:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2320, 4)))
	v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 32, 8)))
	if v322 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 424, 4)))
	if v365 != 0 {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	v326 = int64(131072)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 32, 8))) = v325 | v326
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2320, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 144, 4)))
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 416, 8))) = v331 | v326
	goto L64
L66:
	;
	goto L67
L67:
	;
	if v325&int64(131072) != int64(0) {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 232, 4)))
	if int32(1) < v340 {
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 733, 1))))
	if v345 != 0 {
		goto L64
	} else {
		goto L70
	}
L70:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 4, 4)))
	v347 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 1024, 8))) = v347
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 24, 8))) = v347
	v351, v351__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v346, int32(1032), v351, v351__h)
	base.Simd_p_v128_store(m, v346, int32(1048), v18, v18__h)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 724, 4)))
	m.T0[v359].(func(*base.Module, int32, int64, int32))(m, v346, v347, int32(0))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L3
	} else {
		goto L71
	}
L71:
	;
	goto L64
L72:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 36, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 288, 4)))
	base.MemoryCopy(m, v366, v367, v365)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 140, 4)))
	if v369 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 368, 4)))
	v390 = int32(base.Ui32(v384+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v390 != 0 {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 32, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 28, 4)))
	if v372 == v373 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v375 = v372 - v373
	if v375 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	base.MemoryCopy(m, v373, v372, v375)
	goto L75
L79:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 128, 4))) = v395
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 10072, 8))) = int64(0)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v403 = int32(0)
	v407 = (v401 | base.B2i32(v402 != v403)) & int32(1)
	if v407 == v403 {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 352, 4)))
	base.MemoryFill(m, v391, int32(0), v390)
	goto L82
L81:
	;
	goto L82
L82:
	;
	goto L79
L83:
	;
	v428 = int32(1)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4)))
	v431 = F__ZN7handler18prepare_for_modifyEbb(m, v429, v428, v407)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L3
	} else {
		goto L89
	}
L84:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 340, 4)))
	v414 = m.T0[v413].(func(*base.Module, int32, int32) int32)(m, v410, int32(25))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L3
	} else {
		goto L85
	}
L85:
	;
	v416 = int32(1)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4)))
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 17, 1))))
	if v418&v416 == int32(0) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	v424 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v417, int32(0))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L3
	} else {
		goto L87
	}
L87:
	;
	if v424 != 0 {
		v530 = v416
		goto L1
	} else {
		goto L88
	}
L88:
	;
	goto L83
L89:
	;
	if v431 != 0 {
		v530 = v428
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v433 == int32(1) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v466 != 0 {
		goto L102
	} else {
		goto L103
	}
L92:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 140, 4)))
	if v437 != 0 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	v450 = v433
	goto L94
L94:
	;
	if v450 != int32(2) {
		goto L91
	} else {
		goto L100
	}
L95:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 16, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 20, 4)))
	if v438|v439 != 0 {
		goto L91
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 340, 4)))
	v445 = m.T0[v444].(func(*base.Module, int32, int32) int32)(m, v441, int32(37))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L3
	} else {
		goto L99
	}
L98:
	;
	goto L97
L99:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v450 = v447
	goto L94
L100:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 340, 4)))
	v458 = m.T0[v457].(func(*base.Module, int32, int32) int32)(m, v454, int32(41))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L3
	} else {
		goto L101
	}
L101:
	;
	goto L91
L102:
	;
	v472 = int32(0)
	goto L104
L103:
	;
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1882, 1))))
	v472 = base.B2i32(v467&int32(96) != int32(0))
	goto L104
L104:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 10460, 1))) = uint8(v472)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 244, 4)))
	if v476 != 0 {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 776, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 140, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v517 = F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_(m, v506, v507, v508, l0+int32(56), base.B2i32(v510 == int32(1)), base.B2i32(v513 != int32(0)), v516)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L3
	} else {
		goto L120
	}
L106:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 480, 1))))
	if v490 != 0 {
		goto L113
	} else {
		goto L114
	}
L107:
	;
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 481, 1))))
	if v477&int32(4) == int32(0) {
		v489 = v475
		goto L106
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v482 = int32(1)
	v485 = F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb(m, v475, v474, int32(0), v482)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L3
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	if v485 != 0 {
		v504 = v482
		goto L105
	} else {
		goto L112
	}
L112:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v489 = v487
	goto L106
L113:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v493 = F__ZN10TABLE_LIST17prep_check_optionEP3THDh(m, v489, v492, v490)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L3
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv(m, v496)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L3
	} else {
		goto L118
	}
L116:
	;
	if v493 != 0 {
		v504 = int32(1)
		goto L105
	} else {
		goto L117
	}
L117:
	;
	goto L115
L118:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F__ZN5TABLE30mark_columns_needed_for_insertEv(m, v499)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L3
	} else {
		goto L119
	}
L119:
	;
	v504 = int32(0)
	goto L105
L120:
	;
	v530 = v504
	goto L1
}
