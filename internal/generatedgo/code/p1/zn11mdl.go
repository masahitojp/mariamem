package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 float64
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v127 int64
	_ = v127
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v143 int64
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v166 int64
	_ = v166
	var v170 int64
	_ = v170
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v176 int64
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v214 int64
	_ = v214
	var v221 int64
	_ = v221
	var v225 int64
	_ = v225
	var v226 int64
	_ = v226
	var v228 int64
	_ = v228
	var v232 int64
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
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
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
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
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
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
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v510 int32
	_ = v510
	v4 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(48)
	m.G0 = v25
	if base.F64_ne(l2, float64(0)) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v25 + int32(48)
	return v510
L2:
	;
	v32 = v25 + int32(44)
	goto L4
L3:
	;
	v32 = v4
	goto L4
L4:
	;
	v33 = F__ZN11MDL_context21try_acquire_lock_implEP11MDL_requestPP10MDL_ticket(m, l0, l1, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v510 = int32(1)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v38 != 0 {
		v510 = v4
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if base.F64_eq(l2, float64(0)) != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v42 = int32(0)
	F_my_error(m, int32(1205), v42, v42)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 44, 4)))
	v50 = l0 + int32(104)
	v52 = F___pthread_mutex_lock(m, v50)
	mBase = m.M
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	if v53 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v510 = int32(1)
	goto L1
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v47
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 1))))
	if v74 != 0 {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4))) = v54 + int32(1)
	goto L19
L17:
	;
	goto L18
L18:
	;
	v70 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 1))) = uint8(v70)
	goto L15
L19:
	;
	v62 = F_pthread_cond_wait(m, l0+int32(128), v50)
	mBase = m.M
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	if v63 != 0 {
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4))) = v64 - int32(1)
	goto L18
L21:
	;
	goto L20
L22:
	;
	F__ZN11MDL_context13find_deadlockEv(m, l0)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L5
	} else {
		goto L31
	}
L23:
	;
	v91 = F___pthread_mutex_unlock(m, v50)
	mBase = m.M
	goto L22
L24:
	;
	v89 = F_pthread_cond_signal(m, l0+int32(128))
	mBase = m.M
	goto L23
L25:
	;
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	if v77 != 0 {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v78 = F___pthread_mutex_lock(m, v50)
	mBase = m.M
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	v81 = v79 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4))) = v81
	if v81 != 0 {
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L23
L29:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	if v83 == int32(0) {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L24
L31:
	;
	v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27398096, 0, 8)))
	if base.F64_lt(v95, l2) == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v152 = m.G0
	v153 = int32(16)
	v154 = v152 - v153
	m.G0 = v154
	v157 = F___clock_gettime(m, int32(0), v154)
	mBase = m.M
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
	v159 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4))))
	m.G0 = v154 + v153
	v166 = base.I64_div_u_s(v159, int64(1000))
	goto L38
L33:
	;
	v143 = int64(0)
	v144 = v4
	v145 = int32(0)
	goto L32
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v99)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 508, 4)))
	if v104 == int32(0) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v113 = m.G0
	v114 = int32(16)
	v115 = v113 - v114
	m.G0 = v115
	v118 = F___clock_gettime(m, int32(0), v115)
	mBase = m.M
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	v120 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))))
	m.G0 = v115 + v114
	v127 = base.I64_div_u_s(v120, int64(1000))
	goto L37
L37:
	;
	v131 = base.I64_trunc_sat_f64_u(base.F64_mul(v95, float64(1e+09))) + (v119*int64(1000000)+v127)*int64(1000)
	v132 = int64(1000000000)
	v133 = base.I64_div_u_s(v131, v132)
	v143 = v133
	v144 = base.I32_wrap_i64(v131 - v133*v132)
	v145 = int32(1)
	goto L32
L38:
	;
	v170 = base.I64_trunc_sat_f64_u(base.F64_mul(l2, float64(1e+09))) + (v158*int64(1000000)+v166)*int64(1000)
	v171 = int64(1000000000)
	v172 = base.I64_div_u_s(v170, v171)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 8))) = v172
	v176 = v170 - v172*v171
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = uint32(v176)
	v179 = v48 + int32(484)
	v181 = v48 + int32(396)
	v198 = v145
	goto L40
L39:
	;
	v411 = F___pthread_mutex_lock(m, v50)
	mBase = m.M
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	if v412 != 0 {
		goto L89
	} else {
		goto L90
	}
L40:
	;
	v207 = m.G0
	v208 = int32(16)
	v209 = v207 - v208
	m.G0 = v209
	v212 = F___clock_gettime(m, int32(0), v209)
	mBase = m.M
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 8)))
	v214 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 8, 4))))
	m.G0 = v209 + v208
	v221 = base.I64_div_u_s(v214, int64(1000))
	goto L43
L41:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v399 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	v404 = F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none(m, l0, v395, v25+int32(24), int32(1), v399*int32(12)+int32(18769424))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L5
	} else {
		goto L87
	}
L42:
	;
	goto L41
L43:
	;
	v225 = int64(1000000000)
	v226 = (v213*int64(1000000)+v221)*int64(1000) + v225
	v228 = base.I64_div_u_s(v226, v225)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8))) = v228
	v232 = v226 - v228*v225
	v233 = base.I32_wrap_i64(v232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v233
	if v198 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v265 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	v270 = F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none(m, l0, v261, v25+int32(8), int32(0), v265*int32(12)+int32(18769424))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L5
	} else {
		goto L55
	}
L45:
	;
	if base.Ui64(v172) < base.Ui64(v228) {
		goto L42
	} else {
		goto L52
	}
L46:
	;
	if v143 < v228 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v144
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8))) = v143
	v259 = int32(0)
	v260 = int32(1)
	goto L44
L48:
	;
	v238 = base.B2i32(v228 != v143)
	if base.B2i32(v238 == int32(0))&base.B2i32(v144 < v233) != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	if base.Ui64(v228) < base.Ui64(v143) {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	if v238|base.B2i32(v144 <= v233) == int32(0) {
		goto L45
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	v255 = int32(0)
	if v228 != v172 {
		v259 = v198
		v260 = v255
		goto L44
	} else {
		goto L53
	}
L53:
	;
	if base.Ui64(v176) < base.Ui64(v232) {
		goto L42
	} else {
		goto L54
	}
L54:
	;
	v259 = v198
	v260 = v255
	goto L44
L55:
	;
	if v270 != 0 {
		v406 = v270
		goto L39
	} else {
		goto L56
	}
L56:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 20, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32) int32)(m, v272)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L5
	} else {
		goto L57
	}
L57:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 632, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
	v280 = m.T0[v279].(func(*base.Module, int32, int32) int32)(m, v277, v47)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	if v280 == int32(0) {
		v198 = v259
		goto L40
	} else {
		goto L59
	}
L59:
	;
	v285 = F___pthread_mutex_lock(m, v181)
	mBase = m.M
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 72, 4)))
	if v286 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	if v179 != v305 {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 76, 4))) = v287 + int32(1)
	goto L64
L62:
	;
	goto L63
L63:
	;
	v303 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 80, 1))) = uint8(v303)
	goto L60
L64:
	;
	v295 = F_pthread_cond_wait(m, v48+int32(420), v181)
	mBase = m.M
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 72, 4)))
	if v296 != 0 {
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 76, 4))) = v297 - int32(1)
	goto L63
L66:
	;
	goto L65
L67:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 40, 4)))
	v311 = v305
	goto L70
L68:
	;
	goto L69
L69:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 80, 1))))
	if v376 != 0 {
		goto L81
	} else {
		goto L82
	}
L70:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 36, 4)))
	if v330 == v307 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L69
L72:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	if v351 != v179 {
		v311 = v351
		goto L70
	} else {
		goto L77
	}
L73:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 632, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 12, 4)))
	v337 = m.T0[v336].(func(*base.Module, int32, int32) int32)(m, v332, v311-int32(4))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L5
	} else {
		goto L74
	}
L74:
	;
	if v337 == int32(0) {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 96, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 36, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 96, 4)))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 100, 1))))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 24, 4)))
	v347 = m.T0[v346].(func(*base.Module, int32, int32, int32, int32) int32)(m, v341, v343, v344, v260)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L5
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	goto L71
L78:
	;
	v198 = v259
	goto L40
L79:
	;
	v393 = F___pthread_mutex_unlock(m, v181)
	mBase = m.M
	goto L78
L80:
	;
	v391 = F_pthread_cond_signal(m, v48+int32(420))
	mBase = m.M
	goto L79
L81:
	;
	v377 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 80, 1))) = uint8(v377)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 76, 4)))
	if v379 != 0 {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v380 = F___pthread_mutex_lock(m, v181)
	mBase = m.M
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 72, 4)))
	v383 = v381 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 72, 4))) = v383
	if v383 != 0 {
		goto L79
	} else {
		goto L85
	}
L84:
	;
	goto L79
L85:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 76, 4)))
	if v385 == int32(0) {
		goto L79
	} else {
		goto L86
	}
L86:
	;
	goto L80
L87:
	;
	v406 = v404
	goto L39
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 1))))
	if v434 != 0 {
		goto L98
	} else {
		goto L99
	}
L89:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4))) = v413 + int32(1)
	goto L92
L90:
	;
	goto L91
L91:
	;
	v429 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 1))) = uint8(v429)
	goto L88
L92:
	;
	v421 = F_pthread_cond_wait(m, l0+int32(128), v50)
	mBase = m.M
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	if v422 != 0 {
		goto L92
	} else {
		goto L94
	}
L93:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4))) = v423 - int32(1)
	goto L91
L94:
	;
	goto L93
L95:
	;
	if v406 != int32(1) {
		goto L105
	} else {
		goto L106
	}
L96:
	;
	v451 = F___pthread_mutex_unlock(m, v50)
	mBase = m.M
	goto L95
L97:
	;
	v449 = F_pthread_cond_signal(m, l0+int32(128))
	mBase = m.M
	goto L96
L98:
	;
	v435 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 1))) = uint8(v435)
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	if v437 != 0 {
		goto L97
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v438 = F___pthread_mutex_lock(m, v50)
	mBase = m.M
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4)))
	v441 = v439 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 4))) = v441
	if v441 != 0 {
		goto L96
	} else {
		goto L102
	}
L101:
	;
	goto L96
L102:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 76, 4)))
	if v443 == int32(0) {
		goto L96
	} else {
		goto L103
	}
L103:
	;
	goto L97
L104:
	;
	v510 = base.B2i32(v406 != int32(1))
	goto L1
L105:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket(m, v48, v454, int32(552), v47)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L5
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v485 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v488 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v492 = l0 + v489<<(uint(int32(2))%32)
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v493
	v496 = v492 + int32(84)
	if v493 != 0 {
		goto L120
	} else {
		goto L121
	}
L108:
	;
	v458 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v461 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	if v47 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 4, 4)))
	m.T0[v463].(func(*base.Module, int32))(m, v47)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L5
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	switch v406 - int32(2) {
	case 0:
		goto L115
	case 1:
		goto L114
	case 2:
		goto L113
	default:
		goto L104
	}
L112:
	;
	goto L111
L113:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 20, 4)))
	v481 = m.T0[v480].(func(*base.Module, int32) int32)(m, v478)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L5
	} else {
		goto L118
	}
L114:
	;
	v474 = int32(0)
	F_my_error(m, int32(1205), v474, v474)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L5
	} else {
		goto L117
	}
L115:
	;
	v469 = int32(0)
	F_my_error(m, int32(1213), v469, v469)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L5
	} else {
		goto L116
	}
L116:
	;
	goto L104
L117:
	;
	goto L104
L118:
	;
	F__ZN3THD17send_kill_messageEv(m, v481)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L5
	} else {
		goto L119
	}
L119:
	;
	goto L104
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 16, 4))) = v47 + int32(12)
	goto L122
L121:
	;
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v47
	goto L104
}
func F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	v2 = l1
	v8 = m.G0
	v10 = v8 - int32(432)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(-1)
	v18 = v10 + int32(37)
	goto L3
L1:
	;
	v46 = v10 + int32(36)
	v49 = v41 + (v46 ^ int32(-1))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))) = uint16(v49)
	goto L12
L2:
	;
	goto L1
L3:
	;
	v21 = v18
	v22 = l2
	v23 = int32(192)
	goto L6
L5:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v39)
	v41 = v30
	goto L2
L6:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v25)
	if v25 == int32(0) {
		v41 = v21
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v29 = int32(1)
	v30 = v21 + v29
	v34 = v23 - v29
	if v34 != 0 {
		v21 = v30
		v22 = v22 + v29
		v23 = v34
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v83 = int32(1)
	v84 = v78 - v46 + v83
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v84)
	v91 = F_my_hash_sort(m, int32(18521900), v18, v84&int32(65535)-v83)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L19
	} else {
		goto L20
	}
L11:
	;
	goto L10
L12:
	;
	v58 = v46 + v49&int32(65535) + int32(2)
	v59 = l3
	v60 = int32(192)
	goto L15
L14:
	;
	v76 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v76)
	v78 = v67
	goto L11
L15:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v62)
	if v62 == int32(0) {
		v78 = v58
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v66 = int32(1)
	v67 = v58 + v66
	v71 = v60 - v66
	if v71 != 0 {
		v58 = v67
		v59 = v59 + v66
		v60 = v71
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 428, 4))) = int32(3640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 424, 4))) = int32(8704311)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v91
	v109 = F__ZN11MDL_context11find_ticketEP11MDL_requestP17enum_mdl_duration(m, l0, v10+int32(8), v10+int32(4))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	m.G0 = v10 + int32(432)
	return base.B2i32(v109 != int32(0))
}
func F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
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
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v433 int32
	_ = v433
	v11 = m.G0
	v13 = v11 - int32(432)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 632, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(432)
	return v433
L2:
	;
	return int32(0)
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v26 = int32(1)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v25<<(uint(v26)%32))), 0, 2))))
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+l2<<(uint(v26)%32))), 0, 2))))
	if (v29^int32(-1))&v35 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 1))))
	if v41 != 0 {
		v433 = int32(0)
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v44 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(32), 4)))))
	if v44 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L6
L8:
	;
	v45 = F___pthread_mutex_lock(m, v44)
	mBase = m.M
	v47 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(32), 4)))))
	if v47 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	if v53 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = l2
	v49 = F___pthread_mutex_unlock(m, v44)
	mBase = m.M
	v433 = int32(0)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v51 = F___pthread_mutex_unlock(m, v44)
	mBase = m.M
	goto L10
L14:
	;
	base.MemoryCopy(m, v13+int32(36), v52+int32(8), v53)
	goto L16
L15:
	;
	goto L16
L16:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v53)
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 30, 2))) = uint16(v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l2
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 428, 4))) = int32(3214)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 424, 4))) = int32(8704311)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(0)
	v70 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v63
	v76 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l0, v13+int32(8), l3)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	if v76 != 0 {
		v433 = v70
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	v88 = l0 + int32(84)
	goto L21
L19:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v292 = v284 + int32(396)
	F_rw_pr_wrlock(m, v292)
	mBase = m.M
	goto L58
L20:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v127 = int32(0)
	v133 = v126 + int32(396)
	F_rw_pr_wrlock(m, v133)
	mBase = m.M
	if v81 == v127 {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v92 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v103 = v80
	goto L27
L23:
	;
	goto L22
L24:
	;
	if v92 == v16 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v92 != v81 {
		v88 = v92 + int32(12)
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L20
L27:
	;
	if v103 == int32(0) {
		goto L19
	} else {
		goto L29
	}
L28:
	;
	goto L20
L29:
	;
	if v103 == v15 {
		goto L19
	} else {
		goto L30
	}
L30:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	if base.B2i32(v103 == v81) == int32(0) {
		v103 = v113
		goto L27
	} else {
		goto L31
	}
L31:
	;
	goto L28
L32:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 12, 4)))
	if v272 != 0 {
		goto L52
	} else {
		goto L53
	}
L33:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = v223
	v228 = v126 + int32(496)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v232 = v228 + v229<<(uint(int32(2))%32)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v235 = v233 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v235
	v238 = l1 + int32(4)
	if v235 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L34:
	;
	v138 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v81, int32(32), 4)))))
	if v138 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v139 = F___pthread_mutex_lock(m, v138)
	mBase = m.M
	v141 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v81, int32(32), 4)))))
	if v141 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 628, 2))))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4)))
	if int32(base.Ui32(v148)>>(uint(v149)%32))&int32(1) != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v142
	v146 = F___pthread_mutex_unlock(m, v138)
	mBase = m.M
	goto L33
L39:
	;
	goto L40
L40:
	;
	v147 = F___pthread_mutex_unlock(m, v138)
	mBase = m.M
	goto L37
L41:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4))) = v196
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4)))
	v203 = v126 + v200<<(uint(int32(2))%32)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 496, 4)))
	v206 = v204 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 496, 4))) = v206
	if v206 != 0 {
		goto L33
	} else {
		goto L48
	}
L42:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 624, 4)))
	if v153 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751220, 0, 4)))
	if v157 == int32(0) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v165 = int32(0)
	v167 = v127
	goto L45
L45:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 624, 4)))
	v171 = v170 + v165
	v172 = F___pthread_mutex_lock(m, v171)
	mBase = m.M
	v174 = v171 + int32(36)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v176 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v175 - v176
	v179 = F___pthread_mutex_unlock(m, v171)
	mBase = m.M
	v183 = v167 + v176
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751220, 0, 4)))
	if base.Ui32(v183) < base.Ui32(v185) {
		v165 = v165 - int32(-64)
		v167 = v183
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L41
L47:
	;
	goto L46
L48:
	;
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 492, 2))))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4)))
	v212 = v208 & base.I32_rotl(int32(-2), v210)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 492, 2))) = uint16(v212)
	goto L33
L49:
	;
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 492, 2))))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v245 = v241 & base.I32_rotl(int32(-2), v243)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 492, 2))) = uint16(v245)
	goto L51
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = l2
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 488, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v126 + int32(484)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v248
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 492, 2))))
	v256 = int32(1)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v259 = v255 | v256<<(uint(v257)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 492, 2))) = uint16(v259)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v264 = v228 + v261<<(uint(int32(2))%32)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = v265 + v256
	F_rw_pr_unlock(m, v133)
	mBase = m.M
	goto L32
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v271
	goto L54
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = v272
	v275 = int32(0)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	if v276 == v275 {
		v433 = v275
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	m.T0[v280].(func(*base.Module, int32))(m, v276)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L2
	} else {
		goto L56
	}
L56:
	;
	v433 = v275
	goto L1
L57:
	;
	v433 = int32(0)
	goto L1
L58:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4))) = v382
	v387 = v284 + int32(496)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v391 = v387 + v388<<(uint(int32(2))%32)
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
	v394 = v392 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4))) = v394
	v397 = l1 + int32(4)
	if v394 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 492, 2))))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v404 = v400 & base.I32_rotl(int32(-2), v402)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 492, 2))) = uint16(v404)
	goto L76
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = l2
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 488, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v284 + int32(484)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v407
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 492, 2))))
	v415 = int32(1)
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v418 = v414 | v415<<(uint(v416)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 492, 2))) = uint16(v418)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v423 = v387 + v420<<(uint(int32(2))%32)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4))) = v424 + v415
	F_rw_pr_unlock(m, v292)
	mBase = m.M
	goto L57
}
func F__ZN11MDL_context21try_acquire_lock_implEP11MDL_requestPP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int64
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v189 int32
	_ = v189
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v4
	v18 = F__ZN11MDL_context11find_ticketEP11MDL_requestP17enum_mdl_duration(m, l0, l1, v12+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v189
L2:
	;
	return int32(0)
L3:
	;
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v18
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if base.B2i32(v23 == v24)&base.B2i32(v23 != int32(2)) != 0 {
		v189 = v4
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v36 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v29 = F__ZN11MDL_context12clone_ticketEP11MDL_request(m, l0, l1)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if v29 == int32(0) {
		v189 = v4
		goto L1
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
	v189 = int32(1)
	goto L1
L10:
	;
	v189 = int32(1)
	goto L1
L11:
	;
	v40 = F_lf_pinbox_get_pins(m, int32(27751248))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L2
	} else {
		goto L14
	}
L12:
	;
	v45 = v36
	goto L13
L13:
	;
	v48 = F__ZnwmRKSt9nothrow_t(m, int32(56), int32(16489012))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L2
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v40
	if v40 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v45 = v40
	goto L13
L16:
	;
	if v48 == int32(0) {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4))) = int32(0)
	v54 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 8))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(16943848)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 8))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4))) = l0
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4))) = v61
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407273, 0, 1))))
	if v64 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v70 = m.G0
	v71 = int32(16)
	v72 = v70 - v71
	m.G0 = v72
	v75 = F___clock_gettime(m, int32(1), v72)
	mBase = m.M
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v77 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))))
	m.G0 = v72 + v71
	goto L21
L19:
	;
	v88 = v45
	goto L20
L20:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	if v89 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v85 = base.I64_div_u_s(v77+v76*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 8))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v88 = v87
	goto L20
L22:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	m.T0[v172].(func(*base.Module, int32))(m, v48)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L2
	} else {
		goto L46
	}
L23:
	;
	switch v134 - int32(1) {
	case 0:
		goto L41
	case 1:
		goto L40
	case 2:
		goto L39
	default:
		goto L22
	}
L24:
	;
	v93 = l1 + int32(20)
	goto L27
L25:
	;
	goto L26
L26:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751348, 0, 4)))
	v127 = F__ZN8MDL_lock16try_acquire_lockEP10MDL_ticketb(m, v124, v48, base.B2i32(l2 != int32(0)))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L2
	} else {
		goto L37
	}
L27:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
	v105 = F_lf_hash_search(m, int32(27751228), v88, l1+int32(28), v104)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L2
	} else {
		goto L29
	}
L28:
	;
	v134 = v116
	goto L23
L29:
	;
	if v105 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v110 = F_lf_hash_insert(m, int32(27751228), v88, v93)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L2
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v116 = F__ZN8MDL_lock16try_acquire_lockEP10MDL_ticketb(m, v105, v48, base.B2i32(l2 != int32(0)))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L35
	}
L33:
	;
	if v110 != int32(-1) {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	goto L22
L35:
	;
	v118 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v88, int32(8), 4))), uint32(v118))
	if v116 == v118 {
		goto L27
	} else {
		goto L36
	}
L36:
	;
	goto L28
L37:
	;
	v134 = v127
	goto L23
L38:
	;
	v189 = int32(0)
	goto L1
L39:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	m.T0[v156].(func(*base.Module, int32))(m, v48)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L2
	} else {
		goto L45
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v48
	goto L38
L41:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v143 = l0 + v140<<(uint(int32(2))%32)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v144
	v147 = v143 + int32(84)
	if v144 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4))) = v48 + int32(12)
	goto L44
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v48
	goto L38
L45:
	;
	goto L38
L46:
	;
	goto L10
}
