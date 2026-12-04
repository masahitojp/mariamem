package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int64
	_ = v359
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int64
	_ = v485
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v490 int64
	_ = v490
	var v493 int64
	_ = v493
	var v495 int64
	_ = v495
	var v497 int64
	_ = v497
	var v499 int64
	_ = v499
	var v521 int64
	_ = v521
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v571 int64
	_ = v571
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v590 int32
	_ = v590
	var v601 int32
	_ = v601
	var v602 int64
	_ = v602
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	v5 = int32(0)
	v9 = int64(0)
	v11 = m.G0
	v13 = v11 - int32(992)
	m.G0 = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 920, 8))) = v9
	v17, v17__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(904), v17, v17__h)
	base.Simd_p_v128_store(m, v13, int32(888), v17, v17__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 936, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 928, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 944, 4))) = v5
	base.Simd_p_v128_store(m, v13, int32(952), v17, v17__h)
	base.Simd_p_v128_store(m, v13, int32(968), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 984, 4))) = v5
	v38 = v13 + int32(160)
	v39 = int32(40)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v39)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 160, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 704, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v13 + int32(192)
	v59 = v13 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v59
	v62 = v13 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v59
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 888, 4))) = l2
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	goto L2
L2:
	;
	v78 = int32(base.Ui32(v67)>>(uint(int32(4))%32))&int32(256) | l0
	goto L10
L3:
	;
	F__ZN5mtr_tD2Ev(m, v38)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		goto L130
	} else {
		goto L132
	}
L4:
	;
	v601 = int32(m.ExcTag)
	v602 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN5mtr_tD2Ev(m, v38)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L130
	} else {
		goto L131
	}
L5:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 980, 4)))
	if v560 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L6:
	;
	v547 = F__ZN2ib4warnD2Ev(m, v199)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L4
	} else {
		goto L120
	}
L7:
	;
	v443 = F__ZN2ib4warnD2Ev(m, v258)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L4
	} else {
		goto L101
	}
L8:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 900, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 892, 4)))
	F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t(m, v310, v311, v38)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L4
	} else {
		goto L69
	}
L9:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 4)))
	v187 = int32(base.Ui32(v183)>>(uint(int32(10))%32)) & int32(1023)
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 912, 2))))
	if base.Ui32(v188) < base.Ui32(v187) {
		goto L39
	} else {
		goto L40
	}
L10:
	;
	v83 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 160, 4))) = v83
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 2))) = uint16(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v83
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 712, 4))) = v83
	v100 = v13 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4))) = v100
	v103 = v13 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 164, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4))) = v100
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))))
	v109 = v107 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))) = uint8(v109)
	goto L12
L11:
	;
	v178 = F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m, l3, v78, v13+int32(888), v38)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L4
	} else {
		goto L36
	}
L12:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 32, 4)))
	switch v112 + int32(2) {
	case 0:
		goto L15
	default:
		goto L14
	case 2:
		goto L13
	}
L13:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L4
	} else {
		goto L17
	}
L14:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 28, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 32, 4)))
	if v120 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))))
	v117 = v115 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))) = uint8(v117)
	goto L13
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v119
	goto L13
L17:
	;
	v127 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v127
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v131&int32(16) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v136 = F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m, l3, v78, v13+int32(888), l1, v38)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L11
L21:
	;
	if v136 == int32(0) {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	if l0 == v78 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v180 = l0
	goto L9
L24:
	;
	goto L25
L25:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 928, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 88, 1))))
	if v142 != int32(1) {
		v180 = v78
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 980, 4)))
	if v145 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 928, 4)))
	if v158 != 0 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	F_dlfree(m, v145)
	mBase = m.M
	goto L27
L29:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v149 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v153 = F_malloc_usable_size(m, v145)
	mBase = m.M
	v156 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v153))
	goto L28
L31:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v158, int32(1))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v162 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 936, 4))) = v162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 928, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 976, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 968, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 900, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 892, 4))) = v162
	F__ZN5mtr_t6commitEv(m, v38)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L4
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v78 = l0
	goto L10
L36:
	;
	if v178 != 0 {
		goto L8
	} else {
		goto L37
	}
L37:
	;
	v180 = v78
	goto L9
L38:
	;
	v252 = v13 + int32(12)
	base.MemoryFill(m, v252, int32(0), int32(140))
	v258 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v252)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L4
	} else {
		goto L56
	}
L39:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 916, 2))))
	if base.Ui32(v190) < base.Ui32(v187) {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v193 = v13 + int32(12)
	base.MemoryFill(m, v193, int32(0), int32(140))
	v199 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v193)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L4
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8917510)
	goto L44
L44:
	;
	v205 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v199, v13+int32(4))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v244 = int32(m.ExcTag)
	v245 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v248 = F__ZN2ib4warnD2Ev(m, v199)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L4
	} else {
		goto L55
	}
L47:
	;
	v209 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v205, l2+int32(12))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8924826)
	v215 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v209, v13+int32(4))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L46
	} else {
		goto L49
	}
L49:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v220 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v215, v217+int32(12))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8928484)
	v226 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v220, v13+int32(4))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v228 = F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m, v226, l3)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L46
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8928478)
	v234 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v228, v13+int32(4))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L46
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l2
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 892, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v237
	F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print(m, v234, v13+int32(4))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	goto L6
L55:
	;
	{
		m.ExcTag = uint32(v244)
		m.ExcVals[0] = uint64(v245)
		m.ExcPending = 1
	}
	goto L4
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8917510)
	goto L57
L57:
	;
	v264 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v258, v13+int32(4))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v303 = int32(m.ExcTag)
	v304 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v307 = F__ZN2ib4warnD2Ev(m, v258)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L4
	} else {
		goto L68
	}
L60:
	;
	v268 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v264, l2+int32(12))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8924826)
	v274 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v268, v13+int32(4))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v279 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v274, v276+int32(12))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L59
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8928368)
	v285 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v279, v13+int32(4))
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v287 = F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m, v285, l3)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L59
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(8928478)
	v293 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v287, v13+int32(4))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l2
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 892, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v296
	F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print(m, v293, v13+int32(4))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	goto L7
L68:
	;
	{
		m.ExcTag = uint32(v303)
		m.ExcVals[0] = uint64(v304)
		m.ExcPending = 1
	}
	goto L4
L69:
	;
	v314 = int32(0)
	v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	v321 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v314, v315<<(uint(int32(5))%32)|int32(28), v314)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L4
	} else {
		goto L70
	}
L70:
	;
	if v321 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4))) = v321
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4))) = v321
	goto L73
L72:
	;
	goto L73
L73:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 892, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v341 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v331, l2, int32(0), int32(base.Ui32(v333)>>(uint(int32(20))%32))&int32(1023), int32(-1), v13+int32(156))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L4
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v341
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 892, 4)))
	v345 = F__Z39row_upd_build_sec_rec_difference_binaryPKhP12dict_index_tPKtPK8dtuple_tP16mem_block_info_t(m, v344, l2, v341, l3, v321)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L4
	} else {
		goto L76
	}
L75:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4)))
	if v402 != 0 {
		goto L89
	} else {
		goto L90
	}
L76:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+int32(12))), 0, 4)))
	if v349 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v400 = int32(0)
	goto L75
L78:
	;
	goto L79
L79:
	;
	v353 = int32(40)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v353)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v353)), 0, 4)))
	v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 72, 8)))
	if v78 != int32(10) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v370 = F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t(m, int32(6), v13+int32(888), v13+int32(152), v13+int32(156), v345, int32(0), l1, v359, v38)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L4
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v389 = F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m, int32(6), v13+int32(888), v13+int32(152), v13+int32(156), v321, v13+int32(884), v345, int32(0), l1, v359, v38)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L4
	} else {
		goto L86
	}
L83:
	;
	v373 = v370 - int32(1001)
	if base.Ui32(int32(3)) < base.Ui32(v373) {
		v400 = v370
		goto L75
	} else {
		goto L84
	}
L84:
	;
	if v373 == int32(2) {
		v400 = v370
		goto L75
	} else {
		goto L85
	}
L85:
	;
	v400 = int32(1000)
	goto L75
L86:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 884, 4)))
	if v391 == int32(0) {
		v400 = v389
		goto L75
	} else {
		goto L87
	}
L87:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8700055), int32(8705700), int32(980))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L4
	} else {
		goto L88
	}
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	v408 = v402
	goto L92
L90:
	;
	goto L91
L91:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 8, 4)))
	if v427 == int32(0) {
		v556 = v400
		goto L5
	} else {
		goto L96
	}
L92:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v321, v408)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L4
	} else {
		goto L94
	}
L93:
	;
	goto L91
L94:
	;
	if v413 != 0 {
		v408 = v413
		goto L92
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v435 = v427
	goto L97
L97:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v426, v435)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L4
	} else {
		goto L99
	}
L98:
	;
	v556 = v400
	goto L5
L99:
	;
	if v440 != 0 {
		v435 = v440
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v457 = F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, int32(6), v13+int32(888), v13+int32(152), v13+int32(156), l3, v13+int32(4), v13+int32(12), int32(0), l1, v38)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L4
	} else {
		goto L103
	}
L102:
	;
	if v477 != 0 {
		goto L107
	} else {
		goto L108
	}
L103:
	;
	if v457 != int32(1000) {
		v477 = v457
		goto L102
	} else {
		goto L104
	}
L104:
	;
	if v180 != int32(10) {
		v477 = v457
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v475 = F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, int32(6), v13+int32(888), v13+int32(152), v13+int32(156), l3, v13+int32(4), v13+int32(12), int32(0), l1, v38)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L4
	} else {
		goto L106
	}
L106:
	;
	v477 = v475
	goto L102
L107:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4)))
	if v528 == int32(0) {
		v556 = v477
		goto L5
	} else {
		goto L114
	}
L108:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 900, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 172, 4)))
	if v480 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v483 = v479 + int32(172)
	goto L111
L110:
	;
	v483 = int32(0)
	goto L111
L111:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 168, 4)))
	v485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 56, 8)))
	v486 = int64(56)
	v488 = int64(65280)
	v490 = int64(40)
	v493 = int64(16711680)
	v495 = int64(24)
	v497 = int64(4278190080)
	v499 = int64(8)
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 72, 8)))
	if base.Ui64(v521) <= base.Ui64(v485<<(uint(v486)%64)|v485&v488<<(uint(v490)%64)|(v485&v493<<(uint(v495)%64)|v485&v497<<(uint(v499)%64))|(int64(base.Ui64(v485)>>(uint(v499)%64))&v497|int64(base.Ui64(v485)>>(uint(v495)%64))&v493|(int64(base.Ui64(v485)>>(uint(v490)%64))&v488|int64(base.Ui64(v485)>>(uint(v486)%64))))) {
		goto L107
	} else {
		goto L112
	}
L112:
	;
	F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, v479, v483, v521, v38)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L4
	} else {
		goto L113
	}
L113:
	;
	goto L107
L114:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 8, 4)))
	if v531 == int32(0) {
		v556 = v477
		goto L5
	} else {
		goto L115
	}
L115:
	;
	v539 = v531
	goto L116
L116:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v528, v539)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L4
	} else {
		goto L118
	}
L117:
	;
	v556 = v477
	goto L5
L118:
	;
	if v544 != 0 {
		v539 = v544
		goto L116
	} else {
		goto L119
	}
L119:
	;
	goto L117
L120:
	;
	v556 = int32(17)
	goto L5
L121:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 928, 4)))
	if v573 != 0 {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	F_dlfree(m, v560)
	mBase = m.M
	goto L121
L123:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v564 == int32(0) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v568 = F_malloc_usable_size(m, v560)
	mBase = m.M
	v571 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v568))
	goto L122
L125:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v573, int32(1))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L4
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v577 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 936, 4))) = v577
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 928, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 976, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 968, 4))) = v577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 900, 4))) = v577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 892, 4))) = v577
	F__ZN5mtr_t6commitEv(m, v38)
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L4
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	goto L3
L130:
	;
	return int32(0)
L131:
	;
	{
		m.ExcTag = uint32(v601)
		m.ExcVals[0] = uint64(v602)
		m.ExcPending = 1
	}
	goto L130
L132:
	;
	m.G0 = v13 + int32(992)
	return v556
}
