package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v90 int64
	_ = v90
	var v93 int64
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v128 int64
	_ = v128
	var v135 int64
	_ = v135
	var v136 int64
	_ = v136
	var v141 int64
	_ = v141
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v154 int64
	_ = v154
	var v161 int64
	_ = v161
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v374 int64
	_ = v374
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v386 int64
	_ = v386
	var v387 int32
	_ = v387
	var v389 int64
	_ = v389
	var v396 int64
	_ = v396
	var v399 int64
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int64
	_ = v407
	var v413 int32
	_ = v413
	var v416 int64
	_ = v416
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v424 int32
	_ = v424
	var v426 int64
	_ = v426
	var v427 int64
	_ = v427
	var v429 int64
	_ = v429
	var v434 int64
	_ = v434
	var v441 int64
	_ = v441
	var v442 int64
	_ = v442
	var v447 int64
	_ = v447
	var v454 int64
	_ = v454
	var v455 int64
	_ = v455
	var v460 int64
	_ = v460
	var v467 int64
	_ = v467
	var v468 int64
	_ = v468
	var v470 int32
	_ = v470
	var v475 int64
	_ = v475
	var v480 int32
	_ = v480
	var v484 int64
	_ = v484
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v500 int64
	_ = v500
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v519 int32
	_ = v519
	var v525 int32
	_ = v525
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v612 int32
	_ = v612
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v715 int32
	_ = v715
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	if l0 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v10 + int32(160)
	return
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v12 != l1 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L8
L6:
	;
	goto L5
L7:
	;
	goto L112
L8:
	;
	if l2 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v670 = m.ExcPending
	if v670 != 0 {
		goto L110
	} else {
		goto L111
	}
L11:
	;
	if base.Ui32(v29-int32(17854)) < base.Ui32(int32(2)) {
		goto L7
	} else {
		goto L101
	}
L12:
	;
	v16 = base.AtomicLoad32_16u(m, l2, int32(6))
	v18 = v16 & int32(7)
	if v18 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v50 = l1 + v47 - int32(8)
	if l3 != 0 {
		goto L25
	} else {
		goto L26
	}
L15:
	;
	v21 = int32(512) << (uint(v18) % 32)
	goto L17
L16:
	;
	v21 = int32(0)
	goto L17
L17:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))))
	v23 = int32(8)
	v29 = (v22<<(uint(v23)%32) | int32(base.Ui32(v22)>>(uint(v23)%32))) & int32(65535)
	if base.Ui32(int32(12)) < base.Ui32(v29) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v33 = int32(1) << (uint(v29) % 32)
	if v33&int32(809) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v33&int32(6144) == int32(0) {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if v21 == int32(0) {
		goto L7
	} else {
		goto L23
	}
L22:
	;
	goto L7
L23:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	base.MemoryCopy(m, v44, l1, v21)
	goto L7
L24:
	;
	v612 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v57)), 0, 4))) = int32(base.Ui32((v480^base.I32_rotr(v480, int32(16)))&int32(-16711936))>>(uint(v612)%32)) ^ base.I32_rotr(v480, v612)
	goto L2
L25:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v51
	goto L28
L26:
	;
	goto L27
L27:
	;
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8))) = v484
	if l0 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L28:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v57 = v55 - int32(4)
	v63 = base.I64_extend_i32_u(int32(-1))
	v64 = l1 + v57
	v68 = (l1 + int32(15)) & int32(-16)
	if base.Ui32(v64) < base.Ui32(v68) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L24
L32:
	;
	v172 = v64 - v168
	if int32(16) <= v172 {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v168 = l1
	v169 = v63
	goto L32
L34:
	;
	goto L35
L35:
	;
	if l1 == v68 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v168 = l1
	v169 = v63
	goto L32
L37:
	;
	goto L38
L38:
	;
	v71 = int32(0)
	v74 = (v71 - l1) & int32(3)
	if v74 == v71 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if base.Ui32(int32(-4)) < base.Ui32(l1-v68) {
		v168 = v68
		v169 = v101
		goto L32
	} else {
		goto L46
	}
L40:
	;
	v98 = l1
	v101 = v63
	goto L39
L41:
	;
	goto L42
L42:
	;
	v77 = l1
	v80 = v63
	v81 = v74
	goto L43
L43:
	;
	v83 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v83^v80&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v93 = v90 ^ int64(base.Ui64(v80)>>(uint(int64(8))%64))
	v94 = int32(1)
	v95 = v77 + v94
	v97 = v81 - v94
	if v97 != 0 {
		v77 = v95
		v80 = v93
		v81 = v97
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v98 = v95
	v101 = v93
	goto L39
L45:
	;
	goto L44
L46:
	;
	v107 = v98
	v110 = v101
	goto L47
L47:
	;
	v113 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
	v114 = int64(255)
	v118 = int32(2)
	v120 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v113^v110&v114)<<(uint(v118)%32))), 16320896, 4))))
	v121 = int64(8)
	v123 = v120 ^ int64(base.Ui64(v110)>>(uint(v121)%64))
	v128 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(1))), 0, 1))))
	v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v128^v123&v114)<<(uint(v118)%32))), 16320896, 4))))
	v136 = int64(base.Ui64(v123)>>(uint(v121)%64)) ^ v135
	v141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v118)), 0, 1))))
	v148 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v141^v136&v114)<<(uint(v118)%32))), 16320896, 4))))
	v149 = int64(base.Ui64(v136)>>(uint(v121)%64)) ^ v148
	v154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(3))), 0, 1))))
	v161 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v154^v149&v114)<<(uint(v118)%32))), 16320896, 4))))
	v162 = int64(base.Ui64(v149)>>(uint(v121)%64)) ^ v161
	v164 = v107 + int32(4)
	if v164 != v68 {
		v107 = v164
		v110 = v162
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v168 = v68
	v169 = v162
	goto L32
L49:
	;
	goto L48
L50:
	;
	v177 = base.I32_wrap_i64(v169)
	v179 = v168
	v181 = v64 - v168
	goto L53
L51:
	;
	v298 = v168
	v299 = v169
	v300 = v172
	goto L52
L52:
	;
	if int32(8) <= v300 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(12))), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(8))), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(4))), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v193 = v192 ^ v177
	v194 = int32(6)
	v196 = int32(1020)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v193)>>(uint(v194)%32))&v196)), 16322944, 4)))
	v199 = int32(255)
	v201 = int32(2)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193&v199<<(uint(v201)%32))), 16321920, 4)))
	v205 = int32(14)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v193)>>(uint(v205)%32))&v196)), 16323968, 4)))
	v211 = int32(22)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v193)>>(uint(v211)%32))&v196)), 16320896, 4)))
	v217 = v191 ^ (v198 ^ v203 ^ v209 ^ v215)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v217)>>(uint(v194)%32))&v196)), 16322944, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217&v199<<(uint(v201)%32))), 16321920, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v217)>>(uint(v205)%32))&v196)), 16323968, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v217)>>(uint(v211)%32))&v196)), 16320896, 4)))
	v241 = v188 ^ (v222 ^ v227 ^ v233 ^ v239)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v241)>>(uint(v194)%32))&v196)), 16322944, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241&v199<<(uint(v201)%32))), 16321920, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v241)>>(uint(v205)%32))&v196)), 16323968, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v241)>>(uint(v211)%32))&v196)), 16320896, 4)))
	v265 = v185 ^ (v246 ^ v251 ^ v257 ^ v263)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v265)>>(uint(v194)%32))&v196)), 16322944, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265&v199<<(uint(v201)%32))), 16321920, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v265)>>(uint(v205)%32))&v196)), 16323968, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v265)>>(uint(v211)%32))&v196)), 16320896, 4)))
	v288 = v270 ^ v275 ^ v281 ^ v287
	v289 = int32(16)
	v290 = v179 + v289
	v292 = v181 - v289
	if int32(15) < v292 {
		v177 = v288
		v179 = v290
		v181 = v292
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v298 = v290
	v299 = base.I64_extend_i32_u(v288)
	v300 = v292
	goto L52
L55:
	;
	goto L54
L56:
	;
	v306 = base.I32_wrap_i64(v299)
	v308 = v298
	v310 = v64 - v298
	goto L59
L57:
	;
	v373 = v298
	v374 = v299
	goto L58
L58:
	;
	if v373 == v64 {
		v475 = v374
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+int32(4))), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v316 = v315 ^ v306
	v317 = int32(6)
	v319 = int32(1020)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v316)>>(uint(v317)%32))&v319)), 16322944, 4)))
	v322 = int32(255)
	v324 = int32(2)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316&v322<<(uint(v324)%32))), 16321920, 4)))
	v328 = int32(14)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v316)>>(uint(v328)%32))&v319)), 16323968, 4)))
	v334 = int32(22)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v316)>>(uint(v334)%32))&v319)), 16320896, 4)))
	v340 = v314 ^ (v321 ^ v326 ^ v332 ^ v338)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v340)>>(uint(v317)%32))&v319)), 16322944, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340&v322<<(uint(v324)%32))), 16321920, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v340)>>(uint(v328)%32))&v319)), 16323968, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v340)>>(uint(v334)%32))&v319)), 16320896, 4)))
	v363 = v345 ^ v350 ^ v356 ^ v362
	v364 = int32(8)
	v365 = v308 + v364
	v367 = v310 - v364
	if int32(7) < v367 {
		v306 = v363
		v308 = v365
		v310 = v367
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v373 = v365
	v374 = base.I64_extend_i32_u(v363)
	goto L58
L61:
	;
	goto L60
L62:
	;
	v480 = base.I32_wrap_i64(v475) ^ int32(-1)
	goto L31
L63:
	;
	v380 = (v64 - v373) & int32(3)
	if v380 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v373-v64) {
		v475 = v407
		goto L62
	} else {
		goto L71
	}
L65:
	;
	v404 = v373
	v407 = v374
	goto L64
L66:
	;
	goto L67
L67:
	;
	v383 = v373
	v386 = v374
	v387 = v380
	goto L68
L68:
	;
	v389 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))))
	v396 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v389^v386&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v399 = v396 ^ int64(base.Ui64(v386)>>(uint(int64(8))%64))
	v400 = int32(1)
	v401 = v383 + v400
	v403 = v387 - v400
	if v403 != 0 {
		v383 = v401
		v386 = v399
		v387 = v403
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v404 = v401
	v407 = v399
	goto L64
L70:
	;
	goto L69
L71:
	;
	v413 = v404
	v416 = v407
	goto L72
L72:
	;
	v419 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 1))))
	v420 = int64(255)
	v424 = int32(2)
	v426 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v419^v416&v420)<<(uint(v424)%32))), 16320896, 4))))
	v427 = int64(8)
	v429 = v426 ^ int64(base.Ui64(v416)>>(uint(v427)%64))
	v434 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(1))), 0, 1))))
	v441 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v434^v429&v420)<<(uint(v424)%32))), 16320896, 4))))
	v442 = int64(base.Ui64(v429)>>(uint(v427)%64)) ^ v441
	v447 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+v424)), 0, 1))))
	v454 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v447^v442&v420)<<(uint(v424)%32))), 16320896, 4))))
	v455 = int64(base.Ui64(v442)>>(uint(v427)%64)) ^ v454
	v460 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(3))), 0, 1))))
	v467 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v460^v455&v420)<<(uint(v424)%32))), 16320896, 4))))
	v468 = int64(base.Ui64(v455)>>(uint(v427)%64)) ^ v467
	v470 = v413 + int32(4)
	if v470 != v64 {
		v413 = v470
		v416 = v468
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v475 = v468
	goto L62
L74:
	;
	goto L73
L75:
	;
	v587 = F__Z19buf_calc_page_crc32PKh(m, l1)
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L10
	} else {
		goto L100
	}
L76:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v489 != int32(16384) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v492 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))))
	v493 = int32(8)
	v497 = v492<<(uint(v493)%32) | int32(base.Ui32(v492)>>(uint(v493)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v497)
	v500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v501 = base.I32_wrap_i64(v500)
	switch v501 & int32(16383) {
	case 0:
		goto L80
	case 1:
		v525 = int32(5)
		goto L78
	default:
		goto L81
	case 5:
		goto L82
	}
L78:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))) = uint16(v525)
	if v497&int32(65535) == v525 {
		goto L75
	} else {
		goto L90
	}
L79:
	;
	if base.Ui32(v508-int32(17854)) < base.Ui32(int32(2)) {
		goto L75
	} else {
		goto L89
	}
L80:
	;
	if v501 != 0 {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v508 = v497 & int32(65535)
	if base.Ui32(int32(18)) < base.Ui32(v508) {
		goto L79
	} else {
		goto L84
	}
L82:
	;
	if v500 != int64(5) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v525 = int32(7)
	goto L78
L84:
	;
	if int32(1)<<(uint(v508)%32)&int32(269533) == int32(0) {
		goto L79
	} else {
		goto L85
	}
L85:
	;
	goto L75
L86:
	;
	v519 = int32(9)
	goto L88
L87:
	;
	v519 = int32(8)
	goto L88
L88:
	;
	v525 = v519
	goto L78
L89:
	;
	v525 = int32(13)
	goto L78
L90:
	;
	v531 = v10 + int32(16)
	base.MemoryFill(m, v531, int32(0), int32(140))
	v537 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v531)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L10
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8924041)
	v543 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v537, v10+int32(156))
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L10
	} else {
		goto L92
	}
L92:
	;
	v545 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v543, l0)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L10
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8921717)
	v551 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v545, v10+int32(156))
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L10
	} else {
		goto L94
	}
L94:
	;
	v555 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v551, v10+int32(14))
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L10
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8919348)
	v561 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v555, v10+int32(156))
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L10
	} else {
		goto L96
	}
L96:
	;
	v565 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v561, v10+int32(12))
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L10
	} else {
		goto L97
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8844208)
	v571 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v565, v10+int32(156))
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L10
	} else {
		goto L98
	}
L98:
	;
	F__ZN2ib4infoD2Ev(m, v537)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L10
	} else {
		goto L99
	}
L99:
	;
	v575 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))))
	v576 = int32(8)
	v580 = v575<<(uint(v576)%32) | int32(base.Ui32(v575)>>(uint(v576)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v580)
	goto L75
L100:
	;
	v594 = int32(8)
	v598 = int32(base.Ui32((v587^base.I32_rotr(v587, int32(16)))&int32(-16711936))>>(uint(v594)%32)) ^ base.I32_rotr(v587, v594)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v598
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v601-v594)), 0, 4))) = v598
	goto L2
L101:
	;
	v624 = v10 + int32(16)
	base.MemoryFill(m, v624, int32(0), int32(140))
	v630 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v624)
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L10
	} else {
		goto L102
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8806573)
	v636 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v630, v10+int32(156))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L10
	} else {
		goto L103
	}
L103:
	;
	F__ZN2ib5errorD2Ev(m, v630)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L10
	} else {
		goto L104
	}
L104:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, v641, l1, v21)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L10
	} else {
		goto L105
	}
L105:
	;
	v647 = F_fwrite(m, int32(8807139), int32(44), int32(1), v641)
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L10
	} else {
		goto L106
	}
L106:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, v641, v649, v21)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L10
	} else {
		goto L107
	}
L107:
	;
	F_fputc(m, int32(10), v641)
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L10
	} else {
		goto L108
	}
L108:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701699), int32(500))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L10
	} else {
		goto L109
	}
L109:
	;
	goto L1
L110:
	;
	return
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L116
L113:
	;
	v715 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4))) = int32(base.Ui32((v695^base.I32_rotr(v695, int32(16)))&int32(-16711936))>>(uint(v715)%32)) ^ base.I32_rotr(v695, v715)
	goto L2
L115:
	;
	goto L113
L116:
	;
	v682 = int32(0)
	v684 = F_my_crc32c(m, v682, v672+int32(4), int32(12))
	mBase = m.M
	v687 = F_my_crc32c(m, v682, v672+int32(24), int32(2))
	mBase = m.M
	v690 = int32(34)
	v694 = F_my_crc32c(m, v682, v672+v690, v21-v690)
	mBase = m.M
	v695 = v684 ^ v687 ^ v694
	goto L115
}
func F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v59 int32
	_ = v59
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
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v385 int32
	_ = v385
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v463 int32
	_ = v463
	var v474 int32
	_ = v474
	var v487 int32
	_ = v487
	var v500 int32
	_ = v500
	v12 = int32(0)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(32))), 0, 4)))
	if base.Ui32(v25&int32(1023)) < base.Ui32(l3) {
		v500 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v500
L2:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 25, 1))))
	if v29&int32(28) != 0 {
		v500 = v12
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 37, 1))))
	if v32&int32(8) != 0 {
		v500 = v12
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(1)
L6:
	;
	goto L7
L7:
	;
	v59 = v12
	goto L8
L8:
	;
	v65 = v59 * int32(12)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v67 = v65 + v66
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	if v68 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v500 = v337
	goto L1
L10:
	;
	v69 = F_strlen(m, v68)
	mBase = m.M
	v70 = v69
	goto L12
L11:
	;
	v70 = int32(0)
	goto L12
L12:
	;
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 2))))
	if v71&int32(4095) != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v487 = v59 + int32(1)
	if v487 != l3 {
		v59 = v487
		goto L8
	} else {
		goto L102
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = l4
	v500 = v463
	goto L1
L15:
	;
	v74 = int32(0)
	if l8 == v74 {
		v500 = v74
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(8))), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	if l7 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if l9 == int32(0) {
		v500 = v74
		goto L1
	} else {
		goto L19
	}
L19:
	;
	if l10 == int32(0) {
		v500 = v74
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v463 = v74
	v474 = int32(2)
	goto L14
L21:
	;
	if v86&int32(8192) != 0 {
		goto L28
	} else {
		goto L29
	}
L22:
	;
	if v86&int32(256) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v93 = int32(0)
	if l8 == v93 {
		v500 = v93
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if l9 == int32(0) {
		v500 = v93
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if l10 == int32(0) {
		v500 = v93
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v463 = v93
	v474 = int32(3)
	goto L14
L27:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v59<<(uint(int32(2))%32))), 0, 4)))
	if v325 != 0 {
		goto L65
	} else {
		goto L66
	}
L28:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 2))))
	if v103&int32(4092) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v211 = v85 & int32(1023)
	if l1 != 0 {
		goto L49
	} else {
		goto L50
	}
L31:
	;
	v311 = int32(8951523)
	v312 = int32(0)
	goto L27
L32:
	;
	goto L33
L33:
	;
	v125 = int32(0)
	goto L34
L34:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v133 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v311 = v180
	v312 = v181
	goto L27
L36:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), v68, v70, v180, v181, int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L44
	} else {
		goto L45
	}
L37:
	;
	v136 = int32(0)
	v180 = v136
	v181 = v136
	goto L36
L38:
	;
	goto L39
L39:
	;
	v138 = F_strlen(m, v133)
	mBase = m.M
	if v125 == int32(0) {
		v180 = v133
		v181 = v138
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v152 = v133
	v153 = v138
	v154 = v125
	goto L41
L41:
	;
	v164 = int32(1)
	v165 = v152 + v153 + v164
	v166 = F_strlen(m, v165)
	mBase = m.M
	v168 = v154 - v164
	if v168 != 0 {
		v152 = v165
		v153 = v166
		v154 = v168
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v180 = v165
	v181 = v166
	goto L36
L43:
	;
	goto L42
L44:
	;
	return int32(0)
L45:
	;
	if v196 == int32(0) {
		v311 = v180
		v312 = v181
		goto L27
	} else {
		goto L46
	}
L46:
	;
	v203 = v125 + int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v203) < base.Ui32(int32(base.Ui32(v204)>>(uint(int32(10))%32))&int32(1023)) {
		v125 = v203
		goto L34
	} else {
		goto L47
	}
L47:
	;
	goto L35
L48:
	;
	v298 = int32(0)
	v311 = v298
	v312 = v298
	goto L27
L49:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v211<<(uint(int32(2))%32))), 0, 4)))
	if v215 == int32(0) {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v222 = v219 + v211*int32(20)
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 1, 1))))
	if v223&int32(32) != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v218 = F_strlen(m, v215)
	mBase = m.M
	v311 = v215
	v312 = v218
	goto L27
L53:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v226 == int32(0) {
		goto L48
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v263 == int32(0) {
		goto L48
	} else {
		goto L61
	}
L56:
	;
	v229 = F_strlen(m, v226)
	mBase = m.M
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v222 == v230 {
		v311 = v226
		v312 = v229
		goto L27
	} else {
		goto L57
	}
L57:
	;
	v246 = v226
	v247 = v229
	v248 = (v222 - v230) >> (uint(int32(5)) % 32)
	goto L58
L58:
	;
	v258 = int32(1)
	v259 = v246 + v247 + v258
	v260 = F_strlen(m, v259)
	mBase = m.M
	v262 = v248 - v258
	if v262 != 0 {
		v246 = v259
		v247 = v260
		v248 = v262
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v311 = v259
	v312 = v260
	goto L27
L60:
	;
	goto L59
L61:
	;
	v277 = v263
	v279 = v211
	goto L62
L62:
	;
	v288 = F_strlen(m, v277)
	mBase = m.M
	if v279 == int32(0) {
		v311 = v277
		v312 = v288
		goto L27
	} else {
		goto L64
	}
L64:
	;
	v291 = int32(1)
	v277 = v277 + v288 + v291
	v279 = v279 - v291
	goto L62
L65:
	;
	v326 = F_strlen(m, v325)
	mBase = m.M
	v328 = v326
	goto L67
L66:
	;
	v328 = int32(0)
	goto L67
L67:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	v334 = m.T0[v333].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), v311, v312, v325, v328, int32(0))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L44
	} else {
		goto L68
	}
L68:
	;
	v337 = base.B2i32(v334 == int32(0))
	if v334 != 0 {
		v500 = v337
		goto L1
	} else {
		goto L69
	}
L69:
	;
	if l5 == int32(0) {
		goto L13
	} else {
		goto L70
	}
L70:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(40))), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+v65)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v65)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 4, 4)))
	v349 = v347 & int32(255)
	if base.B2i32(base.Ui32(int32(6)) <= base.Ui32(v349))&base.B2i32(base.Ui32(int32(1)) < base.Ui32(v349-int32(12))) != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	if v443 != 0 {
		goto L13
	} else {
		goto L98
	}
L72:
	;
	v443 = v436
	goto L71
L73:
	;
	v418 = int32(0)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 4)))
	if v349 != v419&int32(255) {
		v436 = v418
		goto L72
	} else {
		goto L95
	}
L74:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v349-int32(3)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v365 = v346 & int32(1024)
	if v365 != 0 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	goto L77
L77:
	;
	v403 = int32(1)
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 1))))
	if base.Ui32(v404-int32(3)) < base.Ui32(int32(2)) {
		v436 = v403
		goto L72
	} else {
		goto L92
	}
L78:
	;
	if v349 != int32(5) {
		goto L73
	} else {
		goto L90
	}
L79:
	;
	v366 = base.B2i32(v349 == int32(5))
	goto L81
L80:
	;
	v366 = int32(0)
	goto L81
L81:
	;
	if v366 != 0 {
		goto L78
	} else {
		goto L82
	}
L82:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 1))))
	if base.B2i32(base.Ui32(int32(6)) <= base.Ui32(v368))&base.B2i32(base.Ui32(int32(1)) < base.Ui32(v368-int32(12))) != 0 {
		goto L78
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v368-int32(3)) < base.Ui32(int32(2)) {
		goto L78
	} else {
		goto L84
	}
L84:
	;
	if v367&int32(1024) != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v385 = base.B2i32(v368 == int32(5))
	goto L87
L86:
	;
	v385 = int32(0)
	goto L87
L87:
	;
	if v385 != 0 {
		goto L78
	} else {
		goto L88
	}
L88:
	;
	if l6 == int32(0) {
		v443 = int32(1)
		goto L71
	} else {
		goto L89
	}
L89:
	;
	v443 = base.B2i32((v367^v346)&int32(2147418112) == int32(0))
	goto L71
L90:
	;
	if v365 == int32(0) {
		goto L73
	} else {
		goto L91
	}
L91:
	;
	goto L77
L92:
	;
	if v404 != int32(5) {
		goto L73
	} else {
		goto L93
	}
L93:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	if v411&int32(1024) != 0 {
		v436 = v403
		goto L72
	} else {
		goto L94
	}
L94:
	;
	goto L73
L95:
	;
	if v349 != int32(6) {
		v443 = int32(1)
		goto L71
	} else {
		goto L96
	}
L96:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	if (v426^v346)&int32(512) != 0 {
		v436 = v418
		goto L72
	} else {
		goto L97
	}
L97:
	;
	v436 = base.B2i32((v419^v347)&int32(16776960) == int32(0))
	goto L72
L98:
	;
	v444 = int32(0)
	if l8 == v444 {
		v500 = v444
		goto L1
	} else {
		goto L99
	}
L99:
	;
	if l9 == int32(0) {
		v500 = v444
		goto L1
	} else {
		goto L100
	}
L100:
	;
	if l10 == int32(0) {
		v500 = v444
		goto L1
	} else {
		goto L101
	}
L101:
	;
	v463 = v444
	v474 = int32(4)
	goto L14
L102:
	;
	goto L9
}
func F__Z26ha_disable_internal_writesb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v1 = l0
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 15, 1))) = uint8(v1)
	v14 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, int32(0), int32(3292), int32(1), int32(8), v5+int32(15))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		m.G0 = v5 + int32(16)
		return
	}
}
func F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) float64 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v115 float64
	_ = v115
	var v123 float64
	_ = v123
	var v126 float64
	_ = v126
	var v127 float64
	_ = v127
	var v130 float64
	_ = v130
	var v133 float64
	_ = v133
	v14 = m.G0
	v16 = v14 - int32(48)
	m.G0 = v16
	v22 = int32(8)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	m.T0[v26].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v16+int32(12), l0, v16+int32(40), v22, v22, l1, l2, int32(64))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return float64(0)
	} else {
		v35 = int32(8)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
		m.T0[v39].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v16+int32(12), l0, v16+int32(32), v35, v35, l3, l4, int32(64))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return float64(0)
		} else {
			v46 = int32(8)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
			m.T0[v50].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v16+int32(12), l0, v16+int32(24), v46, v46, l5, l6, int32(64))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return float64(0)
			} else {
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 1))))
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 47, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 1))) = uint8(v54)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 47, 1))) = uint8(v53)
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 41, 1))))
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 46, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 41, 1))) = uint8(v58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 46, 1))) = uint8(v57)
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 42, 1))))
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 45, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 42, 1))) = uint8(v62)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 45, 1))) = uint8(v61)
				v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 43, 1))))
				v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 43, 1))) = uint8(v66)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v65)
				v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 39, 1))))
				v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 39, 1))) = uint8(v71)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 1))) = uint8(v70)
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 38, 1))))
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 33, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 38, 1))) = uint8(v75)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 33, 1))) = uint8(v74)
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 37, 1))))
				v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 34, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 37, 1))) = uint8(v79)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 34, 1))) = uint8(v78)
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 1))))
				v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 35, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 1))) = uint8(v83)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 35, 1))) = uint8(v82)
				v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 31, 1))))
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 31, 1))) = uint8(v88)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 1))) = uint8(v87)
				v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 30, 1))))
				v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 25, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 30, 1))) = uint8(v92)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 25, 1))) = uint8(v91)
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 29, 1))))
				v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 29, 1))) = uint8(v96)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))) = uint8(v95)
				v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
				v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 27, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v100)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 27, 1))) = uint8(v99)
				v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
				m.G0 = v16 + int32(48)
				if base.Ui64(v86) < base.Ui64(v69) {
					v115 = base.F64_convert_i64_u(v69 - v86)
					if base.Ui64(v86) < base.Ui64(v103) {
						v123 = base.F64_convert_i64_u(v103 - v86)
					} else {
						v123 = base.F64_neg(base.F64_convert_i64_u(v86 - v103))
					}
					if base.F64_le(v123, float64(0)) != 0 {
						v133 = float64(1)
					} else {
						v126 = base.F64_div(v115, v123)
						v127 = float64(1)
						if base.F64_lt(v126, v127) != 0 {
							v130 = v126
						} else {
							v130 = v127
						}
						v133 = v130
					}
				} else {
					if v86 != v69 {
						v133 = float64(0)
					} else {
						v115 = base.F64_neg(base.F64_convert_i64_u(v86 - v69))
						if base.Ui64(v86) < base.Ui64(v103) {
							v123 = base.F64_convert_i64_u(v103 - v86)
						} else {
							v123 = base.F64_neg(base.F64_convert_i64_u(v86 - v103))
						}
						if base.F64_le(v123, float64(0)) != 0 {
							v133 = float64(1)
						} else {
							v126 = base.F64_div(v115, v123)
							v127 = float64(1)
							if base.F64_lt(v126, v127) != 0 {
								v130 = v126
							} else {
								v130 = v127
							}
							v133 = v130
						}
					}
				}
				return v133
			}
		}
	}
}
func F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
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
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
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
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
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
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	v5 = l4
	v6 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(32)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v23 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16780264)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 428, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v23 + int32(32)
	return v369
L2:
	;
	return int32(0)
L3:
	;
	if v38 == int32(0) {
		v369 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v44 == int32(5) {
		v68 = v6
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 424, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32, int32) int32)(m, v69, l0, v23+int32(20))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L2
	} else {
		goto L10
	}
L6:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
	if v48 == int32(3) {
		v68 = v6
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v51 == v52 {
		v68 = v6
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v64
	goto L9
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v68 = v66
	goto L5
L10:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 556, 4)))
	if v77 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v352
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v354
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v356
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v358
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v360
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v362
	goto L69
L12:
	;
	if v68 != 0 {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v81 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v81)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	if v84 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v369 = int32(1)
	goto L1
L16:
	;
	v92 = v84
	v101 = v83
	goto L19
L17:
	;
	goto L18
L18:
	;
	if v68 != 0 {
		goto L11
	} else {
		goto L68
	}
L19:
	;
	if v5&int32(4) != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L18
L21:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v121 != 0 {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	v119 = int32(1)
	v120 = int32(7)
	goto L21
L23:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4)))
	if int32(2) < v109 {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v5&int32(2) != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L25
L27:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	if int32(2) < v112 {
		goto L22
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v119 = int32(0)
	v120 = int32(3)
	goto L21
L30:
	;
	goto L29
L31:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 4, 4)))
	if v308 != 0 {
		v92 = v308
		v101 = v307
		goto L19
	} else {
		goto L67
	}
L32:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v129 = v121
	goto L35
L33:
	;
	goto L34
L34:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v236 = F_alloc_root(m, v234, int32(1304))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L2
	} else {
		goto L59
	}
L35:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 556, 4)))
	if v144 < v120 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v213 != 0 {
		v129 = v213
		goto L35
	} else {
		goto L58
	}
L38:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 652, 4)))
	if v146 != int32(2) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 20, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	if v154 == int32(0) {
		v177 = v153
		v178 = v154
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v178-v177 != 0 {
		goto L37
	} else {
		goto L48
	}
L41:
	;
	goto L40
L42:
	;
	if v153 != v154 {
		v177 = v153
		v178 = v154
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v158 = int32(1)
	v162 = v149 + v158
	v163 = v150 + v158
	goto L44
L44:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	if v167 == int32(0) {
		v177 = v166
		v178 = v167
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v177 = v166
	v178 = v167
	goto L41
L46:
	;
	v170 = int32(1)
	if v166 == v167 {
		v162 = v162 + v170
		v163 = v163 + v170
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 28, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v185 == int32(0) {
		v208 = v184
		v209 = v185
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v209-v208 == int32(0) {
		goto L31
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	if v184 != v185 {
		v208 = v184
		v209 = v185
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v189 = int32(1)
	v193 = v180 + v189
	v194 = v181 + v189
	goto L53
L53:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	if v198 == int32(0) {
		v208 = v197
		v209 = v198
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v208 = v197
	v209 = v198
	goto L50
L55:
	;
	v201 = int32(1)
	if v197 == v198 {
		v193 = v193 + v201
		v194 = v194 + v201
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	goto L37
L58:
	;
	goto L36
L59:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1288, 1))))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	base.MemoryFill(m, v236, int32(0), int32(1304))
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 20, 8))) = v245
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 28, 8))) = v247
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 578, 1))) = uint8(v119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 556, 4))) = v120
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 44, 8))) = v249
	if v119 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v260 = int32(4)
	goto L62
L61:
	;
	v260 = int32(3)
	goto L62
L62:
	;
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v236+int32(756), int32(2), base.I32_wrap_i64(v245), base.I32_wrap_i64(v247), v260, int32(1), int32(8595233), int32(2687))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	v266 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 652, 4))) = v266
	v268 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 613, 1))) = uint8(v268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 616, 4))) = v266
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 732, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 268, 4))) = v239
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 556, 4)))
	if v274 <= int32(6) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 656, 4))) = int32(2)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v236
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 4))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v236 + int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 1288, 1))) = uint8(v238)
	goto L31
L67:
	;
	goto L20
L68:
	;
	v369 = int32(0)
	goto L1
L69:
	;
	v369 = base.B2i32(v77 == int32(5))
	goto L1
}
func F__Z26verify_data_with_partitionP5TABLES0_j(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v172 int64
	_ = v172
	var v177 int64
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4060, 1))))
	if v20&int32(128) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return v274
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 344, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v24
	F__Z17sql_print_warningPKcz(m, int32(8672879), v16)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 660, 4)))
	v37 = v35 + int32(112)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v49 = int32(63)
	v51 = int32(6)
	v52 = int32(base.Ui32(v48+v49) >> (uint(v51) % 32))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v57 = int32(base.Ui32(v53+v49) >> (uint(v51) % 32))
	if base.Ui32(v52) < base.Ui32(v57) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	v274 = int32(0)
	goto L1
L7:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 272, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v185, v182, v181)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L5
	} else {
		goto L38
	}
L8:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8)))
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8)))
	if base.Ui32(v48) < base.Ui32(v53) {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	v59 = v52
	goto L11
L10:
	;
	v59 = v57
	goto L11
L11:
	;
	if base.Ui32(v59) < base.Ui32(int32(2)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v155 = v47
	v156 = v46
	goto L8
L13:
	;
	goto L14
L14:
	;
	v63 = v46 ^ int32(-1)
	v66 = v46 + v59<<(uint(int32(3))%32)
	v67 = int32(8)
	v68 = v66 - v67
	v70 = v46 + v67
	if base.Ui32(v70) < base.Ui32(v68) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v136 = v126
	v137 = v127
	goto L29
L16:
	;
	v126 = v47
	v127 = v46
	goto L15
L17:
	;
	v72 = v68
	goto L19
L18:
	;
	v72 = v70
	goto L19
L19:
	;
	v73 = v63 + v72
	if base.Ui32(v73) < base.Ui32(int32(152)) {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v77 = v66 - int32(8)
	if base.Ui32(v70) < base.Ui32(v77) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v79 = v77
	goto L23
L22:
	;
	v79 = v70
	goto L23
L23:
	;
	v84 = (v79+v63)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v46) < base.Ui32(v47+v84))&base.B2i32(base.Ui32(v47) < base.Ui32(v84+v46)) != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v90 = int32(3)
	v93 = int32(base.Ui32(v73)>>(uint(v90)%32)) + int32(1)
	v95 = v93 & int32(1073741822)
	v97 = v95 << (uint(v90) % 32)
	v98 = v47 + v97
	v99 = v97 + v46
	v102 = v46
	v103 = v47
	v104 = v95
	goto L25
L25:
	;
	v110 = int32(0)
	base.Simd_p_fx108(m, v102, v103)
	v117 = int32(16)
	v122 = v104 - int32(2)
	if v122 != 0 {
		v102 = v102 + v117
		v103 = v103 + v117
		v104 = v122
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v95 == v93 {
		v155 = v98
		v156 = v99
		goto L8
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v126 = v98
	v127 = v99
	goto L15
L29:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8)))
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = v146 | v147
	v150 = int32(8)
	v151 = v136 + v150
	v153 = v137 + v150
	if base.Ui32(v153) < base.Ui32(v68) {
		v136 = v151
		v137 = v153
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v155 = v151
	v156 = v153
	goto L8
L31:
	;
	goto L30
L32:
	;
	v169 = v48
	goto L34
L33:
	;
	v169 = v53
	goto L34
L34:
	;
	v172 = int64(-1)
	if v169&int32(63) != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v177 = int64(-1)<<(uint(base.I64_extend_i32_u(v169))%64) ^ v172
	goto L37
L36:
	;
	v177 = v172
	goto L37
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8))) = v165 | v166&v177
	goto L7
L38:
	;
	v188 = int32(1)
	v190 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v33, v188)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L5
	} else {
		goto L39
	}
L39:
	;
	if v190 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	goto L45
L41:
	;
	v255 = v188
	goto L42
L42:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 272, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v266, v181, v267)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L5
	} else {
		goto L61
	}
L43:
	;
	v244 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 352, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 404, 4))) = v244
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 644, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L5
	} else {
		goto L60
	}
L44:
	;
	v243 = int32(0)
	goto L43
L45:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v208 = F__ZN7handler11ha_rnd_nextEPh(m, v33, v207)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L5
	} else {
		goto L47
	}
L46:
	;
	v235 = int32(0)
	F_my_error(m, int32(1737), v235, v235)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L5
	} else {
		goto L59
	}
L47:
	;
	if v208 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	if v208 == int32(137) {
		goto L44
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	v223 = m.T0[v222].(func(*base.Module, int32, int32, int32) int32)(m, v35, v16+int32(28), v16+int32(16))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L5
	} else {
		goto L53
	}
L51:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 40, 4)))
	m.T0[v214].(func(*base.Module, int32, int32, int32))(m, v33, v208, int32(0))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L5
	} else {
		goto L52
	}
L52:
	;
	v243 = int32(1)
	goto L43
L53:
	;
	if v223 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 40, 4)))
	m.T0[v228].(func(*base.Module, int32, int32, int32))(m, v225, v223, int32(0))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L5
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v232 == l2 {
		goto L45
	} else {
		goto L58
	}
L57:
	;
	v243 = int32(1)
	goto L43
L58:
	;
	goto L46
L59:
	;
	v243 = int32(1)
	goto L43
L60:
	;
	v255 = v243
	goto L42
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v181
	v274 = v255
	goto L1
}
