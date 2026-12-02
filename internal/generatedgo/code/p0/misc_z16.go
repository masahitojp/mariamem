package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z16crc32_pread_pageiPhjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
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
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v59 int64
	_ = v59
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v97 int64
	_ = v97
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v110 int64
	_ = v110
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v123 int64
	_ = v123
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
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
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v268 int64
	_ = v268
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v343 int64
	_ = v343
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int64
	_ = v355
	var v356 int32
	_ = v356
	var v358 int64
	_ = v358
	var v365 int64
	_ = v365
	var v368 int64
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int64
	_ = v376
	var v382 int32
	_ = v382
	var v385 int64
	_ = v385
	var v388 int64
	_ = v388
	var v389 int64
	_ = v389
	var v393 int32
	_ = v393
	var v395 int64
	_ = v395
	var v396 int64
	_ = v396
	var v398 int64
	_ = v398
	var v403 int64
	_ = v403
	var v410 int64
	_ = v410
	var v411 int64
	_ = v411
	var v416 int64
	_ = v416
	var v423 int64
	_ = v423
	var v424 int64
	_ = v424
	var v429 int64
	_ = v429
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v439 int32
	_ = v439
	var v444 int64
	_ = v444
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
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
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v533 int32
	_ = v533
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	goto L2
L1:
	;
	m.G0 = v9 + int32(32)
	return v545
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v15 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	v17 = F_my_pread(m, l0, l1, v12, base.I64_extend_i32_u(l2)<<(uint(v15)%64), l3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v545 = v513
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L79
	} else {
		goto L80
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if v17 == v20 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v24 = l1 + (v17 - int32(4))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v32 = base.I64_extend_i32_u(int32(-1))
	v37 = (l1 + int32(15)) & int32(-16)
	if base.Ui32(v24) < base.Ui32(v37) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v513 = int32(-1)
	if v17 != v513 {
		goto L73
	} else {
		goto L74
	}
L9:
	;
	if v25 == base.I32_wrap_i64(v444)^int32(-1) {
		goto L53
	} else {
		goto L54
	}
L10:
	;
	v141 = v24 - v137
	if int32(16) <= v141 {
		goto L28
	} else {
		goto L29
	}
L11:
	;
	v137 = l1
	v138 = v32
	goto L10
L12:
	;
	goto L13
L13:
	;
	if l1 == v37 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v137 = l1
	v138 = v32
	goto L10
L15:
	;
	goto L16
L16:
	;
	v40 = int32(0)
	v43 = (v40 - l1) & int32(3)
	if v43 == v40 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if base.Ui32(int32(-4)) < base.Ui32(l1-v37) {
		v137 = v37
		v138 = v70
		goto L10
	} else {
		goto L24
	}
L18:
	;
	v67 = l1
	v70 = v32
	goto L17
L19:
	;
	goto L20
L20:
	;
	v46 = l1
	v49 = v32
	v50 = v43
	goto L21
L21:
	;
	v52 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v59 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v52^v49&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v62 = v59 ^ int64(base.Ui64(v49)>>(uint(int64(8))%64))
	v63 = int32(1)
	v64 = v46 + v63
	v66 = v50 - v63
	if v66 != 0 {
		v46 = v64
		v49 = v62
		v50 = v66
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v67 = v64
	v70 = v62
	goto L17
L23:
	;
	goto L22
L24:
	;
	v76 = v67
	v79 = v70
	goto L25
L25:
	;
	v82 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v83 = int64(255)
	v87 = int32(2)
	v89 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v82^v79&v83)<<(uint(v87)%32))), 16320896, 4))))
	v90 = int64(8)
	v92 = v89 ^ int64(base.Ui64(v79)>>(uint(v90)%64))
	v97 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(1))), 0, 1))))
	v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v97^v92&v83)<<(uint(v87)%32))), 16320896, 4))))
	v105 = int64(base.Ui64(v92)>>(uint(v90)%64)) ^ v104
	v110 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v87)), 0, 1))))
	v117 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v110^v105&v83)<<(uint(v87)%32))), 16320896, 4))))
	v118 = int64(base.Ui64(v105)>>(uint(v90)%64)) ^ v117
	v123 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(3))), 0, 1))))
	v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v123^v118&v83)<<(uint(v87)%32))), 16320896, 4))))
	v131 = int64(base.Ui64(v118)>>(uint(v90)%64)) ^ v130
	v133 = v76 + int32(4)
	if v133 != v37 {
		v76 = v133
		v79 = v131
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v137 = v37
	v138 = v131
	goto L10
L27:
	;
	goto L26
L28:
	;
	v146 = base.I32_wrap_i64(v138)
	v148 = v137
	v150 = v24 - v137
	goto L31
L29:
	;
	v267 = v137
	v268 = v138
	v269 = v141
	goto L30
L30:
	;
	if int32(8) <= v269 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(12))), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(8))), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(4))), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v162 = v161 ^ v146
	v163 = int32(6)
	v165 = int32(1020)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v162)>>(uint(v163)%32))&v165)), 16322944, 4)))
	v168 = int32(255)
	v170 = int32(2)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162&v168<<(uint(v170)%32))), 16321920, 4)))
	v174 = int32(14)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v162)>>(uint(v174)%32))&v165)), 16323968, 4)))
	v180 = int32(22)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v162)>>(uint(v180)%32))&v165)), 16320896, 4)))
	v186 = v160 ^ (v167 ^ v172 ^ v178 ^ v184)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v186)>>(uint(v163)%32))&v165)), 16322944, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186&v168<<(uint(v170)%32))), 16321920, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v186)>>(uint(v174)%32))&v165)), 16323968, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v186)>>(uint(v180)%32))&v165)), 16320896, 4)))
	v210 = v157 ^ (v191 ^ v196 ^ v202 ^ v208)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v210)>>(uint(v163)%32))&v165)), 16322944, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210&v168<<(uint(v170)%32))), 16321920, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v210)>>(uint(v174)%32))&v165)), 16323968, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v210)>>(uint(v180)%32))&v165)), 16320896, 4)))
	v234 = v154 ^ (v215 ^ v220 ^ v226 ^ v232)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v234)>>(uint(v163)%32))&v165)), 16322944, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234&v168<<(uint(v170)%32))), 16321920, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v234)>>(uint(v174)%32))&v165)), 16323968, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v234)>>(uint(v180)%32))&v165)), 16320896, 4)))
	v257 = v239 ^ v244 ^ v250 ^ v256
	v258 = int32(16)
	v259 = v148 + v258
	v261 = v150 - v258
	if int32(15) < v261 {
		v146 = v257
		v148 = v259
		v150 = v261
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v267 = v259
	v268 = base.I64_extend_i32_u(v257)
	v269 = v261
	goto L30
L33:
	;
	goto L32
L34:
	;
	v275 = base.I32_wrap_i64(v268)
	v277 = v267
	v279 = v24 - v267
	goto L37
L35:
	;
	v342 = v267
	v343 = v268
	goto L36
L36:
	;
	if v342 == v24 {
		v444 = v343
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(4))), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v285 = v284 ^ v275
	v286 = int32(6)
	v288 = int32(1020)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v285)>>(uint(v286)%32))&v288)), 16322944, 4)))
	v291 = int32(255)
	v293 = int32(2)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285&v291<<(uint(v293)%32))), 16321920, 4)))
	v297 = int32(14)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v285)>>(uint(v297)%32))&v288)), 16323968, 4)))
	v303 = int32(22)
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v285)>>(uint(v303)%32))&v288)), 16320896, 4)))
	v309 = v283 ^ (v290 ^ v295 ^ v301 ^ v307)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v309)>>(uint(v286)%32))&v288)), 16322944, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309&v291<<(uint(v293)%32))), 16321920, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v309)>>(uint(v297)%32))&v288)), 16323968, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v309)>>(uint(v303)%32))&v288)), 16320896, 4)))
	v332 = v314 ^ v319 ^ v325 ^ v331
	v333 = int32(8)
	v334 = v277 + v333
	v336 = v279 - v333
	if int32(7) < v336 {
		v275 = v332
		v277 = v334
		v279 = v336
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v342 = v334
	v343 = base.I64_extend_i32_u(v332)
	goto L36
L39:
	;
	goto L38
L40:
	;
	goto L9
L41:
	;
	v349 = (v24 - v342) & int32(3)
	if v349 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v342-v24) {
		v444 = v376
		goto L40
	} else {
		goto L49
	}
L43:
	;
	v373 = v342
	v376 = v343
	goto L42
L44:
	;
	goto L45
L45:
	;
	v352 = v342
	v355 = v343
	v356 = v349
	goto L46
L46:
	;
	v358 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	v365 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v358^v355&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v368 = v365 ^ int64(base.Ui64(v355)>>(uint(int64(8))%64))
	v369 = int32(1)
	v370 = v352 + v369
	v372 = v356 - v369
	if v372 != 0 {
		v352 = v370
		v355 = v368
		v356 = v372
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v373 = v370
	v376 = v368
	goto L42
L48:
	;
	goto L47
L49:
	;
	v382 = v373
	v385 = v376
	goto L50
L50:
	;
	v388 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))))
	v389 = int64(255)
	v393 = int32(2)
	v395 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v388^v385&v389)<<(uint(v393)%32))), 16320896, 4))))
	v396 = int64(8)
	v398 = v395 ^ int64(base.Ui64(v385)>>(uint(v396)%64))
	v403 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(1))), 0, 1))))
	v410 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v403^v398&v389)<<(uint(v393)%32))), 16320896, 4))))
	v411 = int64(base.Ui64(v398)>>(uint(v396)%64)) ^ v410
	v416 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+v393)), 0, 1))))
	v423 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v416^v411&v389)<<(uint(v393)%32))), 16320896, 4))))
	v424 = int64(base.Ui64(v411)>>(uint(v396)%64)) ^ v423
	v429 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(3))), 0, 1))))
	v436 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v429^v424&v389)<<(uint(v393)%32))), 16320896, 4))))
	v437 = int64(base.Ui64(v424)>>(uint(v396)%64)) ^ v436
	v439 = v382 + int32(4)
	if v439 != v24 {
		v382 = v439
		v385 = v437
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v444 = v437
	goto L40
L52:
	;
	goto L51
L53:
	;
	v545 = int32(1)
	goto L1
L54:
	;
	goto L55
L55:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v452 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v455 = int32(1)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v461 = v459 - v455
	v462 = int32(0)
	if v461 == v462 {
		v486 = v462
		goto L60
	} else {
		goto L61
	}
L57:
	;
	goto L58
L58:
	;
	v492 = m.G1
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492+int32(368))), 0, 4)))
	goto L69
L59:
	;
	if v486 == int32(0) {
		v545 = v455
		goto L1
	} else {
		goto L68
	}
L60:
	;
	goto L59
L61:
	;
	v467 = l1
	v468 = l1 + v455
	v469 = v461
	goto L62
L62:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 1))))
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 1))))
	if v473 == v474 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v486 = v473 - v474
	goto L60
L64:
	;
	v476 = int32(1)
	v481 = v469 - v476
	if v481 != 0 {
		v467 = v467 + v476
		v468 = v468 + v476
		v469 = v481
		goto L62
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	goto L63
L67:
	;
	v486 = v462
	goto L60
L68:
	;
	goto L58
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4))) = int32(29)
	v498 = int32(-1)
	if l3&int32(16) == int32(0) {
		v545 = v498
		goto L1
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l2
	F__Z15sql_print_errorPKcz(m, int32(8883792), v9)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L4
	} else {
		goto L71
	}
L71:
	;
	v509 = int32(0)
	F_my_error(m, int32(1744), v509, v509)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L4
	} else {
		goto L72
	}
L72:
	;
	v545 = v498
	goto L1
L73:
	;
	v545 = int32(0)
	goto L1
L74:
	;
	goto L75
L75:
	;
	if l3&int32(16) == int32(0) {
		v545 = v513
		goto L1
	} else {
		goto L76
	}
L76:
	;
	v521 = m.G1
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+int32(368))), 0, 4)))
	goto L77
L77:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v525
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2
	F_my_error(m, int32(4252), int32(0), v9+int32(16))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L4
	} else {
		goto L78
	}
L78:
	;
	goto L3
L79:
	;
	return int32(0)
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z16fts0blex_destroyPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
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
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int64
	_ = v176
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v5 == v2 {
		v137 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v137 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v11 = v5 + v8<<(uint(int32(2))%32)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v12 == int32(0) {
		v137 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = v12
	v18 = v11
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v137 = v128
	goto L1
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v22 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	if v16 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	F_dlfree(m, v22)
	mBase = m.M
	goto L9
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v26 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v30 = F_malloc_usable_size(m, v22)
	mBase = m.M
	v33 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v30))
	goto L10
L13:
	;
	v47 = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v49<<(uint(int32(2))%32))), 0, 4))) = v47
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v55 == v47 {
		v137 = v47
		goto L1
	} else {
		goto L17
	}
L14:
	;
	F_dlfree(m, v16)
	mBase = m.M
	goto L13
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v38 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v42 = F_malloc_usable_size(m, v16)
	mBase = m.M
	v45 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v42))
	goto L14
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v61 = v55 + v58<<(uint(int32(2))%32)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v62 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(0)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4)))
	if v65 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v128 = v55
	goto L20
L20:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v133 = v128 + v130<<(uint(int32(2))%32)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v134 != 0 {
		v16 = v134
		v18 = v133
		goto L4
	} else {
		goto L39
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v66 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L23
L23:
	;
	if v62 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	goto L23
L25:
	;
	F_dlfree(m, v66)
	mBase = m.M
	goto L24
L26:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v70 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v74 = F_malloc_usable_size(m, v66)
	mBase = m.M
	v77 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v74))
	goto L25
L28:
	;
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v93<<(uint(int32(2))%32))), 0, 4))) = v91
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v100 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	F_dlfree(m, v62)
	mBase = m.M
	goto L28
L30:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v82 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v86 = F_malloc_usable_size(m, v62)
	mBase = m.M
	v89 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v86))
	goto L29
L32:
	;
	v102 = v100 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v102
	v104 = v102
	goto L34
L33:
	;
	v104 = v91
	goto L34
L34:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v105 == int32(0) {
		v137 = v91
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v110 = v105 + v104<<(uint(int32(2))%32)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	if v111 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v115
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v119
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v121)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v128 = v105
	goto L20
L39:
	;
	goto L5
L40:
	;
	v151 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v153 == v151 {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	F_dlfree(m, v137)
	mBase = m.M
	goto L40
L42:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v142 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v146 = F_malloc_usable_size(m, v137)
	mBase = m.M
	v149 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v146))
	goto L41
L44:
	;
	if l0 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	F_dlfree(m, v153)
	mBase = m.M
	goto L44
L46:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v157 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v161 = F_malloc_usable_size(m, v153)
	mBase = m.M
	v164 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v161))
	goto L45
L48:
	;
	return
L49:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L48
L50:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v169 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v173 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v176 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v173))
	goto L49
}
func F__Z16mhnsw_invalidateP5TABLEPKhP6st_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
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
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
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
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = l0 + int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v21 = F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m, v12+int32(12), l0, int32(1))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v25 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 1))) = uint8(v25)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l0
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v28
		if v21 != 0 {
			v114 = v21
			v117 = v12
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(16))), 0, 8)))
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
			m.T0[v128].(func(*base.Module, int32, int32, int32))(m, v28, base.B2i32(v121&int64(281474976710657) == int64(0)), v126)
			mBase = m.M
			v130 = m.ExcPending
			if v130 != 0 {
				m.ExcPending = 0
				m.G0 = v117
				F__ZSt9terminatev(m)
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v12 + int32(16)
				return v114
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 316, 4)))
			m.T0[v31].(func(*base.Module, int32, int32))(m, v16, l1)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v100 = v12
				v101 = int32(m.ExcTag)
				v102 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v100
				F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v12)
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
				} else {
					{
						m.ExcTag = uint32(v101)
						m.ExcVals[0] = uint64(v102)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
				if v36 != 0 {
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 102, 1))))
					v41 = v37 & (v38 ^ int32(-1))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
					v45 = v44
				} else {
					v45 = v35
				}
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 60, 4)))
				v50 = m.T0[v49].(func(*base.Module, int32, int32, int32) int32)(m, v45, v46, v47)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					v100 = v12
					v101 = int32(m.ExcTag)
					v102 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v100
					F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v12)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
					} else {
						{
							m.ExcTag = uint32(v101)
							m.ExcVals[0] = uint64(v102)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
					v58 = v12 - (v53+int32(15))&int32(-16)
					m.G0 = v58
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
					F__Z8key_copyPhPKhPK6st_keyjb(m, v58, v60, v52, v53, int32(0))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						v100 = v58
						v101 = int32(m.ExcTag)
						v102 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v100
						F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v12)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
						} else {
							{
								m.ExcTag = uint32(v101)
								m.ExcVals[0] = uint64(v102)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
						v68 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v64, v65, int32(0), v58, int32(-1))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							v100 = v58
							v101 = int32(m.ExcTag)
							v102 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v100
							F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v12)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
							} else {
								{
									m.ExcTag = uint32(v101)
									m.ExcVals[0] = uint64(v102)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v68 != 0 {
								v114 = v68
								v117 = v58
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
								v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(16))), 0, 8)))
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
								m.T0[v128].(func(*base.Module, int32, int32, int32))(m, v28, base.B2i32(v121&int64(281474976710657) == int64(0)), v126)
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									m.ExcPending = 0
									m.G0 = v117
									F__ZSt9terminatev(m)
									mBase = m.M
									v136 = m.ExcPending
									if v136 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v12 + int32(16)
									return v114
								}
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 424, 4)))
								if v71 != 0 {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
									base.MemoryCopy(m, v72, v73, v71)
								} else {
								}
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
								if v77 != 0 {
									v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 102, 1))))
									v80 = v78 | v79
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v80)
								} else {
								}
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
								v85 = F__ZN7handler13ha_update_rowEPKhS1_(m, v82, v83, v84)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									v100 = v58
									v101 = int32(m.ExcTag)
									v102 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v100
									F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v12)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
									} else {
										{
											m.ExcTag = uint32(v101)
											m.ExcVals[0] = uint64(v102)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v85 != 0 {
										v114 = v85
										v117 = v58
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
										v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(16))), 0, 8)))
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
										m.T0[v128].(func(*base.Module, int32, int32, int32))(m, v28, base.B2i32(v121&int64(281474976710657) == int64(0)), v126)
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											m.ExcPending = 0
											m.G0 = v117
											F__ZSt9terminatev(m)
											mBase = m.M
											v136 = m.ExcPending
											if v136 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v12 + int32(16)
											return v114
										}
									} else {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 316, 4)))
										m.T0[v90].(func(*base.Module, int32, int32))(m, v87, v88)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											v100 = v58
											v101 = int32(m.ExcTag)
											v102 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v100
											F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v12)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
											} else {
												{
													m.ExcTag = uint32(v101)
													m.ExcVals[0] = uint64(v102)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 124, 4)))
											v95 = F__ZN11MHNSW_Share8get_nodeEPKv(m, v28, v94)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												v100 = v58
												v101 = int32(m.ExcTag)
												v102 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v100
												F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v12)
												mBase = m.M
												v106 = m.ExcPending
												if v106 != 0 {
												} else {
													{
														m.ExcTag = uint32(v101)
														m.ExcVals[0] = uint64(v102)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 13, 1))))
												v110 = v108 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 13, 1))) = uint8(v110)
												v114 = int32(0)
												v117 = v58
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
												v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(16))), 0, 8)))
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
												m.T0[v128].(func(*base.Module, int32, int32, int32))(m, v28, base.B2i32(v121&int64(281474976710657) == int64(0)), v126)
												mBase = m.M
												v130 = m.ExcPending
												if v130 != 0 {
													m.ExcPending = 0
													m.G0 = v117
													F__ZSt9terminatev(m)
													mBase = m.M
													v136 = m.ExcPending
													if v136 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													m.G0 = v12 + int32(16)
													return v114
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
func F__Z16pars_like_rebindP10sym_node_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	v11 = l2 - int32(1)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v11)), 0, 1))))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v14 != 0 {
		v19 = v14
		for {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
			if v24 != 0 {
				v19 = v24
				continue
			} else {
				break
			}
			break
		}
		if v19 == v14 {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8655923), int32(8702681), int32(288))
			mBase = m.M
			v132 = m.ExcPending
			if v132 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 4)))
			if v26 != int32(93) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8728721), int32(8702681), int32(289))
				mBase = m.M
				v137 = m.ExcPending
				if v137 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = l2
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 1))))
				v33 = v31 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 1))) = uint8(v33)
				v64 = v19
				v66 = v14
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(28))), 0, 1))))
				if v72 != int32(6) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725441), int32(8702681), int32(298))
					mBase = m.M
					v142 = m.ExcPending
					if v142 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = int32(8)
					if base.Ui32(int32(2)) <= base.Ui32(int32(base.Ui32((v76^base.I32_rotr(v76, int32(16)))&int32(-16711936))>>(uint(v82)%32))^base.I32_rotr(v76, v82)) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702681), int32(308))
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v92 = base.B2i32(v13 == int32(37))
						if v13 == int32(37) {
							v93 = int32(16777216)
						} else {
							v93 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v93
						if v92 == int32(0) {
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(28))), 0, 1))))
							if v100 == int32(1) {
								v119 = l2
								v120 = int32(329)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = v119
								v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))))
								v125 = v123 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))) = uint8(v125)
								return v120
							} else {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8745081), int32(8702681), int32(326))
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v11
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
							v111 = v109 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v111)
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(28))), 0, 1))))
							if v115 != int32(1) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8745081), int32(8702681), int32(340))
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v119 = v11
								v120 = int32(330)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = v119
								v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))))
								v125 = v123 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))) = uint8(v125)
								return v120
							}
						}
					}
				}
			}
		}
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
		v38 = F__Z19sym_tab_add_int_litP9sym_tab_tm(m, v35, base.B2i32(v13 == int32(37)))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v38
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
			v46 = F__Z19sym_tab_add_str_litP9sym_tab_tPKhm(m, v45, l1, l2)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = int32(0)
				v54 = v38
				for {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
					if v59 != 0 {
						v54 = v59
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v46
				v64 = v46
				v66 = v38
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(28))), 0, 1))))
				if v72 != int32(6) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725441), int32(8702681), int32(298))
					mBase = m.M
					v142 = m.ExcPending
					if v142 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v82 = int32(8)
					if base.Ui32(int32(2)) <= base.Ui32(int32(base.Ui32((v76^base.I32_rotr(v76, int32(16)))&int32(-16711936))>>(uint(v82)%32))^base.I32_rotr(v76, v82)) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702681), int32(308))
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v92 = base.B2i32(v13 == int32(37))
						if v13 == int32(37) {
							v93 = int32(16777216)
						} else {
							v93 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v93
						if v92 == int32(0) {
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(28))), 0, 1))))
							if v100 == int32(1) {
								v119 = l2
								v120 = int32(329)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = v119
								v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))))
								v125 = v123 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))) = uint8(v125)
								return v120
							} else {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8745081), int32(8702681), int32(326))
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v11
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
							v111 = v109 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v111)
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(28))), 0, 1))))
							if v115 != int32(1) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8745081), int32(8702681), int32(340))
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v119 = v11
								v120 = int32(330)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))) = v119
								v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))))
								v125 = v123 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 1))) = uint8(v125)
								return v120
							}
						}
					}
				}
			}
		}
	}
}
func F__Z16query_error_codeP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	if l1 == int32(0) {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
		if v5&int32(-2) != int32(2) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
			if v26 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v43 = v27
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
				switch v29 - int32(4) {
				case 0, 1:
					v43 = int32(1317)
				default:
					v41 = int32(0)
					v43 = v41
				case 4, 5:
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
					if v35 != 0 {
						v36 = int32(4192)
					} else {
						v36 = int32(1969)
					}
					v43 = v36
				case 6:
					v43 = int32(4052)
				case 8, 9, 10, 11:
					v41 = int32(1927)
					v43 = v41
				case 12, 13:
					v43 = int32(1053)
				case 14, 15:
					v43 = int32(1159)
				}
			}
			v45 = v43
			return v45
		} else {
			v10 = int32(0)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
			if v12 != int32(5) {
				v45 = v10
				return v45
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				if v15 == int32(0) {
					v45 = v10
					return v45
				} else {
					__sv1, __sv1__h = base.Simd_p_fx133(m, v15, 0x5250000041d, 0x787000004a0)
					if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
						v23 = int32(0)
					} else {
						v23 = v15
					}
					return v23
				}
			}
		}
	} else {
		v10 = int32(0)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
		if v12 != int32(5) {
			v45 = v10
			return v45
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
			if v15 == int32(0) {
				v45 = v10
				return v45
			} else {
				__sv2, __sv2__h = base.Simd_p_fx133(m, v15, 0x5250000041d, 0x787000004a0)
				if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
					v23 = int32(0)
				} else {
					v23 = v15
				}
				return v23
			}
		}
	}
}
func F__Z16srv_mon_get_info12monitor_id_t(m *base.Module, l0 int32) int32 {
	var v10 int32
	_ = v10
	if int32(196) <= l0 {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739261), int32(8703585), int32(1062))
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return l0*int32(24) + int32(18632560)
	}
}
func F__Z16sub_select_cacheP4JOINP13st_join_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4))) = l0
	if l2 != 0 {
		v8 = F__ZN10JOIN_CACHE12join_recordsEb(m, v5, int32(0))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if base.Ui32(int32(3)) < base.Ui32(v8) {
				v89 = v8
				return v89
			} else {
				if v8 == int32(2) {
					v89 = v8
					return v89
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
					if v16 != 0 {
						if base.Ui32(v16) < base.Ui32(l1) {
						} else {
							v21 = l1
							for {
								v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								v23 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 506, 1))) = uint8(v23)
								v26 = v21 + int32(824)
								if base.Ui32(v26) <= base.Ui32(v16) {
									v21 = v26
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v29 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 506, 1))) = uint8(v29)
					}
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
					v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+int32(824), int32(1))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						return v39
					}
				}
			}
		}
	} else {
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10404, 4)))
		if v43 != 0 {
			F__ZN3THD17send_kill_messageEv(m, v42)
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				return int32(0)
			} else {
				return int32(-2)
			}
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10632, 4)))
			if v44 != 0 {
				F__ZN10Apc_target20process_apc_requestsEb(m, v42+int32(10624), int32(0))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
					v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8))) = v51 + int64(1)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 488, 4)))
					if v55 == int32(2) {
						v58 = F__ZL20test_if_quick_selectP13st_join_table(m, l1)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							if v58 == int32(0) {
								return int32(-1)
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								if v65 != 0 {
									v79 = F__ZN10JOIN_CACHE12join_recordsEb(m, v5, int32(1))
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										if base.Ui32(int32(3)) < base.Ui32(v79) {
											v89 = v79
											return v89
										} else {
											if v79 == int32(2) {
												v89 = v79
												return v89
											} else {
												v86 = F__Z10sub_selectP4JOINP13st_join_tableb(m, l0, l1, int32(0))
												mBase = m.M
												v87 = m.ExcPending
												if v87 != 0 {
													return int32(0)
												} else {
													v89 = v86
													return v89
												}
											}
										}
									}
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 4)))
									v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v5)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										if v68 == int32(0) {
											return int32(0)
										} else {
											v75 = F__ZN10JOIN_CACHE12join_recordsEb(m, v5, int32(0))
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												return v75
											}
										}
									}
								}
							}
						}
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 4)))
						v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v5)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							if v68 == int32(0) {
								return int32(0)
							} else {
								v75 = F__ZN10JOIN_CACHE12join_recordsEb(m, v5, int32(0))
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									return v75
								}
							}
						}
					}
				}
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8))) = v51 + int64(1)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 488, 4)))
				if v55 == int32(2) {
					v58 = F__ZL20test_if_quick_selectP13st_join_table(m, l1)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						if v58 == int32(0) {
							return int32(-1)
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							if v65 != 0 {
								v79 = F__ZN10JOIN_CACHE12join_recordsEb(m, v5, int32(1))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									return int32(0)
								} else {
									if base.Ui32(int32(3)) < base.Ui32(v79) {
										v89 = v79
										return v89
									} else {
										if v79 == int32(2) {
											v89 = v79
											return v89
										} else {
											v86 = F__Z10sub_selectP4JOINP13st_join_tableb(m, l0, l1, int32(0))
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												return int32(0)
											} else {
												v89 = v86
												return v89
											}
										}
									}
								}
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 4)))
								v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v5)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									if v68 == int32(0) {
										return int32(0)
									} else {
										v75 = F__ZN10JOIN_CACHE12join_recordsEb(m, v5, int32(0))
										mBase = m.M
										v76 = m.ExcPending
										if v76 != 0 {
											return int32(0)
										} else {
											return v75
										}
									}
								}
							}
						}
					}
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 4)))
					v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v5)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						if v68 == int32(0) {
							return int32(0)
						} else {
							v75 = F__ZN10JOIN_CACHE12join_recordsEb(m, v5, int32(0))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								return v75
							}
						}
					}
				}
			}
		}
	}
}
func F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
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
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int64
	_ = v109
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v124 int32
	_ = v124
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v140 int64
	_ = v140
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v160 int64
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v353 int32
	_ = v353
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 1))))
	if v15&int32(4) != 0 {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
		if v19 != 0 {
			v353 = int32(1)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v21
			v24 = base.I32_div_u_s(v20, int32(744))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v24
			v26 = int32(24)
			v27 = base.I32_div_u_s(v20, v26)
			v29 = base.I32_rem_u_s(v27, int32(31))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v33 = base.I32_rem_u_s(v31, v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v37
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v39
			v353 = v21
		}
		m.G0 = v13 + int32(16)
		return v353
	} else {
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
		m.T0[v49].(func(*base.Module, int32, int32, int32))(m, v46, l2, v47)
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return int32(0)
		} else {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v54 | int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(0)
			v60, v60__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l2, int32(12), v60, v60__h)
			v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
			if v63 != 0 {
				v70 = int32(1)
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
				if v80 == int32(2) {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v97 = v83
					v98 = v84
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v88 = F_calc_daynr(m, v85, v86, v87)
					mBase = m.M
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
					if v89 == int32(2) {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v97 = v88
						v98 = v92
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v96 = F_calc_daynr(m, v93, v94, v95)
						mBase = m.M
						v97 = v88
						v98 = v96
					}
				}
				v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))))
				v100 = base.I64_extend_i32_s(v70)
				v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
				v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v106 = int32(60)
				v109 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))))
				v120 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
				v123 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v132 = int64(1000000)
				v134 = v99 - v100*v101 + (v104+(base.I64_extend_i32_u(v105*v106)+(v109*int64(3600)+base.I64_extend_i32_s(v97-v70*v98)*int64(86400)))+(v120*int64(-3600)-(v123+base.I64_extend_i32_u(v124*v106)))*v100)*v132
				v135 = int64(63)
				v136 = v134 >> (uint(v135) % 64)
				v138 = v134 ^ v136 - v136
				v140 = base.I64_div_u_s(v138, v132)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 8))) = v140
				v144 = v138 - v140*v132
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 4))) = uint32(v144)
				v148 = base.I32_wrap_i64(int64(base.Ui64(v134) >> (uint(v135) % 64)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
				v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v156
				v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
				v159 = int64(86400)
				v160 = base.I64_div_u_s(v158, v159)
				v164 = base.I32_wrap_i64(v158 - v160*v159)
				v165 = int32(3600)
				v166 = base.I32_div_u_s(v164, v165)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v166
				v170 = v164 - v166*v165
				v171 = int32(65535)
				v173 = int32(60)
				v174 = base.I32_div_u_s(v170&v171, v173)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v174
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = (v170 - v174*v173) & v171
				v182 = base.I32_wrap_i64(v160)
				if base.Ui32(int32(-3652059)) <= base.Ui32(v182-int32(3652425)) {
					v187 = int32(100)
					v190 = base.I32_div_u_s(v182*v187, int32(36525))
					v195 = v190 - int32(1)
					v196 = int32(2)
					v202 = base.I32_div_u_s(v195&int32(65535), v187)
					v203 = int32(3)
					v209 = v190*int32(-365) + v182 - int32(base.Ui32(v195)>>(uint(v196)%32)) + int32(base.Ui32(v202*v203+v203)>>(uint(v196)%32))
					if v190&v203 != 0 {
						v223 = int32(365)
					} else {
						v214 = base.I32_rem_u_s(v190, int32(100))
						if v214 != 0 {
							v223 = int32(366)
						} else {
							v219 = base.I32_rem_u_s(v190, int32(400))
							if v219 != 0 {
								v220 = int32(365)
							} else {
								v220 = int32(366)
							}
							if v190 != 0 {
								v222 = v220
							} else {
								v222 = int32(365)
							}
							v223 = v222
						}
					}
					if base.Ui32(v223) < base.Ui32(v209) {
						v225 = v209
						v226 = v190
						v228 = v223
						for {
							v235 = v225 - v228
							v237 = v226 + int32(1)
							if v237&int32(3) != 0 {
								v251 = int32(365)
							} else {
								v242 = base.I32_rem_u_s(v237, int32(100))
								if v242 != 0 {
									v251 = int32(366)
								} else {
									v247 = base.I32_rem_u_s(v237, int32(400))
									if v247 != 0 {
										v248 = int32(365)
									} else {
										v248 = int32(366)
									}
									if v237 != 0 {
										v250 = v248
									} else {
										v250 = int32(365)
									}
									v251 = v250
								}
							}
							if base.Ui32(v251) < base.Ui32(v235) {
								v225 = v235
								v226 = v237
								v228 = v251
								continue
							} else {
								break
							}
							break
						}
						v253 = v235
						v254 = v237
						v256 = v251
					} else {
						v253 = v209
						v254 = v190
						v256 = v223
					}
					v263 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v263
					v267 = int32(59)
					v269 = base.B2i32(v256 == int32(366)) & base.B2i32(base.Ui32(v267) < base.Ui32(v253))
					v271 = v253 - v263
					if v269 != 0 {
						v275 = v271
					} else {
						v275 = v253
					}
					v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18548352, 0, 1))))
					if base.Ui32(v277) < base.Ui32(v275) {
						v280 = int32(1)
						v283 = v275
						v285 = v277
						for {
							v291 = v280 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v291
							v295 = v283 - v285
							v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(18548352))), 0, 1))))
							if base.Ui32(v296) < base.Ui32(v295) {
								v280 = v291
								v283 = v295
								v285 = v296
								continue
							} else {
								break
							}
							break
						}
						v301 = v295
					} else {
						v301 = v275
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v254
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v301 + v269&base.B2i32(v271 == v267)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v65) <= base.Ui32(int32(23)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v65
					v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v324
					v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v326
					v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v328
				} else {
					v70 = int32(-1)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
					if v80 == int32(2) {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v97 = v83
						v98 = v84
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v88 = F_calc_daynr(m, v85, v86, v87)
						mBase = m.M
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						if v89 == int32(2) {
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v97 = v88
							v98 = v92
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v96 = F_calc_daynr(m, v93, v94, v95)
							mBase = m.M
							v97 = v88
							v98 = v96
						}
					}
					v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))))
					v100 = base.I64_extend_i32_s(v70)
					v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
					v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v106 = int32(60)
					v109 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))))
					v120 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
					v123 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v132 = int64(1000000)
					v134 = v99 - v100*v101 + (v104+(base.I64_extend_i32_u(v105*v106)+(v109*int64(3600)+base.I64_extend_i32_s(v97-v70*v98)*int64(86400)))+(v120*int64(-3600)-(v123+base.I64_extend_i32_u(v124*v106)))*v100)*v132
					v135 = int64(63)
					v136 = v134 >> (uint(v135) % 64)
					v138 = v134 ^ v136 - v136
					v140 = base.I64_div_u_s(v138, v132)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 8))) = v140
					v144 = v138 - v140*v132
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 4))) = uint32(v144)
					v148 = base.I32_wrap_i64(int64(base.Ui64(v134) >> (uint(v135) % 64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v148)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v156
					v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
					v159 = int64(86400)
					v160 = base.I64_div_u_s(v158, v159)
					v164 = base.I32_wrap_i64(v158 - v160*v159)
					v165 = int32(3600)
					v166 = base.I32_div_u_s(v164, v165)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v166
					v170 = v164 - v166*v165
					v171 = int32(65535)
					v173 = int32(60)
					v174 = base.I32_div_u_s(v170&v171, v173)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v174
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = (v170 - v174*v173) & v171
					v182 = base.I32_wrap_i64(v160)
					if base.Ui32(int32(-3652059)) <= base.Ui32(v182-int32(3652425)) {
						v187 = int32(100)
						v190 = base.I32_div_u_s(v182*v187, int32(36525))
						v195 = v190 - int32(1)
						v196 = int32(2)
						v202 = base.I32_div_u_s(v195&int32(65535), v187)
						v203 = int32(3)
						v209 = v190*int32(-365) + v182 - int32(base.Ui32(v195)>>(uint(v196)%32)) + int32(base.Ui32(v202*v203+v203)>>(uint(v196)%32))
						if v190&v203 != 0 {
							v223 = int32(365)
						} else {
							v214 = base.I32_rem_u_s(v190, int32(100))
							if v214 != 0 {
								v223 = int32(366)
							} else {
								v219 = base.I32_rem_u_s(v190, int32(400))
								if v219 != 0 {
									v220 = int32(365)
								} else {
									v220 = int32(366)
								}
								if v190 != 0 {
									v222 = v220
								} else {
									v222 = int32(365)
								}
								v223 = v222
							}
						}
						if base.Ui32(v223) < base.Ui32(v209) {
							v225 = v209
							v226 = v190
							v228 = v223
							for {
								v235 = v225 - v228
								v237 = v226 + int32(1)
								if v237&int32(3) != 0 {
									v251 = int32(365)
								} else {
									v242 = base.I32_rem_u_s(v237, int32(100))
									if v242 != 0 {
										v251 = int32(366)
									} else {
										v247 = base.I32_rem_u_s(v237, int32(400))
										if v247 != 0 {
											v248 = int32(365)
										} else {
											v248 = int32(366)
										}
										if v237 != 0 {
											v250 = v248
										} else {
											v250 = int32(365)
										}
										v251 = v250
									}
								}
								if base.Ui32(v251) < base.Ui32(v235) {
									v225 = v235
									v226 = v237
									v228 = v251
									continue
								} else {
									break
								}
								break
							}
							v253 = v235
							v254 = v237
							v256 = v251
						} else {
							v253 = v209
							v254 = v190
							v256 = v223
						}
						v263 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v263
						v267 = int32(59)
						v269 = base.B2i32(v256 == int32(366)) & base.B2i32(base.Ui32(v267) < base.Ui32(v253))
						v271 = v253 - v263
						if v269 != 0 {
							v275 = v271
						} else {
							v275 = v253
						}
						v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18548352, 0, 1))))
						if base.Ui32(v277) < base.Ui32(v275) {
							v280 = int32(1)
							v283 = v275
							v285 = v277
							for {
								v291 = v280 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v291
								v295 = v283 - v285
								v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(18548352))), 0, 1))))
								if base.Ui32(v296) < base.Ui32(v295) {
									v280 = v291
									v283 = v295
									v285 = v296
									continue
								} else {
									break
								}
								break
							}
							v301 = v295
						} else {
							v301 = v275
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v254
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v301 + v269&base.B2i32(v271 == v267)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
				}
			}
			v353 = int32(0)
			m.G0 = v13 + int32(16)
			return v353
		}
	}
}
func F__Z16ut_print_buf_hexRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8421775), int32(3))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v17 = l1
	v20 = int32(20)
	goto L3
L3:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v22)>>(uint(int32(4))%32)))), 16855936, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v25)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22&int32(15))), 16855936, 1))))
	v33 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v10+int32(14), int32(1))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v47 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8895429), int32(1))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v29)
	v39 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v33, v10+int32(15), int32(1))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v41 = int32(1)
	v44 = v20 - v41
	if v44 != 0 {
		v17 = v17 + v41
		v20 = v44
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	m.G0 = v10 + int32(16)
	return
}
func F__Z16uuidv7_terminatePv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748856, 0, 4)))
	return int32(0)
}
