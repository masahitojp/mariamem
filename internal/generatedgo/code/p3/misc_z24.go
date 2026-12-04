package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z24default_regex_flags_pcreP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1984, 8)))
	if v8&int64(16) != int64(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633952, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v14
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1105), int32(8854843), v6)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			m.G0 = v6 + int32(16)
			v26 = base.I32_wrap_i64(v8)
			v28 = v26 << (uint(int32(5)) % 32)
			return v28&int32(224) | v26<<(uint(int32(21))%32)&int32(16777216) | v28&int32(1024) | v26<<(uint(int32(12))%32)&int32(262144)
		}
	} else {
		m.G0 = v6 + int32(16)
		v26 = base.I32_wrap_i64(v8)
		v28 = v26 << (uint(int32(5)) % 32)
		return v28&int32(224) | v26<<(uint(int32(21))%32)&int32(16777216) | v28&int32(1024) | v26<<(uint(int32(12))%32)&int32(262144)
	}
}
func F__Z24ha_initialize_handlertonPv(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v79 int32
	_ = v79
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v87 int32
	_ = v87
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v95 int32
	_ = v95
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v103 int32
	_ = v103
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v111 int32
	_ = v111
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v119 int32
	_ = v119
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v127 int32
	_ = v127
	var v128, v128__h uint64
	_, _ = v128, v128__h
	var v135 int32
	_ = v135
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v143 int32
	_ = v143
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v151 int32
	_ = v151
	var v152, v152__h uint64
	_, _ = v152, v152__h
	var v159 int32
	_ = v159
	var v160, v160__h uint64
	_, _ = v160, v160__h
	var v167 int32
	_ = v167
	var v168, v168__h uint64
	_, _ = v168, v168__h
	var v175 int32
	_ = v175
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v183 int32
	_ = v183
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v191 int32
	_ = v191
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v199 int32
	_ = v199
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v207 int32
	_ = v207
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v215 int32
	_ = v215
	var v216, v216__h uint64
	_, _ = v216, v216__h
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v229 int32
	_ = v229
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v232 int32
	_ = v232
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v239, v239__h uint64
	_, _ = v239, v239__h
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 float64
	_ = v309
	var v312 float64
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 float64
	_ = v316
	var v319 float64
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 float64
	_ = v323
	var v326 float64
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 float64
	_ = v330
	var v333 float64
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 float64
	_ = v337
	var v340 float64
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 float64
	_ = v344
	var v347 float64
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 float64
	_ = v351
	var v354 float64
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 float64
	_ = v358
	var v361 float64
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 float64
	_ = v365
	var v368 float64
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 float64
	_ = v372
	var v375 float64
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 float64
	_ = v379
	var v382 float64
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 float64
	_ = v386
	var v389 float64
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 float64
	_ = v393
	var v396 float64
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v494 int32
	_ = v494
	v4, v4__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(128)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414824, 0, 4)))
	v17 = F_my_malloc(m, int32(316), int32(48))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(128)
	return v494
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v494 = v487
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v23
	F__Z15sql_print_errorPKcz(m, int32(8840270), v11)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 280, 4))) = int32(3287)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4))) = int32(27461088)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 4))) = int32(3288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v17
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
	if v39 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v487 = int32(1)
	goto L2
L9:
	;
	F_my_free(m, v17)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L3
	} else {
		goto L173
	}
L10:
	;
	v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 280, 4)))
	if v43 != int32(3287) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v40 != 0 {
		v481 = v40
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 284, 4)))
	if v51 != 0 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 276, 4)))
	if v46 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v48 != 0 {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 280, 4))) = int32(0)
	goto L15
L20:
	;
	goto L19
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
	if base.Ui32(int32(-126)) <= base.Ui32(v61-int32(127)) {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 276, 4)))
	if v52 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v58 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v59 = int32(3289)
	goto L26
L25:
	;
	v59 = int32(3286)
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 284, 4))) = v59
	goto L21
L27:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 28, 4)))
	if v475 == int32(0) {
		v481 = v470
		goto L9
	} else {
		goto L171
	}
L28:
	;
	v468 = F___pthread_mutex_unlock(m, int32(27406752))
	mBase = m.M
	v470 = int32(0)
	goto L27
L29:
	;
	F__Z17sql_print_warningPKcz(m, int32(8914903), int32(0))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L3
	} else {
		goto L170
	}
L30:
	;
	v277 = F__Z29setup_transaction_participantPv(m, l0)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L3
	} else {
		goto L102
	}
L31:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(int32(2))%32))), 27460560, 4)))
	if v68 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v72 = int32(0)
	v73, v73__h = base.Simd_p_v128_load(m, int32(27460740), v72)
	if base.Simd_p_i32x4_all_true(v73, v73__h) == v72 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	goto L33
L35:
	;
	if v61 != 0 {
		goto L98
	} else {
		goto L99
	}
L36:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461060, 0, 4)))
	if v251 == int32(0) {
		v260 = int32(125)
		goto L35
	} else {
		goto L96
	}
L37:
	;
	v232 = int32(31)
	v239, v239__h = base.Simd_p_fx542(m, 0x300000004, 0x100000002, v4, v4__h, v230, v230__h)
	__sv1, __sv1__h = base.Simd_p_fx13(m, base.Simd_p_i32x4_extract_lane(v239, v239__h, int32(1)), v239, v239__h)
	v260 = v229 - base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0)) + int32(49)
	goto L35
L38:
	;
	v229 = int32(0)
	v230, v230__h = base.Simd_p_i32x4_eq(v73, v73__h, v4, v4__h)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v79 = int32(0)
	v80, v80__h = base.Simd_p_v128_load(m, int32(27460756), v79)
	if base.Simd_p_i32x4_all_true(v80, v80__h) == v79 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v229 = int32(4)
	v230, v230__h = base.Simd_p_i32x4_eq(v80, v80__h, v4, v4__h)
	goto L37
L42:
	;
	goto L43
L43:
	;
	v87 = int32(0)
	v88, v88__h = base.Simd_p_v128_load(m, int32(27460772), v87)
	if base.Simd_p_i32x4_all_true(v88, v88__h) == v87 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v229 = int32(8)
	v230, v230__h = base.Simd_p_i32x4_eq(v88, v88__h, v4, v4__h)
	goto L37
L45:
	;
	goto L46
L46:
	;
	v95 = int32(0)
	v96, v96__h = base.Simd_p_v128_load(m, int32(27460788), v95)
	if base.Simd_p_i32x4_all_true(v96, v96__h) == v95 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v229 = int32(12)
	v230, v230__h = base.Simd_p_i32x4_eq(v96, v96__h, v4, v4__h)
	goto L37
L48:
	;
	goto L49
L49:
	;
	v103 = int32(0)
	v104, v104__h = base.Simd_p_v128_load(m, int32(27460804), v103)
	if base.Simd_p_i32x4_all_true(v104, v104__h) == v103 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v229 = int32(16)
	v230, v230__h = base.Simd_p_i32x4_eq(v104, v104__h, v4, v4__h)
	goto L37
L51:
	;
	goto L52
L52:
	;
	v111 = int32(0)
	v112, v112__h = base.Simd_p_v128_load(m, int32(27460820), v111)
	if base.Simd_p_i32x4_all_true(v112, v112__h) == v111 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v229 = int32(20)
	v230, v230__h = base.Simd_p_i32x4_eq(v112, v112__h, v4, v4__h)
	goto L37
L54:
	;
	goto L55
L55:
	;
	v119 = int32(0)
	v120, v120__h = base.Simd_p_v128_load(m, int32(27460836), v119)
	if base.Simd_p_i32x4_all_true(v120, v120__h) == v119 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v229 = int32(24)
	v230, v230__h = base.Simd_p_i32x4_eq(v120, v120__h, v4, v4__h)
	goto L37
L57:
	;
	goto L58
L58:
	;
	v127 = int32(0)
	v128, v128__h = base.Simd_p_v128_load(m, int32(27460852), v127)
	if base.Simd_p_i32x4_all_true(v128, v128__h) == v127 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v229 = int32(28)
	v230, v230__h = base.Simd_p_i32x4_eq(v128, v128__h, v4, v4__h)
	goto L37
L60:
	;
	goto L61
L61:
	;
	v135 = int32(0)
	v136, v136__h = base.Simd_p_v128_load(m, int32(27460868), v135)
	if base.Simd_p_i32x4_all_true(v136, v136__h) == v135 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v229 = int32(32)
	v230, v230__h = base.Simd_p_i32x4_eq(v136, v136__h, v4, v4__h)
	goto L37
L63:
	;
	goto L64
L64:
	;
	v143 = int32(0)
	v144, v144__h = base.Simd_p_v128_load(m, int32(27460884), v143)
	if base.Simd_p_i32x4_all_true(v144, v144__h) == v143 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v229 = int32(36)
	v230, v230__h = base.Simd_p_i32x4_eq(v144, v144__h, v4, v4__h)
	goto L37
L66:
	;
	goto L67
L67:
	;
	v151 = int32(0)
	v152, v152__h = base.Simd_p_v128_load(m, int32(27460900), v151)
	if base.Simd_p_i32x4_all_true(v152, v152__h) == v151 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v229 = int32(40)
	v230, v230__h = base.Simd_p_i32x4_eq(v152, v152__h, v4, v4__h)
	goto L37
L69:
	;
	goto L70
L70:
	;
	v159 = int32(0)
	v160, v160__h = base.Simd_p_v128_load(m, int32(27460916), v159)
	if base.Simd_p_i32x4_all_true(v160, v160__h) == v159 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v229 = int32(44)
	v230, v230__h = base.Simd_p_i32x4_eq(v160, v160__h, v4, v4__h)
	goto L37
L72:
	;
	goto L73
L73:
	;
	v167 = int32(0)
	v168, v168__h = base.Simd_p_v128_load(m, int32(27460932), v167)
	if base.Simd_p_i32x4_all_true(v168, v168__h) == v167 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v229 = int32(48)
	v230, v230__h = base.Simd_p_i32x4_eq(v168, v168__h, v4, v4__h)
	goto L37
L75:
	;
	goto L76
L76:
	;
	v175 = int32(0)
	v176, v176__h = base.Simd_p_v128_load(m, int32(27460948), v175)
	if base.Simd_p_i32x4_all_true(v176, v176__h) == v175 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v229 = int32(52)
	v230, v230__h = base.Simd_p_i32x4_eq(v176, v176__h, v4, v4__h)
	goto L37
L78:
	;
	goto L79
L79:
	;
	v183 = int32(0)
	v184, v184__h = base.Simd_p_v128_load(m, int32(27460964), v183)
	if base.Simd_p_i32x4_all_true(v184, v184__h) == v183 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v229 = int32(56)
	v230, v230__h = base.Simd_p_i32x4_eq(v184, v184__h, v4, v4__h)
	goto L37
L81:
	;
	goto L82
L82:
	;
	v191 = int32(0)
	v192, v192__h = base.Simd_p_v128_load(m, int32(27460980), v191)
	if base.Simd_p_i32x4_all_true(v192, v192__h) == v191 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v229 = int32(60)
	v230, v230__h = base.Simd_p_i32x4_eq(v192, v192__h, v4, v4__h)
	goto L37
L84:
	;
	goto L85
L85:
	;
	v199 = int32(0)
	v200, v200__h = base.Simd_p_v128_load(m, int32(27460996), v199)
	if base.Simd_p_i32x4_all_true(v200, v200__h) == v199 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v229 = int32(64)
	v230, v230__h = base.Simd_p_i32x4_eq(v200, v200__h, v4, v4__h)
	goto L37
L87:
	;
	goto L88
L88:
	;
	v207 = int32(0)
	v208, v208__h = base.Simd_p_v128_load(m, int32(27461012), v207)
	if base.Simd_p_i32x4_all_true(v208, v208__h) == v207 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v229 = int32(68)
	v230, v230__h = base.Simd_p_i32x4_eq(v208, v208__h, v4, v4__h)
	goto L37
L90:
	;
	goto L91
L91:
	;
	v215 = int32(0)
	v216, v216__h = base.Simd_p_v128_load(m, int32(27461028), v215)
	if base.Simd_p_i32x4_all_true(v216, v216__h) == v215 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v229 = int32(72)
	v230, v230__h = base.Simd_p_i32x4_eq(v216, v216__h, v4, v4__h)
	goto L37
L93:
	;
	goto L94
L94:
	;
	v224, v224__h = base.Simd_p_v128_load(m, int32(27461044), int32(0))
	if base.Simd_p_i32x4_all_true(v224, v224__h) != 0 {
		goto L36
	} else {
		goto L95
	}
L95:
	;
	v229 = int32(76)
	v230, v230__h = base.Simd_p_i32x4_eq(v224, v224__h, v4, v4__h)
	goto L37
L96:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461064, 0, 4)))
	if v255 != 0 {
		goto L29
	} else {
		goto L97
	}
L97:
	;
	v260 = int32(126)
	goto L35
L98:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v262
	F__Z17sql_print_warningPKcz(m, int32(8857171), v11+int32(16))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L3
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v260
	goto L30
L101:
	;
	goto L100
L102:
	;
	if v277 != 0 {
		v470 = int32(1)
		goto L27
	} else {
		goto L103
	}
L103:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279<<(uint(int32(2))%32))), 27460560, 4))) = v17
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))))
	if v283&int32(8) != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4)))
	v421 = F__Z28resolve_sysvar_table_optionsP25st_ha_create_table_option(m, v420)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L3
	} else {
		goto L155
	}
L105:
	;
	v403 = v279
	goto L107
L106:
	;
	base.MemoryCopy(m, v11+int32(24), int32(18586320), int32(104))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291<<(uint(int32(2))%32))), 27460256, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 4)))
	if v295 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v405 = v403 - int32(6)
	if base.Ui32(int32(38)) < base.Ui32(v405) {
		goto L104
	} else {
		goto L153
	}
L108:
	;
	m.T0[v295].(func(*base.Module, int32))(m, v11+int32(24))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L3
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v301 = F___pthread_mutex_lock(m, int32(27406752))
	mBase = m.M
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
	v304 = F__Z29get_or_create_optimizer_costsPKcm(m, v302, v303)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L3
	} else {
		goto L112
	}
L111:
	;
	goto L110
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4))) = v304
	if v304 == int32(0) {
		goto L28
	} else {
		goto L113
	}
L113:
	;
	v309 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8)))
	if base.F64_eq(v309, float64(-1)) != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v312 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 8))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v315 = v314
	goto L116
L115:
	;
	v315 = v304
	goto L116
L116:
	;
	v316 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 8)))
	if base.F64_eq(v316, float64(-1)) != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v319 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 8))) = v319
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v322 = v321
	goto L119
L118:
	;
	v322 = v315
	goto L119
L119:
	;
	v323 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 8)))
	if base.F64_eq(v323, float64(-1)) != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v326 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 8))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v329 = v328
	goto L122
L121:
	;
	v329 = v322
	goto L122
L122:
	;
	v330 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 8)))
	if base.F64_eq(v330, float64(-1)) != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 24, 8))) = v333
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v336 = v335
	goto L125
L124:
	;
	v336 = v329
	goto L125
L125:
	;
	v337 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 32, 8)))
	if base.F64_eq(v337, float64(-1)) != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v340 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 32, 8))) = v340
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v343 = v342
	goto L128
L127:
	;
	v343 = v336
	goto L128
L128:
	;
	v344 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 40, 8)))
	if base.F64_eq(v344, float64(-1)) != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v347 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 40, 8))) = v347
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v350 = v349
	goto L131
L130:
	;
	v350 = v343
	goto L131
L131:
	;
	v351 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 48, 8)))
	if base.F64_eq(v351, float64(-1)) != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v354 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 48, 8))) = v354
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v357 = v356
	goto L134
L133:
	;
	v357 = v350
	goto L134
L134:
	;
	v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 56, 8)))
	if base.F64_eq(v358, float64(-1)) != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v361 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 56, 8))) = v361
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v364 = v363
	goto L137
L136:
	;
	v364 = v357
	goto L137
L137:
	;
	v365 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 64, 8)))
	if base.F64_eq(v365, float64(-1)) != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v368 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 64, 8))) = v368
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v371 = v370
	goto L140
L139:
	;
	v371 = v364
	goto L140
L140:
	;
	v372 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 72, 8)))
	if base.F64_eq(v372, float64(-1)) != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v375 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 72, 8))) = v375
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v378 = v377
	goto L143
L142:
	;
	v378 = v371
	goto L143
L143:
	;
	v379 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 80, 8)))
	if base.F64_eq(v379, float64(-1)) != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v382 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 80, 8))) = v382
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v385 = v384
	goto L146
L145:
	;
	v385 = v378
	goto L146
L146:
	;
	v386 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 88, 8)))
	if base.F64_eq(v386, float64(-1)) != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v389 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 88, 8))) = v389
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	v392 = v391
	goto L149
L148:
	;
	v392 = v385
	goto L149
L149:
	;
	v393 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 96, 8)))
	if base.F64_eq(v393, float64(-1)) != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v396 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 96, 8))) = v396
	goto L152
L151:
	;
	goto L152
L152:
	;
	v399 = F___pthread_mutex_unlock(m, int32(27406752))
	mBase = m.M
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
	v403 = v400
	goto L107
L153:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(274877923337))>>(uint(base.I64_extend_i32_u(v405))%64)))&int32(1) == int32(0) {
		goto L104
	} else {
		goto L154
	}
L154:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405<<(uint(int32(2))%32))), 16073740, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = v17
	goto L104
L155:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4)))
	v424 = F__Z28resolve_sysvar_table_optionsP25st_ha_create_table_option(m, v423)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L3
	} else {
		goto L156
	}
L156:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4)))
	v427 = F__Z28resolve_sysvar_table_optionsP25st_ha_create_table_option(m, v426)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L3
	} else {
		goto L157
	}
L157:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 284, 4)))
	if v429 == int32(3286) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v435 = base.AtomicRmwAdd32(m, int32(0), int32(27461076), int32(1))
	goto L160
L159:
	;
	goto L160
L160:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 280, 4)))
	if v436 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 276, 4)))
	if v447 != 0 {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 100, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	if v440 == int32(0) {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v446 = base.AtomicRmwAdd32(m, int32(0), int32(27461080), int32(1))
	goto L161
L164:
	;
	v451 = base.AtomicRmwAdd32(m, int32(0), int32(27461084), int32(1))
	goto L166
L165:
	;
	goto L166
L166:
	;
	v452 = int32(0)
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27461092, 0, 1))))
	if v454 == v452 {
		v494 = v452
		goto L1
	} else {
		goto L167
	}
L167:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 4)))
	if v457 == int32(0) {
		v494 = v452
		goto L1
	} else {
		goto L168
	}
L168:
	;
	v460 = m.T0[v457].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L3
	} else {
		goto L169
	}
L169:
	;
	v494 = v460
	goto L1
L170:
	;
	v470 = int32(1)
	goto L27
L171:
	;
	v479 = m.T0[v475].(func(*base.Module, int32) int32)(m, int32(0))
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L3
	} else {
		goto L172
	}
L172:
	;
	v481 = v470
	goto L9
L173:
	;
	v487 = v481
	goto L2
}
func F__Z24my_time_packed_to_binaryxPhj(m *base.Module, l0 int64, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v97 int32
	_ = v97
	if base.Ui32(l2) <= base.Ui32(int32(6)) {
		v8 = int32(1) << (uint(l2) % 32)
		if v8&int32(6) != 0 {
			v31 = int64(base.Ui64(l0) >> (uint(int64(32)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v31)
			v34 = int64(base.Ui64(l0) >> (uint(int64(24)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v34)
			v37 = base.I64_rem_s(l0, int64(16777216))
			v40 = base.I32_div_s(base.I32_wrap_i64(v37), int32(10000))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v40)
			v46 = base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(40))%64))) ^ int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v46)
			return
		} else {
			if v8&int32(24) != 0 {
				v49 = int64(base.Ui64(l0) >> (uint(int64(32)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v49)
				v52 = int64(base.Ui64(l0) >> (uint(int64(24)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v52)
				v55 = base.I64_rem_s(l0, int64(16777216))
				v58 = base.I32_div_s(base.I32_wrap_i64(v55), int32(100))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v58)
				v64 = base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(40))%64))) ^ int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v64)
				v67 = int32(base.Ui32(v58) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v67)
				return
			} else {
				if int32(1)<<(uint(l2)%32)&int32(96) != 0 {
					v69 = base.I32_wrap_i64(l0)
					v70 = int32(8)
					v76 = v69<<(uint(v70)%32) | int32(base.Ui32(v69&int32(65280))>>(uint(v70)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v76)
					v97 = int32(0)
					__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l0) >> (uint(int64(40)) % 64))))
					__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64))))
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v69)>>(uint(int32(24))%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v69)>>(uint(int32(16))%32)))
					__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
					base.Simd_p_v128_store32_lane(m, l1, v97, v97, __sv1, __sv1__h)
					return
				} else {
					v19 = int64(base.Ui64(l0) >> (uint(int64(32)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v19)
					v22 = int64(base.Ui64(l0) >> (uint(int64(24)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v22)
					v28 = base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(40))%64))) ^ int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v28)
					return
				}
			}
		}
	} else {
		v19 = int64(base.Ui64(l0) >> (uint(int64(32)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v19)
		v22 = int64(base.Ui64(l0) >> (uint(int64(24)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v22)
		v28 = base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(40))%64))) ^ int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v28)
		return
	}
}
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int64
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10640, 4)))
	if v4 != 0 {
		v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10648, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8))) = v5 + (l1 - v6)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10640, 4))) = int32(0)
	} else {
	}
	return
}
func F__Z24show_tc_active_instancesP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(2)
	v10 = int32(0)
	v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18770620), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11
	return v10
}
func F__Z24sub_select_postjoin_aggrP4JOINP13st_join_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 660, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10404, 4)))
	if v8 != 0 {
		v10 = v7 + int32(5244)
		v11 = F___pthread_mutex_lock(m, v10)
		mBase = m.M
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10408, 4)))
		if v13 != 0 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v30 = v14
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10404, 4)))
			switch v16 - int32(4) {
			case 0, 1:
				v30 = int32(1317)
			default:
				v28 = int32(0)
				v30 = v28
			case 4, 5:
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10446, 1))))
				if v22 != 0 {
					v23 = int32(4192)
				} else {
					v23 = int32(1969)
				}
				v30 = v23
			case 6:
				v30 = int32(4052)
			case 8, 9, 10, 11:
				v28 = int32(1927)
				v30 = v28
			case 12, 13:
				v30 = int32(1053)
			case 14, 15:
				v30 = int32(1159)
			}
		}
		if v30 != 0 {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10408, 4)))
			if v31 != 0 {
				v49 = v31 + int32(4)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2516, 4)))
				v35 = int32(1000)
				v38 = base.I32_div_s(v30-v35, v35)
				v39 = int32(2)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v38<<(uint(v39)%32))), 0, 4)))
				v44 = base.I32_rem_s(v30, v35)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v44<<(uint(v39)%32))), 0, 4)))
				v49 = v48
			}
			F_my_message(m, v30, v49, int32(0))
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				v56 = F___pthread_mutex_unlock(m, v10)
				mBase = m.M
				return int32(-2)
			}
		} else {
			v56 = F___pthread_mutex_unlock(m, v10)
			mBase = m.M
			return int32(-2)
		}
	} else {
		if l2 != 0 {
			v59 = F__ZN7AGGR_OP8end_sendEv(m, v6)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return int32(0)
			} else {
				if v59 < int32(0) {
					v107 = v59
					return v107
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
					if v63 != 0 {
						if base.Ui32(v63) < base.Ui32(l1) {
						} else {
							v68 = l1
							for {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 506, 1))) = uint8(v71)
								v74 = v68 + int32(824)
								if base.Ui32(v74) <= base.Ui32(v63) {
									v68 = v74
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v77 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 506, 1))) = uint8(v77)
					}
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
					v88 = m.T0[v87].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+int32(824), int32(1))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return int32(0)
					} else {
						return v88
					}
				}
			}
		} else {
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 404, 4)))
			if v94 == int32(0) {
				v98 = F__ZN7AGGR_OP17prepare_tmp_tableEv(m, v6)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return int32(0)
				} else {
					if v98 != 0 {
						v107 = int32(-1)
						return v107
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
						v101 = v100
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 664, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
						v105 = m.T0[v104].(func(*base.Module, int32, int32, int32) int32)(m, v102, v101, int32(0))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v107 = v105
							return v107
						}
					}
				}
			} else {
				v101 = v91
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 664, 4)))
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
				v105 = m.T0[v104].(func(*base.Module, int32, int32, int32) int32)(m, v102, v101, int32(0))
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					v107 = v105
					return v107
				}
			}
		}
	}
}
func F__Z24thd_get_query_start_dataP3THDPc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v24 int64
	_ = v24
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int64
	_ = v151
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(144)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16040584)
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v24
	v26, v26__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v9, int32(40), v26, v26__h)
	base.Simd_p_v128_store(m, v9, int32(56), v26, v26__h)
	base.Simd_p_v128_store(m, v9, int32(72), v26, v26__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 103, 1))) = uint8(v3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 102, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(26)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 89, 1))) = uint8(v3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 1))) = uint8(v3)
	base.Simd_p_v128_store(m, v9, int32(116), v26, v26__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = int64(4607182418800017408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = int32(161)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16946888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16050040)
	v76 = int32(6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 2))) = uint16(v76)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v78 | int32(4)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
	v84 = m.G0
	v86 = v84 - int32(32)
	m.G0 = v86
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v88 != 0 {
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
		v94 = v89
	} else {
		v90 = m.G1
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(372))), 0, 4)))
		v94 = v93
	}
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 1884, 1))))
	if v97&int32(4) != 0 {
		v100 = int32(64)
	} else {
		v100 = int32(32)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v83
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = base.I64_extend_i32_s(v82)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 304, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		return
	} else {
		if v100 != int32(64) {
			if v100 != int32(32) {
				if v100 != 0 {
				} else {
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v106)<<(uint(int32(3))%32))), 18550368, 4)))
					v117 = base.I32_rem_s(v83, v116)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v83 - v117
				}
			} else {
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v106)<<(uint(int32(3))%32))), 18550368, 4)))
				v125 = base.I32_rem_s(v83, v124)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v83 - v125
			}
		} else {
			v129 = v86 + int32(8)
			v131 = v86 + int32(28)
			if v106 == int32(6) {
			} else {
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106<<(uint(int32(2))%32))), 16951952, 4)))
				v143 = base.I32_div_u_s(v139+int32(500), int32(1000))
				v144 = v136 + v143
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v144
				if base.Ui32(v144) < base.Ui32(int32(1000000)) {
				} else {
					v149 = base.I32_rem_u_s(v144, int32(1000000))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149
					v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8))) = v151 + int64(1)
					if v151 < int64(2147483647) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = int32(999999)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8))) = int64(2147483647)
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v161 | int32(2)
					}
				}
			}
			v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
			v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v106)<<(uint(int32(3))%32))), 18550368, 4)))
			v173 = base.I32_rem_s(v167, v172)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v167 - v173
		}
		v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 584, 4)))
		m.T0[v179].(func(*base.Module, int32, int32))(m, v9, v86+int32(8))
		mBase = m.M
		v181 = m.ExcPending
		if v181 != 0 {
			return
		} else {
			m.G0 = v86 + int32(32)
			m.G0 = v9 + int32(144)
			return
		}
	}
}
func F__Z24trx_undo_rec_get_col_valPKhPS0_PjS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v216 int32
	_ = v216
	v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if int32(0) <= v7 {
		v66 = int32(1)
		v67 = v7 & int32(255)
	} else {
		if base.Ui32(v7) <= base.Ui32(int32(-65)) {
			v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
			v17 = int32(8)
			v66 = int32(2)
			v67 = (v16<<(uint(v17)%32) | int32(base.Ui32(v16)>>(uint(v17)%32))) & int32(16383)
		} else {
			if base.Ui32(v7) <= base.Ui32(int32(-33)) {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(2))), 0, 1))))
				v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
				v66 = int32(3)
				v67 = v29 | (v30<<(uint(int32(16))%32)|v30)&int32(2096896)
			} else {
				if base.Ui32(v7) <= base.Ui32(int32(-17)) {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v42 = v40 & int32(-241)
					v48 = int32(8)
					v66 = int32(4)
					v67 = int32(base.Ui32((v40^base.I32_rotr(v42, int32(16)))&int32(-16711936))>>(uint(v48)%32)) ^ base.I32_rotr(v42, v48)
				} else {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 4)))
					v60 = int32(8)
					v66 = int32(5)
					v67 = int32(base.Ui32((v54^base.I32_rotr(v54, int32(16)))&int32(-16711936))>>(uint(v60)%32)) ^ base.I32_rotr(v54, v60)
				}
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v71 = l0 + v66
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v72 != int32(-16385) {
		if v72 != int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if base.Ui32(int32(-16385)) <= base.Ui32(v216) {
				return v71 + (v216+int32(16385))&int32(-12289)
			} else {
				return v71 + v216
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			return v71
		}
	} else {
		v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
		if int32(0) <= v80 {
			v139 = int32(1)
			v140 = v80 & int32(255)
		} else {
			if base.Ui32(v80) <= base.Ui32(int32(-65)) {
				v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
				v90 = int32(8)
				v139 = int32(2)
				v140 = (v89<<(uint(v90)%32) | int32(base.Ui32(v89)>>(uint(v90)%32))) & int32(16383)
			} else {
				if base.Ui32(v80) <= base.Ui32(int32(-33)) {
					v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(2))), 0, 1))))
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
					v139 = int32(3)
					v140 = v102 | (v103<<(uint(int32(16))%32)|v103)&int32(2096896)
				} else {
					if base.Ui32(v80) <= base.Ui32(int32(-17)) {
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
						v115 = v113 & int32(-241)
						v121 = int32(8)
						v139 = int32(4)
						v140 = int32(base.Ui32((v113^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32)) ^ base.I32_rotr(v115, v121)
					} else {
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 4)))
						v133 = int32(8)
						v139 = int32(5)
						v140 = int32(base.Ui32((v127^base.I32_rotr(v127, int32(16)))&int32(-16711936))>>(uint(v133)%32)) ^ base.I32_rotr(v127, v133)
					}
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v140
		v142 = v71 + v139
		v143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
		if int32(0) <= v143 {
			v202 = int32(1)
			v203 = v143 & int32(255)
		} else {
			if base.Ui32(v143) <= base.Ui32(int32(-65)) {
				v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))))
				v153 = int32(8)
				v202 = int32(2)
				v203 = (v152<<(uint(v153)%32) | int32(base.Ui32(v152)>>(uint(v153)%32))) & int32(16383)
			} else {
				if base.Ui32(v143) <= base.Ui32(int32(-33)) {
					v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(2))), 0, 1))))
					v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))))
					v202 = int32(3)
					v203 = v165 | (v166<<(uint(int32(16))%32)|v166)&int32(2096896)
				} else {
					if base.Ui32(v143) <= base.Ui32(int32(-17)) {
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
						v178 = v176 & int32(-241)
						v184 = int32(8)
						v202 = int32(4)
						v203 = int32(base.Ui32((v176^base.I32_rotr(v178, int32(16)))&int32(-16711936))>>(uint(v184)%32)) ^ base.I32_rotr(v178, v184)
					} else {
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 1, 4)))
						v196 = int32(8)
						v202 = int32(5)
						v203 = int32(base.Ui32((v190^base.I32_rotr(v190, int32(16)))&int32(-16711936))>>(uint(v196)%32)) ^ base.I32_rotr(v190, v196)
					}
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v203
		v205 = v142 + v202
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v205
		v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v207 - int32(16385)
		return v205 + v207&int32(-12289)
	}
}
