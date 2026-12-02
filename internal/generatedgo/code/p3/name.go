package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SetName(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_SetNameEx(m, l0, l1, l2, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_read_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v165 int32
	_ = v165
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var __phi219 int32
	_ = __phi219
	var v220 int32
	_ = v220
	var __phi220 int32
	_ = __phi220
	var v223 int32
	_ = v223
	var __phi223 int32
	_ = __phi223
	var v225 int32
	_ = v225
	var __phi225 int32
	_ = __phi225
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v331 int32
	_ = v331
	var v347 int32
	_ = v347
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	var v400 int32
	_ = v400
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v475 int32
	_ = v475
	var v485 int32
	_ = v485
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v514 int32
	_ = v514
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = v14 + int32(1)
	if l3 != int32(125) {
		v51 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if base.Ui32(l1) <= base.Ui32(v51) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if base.Ui32(l1) <= base.Ui32(v16) {
		v51 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v29 = v16
	goto L4
L4:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if base.B2i32(v33 != int32(32))&base.B2i32(v33 != int32(9)) != 0 {
		v51 = v29
		goto L1
	} else {
		goto L6
	}
L5:
	;
	v51 = l1
	goto L1
L6:
	;
	v40 = v29 + int32(1)
	if v40 != l1 {
		v29 = v40
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	if v55 != int32(42) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v51
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v51 - v67
	if l2 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v61 = int32(162)
	goto L13
L12:
	;
	v61 = int32(160)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51
	return int32(0)
L14:
	;
	v437 = v432 - v51
	if int32(129) <= v437 {
		goto L66
	} else {
		goto L67
	}
L15:
	;
	if v55 == int32(42) {
		goto L58
	} else {
		goto L59
	}
L16:
	;
	if v55 == int32(42) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v75 = v51 + int32(1)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if base.Ui32(v76) < base.Ui32(int32(192)) {
		v190 = v76
		v192 = v75
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v190)>>(uint(int32(6))%32))&int32(33554430))), 16104128, 2))))
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197<<(uint(int32(8))%32)+int32(16121536)+v190&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207*int32(12)+int32(16085360))), 1, 1))))
	if v212 != int32(13) {
		goto L32
	} else {
		goto L33
	}
L19:
	;
	if v76&int32(32) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 1))))
	v190 = v76<<(uint(int32(6))%32)&int32(1984) | v87&int32(63)
	v192 = v51 + int32(2)
	goto L18
L21:
	;
	goto L22
L22:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v95 = v93 & int32(63)
	if v76&int32(16) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 1))))
	v190 = v100&int32(63) | (v76<<(uint(int32(12))%32)&int32(61440) | v95<<(uint(int32(6))%32))
	v192 = v51 + int32(3)
	goto L18
L24:
	;
	goto L25
L25:
	;
	if v76&int32(8) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 3, 1))))
	v118 = int32(63)
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 1))))
	v190 = v117&v118 | (v76<<(uint(int32(18))%32)&int32(1835008) | v95<<(uint(int32(12))%32) | v127&v118<<(uint(int32(6))%32))
	v192 = v51 + int32(4)
	goto L18
L27:
	;
	goto L28
L28:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))))
	v137 = int32(63)
	v138 = v136 & v137
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 3, 1))))
	v141 = v139 & v137
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 1))))
	v144 = v142 & v137
	if v76&int32(4) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v190 = v76<<(uint(int32(24))%32)&int32(50331648) | v95<<(uint(int32(18))%32) | v144<<(uint(int32(12))%32) | v141<<(uint(int32(6))%32) | v138
	v192 = v51 + int32(5)
	goto L18
L30:
	;
	goto L31
L31:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 5, 1))))
	v181 = int32(6)
	v190 = v165&int32(63) | (v76<<(uint(int32(30))%32)&int32(1073741824) | v95<<(uint(int32(24))%32) | v144<<(uint(int32(18))%32) | v141<<(uint(int32(12))%32) | v138<<(uint(v181)%32))
	v192 = v51 + v181
	goto L18
L32:
	;
	__phi219 = v212
	__phi220 = v192
	__phi223 = v51
	__phi225 = v190
	v219 = __phi219
	v220 = __phi220
	v223 = __phi223
	v225 = __phi225
	goto L35
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v192
	return int32(0)
L35:
	;
	v229 = v219 & int32(255)
	if v229 == int32(13) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if base.Ui32(l1) <= base.Ui32(v220) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	if v225 == int32(95) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229<<(uint(int32(2))%32))), 16073616, 4)))
	if v236 != int32(1) {
		v432 = v223
		goto L14
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	v432 = v220
	goto L14
L42:
	;
	v241 = v220 + int32(1)
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	if base.Ui32(v242) < base.Ui32(int32(192)) {
		v357 = v242
		v358 = v241
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v357)>>(uint(int32(6))%32))&int32(33554430))), 16104128, 2))))
	v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363<<(uint(int32(8))%32)+int32(16121536)+v357&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373*int32(12)+int32(16085360))), 1, 1))))
	__phi219 = v378
	__phi220 = v358
	__phi223 = v220
	__phi225 = v357
	v219 = __phi219
	v220 = __phi220
	v223 = __phi223
	v225 = __phi225
	goto L35
L45:
	;
	if v242&int32(32) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 1, 1))))
	v357 = v242<<(uint(int32(6))%32)&int32(1984) | v253&int32(63)
	v358 = v220 + int32(2)
	goto L44
L47:
	;
	goto L48
L48:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
	v261 = v259 & int32(63)
	if v242&int32(16) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2, 1))))
	v357 = v266&int32(63) | (v242<<(uint(int32(12))%32)&int32(61440) | v261<<(uint(int32(6))%32))
	v358 = v220 + int32(3)
	goto L44
L50:
	;
	goto L51
L51:
	;
	if v242&int32(8) == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 3, 1))))
	v284 = int32(63)
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2, 1))))
	v357 = v283&v284 | (v242<<(uint(int32(18))%32)&int32(1835008) | v261<<(uint(int32(12))%32) | v293&v284<<(uint(int32(6))%32))
	v358 = v220 + int32(4)
	goto L44
L53:
	;
	goto L54
L54:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 1))))
	v303 = int32(63)
	v304 = v302 & v303
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 3, 1))))
	v307 = v305 & v303
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 2, 1))))
	v310 = v308 & v303
	if v242&int32(4) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v357 = v242<<(uint(int32(24))%32)&int32(50331648) | v261<<(uint(int32(18))%32) | v310<<(uint(int32(12))%32) | v307<<(uint(int32(6))%32) | v304
	v358 = v220 + int32(5)
	goto L44
L56:
	;
	goto L57
L57:
	;
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 5, 1))))
	v347 = int32(6)
	v357 = v331&int32(63) | (v242<<(uint(int32(30))%32)&int32(1073741824) | v261<<(uint(int32(24))%32) | v310<<(uint(int32(18))%32) | v307<<(uint(int32(12))%32) | v304<<(uint(v347)%32))
	v358 = v220 + v347
	goto L44
L58:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4)))
	v409 = v51
	goto L61
L59:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v386-int32(48))&int32(255)) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51 + int32(1)
	return int32(0)
L61:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+v414)), 0, 1))))
	if v416&int32(16) == int32(0) {
		v432 = v409
		goto L14
	} else {
		goto L63
	}
L62:
	;
	v432 = l1
	goto L14
L63:
	;
	v422 = v409 + int32(1)
	if v422 != l1 {
		v409 = v422
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
	return int32(0)
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = int32(148)
	goto L65
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v437
	if v55 == int32(42) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v432
	return int32(1)
L70:
	;
	goto L71
L71:
	;
	if v432 == v51 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = int32(162)
	goto L65
L73:
	;
	goto L74
L74:
	;
	if l3 != int32(125) {
		v485 = v432
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if l3 != 0 {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v503 = v485
	goto L75
L77:
	;
	if base.Ui32(l1) <= base.Ui32(v432) {
		v485 = v432
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v463 = v432
	goto L79
L79:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	if base.B2i32(v468 != int32(32))&base.B2i32(v468 != int32(9)) != 0 {
		v485 = v463
		goto L76
	} else {
		goto L81
	}
L80:
	;
	v503 = l1
	goto L75
L81:
	;
	v475 = v463 + int32(1)
	if v475 != l1 {
		v463 = v475
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	if base.Ui32(v503) < base.Ui32(l1) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v514 = v503
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v514
	return int32(1)
L86:
	;
	v514 = v503 + int32(1)
	goto L85
L87:
	;
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))))
	if l3 == v505 {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = int32(142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v503
	return int32(0)
L90:
	;
	goto L89
}
