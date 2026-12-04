package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ParseKeyUsageStr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v620 int32
	_ = v620
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v647 int32
	_ = v647
	var v654 int32
	_ = v654
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == v4 {
		v668 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v668
L2:
	;
	if l1 == int32(0) {
		v668 = v11
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = F_strlen(m, l0)
	mBase = m.M
	v18 = v16 + int32(1)
	v19 = F_wolfSSL_Malloc(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v19 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v668 = int32(-125)
	goto L1
L7:
	;
	goto L8
L8:
	;
	if v18 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	base.MemoryCopy(m, v19, l0, v18)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v27 = int32(8864757)
	v29 = v9 + int32(12)
	v30 = int32(0)
	if v19 != 0 {
		v40 = v19
		goto L14
	} else {
		goto L15
	}
L12:
	;
	F_wolfSSL_Free(m, v19)
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L4
	} else {
		goto L229
	}
L13:
	;
	if v140 == int32(0) {
		goto L12
	} else {
		goto L46
	}
L14:
	;
	if v40 == int32(0) {
		v140 = v30
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if v29 == int32(0) {
		v40 = v19
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v40 = v39
	goto L14
L17:
	;
	goto L13
L18:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v43 == int32(0) {
		v140 = v30
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8864757, 0, 1))))
	if v46 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v93 = int32(0)
	v99 = v88
	goto L33
L21:
	;
	v86 = v40
	v88 = v43
	goto L20
L22:
	;
	goto L23
L23:
	;
	v57 = v43
	v58 = v30
	goto L24
L24:
	;
	v64 = v46
	v66 = int32(8864758)
	goto L27
L25:
	;
	v140 = v30
	goto L17
L26:
	;
	v79 = v58 + int32(1)
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v79)), 0, 1))))
	if v81 != 0 {
		v57 = v81
		v58 = v79
		goto L24
	} else {
		goto L31
	}
L27:
	;
	if v64&int32(255) == v57 {
		goto L26
	} else {
		goto L29
	}
L28:
	;
	v86 = v40 + v58
	v88 = v57
	goto L20
L29:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v74 != 0 {
		v64 = v74
		v66 = v66 + int32(1)
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	goto L25
L32:
	;
	if v29 == int32(0) {
		v140 = v86
		goto L17
	} else {
		goto L45
	}
L33:
	;
	v106 = v27
	goto L35
L34:
	;
	v125 = v93 + v86
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
	v131 = v125 + int32(1)
	goto L32
L35:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	if v113 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v113 != v99 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	if v113 != v99 {
		v106 = v106 + int32(1)
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	goto L39
L41:
	;
	v120 = v93 + int32(1)
	v121 = v86 + v120
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v122 == int32(0) {
		v131 = v121
		goto L32
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L34
L44:
	;
	v93 = v120
	v99 = v122
	goto L33
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v131
	v140 = v86
	goto L17
L46:
	;
	v148 = v140
	v153 = v4
	goto L47
L47:
	;
	v154 = int32(8627482)
	v155 = int32(0)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v158 == v155 {
		v181 = v154
		v183 = v155
		goto L51
	} else {
		goto L52
	}
L48:
	;
	F_wolfSSL_Free(m, v19)
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L4
	} else {
		goto L228
	}
L49:
	;
	v532 = v531 | v153
	v533 = int32(0)
	v534 = int32(8864757)
	v536 = v9 + int32(12)
	goto L196
L50:
	;
	if v185-v187 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L51:
	;
	v185 = F_tolower(m, v183)
	mBase = m.M
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v187 = F_tolower(m, v186)
	mBase = m.M
	goto L50
L52:
	;
	v163 = v148 + int32(1)
	v164 = v154
	v165 = v158
	goto L53
L53:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if v168 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v181 = v176
	v183 = v155
	goto L51
L55:
	;
	v181 = v164
	v183 = v165
	goto L51
L56:
	;
	goto L57
L57:
	;
	if v165 == v168 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v175 = int32(1)
	v176 = v164 + v175
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v177 != 0 {
		v163 = v163 + v175
		v164 = v176
		v165 = v177
		goto L53
	} else {
		goto L61
	}
L59:
	;
	v172 = F_tolower(m, v165)
	mBase = m.M
	v173 = F_tolower(m, v168)
	mBase = m.M
	if v172 == v173 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v181 = v164
	v183 = v165
	goto L51
L61:
	;
	goto L54
L62:
	;
	v531 = int32(128)
	goto L49
L63:
	;
	goto L64
L64:
	;
	v192 = int32(64)
	v193 = int32(8557050)
	v194 = int32(0)
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v197 == v194 {
		v220 = v193
		v222 = v194
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v224-v226 == int32(0) {
		v531 = v192
		goto L49
	} else {
		goto L77
	}
L66:
	;
	v224 = F_tolower(m, v222)
	mBase = m.M
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	v226 = F_tolower(m, v225)
	mBase = m.M
	goto L65
L67:
	;
	v202 = v148 + int32(1)
	v203 = v193
	v204 = v197
	goto L68
L68:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	if v207 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v220 = v215
	v222 = v194
	goto L66
L70:
	;
	v220 = v203
	v222 = v204
	goto L66
L71:
	;
	goto L72
L72:
	;
	if v204 == v207 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v214 = int32(1)
	v215 = v203 + v214
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if v216 != 0 {
		v202 = v202 + v214
		v203 = v215
		v204 = v216
		goto L68
	} else {
		goto L76
	}
L74:
	;
	v211 = F_tolower(m, v204)
	mBase = m.M
	v212 = F_tolower(m, v207)
	mBase = m.M
	if v211 == v212 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v220 = v203
	v222 = v204
	goto L66
L76:
	;
	goto L69
L77:
	;
	v230 = int32(8447009)
	v231 = int32(0)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v234 == v231 {
		v257 = v230
		v259 = v231
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v261-v263 == int32(0) {
		v531 = v192
		goto L49
	} else {
		goto L90
	}
L79:
	;
	v261 = F_tolower(m, v259)
	mBase = m.M
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
	v263 = F_tolower(m, v262)
	mBase = m.M
	goto L78
L80:
	;
	v239 = v148 + int32(1)
	v240 = v230
	v241 = v234
	goto L81
L81:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if v244 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v257 = v252
	v259 = v231
	goto L79
L83:
	;
	v257 = v240
	v259 = v241
	goto L79
L84:
	;
	goto L85
L85:
	;
	if v241 == v244 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v251 = int32(1)
	v252 = v240 + v251
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	if v253 != 0 {
		v239 = v239 + v251
		v240 = v252
		v241 = v253
		goto L81
	} else {
		goto L89
	}
L87:
	;
	v248 = F_tolower(m, v241)
	mBase = m.M
	v249 = F_tolower(m, v244)
	mBase = m.M
	if v248 == v249 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v257 = v240
	v259 = v241
	goto L79
L89:
	;
	goto L82
L90:
	;
	v267 = int32(8447027)
	v268 = int32(0)
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v271 == v268 {
		v294 = v267
		v296 = v268
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v298-v300 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L92:
	;
	v298 = F_tolower(m, v296)
	mBase = m.M
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))))
	v300 = F_tolower(m, v299)
	mBase = m.M
	goto L91
L93:
	;
	v276 = v148 + int32(1)
	v277 = v267
	v278 = v271
	goto L94
L94:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	if v281 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v294 = v289
	v296 = v268
	goto L92
L96:
	;
	v294 = v277
	v296 = v278
	goto L92
L97:
	;
	goto L98
L98:
	;
	if v278 == v281 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v288 = int32(1)
	v289 = v277 + v288
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	if v290 != 0 {
		v276 = v276 + v288
		v277 = v289
		v278 = v290
		goto L94
	} else {
		goto L102
	}
L100:
	;
	v285 = F_tolower(m, v278)
	mBase = m.M
	v286 = F_tolower(m, v281)
	mBase = m.M
	if v285 == v286 {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v294 = v277
	v296 = v278
	goto L92
L102:
	;
	goto L95
L103:
	;
	v531 = int32(32)
	goto L49
L104:
	;
	goto L105
L105:
	;
	v305 = int32(8447043)
	v306 = int32(0)
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v309 == v306 {
		v332 = v305
		v334 = v306
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v336-v338 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L107:
	;
	v336 = F_tolower(m, v334)
	mBase = m.M
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v338 = F_tolower(m, v337)
	mBase = m.M
	goto L106
L108:
	;
	v314 = v148 + int32(1)
	v315 = v305
	v316 = v309
	goto L109
L109:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
	if v319 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v332 = v327
	v334 = v306
	goto L107
L111:
	;
	v332 = v315
	v334 = v316
	goto L107
L112:
	;
	goto L113
L113:
	;
	if v316 == v319 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v326 = int32(1)
	v327 = v315 + v326
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	if v328 != 0 {
		v314 = v314 + v326
		v315 = v327
		v316 = v328
		goto L109
	} else {
		goto L117
	}
L115:
	;
	v323 = F_tolower(m, v316)
	mBase = m.M
	v324 = F_tolower(m, v319)
	mBase = m.M
	if v323 == v324 {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v332 = v315
	v334 = v316
	goto L107
L117:
	;
	goto L110
L118:
	;
	v531 = int32(16)
	goto L49
L119:
	;
	goto L120
L120:
	;
	v343 = int32(8448614)
	v344 = int32(0)
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v347 == v344 {
		v370 = v343
		v372 = v344
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v374-v376 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L122:
	;
	v374 = F_tolower(m, v372)
	mBase = m.M
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))))
	v376 = F_tolower(m, v375)
	mBase = m.M
	goto L121
L123:
	;
	v352 = v148 + int32(1)
	v353 = v343
	v354 = v347
	goto L124
L124:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
	if v357 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v370 = v365
	v372 = v344
	goto L122
L126:
	;
	v370 = v353
	v372 = v354
	goto L122
L127:
	;
	goto L128
L128:
	;
	if v354 == v357 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v364 = int32(1)
	v365 = v353 + v364
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	if v366 != 0 {
		v352 = v352 + v364
		v353 = v365
		v354 = v366
		goto L124
	} else {
		goto L132
	}
L130:
	;
	v361 = F_tolower(m, v354)
	mBase = m.M
	v362 = F_tolower(m, v357)
	mBase = m.M
	if v361 == v362 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v370 = v353
	v372 = v354
	goto L122
L132:
	;
	goto L125
L133:
	;
	v531 = int32(8)
	goto L49
L134:
	;
	goto L135
L135:
	;
	v381 = int32(8567127)
	v382 = int32(0)
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v385 == v382 {
		v408 = v381
		v410 = v382
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if v412-v414 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L137:
	;
	v412 = F_tolower(m, v410)
	mBase = m.M
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	v414 = F_tolower(m, v413)
	mBase = m.M
	goto L136
L138:
	;
	v390 = v148 + int32(1)
	v391 = v381
	v392 = v385
	goto L139
L139:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	if v395 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v408 = v403
	v410 = v382
	goto L137
L141:
	;
	v408 = v391
	v410 = v392
	goto L137
L142:
	;
	goto L143
L143:
	;
	if v392 == v395 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v402 = int32(1)
	v403 = v391 + v402
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	if v404 != 0 {
		v390 = v390 + v402
		v391 = v403
		v392 = v404
		goto L139
	} else {
		goto L147
	}
L145:
	;
	v399 = F_tolower(m, v392)
	mBase = m.M
	v400 = F_tolower(m, v395)
	mBase = m.M
	if v399 == v400 {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	v408 = v391
	v410 = v392
	goto L137
L147:
	;
	goto L140
L148:
	;
	v531 = int32(4)
	goto L49
L149:
	;
	goto L150
L150:
	;
	v419 = int32(8567139)
	v420 = int32(0)
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v423 == v420 {
		v446 = v419
		v448 = v420
		goto L152
	} else {
		goto L153
	}
L151:
	;
	if v450-v452 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L152:
	;
	v450 = F_tolower(m, v448)
	mBase = m.M
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 1))))
	v452 = F_tolower(m, v451)
	mBase = m.M
	goto L151
L153:
	;
	v428 = v148 + int32(1)
	v429 = v419
	v430 = v423
	goto L154
L154:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))))
	if v433 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v446 = v441
	v448 = v420
	goto L152
L156:
	;
	v446 = v429
	v448 = v430
	goto L152
L157:
	;
	goto L158
L158:
	;
	if v430 == v433 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v440 = int32(1)
	v441 = v429 + v440
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	if v442 != 0 {
		v428 = v428 + v440
		v429 = v441
		v430 = v442
		goto L154
	} else {
		goto L162
	}
L160:
	;
	v437 = F_tolower(m, v430)
	mBase = m.M
	v438 = F_tolower(m, v433)
	mBase = m.M
	if v437 == v438 {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v446 = v429
	v448 = v430
	goto L152
L162:
	;
	goto L155
L163:
	;
	v531 = int32(2)
	goto L49
L164:
	;
	goto L165
L165:
	;
	v457 = int32(8414438)
	v458 = int32(0)
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v461 == v458 {
		v484 = v457
		v486 = v458
		goto L167
	} else {
		goto L168
	}
L166:
	;
	if v488-v490 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L167:
	;
	v488 = F_tolower(m, v486)
	mBase = m.M
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))))
	v490 = F_tolower(m, v489)
	mBase = m.M
	goto L166
L168:
	;
	v466 = v148 + int32(1)
	v467 = v457
	v468 = v461
	goto L169
L169:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 1))))
	if v471 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v484 = v479
	v486 = v458
	goto L167
L171:
	;
	v484 = v467
	v486 = v468
	goto L167
L172:
	;
	goto L173
L173:
	;
	if v468 == v471 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v478 = int32(1)
	v479 = v467 + v478
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))))
	if v480 != 0 {
		v466 = v466 + v478
		v467 = v479
		v468 = v480
		goto L169
	} else {
		goto L177
	}
L175:
	;
	v475 = F_tolower(m, v468)
	mBase = m.M
	v476 = F_tolower(m, v471)
	mBase = m.M
	if v475 == v476 {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v484 = v467
	v486 = v468
	goto L167
L177:
	;
	goto L170
L178:
	;
	v531 = int32(1)
	goto L49
L179:
	;
	goto L180
L180:
	;
	v495 = int32(8414451)
	v496 = int32(0)
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v499 == v496 {
		v522 = v495
		v524 = v496
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if v526-v528 != 0 {
		goto L12
	} else {
		goto L193
	}
L182:
	;
	v526 = F_tolower(m, v524)
	mBase = m.M
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 1))))
	v528 = F_tolower(m, v527)
	mBase = m.M
	goto L181
L183:
	;
	v504 = v148 + int32(1)
	v505 = v495
	v506 = v499
	goto L184
L184:
	;
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))))
	if v509 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	v522 = v517
	v524 = v496
	goto L182
L186:
	;
	v522 = v505
	v524 = v506
	goto L182
L187:
	;
	goto L188
L188:
	;
	if v506 == v509 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v516 = int32(1)
	v517 = v505 + v516
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 1))))
	if v518 != 0 {
		v504 = v504 + v516
		v505 = v517
		v506 = v518
		goto L184
	} else {
		goto L192
	}
L190:
	;
	v513 = F_tolower(m, v506)
	mBase = m.M
	v514 = F_tolower(m, v509)
	mBase = m.M
	if v513 == v514 {
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v522 = v505
	v524 = v506
	goto L182
L192:
	;
	goto L185
L193:
	;
	v531 = int32(32768)
	goto L49
L194:
	;
	if v647 != 0 {
		v148 = v647
		v153 = v532
		goto L47
	} else {
		goto L227
	}
L195:
	;
	if v547 == int32(0) {
		v647 = v533
		goto L198
	} else {
		goto L199
	}
L196:
	;
	if v536 == int32(0) {
		v547 = v533
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4)))
	v547 = v546
	goto L195
L198:
	;
	goto L194
L199:
	;
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 1))))
	if v550 == int32(0) {
		v647 = v533
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8864757, 0, 1))))
	if v553 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	v600 = int32(0)
	v606 = v595
	goto L214
L202:
	;
	v593 = v547
	v595 = v550
	goto L201
L203:
	;
	goto L204
L204:
	;
	v564 = v550
	v565 = v533
	goto L205
L205:
	;
	v571 = v553
	v573 = int32(8864758)
	goto L208
L206:
	;
	v647 = v533
	goto L198
L207:
	;
	v586 = v565 + int32(1)
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+v586)), 0, 1))))
	if v588 != 0 {
		v564 = v588
		v565 = v586
		goto L205
	} else {
		goto L212
	}
L208:
	;
	if v571&int32(255) == v564 {
		goto L207
	} else {
		goto L210
	}
L209:
	;
	v593 = v547 + v565
	v595 = v564
	goto L201
L210:
	;
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
	if v581 != 0 {
		v571 = v581
		v573 = v573 + int32(1)
		goto L208
	} else {
		goto L211
	}
L211:
	;
	goto L209
L212:
	;
	goto L206
L213:
	;
	if v536 == int32(0) {
		v647 = v593
		goto L198
	} else {
		goto L226
	}
L214:
	;
	v613 = v534
	goto L216
L215:
	;
	v632 = v600 + v593
	v633 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 1))) = uint8(v633)
	v638 = v632 + int32(1)
	goto L213
L216:
	;
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 1))))
	if v620 != 0 {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	if v620 != v606 {
		goto L222
	} else {
		goto L223
	}
L218:
	;
	if v620 != v606 {
		v613 = v613 + int32(1)
		goto L216
	} else {
		goto L221
	}
L219:
	;
	goto L220
L220:
	;
	goto L217
L221:
	;
	goto L220
L222:
	;
	v627 = v600 + int32(1)
	v628 = v593 + v627
	v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 1))))
	if v629 == int32(0) {
		v638 = v628
		goto L213
	} else {
		goto L225
	}
L223:
	;
	goto L224
L224:
	;
	goto L215
L225:
	;
	v600 = v627
	v606 = v629
	goto L214
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4))) = v638
	v647 = v593
	goto L198
L227:
	;
	goto L48
L228:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v532)
	v668 = int32(0)
	goto L1
L229:
	;
	v668 = int32(-226)
	goto L1
}
func F_next_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v6 = l0 + int32(8)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = v7
	goto L6
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v58)), 0, 4))) = v59
	return v60
L2:
	;
	v58 = int32(16)
	v59 = int32(-3)
	v60 = int32(1)
	goto L1
L3:
	;
	v58 = int32(16)
	v59 = int32(-4)
	v60 = int32(1)
	goto L1
L4:
	;
	v58 = int32(32)
	v59 = int32(1)
	v60 = int32(0)
	goto L1
L5:
	;
	v58 = int32(16)
	v59 = int32(-1)
	v60 = int32(1)
	goto L1
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, v12, v6, v9, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	switch v36 {
	case 0:
		goto L2
	default:
		goto L3
	case 7:
		goto L4
	case 14:
		goto L5
	}
L8:
	;
	return int32(0)
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v15
	if v15 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v22) < base.Ui32(v23) {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v25) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L2
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v28 + v15
	goto L3
L15:
	;
	goto L16
L16:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = v31 + v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32))), 15991632, 4)))
	if v36 == int32(16) {
		v9 = v32
		goto L6
	} else {
		goto L17
	}
L17:
	;
	goto L7
}
func F_sort_insert_key_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	v17 = m.G0
	v19 = v17 - int32(48)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	if v23 == l1 {
		v28 = int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 300, 4)))
		v28 = v27
	}
	v30 = l1 + int32(8)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4)))
	if v34 == int32(0) {
		v37 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = v37
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
		if v40 == l1 {
			F_mi_check_print_error(m, v33, int32(8479027), int32(0))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v219 = v37
				m.G0 = v19 + int32(48)
				return v219
			}
		} else {
			v48 = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31 + v48
			v62 = v28 + v48
			v63 = int32(0)
			if v28 != 0 {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				F__mi_kpointer(m, v22, v65, l3)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return int32(0)
				} else {
					v69 = int32(32768)
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
					v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v32, v28, int32(0), v63, v63, l2, v19)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
						m.T0[v76].(func(*base.Module, int32, int32, int32))(m, v32, v74+v28, v19)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							v79 = v72 + v62
							v82 = int32(base.Ui32(v79+v69) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v82)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v79)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v72 + v85
							v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
							if base.Ui32(v79) <= base.Ui32(v88) {
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
								if v94&int32(40) == int32(0) {
									v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 2))))
									v172 = v99
								} else {
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
									if v101 == int32(0) {
										v158 = v100
										v159 = l2
									} else {
										v107 = v100
										v108 = l2
										for {
											v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(14))), 0, 2))))
											if v113&int32(16) == int32(0) {
												v123 = v108
												if v113&int32(41) != 0 {
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
													if v127 != int32(255) {
														v137 = v127
														v138 = int32(1)
													} else {
														v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
														v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
														v137 = v131 | v132<<(uint(int32(8))%32)
														v138 = int32(3)
													}
													v149 = v123 + v138 + v137
												} else {
													v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
													v149 = v123 + v143
												}
											} else {
												v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
												v120 = v108 + int32(1)
												if v118 == int32(0) {
													v149 = v120
												} else {
													v123 = v120
													if v113&int32(41) != 0 {
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
														if v127 != int32(255) {
															v137 = v127
															v138 = int32(1)
														} else {
															v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
															v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
															v137 = v131 | v132<<(uint(int32(8))%32)
															v138 = int32(3)
														}
														v149 = v123 + v138 + v137
													} else {
														v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
														v149 = v123 + v143
													}
												}
											}
											v151 = v107 + int32(24)
											v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(44))), 0, 1))))
											if v154 != 0 {
												v107 = v151
												v108 = v149
												continue
											} else {
												break
											}
											break
										}
										v158 = v151
										v159 = v149
									}
									v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
									v172 = v162 + (v159 - l2)
								}
								if v172 != 0 {
									base.MemoryCopy(m, v30, l2, v172)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4))) = v62
								v219 = int32(0)
								m.G0 = v19 + int32(48)
								return v219
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v177)
								v181 = int32(base.Ui32(v177+v69) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v181)
								v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
								v185 = v183 - v184
								if v185 != 0 {
									base.MemoryFill(m, v184+v31, int32(0), v185)
								} else {
								}
								v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
								v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 32, 8)))
								v191 = int32(1)
								v192 = F__mi_new(m, v22, v32)
								mBase = m.M
								v193 = m.ExcPending
								if v193 != 0 {
									return int32(0)
								} else {
									if v192 == int64(-1) {
										v219 = v191
										m.G0 = v19 + int32(48)
										return v219
									} else {
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
										v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 32, 8)))
										if v197 == v190 {
											v199 = F__mi_write_keypage(m, v22, v32, v192, v31)
											mBase = m.M
											v200 = m.ExcPending
											if v200 != 0 {
												return int32(0)
											} else {
												if v199 == int32(0) {
													v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
													mBase = m.M
													v212 = m.ExcPending
													if v212 != 0 {
														return int32(0)
													} else {
														if v211 != 0 {
															v219 = v191
															m.G0 = v19 + int32(48)
															return v219
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
															v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
															mBase = m.M
															v216 = m.ExcPending
															if v216 != 0 {
																return int32(0)
															} else {
																v219 = v215
																m.G0 = v19 + int32(48)
																return v219
															}
														}
													}
												} else {
													v219 = v191
													m.G0 = v19 + int32(48)
													return v219
												}
											}
										} else {
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 592, 4)))
											v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 100852, 4)))
											v207 = F_my_pwrite(m, v204, v31, v205, v192, v206)
											mBase = m.M
											v208 = m.ExcPending
											if v208 != 0 {
												return int32(0)
											} else {
												if v207 != 0 {
													v219 = v191
													m.G0 = v19 + int32(48)
													return v219
												} else {
													v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
													mBase = m.M
													v212 = m.ExcPending
													if v212 != 0 {
														return int32(0)
													} else {
														if v211 != 0 {
															v219 = v191
															m.G0 = v19 + int32(48)
															return v219
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
															v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
															mBase = m.M
															v216 = m.ExcPending
															if v216 != 0 {
																return int32(0)
															} else {
																v219 = v215
																m.G0 = v19 + int32(48)
																return v219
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
				}
			} else {
				v69 = int32(0)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
				v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v32, v28, int32(0), v63, v63, l2, v19)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
					m.T0[v76].(func(*base.Module, int32, int32, int32))(m, v32, v74+v28, v19)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return int32(0)
					} else {
						v79 = v72 + v62
						v82 = int32(base.Ui32(v79+v69) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v82)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v79)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v72 + v85
						v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
						if base.Ui32(v79) <= base.Ui32(v88) {
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
							if v94&int32(40) == int32(0) {
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 2))))
								v172 = v99
							} else {
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
								if v101 == int32(0) {
									v158 = v100
									v159 = l2
								} else {
									v107 = v100
									v108 = l2
									for {
										v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(14))), 0, 2))))
										if v113&int32(16) == int32(0) {
											v123 = v108
											if v113&int32(41) != 0 {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
												if v127 != int32(255) {
													v137 = v127
													v138 = int32(1)
												} else {
													v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
													v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
													v137 = v131 | v132<<(uint(int32(8))%32)
													v138 = int32(3)
												}
												v149 = v123 + v138 + v137
											} else {
												v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
												v149 = v123 + v143
											}
										} else {
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
											v120 = v108 + int32(1)
											if v118 == int32(0) {
												v149 = v120
											} else {
												v123 = v120
												if v113&int32(41) != 0 {
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
													if v127 != int32(255) {
														v137 = v127
														v138 = int32(1)
													} else {
														v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
														v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
														v137 = v131 | v132<<(uint(int32(8))%32)
														v138 = int32(3)
													}
													v149 = v123 + v138 + v137
												} else {
													v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
													v149 = v123 + v143
												}
											}
										}
										v151 = v107 + int32(24)
										v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(44))), 0, 1))))
										if v154 != 0 {
											v107 = v151
											v108 = v149
											continue
										} else {
											break
										}
										break
									}
									v158 = v151
									v159 = v149
								}
								v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
								v172 = v162 + (v159 - l2)
							}
							if v172 != 0 {
								base.MemoryCopy(m, v30, l2, v172)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4))) = v62
							v219 = int32(0)
							m.G0 = v19 + int32(48)
							return v219
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v177)
							v181 = int32(base.Ui32(v177+v69) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v181)
							v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
							v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
							v185 = v183 - v184
							if v185 != 0 {
								base.MemoryFill(m, v184+v31, int32(0), v185)
							} else {
							}
							v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
							v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 32, 8)))
							v191 = int32(1)
							v192 = F__mi_new(m, v22, v32)
							mBase = m.M
							v193 = m.ExcPending
							if v193 != 0 {
								return int32(0)
							} else {
								if v192 == int64(-1) {
									v219 = v191
									m.G0 = v19 + int32(48)
									return v219
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
									v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 32, 8)))
									if v197 == v190 {
										v199 = F__mi_write_keypage(m, v22, v32, v192, v31)
										mBase = m.M
										v200 = m.ExcPending
										if v200 != 0 {
											return int32(0)
										} else {
											if v199 == int32(0) {
												v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
												mBase = m.M
												v212 = m.ExcPending
												if v212 != 0 {
													return int32(0)
												} else {
													if v211 != 0 {
														v219 = v191
														m.G0 = v19 + int32(48)
														return v219
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
														v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
														mBase = m.M
														v216 = m.ExcPending
														if v216 != 0 {
															return int32(0)
														} else {
															v219 = v215
															m.G0 = v19 + int32(48)
															return v219
														}
													}
												}
											} else {
												v219 = v191
												m.G0 = v19 + int32(48)
												return v219
											}
										}
									} else {
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 592, 4)))
										v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
										v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 100852, 4)))
										v207 = F_my_pwrite(m, v204, v31, v205, v192, v206)
										mBase = m.M
										v208 = m.ExcPending
										if v208 != 0 {
											return int32(0)
										} else {
											if v207 != 0 {
												v219 = v191
												m.G0 = v19 + int32(48)
												return v219
											} else {
												v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
												mBase = m.M
												v212 = m.ExcPending
												if v212 != 0 {
													return int32(0)
												} else {
													if v211 != 0 {
														v219 = v191
														m.G0 = v19 + int32(48)
														return v219
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
														v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
														mBase = m.M
														v216 = m.ExcPending
														if v216 != 0 {
															return int32(0)
														} else {
															v219 = v215
															m.G0 = v19 + int32(48)
															return v219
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
			}
		}
	} else {
		v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))))
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
		v62 = v54 | v55<<(uint(int32(8))%32)&int32(32512)
		v63 = v30
		if v28 != 0 {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			F__mi_kpointer(m, v22, v65, l3)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return int32(0)
			} else {
				v69 = int32(32768)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
				v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v32, v28, int32(0), v63, v63, l2, v19)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
					m.T0[v76].(func(*base.Module, int32, int32, int32))(m, v32, v74+v28, v19)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return int32(0)
					} else {
						v79 = v72 + v62
						v82 = int32(base.Ui32(v79+v69) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v82)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v79)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v72 + v85
						v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
						if base.Ui32(v79) <= base.Ui32(v88) {
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
							if v94&int32(40) == int32(0) {
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 2))))
								v172 = v99
							} else {
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
								if v101 == int32(0) {
									v158 = v100
									v159 = l2
								} else {
									v107 = v100
									v108 = l2
									for {
										v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(14))), 0, 2))))
										if v113&int32(16) == int32(0) {
											v123 = v108
											if v113&int32(41) != 0 {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
												if v127 != int32(255) {
													v137 = v127
													v138 = int32(1)
												} else {
													v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
													v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
													v137 = v131 | v132<<(uint(int32(8))%32)
													v138 = int32(3)
												}
												v149 = v123 + v138 + v137
											} else {
												v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
												v149 = v123 + v143
											}
										} else {
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
											v120 = v108 + int32(1)
											if v118 == int32(0) {
												v149 = v120
											} else {
												v123 = v120
												if v113&int32(41) != 0 {
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
													if v127 != int32(255) {
														v137 = v127
														v138 = int32(1)
													} else {
														v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
														v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
														v137 = v131 | v132<<(uint(int32(8))%32)
														v138 = int32(3)
													}
													v149 = v123 + v138 + v137
												} else {
													v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
													v149 = v123 + v143
												}
											}
										}
										v151 = v107 + int32(24)
										v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(44))), 0, 1))))
										if v154 != 0 {
											v107 = v151
											v108 = v149
											continue
										} else {
											break
										}
										break
									}
									v158 = v151
									v159 = v149
								}
								v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
								v172 = v162 + (v159 - l2)
							}
							if v172 != 0 {
								base.MemoryCopy(m, v30, l2, v172)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4))) = v62
							v219 = int32(0)
							m.G0 = v19 + int32(48)
							return v219
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v177)
							v181 = int32(base.Ui32(v177+v69) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v181)
							v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
							v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
							v185 = v183 - v184
							if v185 != 0 {
								base.MemoryFill(m, v184+v31, int32(0), v185)
							} else {
							}
							v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
							v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 32, 8)))
							v191 = int32(1)
							v192 = F__mi_new(m, v22, v32)
							mBase = m.M
							v193 = m.ExcPending
							if v193 != 0 {
								return int32(0)
							} else {
								if v192 == int64(-1) {
									v219 = v191
									m.G0 = v19 + int32(48)
									return v219
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
									v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 32, 8)))
									if v197 == v190 {
										v199 = F__mi_write_keypage(m, v22, v32, v192, v31)
										mBase = m.M
										v200 = m.ExcPending
										if v200 != 0 {
											return int32(0)
										} else {
											if v199 == int32(0) {
												v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
												mBase = m.M
												v212 = m.ExcPending
												if v212 != 0 {
													return int32(0)
												} else {
													if v211 != 0 {
														v219 = v191
														m.G0 = v19 + int32(48)
														return v219
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
														v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
														mBase = m.M
														v216 = m.ExcPending
														if v216 != 0 {
															return int32(0)
														} else {
															v219 = v215
															m.G0 = v19 + int32(48)
															return v219
														}
													}
												}
											} else {
												v219 = v191
												m.G0 = v19 + int32(48)
												return v219
											}
										}
									} else {
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 592, 4)))
										v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
										v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 100852, 4)))
										v207 = F_my_pwrite(m, v204, v31, v205, v192, v206)
										mBase = m.M
										v208 = m.ExcPending
										if v208 != 0 {
											return int32(0)
										} else {
											if v207 != 0 {
												v219 = v191
												m.G0 = v19 + int32(48)
												return v219
											} else {
												v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
												mBase = m.M
												v212 = m.ExcPending
												if v212 != 0 {
													return int32(0)
												} else {
													if v211 != 0 {
														v219 = v191
														m.G0 = v19 + int32(48)
														return v219
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
														v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
														mBase = m.M
														v216 = m.ExcPending
														if v216 != 0 {
															return int32(0)
														} else {
															v219 = v215
															m.G0 = v19 + int32(48)
															return v219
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
			}
		} else {
			v69 = int32(0)
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
			v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v32, v28, int32(0), v63, v63, l2, v19)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
				m.T0[v76].(func(*base.Module, int32, int32, int32))(m, v32, v74+v28, v19)
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					return int32(0)
				} else {
					v79 = v72 + v62
					v82 = int32(base.Ui32(v79+v69) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v82)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v79)
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v72 + v85
					v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
					if base.Ui32(v79) <= base.Ui32(v88) {
						v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 6, 1))))
						if v94&int32(40) == int32(0) {
							v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 2))))
							v172 = v99
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
							if v101 == int32(0) {
								v158 = v100
								v159 = l2
							} else {
								v107 = v100
								v108 = l2
								for {
									v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(14))), 0, 2))))
									if v113&int32(16) == int32(0) {
										v123 = v108
										if v113&int32(41) != 0 {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
											if v127 != int32(255) {
												v137 = v127
												v138 = int32(1)
											} else {
												v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
												v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
												v137 = v131 | v132<<(uint(int32(8))%32)
												v138 = int32(3)
											}
											v149 = v123 + v138 + v137
										} else {
											v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
											v149 = v123 + v143
										}
									} else {
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
										v120 = v108 + int32(1)
										if v118 == int32(0) {
											v149 = v120
										} else {
											v123 = v120
											if v113&int32(41) != 0 {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
												if v127 != int32(255) {
													v137 = v127
													v138 = int32(1)
												} else {
													v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 2, 1))))
													v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
													v137 = v131 | v132<<(uint(int32(8))%32)
													v138 = int32(3)
												}
												v149 = v123 + v138 + v137
											} else {
												v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(16))), 0, 2))))
												v149 = v123 + v143
											}
										}
									}
									v151 = v107 + int32(24)
									v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(44))), 0, 1))))
									if v154 != 0 {
										v107 = v151
										v108 = v149
										continue
									} else {
										break
									}
									break
								}
								v158 = v151
								v159 = v149
							}
							v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 2))))
							v172 = v162 + (v159 - l2)
						}
						if v172 != 0 {
							base.MemoryCopy(m, v30, l2, v172)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4))) = v62
						v219 = int32(0)
						m.G0 = v19 + int32(48)
						return v219
					} else {
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v177)
						v181 = int32(base.Ui32(v177+v69) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v181)
						v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
						v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
						v185 = v183 - v184
						if v185 != 0 {
							base.MemoryFill(m, v184+v31, int32(0), v185)
						} else {
						}
						v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
						v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 32, 8)))
						v191 = int32(1)
						v192 = F__mi_new(m, v22, v32)
						mBase = m.M
						v193 = m.ExcPending
						if v193 != 0 {
							return int32(0)
						} else {
							if v192 == int64(-1) {
								v219 = v191
								m.G0 = v19 + int32(48)
								return v219
							} else {
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
								v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 32, 8)))
								if v197 == v190 {
									v199 = F__mi_write_keypage(m, v22, v32, v192, v31)
									mBase = m.M
									v200 = m.ExcPending
									if v200 != 0 {
										return int32(0)
									} else {
										if v199 == int32(0) {
											v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
											mBase = m.M
											v212 = m.ExcPending
											if v212 != 0 {
												return int32(0)
											} else {
												if v211 != 0 {
													v219 = v191
													m.G0 = v19 + int32(48)
													return v219
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
													v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
													mBase = m.M
													v216 = m.ExcPending
													if v216 != 0 {
														return int32(0)
													} else {
														v219 = v215
														m.G0 = v19 + int32(48)
														return v219
													}
												}
											}
										} else {
											v219 = v191
											m.G0 = v19 + int32(48)
											return v219
										}
									}
								} else {
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 592, 4)))
									v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 2))))
									v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 100852, 4)))
									v207 = F_my_pwrite(m, v204, v31, v205, v192, v206)
									mBase = m.M
									v208 = m.ExcPending
									if v208 != 0 {
										return int32(0)
									} else {
										if v207 != 0 {
											v219 = v191
											m.G0 = v19 + int32(48)
											return v219
										} else {
											v211 = F_sort_insert_key_1(m, l0, l1+int32(1052), v30, v192)
											mBase = m.M
											v212 = m.ExcPending
											if v212 != 0 {
												return int32(0)
											} else {
												if v211 != 0 {
													v219 = v191
													m.G0 = v19 + int32(48)
													return v219
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4))) = int32(0)
													v215 = F_sort_insert_key_1(m, l0, l1, l2, l3)
													mBase = m.M
													v216 = m.ExcPending
													if v216 != 0 {
														return int32(0)
													} else {
														v219 = v215
														m.G0 = v19 + int32(48)
														return v219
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
		}
	}
}
func F_write_merge_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v9 = l3 * base.I32_wrap_i64(l4)
	if base.Ui32(v7+v9) <= base.Ui32(v6) {
		v12 = int32(0)
		if v9 == v12 {
			v25 = v12
			return v25
		} else {
			if v9 != 0 {
				base.MemoryCopy(m, v7, l2, v9)
			} else {
			}
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v16 + v9
			return int32(0)
		}
	} else {
		v21 = F__my_b_write(m, l1, l2, v9)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = v21
			return v25
		}
	}
}
