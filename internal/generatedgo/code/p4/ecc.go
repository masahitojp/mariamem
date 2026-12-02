package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_EccEnumToNID(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = l0 - int32(1)
	if base.Ui32(v5) <= base.Ui32(int32(26)) {
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5<<(uint(int32(1))%32)+int32(15928232))), 0, 2))))
		v13 = v12
	} else {
		v13 = int32(-1)
	}
	return v13
}
func F__ecc_is_point(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v584 int32
	_ = v584
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v604 int32
	_ = v604
	v6 = m.G0
	v8 = v6 - int32(4128)
	m.G0 = v8
	v11 = v8 + int32(2064)
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	goto L20
L2:
	;
	v16 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v16
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v16)
	v22 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v22)
	goto L4
L3:
	;
	goto L4
L4:
	;
	if v8 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v24 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v24
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v24)
	v30 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v30)
	goto L7
L6:
	;
	goto L7
L7:
	;
	goto L9
L9:
	;
	goto L10
L10:
	;
	goto L12
L12:
	;
	goto L13
L13:
	;
	goto L15
L15:
	;
	goto L16
L16:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	goto L1
L20:
	;
	v68 = l0 + int32(2060)
	v70 = v8 + int32(2064)
	v73 = int32(-98)
	if v68 == int32(0) {
		v95 = v73
		goto L25
	} else {
		goto L26
	}
L22:
	;
	m.G0 = v8 + int32(4128)
	return v568
L23:
	;
	v570 = v8 + int32(2064)
	if v570 != 0 {
		goto L200
	} else {
		goto L201
	}
L24:
	;
	if v95 != 0 {
		v568 = v95
		goto L23
	} else {
		goto L33
	}
L25:
	;
	goto L24
L26:
	;
	if v70 == int32(0) {
		v95 = v73
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2, 2))))
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))))
	if base.Ui32(v78) < base.Ui32(v79<<(uint(int32(1))%32)) {
		v95 = v73
		goto L25
	} else {
		goto L28
	}
L28:
	;
	if v79 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))) = uint8(v92)
	v95 = v92
	goto L25
L30:
	;
	v85 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))) = uint16(v85)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v85
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))) = uint8(v85)
	goto L29
L31:
	;
	goto L32
L32:
	;
	F__sp_sqr(m, v68, v70)
	mBase = m.M
	goto L29
L33:
	;
	v99 = int32(-98)
	if l0 == int32(0) {
		v121 = v99
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v121 != 0 {
		v568 = v121
		goto L23
	} else {
		goto L43
	}
L35:
	;
	goto L34
L36:
	;
	if v8 == int32(0) {
		v121 = v99
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))))
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v104) < base.Ui32(v105<<(uint(int32(1))%32)) {
		v121 = v99
		goto L35
	} else {
		goto L38
	}
L38:
	;
	if v105 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v118)
	v121 = v118
	goto L35
L40:
	;
	v111 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v111)
	goto L39
L41:
	;
	goto L42
L42:
	;
	F__sp_sqr(m, l0, v8)
	mBase = m.M
	goto L39
L43:
	;
	v125 = int32(-98)
	if v8 == int32(0) {
		v150 = v125
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v154 != 0 {
		v568 = v154
		goto L23
	} else {
		goto L58
	}
L45:
	;
	v154 = v150
	goto L44
L46:
	;
	if l2 == int32(0) {
		v150 = v125
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if v8 == int32(0) {
		v150 = v125
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if l2 == v8 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if base.Ui32(int32(512)) < base.Ui32(v132) {
		v150 = v125
		goto L45
	} else {
		goto L57
	}
L50:
	;
	if base.Ui32(int32(512)) < base.Ui32(v132) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v137 = F_sp_div_2(m, v8, l2, int32(0), v8)
	mBase = m.M
	if v137 != 0 {
		v150 = v137
		goto L45
	} else {
		goto L52
	}
L52:
	;
	v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if v138 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v154 = int32(0)
	goto L44
L54:
	;
	goto L55
L55:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v143 == v144 {
		v150 = int32(0)
		goto L45
	} else {
		goto L56
	}
L56:
	;
	v146 = F_sp_add(m, v8, l2, v8)
	mBase = m.M
	v154 = v146
	goto L44
L57:
	;
	v149 = F__sp_mod(m, v8, l2, v8)
	mBase = m.M
	v150 = v149
	goto L45
L58:
	;
	v158 = int32(-98)
	if l0 == int32(0) {
		v193 = v158
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v193 != 0 {
		v568 = v193
		goto L23
	} else {
		goto L75
	}
L60:
	;
	goto L59
L61:
	;
	if v8 == int32(0) {
		v193 = v158
		goto L60
	} else {
		goto L62
	}
L62:
	;
	if v8 == int32(0) {
		v193 = v158
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))))
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v165) < base.Ui32(v166+v167) {
		v193 = v158
		goto L60
	} else {
		goto L64
	}
L64:
	;
	if v166 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v190)
	v193 = int32(0)
	goto L60
L66:
	;
	v171 = v167
	goto L68
L67:
	;
	v171 = int32(0)
	goto L68
L68:
	;
	if v171 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v174 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v174)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v174
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v174)
	v190 = v174
	goto L65
L70:
	;
	goto L71
L71:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))))
	F__sp_mul(m, l0, v8, v8)
	mBase = m.M
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if v186 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v187 = v181 ^ v182
	goto L74
L73:
	;
	v187 = int32(0)
	goto L74
L74:
	;
	v190 = v187
	goto L65
L75:
	;
	v197 = v8 + int32(2064)
	v204 = int32(-98)
	if v197 == int32(0) {
		v291 = v204
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v291 != 0 {
		v568 = v291
		goto L23
	} else {
		goto L112
	}
L77:
	;
	goto L76
L78:
	;
	if v8 == int32(0) {
		v291 = v204
		goto L77
	} else {
		goto L79
	}
L79:
	;
	if l2 == int32(0) {
		v291 = v204
		goto L77
	} else {
		goto L80
	}
L80:
	;
	if v197 == int32(0) {
		v291 = v204
		goto L77
	} else {
		goto L81
	}
L81:
	;
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	if base.Ui32(int32(512)) < base.Ui32(v213) {
		v291 = v204
		goto L77
	} else {
		goto L82
	}
L82:
	;
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if base.Ui32(int32(512)) < base.Ui32(v216) {
		v291 = v204
		goto L77
	} else {
		goto L83
	}
L83:
	;
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(int32(512)) < base.Ui32(v219) {
		v291 = v204
		goto L77
	} else {
		goto L84
	}
L84:
	;
	v222 = m.G0
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if base.Ui32(v225) < base.Ui32(v224) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v291 = v289
	goto L77
L86:
	;
	v227 = v224
	goto L88
L87:
	;
	v227 = v225
	goto L88
L88:
	;
	v229 = v227 + int32(1)
	v231 = v229 & int32(65535)
	v232 = int32(2)
	if base.Ui32(v231) < base.Ui32(v232) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v236 = int32(3)
	goto L91
L90:
	;
	v236 = v231 + v232
	goto L91
L91:
	;
	v243 = v222 - (v236<<(uint(int32(2))%32)+int32(15))&int32(1048560)
	m.G0 = v243
	if base.Ui32(int32(513)) < base.Ui32(v231) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	m.G0 = v222
	v289 = int32(-98)
	goto L85
L93:
	;
	goto L94
L94:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 2, 2))) = uint16(v229)
	v250 = F_sp_sub(m, v197, v8, v243)
	mBase = m.M
	if v250 != 0 {
		v285 = v250
		goto L95
	} else {
		goto L96
	}
L95:
	;
	m.G0 = v222
	v289 = v285
	goto L85
L96:
	;
	if l2 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	m.G0 = v222
	v289 = int32(-98)
	goto L85
L98:
	;
	goto L99
L99:
	;
	if v197 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	m.G0 = v222
	v289 = int32(-98)
	goto L85
L101:
	;
	goto L102
L102:
	;
	v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 2))))
	if l2 == v197 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	if base.Ui32(int32(512)) < base.Ui32(v259&int32(65535)) {
		v285 = int32(-98)
		goto L95
	} else {
		goto L111
	}
L104:
	;
	if base.Ui32(int32(512)) < base.Ui32(v259&int32(65535)) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v266 = F_sp_div_2(m, v243, l2, int32(0), v197)
	mBase = m.M
	if v266 != 0 {
		v285 = v266
		goto L95
	} else {
		goto L106
	}
L106:
	;
	v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	if v267 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	m.G0 = v222
	v289 = int32(0)
	goto L85
L108:
	;
	goto L109
L109:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 1))))
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v273 == v274 {
		v285 = int32(0)
		goto L95
	} else {
		goto L110
	}
L110:
	;
	v276 = F_sp_add(m, v197, l2, v197)
	mBase = m.M
	m.G0 = v222
	v289 = v276
	goto L85
L111:
	;
	v283 = F__sp_mod(m, v243, l2, v197)
	mBase = m.M
	v285 = v283
	goto L95
L112:
	;
	v296 = v8 + int32(2064)
	v299 = F_sp_add(m, v296, l0, v296)
	mBase = m.M
	if v299 != 0 {
		v568 = v299
		goto L23
	} else {
		goto L113
	}
L113:
	;
	v301 = v8 + int32(2064)
	v304 = F_sp_add(m, v301, l0, v301)
	mBase = m.M
	if v304 != 0 {
		v568 = v304
		goto L23
	} else {
		goto L114
	}
L114:
	;
	v306 = v8 + int32(2064)
	v309 = F_sp_add(m, v306, l0, v306)
	mBase = m.M
	if v309 != 0 {
		v568 = v309
		goto L23
	} else {
		goto L115
	}
L115:
	;
	v311 = v8 + int32(2064)
	v316 = int32(-98)
	if v311 == int32(0) {
		v341 = v316
		goto L118
	} else {
		goto L119
	}
L116:
	;
	if v366 != 0 {
		v568 = v366
		goto L23
	} else {
		goto L137
	}
L117:
	;
	if v345 != 0 {
		v366 = v345
		goto L116
	} else {
		goto L131
	}
L118:
	;
	v345 = v341
	goto L117
L119:
	;
	if l2 == int32(0) {
		v341 = v316
		goto L118
	} else {
		goto L120
	}
L120:
	;
	if v311 == int32(0) {
		v341 = v316
		goto L118
	} else {
		goto L121
	}
L121:
	;
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
	if l2 == v311 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	if base.Ui32(int32(512)) < base.Ui32(v323) {
		v341 = v316
		goto L118
	} else {
		goto L130
	}
L123:
	;
	if base.Ui32(int32(512)) < base.Ui32(v323) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v328 = F_sp_div_2(m, v311, l2, int32(0), v311)
	mBase = m.M
	if v328 != 0 {
		v341 = v328
		goto L118
	} else {
		goto L125
	}
L125:
	;
	v329 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
	if v329 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v345 = int32(0)
	goto L117
L127:
	;
	goto L128
L128:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 1))))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v334 == v335 {
		v341 = int32(0)
		goto L118
	} else {
		goto L129
	}
L129:
	;
	v337 = F_sp_add(m, v311, l2, v311)
	mBase = m.M
	v345 = v337
	goto L117
L130:
	;
	v340 = F__sp_mod(m, v311, l2, v311)
	mBase = m.M
	v341 = v340
	goto L118
L131:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2068, 1))))
	if v346 != int32(1) {
		v366 = v345
		goto L116
	} else {
		goto L132
	}
L132:
	;
	goto L133
L133:
	;
	v355 = v8 + int32(2064)
	v358 = F_sp_add(m, v355, l2, v355)
	mBase = m.M
	if v358 != 0 {
		v366 = v358
		goto L116
	} else {
		goto L135
	}
L134:
	;
	v366 = v358
	goto L116
L135:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2068, 1))))
	if v359 == int32(1) {
		goto L133
	} else {
		goto L136
	}
L136:
	;
	goto L134
L137:
	;
	goto L138
L138:
	;
	v373 = v8 + int32(2064)
	if v373 == l2 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	v474 = v8 + int32(2064)
	if v474 == l1 {
		goto L171
	} else {
		goto L172
	}
L140:
	;
	if v461 != int32(-1) {
		goto L166
	} else {
		goto L167
	}
L141:
	;
	v461 = int32(0)
	goto L140
L142:
	;
	goto L143
L143:
	;
	v381 = int32(-1)
	if v373 == int32(0) {
		v450 = v381
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v461 = v450
	goto L140
L145:
	;
	if l2 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v461 = int32(1)
	goto L140
L147:
	;
	goto L148
L148:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 4, 1))))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if base.Ui32(v388) < base.Ui32(v387) {
		v450 = v381
		goto L144
	} else {
		goto L149
	}
L149:
	;
	v390 = int32(1)
	if base.Ui32(v387) < base.Ui32(v388) {
		v450 = v390
		goto L144
	} else {
		goto L150
	}
L150:
	;
	v392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 2))))
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v393) < base.Ui32(v392) {
		v438 = v390
		goto L151
	} else {
		goto L152
	}
L151:
	;
	if v387 == int32(1) {
		goto L163
	} else {
		goto L164
	}
L152:
	;
	if base.Ui32(v392) < base.Ui32(v393) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v438 = int32(-1)
	goto L151
L154:
	;
	v396 = int32(0)
	if v392 == v396 {
		v438 = v396
		goto L151
	} else {
		goto L155
	}
L155:
	;
	v404 = v392<<(uint(int32(2))%32) + int32(4)
	v407 = v373 + v404
	v408 = l2 + v404
	v413 = v392 + int32(1)
	goto L156
L156:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	if base.Ui32(v415) < base.Ui32(v414) {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	v438 = v396
	goto L151
L158:
	;
	v438 = int32(1)
	goto L151
L159:
	;
	goto L160
L160:
	;
	if base.Ui32(v414) < base.Ui32(v415) {
		goto L153
	} else {
		goto L161
	}
L161:
	;
	v419 = int32(4)
	v424 = v413 - int32(1)
	if int32(2) <= v424 {
		v407 = v407 - v419
		v408 = v408 - v419
		v413 = v424
		goto L156
	} else {
		goto L162
	}
L162:
	;
	goto L157
L163:
	;
	v446 = int32(0) - v438
	goto L165
L164:
	;
	v446 = v438
	goto L165
L165:
	;
	v450 = v446
	goto L144
L166:
	;
	v465 = v8 + int32(2064)
	v468 = F_sp_sub(m, v465, l2, v465)
	mBase = m.M
	if v468 == int32(0) {
		goto L138
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	goto L139
L169:
	;
	v568 = v468
	goto L23
L170:
	;
	if v562 != 0 {
		goto L196
	} else {
		goto L197
	}
L171:
	;
	v562 = int32(0)
	goto L170
L172:
	;
	goto L173
L173:
	;
	v482 = int32(-1)
	if v474 == int32(0) {
		v551 = v482
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v562 = v551
	goto L170
L175:
	;
	if l1 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v562 = int32(1)
	goto L170
L177:
	;
	goto L178
L178:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 1))))
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if base.Ui32(v489) < base.Ui32(v488) {
		v551 = v482
		goto L174
	} else {
		goto L179
	}
L179:
	;
	v491 = int32(1)
	if base.Ui32(v488) < base.Ui32(v489) {
		v551 = v491
		goto L174
	} else {
		goto L180
	}
L180:
	;
	v493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 2))))
	v494 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(v494) < base.Ui32(v493) {
		v539 = v491
		goto L181
	} else {
		goto L182
	}
L181:
	;
	if v488 == int32(1) {
		goto L193
	} else {
		goto L194
	}
L182:
	;
	if base.Ui32(v493) < base.Ui32(v494) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v539 = int32(-1)
	goto L181
L184:
	;
	v497 = int32(0)
	if v493 == v497 {
		v539 = v497
		goto L181
	} else {
		goto L185
	}
L185:
	;
	v505 = v493<<(uint(int32(2))%32) + int32(4)
	v508 = v474 + v505
	v509 = l1 + v505
	v514 = v493 + int32(1)
	goto L186
L186:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	if base.Ui32(v516) < base.Ui32(v515) {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v539 = v497
	goto L181
L188:
	;
	v539 = int32(1)
	goto L181
L189:
	;
	goto L190
L190:
	;
	if base.Ui32(v515) < base.Ui32(v516) {
		goto L183
	} else {
		goto L191
	}
L191:
	;
	v520 = int32(4)
	v525 = v514 - int32(1)
	if int32(2) <= v525 {
		v508 = v508 - v520
		v509 = v509 - v520
		v514 = v525
		goto L186
	} else {
		goto L192
	}
L192:
	;
	goto L187
L193:
	;
	v547 = int32(0) - v539
	goto L195
L194:
	;
	v547 = v539
	goto L195
L195:
	;
	v551 = v547
	goto L174
L196:
	;
	v563 = int32(-214)
	goto L198
L197:
	;
	v563 = int32(0)
	goto L198
L198:
	;
	v568 = v563
	goto L23
L199:
	;
	if v8 != 0 {
		goto L207
	} else {
		goto L208
	}
L200:
	;
	v572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 2))))
	if v572 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	goto L202
L202:
	;
	goto L199
L203:
	;
	v584 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 2))) = uint16(v584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 8, 4))) = v584
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 4, 1))) = uint8(v584)
	goto L202
L204:
	;
	v576 = v572 << (uint(int32(2)) % 32)
	if v576 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	base.MemoryFill(m, v8+int32(2072), int32(0), v576)
	goto L203
L206:
	;
	goto L22
L207:
	;
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if v592 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L208:
	;
	goto L209
L209:
	;
	goto L206
L210:
	;
	v604 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v604)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v604
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v604)
	goto L209
L211:
	;
	v596 = v592 << (uint(int32(2)) % 32)
	if v596 == int32(0) {
		goto L210
	} else {
		goto L212
	}
L212:
	;
	base.MemoryFill(m, v8+int32(8), int32(0), v596)
	goto L210
}
func F_ecc_make_pub_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v514 int32
	_ = v514
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v553
L2:
	;
	v553 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l2 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(3)
	v25 = l0 + int32(24)
	goto L7
L6:
	;
	v25 = l2
	goto L7
L7:
	;
	v26 = int32(-216)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6208, 2))))
	if v27 == int32(0) {
		v474 = v26
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if l2 != 0 {
		v553 = v543
		goto L1
	} else {
		goto L188
	}
L9:
	;
	if v25 != 0 {
		goto L168
	} else {
		goto L169
	}
L10:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
	if v30 == int32(1) {
		v474 = v26
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v34 = l0 + int32(6208)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v34 == v35 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v123 != int32(-1) {
		v474 = v26
		goto L9
	} else {
		goto L38
	}
L13:
	;
	v123 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v43 = int32(-1)
	if v34 == int32(0) {
		v112 = v43
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v123 = v112
	goto L12
L17:
	;
	if v35 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v123 = int32(1)
	goto L12
L19:
	;
	goto L20
L20:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))))
	if base.Ui32(v50) < base.Ui32(v49) {
		v112 = v43
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v52 = int32(1)
	if base.Ui32(v49) < base.Ui32(v50) {
		v112 = v52
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
	if base.Ui32(v55) < base.Ui32(v54) {
		v100 = v52
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if v49 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L24:
	;
	if base.Ui32(v54) < base.Ui32(v55) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v100 = int32(-1)
	goto L23
L26:
	;
	v58 = int32(0)
	if v54 == v58 {
		v100 = v58
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v66 = v54<<(uint(int32(2))%32) + int32(4)
	v69 = v34 + v66
	v70 = v35 + v66
	v75 = v54 + int32(1)
	goto L28
L28:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if base.Ui32(v77) < base.Ui32(v76) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v100 = v58
	goto L23
L30:
	;
	v100 = int32(1)
	goto L23
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v76) < base.Ui32(v77) {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	v81 = int32(4)
	v86 = v75 - int32(1)
	if int32(2) <= v86 {
		v69 = v69 - v81
		v70 = v70 - v81
		v75 = v86
		goto L28
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	v108 = int32(0) - v100
	goto L37
L36:
	;
	v108 = v100
	goto L37
L37:
	;
	v112 = v108
	goto L16
L38:
	;
	v127 = v25 + int32(2060)
	v129 = v25 + int32(4120)
	if v25 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L58
L40:
	;
	v133 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v133)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v133
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v133)
	v139 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 2))) = uint16(v139)
	goto L42
L41:
	;
	goto L42
L42:
	;
	if v127 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v141 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))) = uint16(v141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4))) = v141
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 1))) = uint8(v141)
	v147 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2, 2))) = uint16(v147)
	goto L45
L44:
	;
	goto L45
L45:
	;
	if v129 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v149 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 2))) = uint16(v149)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))) = v149
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 1))) = uint8(v149)
	v155 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2, 2))) = uint16(v155)
	goto L48
L47:
	;
	goto L48
L48:
	;
	goto L50
L50:
	;
	goto L51
L51:
	;
	goto L53
L53:
	;
	goto L54
L54:
	;
	goto L56
L56:
	;
	goto L57
L57:
	;
	goto L39
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
	v185 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	return int32(0)
L60:
	;
	if v185 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v474 = int32(-125)
	goto L9
L62:
	;
	goto L63
L63:
	;
	base.MemoryFill(m, v185, int32(0), int32(6184))
	v195 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 6180, 1))) = uint8(v195)
	v198 = v185 + int32(2060)
	v200 = v185 + int32(4120)
	if v185 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L84
L65:
	;
	v204 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 2))) = uint16(v204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))) = v204
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 1))) = uint8(v204)
	v210 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 2, 2))) = uint16(v210)
	goto L67
L66:
	;
	goto L67
L67:
	;
	if v198 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v212 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 2))) = uint16(v212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4))) = v212
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 1))) = uint8(v212)
	v218 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 2, 2))) = uint16(v218)
	goto L70
L69:
	;
	goto L70
L70:
	;
	if v200 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v220 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 2))) = uint16(v220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4))) = v220
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 1))) = uint8(v220)
	v226 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 2, 2))) = uint16(v226)
	goto L73
L72:
	;
	goto L73
L73:
	;
	goto L75
L75:
	;
	goto L76
L76:
	;
	goto L78
L78:
	;
	goto L79
L79:
	;
	goto L81
L81:
	;
	goto L82
L82:
	;
	goto L64
L84:
	;
	goto L85
L85:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v261 = int32(0)
	v270 = base.B2i32(v260 == v261) | base.B2i32(v185 == v261)
	if v270 != 0 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	if v185 != 0 {
		goto L142
	} else {
		goto L143
	}
L89:
	;
	if v298 != 0 {
		v407 = v298
		goto L88
	} else {
		goto L105
	}
L90:
	;
	v271 = int32(-98)
	goto L92
L91:
	;
	v271 = v261
	goto L92
L92:
	;
	v273 = base.B2i32(v260 == v185)
	if v260 == v185 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v274 = v271
	goto L95
L94:
	;
	v274 = int32(-98)
	goto L95
L95:
	;
	if v260 == v185 {
		v298 = v274
		goto L96
	} else {
		goto L97
	}
L96:
	;
	goto L89
L97:
	;
	if v270 != 0 {
		v298 = v274
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))))
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 2, 2))))
	if base.Ui32(v277) < base.Ui32(v276) {
		v298 = int32(-98)
		goto L96
	} else {
		goto L99
	}
L99:
	;
	if v276 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 2))) = uint16(v293)
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 1))) = uint8(v295)
	v298 = int32(0)
	goto L96
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))) = int32(0)
	goto L100
L102:
	;
	goto L103
L103:
	;
	v284 = v276 << (uint(int32(2)) % 32)
	if v284 == int32(0) {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v287 = int32(8)
	base.MemoryCopy(m, v185+v287, v260+v287, v284)
	goto L100
L105:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v301 = int32(0)
	v310 = base.B2i32(v300 == v301) | base.B2i32(v198 == v301)
	if v310 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v338 != 0 {
		v407 = v338
		goto L88
	} else {
		goto L122
	}
L107:
	;
	v311 = int32(-98)
	goto L109
L108:
	;
	v311 = v301
	goto L109
L109:
	;
	v313 = base.B2i32(v300 == v198)
	if v300 == v198 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v314 = v311
	goto L112
L111:
	;
	v314 = int32(-98)
	goto L112
L112:
	;
	if v300 == v198 {
		v338 = v314
		goto L113
	} else {
		goto L114
	}
L113:
	;
	goto L106
L114:
	;
	if v310 != 0 {
		v338 = v314
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v316 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 2))))
	v317 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 2, 2))))
	if base.Ui32(v317) < base.Ui32(v316) {
		v338 = int32(-98)
		goto L113
	} else {
		goto L116
	}
L116:
	;
	if v316 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 2))) = uint16(v333)
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 1))) = uint8(v335)
	v338 = int32(0)
	goto L113
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4))) = int32(0)
	goto L117
L119:
	;
	goto L120
L120:
	;
	v324 = v316 << (uint(int32(2)) % 32)
	if v324 == int32(0) {
		goto L117
	} else {
		goto L121
	}
L121:
	;
	base.MemoryCopy(m, v185+int32(2068), v300+int32(8), v324)
	goto L117
L122:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v342 = v14 + int32(12)
	v344 = int32(-98)
	if v340 == int32(0) {
		v380 = v344
		goto L124
	} else {
		goto L125
	}
L123:
	;
	if v380 != 0 {
		v407 = v380
		goto L88
	} else {
		goto L129
	}
L124:
	;
	goto L123
L125:
	;
	if v342 == int32(0) {
		v380 = v344
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 2))))
	if v349 == int32(0) {
		v380 = v344
		goto L124
	} else {
		goto L127
	}
L127:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(8))), 0, 4)))
	if v354&int32(1) == int32(0) {
		v380 = v344
		goto L124
	} else {
		goto L128
	}
L128:
	;
	v359 = int32(2)
	v363 = v354*int32(3) ^ v359
	v364 = v363 * v354
	v367 = int32(1)
	v368 = v367 - v364
	v369 = v368 * v368
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = (v359 - v364) * v363 * (v369 | v367) * (v369*v369 ^ int32(-1))
	v380 = int32(0)
	goto L124
L129:
	;
	if v200 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v392 != 0 {
		v407 = v392
		goto L88
	} else {
		goto L134
	}
L131:
	;
	v392 = int32(-98)
	goto L130
L132:
	;
	goto L133
L133:
	;
	v385 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 1))) = uint8(v385)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 2))) = uint16(int32(1))
	v392 = v385
	goto L130
L134:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v397 = F_wc_ecc_mulmod_ex2(m, v34, v185, v25, v393, v394, v395, l3, int32(0), l0)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L59
	} else {
		goto L135
	}
L135:
	;
	if v397 == int32(-97) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v407 = int32(-125)
	goto L88
L137:
	;
	goto L138
L138:
	;
	if v397 != 0 {
		v407 = v397
		goto L88
	} else {
		goto L139
	}
L139:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v405 = F_ecc_map_ex(m, v25, v402, v403, int32(1))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L59
	} else {
		goto L140
	}
L140:
	;
	v407 = v405
	goto L88
L141:
	;
	if v198 != 0 {
		goto L149
	} else {
		goto L150
	}
L142:
	;
	v409 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 2))))
	if v409 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L144
L144:
	;
	goto L141
L145:
	;
	v421 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 2))) = uint16(v421)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))) = v421
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 1))) = uint8(v421)
	goto L144
L146:
	;
	v413 = v409 << (uint(int32(2)) % 32)
	if v413 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	base.MemoryFill(m, v185+int32(8), int32(0), v413)
	goto L145
L148:
	;
	if v200 != 0 {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 2))))
	if v429 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	goto L151
L151:
	;
	goto L148
L152:
	;
	v441 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 2))) = uint16(v441)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4))) = v441
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 1))) = uint8(v441)
	goto L151
L153:
	;
	v433 = v429 << (uint(int32(2)) % 32)
	if v433 == int32(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	base.MemoryFill(m, v185+int32(2068), int32(0), v433)
	goto L152
L155:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 6180, 1))))
	if v468&int32(1) != 0 {
		goto L162
	} else {
		goto L163
	}
L156:
	;
	v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 2))))
	if v449 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	goto L158
L158:
	;
	goto L155
L159:
	;
	v461 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 2))) = uint16(v461)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4))) = v461
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 1))) = uint8(v461)
	goto L158
L160:
	;
	v453 = v449 << (uint(int32(2)) % 32)
	if v453 == int32(0) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	base.MemoryFill(m, v185+int32(4128), int32(0), v453)
	goto L159
L162:
	;
	F_wolfSSL_Free(m, v185)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L59
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	if v407 != 0 {
		v474 = v407
		goto L9
	} else {
		goto L166
	}
L165:
	;
	goto L164
L166:
	;
	v543 = int32(0)
	goto L8
L167:
	;
	v500 = v25 + int32(2060)
	if v500 != 0 {
		goto L175
	} else {
		goto L176
	}
L168:
	;
	v480 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
	if v480 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L169:
	;
	goto L170
L170:
	;
	goto L167
L171:
	;
	v492 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v492
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v492)
	goto L170
L172:
	;
	v484 = v480 << (uint(int32(2)) % 32)
	if v484 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	base.MemoryFill(m, v25+int32(8), int32(0), v484)
	goto L171
L174:
	;
	v522 = v25 + int32(4120)
	if v522 != 0 {
		goto L182
	} else {
		goto L183
	}
L175:
	;
	v502 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 2))))
	if v502 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	goto L177
L177:
	;
	goto L174
L178:
	;
	v514 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 2))) = uint16(v514)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 8, 4))) = v514
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 4, 1))) = uint8(v514)
	goto L177
L179:
	;
	v506 = v502 << (uint(int32(2)) % 32)
	if v506 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	base.MemoryFill(m, v25+int32(2068), int32(0), v506)
	goto L178
L181:
	;
	v543 = v474
	goto L8
L182:
	;
	v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 2))))
	if v524 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	goto L184
L184:
	;
	goto L181
L185:
	;
	v536 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 2))) = uint16(v536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 8, 4))) = v536
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 4, 1))) = uint8(v536)
	goto L184
L186:
	;
	v528 = v524 << (uint(int32(2)) % 32)
	if v528 == int32(0) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	base.MemoryFill(m, v25+int32(4128), int32(0), v528)
	goto L185
L188:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v548 != int32(3) {
		v553 = v543
		goto L1
	} else {
		goto L189
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
	v553 = v543
	goto L1
}
func F_ecc_projective_dbl_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	v6 = int32(-170)
	if l0 == int32(0) {
		v289 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v289
L2:
	;
	if l1 == int32(0) {
		v289 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(0) {
		v289 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = int32(-217)
	if l0 == l3 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v101 != int32(-1) {
		v289 = v13
		goto L1
	} else {
		goto L31
	}
L6:
	;
	v101 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v21 = int32(-1)
	if l0 == int32(0) {
		v90 = v21
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v101 = v90
	goto L5
L10:
	;
	if l3 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v101 = int32(1)
	goto L5
L12:
	;
	goto L13
L13:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if base.Ui32(v28) < base.Ui32(v27) {
		v90 = v21
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v30 = int32(1)
	if base.Ui32(v27) < base.Ui32(v28) {
		v90 = v30
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v33) < base.Ui32(v32) {
		v78 = v30
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if v27 == int32(1) {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	if base.Ui32(v32) < base.Ui32(v33) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v78 = int32(-1)
	goto L16
L19:
	;
	v36 = int32(0)
	if v32 == v36 {
		v78 = v36
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v44 = v32<<(uint(int32(2))%32) + int32(4)
	v47 = l0 + v44
	v48 = l3 + v44
	v53 = v32 + int32(1)
	goto L21
L21:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if base.Ui32(v55) < base.Ui32(v54) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v78 = v36
	goto L16
L23:
	;
	v78 = int32(1)
	goto L16
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v54) < base.Ui32(v55) {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v59 = int32(4)
	v64 = v53 - int32(1)
	if int32(2) <= v64 {
		v47 = v47 - v59
		v48 = v48 - v59
		v53 = v64
		goto L21
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	v86 = int32(0) - v78
	goto L30
L29:
	;
	v86 = v78
	goto L30
L30:
	;
	v90 = v86
	goto L9
L31:
	;
	v105 = l0 + int32(2060)
	if v105 == l3 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v193 != int32(-1) {
		v289 = v13
		goto L1
	} else {
		goto L58
	}
L33:
	;
	v193 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v113 = int32(-1)
	if v105 == int32(0) {
		v182 = v113
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v193 = v182
	goto L32
L37:
	;
	if l3 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v193 = int32(1)
	goto L32
L39:
	;
	goto L40
L40:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if base.Ui32(v120) < base.Ui32(v119) {
		v182 = v113
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v122 = int32(1)
	if base.Ui32(v119) < base.Ui32(v120) {
		v182 = v122
		goto L36
	} else {
		goto L42
	}
L42:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 2))))
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v125) < base.Ui32(v124) {
		v170 = v122
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if v119 == int32(1) {
		goto L55
	} else {
		goto L56
	}
L44:
	;
	if base.Ui32(v124) < base.Ui32(v125) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v170 = int32(-1)
	goto L43
L46:
	;
	v128 = int32(0)
	if v124 == v128 {
		v170 = v128
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v136 = v124<<(uint(int32(2))%32) + int32(4)
	v139 = v105 + v136
	v140 = l3 + v136
	v145 = v124 + int32(1)
	goto L48
L48:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	if base.Ui32(v147) < base.Ui32(v146) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v170 = v128
	goto L43
L50:
	;
	v170 = int32(1)
	goto L43
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v146) < base.Ui32(v147) {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v151 = int32(4)
	v156 = v145 - int32(1)
	if int32(2) <= v156 {
		v139 = v139 - v151
		v140 = v140 - v151
		v145 = v156
		goto L48
	} else {
		goto L54
	}
L54:
	;
	goto L49
L55:
	;
	v178 = int32(0) - v170
	goto L57
L56:
	;
	v178 = v170
	goto L57
L57:
	;
	v182 = v178
	goto L36
L58:
	;
	v197 = l0 + int32(4120)
	if v197 == l3 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v285 != int32(-1) {
		v289 = v13
		goto L1
	} else {
		goto L85
	}
L60:
	;
	v285 = int32(0)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v205 = int32(-1)
	if v197 == int32(0) {
		v274 = v205
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v285 = v274
	goto L59
L64:
	;
	if l3 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v285 = int32(1)
	goto L59
L66:
	;
	goto L67
L67:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if base.Ui32(v212) < base.Ui32(v211) {
		v274 = v205
		goto L63
	} else {
		goto L68
	}
L68:
	;
	v214 = int32(1)
	if base.Ui32(v211) < base.Ui32(v212) {
		v274 = v214
		goto L63
	} else {
		goto L69
	}
L69:
	;
	v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v217) < base.Ui32(v216) {
		v262 = v214
		goto L70
	} else {
		goto L71
	}
L70:
	;
	if v211 == int32(1) {
		goto L82
	} else {
		goto L83
	}
L71:
	;
	if base.Ui32(v216) < base.Ui32(v217) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v262 = int32(-1)
	goto L70
L73:
	;
	v220 = int32(0)
	if v216 == v220 {
		v262 = v220
		goto L70
	} else {
		goto L74
	}
L74:
	;
	v228 = v216<<(uint(int32(2))%32) + int32(4)
	v231 = v197 + v228
	v232 = l3 + v228
	v237 = v216 + int32(1)
	goto L75
L75:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if base.Ui32(v239) < base.Ui32(v238) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v262 = v220
	goto L70
L77:
	;
	v262 = int32(1)
	goto L70
L78:
	;
	goto L79
L79:
	;
	if base.Ui32(v238) < base.Ui32(v239) {
		goto L72
	} else {
		goto L80
	}
L80:
	;
	v243 = int32(4)
	v248 = v237 - int32(1)
	if int32(2) <= v248 {
		v231 = v231 - v243
		v232 = v232 - v243
		v237 = v248
		goto L75
	} else {
		goto L81
	}
L81:
	;
	goto L76
L82:
	;
	v270 = int32(0) - v262
	goto L84
L83:
	;
	v270 = v262
	goto L84
L84:
	;
	v274 = v270
	goto L63
L85:
	;
	v288 = F__ecc_projective_dbl_point(m, l0, l1, l3, l4)
	mBase = m.M
	v289 = v288
	goto L1
}
