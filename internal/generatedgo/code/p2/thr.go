package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_thr_find_all_keys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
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
	var v39 int32
	_ = v39
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v79 int64
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v117 int64
	_ = v117
	var v120 int64
	_ = v120
	var v124 int32
	_ = v124
	var v142 int64
	_ = v142
	var v145 int64
	_ = v145
	var v160 int32
	_ = v160
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int64
	_ = v173
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int64
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v220 int64
	_ = v220
	var v223 int64
	_ = v223
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v274 int64
	_ = v274
	var v292 int32
	_ = v292
	var v311 int32
	_ = v311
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
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int64
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v371 int32
	_ = v371
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	v19 = m.G0
	v21 = v19 - int32(80)
	m.G0 = v21
	v23 = F_my_thread_init(m)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F_free_root(m, l0+int32(572), int32(0))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L2
	} else {
		goto L105
	}
L2:
	;
	return int32(0)
L3:
	;
	if v23 != 0 {
		v402 = int32(0)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 101588, 4)))
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 101592, 4)))
	m.T0[v28].(func(*base.Module, int32))(m, v29)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 144, 4)))
	if v34 != 0 {
		v402 = int32(0)
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 6, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8))) = int64(0)
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v39
	v43, v43__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(496), v43, v43__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = v39
	v51 = v36 & int32(8)
	if v51 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v52 = int32(910)
	goto L12
L11:
	;
	v52 = int32(911)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = v52
	if v51 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v56 = int32(912)
	goto L15
L14:
	;
	v56 = int32(913)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v56
	if v51 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v60 = int32(914)
	goto L18
L17:
	;
	v60 = int32(915)
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4))) = v60
	base.MemoryFill(m, l0+int32(624), int32(0), int32(264))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 8)))
	v69 = v67 + int64(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	v73 = base.I64_extend_i32_u(v70 + int32(4))
	v75 = int64(4096)
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1208, 8)))
	if base.Ui64(v76) <= base.Ui64(v75) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v79 = v75
	goto L21
L20:
	;
	v79 = v76
	goto L21
L21:
	;
	v81 = l0 + int32(488)
	v83 = l0 + int32(328)
	v85 = l0 + int32(168)
	v88 = int32(1)
	v90 = v79
	goto L24
L22:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 144, 4))) = int32(1)
	F_my_free(m, v371)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L2
	} else {
		goto L101
	}
L23:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 84, 4)))
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 2811, 1))))
	if v248&int32(16) != 0 {
		goto L67
	} else {
		goto L68
	}
L24:
	;
	if base.Ui64(v69*v73) <= base.Ui64(v90) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(16))), 0, 4))) = v70
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8))) = v76
	F_mi_check_print_error(m, v230, int32(8431334), v21)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L2
	} else {
		goto L65
	}
L26:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 1))))
	if v191 == int32(4) {
		goto L45
	} else {
		goto L46
	}
L27:
	;
	v170 = v88
	v173 = v69
	goto L26
L28:
	;
	goto L29
L29:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 84, 4)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 2808, 8)))
	if v108&int64(274877907008) == int64(274877906944) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v113 = int64(1000)
	v114 = base.I64_div_u_s(v90, v73)
	v115 = base.I64_div_u_s(v67, v114)
	v117 = v115 + int64(1)
	if base.Ui64(v113) <= base.Ui64(v117) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v124 = v88
	goto L36
L33:
	;
	v120 = v113
	goto L35
L34:
	;
	v120 = v117
	goto L35
L35:
	;
	v170 = base.I32_wrap_i64(v120)
	v173 = v114
	goto L26
L36:
	;
	v142 = base.I64_extend_i32_u(v124 * int32(40))
	if base.Ui64(v90) < base.Ui64(v142) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v170 = v124
	v173 = v145
	goto L26
L38:
	;
	v164 = base.I64_div_u_s(v67, v145-int64(1))
	v167 = base.I32_wrap_i64(v164) + int32(1)
	if v167 != v124 {
		v124 = v167
		goto L36
	} else {
		goto L44
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-int32(-64))), 0, 4))) = v70
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 8))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 8))) = v76
	F_mi_check_print_error(m, v107, int32(8431334), v21+int32(48))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L2
	} else {
		goto L43
	}
L40:
	;
	v145 = base.I64_div_u_s(v90-v142, v73)
	if base.Ui64(v145) < base.Ui64(int64(2)) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if base.Ui64(base.I64_extend_i32_u(v124)) <= base.Ui64(v145) {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	v402 = int32(0)
	goto L1
L44:
	;
	goto L37
L45:
	;
	v194 = int64(254)
	goto L47
L46:
	;
	v194 = int64(0)
	goto L47
L47:
	;
	v198 = F_my_malloc(m, base.I32_wrap_i64(v173*v73+v194), int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	if v198 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v200 = int32(0)
	v203 = int32(2000)
	if base.Ui32(v203) <= base.Ui32(v170) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v216 = int64(4096)
	v220 = int64(base.Ui64(v90)>>(uint(int64(2))%64)) * int64(3)
	if v90 != v216 {
		goto L58
	} else {
		goto L59
	}
L52:
	;
	v206 = v203
	goto L54
L53:
	;
	v206 = v170
	goto L54
L54:
	;
	v210 = F_init_dynamic_array2(m, v200, v81, int32(40), v200, v170, int32(base.Ui32(v206)>>(uint(int32(1))%32)), int32(0))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L2
	} else {
		goto L55
	}
L55:
	;
	if v210 == int32(0) {
		goto L23
	} else {
		goto L56
	}
L56:
	;
	F_my_free(m, v198)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L2
	} else {
		goto L57
	}
L57:
	;
	goto L51
L58:
	;
	v223 = v216
	goto L60
L59:
	;
	v223 = v220
	goto L60
L60:
	;
	if base.Ui64(v90) < base.Ui64(int64(5464)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v226 = v223
	goto L63
L62:
	;
	v226 = v220
	goto L63
L63:
	;
	if base.Ui64(int64(4095)) < base.Ui64(v226) {
		v88 = v170
		v90 = v226
		goto L24
	} else {
		goto L64
	}
L64:
	;
	goto L25
L65:
	;
	v239 = m.G1
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(368))), 0, 4)))
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(48)
	v371 = int32(0)
	goto L22
L67:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 8))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v251 + int32(1)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	F_my_fprintf(m, v257, int32(8931911), v21+int32(32))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L2
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v198
	v268 = v198 + base.I32_wrap_i64(v173)<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = v268
	v274 = int64(0)
	goto L71
L70:
	;
	goto L69
L71:
	;
	v292 = v198 + base.I32_wrap_i64(v274)<<(uint(int32(2))%32)
	goto L74
L72:
	;
	if int32(0) < v348 {
		v371 = v198
		goto L22
	} else {
		goto L93
	}
L73:
	;
	goto L72
L74:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 144, 4)))
	if v312 != 0 {
		v348 = v312
		goto L73
	} else {
		goto L76
	}
L75:
	;
	v324 = v274 + int64(1)
	if v173 == v324 {
		goto L84
	} else {
		goto L85
	}
L76:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1232, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32, int32) int32)(m, l0, v313)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L2
	} else {
		goto L77
	}
L77:
	;
	if v315 != 0 {
		v348 = v315
		goto L73
	} else {
		goto L78
	}
L78:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 4)))
	if base.Ui32(v317) < base.Ui32(v318) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v321 = F_write_key_1(m, l0, v320, v83)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L2
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	goto L75
L82:
	;
	if v321 != 0 {
		v371 = v198
		goto L22
	} else {
		goto L83
	}
L83:
	;
	goto L74
L84:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v327 = F_alloc_dynamic(m, v81)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L2
	} else {
		goto L87
	}
L85:
	;
	v337 = v317
	v338 = v324
	goto L86
L86:
	;
	v342 = v198 + base.I32_wrap_i64(v338)<<(uint(int32(2))%32)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342-int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v345 + v337
	v274 = v338
	goto L71
L87:
	;
	v329 = m.T0[v326].(func(*base.Module, int32, int32, int64, int32, int32) int32)(m, l0, v198, v274, v327, v85)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L2
	} else {
		goto L88
	}
L88:
	;
	if v329 != 0 {
		v371 = v198
		goto L22
	} else {
		goto L89
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = v268
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	if v332 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	base.MemoryCopy(m, v268, v333, v332)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	v337 = v336
	v338 = int64(1)
	goto L86
L93:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	if v351 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v402 = int32(1)
	goto L1
L95:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v353 = F_alloc_dynamic(m, v81)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L2
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 8))) = v274
	goto L94
L98:
	;
	v355 = m.T0[v352].(func(*base.Module, int32, int32, int64, int32, int32) int32)(m, l0, v198, v274, v353, v85)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L2
	} else {
		goto L99
	}
L99:
	;
	if v355 != 0 {
		v371 = v198
		goto L22
	} else {
		goto L100
	}
L100:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 8))) = base.I64_extend_i32_u(v357-int32(1))*(v173-int64(1)) + v274
	goto L94
L101:
	;
	v392 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v392
	F_delete_dynamic(m, v81)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L2
	} else {
		goto L102
	}
L102:
	;
	F_close_cached_file(m, v85)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L2
	} else {
		goto L103
	}
L103:
	;
	F_close_cached_file(m, v83)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L2
	} else {
		goto L104
	}
L104:
	;
	v402 = v392
	goto L1
L105:
	;
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1225, 1))))
	if v424 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v437 != 0 {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 80, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 452, 4)))
	if v429 == int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	F_remove_io_thread(m, v428+int32(376))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L2
	} else {
		goto L109
	}
L109:
	;
	goto L106
L110:
	;
	F_remove_io_thread(m, l0+int32(8))
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L2
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v443 = F___pthread_mutex_lock(m, v442)
	mBase = m.M
	if v402 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L112
L114:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 144, 4))) = int32(1)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 148, 4)))
	v452 = v450 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 148, 4))) = v452
	if v452 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v458 = v456 + int32(28)
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	if v460 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	goto L119
L119:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v485 = F___pthread_mutex_unlock(m, v484)
	mBase = m.M
	v486 = int32(0)
	v488 = m.G1
	v490 = v488 + int32(368)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4))) = v486
	if v491 == v486 {
		goto L131
	} else {
		goto L132
	}
L120:
	;
	goto L119
L121:
	;
	v464 = F___private_cond_signal(m, v458, int32(1))
	mBase = m.M
	goto L120
L122:
	;
	goto L123
L123:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 12, 4)))
	if v465 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v467 = v456 + int32(36)
	goto L127
L125:
	;
	goto L126
L126:
	;
	goto L120
L127:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	v474 = base.AtomicRmwCmpxchg32(m, v467, int32(0), v470, v470+int32(1))
	if v470 != v474 {
		goto L127
	} else {
		goto L129
	}
L128:
	;
	F___wasilibc_futex_wake_wasix(m, v467, int32(1))
	mBase = m.M
	goto L126
L129:
	;
	goto L128
L130:
	;
	m.G0 = v21 + int32(80)
	return int32(0)
L131:
	;
	goto L130
L132:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 144, 1))))
	if v496 == int32(0) {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v501 = F_pthread_mutex_destroy(m, v491+int32(56))
	mBase = m.M
	v504 = F_pthread_cond_destroy(m, v491+int32(4))
	mBase = m.M
	v506 = F___pthread_mutex_lock(m, int32(18966624))
	mBase = m.M
	v507 = int32(18966424)
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
	v511 = v509 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v511
	if v511 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v516 = F_pthread_cond_signal(m, int32(18966680))
	mBase = m.M
	goto L136
L135:
	;
	goto L136
L136:
	;
	v518 = F___pthread_mutex_unlock(m, int32(18966624))
	mBase = m.M
	F___wrap_free(m, v491)
	mBase = m.M
	goto L131
}
func F_thr_lock_delete(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v3 = F___pthread_mutex_lock(m, int32(18966456))
	mBase = m.M
	v4 = int32(18997688)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v10
		v13 = v6
	} else {
		v13 = v10
	}
	if v10 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v14
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v13
	v18 = F___pthread_mutex_unlock(m, int32(18966456))
	mBase = m.M
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 4)))
	return
}
func F_thr_timer_settime(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = l1
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v15 = F___clock_gettime(m, int32(0), v12)
	mBase = m.M
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v17 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))))
	m.G0 = v12 + v11
	v24 = base.I64_div_u_s(v17, int64(1000))
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v26)
	v30 = (l1 + (v16*int64(1000000) + v24)) * int64(1000)
	v31 = int64(1000000000)
	v32 = base.I64_div_u_s(v30, v31)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v32
	v36 = v30 - v32*v31
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = uint32(v36)
	v39 = F___pthread_mutex_lock(m, int32(27394528))
	mBase = m.M
	v40 = int32(27394500)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394500, 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394504, 0, 4)))
	if v42 == v44 {
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394516, 0, 4)))
		if v48 == int32(0) {
			v86 = int32(2)
			if v86 != 0 {
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
				v92 = F_fwrite(m, int32(8935266), int32(33), int32(1), v91)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return
				} else {
					v94 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v94)
					v97 = F___pthread_mutex_unlock(m, int32(27394528))
					mBase = m.M
					return
				}
			} else {
				v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394656, 0, 8)))
				v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				if v100 < v99 {
					v110 = F___pthread_mutex_unlock(m, int32(27394528))
					mBase = m.M
					v111 = int32(27394556)
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
					if v113 == int32(0) {
						v117 = F___private_cond_signal(m, v111, int32(1))
						mBase = m.M
					} else {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
						if v118 != 0 {
							v120 = int32(27394564)
							for {
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
								v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
								if v123 != v127 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v120, int32(1))
							mBase = m.M
						} else {
						}
					}
					return
				} else {
					if v99 == v100 {
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394664, 0, 4)))
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v105 < v104 {
							v110 = F___pthread_mutex_unlock(m, int32(27394528))
							mBase = m.M
							v111 = int32(27394556)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
							if v113 == int32(0) {
								v117 = F___private_cond_signal(m, v111, int32(1))
								mBase = m.M
							} else {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
								if v118 != 0 {
									v120 = int32(27394564)
									for {
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
										v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
										if v123 != v127 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v120, int32(1))
									mBase = m.M
								} else {
								}
							}
							return
						} else {
							v108 = F___pthread_mutex_unlock(m, int32(27394528))
							mBase = m.M
							return
						}
					} else {
						v108 = F___pthread_mutex_unlock(m, int32(27394528))
						mBase = m.M
						return
					}
				}
			}
		} else {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893392, 0, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394492, 0, 4)))
			v56 = v42 + v48
			v62 = F_my_realloc(m, v55, v56<<(uint(int32(2))%32)+int32(4), int32(16))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return
			} else {
				if v62 == int32(0) {
					v86 = int32(1)
					if v86 != 0 {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
						v92 = F_fwrite(m, int32(8935266), int32(33), int32(1), v91)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return
						} else {
							v94 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v94)
							v97 = F___pthread_mutex_unlock(m, int32(27394528))
							mBase = m.M
							return
						}
					} else {
						v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394656, 0, 8)))
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						if v100 < v99 {
							v110 = F___pthread_mutex_unlock(m, int32(27394528))
							mBase = m.M
							v111 = int32(27394556)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
							if v113 == int32(0) {
								v117 = F___private_cond_signal(m, v111, int32(1))
								mBase = m.M
							} else {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
								if v118 != 0 {
									v120 = int32(27394564)
									for {
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
										v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
										if v123 != v127 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v120, int32(1))
									mBase = m.M
								} else {
								}
							}
							return
						} else {
							if v99 == v100 {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394664, 0, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v105 < v104 {
									v110 = F___pthread_mutex_unlock(m, int32(27394528))
									mBase = m.M
									v111 = int32(27394556)
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
									if v113 == int32(0) {
										v117 = F___private_cond_signal(m, v111, int32(1))
										mBase = m.M
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
										if v118 != 0 {
											v120 = int32(27394564)
											for {
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
												v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
												if v123 != v127 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v120, int32(1))
											mBase = m.M
										} else {
										}
									}
									return
								} else {
									v108 = F___pthread_mutex_unlock(m, int32(27394528))
									mBase = m.M
									return
								}
							} else {
								v108 = F___pthread_mutex_unlock(m, int32(27394528))
								mBase = m.M
								return
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394504, 0, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394492, 0, 4))) = v62
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394500, 0, 4)))
					if base.Ui32(v71) < base.Ui32(v56) {
						v73 = v71
					} else {
						v73 = v56
					}
					v76 = v73
					v78 = v76 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394500, 0, 4))) = v78
					F_insert_at(m, int32(27394492), l0, v78)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return
					} else {
						v86 = int32(0)
						if v86 != 0 {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
							v92 = F_fwrite(m, int32(8935266), int32(33), int32(1), v91)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return
							} else {
								v94 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v94)
								v97 = F___pthread_mutex_unlock(m, int32(27394528))
								mBase = m.M
								return
							}
						} else {
							v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394656, 0, 8)))
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							if v100 < v99 {
								v110 = F___pthread_mutex_unlock(m, int32(27394528))
								mBase = m.M
								v111 = int32(27394556)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
								if v113 == int32(0) {
									v117 = F___private_cond_signal(m, v111, int32(1))
									mBase = m.M
								} else {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
									if v118 != 0 {
										v120 = int32(27394564)
										for {
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
											v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
											if v123 != v127 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v120, int32(1))
										mBase = m.M
									} else {
									}
								}
								return
							} else {
								if v99 == v100 {
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394664, 0, 4)))
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v105 < v104 {
										v110 = F___pthread_mutex_unlock(m, int32(27394528))
										mBase = m.M
										v111 = int32(27394556)
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
										if v113 == int32(0) {
											v117 = F___private_cond_signal(m, v111, int32(1))
											mBase = m.M
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
											if v118 != 0 {
												v120 = int32(27394564)
												for {
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
													v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
													if v123 != v127 {
														continue
													} else {
														break
													}
													break
												}
												F___wasilibc_futex_wake_wasix(m, v120, int32(1))
												mBase = m.M
											} else {
											}
										}
										return
									} else {
										v108 = F___pthread_mutex_unlock(m, int32(27394528))
										mBase = m.M
										return
									}
								} else {
									v108 = F___pthread_mutex_unlock(m, int32(27394528))
									mBase = m.M
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		v76 = v42
		v78 = v76 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394500, 0, 4))) = v78
		F_insert_at(m, int32(27394492), l0, v78)
		mBase = m.M
		v82 = m.ExcPending
		if v82 != 0 {
			return
		} else {
			v86 = int32(0)
			if v86 != 0 {
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
				v92 = F_fwrite(m, int32(8935266), int32(33), int32(1), v91)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return
				} else {
					v94 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v94)
					v97 = F___pthread_mutex_unlock(m, int32(27394528))
					mBase = m.M
					return
				}
			} else {
				v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394656, 0, 8)))
				v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				if v100 < v99 {
					v110 = F___pthread_mutex_unlock(m, int32(27394528))
					mBase = m.M
					v111 = int32(27394556)
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
					if v113 == int32(0) {
						v117 = F___private_cond_signal(m, v111, int32(1))
						mBase = m.M
					} else {
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
						if v118 != 0 {
							v120 = int32(27394564)
							for {
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
								v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
								if v123 != v127 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v120, int32(1))
							mBase = m.M
						} else {
						}
					}
					return
				} else {
					if v99 == v100 {
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394664, 0, 4)))
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v105 < v104 {
							v110 = F___pthread_mutex_unlock(m, int32(27394528))
							mBase = m.M
							v111 = int32(27394556)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 0, 4)))
							if v113 == int32(0) {
								v117 = F___private_cond_signal(m, v111, int32(1))
								mBase = m.M
							} else {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394556, 12, 4)))
								if v118 != 0 {
									v120 = int32(27394564)
									for {
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394564, 0, 4)))
										v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
										if v123 != v127 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v120, int32(1))
									mBase = m.M
								} else {
								}
							}
							return
						} else {
							v108 = F___pthread_mutex_unlock(m, int32(27394528))
							mBase = m.M
							return
						}
					} else {
						v108 = F___pthread_mutex_unlock(m, int32(27394528))
						mBase = m.M
						return
					}
				}
			}
		}
	}
}
