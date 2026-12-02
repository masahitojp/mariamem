package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_REDO_INSERT_ROW_BLOBS(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int64
	_ = v6
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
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
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v204 int64
	_ = v204
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int64
	_ = v231
	var v234 int64
	_ = v234
	var v239 int32
	_ = v239
	var v243 int64
	_ = v243
	var v248 int32
	_ = v248
	var v249 int64
	_ = v249
	var v253 int64
	_ = v253
	var v259 int32
	_ = v259
	var v274 int32
	_ = v274
	var v276 int64
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int64
	_ = v282
	var v283 int64
	_ = v283
	var v284 int64
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int64
	_ = v338
	var v342 int64
	_ = v342
	var v345 int64
	_ = v345
	var v348 int64
	_ = v348
	var v352 int64
	_ = v352
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int64
	_ = v363
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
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
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v403 int32
	_ = v403
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v441 int64
	_ = v441
	var v443 int64
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v455 int32
	_ = v455
	var v467 int32
	_ = v467
	var v468 int64
	_ = v468
	var v472 int64
	_ = v472
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v504 int32
	_ = v504
	var v505 int64
	_ = v505
	var v509 int64
	_ = v509
	var v530 int32
	_ = v530
	var v542 int64
	_ = v542
	var v546 int64
	_ = v546
	var v604 int32
	_ = v604
	var v608 int64
	_ = v608
	var v612 int32
	_ = v612
	var v613 int64
	_ = v613
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v681 int32
	_ = v681
	v2 = int32(0)
	v6 = int64(0)
	v36 = m.G0
	v38 = v36 - int32(96)
	m.G0 = v38
	v40 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v38 + int32(96)
	return v681
L2:
	;
	return int32(0)
L3:
	;
	if v40 == int32(0) {
		v681 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 1))))
	if v47&int32(2) != 0 {
		v681 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v54) < base.Ui32(v52) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v67 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v52
	v58 = int32(27394352)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v62 = F_my_realloc(m, v60, v52, int32(80))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v67 = v66
	goto L6
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v62
	v67 = v62
	goto L6
L11:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v670, int32(8950918), int32(0))
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L2
	} else {
		goto L95
	}
L12:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394424, 0, 8)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v95 = m.G0
	v97 = v95 - int32(16)
	m.G0 = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 336, 4))) = v100 | int32(385)
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 2128, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1464, 4)))
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(88))), 0, 4))) = v109
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(92))), 0, 4))) = v113
	if v113 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v71 = l0 + int32(16)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v73 = F_translog_read_record(m, v68, int32(0), v72, v67)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L2
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v79, int32(8661284), int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L2
	} else {
		goto L18
	}
L16:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v73 == v75 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v640 = int32(1)
	goto L11
L19:
	;
	m.G0 = v97 + int32(16)
	if v604 != 0 {
		v640 = int32(1)
		goto L11
	} else {
		goto L91
	}
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(80))), 0, 8))) = v542
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(72))), 0, 8))) = v546
	v604 = int32(0)
	goto L19
L21:
	;
	v542 = int64(-1)
	v546 = v6
	goto L20
L22:
	;
	goto L23
L23:
	;
	v120 = v106 - v105 - int32(12)
	v122 = v89 + int32(6)
	v130 = v99 + int32(1920)
	v134 = v40 + int32(768)
	v137 = base.I32_wrap_i64(int64(base.Ui64(v87) >> (uint(int64(48)) % 64)))
	v140 = base.I32_wrap_i64(int64(base.Ui64(v87) >> (uint(int64(32)) % 64)))
	v145 = v122
	v155 = v122 + v109*int32(7) + v113<<(uint(int32(2))%32)
	v156 = int64(-1)
	v160 = v6
	v161 = v113
	goto L24
L24:
	;
	v181 = v145 + int32(4)
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 2))))
	if v182 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v542 = v505
	v546 = v509
	goto L20
L26:
	;
	v530 = v161 - int32(1)
	if v530 != 0 {
		v145 = v494
		v155 = v504
		v156 = v505
		v160 = v509
		v161 = v530
		goto L24
	} else {
		goto L90
	}
L27:
	;
	v494 = v181
	v504 = v155
	v505 = v156
	v509 = v160
	goto L26
L28:
	;
	goto L29
L29:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 2, 2))))
	v189 = v181
	v197 = v182
	v199 = v155
	v200 = v156
	v204 = v160
	goto L30
L30:
	;
	v225 = v197 - int32(1)
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 5, 2))))
	if v226 == int32(0) {
		v467 = v199
		v468 = v200
		v472 = v204
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v494 = v493
	v504 = v467
	v505 = v468
	v509 = v472
	goto L26
L32:
	;
	v493 = v189 + int32(7)
	if v225 != 0 {
		v189 = v493
		v197 = v225
		v199 = v467
		v200 = v468
		v204 = v472
		goto L30
	} else {
		goto L89
	}
L33:
	;
	v231 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))))
	v234 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(4))), 0, 1))))
	v239 = v120
	v243 = v231 | v234<<(uint(int64(32))%64)
	v248 = v199
	v249 = v200
	v253 = v204
	v259 = v226 - int32(1)
	goto L34
L34:
	;
	if v225|v259 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	F__ma_mark_file_crashed(m, v99)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L2
	} else {
		goto L88
	}
L36:
	;
	goto L35
L37:
	;
	v274 = v239
	goto L39
L38:
	;
	v274 = v120 - v186
	goto L39
L39:
	;
	v276 = v243 + int64(1)
	v278 = F__ma_redo_not_needed_for_page(m, v104&int32(65535), v90, v243, int32(0))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L2
	} else {
		goto L40
	}
L40:
	;
	if v278 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v282 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1464, 4))))
	v283 = v276 * v282
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 64, 8)))
	if base.Ui64(v284) < base.Ui64(v283) {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	goto L43
L43:
	;
	if base.Ui64(v243) < base.Ui64(v253) {
		goto L81
	} else {
		goto L82
	}
L44:
	;
	v430 = F___pthread_mutex_lock(m, v130)
	mBase = m.M
	v432 = F__ma_bitmap_set_full_page_bits(m, v40, v99+int32(1824), v243, int32(1))
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L2
	} else {
		goto L79
	}
L45:
	;
	v390 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 7, 1))) = uint8(v390)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 3, 4))) = base.I32_wrap_i64(v87)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 2, 1))) = uint8(v137)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 2))) = uint16(v140)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 2128, 4)))
	if v395 != 0 {
		goto L68
	} else {
		goto L69
	}
L46:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 2128, 4)))
	v378 = v376 + int32(12)
	if v378 != 0 {
		goto L65
	} else {
		goto L66
	}
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 64, 8))) = v283
	v287 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1117, 1))) = uint8(v287)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 600, 4)))
	v372 = v287
	v373 = int32(0)
	v374 = v291
	goto L46
L48:
	;
	goto L49
L49:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1196, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 228, 4))) = v293 & int32(-17)
	v297 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1548, 1))) = uint8(v297)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1196, 4)))
	v300 = int32(0)
	v304 = F_pagecache_read(m, v299, v134, v243, v300, v300, v297, int32(4), v97)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L2
	} else {
		goto L50
	}
L50:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1196, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 228, 4))) = v307
	v309 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1548, 1))) = uint8(v309)
	if v304 == v309 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 24, 4)))
	v372 = int32(3)
	v373 = int32(6)
	v374 = v370
	goto L46
L52:
	;
	v313 = m.G1
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(368))), 0, 4)))
	goto L55
L53:
	;
	goto L54
L54:
	;
	v342 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 3, 4))))
	v345 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(2))), 0, 1))))
	v348 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 2))))
	v352 = v342 | (v345<<(uint(int64(48))%64) | v348<<(uint(int64(32))%64))
	if v352 < v87 {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	if v317 == int32(175) {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	v320 = m.G1
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(368))), 0, 4)))
	goto L57
L57:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	if v324 == int32(176) {
		goto L51
	} else {
		goto L58
	}
L58:
	;
	v327 = m.G1
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+int32(368))), 0, 4)))
	goto L59
L59:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	if v331 == int32(192) {
		goto L51
	} else {
		goto L60
	}
L60:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1196, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v338 = int64(0)
	F_pagecache_unlock_by_link(m, v334, v335, int32(6), int32(3), v338, v338, int32(0))
	mBase = m.M
	goto L36
L61:
	;
	v385 = v304
	v386 = int32(3)
	v389 = int32(6)
	goto L45
L62:
	;
	goto L63
L63:
	;
	F_check_skipped_lsn(m, v40, v352, int32(1), v243)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L2
	} else {
		goto L64
	}
L64:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1196, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v363 = int64(0)
	F_pagecache_unlock_by_link(m, v359, v360, int32(6), int32(3), v363, v363, int32(0))
	mBase = m.M
	goto L44
L65:
	;
	base.MemoryFill(m, v374, int32(0), v378)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v381 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 9, 1))) = uint8(v381)
	v383 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 7, 2))) = uint16(v383)
	v385 = v374
	v386 = v372
	v389 = v373
	goto L45
L68:
	;
	base.MemoryFill(m, v385+int32(8), int32(0), v395)
	goto L70
L69:
	;
	goto L70
L70:
	;
	if v274 == v120 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if v274 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	if v186 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1464, 4)))
	base.MemoryFill(m, v385+v403+(int32(0)-v186)-int32(4), int32(0), v186)
	goto L71
L74:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 2128, 4)))
	base.MemoryCopy(m, v385+v410+int32(8), v248, v274)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1196, 4)))
	v416 = int32(0)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 72, 4)))
	v423 = F_pagecache_write_part(m, v415, v134, v243, v416, v385, int32(1), v389, v386, v416, v416, int64(0), v416, v422)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L2
	} else {
		goto L77
	}
L77:
	;
	if v423 != 0 {
		goto L36
	} else {
		goto L78
	}
L78:
	;
	goto L44
L79:
	;
	v434 = F___pthread_mutex_unlock(m, v130)
	mBase = m.M
	if v432 != 0 {
		goto L36
	} else {
		goto L80
	}
L80:
	;
	goto L43
L81:
	;
	v441 = v253
	goto L83
L82:
	;
	v441 = v243
	goto L83
L83:
	;
	if base.Ui64(v249) < base.Ui64(v243) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v443 = v249
	goto L86
L85:
	;
	v443 = v243
	goto L86
L86:
	;
	v444 = v274 + v248
	v446 = v259 - int32(1)
	if v446 != int32(-1) {
		v239 = v274
		v243 = v276
		v248 = v444
		v249 = v443
		v253 = v441
		v259 = v446
		goto L34
	} else {
		goto L87
	}
L87:
	;
	v467 = v444
	v468 = v443
	v472 = v441
	goto L32
L88:
	;
	v604 = int32(1)
	goto L19
L89:
	;
	goto L31
L90:
	;
	goto L25
L91:
	;
	v608 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 8)))
	v612 = F_longlong10_to_str(m, v608, v38+int32(48), int32(-10))
	mBase = m.M
	goto L92
L92:
	;
	v613 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 8)))
	v617 = F_longlong10_to_str(m, v613, v38+int32(16), int32(-10))
	mBase = m.M
	goto L93
L93:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v618
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v620
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v38 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v38 + int32(16)
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v630, int32(8506658), v38)
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L2
	} else {
		goto L94
	}
L94:
	;
	v640 = int32(0)
	goto L11
L95:
	;
	v681 = v640
	goto L1
}
func F_exec_REDO_LOGREC_REDO_PURGE_ROW_HEAD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	v2 = int32(0)
	v4 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 == int32(0) {
			v23 = v2
			return v23
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 336, 1))))
			if v11&int32(2) != 0 {
				v23 = v2
				return v23
			} else {
				v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394424, 0, 8)))
				v19 = F__ma_apply_redo_purge_row_head_or_tail(m, v4, v15, int32(1), l0+int32(22))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v23 = base.B2i32(v19 != int32(0))
					return v23
				}
			}
		}
	}
}
