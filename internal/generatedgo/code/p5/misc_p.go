package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ParseExtKeyUsageStr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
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
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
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
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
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
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v553 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v553
L2:
	;
	if l1 == int32(0) {
		v553 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = F_strlen(m, l0)
	mBase = m.M
	v17 = v15 + int32(1)
	v18 = F_wolfSSL_Malloc(m, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v18 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v553 = int32(-125)
	goto L1
L7:
	;
	goto L8
L8:
	;
	if v17 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	base.MemoryCopy(m, v18, l0, v17)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v26 = int32(8863027)
	v28 = v8 + int32(12)
	v29 = int32(0)
	if v18 != 0 {
		v39 = v18
		goto L14
	} else {
		goto L15
	}
L12:
	;
	F_wolfSSL_Free(m, v18)
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L4
	} else {
		goto L176
	}
L13:
	;
	if v139 == int32(0) {
		goto L12
	} else {
		goto L46
	}
L14:
	;
	if v39 == int32(0) {
		v139 = v29
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if v28 == int32(0) {
		v39 = v18
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v39 = v38
	goto L14
L17:
	;
	goto L13
L18:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v42 == int32(0) {
		v139 = v29
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8863027, 0, 1))))
	if v45 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v92 = int32(0)
	v98 = v87
	goto L33
L21:
	;
	v85 = v39
	v87 = v42
	goto L20
L22:
	;
	goto L23
L23:
	;
	v56 = v42
	v57 = v29
	goto L24
L24:
	;
	v63 = v45
	v65 = int32(8863028)
	goto L27
L25:
	;
	v139 = v29
	goto L17
L26:
	;
	v78 = v57 + int32(1)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v78)), 0, 1))))
	if v80 != 0 {
		v56 = v80
		v57 = v78
		goto L24
	} else {
		goto L31
	}
L27:
	;
	if v63&int32(255) == v56 {
		goto L26
	} else {
		goto L29
	}
L28:
	;
	v85 = v39 + v57
	v87 = v56
	goto L20
L29:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v73 != 0 {
		v63 = v73
		v65 = v65 + int32(1)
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
	if v28 == int32(0) {
		v139 = v85
		goto L17
	} else {
		goto L45
	}
L33:
	;
	v105 = v26
	goto L35
L34:
	;
	v124 = v92 + v85
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v125)
	v130 = v124 + int32(1)
	goto L32
L35:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v112 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v112 != v98 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	if v112 != v98 {
		v105 = v105 + int32(1)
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
	v119 = v92 + int32(1)
	v120 = v85 + v119
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	if v121 == int32(0) {
		v130 = v120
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
	v92 = v119
	v98 = v121
	goto L33
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v130
	v139 = v85
	goto L17
L46:
	;
	v148 = v139
	v150 = int32(0)
	goto L47
L47:
	;
	v154 = int32(8413226)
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
	F_wolfSSL_Free(m, v18)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L4
	} else {
		goto L175
	}
L49:
	;
	v418 = v417 | v150
	v419 = int32(0)
	v420 = int32(8863027)
	v422 = v8 + int32(12)
	goto L143
L50:
	;
	if v185-v187 == int32(0) {
		v417 = int32(1)
		goto L49
	} else {
		goto L62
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
	v192 = int32(8589376)
	v193 = int32(0)
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v196 == v193 {
		v219 = v192
		v221 = v193
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v223-v225 == int32(0) {
		v417 = int32(2)
		goto L49
	} else {
		goto L75
	}
L64:
	;
	v223 = F_tolower(m, v221)
	mBase = m.M
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v225 = F_tolower(m, v224)
	mBase = m.M
	goto L63
L65:
	;
	v201 = v148 + int32(1)
	v202 = v192
	v203 = v196
	goto L66
L66:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if v206 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v219 = v214
	v221 = v193
	goto L64
L68:
	;
	v219 = v202
	v221 = v203
	goto L64
L69:
	;
	goto L70
L70:
	;
	if v203 == v206 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v213 = int32(1)
	v214 = v202 + v213
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	if v215 != 0 {
		v201 = v201 + v213
		v202 = v214
		v203 = v215
		goto L66
	} else {
		goto L74
	}
L72:
	;
	v210 = F_tolower(m, v203)
	mBase = m.M
	v211 = F_tolower(m, v206)
	mBase = m.M
	if v210 == v211 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v219 = v202
	v221 = v203
	goto L64
L74:
	;
	goto L67
L75:
	;
	v230 = int32(8589365)
	v231 = int32(0)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v234 == v231 {
		v257 = v230
		v259 = v231
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v261-v263 == int32(0) {
		v417 = int32(4)
		goto L49
	} else {
		goto L88
	}
L77:
	;
	v261 = F_tolower(m, v259)
	mBase = m.M
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
	v263 = F_tolower(m, v262)
	mBase = m.M
	goto L76
L78:
	;
	v239 = v148 + int32(1)
	v240 = v230
	v241 = v234
	goto L79
L79:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if v244 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v257 = v252
	v259 = v231
	goto L77
L81:
	;
	v257 = v240
	v259 = v241
	goto L77
L82:
	;
	goto L83
L83:
	;
	if v241 == v244 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v251 = int32(1)
	v252 = v240 + v251
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	if v253 != 0 {
		v239 = v239 + v251
		v240 = v252
		v241 = v253
		goto L79
	} else {
		goto L87
	}
L85:
	;
	v248 = F_tolower(m, v241)
	mBase = m.M
	v249 = F_tolower(m, v244)
	mBase = m.M
	if v248 == v249 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v257 = v240
	v259 = v241
	goto L77
L87:
	;
	goto L80
L88:
	;
	v268 = int32(8604179)
	v269 = int32(0)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v272 == v269 {
		v295 = v268
		v297 = v269
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v299-v301 == int32(0) {
		v417 = int32(8)
		goto L49
	} else {
		goto L101
	}
L90:
	;
	v299 = F_tolower(m, v297)
	mBase = m.M
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
	v301 = F_tolower(m, v300)
	mBase = m.M
	goto L89
L91:
	;
	v277 = v148 + int32(1)
	v278 = v268
	v279 = v272
	goto L92
L92:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	if v282 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v295 = v290
	v297 = v269
	goto L90
L94:
	;
	v295 = v278
	v297 = v279
	goto L90
L95:
	;
	goto L96
L96:
	;
	if v279 == v282 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v289 = int32(1)
	v290 = v278 + v289
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	if v291 != 0 {
		v277 = v277 + v289
		v278 = v290
		v279 = v291
		goto L92
	} else {
		goto L100
	}
L98:
	;
	v286 = F_tolower(m, v279)
	mBase = m.M
	v287 = F_tolower(m, v282)
	mBase = m.M
	if v286 == v287 {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v295 = v278
	v297 = v279
	goto L90
L100:
	;
	goto L93
L101:
	;
	v306 = int32(8550941)
	v307 = int32(0)
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v310 == v307 {
		v333 = v306
		v335 = v307
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if v337-v339 == int32(0) {
		v417 = int32(16)
		goto L49
	} else {
		goto L114
	}
L103:
	;
	v337 = F_tolower(m, v335)
	mBase = m.M
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
	v339 = F_tolower(m, v338)
	mBase = m.M
	goto L102
L104:
	;
	v315 = v148 + int32(1)
	v316 = v306
	v317 = v310
	goto L105
L105:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	if v320 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v333 = v328
	v335 = v307
	goto L103
L107:
	;
	v333 = v316
	v335 = v317
	goto L103
L108:
	;
	goto L109
L109:
	;
	if v317 == v320 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v327 = int32(1)
	v328 = v316 + v327
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
	if v329 != 0 {
		v315 = v315 + v327
		v316 = v328
		v317 = v329
		goto L105
	} else {
		goto L113
	}
L111:
	;
	v324 = F_tolower(m, v317)
	mBase = m.M
	v325 = F_tolower(m, v320)
	mBase = m.M
	if v324 == v325 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v333 = v316
	v335 = v317
	goto L103
L113:
	;
	goto L106
L114:
	;
	v344 = int32(8603195)
	v345 = int32(0)
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v348 == v345 {
		v371 = v344
		v373 = v345
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v375-v377 == int32(0) {
		v417 = int32(32)
		goto L49
	} else {
		goto L127
	}
L116:
	;
	v375 = F_tolower(m, v373)
	mBase = m.M
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	v377 = F_tolower(m, v376)
	mBase = m.M
	goto L115
L117:
	;
	v353 = v148 + int32(1)
	v354 = v344
	v355 = v348
	goto L118
L118:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
	if v358 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v371 = v366
	v373 = v345
	goto L116
L120:
	;
	v371 = v354
	v373 = v355
	goto L116
L121:
	;
	goto L122
L122:
	;
	if v355 == v358 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v365 = int32(1)
	v366 = v354 + v365
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
	if v367 != 0 {
		v353 = v353 + v365
		v354 = v366
		v355 = v367
		goto L118
	} else {
		goto L126
	}
L124:
	;
	v362 = F_tolower(m, v355)
	mBase = m.M
	v363 = F_tolower(m, v358)
	mBase = m.M
	if v362 == v363 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v371 = v354
	v373 = v355
	goto L116
L126:
	;
	goto L119
L127:
	;
	v381 = int32(8604191)
	v382 = int32(0)
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v385 == v382 {
		v408 = v381
		v410 = v382
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v412-v414 != 0 {
		goto L12
	} else {
		goto L140
	}
L129:
	;
	v412 = F_tolower(m, v410)
	mBase = m.M
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	v414 = F_tolower(m, v413)
	mBase = m.M
	goto L128
L130:
	;
	v390 = v148 + int32(1)
	v391 = v381
	v392 = v385
	goto L131
L131:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	if v395 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v408 = v403
	v410 = v382
	goto L129
L133:
	;
	v408 = v391
	v410 = v392
	goto L129
L134:
	;
	goto L135
L135:
	;
	if v392 == v395 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v402 = int32(1)
	v403 = v391 + v402
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	if v404 != 0 {
		v390 = v390 + v402
		v391 = v403
		v392 = v404
		goto L131
	} else {
		goto L139
	}
L137:
	;
	v399 = F_tolower(m, v392)
	mBase = m.M
	v400 = F_tolower(m, v395)
	mBase = m.M
	if v399 == v400 {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v408 = v391
	v410 = v392
	goto L129
L139:
	;
	goto L132
L140:
	;
	v417 = int32(64)
	goto L49
L141:
	;
	if v533 != 0 {
		v148 = v533
		v150 = v418
		goto L47
	} else {
		goto L174
	}
L142:
	;
	if v433 == int32(0) {
		v533 = v419
		goto L145
	} else {
		goto L146
	}
L143:
	;
	if v422 == int32(0) {
		v433 = v419
		goto L142
	} else {
		goto L144
	}
L144:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v433 = v432
	goto L142
L145:
	;
	goto L141
L146:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	if v436 == int32(0) {
		v533 = v419
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8863027, 0, 1))))
	if v439 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v486 = int32(0)
	v492 = v481
	goto L161
L149:
	;
	v479 = v433
	v481 = v436
	goto L148
L150:
	;
	goto L151
L151:
	;
	v450 = v436
	v451 = v419
	goto L152
L152:
	;
	v457 = v439
	v459 = int32(8863028)
	goto L155
L153:
	;
	v533 = v419
	goto L145
L154:
	;
	v472 = v451 + int32(1)
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433+v472)), 0, 1))))
	if v474 != 0 {
		v450 = v474
		v451 = v472
		goto L152
	} else {
		goto L159
	}
L155:
	;
	if v457&int32(255) == v450 {
		goto L154
	} else {
		goto L157
	}
L156:
	;
	v479 = v433 + v451
	v481 = v450
	goto L148
L157:
	;
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 1))))
	if v467 != 0 {
		v457 = v467
		v459 = v459 + int32(1)
		goto L155
	} else {
		goto L158
	}
L158:
	;
	goto L156
L159:
	;
	goto L153
L160:
	;
	if v422 == int32(0) {
		v533 = v479
		goto L145
	} else {
		goto L173
	}
L161:
	;
	v499 = v420
	goto L163
L162:
	;
	v518 = v486 + v479
	v519 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))) = uint8(v519)
	v524 = v518 + int32(1)
	goto L160
L163:
	;
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 1))))
	if v506 != 0 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v506 != v492 {
		goto L169
	} else {
		goto L170
	}
L165:
	;
	if v506 != v492 {
		v499 = v499 + int32(1)
		goto L163
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	goto L164
L168:
	;
	goto L167
L169:
	;
	v513 = v486 + int32(1)
	v514 = v479 + v513
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 1))))
	if v515 == int32(0) {
		v524 = v514
		goto L160
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	goto L162
L172:
	;
	v486 = v513
	v492 = v515
	goto L161
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = v524
	v533 = v479
	goto L145
L174:
	;
	goto L48
L175:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v418)
	v553 = int32(0)
	goto L1
L176:
	;
	v553 = int32(-247)
	goto L1
}
func F_passwd_from_env(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = F_getenv(m, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v54
L2:
	;
	return int32(0)
L3:
	;
	if v10 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l2
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v21 = F_fprintf(m, v19, int32(8936519), v8)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if l1 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v54 = int32(0)
	goto L1
L8:
	;
	v48 = v44 - l0
	v50 = l1 - int32(1)
	if v48 < v50 {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	goto L8
L10:
	;
	v24 = l0
	v25 = v10
	v26 = l1
	goto L13
L11:
	;
	v38 = l0
	goto L12
L12:
	;
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v42)
	v44 = v38
	goto L9
L13:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v28)
	if v28 == int32(0) {
		v44 = v24
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v38 = v33
	goto L12
L15:
	;
	v32 = int32(1)
	v33 = v24 + v32
	v37 = v26 - v32
	if v37 != 0 {
		v24 = v33
		v25 = v25 + v32
		v26 = v37
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v52 = v48
	goto L19
L18:
	;
	v52 = v50
	goto L19
L19:
	;
	v54 = v52
	goto L1
}
func F_processblock_2(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v126 int32
	_ = v126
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var __phi139 int32
	_ = __phi139
	var v140 int32
	_ = v140
	var __phi140 int32
	_ = __phi140
	var v142 int32
	_ = v142
	var __phi142 int32
	_ = __phi142
	var v144 int32
	_ = v144
	var __phi144 int32
	_ = __phi144
	var v145 int32
	_ = v145
	var __phi145 int32
	_ = __phi145
	var v146 int32
	_ = v146
	var __phi146 int32
	_ = __phi146
	var v147 int32
	_ = v147
	var __phi147 int32
	_ = __phi147
	var v148 int32
	_ = v148
	var __phi148 int32
	_ = __phi148
	var v149 int32
	_ = v149
	var __phi149 int32
	_ = __phi149
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v178 int32
	_ = v178
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	v22 = m.G0
	v24 = v22 - int32(256)
	m.G0 = v24
	v28 = int32(0)
	for {
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v28)), 0, 4)))
		v50 = int32(24)
		v52 = int32(65280)
		v54 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v24)), 0, 4))) = v49<<(uint(v50)%32) | v49&v52<<(uint(v54)%32) | (int32(base.Ui32(v49)>>(uint(v54)%32))&v52 | int32(base.Ui32(v49)>>(uint(v50)%32)))
		v67 = v28 + int32(4)
		if v67 != int32(64) {
			v28 = v67
			continue
		} else {
			break
		}
		break
	}
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v75 = int32(0)
	v76 = v71
	for {
		v93 = v75 + v24
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(36))), 0, 4)))
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(56))), 0, 4)))
		v112 = int32(4)
		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v112)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(-64))), 0, 4))) = v98 + (base.I32_rotl(v101, int32(15)) ^ base.I32_rotl(v101, int32(13)) ^ int32(base.Ui32(v101)>>(uint(int32(10))%32))) + v76 + (base.I32_rotl(v114, int32(25)) ^ base.I32_rotl(v114, int32(14)) ^ int32(base.Ui32(v114)>>(uint(int32(3))%32)))
		v126 = v75 + v112
		if v126 != int32(192) {
			v75 = v126
			v76 = v114
			continue
		} else {
			break
		}
		break
	}
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	__phi139 = int32(0)
	__phi140 = v136
	__phi142 = v135
	__phi144 = v133
	__phi145 = v130
	__phi146 = v131
	__phi147 = v137
	__phi148 = v132
	__phi149 = v134
	v139 = __phi139
	v140 = __phi140
	v142 = __phi142
	v144 = __phi144
	v145 = __phi145
	v146 = __phi146
	v147 = __phi147
	v148 = __phi148
	v149 = __phi149
	for {
		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v24)), 0, 4)))
		v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(16515680))), 0, 4)))
		v178 = v160 + (v163 + (v145 + (base.I32_rotl(v144, int32(26)) ^ base.I32_rotl(v144, int32(21)) ^ base.I32_rotl(v144, int32(7))) + ((v146^v148)&v144 ^ v146)))
		v192 = v178 + (v142&(v140|v147) | v147&v140 + (base.I32_rotl(v147, int32(30)) ^ base.I32_rotl(v147, int32(19)) ^ base.I32_rotl(v147, int32(10))))
		v193 = v178 + v149
		v195 = v139 + int32(4)
		if v195 != int32(256) {
			__phi139 = v195
			__phi140 = v147
			__phi142 = v140
			__phi144 = v193
			__phi145 = v146
			__phi146 = v148
			__phi147 = v192
			__phi148 = v144
			__phi149 = v142
			v139 = __phi139
			v140 = __phi140
			v142 = __phi142
			v144 = __phi144
			v145 = __phi145
			v146 = __phi146
			v147 = __phi147
			v148 = __phi148
			v149 = __phi149
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v146 + v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v148 + v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v144 + v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v193 + v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v142 + v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v140 + v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v147 + v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v192 + v137
	m.G0 = v24 + int32(256)
	return
}
