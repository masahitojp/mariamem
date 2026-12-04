package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_hp_delete_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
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
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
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
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int64
	_ = v300
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int64
	_ = v406
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int64
	_ = v509
	var v511 int64
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v540 int64
	_ = v540
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v554 int32
	_ = v554
	var v556 int64
	_ = v556
	var v558 int64
	_ = v558
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v578 int64
	_ = v578
	var v582 int32
	_ = v582
	var v584 int64
	_ = v584
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	v6 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	v18 = l1 + int32(20)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v29 = v27 - int32(1)
	if v29 <= v6 {
		v93 = v19
		v95 = v26
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v103 = int32(1)
	v106 = v16 << (uint(base.B2i32(v16 == v19+v103)) % 32)
	v108 = v106 - v103
	v109 = F_hp_rec_hashnr(m, l1, l2)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	v102 = v95 + v100*v93
	goto L1
L3:
	;
	if v29&int32(1) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v29*int32(12))), 8, 4)))
	v38 = base.I32_div_u_s(v19, v37)
	v41 = int32(2)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v38<<(uint(v41)%32))), 0, 4)))
	v47 = v19 - v38*v37
	v48 = v27 - v41
	v49 = v44
	goto L6
L5:
	;
	v47 = v19
	v48 = v29
	v49 = v26
	goto L6
L6:
	;
	if v27 == int32(2) {
		v93 = v47
		v95 = v49
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v61 = v47
	v62 = v48*int32(12) + v18 + int32(8)
	v63 = v49
	v64 = v48 + int32(2)
	goto L8
L8:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v69 = base.I32_div_u_s(v61, v68)
	v71 = v61 - v69*v68
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62-int32(12))), 0, 4)))
	v75 = base.I32_div_u_s(v71, v74)
	v77 = v71 - v75*v74
	v78 = int32(2)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v69<<(uint(v78)%32))), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v75<<(uint(v78)%32))), 0, 4)))
	v89 = v64 - v78
	if v78 < v89 {
		v61 = v77
		v62 = v62 - int32(24)
		v63 = v85
		v64 = v89
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v93 = v77
	v95 = v85
	goto L2
L10:
	;
	goto L9
L11:
	;
	if l4 != 0 {
		goto L48
	} else {
		goto L49
	}
L12:
	;
	return int32(0)
L13:
	;
	v113 = v108 & v109
	v114 = int32(1)
	v117 = int32(base.Ui32(v106)>>(uint(v114)%32)) - v114
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	if base.Ui32(v113) < base.Ui32(v119+v114) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v123 = v113
	goto L16
L15:
	;
	v123 = v117 & v109
	goto L16
L16:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v133 = v131 - int32(1)
	if v133 <= int32(0) {
		v197 = v123
		v199 = v130
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	if l3 == v207 {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	v206 = v199 + v204*v197
	goto L17
L19:
	;
	if v133&int32(1) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v133*int32(12))), 8, 4)))
	v142 = base.I32_div_u_s(v123, v141)
	v145 = int32(2)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v142<<(uint(v145)%32))), 0, 4)))
	v151 = v123 - v142*v141
	v152 = v131 - v145
	v153 = v148
	goto L22
L21:
	;
	v151 = v123
	v152 = v133
	v153 = v130
	goto L22
L22:
	;
	if v131 == int32(2) {
		v197 = v151
		v199 = v153
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v165 = v151
	v166 = v152*int32(12) + v18 + int32(8)
	v167 = v153
	v168 = v152 + int32(2)
	goto L24
L24:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v173 = base.I32_div_u_s(v165, v172)
	v175 = v165 - v173*v172
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166-int32(12))), 0, 4)))
	v179 = base.I32_div_u_s(v175, v178)
	v181 = v175 - v179*v178
	v182 = int32(2)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v173<<(uint(v182)%32))), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v179<<(uint(v182)%32))), 0, 4)))
	v193 = v168 - v182
	if v182 < v193 {
		v165 = v181
		v166 = v166 - int32(24)
		v167 = v189
		v168 = v193
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v197 = v181
	v199 = v189
	goto L18
L26:
	;
	goto L25
L27:
	;
	v278 = v206
	v279 = int32(0)
	v284 = v6
	goto L11
L28:
	;
	goto L29
L29:
	;
	if l4 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v265 = m.G1
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(368))), 0, 4)))
	goto L47
L31:
	;
	v234 = v206
	v236 = v207
	v240 = v6
	goto L39
L32:
	;
	goto L31
L33:
	;
	goto L34
L34:
	;
	v215 = v206
	goto L35
L35:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	if v224 == int32(0) {
		goto L30
	} else {
		goto L37
	}
L36:
	;
	v278 = v224
	v279 = v215
	v284 = v6
	goto L11
L37:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	if l3 != v227 {
		v215 = v224
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v243 = F_hp_rec_key_cmp(m, l1, l2, v236)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L12
	} else {
		goto L41
	}
L40:
	;
	v278 = v245
	v279 = v234
	v284 = v248
	goto L11
L41:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	if v245 == int32(0) {
		goto L30
	} else {
		goto L42
	}
L42:
	;
	if v243 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v248 = v240
	goto L45
L44:
	;
	v248 = v234
	goto L45
L45:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	if l3 != v249 {
		v234 = v245
		v236 = v249
		v240 = v248
		goto L39
	} else {
		goto L46
	}
L46:
	;
	goto L40
L47:
	;
	v269 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
	return v269
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v284
	if v284 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	if v279 != 0 {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
	v290 = v288
	goto L53
L52:
	;
	v290 = int32(0)
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v290
	goto L50
L54:
	;
	if v304 == v102 {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v292
	v304 = v278
	goto L54
L56:
	;
	goto L57
L57:
	;
	if v292 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4))) = v294
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))) = v296
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4))) = v298
	v304 = v292
	goto L54
L59:
	;
	goto L60
L60:
	;
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v300 - int64(1)
	v304 = v278
	goto L54
L61:
	;
	return int32(0)
L62:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	v309 = int32(1)
	v311 = v307 & (v308 - v309)
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	if base.Ui32(v311) < base.Ui32(v317) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v319 = v311
	goto L65
L64:
	;
	v319 = (int32(base.Ui32(v308)>>(uint(v309)%32)) - v309) & v307
	goto L65
L65:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v329 = v327 - int32(1)
	if v329 <= int32(0) {
		v393 = v319
		v395 = v326
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v304 == v402 {
		goto L76
	} else {
		goto L77
	}
L67:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	v402 = v395 + v400*v393
	goto L66
L68:
	;
	if v329&int32(1) != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v329*int32(12))), 8, 4)))
	v338 = base.I32_div_u_s(v319, v337)
	v341 = int32(2)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+v338<<(uint(v341)%32))), 0, 4)))
	v347 = v319 - v338*v337
	v348 = v327 - v341
	v349 = v344
	goto L71
L70:
	;
	v347 = v319
	v348 = v329
	v349 = v326
	goto L71
L71:
	;
	if v327 == int32(2) {
		v393 = v347
		v395 = v349
		goto L67
	} else {
		goto L72
	}
L72:
	;
	v361 = v347
	v362 = v348*int32(12) + v18 + int32(8)
	v363 = v349
	v364 = v348 + int32(2)
	goto L73
L73:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v369 = base.I32_div_u_s(v361, v368)
	v371 = v361 - v369*v368
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362-int32(12))), 0, 4)))
	v375 = base.I32_div_u_s(v371, v374)
	v377 = v371 - v375*v374
	v378 = int32(2)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+v369<<(uint(v378)%32))), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+v375<<(uint(v378)%32))), 0, 4)))
	v389 = v364 - v378
	if v378 < v389 {
		v361 = v377
		v362 = v362 - int32(24)
		v363 = v385
		v364 = v389
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v393 = v377
	v395 = v385
	goto L67
L75:
	;
	goto L74
L76:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4))) = v404
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8))) = v406
	return int32(0)
L77:
	;
	goto L78
L78:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	v412 = int32(1)
	v414 = v410 & (v411 - v412)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	if base.Ui32(v414) < base.Ui32(v420) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v422 = v414
	goto L81
L80:
	;
	v422 = (int32(base.Ui32(v411)>>(uint(v412)%32)) - v412) & v410
	goto L81
L81:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4)))
	v432 = v430 - int32(1)
	if v432 <= int32(0) {
		v496 = v422
		v498 = v429
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v505 != v402 {
		goto L92
	} else {
		goto L93
	}
L83:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4)))
	v505 = v498 + v503*v496
	goto L82
L84:
	;
	if v432&int32(1) != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v432*int32(12))), 8, 4)))
	v441 = base.I32_div_u_s(v422, v440)
	v444 = int32(2)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429+v441<<(uint(v444)%32))), 0, 4)))
	v450 = v422 - v441*v440
	v451 = v430 - v444
	v452 = v447
	goto L87
L86:
	;
	v450 = v422
	v451 = v432
	v452 = v429
	goto L87
L87:
	;
	if v430 == int32(2) {
		v496 = v450
		v498 = v452
		goto L83
	} else {
		goto L88
	}
L88:
	;
	v464 = v450
	v465 = v451*int32(12) + v18 + int32(8)
	v466 = v452
	v467 = v451 + int32(2)
	goto L89
L89:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4)))
	v472 = base.I32_div_u_s(v464, v471)
	v474 = v464 - v472*v471
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465-int32(12))), 0, 4)))
	v478 = base.I32_div_u_s(v474, v477)
	v480 = v474 - v478*v477
	v481 = int32(2)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+v472<<(uint(v481)%32))), 0, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+v478<<(uint(v481)%32))), 0, 4)))
	v492 = v467 - v481
	if v481 < v492 {
		v464 = v480
		v465 = v465 - int32(24)
		v466 = v488
		v467 = v492
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v496 = v480
	v498 = v488
	goto L83
L91:
	;
	goto L90
L92:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4))) = v507
	v509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8))) = v509
	v511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8))) = v511
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4))) = v513
	v517 = v505
	goto L96
L93:
	;
	goto L94
L94:
	;
	v525 = v307 & v108
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
	v529 = v527 + int32(1)
	if base.Ui32(v525) < base.Ui32(v529) {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	return int32(0)
L96:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	if v520 != v402 {
		v517 = v520
		goto L96
	} else {
		goto L98
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v304
	goto L95
L98:
	;
	goto L97
L99:
	;
	v531 = v525
	goto L101
L100:
	;
	v531 = v307 & v117
	goto L101
L101:
	;
	v532 = v410 & v108
	if base.Ui32(v532) < base.Ui32(v529) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v535 = v532
	goto L104
L103:
	;
	v535 = v410 & v117
	goto L104
L104:
	;
	if v531 == v535 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	if v527 != v531 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	v578 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v578 - int64(1)
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4))) = v582
	v584 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8))) = v584
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	v590 = v304
	goto L125
L108:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4))) = v538
	v540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8))) = v540
	v544 = v402
	goto L112
L109:
	;
	goto L110
L110:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4))) = v554
	v556 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8))) = v556
	v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8))) = v558
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4))) = v560
	v564 = v402
	goto L117
L111:
	;
	if v102 != v284 {
		goto L61
	} else {
		goto L115
	}
L112:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4)))
	if v547 != v102 {
		v544 = v547
		goto L112
	} else {
		goto L114
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = v304
	goto L111
L114:
	;
	goto L113
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v304
	return int32(0)
L116:
	;
	if v102 == v284 {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
	if v567 != v402 {
		v564 = v567
		goto L117
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4))) = v304
	goto L116
L119:
	;
	goto L118
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v402
	return int32(0)
L121:
	;
	goto L122
L122:
	;
	if v402 != v284 {
		goto L61
	} else {
		goto L123
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v304
	return int32(0)
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4))) = v304
	goto L61
L125:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	if v593 != int32(0) {
		v590 = v593
		goto L125
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4))) = v587
	goto L124
L127:
	;
	goto L126
}
func F_hp_find_named_heap(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750472, 0, 4)))
	if v5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v11 = v5
	goto L5
L4:
	;
	return v13
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 184, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v18 == int32(0) {
		v41 = v17
		v42 = v18
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	if v42-v41 == int32(0) {
		goto L4
	} else {
		goto L15
	}
L8:
	;
	goto L7
L9:
	;
	if v17 != v18 {
		v41 = v17
		v42 = v18
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v22 = int32(1)
	v26 = l0 + v22
	v27 = v14 + v22
	goto L11
L11:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v31 == int32(0) {
		v41 = v30
		v42 = v31
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v41 = v30
	v42 = v31
	goto L8
L13:
	;
	v34 = int32(1)
	if v30 == v31 {
		v26 = v26 + v34
		v27 = v27 + v34
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v46 != 0 {
		v11 = v46
		goto L5
	} else {
		goto L16
	}
L16:
	;
	goto L6
}
func F_hp_rb_var_key_length(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v13 = v9
		v16 = l1
		for {
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 2))))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(21))), 0, 1))))
			if v25 == int32(0) {
				v33 = v16
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(14))), 0, 1))))
				if v37&int32(40) == int32(0) {
					v54 = v22
					v55 = v33
				} else {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
					if v44 != int32(255) {
						v54 = v44
						v55 = v33 + int32(1)
					} else {
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2, 1))))
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1, 1))))
						v54 = v47 | v48<<(uint(int32(8))%32)
						v55 = v33 + int32(3)
					}
				}
				v60 = v55 + v54
			} else {
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				v30 = v16 + int32(1)
				if v28 == int32(0) {
					v60 = v30
				} else {
					v33 = v30
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(14))), 0, 1))))
					if v37&int32(40) == int32(0) {
						v54 = v22
						v55 = v33
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
						if v44 != int32(255) {
							v54 = v44
							v55 = v33 + int32(1)
						} else {
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2, 1))))
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1, 1))))
							v54 = v47 | v48<<(uint(int32(8))%32)
							v55 = v33 + int32(3)
						}
					}
					v60 = v55 + v54
				}
			}
			v62 = v13 + int32(24)
			if base.Ui32(v62) < base.Ui32(v9+v8*int32(24)) {
				v13 = v62
				v16 = v60
				continue
			} else {
				break
			}
			break
		}
		v67 = v60
	} else {
		v67 = l1
	}
	return v67 - l1
}
func F_hp_rectest(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
	v6 = int32(0)
	if v5 == v6 {
		v30 = v6
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v30 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	goto L1
L3:
	;
	v11 = v3
	v12 = l1
	v13 = v5
	goto L4
L4:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v17 == v18 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v30 = v17 - v18
	goto L2
L6:
	;
	v20 = int32(1)
	v25 = v13 - v20
	if v25 != 0 {
		v11 = v11 + v20
		v12 = v12 + v20
		v13 = v25
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v30 = v6
	goto L2
L10:
	;
	return int32(0)
L11:
	;
	goto L12
L12:
	;
	v37 = m.G1
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(368))), 0, 4)))
	goto L13
L13:
	;
	v41 = int32(123)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v41
	return v41
}
func F_hp_write_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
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
	var v333 int64
	_ = v333
	var v360 int32
	_ = v360
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v478 int64
	_ = v478
	var v482 int32
	_ = v482
	var v484 int64
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v587 int64
	_ = v587
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v694 int32
	_ = v694
	var v722 int32
	_ = v722
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v753 int32
	_ = v753
	v5 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v26 = l1 + int32(20)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	if base.Ui32(v28) < base.Ui32(v29) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v23 + int32(16)
	return v753
L2:
	;
	if v137 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v40 = v38 - int32(1)
	if v40 <= int32(0) {
		v104 = v28
		v106 = v37
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v115 = base.I32_rem_u_s(v28, v114)
	if v115 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	v137 = v106 + v111*v104
	goto L2
L7:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4)))
	goto L6
L8:
	;
	if v40&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v40*int32(12))), 8, 4)))
	v49 = base.I32_div_u_s(v28, v48)
	v52 = int32(2)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v49<<(uint(v52)%32))), 0, 4)))
	v58 = v28 - v49*v48
	v59 = v38 - v52
	v60 = v55
	goto L11
L10:
	;
	v58 = v28
	v59 = v40
	v60 = v37
	goto L11
L11:
	;
	if v38 == int32(2) {
		v104 = v58
		v106 = v60
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v72 = v58
	v73 = v59*int32(12) + v26 + int32(8)
	v74 = v60
	v75 = v59 + int32(2)
	goto L13
L13:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v80 = base.I32_div_u_s(v72, v79)
	v82 = v72 - v80*v79
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-int32(12))), 0, 4)))
	v86 = base.I32_div_u_s(v82, v85)
	v88 = v82 - v86*v85
	v89 = int32(2)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v80<<(uint(v89)%32))), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v86<<(uint(v89)%32))), 0, 4)))
	v100 = v75 - v89
	if v89 < v100 {
		v72 = v88
		v73 = v73 - int32(24)
		v74 = v96
		v75 = v100
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v104 = v88
	v106 = v96
	goto L7
L15:
	;
	goto L14
L16:
	;
	v120 = F_hp_get_new_block(m, v27, v26, v23+int32(12))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v28 + int32(1)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v137 = v132 + v133*v115
	goto L2
L19:
	;
	return int32(0)
L20:
	;
	if v120 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v753 = int32(-1)
	goto L1
L22:
	;
	goto L23
L23:
	;
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 8)))
	v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 8))) = v125 + v126
	goto L18
L24:
	;
	v753 = int32(-1)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
	v143 = int32(1)
	v144 = v142 >> (uint(v143) % 32)
	v145 = v141 - v144
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v155 = v153 - v143
	if v155 <= int32(0) {
		v219 = v145
		v221 = v152
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v373 = F_hp_rec_hashnr(m, l1, l2)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L19
	} else {
		goto L83
	}
L28:
	;
	if v137 == v228 {
		goto L38
	} else {
		goto L39
	}
L29:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4)))
	v228 = v221 + v226*v219
	goto L28
L30:
	;
	if v155&int32(1) != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v155*int32(12))), 8, 4)))
	v164 = base.I32_div_u_s(v145, v163)
	v167 = int32(2)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v164<<(uint(v167)%32))), 0, 4)))
	v173 = v145 - v164*v163
	v174 = v153 - v167
	v175 = v170
	goto L33
L32:
	;
	v173 = v145
	v174 = v155
	v175 = v152
	goto L33
L33:
	;
	if v153 == int32(2) {
		v219 = v173
		v221 = v175
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v187 = v173
	v188 = v174*int32(12) + v26 + int32(8)
	v189 = v175
	v190 = v174 + int32(2)
	goto L35
L35:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v195 = base.I32_div_u_s(v187, v194)
	v197 = v187 - v195*v194
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188-int32(12))), 0, 4)))
	v201 = base.I32_div_u_s(v197, v200)
	v203 = v197 - v201*v200
	v204 = int32(2)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v195<<(uint(v204)%32))), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v201<<(uint(v204)%32))), 0, 4)))
	v215 = v190 - v204
	if v204 < v215 {
		v187 = v203
		v188 = v188 - int32(24)
		v189 = v211
		v190 = v215
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v219 = v203
	v221 = v211
	goto L29
L37:
	;
	goto L36
L38:
	;
	v360 = v137
	goto L27
L39:
	;
	goto L40
L40:
	;
	v231 = v228
	v235 = int32(0)
	v237 = v137
	v240 = v5
	v241 = v5
	v244 = v5
	v245 = v5
	v246 = v5
	v247 = v5
	goto L41
L41:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
	if v235 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v329 = int32(5)
	if v320&v329 == v329 {
		goto L76
	} else {
		goto L77
	}
L43:
	;
	if v251&v144 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
	v253 = int32(1)
	v255 = (v252 - v253) & v251
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
	if base.Ui32(v255) < base.Ui32(v261) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v263 = v255
	goto L47
L46:
	;
	v263 = (int32(base.Ui32(v252)>>(uint(v253)%32)) - v253) & v251
	goto L47
L47:
	;
	if v263 == v145 {
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v360 = v237
	goto L27
L49:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	if v328 != 0 {
		v231 = v328
		v235 = v320
		v237 = v321
		v240 = v322
		v241 = v323
		v244 = v324
		v245 = v325
		v246 = v326
		v247 = v327
		goto L41
	} else {
		goto L75
	}
L50:
	;
	if v235&int32(1) == int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if v235&int32(4) == int32(0) {
		goto L69
	} else {
		goto L70
	}
L53:
	;
	v275 = v235 & int32(4)
	if v275 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	if v235&int32(2) != 0 {
		goto L65
	} else {
		goto L66
	}
L56:
	;
	v276 = v237
	goto L58
L57:
	;
	v276 = v231
	goto L58
L58:
	;
	if v275 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v277 = v231
	goto L61
L60:
	;
	v277 = v237
	goto L61
L61:
	;
	if v275 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v280 = int32(5)
	goto L64
L63:
	;
	v280 = int32(3)
	goto L64
L64:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v320 = v280
	v321 = v277
	v322 = v240
	v323 = v276
	v324 = v251
	v325 = v281
	v326 = v246
	v327 = v247
	goto L49
L65:
	;
	v292 = v235
	v293 = v251
	goto L67
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 4, 4))) = v245
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
	v292 = v235&int32(4) | int32(3)
	v293 = v291
	goto L67
L67:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v320 = v292
	v321 = v237
	v322 = v240
	v323 = v231
	v324 = v293
	v325 = v294
	v326 = v246
	v327 = v247
	goto L49
L68:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v320 = v315
	v321 = v318
	v322 = v316
	v323 = v241
	v324 = v244
	v325 = v245
	v326 = v317
	v327 = v319
	goto L49
L69:
	;
	v315 = v235&int32(1) | int32(4)
	v316 = v237
	v317 = v251
	v318 = v231
	goto L68
L70:
	;
	goto L71
L71:
	;
	if v235&int32(8) != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v313 = v235
	v314 = v251
	goto L74
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 4, 4))) = v247
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
	v313 = v235&int32(1) | int32(12)
	v314 = v312
	goto L74
L74:
	;
	v315 = v313
	v316 = v231
	v317 = v314
	v318 = v237
	goto L68
L75:
	;
	goto L42
L76:
	;
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v333 + int64(1)
	goto L78
L77:
	;
	goto L78
L78:
	;
	if v320&int32(3) == int32(1) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4))) = v324
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 4, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = int32(0)
	goto L81
L80:
	;
	goto L81
L81:
	;
	if v320&int32(12) != int32(4) {
		v360 = v321
		goto L27
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 4))) = v326
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4))) = v327
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = int32(0)
	v360 = v321
	goto L27
L83:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
	v376 = int32(1)
	v378 = v373 & (v375 - v376)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
	if base.Ui32(v378) < base.Ui32(v384+v376) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v388 = v378
	goto L86
L85:
	;
	v388 = v373 & (int32(base.Ui32(v375)>>(uint(v376)%32)) - v376)
	goto L86
L86:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v398 = v396 - int32(1)
	if v398 <= int32(0) {
		v462 = v388
		v464 = v395
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v360 == v471 {
		goto L97
	} else {
		goto L98
	}
L88:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4)))
	v471 = v464 + v469*v462
	goto L87
L89:
	;
	if v398&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v398*int32(12))), 8, 4)))
	v407 = base.I32_div_u_s(v388, v406)
	v410 = int32(2)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395+v407<<(uint(v410)%32))), 0, 4)))
	v416 = v388 - v407*v406
	v417 = v396 - v410
	v418 = v413
	goto L92
L91:
	;
	v416 = v388
	v417 = v398
	v418 = v395
	goto L92
L92:
	;
	if v396 == int32(2) {
		v462 = v416
		v464 = v418
		goto L88
	} else {
		goto L93
	}
L93:
	;
	v430 = v416
	v431 = v417*int32(12) + v26 + int32(8)
	v432 = v418
	v433 = v417 + int32(2)
	goto L94
L94:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	v438 = base.I32_div_u_s(v430, v437)
	v440 = v430 - v438*v437
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431-int32(12))), 0, 4)))
	v444 = base.I32_div_u_s(v440, v443)
	v446 = v440 - v444*v443
	v447 = int32(2)
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+v438<<(uint(v447)%32))), 0, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v444<<(uint(v447)%32))), 0, 4)))
	v458 = v433 - v447
	if v447 < v458 {
		v430 = v446
		v431 = v431 - int32(24)
		v432 = v454
		v433 = v458
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v462 = v446
	v464 = v454
	goto L88
L96:
	;
	goto L95
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4))) = l3
	v475 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4))) = v475
	v478 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v478 + int64(1)
	v753 = v475
	goto L1
L98:
	;
	goto L99
L99:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 8, 4))) = v482
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 8))) = v484
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
	v488 = int32(1)
	v490 = v486 & (v487 - v488)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
	if base.Ui32(v490) < base.Ui32(v496+v488) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v500 = v490
	goto L102
L101:
	;
	v500 = (int32(base.Ui32(v487)>>(uint(v488)%32)) - v488) & v486
	goto L102
L102:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
	v510 = v508 - int32(1)
	if v510 <= int32(0) {
		v574 = v500
		v576 = v507
		goto L104
	} else {
		goto L105
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4))) = l3
	if v471 != v583 {
		goto L113
	} else {
		goto L114
	}
L104:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4)))
	v583 = v576 + v581*v574
	goto L103
L105:
	;
	if v510&int32(1) != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v510*int32(12))), 8, 4)))
	v519 = base.I32_div_u_s(v500, v518)
	v522 = int32(2)
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+v519<<(uint(v522)%32))), 0, 4)))
	v528 = v500 - v519*v518
	v529 = v508 - v522
	v530 = v525
	goto L108
L107:
	;
	v528 = v500
	v529 = v510
	v530 = v507
	goto L108
L108:
	;
	if v508 == int32(2) {
		v574 = v528
		v576 = v530
		goto L104
	} else {
		goto L109
	}
L109:
	;
	v542 = v528
	v543 = v529*int32(12) + v26 + int32(8)
	v544 = v530
	v545 = v529 + int32(2)
	goto L110
L110:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v550 = base.I32_div_u_s(v542, v549)
	v552 = v542 - v550*v549
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543-int32(12))), 0, 4)))
	v556 = base.I32_div_u_s(v552, v555)
	v558 = v552 - v556*v555
	v559 = int32(2)
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+v550<<(uint(v559)%32))), 0, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562+v556<<(uint(v559)%32))), 0, 4)))
	v570 = v545 - v559
	if v559 < v570 {
		v542 = v558
		v543 = v543 - int32(24)
		v544 = v566
		v545 = v570
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v574 = v558
	v576 = v566
	goto L104
L112:
	;
	goto L111
L113:
	;
	v587 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8))) = v587 + int64(1)
	v591 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4))) = v591
	v596 = v583
	goto L117
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4))) = v360
	v603 = int32(0)
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v604&int32(1) == v603 {
		v753 = v603
		goto L1
	} else {
		goto L120
	}
L116:
	;
	v753 = v591
	goto L1
L117:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	if v599 != v471 {
		v596 = v599
		goto L117
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4))) = v360
	goto L116
L119:
	;
	goto L118
L120:
	;
	if v604&int32(64) != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v611 != 0 {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	goto L123
L123:
	;
	v722 = v360
	goto L135
L124:
	;
	if v694 != 0 {
		v753 = v603
		goto L1
	} else {
		goto L134
	}
L125:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v616 = v612
	goto L128
L126:
	;
	goto L127
L127:
	;
	v694 = int32(0)
	goto L124
L128:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+int32(21))), 0, 1))))
	if v638 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	goto L127
L130:
	;
	v651 = v616 + int32(24)
	if base.Ui32(v651) < base.Ui32(v612+v611*int32(24)) {
		v616 = v651
		goto L128
	} else {
		goto L133
	}
L131:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+int32(8))), 0, 4)))
	v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v643)), 0, 1))))
	if v645&v638 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v694 = int32(1)
	goto L124
L133:
	;
	goto L129
L134:
	;
	goto L123
L135:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 8, 4)))
	if v735 != v373 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v753 = v603
	goto L1
L137:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	if v747 != 0 {
		v722 = v747
		goto L135
	} else {
		goto L142
	}
L138:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 4, 4)))
	v738 = F_hp_rec_key_cmp(m, l1, l2, v737)
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L19
	} else {
		goto L139
	}
L139:
	;
	if v738 != 0 {
		goto L137
	} else {
		goto L140
	}
L140:
	;
	v741 = m.G1
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(368))), 0, 4)))
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4))) = int32(121)
	v753 = int32(121)
	goto L1
L142:
	;
	goto L136
}
