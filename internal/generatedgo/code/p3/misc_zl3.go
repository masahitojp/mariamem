package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30check_group_min_max_predicatesP4ItemP10Item_fieldN5Field9imagetypeEPbS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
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
	var v80 int32
	_ = v80
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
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
	var v182 int32
	_ = v182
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
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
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
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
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
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v407 int64
	_ = v407
	var v414 int64
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v427 int64
	_ = v427
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v559 int32
	_ = v559
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v622 int32
	_ = v622
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v659 int32
	_ = v659
	v5 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(32)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 396, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L1:
	;
	m.G0 = v21 + int32(32)
	return v659
L2:
	;
	v642 = int32(1)
	v644 = v641 & v642
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v644)
	v647 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 31, 1))))
	if v647 != 0 {
		goto L134
	} else {
		goto L135
	}
L3:
	;
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v641 = v622
	goto L2
L4:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 872, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L9
	} else {
		goto L51
	}
L5:
	;
	v180 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 18, 1))) = uint8(v180)
	v182 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 2))) = uint16(v182)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 88, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32, int32, int32) int32)(m, l1, v25, v21+int32(16))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L9
	} else {
		goto L47
	}
L6:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 284, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L9
	} else {
		goto L46
	}
L7:
	;
	v133 = int32(1)
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 210, 1))))
	if v134 != v133 {
		v659 = v133
		goto L1
	} else {
		goto L40
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 872, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L12
	}
L9:
	;
	return int32(0)
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	switch v31 {
	case 0:
		goto L5
	case 1:
		goto L4
	default:
		v659 = v5
		goto L1
	case 11:
		goto L8
	case 16:
		goto L7
	case 18:
		goto L6
	}
L12:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 1))) = uint8(v37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 31, 1))) = uint8(v37)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v35 == int32(13) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v641 = int32(1)
	goto L2
L14:
	;
	if v101 == int32(0) {
		goto L3
	} else {
		goto L39
	}
L15:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 1))))
	if v109 == int32(0) {
		goto L3
	} else {
		goto L38
	}
L16:
	;
	v75 = v42
	v80 = v41
	goto L29
L17:
	;
	if v42 == int32(0) {
		goto L3
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v42 == int32(0) {
		goto L3
	} else {
		goto L21
	}
L20:
	;
	goto L16
L21:
	;
	v49 = v42
	v54 = v41
	goto L22
L22:
	;
	v71 = F__ZL30check_group_min_max_predicatesP4ItemP10Item_fieldN5Field9imagetypeEPbS5_(m, v49, l1, v21+int32(16), v21+int32(31))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L9
	} else {
		goto L24
	}
L23:
	;
	v659 = v5
	goto L1
L24:
	;
	if v71 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	if v74 != 0 {
		v49 = v74
		v54 = v73
		goto L22
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L23
L28:
	;
	goto L15
L29:
	;
	v97 = F__ZL30check_group_min_max_predicatesP4ItemP10Item_fieldN5Field9imagetypeEPbS5_(m, v75, l1, v21+int32(16), v21+int32(31))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L9
	} else {
		goto L31
	}
L30:
	;
	goto L14
L31:
	;
	if v97 == int32(0) {
		v659 = v5
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 1))))
	if v101 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 31, 1))))
	if v104&int32(1) != 0 {
		v659 = v5
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v108 != 0 {
		v75 = v108
		v80 = v107
		goto L29
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	goto L30
L38:
	;
	goto L13
L39:
	;
	goto L13
L40:
	;
	v144 = v25 + int32(192)
	goto L41
L41:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4)))
	v160 = base.B2i32(v158 == int32(0))
	if v158 == int32(0) {
		v659 = v160
		goto L1
	} else {
		goto L43
	}
L42:
	;
	v659 = v160
	goto L1
L43:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 18, 1))) = uint8(v164)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 2))) = uint16(v164)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 88, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, v163, l1, v21+int32(16))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	if v172 == int32(0) {
		v144 = v157
		goto L41
	} else {
		goto L45
	}
L45:
	;
	goto L42
L46:
	;
	v659 = v178
	goto L1
L47:
	;
	if v189 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v191 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v191)
	v659 = v182
	goto L1
L49:
	;
	goto L50
L50:
	;
	v193 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v193)
	v659 = v182
	goto L1
L51:
	;
	if v197 == int32(17) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v202 = v25 + int32(132)
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 144, 1))))
	if v203 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	goto L54
L54:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4)))
	v309 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 31, 1))) = uint8(v309)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 30, 1))) = uint8(v309)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4)))
	if v313 == v309 {
		goto L72
	} else {
		goto L73
	}
L55:
	;
	v306 = v288 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v306)
	v659 = v293
	goto L1
L56:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v288 = v285
	v293 = int32(1)
	goto L55
L57:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v207 = v206
	goto L59
L58:
	;
	v207 = v202
	goto L59
L59:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	if v209 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v213 = v209
	v218 = int32(0)
	v219 = v208
	v220 = v5
	goto L61
L61:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 396, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32) int32)(m, v213)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L9
	} else {
		goto L63
	}
L62:
	;
	v251 = int32(1)
	if v245&v251 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 18, 1))) = uint8(v235)
	v237 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 2))) = uint16(v237)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 88, 4)))
	v243 = m.T0[v242].(func(*base.Module, int32, int32, int32) int32)(m, l1, v233, v21+int32(16))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L9
	} else {
		goto L64
	}
L64:
	;
	v245 = v243 | v218
	v248 = v243 ^ int32(1) | v220
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	if v250 != 0 {
		v213 = v250
		v218 = v245
		v219 = v249
		v220 = v248
		goto L61
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	v256 = int32(1)
	if v248&v256 == int32(0) {
		goto L56
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v261 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v261)
	if v248&v261 != 0 {
		v288 = v261
		v293 = int32(0)
		goto L55
	} else {
		goto L70
	}
L69:
	;
	v288 = v256
	v293 = v251
	goto L55
L70:
	;
	goto L56
L71:
	;
	v600 = int32(1)
	v602 = v583 & v600
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v602)
	v659 = v600
	goto L1
L72:
	;
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v583 = v581
	goto L71
L73:
	;
	v331 = v5
	v332 = v5
	v333 = v5
	goto L74
L74:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v331<<(uint(int32(2))%32))), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 396, 4)))
	v348 = m.T0[v347].(func(*base.Module, int32) int32)(m, v345)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L9
	} else {
		goto L79
	}
L75:
	;
	v550 = int32(1)
	if v536&v550 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L76:
	;
	v547 = v331 + int32(1)
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4)))
	if base.Ui32(v547) < base.Ui32(v548) {
		v331 = v547
		v332 = v536
		v333 = v537
		goto L74
	} else {
		goto L128
	}
L77:
	;
	if v510&int32(1) == int32(0) {
		v536 = v510
		v537 = v511
		goto L76
	} else {
		goto L126
	}
L78:
	;
	v499 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 30, 1))) = uint8(v499)
	v510 = v332
	v511 = v499
	goto L77
L79:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 112, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v348)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L9
	} else {
		goto L80
	}
L80:
	;
	if v352 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v356 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 18, 1))) = uint8(v356)
	v358 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 2))) = uint16(v358)
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 88, 4)))
	v364 = m.T0[v363].(func(*base.Module, int32, int32, int32) int32)(m, l1, v348, v21+int32(16))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L9
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 112, 4)))
	v475 = m.T0[v474].(func(*base.Module, int32) int32)(m, v348)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L9
	} else {
		goto L114
	}
L84:
	;
	if v364 == int32(0) {
		goto L78
	} else {
		goto L85
	}
L85:
	;
	v368 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 31, 1))) = uint8(v368)
	if base.B2i32(base.Ui32(v197-int32(1)) < base.Ui32(int32(7))) == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	if base.Ui32(int32(15)) < base.Ui32(v197) {
		v659 = v5
		goto L1
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(0)
	v386 = F__Z11simple_predP9Item_funcPP4ItemPb(m, v25, v21+int32(16), v21+int32(15))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L9
	} else {
		goto L91
	}
L89:
	;
	if int32(1)<<(uint(v197)%32)&int32(35840) == int32(0) {
		v659 = v5
		goto L1
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	if v386 == int32(0) {
		v659 = v5
		goto L1
	} else {
		goto L92
	}
L92:
	;
	if v197 != int32(3) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	if v448 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L94:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 48, 8)))
	if v391 == int64(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 12, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 112, 4)))
	v407 = v391
	goto L96
L96:
	;
	v414 = base.I64_ctz(v407)
	v418 = v395 + base.I32_wrap_i64(v414)*int32(120)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 16, 4)))
	if v419 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L93
L98:
	;
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))))
	if v422&int32(1) != 0 {
		v659 = v5
		goto L1
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v427 = v407 & base.I64_rotl(int64(-2), v414)
	if v427 != int64(0) {
		v407 = v427
		goto L96
	} else {
		goto L102
	}
L101:
	;
	goto L100
L102:
	;
	goto L97
L103:
	;
	v510 = int32(1)
	v511 = v333
	goto L77
L104:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	if v451 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 552, 4)))
	v458 = m.T0[v457].(func(*base.Module, int32, int32, int32) int32)(m, v455, v25, v451)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L9
	} else {
		goto L106
	}
L106:
	;
	if v454 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	if v458 == int32(0) {
		goto L103
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	if v458 != 0 {
		v659 = v5
		goto L1
	} else {
		goto L111
	}
L110:
	;
	v659 = v5
	goto L1
L111:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 552, 4)))
	v467 = m.T0[v466].(func(*base.Module, int32, int32, int32) int32)(m, v455, v25, v464)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L9
	} else {
		goto L112
	}
L112:
	;
	if v467 != 0 {
		v659 = v5
		goto L1
	} else {
		goto L113
	}
L113:
	;
	goto L103
L114:
	;
	if v475 == int32(1) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v483 = F__ZL30check_group_min_max_predicatesP4ItemP10Item_fieldN5Field9imagetypeEPbS5_(m, v348, l1, v21+int32(31), v21+int32(30))
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L9
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 284, 4)))
	v491 = m.T0[v490].(func(*base.Module, int32) int32)(m, v348)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L9
	} else {
		goto L122
	}
L118:
	;
	if v483 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v659 = v5
	goto L1
L120:
	;
	goto L121
L121:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 31, 1))))
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 30, 1))))
	v510 = v487
	v511 = v488
	goto L77
L122:
	;
	if v491 == int32(0) {
		v659 = v5
		goto L1
	} else {
		goto L123
	}
L123:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 800, 4)))
	v497 = m.T0[v496].(func(*base.Module, int32) int32)(m, v348)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L9
	} else {
		goto L124
	}
L124:
	;
	if v497 != 0 {
		v659 = v5
		goto L1
	} else {
		goto L125
	}
L125:
	;
	v536 = v332
	v537 = v333
	goto L76
L126:
	;
	if v511&int32(1) == int32(0) {
		v536 = v510
		v537 = v511
		goto L76
	} else {
		goto L127
	}
L127:
	;
	v659 = v5
	goto L1
L128:
	;
	goto L75
L129:
	;
	if v537&int32(1) == int32(0) {
		goto L72
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v559 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v559)
	if v537&v559 != 0 {
		v583 = v550
		goto L71
	} else {
		goto L133
	}
L132:
	;
	v583 = v550
	goto L71
L133:
	;
	goto L72
L134:
	;
	v649 = v642
	goto L136
L135:
	;
	v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v649 = v648
	goto L136
L136:
	;
	v651 = v649 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v651)
	v659 = v642
	goto L1
}
func F__ZL30innodb_notify_tabledef_changedP10handlertonP25st_mysql_const_lex_stringS2_P34st_mysql_const_unsigned_lex_stringS4_P7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	if l5 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1580, 4)))
		if v9 == int32(0) {
			return int32(0)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			if v12 == int32(0) {
				return int32(0)
			} else {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 38, 1))))
				if v15&int32(128) == int32(0) {
					v21 = F__ZN11ha_innobase15statistics_initEP12dict_table_tb(m, l5, v12, int32(1))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					v29 = base.AtomicRmwOr32(m, v12, int32(216), int32(1))
					return int32(0)
				}
			}
		}
	}
}
func F__ZL30my_xpath_parse_AbbreviatedStepP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v90 int64
	_ = v90
	var v119 int32
	_ = v119
	v2 = int32(0)
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v8 != int32(46) {
		v119 = v2
		return v119
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v11 != 0 {
			v119 = v2
			return v119
		} else {
			v13 = l0 + int32(20)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v14
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v16
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v13, v18, v19)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = int32(1)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v25 != int32(46) {
					v119 = v24
					return v119
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					if v28 != 0 {
						v119 = v24
						return v119
					} else {
						v30 = l0 + int32(32)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v31
						v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v33
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v13, v35, v36)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
							v42 = F_alloc_root(m, v40, int32(800))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v42 != 0 {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v53 = F__ZN4ItemC2EP3THD(m, v42, v52)
									mBase = m.M
									v54 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 96, 4))) = v54
									v56 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 80, 4))) = v56
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 112, 1))) = uint8(v54)
									v60 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 104, 8))) = v60
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 88, 4))) = v51
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 120, 8))) = v60
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(16360184)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 84, 4))) = v53 + int32(88)
									v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 68, 2))))
									v72 = v70 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 68, 2))) = uint16(v72)
									v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 70, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 140, 4))) = v56
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 128, 4))) = v53 + int32(146)
									v80 = int32(39)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 2))) = uint16(v80)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 70, 2))) = uint16(v74)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 144, 2))) = uint16(v56)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 352, 4))) = v56
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 340, 4))) = v53 + int32(358)
									v90 = int64(824633720832)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 132, 8))) = v90
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 356, 2))) = uint16(v56)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 584, 8))) = int64(192)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 576, 4))) = v53 + int32(594)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 572, 4))) = v50
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 344, 8))) = v90
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 592, 2))) = uint16(v56)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 792, 4))) = v54
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 788, 4))) = int32(8863894)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 580, 4))) = v56
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(16698028)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v42
								v119 = v24
								return v119
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL30plugin_disable_internal_writesP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 124, 4)))
	if v7 != 0 {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		m.T0[v7].(func(*base.Module, int32))(m, v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL30vers_update_or_validate_fieldsP5TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int64
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int64
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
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
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int64
	_ = v132
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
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
	var v294 int32
	_ = v294
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 776, 4)))
	if v13 == v2 {
		v294 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(160)
	return v294
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 776, 4)))
	if v17 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	if v94 != 0 {
		v294 = v2
		goto L1
	} else {
		goto L15
	}
L4:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	m.T0[v86].(func(*base.Module, int32))(m, v81)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L10
	} else {
		goto L14
	}
L5:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 782, 2))))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v62<<(uint(int32(2))%32))), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 352, 4)))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 100, 2))))
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(base.Ui32(v69)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(base.I64_extend_i32_u(v69))%64)))&int32(1) != 0 {
		v94 = int32(0)
		goto L3
	} else {
		goto L13
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 780, 2))))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21<<(uint(int32(2))%32))), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 100, 2))))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(base.Ui32(v28)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(base.I64_extend_i32_u(v28))%64)))&int32(1) != 0 {
		v59 = v16
		goto L5
	} else {
		goto L9
	}
L7:
	;
	v50 = v16
	goto L8
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 782, 2))))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v54<<(uint(int32(2))%32))), 0, 4)))
	v81 = v58
	goto L4
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 468, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v25)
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
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 776, 4)))
	if v47 == int32(1) {
		v59 = v46
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v50 = v46
	goto L8
L13:
	;
	v81 = v66
	goto L4
L14:
	;
	v94 = int32(1)
	goto L3
L15:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 780, 2))))
	v98 = int32(2)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v97<<(uint(v98)%32))), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 782, 2))))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v103<<(uint(v98)%32))), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 268, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v101, v102, v108)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	if v111 < int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 428, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32, int32) int32)(m, v101, v10+int32(124), int32(16777216))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L10
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v126 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = v126
	v128 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = v128
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 2))) = uint16(v126)
	v132 = int64(115964116992)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 8))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4))) = v10 + int32(94)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 + int32(42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v128
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 2))) = uint16(v126)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = v132
	goto L22
L20:
	;
	if v121 == int32(0) {
		v294 = int32(0)
		goto L1
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v149 = v10 + int32(72)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 132, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32, int32, int32) int32)(m, v101, v149, v149)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))))
	if v261 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L24:
	;
	v228 = int32(m.ExcTag)
	v229 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))))
	if v232 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L25:
	;
	v157 = v10 + int32(20)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 132, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32, int32, int32) int32)(m, v107, v157, v157)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
	v165 = int32(8951523)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
	if v167 == int32(0) {
		v189 = v165
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if v191 == int32(0) {
		v213 = v165
		goto L38
	} else {
		goto L39
	}
L28:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))))
	if v171 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
	if base.Ui32(v174) <= base.Ui32(v170) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v167)), 0, 1))))
	if v173 != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v189 = v167
	goto L27
L32:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
	v189 = v187
	goto L27
L33:
	;
	v180 = F__ZN13Binary_string11realloc_rawEm(m, v10+int32(76), v170+int32(1))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L24
	} else {
		goto L36
	}
L34:
	;
	v183 = v167
	goto L35
L35:
	;
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v170)), 0, 1))) = uint8(v185)
	goto L32
L36:
	;
	if v180 != 0 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
	v183 = v182
	goto L35
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v164
	F_my_error(m, int32(4112), int32(0), v10)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L24
	} else {
		goto L49
	}
L39:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))))
	if v195 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	if base.Ui32(v198) <= base.Ui32(v194) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+v191)), 0, 1))))
	if v197 != 0 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v213 = v191
	goto L38
L43:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	v213 = v211
	goto L38
L44:
	;
	v204 = F__ZN13Binary_string11realloc_rawEm(m, v10+int32(24), v194+int32(1))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L24
	} else {
		goto L47
	}
L45:
	;
	v207 = v191
	goto L46
L46:
	;
	v209 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v194)), 0, 1))) = uint8(v209)
	goto L43
L47:
	;
	if v204 != 0 {
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	v207 = v206
	goto L46
L49:
	;
	goto L23
L50:
	;
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))) = uint8(v235)
	goto L53
L51:
	;
	goto L52
L52:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))))
	if v246 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	F_my_free(m, v237)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L10
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v249 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))) = uint8(v249)
	goto L61
L59:
	;
	goto L60
L60:
	;
	{
		m.ExcTag = uint32(v228)
		m.ExcVals[0] = uint64(v229)
		m.ExcPending = 1
	}
	goto L10
L61:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
	F_my_free(m, v251)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L60
L63:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L10
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v264 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))) = uint8(v264)
	goto L69
L67:
	;
	goto L68
L68:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))))
	if v275 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	F_my_free(m, v266)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L68
L71:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L10
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))) = uint8(v278)
	goto L77
L75:
	;
	goto L76
L76:
	;
	v294 = int32(1)
	goto L1
L77:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
	F_my_free(m, v280)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L10
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL31collect_indexed_vcols_for_tableP5TABLEP4ListI5FieldE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	v3 = int32(0)
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 644, 4)))
	if v13 == v3 {
		v116 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v116
L2:
	;
	v19 = v12
	v20 = int64(0)
	goto L3
L3:
	;
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	if int64(base.Ui64(v26)>>(uint(v20)%64))&int64(1) == int64(0) {
		v96 = v19
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = int32(0)
	v116 = int32(1)
	goto L1
L5:
	;
	goto L4
L6:
	;
	v104 = v20 + int64(1)
	v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 644, 4))))
	if base.Ui64(v104) < base.Ui64(v105) {
		v19 = v96
		v20 = v104
		goto L3
	} else {
		goto L23
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v36 = v32 + base.I32_wrap_i64(v20)*int32(120)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	if v37 == int32(0) {
		v96 = v19
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v40 = int32(0)
	v44 = v37
	v45 = v40
	v49 = v40
	goto L9
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v45)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 124, 4)))
	if v55 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v96 = v92
	goto L6
L11:
	;
	goto L14
L12:
	;
	v86 = v44
	goto L13
L13:
	;
	v90 = v49 + int32(1)
	if base.Ui32(v90) < base.Ui32(v86) {
		v44 = v86
		v45 = v45 + int32(28)
		v49 = v90
		goto L9
	} else {
		goto L22
	}
L14:
	;
	v56 = m.G1
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
	goto L17
L15:
	;
	if v61 == int32(0) {
		goto L5
	} else {
		goto L21
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v61 = F_thd_alloc(m, v59, int32(8))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	goto L15
L19:
	;
	return int32(0)
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(18584248)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v61
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v81 + int32(1)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	v86 = v85
	goto L13
L22:
	;
	goto L10
L23:
	;
	v116 = v3
	goto L1
}
func F__ZL31create_json_schema_min_containsP3THD(m *base.Module, l0 int32) int32 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16747840)
		} else {
		}
		return v7
	}
}
func F__ZL31i_s_sys_tables_fill_table_statsP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int64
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
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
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
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int64
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v273 int32
	_ = v273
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
	var v285 int32
	_ = v285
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
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int64
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int64
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v426 int32
	_ = v426
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v488 int64
	_ = v488
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v555 int32
	_ = v555
	var v562 int32
	_ = v562
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v617 int32
	_ = v617
	var v618 int64
	_ = v618
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(864)
	m.G0 = v13
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v16 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(864)
	return v629
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v19
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v13+int32(16))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v30 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 784, 8))) = v30
	v32, v32__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(768), v32, v32__h)
	base.Simd_p_v128_store(m, v13, int32(752), v32, v32__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 800, 8))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 792, 8))) = int64(34359738368)
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 808, 4))) = v42
	base.Simd_p_v128_store(m, v13, int32(816), v32, v32__h)
	base.Simd_p_v128_store(m, v13, int32(832), v32, v32__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 848, 4))) = v42
	goto L8
L5:
	;
	return int32(0)
L6:
	;
	v629 = v4
	goto L1
L7:
	;
	v629 = v472
	goto L1
L8:
	;
	goto L11
L10:
	;
	v617 = int32(m.ExcTag)
	v618 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN5mtr_tD2Ev(m, v609)
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L5
	} else {
		goto L204
	}
L11:
	;
	v53 = v13 + int32(32)
	v54 = F__Z10thd_to_trxPK3THD(m, l0)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v77 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 688, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 160, 4))) = v77
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 2))) = uint16(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v77
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 712, 4))) = v77
	v94 = v13 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 176, 4))) = v94
	v97 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 168, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 164, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 172, 4))) = v94
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 6, 1))))
	v103 = v101 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 6, 1))) = uint8(v103)
	goto L16
L13:
	;
	v609 = l2
	goto L10
L14:
	;
	v56 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 688, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 160, 4))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4))) = v13 + int32(64)
	v70 = v13 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 176, 4))) = v70
	v73 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 168, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 164, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 172, 4))) = v70
	goto L15
L15:
	;
	goto L12
L16:
	;
	goto L17
L17:
	;
	v107 = int32(0)
	v111 = base.AtomicRmwCmpxchg32(m, int32(18739648), v107, v107, int32(2147483647))
	goto L21
L18:
	;
	if v111 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	goto L18
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739696, 0, 4)))
	v122 = F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m, v13+int32(752), v53, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v129 = v122
	goto L29
L29:
	;
	if v129 != 0 {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v562 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 688, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 160, 4))) = v562
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 2))) = uint16(v562)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v562
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 712, 4))) = v562
	v579 = v13 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 176, 4))) = v579
	v582 = v13 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 168, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 164, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 172, 4))) = v579
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 6, 1))))
	v588 = v586 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 6, 1))) = uint8(v588)
	goto L191
L32:
	;
	goto L174
L33:
	;
	v513 = int32(8778815)
	goto L32
L34:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 844, 4)))
	if v477 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L35:
	;
	v467 = F_thd_kill_level(m, l0)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L159
	}
L36:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 860, 1))))
	if v385 != int32(1) {
		goto L35
	} else {
		goto L126
	}
L37:
	;
	F__ZN6detail10scope_exitIZL28i_s_dict_fill_sys_tablestatsP3THDP12dict_table_tP5TABLEE3_x24_0ED2Ev(m, v13+int32(856))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L122
	}
L38:
	;
	F__ZN5mtr_t6commitEv(m, v53)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	F__ZN5mtr_t6commitEv(m, v53)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L105
	}
L41:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 800, 4)))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136-int32(3))), 0, 1))))
	if v139&int32(1) != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 860, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 856, 4))) = v136
	v166 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, v13+int32(856), int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L48
	}
L43:
	;
	v144 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136-int32(7))), 0, 1))))
	if int32(0) <= v144 {
		v159 = v144
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v147 = int32(8)
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136-v147)), 0, 2))))
	v156 = (v149<<(uint(v147)%32) | int32(base.Ui32(v149)>>(uint(v147)%32))) & int32(65535)
	if base.Ui32(int32(16383)) < base.Ui32(v156) {
		goto L33
	} else {
		goto L47
	}
L46:
	;
	goto L33
L47:
	;
	v159 = v156
	goto L42
L48:
	;
	if v166 == int32(0) {
		v513 = int32(8650508)
		goto L32
	} else {
		goto L49
	}
L49:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 116, 4)))
	goto L50
L50:
	;
	v173 = v166 + int32(280)
	goto L56
L51:
	;
	if v194 != 0 {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	goto L51
L54:
	;
	v194 = v192
	goto L53
L55:
	;
	v192 = int32(10)
	goto L54
L56:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	switch v180&int32(2147483647) - int32(2147483646) {
	case 0:
		v192 = int32(6)
		goto L54
	case 1:
		goto L55
	default:
		goto L58
	}
L57:
	;
	v194 = int32(0)
	goto L53
L58:
	;
	v188 = base.AtomicRmwCmpxchg32(m, v173, int32(0), v180, v180+int32(1))
	if v188 != v180 {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v173)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v200 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 860, 1))) = uint8(v200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 856, 4))) = v166
	goto L64
L63:
	;
	goto L62
L64:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 72, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32, int64, int32) int32)(m, v203, v204, int32(1))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v326 = int32(m.ExcTag)
	v327 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN6detail10scope_exitIZL28i_s_dict_fill_sys_tablestatsP3THDP12dict_table_tP5TABLEE3_x24_0ED2Ev(m, v13+int32(856))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L104
	}
L67:
	;
	if v208 != 0 {
		goto L36
	} else {
		goto L68
	}
L68:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4)))
	if v212 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	v236 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v166, int32(216), 4)))))
	v237 = int32(1)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 72, 4)))
	v243 = m.T0[v242].(func(*base.Module, int32, int64, int32) int32)(m, v234, base.I64_extend_i32_u(v236&v237), v237)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L66
	} else {
		goto L79
	}
L70:
	;
	if v211 == int32(0) {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	if v211 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 102, 1))))
	v219 = v217 | v218
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v219)
	goto L69
L74:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 102, 1))))
	v225 = v221 & (v222 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v225)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v227 = F_strlen(m, v212)
	mBase = m.M
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 48, 4)))
	v232 = m.T0[v231].(func(*base.Module, int32, int32, int32, int32) int32)(m, v210, v212, v227, v229)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L66
	} else {
		goto L77
	}
L77:
	;
	if v232 != 0 {
		goto L36
	} else {
		goto L78
	}
L78:
	;
	goto L69
L79:
	;
	if v243 != 0 {
		goto L36
	} else {
		goto L80
	}
L80:
	;
	v246 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v166, int32(216), 4)))))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 12, 4)))
	if v246&int32(1) != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 28, 4)))
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 320, 8)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 4)))
	v312 = m.T0[v311].(func(*base.Module, int32, int64, int32) int32)(m, v307, v308, int32(1))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L66
	} else {
		goto L101
	}
L82:
	;
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 232, 8)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 72, 4)))
	v254 = m.T0[v253].(func(*base.Module, int32, int64, int32) int32)(m, v247, v250, int32(1))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L66
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 72, 4)))
	v283 = m.T0[v282].(func(*base.Module, int32, int64, int32) int32)(m, v247, int64(0), int32(1))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L66
	} else {
		goto L93
	}
L85:
	;
	if v254 != 0 {
		goto L36
	} else {
		goto L86
	}
L86:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	v257 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 220, 4))))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 72, 4)))
	v261 = m.T0[v260].(func(*base.Module, int32, int64, int32) int32)(m, v256, v257, int32(1))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L66
	} else {
		goto L87
	}
L87:
	;
	if v261 != 0 {
		goto L36
	} else {
		goto L88
	}
L88:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4)))
	v264 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 224, 4))))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 72, 4)))
	v268 = m.T0[v267].(func(*base.Module, int32, int64, int32) int32)(m, v263, v264, int32(1))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L66
	} else {
		goto L89
	}
L89:
	;
	if v268 != 0 {
		goto L36
	} else {
		goto L90
	}
L90:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 24, 4)))
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 240, 8)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 72, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32, int64, int32) int32)(m, v270, v271, int32(1))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L66
	} else {
		goto L91
	}
L91:
	;
	if v275 == int32(0) {
		goto L81
	} else {
		goto L92
	}
L92:
	;
	goto L36
L93:
	;
	if v283 != 0 {
		goto L36
	} else {
		goto L94
	}
L94:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 16, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 72, 4)))
	v290 = m.T0[v289].(func(*base.Module, int32, int64, int32) int32)(m, v285, int64(0), int32(1))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L66
	} else {
		goto L95
	}
L95:
	;
	if v290 != 0 {
		goto L36
	} else {
		goto L96
	}
L96:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 20, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 72, 4)))
	v297 = m.T0[v296].(func(*base.Module, int32, int64, int32) int32)(m, v292, int64(0), int32(1))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L66
	} else {
		goto L97
	}
L97:
	;
	if v297 != 0 {
		goto L36
	} else {
		goto L98
	}
L98:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 24, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 72, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int64, int32) int32)(m, v299, int64(0), int32(1))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L66
	} else {
		goto L99
	}
L99:
	;
	if v304 != 0 {
		goto L36
	} else {
		goto L100
	}
L100:
	;
	goto L81
L101:
	;
	if v312 != 0 {
		goto L36
	} else {
		goto L102
	}
L102:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 4)))
	v316 = base.AtomicLoad64_32u(m, v166, int32(352))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 72, 4)))
	v320 = m.T0[v319].(func(*base.Module, int32, int64, int32) int32)(m, v314, v316, int32(1))
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L66
	} else {
		goto L103
	}
L103:
	;
	goto L37
L104:
	;
	{
		m.ExcTag = uint32(v326)
		m.ExcVals[0] = uint64(v327)
		m.ExcPending = 1
	}
	v609 = v53
	goto L10
L105:
	;
	goto L106
L106:
	;
	v338 = int32(18739648)
	goto L110
L109:
	;
	v472 = int32(0)
	goto L34
L110:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v350 = int32(1)
	v354 = v349 & int32(2147483647)
	if v354 != v350 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v361 != 0 {
		goto L119
	} else {
		goto L120
	}
L112:
	;
	v357 = v349 - v350
	goto L114
L113:
	;
	v357 = int32(0)
	goto L114
L114:
	;
	if v354 != int32(2147483647) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v361 = v357
	goto L117
L116:
	;
	v361 = int32(0)
	goto L117
L117:
	;
	v363 = base.AtomicRmwCmpxchg32(m, v338, int32(0), v349, v361)
	if v363 != v349 {
		goto L110
	} else {
		goto L118
	}
L118:
	;
	goto L111
L119:
	;
	goto L109
L120:
	;
	v365 = int32(0)
	if base.B2i32(v348 == v365)&base.B2i32(v365 <= v349) != 0 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	F___wasilibc_futex_wake_wasix(m, v338, v354)
	mBase = m.M
	goto L119
L122:
	;
	if v320 != 0 {
		goto L35
	} else {
		goto L123
	}
L123:
	;
	v378 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v170)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L124
	}
L124:
	;
	if v378 == int32(0) {
		goto L31
	} else {
		goto L125
	}
L125:
	;
	goto L35
L126:
	;
	goto L127
L127:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 856, 4)))
	v390 = v388 + int32(280)
	goto L131
L128:
	;
	goto L143
L130:
	;
	goto L128
L131:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	v402 = int32(1)
	v406 = v401 & int32(2147483647)
	if v406 != v402 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v413 != 0 {
		goto L140
	} else {
		goto L141
	}
L133:
	;
	v409 = v401 - v402
	goto L135
L134:
	;
	v409 = int32(0)
	goto L135
L135:
	;
	if v406 != int32(2147483647) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v413 = v409
	goto L138
L137:
	;
	v413 = int32(0)
	goto L138
L138:
	;
	v415 = base.AtomicRmwCmpxchg32(m, v390, int32(0), v401, v413)
	if v415 != v401 {
		goto L131
	} else {
		goto L139
	}
L139:
	;
	goto L132
L140:
	;
	goto L130
L141:
	;
	v417 = int32(0)
	if base.B2i32(v400 == v417)&base.B2i32(v417 <= v401) != 0 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	F___wasilibc_futex_wake_wasix(m, v390, v406)
	mBase = m.M
	goto L140
L143:
	;
	v426 = int32(18739648)
	goto L147
L144:
	;
	goto L35
L146:
	;
	goto L144
L147:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v438 = int32(1)
	v442 = v437 & int32(2147483647)
	if v442 != v438 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v449 != 0 {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	v445 = v437 - v438
	goto L151
L150:
	;
	v445 = int32(0)
	goto L151
L151:
	;
	if v442 != int32(2147483647) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v449 = v445
	goto L154
L153:
	;
	v449 = int32(0)
	goto L154
L154:
	;
	v451 = base.AtomicRmwCmpxchg32(m, v426, int32(0), v437, v449)
	if v451 != v437 {
		goto L147
	} else {
		goto L155
	}
L155:
	;
	goto L148
L156:
	;
	goto L146
L157:
	;
	v453 = int32(0)
	if base.B2i32(v436 == v453)&base.B2i32(v453 <= v437) != 0 {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	F___wasilibc_futex_wake_wasix(m, v426, v442)
	mBase = m.M
	goto L156
L159:
	;
	v472 = base.B2i32(v467 == int32(0))
	goto L34
L160:
	;
	v493 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v493 != 0 {
		goto L165
	} else {
		goto L166
	}
L161:
	;
	F_dlfree(m, v477)
	mBase = m.M
	goto L160
L162:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v481 == int32(0) {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v485 = F_malloc_usable_size(m, v477)
	mBase = m.M
	v488 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v485))
	goto L161
L164:
	;
	F__ZN5mtr_tD2Ev(m, v53)
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L173
	}
L165:
	;
	v495 = F___pthread_mutex_lock(m, int32(27586872))
	mBase = m.M
	v497 = int32(0)
	v498 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v498 == v497 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	goto L164
L168:
	;
	v506 = F___pthread_mutex_unlock(m, int32(27586872))
	mBase = m.M
	goto L167
L169:
	;
	goto L171
L171:
	;
	goto L172
L172:
	;
	v504 = F_pthread_cond_signal(m, int32(27586900))
	mBase = m.M
	goto L168
L173:
	;
	goto L7
L174:
	;
	v514 = int32(18739648)
	goto L178
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v513
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8519065), v13)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L190
	}
L177:
	;
	goto L175
L178:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v526 = int32(1)
	v530 = v525 & int32(2147483647)
	if v530 != v526 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	if v537 != 0 {
		goto L187
	} else {
		goto L188
	}
L180:
	;
	v533 = v525 - v526
	goto L182
L181:
	;
	v533 = int32(0)
	goto L182
L182:
	;
	if v530 != int32(2147483647) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v537 = v533
	goto L185
L184:
	;
	v537 = int32(0)
	goto L185
L185:
	;
	v539 = base.AtomicRmwCmpxchg32(m, v514, int32(0), v525, v537)
	if v539 != v525 {
		goto L178
	} else {
		goto L186
	}
L186:
	;
	goto L179
L187:
	;
	goto L177
L188:
	;
	v541 = int32(0)
	if base.B2i32(v524 == v541)&base.B2i32(v541 <= v525) != 0 {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	F___wasilibc_futex_wake_wasix(m, v514, v530)
	mBase = m.M
	goto L187
L190:
	;
	goto L31
L191:
	;
	goto L192
L192:
	;
	v592 = int32(0)
	v596 = base.AtomicRmwCmpxchg32(m, int32(18739648), v592, v592, int32(2147483647))
	goto L196
L193:
	;
	if v596 != 0 {
		goto L199
	} else {
		goto L200
	}
L195:
	;
	goto L193
L196:
	;
	goto L198
L198:
	;
	goto L195
L199:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v605 = F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m, v13+int32(752), v53)
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		v609 = v53
		goto L10
	} else {
		goto L203
	}
L202:
	;
	goto L201
L203:
	;
	v129 = v605
	goto L29
L204:
	;
	{
		m.ExcTag = uint32(v617)
		m.ExcVals[0] = uint64(v618)
		m.ExcPending = 1
	}
	goto L5
}
func F__ZL31innobase_update_optimizer_costsP15OPTIMIZER_COSTS(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(4560204049550641109)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(4544803105037016971)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(4546933335042648950)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(4544107651256223075)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(4560436017357368006)
	return
}
func F__ZL31innodb_undo_log_truncate_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619044, 0, 1))) = uint8(v6)
	if v6 != 0 {
		F__ZN11purge_sys_t18wake_if_not_activeEv(m)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZL31trx_rollback_recovered_callbackP21rw_trx_hash_element_tPNSt3__26vectorIP5trx_tNS1_9allocatorIS4_EEEE(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = l0 + int32(12)
	v13 = F___pthread_mutex_lock(m, v12)
	mBase = m.M
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v17
	if v17 != 0 {
		v20 = v17 + int32(88)
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
		if v27&int32(15) == int32(0) {
			v33 = int32(10)
			v35 = base.AtomicRmwCmpxchg32(m, v20, int32(4), int32(0), v33)
			v168 = v35 & v33
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			v41 = v39 & int32(1073741823)
			v42 = m.G1
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(4))), 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
			if v41 != v46 {
				v71 = int32(56)
				if v41 == int32(1073741822) {
					v155 = v71
					v161 = v155
				} else {
					if v41 == int32(0) {
						if v39 == int32(0) {
							if v38&int32(128) != 0 {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4)))
								if v83 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4))) = int32(-12)
								} else {
								}
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v17 + int32(104)
								if v88 != 0 {
									v94 = v46 | int32(-2147483648)
								} else {
									v94 = v46
								}
								v96 = v94
							} else {
								v96 = v46
							}
							v101 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v39, v96|v39&int32(1073741824))
							if v39 != v101 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
								v105 = int32(12)
								if v38&v105 == v105 {
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
									if v109 != 0 {
										v155 = v71
										v161 = v155
									} else {
										v161 = int32(10)
									}
								} else {
									v161 = int32(10)
								}
							} else {
								if v38&int32(8) == int32(0) {
									v128 = v39
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
									v134 = v45 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
									v137 = v17 + int32(104)
									if v131 != v134 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
									v143 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
									if v128 == v143 {
										v155 = v143
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
										v155 = int32(62)
									}
									v161 = v155
								} else {
									v115 = v39
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
									if v118 == int32(0) {
										v128 = v115
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
										v134 = v45 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
										v137 = v17 + int32(104)
										if v131 != v134 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
										v143 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
										if v128 == v143 {
											v155 = v143
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
											v155 = int32(62)
										}
										v161 = v155
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
										if v38&int32(4) != 0 {
											v127 = int32(56)
										} else {
											v127 = int32(10)
										}
										v161 = v127
									}
								}
							}
						} else {
							if v38&int32(4) != 0 {
								if v38&int32(128) != 0 {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4)))
									if v83 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4))) = int32(-12)
									} else {
									}
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v17 + int32(104)
									if v88 != 0 {
										v94 = v46 | int32(-2147483648)
									} else {
										v94 = v46
									}
									v96 = v94
								} else {
									v96 = v46
								}
								v101 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v39, v96|v39&int32(1073741824))
								if v39 != v101 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
									v105 = int32(12)
									if v38&v105 == v105 {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
										if v109 != 0 {
											v155 = v71
											v161 = v155
										} else {
											v161 = int32(10)
										}
									} else {
										v161 = int32(10)
									}
								} else {
									if v38&int32(8) == int32(0) {
										v128 = v39
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
										v134 = v45 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
										v137 = v17 + int32(104)
										if v131 != v134 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
										v143 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
										if v128 == v143 {
											v155 = v143
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
											v155 = int32(62)
										}
										v161 = v155
									} else {
										v115 = v39
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
										if v118 == int32(0) {
											v128 = v115
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
											v134 = v45 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
											v137 = v17 + int32(104)
											if v131 != v134 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
											v143 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
											if v128 == v143 {
												v155 = v143
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
												v155 = int32(62)
											}
											v161 = v155
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
											if v38&int32(4) != 0 {
												v127 = int32(56)
											} else {
												v127 = int32(10)
											}
											v161 = v127
										}
									}
								}
							} else {
								v161 = int32(10)
							}
						}
					} else {
						v161 = int32(10)
					}
				}
			} else {
				if v38&int32(8) == int32(0) {
					if v38&int32(3) != int32(1) {
						v71 = int32(56)
						if v41 == int32(1073741822) {
							v155 = v71
							v161 = v155
						} else {
							if v41 == int32(0) {
								if v39 == int32(0) {
									if v38&int32(128) != 0 {
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4)))
										if v83 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4))) = int32(-12)
										} else {
										}
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v17 + int32(104)
										if v88 != 0 {
											v94 = v46 | int32(-2147483648)
										} else {
											v94 = v46
										}
										v96 = v94
									} else {
										v96 = v46
									}
									v101 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v39, v96|v39&int32(1073741824))
									if v39 != v101 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
										v105 = int32(12)
										if v38&v105 == v105 {
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
											if v109 != 0 {
												v155 = v71
												v161 = v155
											} else {
												v161 = int32(10)
											}
										} else {
											v161 = int32(10)
										}
									} else {
										if v38&int32(8) == int32(0) {
											v128 = v39
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
											v134 = v45 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
											v137 = v17 + int32(104)
											if v131 != v134 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
											v143 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
											if v128 == v143 {
												v155 = v143
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
												v155 = int32(62)
											}
											v161 = v155
										} else {
											v115 = v39
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
											if v118 == int32(0) {
												v128 = v115
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
												v134 = v45 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
												v137 = v17 + int32(104)
												if v131 != v134 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
												v143 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
												if v128 == v143 {
													v155 = v143
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
													v155 = int32(62)
												}
												v161 = v155
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
												if v38&int32(4) != 0 {
													v127 = int32(56)
												} else {
													v127 = int32(10)
												}
												v161 = v127
											}
										}
									}
								} else {
									if v38&int32(4) != 0 {
										if v38&int32(128) != 0 {
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4)))
											if v83 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4))) = int32(-12)
											} else {
											}
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v17 + int32(104)
											if v88 != 0 {
												v94 = v46 | int32(-2147483648)
											} else {
												v94 = v46
											}
											v96 = v94
										} else {
											v96 = v46
										}
										v101 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v39, v96|v39&int32(1073741824))
										if v39 != v101 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
											v105 = int32(12)
											if v38&v105 == v105 {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
												if v109 != 0 {
													v155 = v71
													v161 = v155
												} else {
													v161 = int32(10)
												}
											} else {
												v161 = int32(10)
											}
										} else {
											if v38&int32(8) == int32(0) {
												v128 = v39
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
												v134 = v45 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
												v137 = v17 + int32(104)
												if v131 != v134 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
												v143 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
												if v128 == v143 {
													v155 = v143
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
													v155 = int32(62)
												}
												v161 = v155
											} else {
												v115 = v39
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
												if v118 == int32(0) {
													v128 = v115
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
													v134 = v45 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
													v137 = v17 + int32(104)
													if v131 != v134 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
													v143 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
													if v128 == v143 {
														v155 = v143
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
														v155 = int32(62)
													}
													v161 = v155
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
													if v38&int32(4) != 0 {
														v127 = int32(56)
													} else {
														v127 = int32(10)
													}
													v161 = v127
												}
											}
										}
									} else {
										v161 = int32(10)
									}
								}
							} else {
								v161 = int32(10)
							}
						}
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v64) {
							v155 = int32(6)
							v161 = v155
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v64 + int32(1)
							v161 = int32(0)
						}
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
					if int32(0) <= v52 {
						if v38&int32(3) != int32(1) {
							v71 = int32(56)
							if v41 == int32(1073741822) {
								v155 = v71
								v161 = v155
							} else {
								if v41 == int32(0) {
									if v39 == int32(0) {
										if v38&int32(128) != 0 {
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4)))
											if v83 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4))) = int32(-12)
											} else {
											}
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v17 + int32(104)
											if v88 != 0 {
												v94 = v46 | int32(-2147483648)
											} else {
												v94 = v46
											}
											v96 = v94
										} else {
											v96 = v46
										}
										v101 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v39, v96|v39&int32(1073741824))
										if v39 != v101 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
											v105 = int32(12)
											if v38&v105 == v105 {
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
												if v109 != 0 {
													v155 = v71
													v161 = v155
												} else {
													v161 = int32(10)
												}
											} else {
												v161 = int32(10)
											}
										} else {
											if v38&int32(8) == int32(0) {
												v128 = v39
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
												v134 = v45 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
												v137 = v17 + int32(104)
												if v131 != v134 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
												v143 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
												if v128 == v143 {
													v155 = v143
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
													v155 = int32(62)
												}
												v161 = v155
											} else {
												v115 = v39
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
												if v118 == int32(0) {
													v128 = v115
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
													v134 = v45 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
													v137 = v17 + int32(104)
													if v131 != v134 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
													v143 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
													if v128 == v143 {
														v155 = v143
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
														v155 = int32(62)
													}
													v161 = v155
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
													if v38&int32(4) != 0 {
														v127 = int32(56)
													} else {
														v127 = int32(10)
													}
													v161 = v127
												}
											}
										}
									} else {
										if v38&int32(4) != 0 {
											if v38&int32(128) != 0 {
												v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4)))
												if v83 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 76, 4))) = int32(-12)
												} else {
												}
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v17 + int32(104)
												if v88 != 0 {
													v94 = v46 | int32(-2147483648)
												} else {
													v94 = v46
												}
												v96 = v94
											} else {
												v96 = v46
											}
											v101 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v39, v96|v39&int32(1073741824))
											if v39 != v101 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
												v105 = int32(12)
												if v38&v105 == v105 {
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
													if v109 != 0 {
														v155 = v71
														v161 = v155
													} else {
														v161 = int32(10)
													}
												} else {
													v161 = int32(10)
												}
											} else {
												if v38&int32(8) == int32(0) {
													v128 = v39
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
													v134 = v45 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
													v137 = v17 + int32(104)
													if v131 != v134 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
													v143 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
													if v128 == v143 {
														v155 = v143
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
														v155 = int32(62)
													}
													v161 = v155
												} else {
													v115 = v39
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
													if v118 == int32(0) {
														v128 = v115
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
														v134 = v45 + int32(72)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
														v137 = v17 + int32(104)
														if v131 != v134 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
														v143 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
														if v128 == v143 {
															v155 = v143
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
															v155 = int32(62)
														}
														v161 = v155
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
														if v38&int32(4) != 0 {
															v127 = int32(56)
														} else {
															v127 = int32(10)
														}
														v161 = v127
													}
												}
											}
										} else {
											v161 = int32(10)
										}
									}
								} else {
									v161 = int32(10)
								}
							}
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
							if base.Ui32(int32(2147483646)) < base.Ui32(v64) {
								v155 = int32(6)
								v161 = v155
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v64 + int32(1)
								v161 = int32(0)
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
						v115 = v39 & int32(1073741824)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
						if v118 == int32(0) {
							v128 = v115
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v131
							v134 = v45 + int32(72)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v134
							v137 = v17 + int32(104)
							if v131 != v134 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-int32(4))), 0, 4))) = v137
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4))) = v137
							v143 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v143
							if v128 == v143 {
								v155 = v143
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
								v155 = int32(62)
							}
							v161 = v155
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = int32(0)
							if v38&int32(4) != 0 {
								v127 = int32(56)
							} else {
								v127 = int32(10)
							}
							v161 = v127
						}
					}
				}
			}
			v168 = v161
		}
		if v168 != 0 {
			F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v20)
			mBase = m.M
			v175 = m.ExcPending
			if v175 != 0 {
				return int32(0)
			} else {
				v177 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4)))))
				v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if v177 != int32(2) {
					v189 = v178
					v192 = F___pthread_mutex_unlock(m, v189+int32(88))
					mBase = m.M
					v199 = F___pthread_mutex_unlock(m, v12)
					mBase = m.M
					m.G0 = v9 + int32(16)
					return int32(0)
				} else {
					v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 1424, 1))))
					if v181 != int32(1) {
						v189 = v178
						v192 = F___pthread_mutex_unlock(m, v189+int32(88))
						mBase = m.M
						v199 = F___pthread_mutex_unlock(m, v12)
						mBase = m.M
						m.G0 = v9 + int32(16)
						return int32(0)
					} else {
						F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_(m, l1, v9+int32(12))
						mBase = m.M
						v187 = m.ExcPending
						if v187 != 0 {
							return int32(0)
						} else {
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v189 = v188
							v192 = F___pthread_mutex_unlock(m, v189+int32(88))
							mBase = m.M
							v199 = F___pthread_mutex_unlock(m, v12)
							mBase = m.M
							m.G0 = v9 + int32(16)
							return int32(0)
						}
					}
				}
			}
		} else {
			v177 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4)))))
			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if v177 != int32(2) {
				v189 = v178
				v192 = F___pthread_mutex_unlock(m, v189+int32(88))
				mBase = m.M
				v199 = F___pthread_mutex_unlock(m, v12)
				mBase = m.M
				m.G0 = v9 + int32(16)
				return int32(0)
			} else {
				v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 1424, 1))))
				if v181 != int32(1) {
					v189 = v178
					v192 = F___pthread_mutex_unlock(m, v189+int32(88))
					mBase = m.M
					v199 = F___pthread_mutex_unlock(m, v12)
					mBase = m.M
					m.G0 = v9 + int32(16)
					return int32(0)
				} else {
					F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_(m, l1, v9+int32(12))
					mBase = m.M
					v187 = m.ExcPending
					if v187 != 0 {
						return int32(0)
					} else {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						v189 = v188
						v192 = F___pthread_mutex_unlock(m, v189+int32(88))
						mBase = m.M
						v199 = F___pthread_mutex_unlock(m, v12)
						mBase = m.M
						m.G0 = v9 + int32(16)
						return int32(0)
					}
				}
			}
		}
	} else {
		v199 = F___pthread_mutex_unlock(m, v12)
		mBase = m.M
		m.G0 = v9 + int32(16)
		return int32(0)
	}
}
func F__ZL32insert_params_from_actual_paramsP18Prepared_statementR4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v51 int32
	_ = v51
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v51
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v14 = l1
	v16 = v9
	goto L5
L3:
	;
	goto L4
L4:
	;
	v51 = int32(0)
	goto L1
L5:
	;
	v20 = int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, v22, v23, v24)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v27 != 0 {
		v51 = v20
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v32 = F__ZN10Item_param17convert_str_valueEP3THD(m, v24, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v32 != 0 {
		v51 = v20
		goto L1
	} else {
		goto L11
	}
L11:
	;
	F__ZN10Item_param11sync_clonesEv(m, v24)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v37 = v16 + int32(4)
	if base.Ui32(v37) < base.Ui32(v9+v8<<(uint(int32(2))%32)) {
		v14 = v21
		v16 = v37
		goto L5
	} else {
		goto L13
	}
L13:
	;
	goto L6
}
func F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v109 int64
	_ = v109
	var v113 int64
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if v10 != int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	goto L5
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v14 != int32(2) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	goto L8
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 396, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L12
	}
L9:
	;
	return
L10:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 872, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L43
	}
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 284, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L24
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v25 != int32(1) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 872, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if v31 != int32(56) {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 396, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 284, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v39)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if v43 == int32(0) {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 800, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v39)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v49 != 0 {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 132, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int64)(m, v39)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	if v53 <= int64(0) {
		goto L9
	} else {
		goto L23
	}
L23:
	;
	v93 = v4
	v94 = v53
	goto L10
L24:
	;
	if v59 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return
L26:
	;
	goto L27
L27:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 800, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if v65 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return
L30:
	;
	goto L31
L31:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 396, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v68)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 112, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v71)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v75 != int32(1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return
L35:
	;
	goto L36
L36:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 872, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v71)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	if v81 != int32(56) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	return
L39:
	;
	goto L40
L40:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 132, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32) int64)(m, v21)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	if int64(0) < v88 {
		v93 = int32(1)
		v94 = v88
		goto L10
	} else {
		goto L42
	}
L42:
	;
	return
L43:
	;
	if v93 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v114 = m.G0
	v116 = v114 - int32(32)
	m.G0 = v116
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	if v118 != 0 {
		v121 = v118
		goto L51
	} else {
		goto L52
	}
L45:
	;
	v109 = int64(1)
	if v94 != v109 {
		goto L9
	} else {
		goto L50
	}
L46:
	;
	v113 = v94 - int64(1)
	goto L44
L47:
	;
	switch v97 - int32(1) {
	case 0:
		goto L45
	default:
		goto L9
	case 3:
		goto L46
	case 4:
		v113 = v94
		goto L44
	}
L48:
	;
	if v97 == int32(1) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	switch v97 - int32(6) {
	case 0:
		v113 = v94
		goto L44
	case 1:
		goto L46
	default:
		goto L9
	}
L50:
	;
	v113 = v109
	goto L44
L51:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 436, 4)))
	if v122 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1436, 4)))
	if v119 != 0 {
		v121 = v119
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v121 = v120
	goto L51
L54:
	;
	m.G0 = v116 + int32(32)
	goto L9
L55:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 248, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4))) = int32(16780264)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v138 == int32(5) {
		v164 = v4
		goto L62
	} else {
		goto L63
	}
L58:
	;
	if v125 == int32(0) {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 436, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 132, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32) int64)(m, v129)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	if base.Ui64(v132) < base.Ui64(v113) {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	goto L57
L62:
	;
	goto L67
L63:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4)))
	if v142 == int32(3) {
		v164 = v4
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	if v145 == v146 {
		v164 = v4
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v149 = v116 + int32(12)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 12, 4))) = v154
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v160
	goto L66
L66:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v164 = v162
	goto L62
L67:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v167 = F_alloc_root(m, v165, int32(96))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v167 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v116
	F__ZSt9terminatev(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L1
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	goto L54
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 436, 4))) = int32(0)
	goto L72
L74:
	;
	goto L75
L75:
	;
	v179 = F__ZN4ItemC2EP3THD(m, v167, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 88, 8))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = int32(16264724)
	v189 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 10, 1))) = uint8(v189)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 436, 4))) = v179
	F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m, l1, v121)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L1
	} else {
		goto L76
	}
L76:
	;
	v196 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 432, 1))) = uint8(v196)
	if v164 == int32(0) {
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v201 = v116 + int32(12)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4))) = v202
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4))) = v206
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v208
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v212
	goto L78
L78:
	;
	goto L72
}
func F__ZL33innodb_data_file_buffering_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v6 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v8 = int32(0)
	v9 = base.B2i32(v7 != v8)
	v11 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739441, 0, 1))))
	if base.B2i32(v13 != v8) != v9 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739441, 0, 1))) = uint8(v9)
		F__ZN11fil_space_t10reopen_allEv(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v22 = F___pthread_mutex_unlock(m, int32(18739396))
			mBase = m.M
			v24 = F___pthread_mutex_lock(m, int32(27404240))
			mBase = m.M
			return
		}
	} else {
		v22 = F___pthread_mutex_unlock(m, int32(18739396))
		mBase = m.M
		v24 = F___pthread_mutex_lock(m, int32(27404240))
		mBase = m.M
		return
	}
}
func F__ZL33row_upd_index_replace_new_col_valP8dfield_tPK12dict_field_tPK10dict_col_tPK11upd_field_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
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
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v15
	v17 = int32(1)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
	v24 = v18&int32(-2) | v21&v17
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v24)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
	v31 = v24&int32(-7) | v28&int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v31)
	if v15 == int32(-1) {
		v251 = v17
		return v251
	} else {
		v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
		v37 = v35 & int32(4095)
		if v37 != 0 {
			v38 = int32(0)
			if v21&int32(1) == v38 {
				v92 = v13
				v93 = v37
				v94 = v15
				v95 = v38
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v102 = int32(7)
				v108 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v98, int32(base.Ui32(v99)>>(uint(int32(24))%32))&v102, int32(base.Ui32(v99)>>(uint(int32(27))%32))&v102, v93, v94, v92)
				mBase = m.M
				v109 = m.ExcPending
				if v109 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v92
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v108
					v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
					v114 = v112 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v114)
					if v95 != 0 {
						return int32(1)
					} else {
						if v108 == int32(-1) {
							return int32(1)
						} else {
							if v92 == int32(0) {
								v162 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
								return int32(1)
							} else {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(24))), 0, 4)))
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(36))), 0, 4)))
								v135 = (v108 + int32(7)) & int32(-8)
								v136 = v131 + v135
								if base.Ui32(v128) < base.Ui32(v136) {
									v139 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v108)
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
										return int32(0)
									} else {
										if v139 == int32(0) {
											v157 = int32(0)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4)))
											v147 = v145 + v135
											v148 = v139
											v149 = v145
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
											v157 = v148 + v149
										}
										if v108 == int32(0) {
											v162 = v157
										} else {
											base.MemoryCopy(m, v157, v92, v108)
											v162 = v157
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
										return int32(1)
									}
								} else {
									v147 = v136
									v148 = v125
									v149 = v131
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
									v157 = v148 + v149
									if v108 == int32(0) {
										v162 = v157
									} else {
										base.MemoryCopy(m, v157, v92, v108)
										v162 = v157
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
									return int32(1)
								}
							}
						}
					}
				}
			} else {
				if base.Ui32(v37+int32(20)) <= base.Ui32(v15) {
					v92 = v13
					v93 = v37
					v94 = v15
					v95 = v38
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v102 = int32(7)
					v108 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v98, int32(base.Ui32(v99)>>(uint(int32(24))%32))&v102, int32(base.Ui32(v99)>>(uint(int32(27))%32))&v102, v93, v94, v92)
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v108
						v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
						v114 = v112 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v114)
						if v95 != 0 {
							return int32(1)
						} else {
							if v108 == int32(-1) {
								return int32(1)
							} else {
								if v92 == int32(0) {
									v162 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
									return int32(1)
								} else {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(24))), 0, 4)))
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(36))), 0, 4)))
									v135 = (v108 + int32(7)) & int32(-8)
									v136 = v131 + v135
									if base.Ui32(v128) < base.Ui32(v136) {
										v139 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v108)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											return int32(0)
										} else {
											if v139 == int32(0) {
												v157 = int32(0)
											} else {
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4)))
												v147 = v145 + v135
												v148 = v139
												v149 = v145
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
												v157 = v148 + v149
											}
											if v108 == int32(0) {
												v162 = v157
											} else {
												base.MemoryCopy(m, v157, v92, v108)
												v162 = v157
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
											return int32(1)
										}
									} else {
										v147 = v136
										v148 = v125
										v149 = v131
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
										v157 = v148 + v149
										if v108 == int32(0) {
											v162 = v157
										} else {
											base.MemoryCopy(m, v157, v92, v108)
											v162 = v157
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
										return int32(1)
									}
								}
							}
						}
					}
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(24))), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4)))
					v56 = (v37 + int32(7)) & int32(8184)
					v57 = v52 + v56
					if base.Ui32(v49) < base.Ui32(v57) {
						v60 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v37)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							if v60 == int32(0) {
								v80 = int32(0)
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(36))), 0, 4)))
								v70 = v60
								v71 = v68
								v72 = v68 + v56
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(36))), 0, 4))) = v72
								v80 = v70 + v71
							}
							v81 = int32(0)
							v82 = F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm(m, v80, v37, l5, v13, v15)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								if v80 == int32(0) {
									v251 = v81
									return v251
								} else {
									if v82 == int32(0) {
										v251 = v81
										return v251
									} else {
										v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
										v92 = v80
										v93 = v88 & int32(4095)
										v94 = v82
										v95 = int32(1)
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										v102 = int32(7)
										v108 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v98, int32(base.Ui32(v99)>>(uint(int32(24))%32))&v102, int32(base.Ui32(v99)>>(uint(int32(27))%32))&v102, v93, v94, v92)
										mBase = m.M
										v109 = m.ExcPending
										if v109 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v92
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v108
											v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
											v114 = v112 & int32(254)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v114)
											if v95 != 0 {
												return int32(1)
											} else {
												if v108 == int32(-1) {
													return int32(1)
												} else {
													if v92 == int32(0) {
														v162 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
														return int32(1)
													} else {
														v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
														v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(24))), 0, 4)))
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(36))), 0, 4)))
														v135 = (v108 + int32(7)) & int32(-8)
														v136 = v131 + v135
														if base.Ui32(v128) < base.Ui32(v136) {
															v139 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v108)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
																return int32(0)
															} else {
																if v139 == int32(0) {
																	v157 = int32(0)
																} else {
																	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4)))
																	v147 = v145 + v135
																	v148 = v139
																	v149 = v145
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
																	v157 = v148 + v149
																}
																if v108 == int32(0) {
																	v162 = v157
																} else {
																	base.MemoryCopy(m, v157, v92, v108)
																	v162 = v157
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
																return int32(1)
															}
														} else {
															v147 = v136
															v148 = v125
															v149 = v131
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
															v157 = v148 + v149
															if v108 == int32(0) {
																v162 = v157
															} else {
																base.MemoryCopy(m, v157, v92, v108)
																v162 = v157
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
															return int32(1)
														}
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v70 = v46
						v71 = v52
						v72 = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(36))), 0, 4))) = v72
						v80 = v70 + v71
						v81 = int32(0)
						v82 = F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm(m, v80, v37, l5, v13, v15)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							if v80 == int32(0) {
								v251 = v81
								return v251
							} else {
								if v82 == int32(0) {
									v251 = v81
									return v251
								} else {
									v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
									v92 = v80
									v93 = v88 & int32(4095)
									v94 = v82
									v95 = int32(1)
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									v102 = int32(7)
									v108 = F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m, v98, int32(base.Ui32(v99)>>(uint(int32(24))%32))&v102, int32(base.Ui32(v99)>>(uint(int32(27))%32))&v102, v93, v94, v92)
									mBase = m.M
									v109 = m.ExcPending
									if v109 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v92
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v108
										v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
										v114 = v112 & int32(254)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v114)
										if v95 != 0 {
											return int32(1)
										} else {
											if v108 == int32(-1) {
												return int32(1)
											} else {
												if v92 == int32(0) {
													v162 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
													return int32(1)
												} else {
													v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(24))), 0, 4)))
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(36))), 0, 4)))
													v135 = (v108 + int32(7)) & int32(-8)
													v136 = v131 + v135
													if base.Ui32(v128) < base.Ui32(v136) {
														v139 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v108)
														mBase = m.M
														v140 = m.ExcPending
														if v140 != 0 {
															return int32(0)
														} else {
															if v139 == int32(0) {
																v157 = int32(0)
															} else {
																v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4)))
																v147 = v145 + v135
																v148 = v139
																v149 = v145
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
																v157 = v148 + v149
															}
															if v108 == int32(0) {
																v162 = v157
															} else {
																base.MemoryCopy(m, v157, v92, v108)
																v162 = v157
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
															return int32(1)
														}
													} else {
														v147 = v136
														v148 = v125
														v149 = v131
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(36))), 0, 4))) = v147
														v157 = v148 + v149
														if v108 == int32(0) {
															v162 = v157
														} else {
															base.MemoryCopy(m, v157, v92, v108)
															v162 = v157
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
														return int32(1)
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
			if v168 != 0 {
				if v168 != int32(20) {
					if base.Ui32(v168) <= base.Ui32(int32(20)) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8770711), int32(8705500), int32(807))
						mBase = m.M
						v259 = m.ExcPending
						if v259 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(24))), 0, 4)))
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(36))), 0, 4)))
						v197 = (v168 + int32(7)) & int32(131064)
						v198 = v193 + v197
						if base.Ui32(v190) < base.Ui32(v198) {
							v201 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v168)
							mBase = m.M
							v202 = m.ExcPending
							if v202 != 0 {
								return int32(0)
							} else {
								if v201 == int32(0) {
									v219 = int32(0)
								} else {
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+int32(36))), 0, 4)))
									v209 = v207 + v197
									v210 = v201
									v211 = v207
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(36))), 0, 4))) = v209
									v219 = v210 + v211
								}
								v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
								v222 = v220 - int32(20)
								if v222 != 0 {
									base.MemoryCopy(m, v219, v13, v222)
								} else {
								}
								v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
								v226 = int32(20)
								v227 = v219 + v224 - v226
								v230 = v15 + v13 - v226
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 4))) = v231
								v233 = int32(0)
								v234, v234__h = base.Simd_p_fx119(m, v230, v233, v227)
								v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v237
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v219
								v240 = int32(1)
								v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
								v243 = v241 | v240
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v243)
								v251 = v240
								return v251
							}
						} else {
							v209 = v198
							v210 = v187
							v211 = v193
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(36))), 0, 4))) = v209
							v219 = v210 + v211
							v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
							v222 = v220 - int32(20)
							if v222 != 0 {
								base.MemoryCopy(m, v219, v13, v222)
							} else {
							}
							v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
							v226 = int32(20)
							v227 = v219 + v224 - v226
							v230 = v15 + v13 - v226
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 4))) = v231
							v233 = int32(0)
							v234, v234__h = base.Simd_p_fx119(m, v230, v233, v227)
							v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v237
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v219
							v240 = int32(1)
							v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
							v243 = v241 | v240
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v243)
							v251 = v240
							return v251
						}
					}
				} else {
					v171 = int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v171
					v174 = v31 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v174)
					v178 = v15 + v13 - v171
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v178
					v260 = v171
					v261 = v178
					v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(24))), 0, 4)))
					v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(36))), 0, 4)))
					v272 = (v260 + int32(7)) & int32(-8)
					v273 = v268 + v272
					if base.Ui32(v265) < base.Ui32(v273) {
						v276 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v260)
						mBase = m.M
						v277 = m.ExcPending
						if v277 != 0 {
							return int32(0)
						} else {
							if v276 == int32(0) {
								v294 = int32(0)
							} else {
								v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(36))), 0, 4)))
								v284 = v282 + v272
								v285 = v276
								v286 = v282
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(36))), 0, 4))) = v284
								v294 = v285 + v286
							}
							if v260 != 0 {
								base.MemoryCopy(m, v294, v261, v260)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v294
							return int32(1)
						}
					} else {
						v284 = v273
						v285 = v262
						v286 = v268
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(36))), 0, 4))) = v284
						v294 = v285 + v286
						if v260 != 0 {
							base.MemoryCopy(m, v294, v261, v260)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v294
						return int32(1)
					}
				}
			} else {
				if v13 != 0 {
					v260 = v15
					v261 = v13
					v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(24))), 0, 4)))
					v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(36))), 0, 4)))
					v272 = (v260 + int32(7)) & int32(-8)
					v273 = v268 + v272
					if base.Ui32(v265) < base.Ui32(v273) {
						v276 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v260)
						mBase = m.M
						v277 = m.ExcPending
						if v277 != 0 {
							return int32(0)
						} else {
							if v276 == int32(0) {
								v294 = int32(0)
							} else {
								v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+int32(36))), 0, 4)))
								v284 = v282 + v272
								v285 = v276
								v286 = v282
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(36))), 0, 4))) = v284
								v294 = v285 + v286
							}
							if v260 != 0 {
								base.MemoryCopy(m, v294, v261, v260)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v294
							return int32(1)
						}
					} else {
						v284 = v273
						v285 = v262
						v286 = v268
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(36))), 0, 4))) = v284
						v294 = v285 + v286
						if v260 != 0 {
							base.MemoryCopy(m, v294, v261, v260)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v294
						return int32(1)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					return int32(1)
				}
			}
		}
	}
}
func F__ZL34innodb_tablespaces_encryption_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12616)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18752480)
	return int32(0)
}
func F__ZL35create_json_schema_additional_itemsP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(48))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = int32(0)
			v18 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(18584248)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16746052)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v6 + int32(32)
		} else {
		}
		return v6
	}
}
func F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v118 int32
	_ = v118
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 46, 4)))
	v14 = int32(8)
	if base.Ui32(int32(base.Ui32((v8^base.I32_rotr(v8, int32(16)))&int32(-16711936))>>(uint(v14)%32))^base.I32_rotr(v8, v14)) <= base.Ui32(l1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = F__Z16fil_space_extendP11fil_space_tj(m, l0, l1+int32(1))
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
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8613135), int32(8703343), int32(610))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L4
	} else {
		goto L28
	}
L4:
	;
	return int32(0)
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v33 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 46, 4))) = int32(base.Ui32((v27^base.I32_rotr(v27, int32(16)))&int32(-16711936))>>(uint(v33)%32)) ^ base.I32_rotr(v27, v33)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v44) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v118&int32(1) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L7:
	;
	v47 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(16), 8))), uint64(v47))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v52 = v50 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v52)
	if v50&int32(3) == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v58 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v66 = v63
	v67 = v58 << (uint(int32(3)) % 32)
	goto L13
L13:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v70 != l2 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v102 = int32(8)
	v105 = v67 - v102
	if v105 != 0 {
		v66 = v66 + v102
		v67 = v105
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(4))), 0, 4)))
	if v74&int32(6) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v74&int32(16) != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(4))), 0, 4))) = v74 | int32(16)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v86&int32(8) != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v90 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(16), 8)))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v90) < base.Ui64(int64(2)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v98 = int32(8)
	goto L22
L21:
	;
	v98 = int32(0)
	goto L22
L22:
	;
	v99 = v91&int32(247) | v98
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v99)
	goto L6
L23:
	;
	goto L14
L24:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v127 = v26 + int32(46)
	v128 = v127 - v39
	v131 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v123, l2, int32(4), int32(1), v128&int32(65535))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v146
	return v22
L27:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	v137 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 516, 4))) = v131 - v135 - v137
	v141 = v128 + v137
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v141)
	goto L26
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL35mark_full_partition_used_with_partsP19st_part_prune_paramj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v63 int32
	_ = v63
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 332, 4)))
	if v7 == int32(0) {
	} else {
		v10 = l1 * v7
		if v7&int32(1) != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
			v18 = v13 + int32(base.Ui32(v10)>>(uint(int32(3))%32))&int32(536870904)
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v19 | int64(1)<<(uint(base.I64_extend_i32_u(v10))%64)
			v27 = v10 + int32(1)
		} else {
			v27 = v10
		}
		if v7 == int32(1) {
		} else {
			v32 = v27
			for {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
				v37 = int32(3)
				v39 = int32(536870904)
				v41 = v36 + int32(base.Ui32(v32)>>(uint(v37)%32))&v39
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
				v43 = int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v42 | v43<<(uint(base.I64_extend_i32_u(v32))%64)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
				v50 = v32 + int32(1)
				v55 = v48 + int32(base.Ui32(v50)>>(uint(v37)%32))&v39
				v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v56 | v43<<(uint(base.I64_extend_i32_u(v50))%64)
				v63 = v32 + int32(2)
				if v7+v10 != v63 {
					v32 = v63
					continue
				} else {
					break
				}
				break
			}
		}
	}
	return
}
func F__ZL37create_json_schema_dependent_requiredP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v2, v2__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(48))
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
			v20 = int32(32)
			base.Simd_p_v128_store(m, v7, v20, v2, v2__h)
			base.Simd_p_v128_store(m, v7, int32(0), v2, v2__h)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v7 + v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16748360)
		} else {
		}
		return v7
	}
}
func F__ZL37innodb_compression_algorithm_validateP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744496, 0, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v21 = int32(257)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 9, 2))) = uint16(v21)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620276, 0, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 11, 1))) = uint8(v25)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620192, 0, 4)))
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v29)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620176, 0, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v33)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620232, 0, 4)))
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v37)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620256, 0, 4)))
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v41)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+(v9+int32(9)))), 0, 1))))
			if v46 == int32(0) {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(2))%32))), 18753744, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v51
				F_my_printf_error(m, int32(138), int32(8840768), int32(2048), v9)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v64 = v46 ^ int32(1)
					m.G0 = v9 + int32(16)
					return v64
				}
			} else {
				v64 = v46 ^ int32(1)
				m.G0 = v9 + int32(16)
				return v64
			}
		} else {
			v64 = int32(1)
			m.G0 = v9 + int32(16)
			return v64
		}
	}
}
func F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v97 int32
	_ = v97
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = int32(0)
	goto L3
L2:
	;
	v17 = int32(5)
	goto L3
L3:
	;
	if l4 != int32(4) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v194 = v193 + v17
	if l5 != 0 {
		goto L31
	} else {
		goto L32
	}
L5:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	v193 = v178
	goto L4
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v24 = int32(base.Ui32(v20)>>(uint(int32(20))%32)) & int32(1023)
	if l5&base.B2i32(base.Ui32(l2) <= base.Ui32(v24)) != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v29 = int32(1023)
	v30 = int32(base.Ui32(v20)>>(uint(int32(10))%32)) & v29
	v32 = v20 & v29
	if base.Ui32(l2) < base.Ui32(v32) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v35 = v32 - l2
	if base.Ui32(v35) < base.Ui32(int32(5)) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v157 = v30
	goto L10
L10:
	;
	if base.Ui32(int32(-129)) < base.Ui32(v24-l2) {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	v128 = v34 + v115*int32(12)
	v130 = v112
	v132 = v32 - v115
	goto L21
L12:
	;
	v112 = v30
	v115 = l2
	goto L11
L13:
	;
	goto L14
L14:
	;
	v45 = v35 & int32(3)
	if v45 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v47 = v45
	goto L17
L16:
	;
	v47 = int32(4)
	goto L17
L17:
	;
	v56 = v34 + l2*int32(12)
	v58 = v47 + l2 - v32
	v62, v62__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v30)
	goto L18
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(36))), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(24))), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(12))), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v76 = int32(0)
	v93, v93__h = base.Simd_p_fx181(m, v75, v74, v71, v68, v62, v62__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v97 = v58 + int32(4)
	if v97 != 0 {
		v56 = v56 + int32(48)
		v58 = v97
		v62, v62__h = v93, v93__h
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v100, v100__h = base.Simd_p_fx96(m, v93, v93__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v100, v100__h)
	v112 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	v115 = l2 + (v35 - v47)
	goto L11
L20:
	;
	goto L19
L21:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v142 = int32(1)
	v146 = v130 + int32(base.Ui32(v139)>>(uint(int32(8))%32))&v142 - v142
	v150 = v132 - v142
	if v150 != 0 {
		v128 = v128 + int32(12)
		v130 = v146
		v132 = v150
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v157 = v146
	goto L10
L23:
	;
	goto L22
L24:
	;
	v174 = int32(1)
	goto L26
L25:
	;
	v174 = int32(2)
	goto L26
L26:
	;
	v193 = int32(base.Ui32(v157+int32(7))>>(uint(int32(3))%32)) + v174
	goto L4
L27:
	;
	if l3 != 0 {
		goto L78
	} else {
		goto L79
	}
L28:
	;
	v325 = l1
	v328 = v321
	v330 = int32(0)
	v331 = v194
	goto L65
L29:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v321 = v316
	v322 = l1 + l2*int32(20)
	goto L28
L30:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v200 = l1 + l2*int32(20)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 36, 4)))
	if v202&int32(1) != 0 {
		v321 = v197
		v322 = v200
		goto L28
	} else {
		goto L36
	}
L31:
	;
	if l2 != 0 {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if l2 != 0 {
		goto L29
	} else {
		goto L35
	}
L34:
	;
	v386 = int32(0)
	v387 = v194
	goto L27
L35:
	;
	v386 = int32(0)
	v387 = v194
	goto L27
L36:
	;
	v207 = l1
	v210 = v197
	v212 = int32(0)
	v213 = v194
	goto L37
L37:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(8))), 0, 4)))
	if v222 != int32(-1) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v386 = v307
	v387 = v308
	goto L27
L39:
	;
	v227 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(9))), 0, 2))))
	if v227&int32(16368) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v307 = v212
	v308 = v213
	goto L41
L41:
	;
	v314 = v207 + int32(20)
	if base.Ui32(v314) < base.Ui32(v200) {
		v207 = v314
		v210 = v210 + int32(12)
		v212 = v307
		v213 = v308
		goto L37
	} else {
		goto L64
	}
L42:
	;
	v307 = v212 + v222
	v308 = v301
	goto L41
L43:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(4))), 0, 1))))
	if v280&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L44:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+int32(4))), 0, 4)))
	v237 = v235 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v237) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v235&int32(16776960) != 0 {
		v301 = v213
		goto L42
	} else {
		goto L58
	}
L46:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L56
	} else {
		goto L57
	}
L47:
	;
	v241 = int32(1) << (uint(v237) % 32)
	if v241&int32(1868) != 0 {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	if v241&int32(22578) != 0 {
		goto L43
	} else {
		goto L49
	}
L49:
	;
	if v237 != int32(13) {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	if v235&int32(16776960) == int32(0) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1, 1))))
	if v252&int32(4) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v263 = int32(0)
	goto L54
L53:
	;
	v263 = (int32(base.Ui32(v235)>>(uint(int32(24))%32)) ^ int32(base.Ui32(v235)>>(uint(int32(27))%32))) & int32(7)
	goto L54
L54:
	;
	if v263 != 0 {
		goto L43
	} else {
		goto L55
	}
L55:
	;
	v301 = v213
	goto L42
L56:
	;
	return int32(0)
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	goto L43
L59:
	;
	v301 = v213 + int32(2)
	goto L42
L60:
	;
	if base.Ui32(v222) < base.Ui32(int32(128)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v301 = v213 + int32(1)
	goto L42
L62:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	if v286&int32(16711680) != 0 {
		goto L59
	} else {
		goto L63
	}
L63:
	;
	switch v286&int32(255) - int32(5) {
	case 0, 9:
		goto L59
	default:
		goto L61
	}
L64:
	;
	goto L38
L65:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+int32(8))), 0, 4)))
	if v340 != int32(-1) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v386 = v373
	v387 = v374
	goto L27
L67:
	;
	v345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(9))), 0, 2))))
	if v345&int32(16368) != 0 {
		v370 = v331
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v373 = v330
	v374 = v331
	goto L69
L69:
	;
	v378 = v325 + int32(20)
	if base.Ui32(v378) < base.Ui32(v322) {
		v325 = v378
		v328 = v328 + int32(12)
		v330 = v373
		v331 = v374
		goto L65
	} else {
		goto L77
	}
L70:
	;
	v373 = v330 + v340
	v374 = v370
	goto L69
L71:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+int32(4))), 0, 1))))
	if v350&int32(1) != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v370 = v331 + int32(2)
	goto L70
L73:
	;
	if base.Ui32(v340) < base.Ui32(int32(128)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v370 = v331 + int32(1)
	goto L70
L75:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 4, 4)))
	if v356&int32(16711680) != 0 {
		goto L72
	} else {
		goto L76
	}
L76:
	;
	switch v356&int32(255) - int32(5) {
	case 0, 9:
		goto L72
	default:
		goto L74
	}
L77:
	;
	goto L66
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v387
	goto L80
L79:
	;
	goto L80
L80:
	;
	return v386 + v387
}
