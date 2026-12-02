package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_reset_simple_key_cache_counters(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v7, v7__h uint64
	_, _ = v7, v7__h
	v3, v3__h = 0x0, 0x0
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = int32(0)
		v7, v7__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l1, int32(168), v7, v7__h)
		base.Simd_p_v128_store(m, l1, int32(184), v3, v3__h)
	} else {
	}
	return int32(0)
}
func F_simple_key_cache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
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
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v116 int32
	_ = v116
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v125 int64
	_ = v125
	var __phi125 int64
	_ = __phi125
	var v128 int32
	_ = v128
	var __phi128 int32
	_ = __phi128
	var v134 int32
	_ = v134
	var __phi134 int32
	_ = __phi134
	var v135 int32
	_ = v135
	var __phi135 int32
	_ = __phi135
	var v136 int32
	_ = v136
	var __phi136 int32
	_ = __phi136
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int64
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int64
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int64
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v365 int32
	_ = v365
	var v382 int32
	_ = v382
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395, v395__h uint64
	_, _ = v395, v395__h
	var v397, v397__h uint64
	_, _ = v397, v397__h
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v544 int32
	_ = v544
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v564 int32
	_ = v564
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v627 int32
	_ = v627
	var v640 int32
	_ = v640
	var v650 int32
	_ = v650
	v9 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v23 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(16)
	if v640 != 0 {
		goto L146
	} else {
		goto L147
	}
L2:
	;
	v26 = int32(184)
	base.Simd_p_fx267(m, l0, 0x1, 0x1)
	v33 = F_my_pread(m, l1, l4, l5, l2, int32(4))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v38 = l0 + int32(108)
	v39 = F___pthread_mutex_lock(m, v38)
	mBase = m.M
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v40 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v640 = v33
	goto L1
L7:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v116 + int32(1)
	v120 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v121 = base.I64_rem_u_s(l2, v120)
	__phi125 = l2
	__phi128 = l5
	__phi134 = base.I32_wrap_i64(v121)
	__phi135 = v9
	__phi136 = l4
	v125 = __phi125
	v128 = __phi128
	v134 = __phi134
	v135 = __phi135
	v136 = __phi136
	goto L24
L8:
	;
	goto L9
L9:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v61 != 0 {
		goto L7
	} else {
		goto L11
	}
L10:
	;
	goto L7
L11:
	;
	v62 = m.G1
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(368))), 0, 4)))
	goto L12
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v66 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v65
	goto L17
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 84, 4))) = v65
	goto L13
L15:
	;
	goto L16
L16:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 84, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4))) = v65
	goto L13
L17:
	;
	v95 = F___pthread_cond_timedwait(m, v65+int32(4), v38, int32(0))
	mBase = m.M
	goto L19
L18:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v97 != 0 {
		goto L9
	} else {
		goto L21
	}
L19:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 84, 4)))
	if v96 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	goto L10
L22:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v552 = v550 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v552
	if v552 != 0 {
		goto L130
	} else {
		goto L131
	}
L23:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	if v410 != 0 {
		goto L98
	} else {
		goto L99
	}
L24:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v141 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v394 = int32(184)
	base.Simd_p_fx267(m, l0, 0x1, 0x1)
	v400 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	v402 = F_my_pread(m, l1, v136, v128, v125, int32(4))
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L5
	} else {
		goto L93
	}
L26:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v142 + int64(1)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v147 = v146 - v134
	if base.Ui32(v128) < base.Ui32(v147) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	v149 = v128
	goto L31
L30:
	;
	v149 = v147
	goto L31
L31:
	;
	v151 = v125 - base.I64_extend_i32_u(v134)
	v155 = F_find_key_block(m, l0, l1, v151, l3, int32(0), v21+int32(12))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L5
	} else {
		goto L33
	}
L32:
	;
	v393 = v128 - v149
	if v393 != 0 {
		__phi125 = v151 + base.I64_extend_i32_u(v149+v134)
		__phi128 = v393
		__phi134 = int32(0)
		__phi135 = v382
		__phi136 = v149 + v136
		v125 = __phi125
		v128 = __phi128
		v134 = __phi134
		v135 = __phi135
		v136 = __phi136
		goto L24
	} else {
		goto L92
	}
L33:
	;
	if v155 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v159 + int64(1)
	v163 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	v165 = F_my_pread(m, l1, v136, v149, v125, int32(4))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L5
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 1))))
	if v170&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v167 = F___pthread_mutex_lock(m, v38)
	mBase = m.M
	v382 = base.B2i32(v165 != int32(0))
	goto L32
L38:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 1))))
	if v321&int32(1) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L39:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	switch v173 - int32(1) {
	case 0:
		goto L42
	case 1:
		goto L41
	default:
		goto L40
	}
L40:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 4)))
	if base.Ui32(v149+v134) <= base.Ui32(v290) {
		goto L38
	} else {
		goto L70
	}
L41:
	;
	v255 = m.G1
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(368))), 0, 4)))
	goto L61
L42:
	;
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v176 + int64(1)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v181 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 32, 4)))
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 8)))
	v187 = F_my_pread(m, v183, v184, v180, v185, int32(0))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L5
	} else {
		goto L43
	}
L43:
	;
	v189 = F___pthread_mutex_lock(m, v38)
	mBase = m.M
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4)))
	if base.Ui32(v187) < base.Ui32(v149+v134) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v198 = v190 | int32(1)
	goto L46
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 4))) = v187
	v198 = v190 | int32(2)
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4)))
	if v200 == int32(0) {
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 84, 4)))
	v210 = v203
	goto L48
L48:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 84, 4)))
	v223 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 84, 4))) = v223
	v226 = v210 + int32(4)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	if v228 == v223 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4))) = int32(0)
	goto L38
L50:
	;
	if v210 != v200 {
		v210 = v222
		goto L48
	} else {
		goto L60
	}
L51:
	;
	v232 = F___private_cond_signal(m, v226, int32(1))
	mBase = m.M
	goto L50
L52:
	;
	goto L53
L53:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 4)))
	if v233 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v235 = v210 + int32(12)
	goto L57
L55:
	;
	goto L56
L56:
	;
	goto L50
L57:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v242 = base.AtomicRmwCmpxchg32(m, v235, int32(0), v238, v238+int32(1))
	if v238 != v242 {
		goto L57
	} else {
		goto L59
	}
L58:
	;
	F___wasilibc_futex_wake_wasix(m, v235, int32(1))
	mBase = m.M
	goto L56
L59:
	;
	goto L58
L60:
	;
	goto L49
L61:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4)))
	if v259 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4))) = v258
	goto L66
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 4))) = v258
	goto L62
L64:
	;
	goto L65
L65:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 84, 4))) = v258
	goto L62
L66:
	;
	v288 = F___pthread_cond_timedwait(m, v258+int32(4), v38, int32(0))
	mBase = m.M
	goto L68
L67:
	;
	goto L38
L68:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 4)))
	if v289 != 0 {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v293 = m.G1
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+int32(368))), 0, 4)))
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = int32(-1)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4))) = v299 | int32(1)
	goto L38
L72:
	;
	v326 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	if v149 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 24, 4)))
	v334 = v332 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 24, 4))) = v334
	if v334 != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 32, 4)))
	base.MemoryCopy(m, v136, v327+v134, v149)
	goto L77
L76:
	;
	goto L77
L77:
	;
	v330 = F___pthread_mutex_lock(m, v38)
	mBase = m.M
	goto L74
L78:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 1))))
	if v365&int32(1) != 0 {
		goto L23
	} else {
		goto L91
	}
L79:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 64, 4)))
	if v336 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	if v340 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L78
L82:
	;
	v344 = F___private_cond_signal(m, v336, int32(1))
	mBase = m.M
	goto L81
L83:
	;
	goto L84
L84:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	if v345 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v347 = v336 + int32(8)
	goto L88
L86:
	;
	goto L87
L87:
	;
	goto L81
L88:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v354 = base.AtomicRmwCmpxchg32(m, v347, int32(0), v350, v350+int32(1))
	if v350 != v354 {
		goto L88
	} else {
		goto L90
	}
L89:
	;
	F___wasilibc_futex_wake_wasix(m, v347, int32(1))
	mBase = m.M
	goto L87
L90:
	;
	goto L89
L91:
	;
	F_unreg_request_1(m, l0, v155, int32(1))
	mBase = m.M
	v382 = v135
	goto L32
L92:
	;
	v544 = v382
	goto L22
L93:
	;
	v404 = F___pthread_mutex_lock(m, v38)
	mBase = m.M
	if v402 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v406 = int32(1)
	goto L96
L95:
	;
	v406 = v135
	goto L96
L96:
	;
	v544 = v406
	goto L22
L97:
	;
	v544 = int32(1)
	goto L22
L98:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4))) = v411 | int32(8)
	v415 = F__my_thread_var(m)
	mBase = m.M
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 24, 4)))
	if v417 != 0 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	F_unreg_request_1(m, l0, v155, int32(0))
	mBase = m.M
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4)))
	if v449&int32(128) != 0 {
		goto L107
	} else {
		goto L108
	}
L101:
	;
	v421 = v415 + int32(4)
	goto L104
L102:
	;
	goto L103
L103:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4))) = v438 & int32(-9)
	goto L100
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 64, 4))) = v421
	v428 = F_pthread_cond_wait(m, v421, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 64, 4))) = int32(0)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 24, 4)))
	if v432 != 0 {
		goto L104
	} else {
		goto L106
	}
L105:
	;
	goto L103
L106:
	;
	goto L105
L107:
	;
	goto L97
L108:
	;
	if v449&int32(1) == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	if v155 == v456 {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	goto L111
L111:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 48, 4)))
	if v477 == int32(1) {
		goto L120
	} else {
		goto L121
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(0)
	goto L111
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L112
L114:
	;
	goto L115
L115:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4))) = v460
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4))) = v462
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v155 == v464 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v466
	goto L118
L117:
	;
	goto L118
L118:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v468 != v155 {
		goto L112
	} else {
		goto L119
	}
L119:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v470
	goto L112
L120:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v480 - int32(1)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v484 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 48, 4))) = v484
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	if v488 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 12, 4))) = v487
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v491 = v490
	goto L125
L124:
	;
	v491 = v484
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4))) = v491
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	F_unlink_hash_1(m, l0, v493)
	mBase = m.M
	v495 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4))) = v495
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 8))) = int64(0)
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 36, 4))) = v499
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v155
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v504 + int32(1)
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 24, 4)))
	if v508 == v495 {
		goto L107
	} else {
		goto L126
	}
L126:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 84, 4)))
	v514 = v511
	goto L127
L127:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 84, 4))) = int32(0)
	v522 = F_pthread_cond_signal(m, v514+int32(4))
	mBase = m.M
	if v514 != v508 {
		v514 = v517
		goto L127
	} else {
		goto L129
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 24, 4))) = int32(0)
	goto L107
L129:
	;
	goto L128
L130:
	;
	v627 = F___pthread_mutex_unlock(m, v38)
	mBase = m.M
	v640 = v544
	goto L1
L131:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v554 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 84, 4)))
	v564 = v557
	goto L133
L133:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 84, 4)))
	v577 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 84, 4))) = v577
	v580 = v564 + int32(4)
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4)))
	if v582 == v577 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
	goto L130
L135:
	;
	if v564 != v554 {
		v564 = v576
		goto L133
	} else {
		goto L145
	}
L136:
	;
	v586 = F___private_cond_signal(m, v580, int32(1))
	mBase = m.M
	goto L135
L137:
	;
	goto L138
L138:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 12, 4)))
	if v587 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v589 = v564 + int32(12)
	goto L142
L140:
	;
	goto L141
L141:
	;
	goto L135
L142:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4)))
	v596 = base.AtomicRmwCmpxchg32(m, v589, int32(0), v592, v592+int32(1))
	if v592 != v596 {
		goto L142
	} else {
		goto L144
	}
L143:
	;
	F___wasilibc_futex_wake_wasix(m, v589, int32(1))
	mBase = m.M
	goto L141
L144:
	;
	goto L143
L145:
	;
	goto L134
L146:
	;
	v650 = int32(0)
	goto L148
L147:
	;
	v650 = l4
	goto L148
L148:
	;
	return v650
}
