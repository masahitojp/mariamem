package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z40get_partition_id_cols_range_for_endpointP14partition_infobbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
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
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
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
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v370 int32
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
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v630 int32
	_ = v630
	var v643 int32
	_ = v643
	var v651 int32
	_ = v651
	v5 = int32(0)
	v20 = l1 ^ l2
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if l3 == v5 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v651
L2:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v651 = v630 + base.B2i32(base.Ui32(v630) < base.Ui32(v643))
	goto L1
L3:
	;
	if l1 != 0 {
		v651 = v610
		goto L1
	} else {
		goto L163
	}
L4:
	;
	v522 = int32(0)
	v525 = v23
	goto L147
L5:
	;
	v26 = l1 | l2
	if v20 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	if l1 != 0 {
		goto L42
	} else {
		goto L43
	}
L8:
	;
	v32 = int32(0)
	v35 = v23
	goto L11
L9:
	;
	goto L10
L10:
	;
	if l1 != 0 {
		goto L4
	} else {
		goto L20
	}
L11:
	;
	v51 = int32(base.Ui32(v32+v35) >> (uint(int32(1)) % 32))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v51*v21*int32(20))), 8, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v61 = base.B2i32(v58 == int32(0)) & v26
	if v61 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v610 = v62
	goto L3
L13:
	;
	v62 = v35
	goto L15
L14:
	;
	v62 = v51
	goto L15
L15:
	;
	if v61 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v65 = v51 + int32(1)
	goto L18
L17:
	;
	v65 = v32
	goto L18
L18:
	;
	if base.Ui32(v65) < base.Ui32(v62) {
		v32 = v65
		v35 = v62
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	v70 = int32(0)
	v73 = v23
	goto L21
L21:
	;
	v89 = int32(base.Ui32(v70+v73) >> (uint(int32(1)) % 32))
	v93 = v22 + v89*v21*int32(20)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 88, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v96 == int32(0) {
		v139 = v70
		v143 = v89
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v630 = v167
	goto L2
L23:
	;
	if base.Ui32(v163) < base.Ui32(v167) {
		v70 = v163
		v73 = v167
		goto L21
	} else {
		goto L41
	}
L24:
	;
	if v26 != 0 {
		goto L34
	} else {
		goto L35
	}
L25:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 1))))
	if v99 != 0 {
		v163 = v70
		v167 = v89
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v106 = v89
	goto L27
L27:
	;
	v120 = v106 + int32(1)
	if base.Ui32(v73) <= base.Ui32(v120) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v163 = v120
	v167 = v124
	goto L23
L29:
	;
	v630 = v73
	goto L2
L30:
	;
	goto L31
L31:
	;
	v124 = int32(base.Ui32(v120+v73) >> (uint(int32(1)) % 32))
	v128 = v22 + v124*v21*int32(20)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	if v131 == int32(0) {
		v139 = v120
		v143 = v124
		goto L24
	} else {
		goto L32
	}
L32:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 1))))
	if v134 == int32(0) {
		v106 = v124
		goto L27
	} else {
		goto L33
	}
L33:
	;
	goto L28
L34:
	;
	v156 = v73
	goto L36
L35:
	;
	v156 = v143
	goto L36
L36:
	;
	if v26 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v159 = v143 + int32(1)
	goto L39
L38:
	;
	v159 = v139
	goto L39
L39:
	;
	if base.Ui32(v159) < base.Ui32(v156) {
		v70 = v159
		v73 = v156
		goto L21
	} else {
		goto L40
	}
L40:
	;
	v610 = v156
	goto L3
L41:
	;
	goto L22
L42:
	;
	v184 = int32(4)
	goto L44
L43:
	;
	v184 = int32(-4)
	goto L44
L44:
	;
	if l2 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v185 = int32(0)
	goto L47
L46:
	;
	v185 = v184
	goto L47
L47:
	;
	v187 = l3 << (uint(int32(2)) % 32)
	if v20 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v197 = v23
	v198 = v5
	goto L51
L49:
	;
	goto L50
L50:
	;
	if l1 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L51:
	;
	v213 = int32(base.Ui32(v197+v198) >> (uint(int32(1)) % 32))
	v217 = v22 + v213*v21*int32(20)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 88, 4)))
	v222 = v217
	v227 = v187
	v229 = v219
	goto L54
L52:
	;
	v610 = v291
	goto L3
L53:
	;
	v290 = base.B2i32(int32(0) <= v285)
	if int32(0) <= v285 {
		goto L74
	} else {
		goto L75
	}
L54:
	;
	v239 = int32(-1)
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(16))), 0, 1))))
	if v242 != 0 {
		v285 = v239
		goto L53
	} else {
		goto L56
	}
L55:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 88, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+l3<<(uint(int32(2))%32))), 0, 4)))
	if v280 != 0 {
		goto L71
	} else {
		goto L72
	}
L56:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(17))), 0, 1))))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4)))
	if v247 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v272 = int32(4)
	v275 = v227 - v272
	if v275 != 0 {
		v222 = v222 + int32(20)
		v227 = v275
		v229 = v229 + v272
		goto L54
	} else {
		goto L70
	}
L58:
	;
	if v253&int32(255) != 0 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 102, 1))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	v253 = v248 & v249
	goto L58
L60:
	;
	goto L61
L61:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 12, 4)))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 506, 1))))
	v253 = v252
	goto L58
L62:
	;
	if v245&int32(1) != 0 {
		goto L57
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v258 = int32(1)
	if v245&v258 != 0 {
		v285 = v258
		goto L53
	} else {
		goto L66
	}
L65:
	;
	v285 = v239
	goto L53
L66:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 268, 4)))
	v265 = m.T0[v264].(func(*base.Module, int32, int32, int32) int32)(m, v246, v261, v262)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	return int32(0)
L68:
	;
	if v265 != 0 {
		v285 = v265
		goto L53
	} else {
		goto L69
	}
L69:
	;
	goto L57
L70:
	;
	goto L55
L71:
	;
	v281 = int32(-2)
	goto L73
L72:
	;
	v281 = v185
	goto L73
L73:
	;
	v285 = v281
	goto L53
L74:
	;
	v291 = v197
	goto L76
L75:
	;
	v291 = v213
	goto L76
L76:
	;
	if int32(0) <= v285 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v294 = v213 + int32(1)
	goto L79
L78:
	;
	v294 = v198
	goto L79
L79:
	;
	if base.Ui32(v294) < base.Ui32(v291) {
		v197 = v291
		v198 = v294
		goto L51
	} else {
		goto L80
	}
L80:
	;
	goto L52
L81:
	;
	v412 = v23
	v417 = v5
	goto L114
L82:
	;
	goto L81
L83:
	;
	goto L84
L84:
	;
	v307 = v23
	v308 = v5
	goto L85
L85:
	;
	v323 = int32(base.Ui32(v307+v308) >> (uint(int32(1)) % 32))
	v327 = v22 + v323*v21*int32(20)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 88, 4)))
	v332 = v327
	v337 = v187
	v339 = v329
	goto L89
L86:
	;
	v651 = v307
	goto L1
L87:
	;
	v405 = v323 + int32(1)
	if base.Ui32(v405) < base.Ui32(v307) {
		v308 = v405
		goto L85
	} else {
		goto L113
	}
L88:
	;
	v398 = base.B2i32(int32(0) <= v393)
	if int32(0) <= v393 {
		goto L106
	} else {
		goto L107
	}
L89:
	;
	v349 = int32(-1)
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(16))), 0, 1))))
	if v352 != 0 {
		v393 = v349
		goto L88
	} else {
		goto L91
	}
L90:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 88, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+l3<<(uint(int32(2))%32))), 0, 4)))
	if v389 != 0 {
		goto L87
	} else {
		goto L105
	}
L91:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(17))), 0, 1))))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 8, 4)))
	if v357 != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v382 = int32(4)
	v385 = v337 - v382
	if v385 != 0 {
		v332 = v332 + int32(20)
		v337 = v385
		v339 = v339 + v382
		goto L89
	} else {
		goto L104
	}
L93:
	;
	if v363&int32(255) != 0 {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 102, 1))))
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
	v363 = v358 & v359
	goto L93
L95:
	;
	goto L96
L96:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 12, 4)))
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 506, 1))))
	v363 = v362
	goto L93
L97:
	;
	if v355&int32(1) == int32(0) {
		v393 = v349
		goto L88
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v370 = int32(1)
	if v355&v370 != 0 {
		v393 = v370
		goto L88
	} else {
		goto L101
	}
L100:
	;
	goto L92
L101:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 268, 4)))
	v377 = m.T0[v376].(func(*base.Module, int32, int32, int32) int32)(m, v356, v373, v374)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L67
	} else {
		goto L102
	}
L102:
	;
	if v377 != 0 {
		v393 = v377
		goto L88
	} else {
		goto L103
	}
L103:
	;
	goto L92
L104:
	;
	goto L90
L105:
	;
	v393 = v185
	goto L88
L106:
	;
	v399 = v307
	goto L108
L107:
	;
	v399 = v323
	goto L108
L108:
	;
	if int32(0) <= v393 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v402 = v323 + int32(1)
	goto L111
L110:
	;
	v402 = v308
	goto L111
L111:
	;
	if base.Ui32(v399) <= base.Ui32(v402) {
		v610 = v399
		goto L3
	} else {
		goto L112
	}
L112:
	;
	v307 = v399
	v308 = v402
	goto L85
L113:
	;
	goto L86
L114:
	;
	v428 = int32(base.Ui32(v412+v417) >> (uint(int32(1)) % 32))
	v432 = v22 + v428*v21*int32(20)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 88, 4)))
	v437 = v432
	v442 = v187
	v444 = v434
	goto L118
L115:
	;
	v630 = v428
	goto L2
L116:
	;
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+l3*int32(20))), 16, 1))))
	if v512 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L117:
	;
	v503 = base.B2i32(int32(0) <= v498)
	if int32(0) <= v498 {
		goto L135
	} else {
		goto L136
	}
L118:
	;
	v454 = int32(-1)
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+int32(16))), 0, 1))))
	if v457 != 0 {
		v498 = v454
		goto L117
	} else {
		goto L120
	}
L119:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 88, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492+l3<<(uint(int32(2))%32))), 0, 4)))
	if v494 != 0 {
		goto L116
	} else {
		goto L134
	}
L120:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+int32(17))), 0, 1))))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 8, 4)))
	if v462 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v487 = int32(4)
	v490 = v442 - v487
	if v490 != 0 {
		v437 = v437 + int32(20)
		v442 = v490
		v444 = v444 + v487
		goto L118
	} else {
		goto L133
	}
L122:
	;
	if v468&int32(255) != 0 {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 102, 1))))
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))))
	v468 = v463 & v464
	goto L122
L124:
	;
	goto L125
L125:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 12, 4)))
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 506, 1))))
	v468 = v467
	goto L122
L126:
	;
	if v460&int32(1) == int32(0) {
		v498 = v454
		goto L117
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v475 = int32(1)
	if v460&v475 != 0 {
		v498 = v475
		goto L117
	} else {
		goto L130
	}
L129:
	;
	goto L121
L130:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 268, 4)))
	v482 = m.T0[v481].(func(*base.Module, int32, int32, int32) int32)(m, v461, v478, v479)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L67
	} else {
		goto L131
	}
L131:
	;
	if v482 != 0 {
		v498 = v482
		goto L117
	} else {
		goto L132
	}
L132:
	;
	goto L121
L133:
	;
	goto L119
L134:
	;
	v498 = v185
	goto L117
L135:
	;
	v504 = v412
	goto L137
L136:
	;
	v504 = v428
	goto L137
L137:
	;
	if int32(0) <= v498 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v507 = v428 + int32(1)
	goto L140
L139:
	;
	v507 = v417
	goto L140
L140:
	;
	if base.Ui32(v504) <= base.Ui32(v507) {
		v610 = v504
		goto L3
	} else {
		goto L141
	}
L141:
	;
	v412 = v504
	v417 = v507
	goto L114
L142:
	;
	v516 = v428 + int32(1)
	if base.Ui32(v516) < base.Ui32(v412) {
		v417 = v516
		goto L114
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	if base.Ui32(v417) < base.Ui32(v428) {
		v412 = v428
		goto L114
	} else {
		goto L146
	}
L145:
	;
	v630 = v412
	goto L2
L146:
	;
	goto L115
L147:
	;
	v541 = int32(base.Ui32(v522+v525) >> (uint(int32(1)) % 32))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v541*v21*int32(20))), 8, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 88, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
	if v548 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v610 = v600
	goto L3
L149:
	;
	v553 = v541
	goto L152
L150:
	;
	v583 = v522
	v585 = v541
	goto L151
L151:
	;
	if v26 != 0 {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	v569 = v553 + int32(1)
	if base.Ui32(v525) <= base.Ui32(v569) {
		v651 = v525
		goto L1
	} else {
		goto L154
	}
L153:
	;
	v583 = v569
	v585 = v573
	goto L151
L154:
	;
	v573 = int32(base.Ui32(v569+v525) >> (uint(int32(1)) % 32))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v573*v21*int32(20))), 8, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 88, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 4)))
	if v580 != 0 {
		v553 = v573
		goto L152
	} else {
		goto L155
	}
L155:
	;
	goto L153
L156:
	;
	v600 = v525
	goto L158
L157:
	;
	v600 = v585
	goto L158
L158:
	;
	if v26 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v603 = v585 + int32(1)
	goto L161
L160:
	;
	v603 = v583
	goto L161
L161:
	;
	if base.Ui32(v603) < base.Ui32(v600) {
		v522 = v603
		v525 = v600
		goto L147
	} else {
		goto L162
	}
L162:
	;
	goto L148
L163:
	;
	v630 = v610
	goto L2
}
func F__Z40innobase_copy_frm_flags_from_table_shareP12dict_table_tPK11TABLE_SHARE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 572, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 668, 4)))
	v10 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v16 = int32(12288)
	if base.B2i32(v11&int32(16384) == v3)&base.B2i32(v11&v16 != v16) == v3 {
		v23 = int32(21)
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4))), uint32(v23))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = int32(1)
		return
	} else {
		v39 = v7<<(uint(int32(3))%32)&int32(24) | (v10&int32(1) | int32(base.Ui32(v8)>>(uint(int32(11))%32))&int32(6))
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4))), uint32(v39))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v42
		return
	}
}
func F__Z44os_file_create_simple_no_error_handling_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v5)
	v13 = int32(1140850688)
	if l2 != 0 {
		v26 = v13
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v28
		v30 = F___wrap_open(m, l0, v26, v9)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(base.B2i32(v30 != int32(-1)))
			m.G0 = v9 + int32(16)
			return v30
		}
	} else {
		if l1 == int32(333) {
			v26 = v13
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v28
			v30 = F___wrap_open(m, l0, v26, v9)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(base.B2i32(v30 != int32(-1)))
				m.G0 = v9 + int32(16)
				return v30
			}
		} else {
			if l1 == int32(444) {
				v26 = int32(335544320)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v28
				v30 = F___wrap_open(m, l0, v26, v9)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(base.B2i32(v30 != int32(-1)))
					m.G0 = v9 + int32(16)
					return v30
				}
			} else {
				if l1 == int32(555) {
					v26 = int32(335544320)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v28
					v30 = F___wrap_open(m, l0, v26, v9)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(base.B2i32(v30 != int32(-1)))
						m.G0 = v9 + int32(16)
						return v30
					}
				} else {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8773260), int32(8704956), int32(1297))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		}
	}
}
func F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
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
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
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
	var v242 int64
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v260 int64
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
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
	var v295 int64
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int64
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v348 int64
	_ = v348
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v409 int64
	_ = v409
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v427 int64
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v492 int64
	_ = v492
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v510 int64
	_ = v510
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v15 = F___strchrnul(m, v13, int32(-1))
	mBase = m.M
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v17 == int32(255) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	goto L15
L2:
	;
	if v21 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v21 = v15
	goto L5
L4:
	;
	v21 = int32(0)
	goto L5
L5:
	;
	goto L2
L6:
	;
	v24 = int32(47)
	v25 = F___strchrnul(m, v13, v24)
	mBase = m.M
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v27 == v24 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v34 = v21
	goto L8
L8:
	;
	v37 = v34 + int32(1)
	goto L1
L9:
	;
	if v31 == int32(0) {
		v37 = v13
		goto L1
	} else {
		goto L13
	}
L10:
	;
	v31 = v25
	goto L12
L11:
	;
	v31 = int32(0)
	goto L12
L12:
	;
	goto L9
L13:
	;
	v34 = v31
	goto L8
L14:
	;
	m.G0 = v11 + int32(16)
	return
L15:
	;
	v44 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8863027))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v491 = int32(m.ExcTag)
	v492 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v495 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v495 < int32(0) {
		goto L201
	} else {
		goto L202
	}
L18:
	;
	if l3 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v47 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8929409))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v50 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8925282))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	F__Z25innobase_quote_identifierPK5trx_tPKc(m, v11+int32(4), l1, v37)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L25
L25:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	v61 = base.B2i32(v59 < int32(0))
	if v59 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v89 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v89 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L27:
	;
	v67 = int32(m.ExcTag)
	v68 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v71 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L28:
	;
	v62 = v56
	goto L30
L29:
	;
	v62 = v11 + int32(4)
	goto L30
L30:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v59 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v64 = v63
	goto L33
L32:
	;
	v64 = v59
	goto L33
L33:
	;
	v65 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m, l0, v62, v64)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	goto L26
L35:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v75 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L37
L37:
	;
	{
		m.ExcTag = uint32(v67)
		m.ExcVals[0] = uint64(v68)
		m.ExcPending = 1
	}
	goto L17
L38:
	;
	goto L37
L39:
	;
	F_dlfree(m, v75)
	mBase = m.M
	goto L38
L40:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v79 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v83 = F_malloc_usable_size(m, v75)
	mBase = m.M
	v86 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v83))
	goto L39
L42:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v93 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L44
L44:
	;
	v107 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8896013))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L17
	} else {
		goto L49
	}
L45:
	;
	goto L44
L46:
	;
	F_dlfree(m, v93)
	mBase = m.M
	goto L45
L47:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v97 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v101 = F_malloc_usable_size(m, v93)
	mBase = m.M
	v104 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v101))
	goto L46
L49:
	;
	v115 = int32(0)
	goto L50
L50:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v115<<(uint(int32(2))%32))), 0, 4)))
	F__Z25innobase_quote_identifierPK5trx_tPKc(m, v11+int32(4), l1, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L17
	} else {
		goto L52
	}
L51:
	;
	v187 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8925559))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L17
	} else {
		goto L81
	}
L52:
	;
	goto L53
L53:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v130 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	v132 = base.B2i32(v130 < int32(0))
	if v130 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v160 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v160 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L55:
	;
	v138 = int32(m.ExcTag)
	v139 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v142 < int32(0) {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v133 = v127
	goto L58
L57:
	;
	v133 = v11 + int32(4)
	goto L58
L58:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v130 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v135 = v134
	goto L61
L60:
	;
	v135 = v130
	goto L61
L61:
	;
	v136 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m, l0, v133, v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L55
	} else {
		goto L62
	}
L62:
	;
	goto L54
L63:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v146 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	goto L65
L65:
	;
	{
		m.ExcTag = uint32(v138)
		m.ExcVals[0] = uint64(v139)
		m.ExcPending = 1
	}
	goto L17
L66:
	;
	goto L65
L67:
	;
	F_dlfree(m, v146)
	mBase = m.M
	goto L66
L68:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v150 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v154 = F_malloc_usable_size(m, v146)
	mBase = m.M
	v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
	goto L67
L70:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v164 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	goto L72
L72:
	;
	v178 = v115 + int32(1)
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if base.Ui32(v178) < base.Ui32(v179&int32(1023)) {
		goto L77
	} else {
		goto L78
	}
L73:
	;
	goto L72
L74:
	;
	F_dlfree(m, v164)
	mBase = m.M
	goto L73
L75:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v168 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v172 = F_malloc_usable_size(m, v164)
	mBase = m.M
	v175 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v172))
	goto L74
L77:
	;
	v184 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8929302))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L17
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	goto L51
L80:
	;
	v115 = v178
	goto L50
L81:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	if v190 == v192 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v359 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8896116))
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L17
	} else {
		goto L146
	}
L83:
	;
	v333 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if int32(0) <= v333 {
		goto L82
	} else {
		goto L141
	}
L84:
	;
	v194 = int32(1)
	v201 = v191 + v194
	v203 = v190
	v204 = v189 + v194
	goto L87
L85:
	;
	goto L86
L86:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	F__Z11ut_get_namePK5trx_tPKc(m, v11+int32(4), l1, v280)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L17
	} else {
		goto L118
	}
L87:
	;
	v207 = v203 & int32(255)
	if v207 != int32(47) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L86
L89:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	v265 = int32(1)
	if v264 == v263 {
		v201 = v201 + v265
		v203 = v264
		v204 = v204 + v265
		goto L87
	} else {
		goto L117
	}
L90:
	;
	if v207 != 0 {
		goto L89
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v218 = int32(47)
	v219 = F___strchrnul(m, v217, v218)
	mBase = m.M
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	if v221 == v218 {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8817005), int32(8702390), int32(192))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L17
	} else {
		goto L94
	}
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	F__Z11ut_get_namePK5trx_tPKc(m, v11+int32(4), l1, v225+int32(1))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L17
	} else {
		goto L99
	}
L96:
	;
	v225 = v219
	goto L98
L97:
	;
	v225 = int32(0)
	goto L98
L98:
	;
	goto L95
L99:
	;
	goto L100
L100:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	v235 = base.B2i32(v233 < int32(0))
	if v233 < int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v241 = int32(m.ExcTag)
	v242 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v245 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v245 < int32(0) {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v236 = v230
	goto L105
L104:
	;
	v236 = v11 + int32(4)
	goto L105
L105:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v233 < int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v238 = v237
	goto L108
L107:
	;
	v238 = v233
	goto L108
L108:
	;
	v239 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m, l0, v236, v238)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L102
	} else {
		goto L109
	}
L109:
	;
	goto L83
L110:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v249 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L111:
	;
	goto L112
L112:
	;
	{
		m.ExcTag = uint32(v241)
		m.ExcVals[0] = uint64(v242)
		m.ExcPending = 1
	}
	goto L17
L113:
	;
	goto L112
L114:
	;
	F_dlfree(m, v249)
	mBase = m.M
	goto L113
L115:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v253 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v257 = F_malloc_usable_size(m, v249)
	mBase = m.M
	v260 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v257))
	goto L114
L117:
	;
	goto L88
L118:
	;
	goto L119
L119:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v286 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	v288 = base.B2i32(v286 < int32(0))
	if v286 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	v316 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if int32(0) <= v316 {
		goto L82
	} else {
		goto L136
	}
L121:
	;
	v294 = int32(m.ExcTag)
	v295 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v298 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v298 < int32(0) {
		goto L129
	} else {
		goto L130
	}
L122:
	;
	v289 = v283
	goto L124
L123:
	;
	v289 = v11 + int32(4)
	goto L124
L124:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v286 < int32(0) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v291 = v290
	goto L127
L126:
	;
	v291 = v286
	goto L127
L127:
	;
	v292 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m, l0, v289, v291)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L121
	} else {
		goto L128
	}
L128:
	;
	goto L120
L129:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v302 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	goto L131
L131:
	;
	{
		m.ExcTag = uint32(v294)
		m.ExcVals[0] = uint64(v295)
		m.ExcPending = 1
	}
	goto L17
L132:
	;
	goto L131
L133:
	;
	F_dlfree(m, v302)
	mBase = m.M
	goto L132
L134:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v306 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v310 = F_malloc_usable_size(m, v302)
	mBase = m.M
	v313 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v310))
	goto L133
L136:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v320 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	goto L82
L138:
	;
	F_dlfree(m, v320)
	mBase = m.M
	goto L137
L139:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v324 == int32(0) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v328 = F_malloc_usable_size(m, v320)
	mBase = m.M
	v331 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v328))
	goto L138
L141:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v337 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	goto L82
L143:
	;
	F_dlfree(m, v337)
	mBase = m.M
	goto L142
L144:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v341 == int32(0) {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v345 = F_malloc_usable_size(m, v337)
	mBase = m.M
	v348 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v345))
	goto L143
L146:
	;
	v367 = int32(0)
	goto L147
L147:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v367<<(uint(int32(2))%32))), 0, 4)))
	F__Z25innobase_quote_identifierPK5trx_tPKc(m, v11+int32(4), l1, v376)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L17
	} else {
		goto L149
	}
L148:
	;
	v439 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8895429))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L17
	} else {
		goto L178
	}
L149:
	;
	goto L150
L150:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v382 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	v384 = base.B2i32(v382 < int32(0))
	if v382 < int32(0) {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	v412 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v412 < int32(0) {
		goto L167
	} else {
		goto L168
	}
L152:
	;
	v390 = int32(m.ExcTag)
	v391 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v394 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v394 < int32(0) {
		goto L160
	} else {
		goto L161
	}
L153:
	;
	v385 = v379
	goto L155
L154:
	;
	v385 = v11 + int32(4)
	goto L155
L155:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v382 < int32(0) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v387 = v386
	goto L158
L157:
	;
	v387 = v382
	goto L158
L158:
	;
	v388 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m, l0, v385, v387)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L152
	} else {
		goto L159
	}
L159:
	;
	goto L151
L160:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v398 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	goto L162
L162:
	;
	{
		m.ExcTag = uint32(v390)
		m.ExcVals[0] = uint64(v391)
		m.ExcPending = 1
	}
	goto L17
L163:
	;
	goto L162
L164:
	;
	F_dlfree(m, v398)
	mBase = m.M
	goto L163
L165:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v402 == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v406 = F_malloc_usable_size(m, v398)
	mBase = m.M
	v409 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v406))
	goto L164
L167:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v416 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	goto L169
L169:
	;
	v430 = v367 + int32(1)
	v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if base.Ui32(v430) < base.Ui32(v431&int32(1023)) {
		goto L174
	} else {
		goto L175
	}
L170:
	;
	goto L169
L171:
	;
	F_dlfree(m, v416)
	mBase = m.M
	goto L170
L172:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v420 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v424 = F_malloc_usable_size(m, v416)
	mBase = m.M
	v427 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v424))
	goto L171
L174:
	;
	v436 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8929302))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L17
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	goto L148
L177:
	;
	v367 = v430
	goto L147
L178:
	;
	v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if v441&int32(1024) != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v445 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8783802))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L17
	} else {
		goto L182
	}
L180:
	;
	v448 = v441
	goto L181
L181:
	;
	if v448&int32(2048) != 0 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	v447 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	v448 = v447
	goto L181
L183:
	;
	v452 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8759525))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L17
	} else {
		goto L186
	}
L184:
	;
	v455 = v448
	goto L185
L185:
	;
	if v455&int32(16384) != 0 {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	v455 = v454
	goto L185
L187:
	;
	v459 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8752794))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L17
	} else {
		goto L190
	}
L188:
	;
	v462 = v455
	goto L189
L189:
	;
	if v462&int32(4096) != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v461 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	v462 = v461
	goto L189
L191:
	;
	v466 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8783821))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L17
	} else {
		goto L194
	}
L192:
	;
	v469 = v462
	goto L193
L193:
	;
	if v469&int32(8192) != 0 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	v469 = v468
	goto L193
L195:
	;
	v473 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8759545))
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L17
	} else {
		goto L198
	}
L196:
	;
	v476 = v469
	goto L197
L197:
	;
	if int32(0) <= base.I32_extend16_s(v476) {
		goto L14
	} else {
		goto L199
	}
L198:
	;
	v475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	v476 = v475
	goto L197
L199:
	;
	v481 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m, l0, int32(8752815))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L17
	} else {
		goto L200
	}
L200:
	;
	goto L16
L201:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v499 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L202:
	;
	goto L203
L203:
	;
	{
		m.ExcTag = uint32(v491)
		m.ExcVals[0] = uint64(v492)
		m.ExcPending = 1
	}
	goto L208
L204:
	;
	goto L203
L205:
	;
	F_dlfree(m, v499)
	mBase = m.M
	goto L204
L206:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v503 == int32(0) {
		goto L205
	} else {
		goto L207
	}
L207:
	;
	v507 = F_malloc_usable_size(m, v499)
	mBase = m.M
	v510 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v507))
	goto L205
L208:
	;
	return
}
