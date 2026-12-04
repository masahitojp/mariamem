package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_dynamic_column_create_many_internal_fmt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27, v27__h uint64
	_, _ = v27, v27__h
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
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v138 int32
	_ = v138
	var v143 int64
	_ = v143
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v153 int32
	_ = v153
	var v155 int64
	_ = v155
	var v158 int64
	_ = v158
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v167 int32
	_ = v167
	var v169 int64
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299, v299__h uint64
	_, _ = v299, v299__h
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v398 int32
	_ = v398
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v534 int32
	_ = v534
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v554 int64
	_ = v554
	var v562 int32
	_ = v562
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(80)
	m.G0 = v19
	base.MemoryFill(m, v19+int32(12), v7, int32(68))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = l5
	if l4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27, v27__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v27, v27__h)
	goto L3
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = int64(0)
	v37 = l5*int32(48) + int32(16215600)
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v19 + int32(80)
	return v562
L5:
	;
	v44 = l3
	v45 = v7
	v47 = v7
	v48 = v7
	v49 = v7
	goto L8
L6:
	;
	v242 = v7
	v243 = v7
	v244 = v7
	goto L7
L7:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 40, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32) int32)(m, v244)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L67
	} else {
		goto L70
	}
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v54 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v221
	v242 = v221
	v243 = v222
	v244 = v223
	goto L7
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	switch v61 - int32(1) {
	case 0:
		goto L24
	case 1:
		goto L23
	case 2:
		v196 = int32(8)
		goto L14
	case 3:
		goto L22
	case 4:
		goto L21
	case 5:
		goto L18
	case 6:
		goto L17
	case 7:
		goto L16
	case 8:
		goto L15
	default:
		goto L20
	}
L11:
	;
	v221 = v47
	v222 = v48
	v223 = v49
	goto L12
L12:
	;
	v228 = v45 + int32(1)
	if l1 != v228 {
		v44 = v44 - int32(-64)
		v45 = v228
		v47 = v221
		v48 = v222
		v49 = v223
		goto L8
	} else {
		goto L69
	}
L13:
	;
	if v208 == int32(-1) {
		goto L64
	} else {
		goto L65
	}
L14:
	;
	v208 = v196
	goto L13
L15:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v196 = v193
	goto L14
L16:
	;
	if l5 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L17:
	;
	v208 = int32(3)
	goto L13
L18:
	;
	if l5 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L19:
	;
	v138 = int32(-1)
	if v121 < int32(0) {
		v196 = v138
		goto L14
	} else {
		goto L44
	}
L20:
	;
	v208 = int32(0)
	goto L13
L21:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	v123 = v121 + v122
	if v123 != 0 {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	if base.Ui32(v104) < base.Ui32(int32(128)) {
		v118 = int32(1)
		goto L33
	} else {
		goto L34
	}
L23:
	;
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
	if v85 == int64(0) {
		goto L20
	} else {
		goto L29
	}
L24:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
	v66 = v64 << (uint(int64(1)) % 64)
	v68 = v64 >> (uint(int64(63)) % 64)
	if v66 == v68 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v74 = int32(0)
	v75 = v68 ^ v66
	goto L26
L26:
	;
	v80 = v74 + int32(1)
	v82 = int64(base.Ui64(v75) >> (uint(int64(8)) % 64))
	if v82 != int64(0) {
		v74 = v80
		v75 = v82
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v196 = v80
	goto L14
L28:
	;
	goto L27
L29:
	;
	v91 = int32(0)
	v92 = v85
	goto L30
L30:
	;
	v97 = v91 + int32(1)
	v99 = int64(base.Ui64(v92) >> (uint(int64(8)) % 64))
	if v99 != int64(0) {
		v91 = v97
		v92 = v99
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v196 = v97
	goto L14
L32:
	;
	goto L31
L33:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v208 = v118 + v119
	goto L13
L34:
	;
	if base.Ui32(v104) < base.Ui32(int32(16384)) {
		v118 = int32(2)
		goto L33
	} else {
		goto L35
	}
L35:
	;
	if base.Ui32(v104) < base.Ui32(int32(2097152)) {
		v118 = int32(3)
		goto L33
	} else {
		goto L36
	}
L36:
	;
	if base.Ui32(v104) < base.Ui32(int32(268435456)) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v117 = int32(4)
	goto L39
L38:
	;
	v117 = int32(5)
	goto L39
L39:
	;
	v118 = v117
	goto L33
L40:
	;
	v125 = v44 + int32(44)
	v126 = F_decimal_is_zero(m, v125)
	mBase = m.M
	if v126 == int32(0) {
		goto L19
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 8))) = int64(0)
	goto L20
L43:
	;
	goto L42
L44:
	;
	if v123 <= int32(0) {
		v196 = v138
		goto L14
	} else {
		goto L45
	}
L45:
	;
	v143 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))))
	v147 = int32(0)
	v148 = v143
	goto L46
L46:
	;
	v153 = v147 + int32(1)
	v155 = int64(base.Ui64(v148) >> (uint(int64(7)) % 64))
	if v155 != int64(0) {
		v147 = v153
		v148 = v155
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v158 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4))))
	v161 = v153
	v162 = v158
	goto L49
L48:
	;
	goto L47
L49:
	;
	v167 = v161 + int32(1)
	v169 = int64(base.Ui64(v162) >> (uint(int64(7)) % 64))
	if v169 != int64(0) {
		v161 = v167
		v162 = v169
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v172 = int32(65535)
	v176 = F_decimal_bin_size(m, v123&v172, v121&v172)
	mBase = m.M
	v208 = v176 + v167
	goto L13
L51:
	;
	goto L50
L52:
	;
	v208 = int32(9)
	goto L13
L53:
	;
	goto L54
L54:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	if v183 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v184 = int32(9)
	goto L57
L56:
	;
	v184 = int32(6)
	goto L57
L57:
	;
	v208 = v184
	goto L13
L58:
	;
	v208 = int32(6)
	goto L13
L59:
	;
	goto L60
L60:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	if v191 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v192 = int32(6)
	goto L63
L62:
	;
	v192 = int32(3)
	goto L63
L63:
	;
	v208 = v192
	goto L13
L64:
	;
	v562 = int32(-4)
	goto L4
L65:
	;
	goto L66
L66:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v213 = m.T0[v212].(func(*base.Module, int32, int32) int32)(m, l2, v45)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	return int32(0)
L68:
	;
	v221 = v213 + v47
	v222 = v48 + int32(1)
	v223 = v49 + v208
	goto L12
L69:
	;
	goto L9
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v250
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if base.Ui32(v253) <= base.Ui32(v250) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v562 = int32(-2)
	goto L4
L72:
	;
	goto L73
L73:
	;
	v257 = v250 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v257
	v259 = v257 * v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v259
	if l1 == int32(0) {
		v268 = l5
		goto L74
	} else {
		goto L75
	}
L74:
	;
	if l4 != 0 {
		goto L81
	} else {
		goto L82
	}
L75:
	;
	v265 = F___wrap_malloc(m, l1<<(uint(int32(2))%32))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L67
	} else {
		goto L76
	}
L76:
	;
	if v265 != 0 {
		v268 = v265
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v562 = int32(-3)
	goto L4
L78:
	;
	if v268 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L79:
	;
	v307 = int32(0)
	if v306 != 0 {
		goto L92
	} else {
		goto L93
	}
L80:
	;
	if l1 == int32(0) {
		v562 = v272
		goto L4
	} else {
		goto L91
	}
L81:
	;
	if l1 != 0 {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v269 == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v272 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v272
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v281 = F_dynstr_realloc(m, l0, v275+v259+v242+v244+int32(80))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L67
	} else {
		goto L84
	}
L84:
	;
	if v281 == int32(0) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	v534 = int32(-3)
	goto L78
L86:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v291 = int32(80)
	v294 = F_init_dynamic_string(m, l0, int32(0), v287+v259+v242+v244+v291, v291)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L67
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v299, v299__h = 0x0, 0x0
	v300 = int32(0)
	base.Simd_p_v128_store(m, l0, v300, v299, v299__h)
	v562 = v300
	goto L4
L89:
	;
	if v294 == int32(0) {
		v306 = v287
		goto L79
	} else {
		goto L90
	}
L90:
	;
	v534 = int32(-3)
	goto L78
L91:
	;
	v306 = v275
	goto L79
L92:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryFill(m, v308, int32(0), v306)
	goto L94
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v306
	v312 = int32(3)
	v313 = l1 & v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	if base.Ui32(v312) <= base.Ui32(l1-int32(1)) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	F_qsort(m, v268, l1, int32(4), v416)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L67
	} else {
		goto L106
	}
L96:
	;
	v327 = l2
	v328 = v268
	v330 = v307
	goto L99
L97:
	;
	v364 = l2
	v367 = v307
	goto L98
L98:
	;
	v383 = v364
	v384 = v268 + v367<<(uint(int32(2))%32)
	v387 = v313
	goto L103
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = v327
	v338 = int32(4)
	v340 = v327 + v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+v338)), 0, 4))) = v340
	v344 = v340 + v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(8))), 0, 4))) = v344
	v348 = v344 + v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(12))), 0, 4))) = v348
	v352 = v348 + v314
	v354 = v330 + v338
	if l1&int32(-4) != v354 {
		v327 = v352
		v328 = v328 + int32(16)
		v330 = v354
		goto L99
	} else {
		goto L101
	}
L100:
	;
	if v313 == int32(0) {
		goto L95
	} else {
		goto L102
	}
L101:
	;
	goto L100
L102:
	;
	v364 = v352
	v367 = v354
	goto L98
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v383
	v398 = v387 - int32(1)
	if v398 != 0 {
		v383 = v383 + v314
		v384 = v384 + int32(4)
		v387 = v398
		goto L103
	} else {
		goto L105
	}
L104:
	;
	goto L95
L105:
	;
	goto L104
L106:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v421 = l1 - int32(1)
	if v421 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v429 = v268
	v432 = v421
	goto L110
L108:
	;
	goto L109
L109:
	;
	v468 = m.T0[v419].(func(*base.Module, int32) int32)(m, v268+v421<<(uint(int32(2))%32))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L67
	} else {
		goto L117
	}
L110:
	;
	v438 = int32(-4)
	v439 = m.T0[v419].(func(*base.Module, int32) int32)(m, v429)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L67
	} else {
		goto L112
	}
L111:
	;
	goto L109
L112:
	;
	if v439 != 0 {
		v534 = v438
		goto L78
	} else {
		goto L113
	}
L113:
	;
	v442 = v429 + int32(4)
	v443 = m.T0[v416].(func(*base.Module, int32, int32) int32)(m, v429, v442)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L67
	} else {
		goto L114
	}
L114:
	;
	if v443 == int32(0) {
		v534 = v438
		goto L78
	} else {
		goto L115
	}
L115:
	;
	v448 = v432 - int32(1)
	if v448 != 0 {
		v429 = v442
		v432 = v448
		goto L110
	} else {
		goto L116
	}
L116:
	;
	goto L111
L117:
	;
	if v468 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v534 = int32(-4)
	goto L78
L119:
	;
	goto L120
L120:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	m.T0[v473].(func(*base.Module, int32, int32))(m, l0, v19+int32(12))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L67
	} else {
		goto L121
	}
L121:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v476 + (v477 + v478)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = v482
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = v484
	v489 = l1
	v495 = v268
	goto L122
L122:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	v506 = base.I32_div_u_s(v504-l2, v314)
	v509 = l3 + v506<<(uint(int32(6))%32)
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	if v510 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v534 = int32(0)
	goto L78
L124:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
	v516 = m.T0[v515].(func(*base.Module, int32, int32, int32, int32) int32)(m, v19+int32(12), v504, v509, v513-(v477+(v478+v306)))
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L67
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v526 = v489 - int32(1)
	if v526 != 0 {
		v489 = v526
		v495 = v495 + int32(4)
		goto L122
	} else {
		goto L133
	}
L127:
	;
	if v516 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v534 = int32(-1)
	goto L78
L129:
	;
	goto L130
L130:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4)))
	v520 = F_data_store(m, l0, v509, v519)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L67
	} else {
		goto L131
	}
L131:
	;
	if v520 != 0 {
		v534 = v520
		goto L78
	} else {
		goto L132
	}
L132:
	;
	goto L126
L133:
	;
	goto L123
L134:
	;
	v562 = v534
	goto L4
L135:
	;
	F_dlfree(m, v268)
	mBase = m.M
	goto L134
L136:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v547 == int32(0) {
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v551 = F_malloc_usable_size(m, v268)
	mBase = m.M
	v554 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v551))
	goto L135
}
func F_pop_dynamic(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		v9 = v3 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		return v11 + v12*v9
	}
}
func F_write_dynamic_record_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 8)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
	v19 = v16 - v18
	v22 = base.I64_extend_i32_u(l2 + int32(20))
	if base.Ui64(v22) <= base.Ui64(v19) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(32)
	return v71
L2:
	;
	v40 = l2
	goto L6
L3:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	if base.Ui64(v22) <= base.Ui64(v24+v19+v26*int64(-20)) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v31 = m.G1
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(368))), 0, 4)))
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(135)
	v71 = int32(1)
	goto L1
L6:
	;
	v44 = int32(1)
	v49 = F__mi_find_writepos(m, l0, v40, v9+int32(8), v9+int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v71 = int32(0)
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v49 != 0 {
		v71 = v44
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))))
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v59 = int64(-1)
	goto L13
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 88, 8)))
	v59 = v58
	goto L13
L13:
	;
	v66 = F__mi_write_part_record(m, l0, v54, v55, v59, v9+int32(28), v9+int32(24), v9+int32(20))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	if v66 != 0 {
		v71 = v44
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	if v68 != 0 {
		v40 = v68
		goto L6
	} else {
		goto L16
	}
L16:
	;
	goto L7
}
