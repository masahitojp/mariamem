package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_check_keys_in_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v180 int64
	_ = v180
	var v185 int32
	_ = v185
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int64
	_ = v284
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v294 int64
	_ = v294
	var v299 int32
	_ = v299
	var v305 int64
	_ = v305
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v336 int32
	_ = v336
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v398 int64
	_ = v398
	var v412 int32
	_ = v412
	var v413 int64
	_ = v413
	var v417 int32
	_ = v417
	var v421 int64
	_ = v421
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v539 int32
	_ = v539
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v573 int64
	_ = v573
	var v592 int32
	_ = v592
	v16 = m.G0
	v18 = v16 - int32(80)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v21 + base.I32_wrap_i64(l3)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 8)))
	v27 = v25 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 8))) = v27
	v30 = base.I64_rem_u_s(v27, int64(100000))
	if v30 == int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v33&int32(128) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v57 = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
	if v58 == v57 {
		v592 = v57
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v37 = v18 + int32(48)
	v39 = F_longlong10_to_str(m, v27, v37, int32(-10))
	mBase = m.M
	goto L7
L5:
	;
	v53 = v27
	goto L6
L6:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8)))
	F__ma_report_progress(m, l0, v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L8
	} else {
		goto L11
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v37
	F_printf(m, int32(8931090), v18+int32(16))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
	v50 = F_fflush(m, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 8)))
	v53 = v52
	goto L6
L11:
	;
	goto L3
L12:
	;
	m.G0 = v18 + int32(80)
	return v592
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1120, 4)))
	if l2 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v63 = l3 & int64(255)
	v65 = int64(base.Ui64(l3) >> (uint(int64(8)) % 64))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
	v74 = v61 + int32(112)
	v78 = v58
	v79 = int64(0)
	v80 = int32(0)
	v82 = int32(1)
	goto L18
L15:
	;
	goto L16
L16:
	;
	v412 = v58
	v413 = int64(0)
	v417 = v61
	goto L88
L17:
	;
	v592 = int32(-1)
	goto L12
L18:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 288, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(v79)%64))&int64(1)) != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v592 = int32(0)
	goto L12
L20:
	;
	v93 = v74 - int32(68)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v94 == int32(4) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v390 = v78
	goto L22
L22:
	;
	v398 = v79 + int64(1)
	if base.Ui64(v398) < base.Ui64(base.I64_extend_i32_u(v390)) {
		v74 = v74 + int32(116)
		v78 = v390
		v79 = v398
		v80 = v80 + int32(8)
		v82 = v82 + int32(1)
		goto L18
	} else {
		goto L87
	}
L23:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
	v390 = v389
	goto L22
L24:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 604, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, l1, v18+int32(28), v82-int32(1), v101, l4, l3, int64(0))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 356, 4))) = v106
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v108 == int32(2) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v123 == int32(0) {
		goto L23
	} else {
		goto L32
	}
L27:
	;
	v113 = F_maria_rtree_find_first(m, l1, v18+int32(28))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L8
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v80)), 0, 8)))
	v121 = F__ma_search(m, l1, v18+int32(28), int32(4), v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L8
	} else {
		goto L31
	}
L30:
	;
	v123 = v113
	goto L26
L31:
	;
	v123 = v121
	goto L26
L32:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+int32(1480))), 0, 4)))
	if v129 != int32(3) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v18 + int32(48)
	F__ma_check_print_error(m, l0, int32(8695836), v18)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L8
	} else {
		goto L80
	}
L34:
	;
	v135 = F_longlong10_to_str(m, l3, v18+int32(48), int32(-10))
	mBase = m.M
	goto L37
L35:
	;
	goto L36
L36:
	;
	v137 = v18 + int32(48)
	v143 = m.G0
	v145 = v143 - int32(80)
	if int64(0) <= v65 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	goto L33
L38:
	;
	v248 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v248)
	v251 = v243 + int32(1)
	v257 = m.G0
	v259 = v257 - int32(80)
	if int64(0) <= v63 {
		goto L62
	} else {
		goto L63
	}
L39:
	;
	goto L38
L40:
	;
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 64, 1))) = uint8(v164)
	v167 = v145 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v65) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	if v65 != int64(0) {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L41
L44:
	;
	v158 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 2))) = uint16(v158)
	v243 = v18 + int32(49)
	goto L39
L45:
	;
	v230 = v137 - int32(1)
	v231 = v222
	goto L56
L46:
	;
	v170 = v65
	v173 = v167
	goto L49
L47:
	;
	v191 = v65
	v194 = v167
	goto L48
L48:
	;
	v201 = base.I32_wrap_i64(v191)
	v202 = v194
	goto L53
L49:
	;
	v178 = v173 - int32(1)
	v180 = base.I64_div_u_s(v170, int64(10))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v170+v180*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v185)
	if base.Ui64(int64(21474836479)) < base.Ui64(v170) {
		v170 = v180
		v173 = v178
		goto L49
	} else {
		goto L51
	}
L50:
	;
	if base.Ui64(v170) < base.Ui64(int64(10)) {
		v222 = v178
		goto L45
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	v191 = v180
	v194 = v178
	goto L48
L53:
	;
	v207 = v202 - int32(1)
	v209 = base.I32_div_u_s(v201, int32(10))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v209*int32(246)+v201)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))) = uint8(v215)
	if base.Ui32(int32(9)) < base.Ui32(v201) {
		v201 = v209
		v202 = v207
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v222 = v207
	goto L45
L55:
	;
	goto L54
L56:
	;
	v235 = int32(1)
	v236 = v230 + v235
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))) = uint8(v237)
	if v237 != 0 {
		v230 = v236
		v231 = v231 + v235
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v243 = v236
	goto L39
L58:
	;
	goto L57
L59:
	;
	goto L33
L60:
	;
	goto L59
L61:
	;
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 64, 1))) = uint8(v278)
	v281 = v259 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v63) {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	if v63 != int64(0) {
		goto L61
	} else {
		goto L65
	}
L63:
	;
	goto L62
L65:
	;
	v272 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 2))) = uint16(v272)
	goto L60
L66:
	;
	v344 = v251 - int32(1)
	v345 = v336
	goto L77
L67:
	;
	v284 = v63
	v287 = v281
	goto L70
L68:
	;
	v305 = v63
	v308 = v281
	goto L69
L69:
	;
	v315 = base.I32_wrap_i64(v305)
	v316 = v308
	goto L74
L70:
	;
	v292 = v287 - int32(1)
	v294 = base.I64_div_u_s(v284, int64(10))
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v284+v294*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v299)
	if base.Ui64(int64(21474836479)) < base.Ui64(v284) {
		v284 = v294
		v287 = v292
		goto L70
	} else {
		goto L72
	}
L71:
	;
	if base.Ui64(v284) < base.Ui64(int64(10)) {
		v336 = v292
		goto L66
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v305 = v294
	v308 = v292
	goto L69
L74:
	;
	v321 = v316 - int32(1)
	v323 = base.I32_div_u_s(v315, int32(10))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v323*int32(246)+v315)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))) = uint8(v329)
	if base.Ui32(int32(9)) < base.Ui32(v315) {
		v315 = v323
		v316 = v321
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v336 = v321
	goto L66
L76:
	;
	goto L75
L77:
	;
	v349 = int32(1)
	v350 = v344 + v349
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v351)
	if v351 != 0 {
		v344 = v350
		v345 = v345 + v349
		goto L77
	} else {
		goto L79
	}
L78:
	;
	goto L60
L79:
	;
	goto L78
L80:
	;
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v370&int32(16) != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	F__ma_print_key(m, v67, v18+int32(28))
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L8
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100848, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100848, 4))) = v377 + int32(1)
	if int32(20) < v377 {
		goto L17
	} else {
		goto L85
	}
L84:
	;
	goto L83
L85:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v383&int32(16) == int32(0) {
		goto L17
	} else {
		goto L86
	}
L86:
	;
	goto L23
L87:
	;
	goto L19
L88:
	;
	v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 288, 8)))
	if int64(base.Ui64(v421)>>(uint(v413)%64))&int64(1) == int64(0) {
		v561 = v412
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v592 = int32(0)
	goto L12
L90:
	;
	v573 = v413 + int64(1)
	if base.Ui64(v573) < base.Ui64(base.I64_extend_i32_u(v561)) {
		v412 = v561
		v413 = v573
		v417 = v417 + int32(116)
		goto L88
	} else {
		goto L108
	}
L91:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 44, 1))))
	if v427 == int32(4) {
		v561 = v412
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v432 = base.I32_wrap_i64(v413)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 604, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 112, 4)))
	v436 = m.T0[v435].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, l1, v18+int32(28), v432, v433, l4, l3, int64(0))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L8
	} else {
		goto L93
	}
L93:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 356, 4))) = v438
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	if v440 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v550 = l0 + int32(1772) + v432<<(uint(int32(2))%32)
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = v551 + v539
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 892, 4)))
	v561 = v554
	goto L90
L95:
	;
	v539 = int32(0)
	goto L94
L96:
	;
	goto L97
L97:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	v446 = v440 & int32(3)
	v447 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v440) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v454 = v444
	v458 = v447
	v460 = v440 & int32(-4)
	goto L101
L99:
	;
	v497 = v444
	v501 = v447
	goto L100
L100:
	;
	v512 = v497
	v516 = v501
	v520 = v446
	goto L105
L101:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+int32(3))), 0, 1))))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+int32(2))), 0, 1))))
	v473 = int32(1)
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v473)), 0, 1))))
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))))
	v488 = v469 + base.I32_rotl(v472+base.I32_rotl(v475+base.I32_rotl(v476+base.I32_rotl(v458, v473), v473), v473), v473)
	v489 = int32(4)
	v490 = v454 + v489
	v492 = v460 - v489
	if v492 != 0 {
		v454 = v490
		v458 = v488
		v460 = v492
		goto L101
	} else {
		goto L103
	}
L102:
	;
	if v446 == int32(0) {
		v539 = v488
		goto L94
	} else {
		goto L104
	}
L103:
	;
	goto L102
L104:
	;
	v497 = v490
	v501 = v488
	goto L100
L105:
	;
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 1))))
	v526 = int32(1)
	v528 = v525 + base.I32_rotl(v516, v526)
	v532 = v520 - v526
	if v532 != 0 {
		v512 = v512 + v526
		v516 = v528
		v520 = v532
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v539 = v528
	goto L94
L107:
	;
	goto L106
L108:
	;
	goto L89
}
func F_keys_compare_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1120, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v12*int32(116))), 72, 4)))
	v21 = F_ha_key_cmp(m, v16, l1, l2, int32(65535), int32(4), v7+int32(8))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v21
	}
}
