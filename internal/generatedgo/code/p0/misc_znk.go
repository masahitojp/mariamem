package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10buf_pool_t11running_outEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v3 = base.AtomicLoad32_8u(m, int32(18739358), int32(0))
	if v3 != 0 {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
		return base.B2i32(base.Ui32(v7+v9) < base.Ui32(int32(base.Ui32(v12)>>(uint(int32(2))%32))))
	}
}
func F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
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
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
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
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v402 int32
	_ = v402
	var v412 int32
	_ = v412
	var v421 int32
	_ = v421
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v574 int32
	_ = v574
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = l2 + base.B2i32(l2 == l3) + int32(1)
	goto L3
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v31
	v34 = v31 + int32(1)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v35 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v22 = v18
	goto L6
L5:
	;
	v22 = v19
	goto L6
L6:
	;
	v31 = v17 + v22 + base.B2i32(int32(0) < v17) + int32(2)
	goto L3
L7:
	;
	m.G0 = v11 + int32(16)
	return v584
L8:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v59 = v11 + int32(12)
	v60 = int32(65535)
	v61 = l2 & v60
	v63 = l3 & v60
	v72 = m.G0
	v73 = int32(16)
	v74 = v72 - v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v80 = base.I32_rem_s(v76-int32(1), int32(9))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v73)), 0, 4)))
	if v76 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L9:
	;
	v38 = base.B2i32(base.Ui32(v34) <= base.Ui32(v35))
	goto L11
L10:
	;
	v38 = int32(0)
	goto L11
L11:
	;
	if v38 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v41 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v34)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v41 == int32(0) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
	goto L16
L16:
	;
	v53 = int32(0)
	F_my_error(m, int32(1041), v53, v53)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v584 = int32(16)
	goto L7
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v574
	if v276&int32(30) == int32(0) {
		v584 = v276
		goto L7
	} else {
		goto L139
	}
L19:
	;
	v203 = v61 - v63
	v206 = v195 & int32(65535)
	if int32(0)-v206 == v75 {
		goto L44
	} else {
		goto L45
	}
L20:
	;
	v195 = int32(0)
	v200 = v83
	goto L19
L21:
	;
	goto L22
L22:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v87 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v146 = base.I32_rem_u_s((v133-int32(1))&int32(65535), int32(9))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146<<(uint(int32(2))%32))), 16037152, 4)))
	if v137 < v149 {
		goto L38
	} else {
		goto L39
	}
L24:
	;
	v133 = v76
	v135 = v83
	v137 = v87
	goto L23
L25:
	;
	goto L26
L26:
	;
	v89 = v83 + int32(4)
	v92 = v76 + (v80 ^ int32(-1))
	v94 = v92 & int32(65535)
	if v94 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v195 = int32(0)
	v200 = v89
	goto L19
L28:
	;
	goto L29
L29:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v98 != 0 {
		v133 = v92
		v135 = v89
		v137 = v98
		goto L23
	} else {
		goto L30
	}
L30:
	;
	v108 = v94
	v112 = v83 + int32(8)
	goto L32
L31:
	;
	v133 = v116
	v135 = v121 - int32(4)
	v137 = v119
	goto L23
L32:
	;
	v116 = v108 - int32(9)
	v118 = v116 & int32(65535)
	if v118 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v195 = int32(0)
	v200 = v112
	goto L19
L34:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v121 = v112 + int32(4)
	if v119 == int32(0) {
		v108 = v118
		v112 = v121
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	goto L31
L38:
	;
	v157 = v133
	v158 = v146
	goto L41
L39:
	;
	v181 = v133
	goto L40
L40:
	;
	v195 = v181
	v200 = v135
	goto L19
L41:
	;
	v165 = int32(1)
	v166 = v157 - v165
	v168 = v158 - v165
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v137 < v173 {
		v157 = v166
		v158 = v168
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v181 = v166
	goto L40
L43:
	;
	goto L42
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = int32(0)
	v214 = int32(1)
	v215 = v74 + int32(12)
	goto L46
L45:
	;
	v214 = v206
	v215 = v200
	goto L46
L46:
	;
	v217 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v61 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v219 = v203
	goto L49
L48:
	;
	v219 = v214
	goto L49
L49:
	;
	if base.Ui32(v219) <= base.Ui32(int32(1)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v222 = int32(1)
	goto L52
L51:
	;
	v222 = v219
	goto L52
L52:
	;
	if v61 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v225 = v63
	goto L55
L54:
	;
	v225 = v75
	goto L55
L55:
	;
	v228 = v217 + (v222 + (base.B2i32(v75 != int32(0)) + v225))
	if v61 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v271
	v279 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v271)), 0, 1))) = uint8(v279)
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v281 != 0 {
		goto L84
	} else {
		goto L85
	}
L57:
	;
	if v203 < v214 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v239 = v237 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v239
	if v228 < v237 {
		goto L69
	} else {
		goto L70
	}
L60:
	;
	v232 = int32(2)
	goto L62
L61:
	;
	v232 = base.B2i32(v63 < v75)
	goto L62
L62:
	;
	if v214 < v203 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v234 = v214
	goto L65
L64:
	;
	v234 = v203
	goto L65
L65:
	;
	if v75 < v63 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v236 = v75
	goto L68
L67:
	;
	v236 = v63
	goto L68
L68:
	;
	v270 = v63
	v271 = v228
	v273 = v234
	v274 = v236
	v276 = v232
	goto L56
L69:
	;
	v270 = v75
	v271 = v228
	v273 = v214
	v274 = v75
	v276 = int32(0)
	goto L56
L70:
	;
	goto L71
L71:
	;
	v242 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v243 = int32(0)
	v244 = v228 - v239
	v249 = v244 - base.B2i32(v75 != v243)&base.B2i32(v75 < v244)
	v250 = v75 - v249
	v251 = base.B2i32(v75 < v249)
	if v75 < v249 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v252 = v243
	goto L74
L73:
	;
	v252 = v250
	goto L74
L74:
	;
	v254 = int32(0)
	if v75 < v249 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v259 = v250
	goto L77
L76:
	;
	v259 = v254
	goto L77
L77:
	;
	v261 = int32(1)
	if v244 <= v75+v261 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v266 = v261
	goto L80
L79:
	;
	v266 = int32(2)
	goto L80
L80:
	;
	if v75 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v268 = v266
	goto L83
L82:
	;
	v268 = int32(2)
	goto L83
L83:
	;
	v270 = v252
	v271 = v242 + (v252 + v222 + base.B2i32(v252 != v254))
	v273 = v259 + v214
	v274 = v252
	v276 = v268
	goto L56
L84:
	;
	v282 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v282)
	v286 = v57 + int32(1)
	goto L86
L85:
	;
	v286 = v57
	goto L86
L86:
	;
	if v274 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v442 = v222 - v273 - base.B2i32(v273 == int32(0))
	if v442 != 0 {
		goto L112
	} else {
		goto L113
	}
L88:
	;
	v289 = v286 + v222
	v290 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v290)
	v293 = v289 + int32(1)
	if int32(0) < v274 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v297 = int32(0)
	if v297 < v273 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v412 = v293
	goto L91
L91:
	;
	if v270 == v274 {
		goto L87
	} else {
		goto L110
	}
L92:
	;
	v300 = int32(8)
	goto L94
L93:
	;
	v300 = v297
	goto L94
L94:
	;
	v303 = base.I32_div_s(v300+v273, int32(9))
	v309 = v215 + v303<<(uint(int32(2))%32)
	v310 = v274
	v313 = v293
	goto L95
L95:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v322 = int32(9)
	if base.Ui32(v322) <= base.Ui32(v310) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v412 = v392
	goto L91
L97:
	;
	v325 = v322
	goto L99
L98:
	;
	v325 = v310
	goto L99
L99:
	;
	if v325&int32(1) != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v329 = base.I32_div_s(v321, int32(100000000))
	v331 = v329 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v331)
	v333 = int32(1)
	v343 = v313 + v333
	v344 = (v329*int32(-100000000) + v321) * int32(10)
	v345 = v325 - v333
	goto L102
L101:
	;
	v343 = v313
	v344 = v321
	v345 = v325
	goto L102
L102:
	;
	if v310 != int32(1) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v354 = v343
	v355 = v344
	v358 = v345
	goto L106
L104:
	;
	v392 = v343
	goto L105
L105:
	;
	v402 = int32(9)
	if v402 < v310 {
		v309 = v309 + int32(4)
		v310 = v310 - v402
		v313 = v392
		goto L95
	} else {
		goto L109
	}
L106:
	;
	v363 = base.I32_div_s(v355, int32(100000000))
	v364 = int32(48)
	v365 = v363 + v364
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v365)
	v371 = v363*int32(-100000000) + v355
	v373 = base.I32_div_s(v371, int32(10000000))
	v375 = v373 + v364
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(1))), 0, 1))) = uint8(v375)
	v382 = int32(2)
	v383 = v354 + v382
	v385 = v358 - v382
	if v385 != 0 {
		v354 = v383
		v355 = v373*int32(-1000000000) + v371*int32(100)
		v358 = v385
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v392 = v383
	goto L105
L108:
	;
	goto L107
L109:
	;
	goto L96
L110:
	;
	v421 = v270 - v274
	if v421 == int32(0) {
		goto L87
	} else {
		goto L111
	}
L111:
	;
	base.MemoryFill(m, v412, l4, v421)
	goto L87
L112:
	;
	if v442 != 0 {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	v445 = v286
	goto L114
L114:
	;
	if v273 != 0 {
		goto L119
	} else {
		goto L120
	}
L115:
	;
	base.MemoryFill(m, v286, l4, v442)
	goto L117
L116:
	;
	goto L117
L117:
	;
	v445 = v286 + v442
	goto L114
L118:
	;
	goto L18
L119:
	;
	if v273 <= int32(0) {
		goto L118
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v556 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v556)
	goto L118
L122:
	;
	v452 = base.I32_div_u_s(v273+int32(8), int32(9))
	v456 = v445 + v273
	v458 = v215 + v452<<(uint(int32(2))%32)
	v464 = v273
	goto L123
L123:
	;
	v471 = v458 - int32(4)
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v473 = int32(9)
	if base.Ui32(v473) <= base.Ui32(v464) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L118
L125:
	;
	if v464 != int32(1) {
		goto L132
	} else {
		goto L133
	}
L126:
	;
	v476 = v473
	goto L128
L127:
	;
	v476 = v464
	goto L128
L128:
	;
	if v476&int32(1) == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v493 = v456
	v494 = v472
	v495 = v476
	goto L125
L130:
	;
	goto L131
L131:
	;
	v481 = int32(1)
	v482 = v456 - v481
	v484 = base.I32_div_s(v472, int32(10))
	v489 = v484*int32(246) + v472 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))) = uint8(v489)
	v493 = v482
	v494 = v484
	v495 = v476 - v481
	goto L125
L132:
	;
	v506 = v494
	v507 = v493 - int32(2)
	v510 = v495
	goto L135
L133:
	;
	v538 = v493
	goto L134
L134:
	;
	v552 = int32(9)
	if v552 < v464 {
		v456 = v538
		v458 = v471
		v464 = v464 - v552
		goto L123
	} else {
		goto L138
	}
L135:
	;
	v515 = base.I32_div_s(v506, int32(10))
	v517 = base.I32_div_s(v506, int32(100))
	v518 = int32(246)
	v521 = int32(48)
	v522 = v515 + v517*v518 + v521
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))) = uint8(v522)
	v530 = v515*v518 + v506 + v521
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+int32(1))), 0, 1))) = uint8(v530)
	v532 = int32(2)
	v533 = v507 - v532
	v535 = v510 - v532
	if v535 != 0 {
		v506 = v517
		v507 = v533
		v510 = v535
		goto L135
	} else {
		goto L137
	}
L136:
	;
	v538 = v533 + int32(2)
	goto L134
L137:
	;
	goto L136
L138:
	;
	goto L124
L139:
	;
	v582 = F__Z25decimal_operation_resultsiPKcS0_(m, v276, int32(8953159), int32(8763149))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L13
	} else {
		goto L140
	}
L140:
	;
	v584 = v582
	goto L7
}
func F__ZNK12Sys_var_enum17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v5+int32(1800))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v9<<(uint(int32(2))%32))), 0, 4)))
	return v13
}
func F__ZNK13ErrConvDouble11lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8)))
	v7 = l1 + int32(4)
	v9 = F_my_gcvt(m, v3, int32(1), int32(512), v7, int32(0))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
		return
	}
}
func F__ZNK13ha_json_table11index_flagsEjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return int32(144)
}
func F__ZNK13select_result11field_countER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	return v3
}
func F__ZNK14Sys_var_struct16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27402856))), 0, 4)))
	if v7 == int32(0) {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v12)), 0, 4)))
		return v14
	}
}
func F__ZNK14partition_info13gen_part_typeEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v13 - int32(1) {
	case 0:
		v18 = F__ZN6String6appendEPKcm(m, l2, int32(8927869), int32(6))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v69 = v18
			m.G0 = v10 + int32(16)
			return v69
		}
	case 1:
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 1))))
		if v27 == int32(1) {
			v32 = F__ZN6String6appendEPKcm(m, l2, int32(8927359), int32(7))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v34 = v32
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 378, 1))))
				if v35 == int32(1) {
					v38 = F__ZL22add_key_with_algorithmP6StringPK14partition_info(m, l2, l0)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v40
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v42
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						if v40 != 0 {
							v47 = v44
						} else {
							v47 = v10 + int32(4)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v47
						v51 = F__ZL19add_part_field_listP3THDP6String4ListIKcE(m, l1, l2, v10+int32(4))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v69 = v51 + (v34 + v38)
							m.G0 = v10 + int32(16)
							return v69
						}
					}
				} else {
					v57 = F__ZN6String6appendEPKcm(m, l2, int32(8927638), int32(5))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						v69 = v57 + v34
						m.G0 = v10 + int32(16)
						return v69
					}
				}
			}
		} else {
			v34 = int32(0)
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 378, 1))))
			if v35 == int32(1) {
				v38 = F__ZL22add_key_with_algorithmP6StringPK14partition_info(m, l2, l0)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v40
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v42
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					if v40 != 0 {
						v47 = v44
					} else {
						v47 = v10 + int32(4)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v47
					v51 = F__ZL19add_part_field_listP3THDP6String4ListIKcE(m, l1, l2, v10+int32(4))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v69 = v51 + (v34 + v38)
						m.G0 = v10 + int32(16)
						return v69
					}
				}
			} else {
				v57 = F__ZN6String6appendEPKcm(m, l2, int32(8927638), int32(5))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v69 = v57 + v34
					m.G0 = v10 + int32(16)
					return v69
				}
			}
		}
	case 2:
		v24 = F__ZN6String6appendEPKcm(m, l2, int32(8926900), int32(5))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v69 = v24
			m.G0 = v10 + int32(16)
			return v69
		}
	case 3:
		v62 = F__ZN6String6appendEPKcm(m, l2, int32(8927774), int32(12))
		mBase = m.M
		v63 = m.ExcPending
		if v63 != 0 {
			return int32(0)
		} else {
			v69 = v62
			m.G0 = v10 + int32(16)
			return v69
		}
	default:
		F_my_error(m, int32(1041), int32(4096), int32(0))
		mBase = m.M
		v68 = m.ExcPending
		if v68 != 0 {
			return int32(0)
		} else {
			v69 = int32(-1)
			m.G0 = v10 + int32(16)
			return v69
		}
	}
}
func F__ZNK15Sys_var_flagset17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v4+int32(1800))), 0, 8)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v10 = F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l1, v8, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v42 int64
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v61 int64
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v94 int64
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		if v11 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v24 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v25 != 0 {
					v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8)))
					v39 = int64(32)
					v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
					v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v37), base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(v39)%64))), base.I32_wrap_i64(v42), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(v39)%64))), int32(0))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						if v51 == int32(0) {
							v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8)))
							v58 = int64(32)
							v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v56), base.I32_wrap_i64(int64(base.Ui64(v56)>>(uint(v58)%64))), base.I32_wrap_i64(v61), base.I32_wrap_i64(int64(base.Ui64(v61)>>(uint(v58)%64))), int32(0))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								if v70 == int32(0) {
									v85 = int32(0)
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
									v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
									v90 = int64(32)
									v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 108, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
									v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v87, base.I32_wrap_i64(v88), base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(v90)%64))), base.I32_wrap_i64(v94), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(v90)%64))), v85)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										if v102 != 0 {
											v117 = v85
											m.G0 = v8 - int32(-64)
											return v117
										} else {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v105
											F_my_error(m, int32(4132), int32(0), v6+int32(-32))
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return int32(0)
											} else {
												v117 = int32(1)
												m.G0 = v8 - int32(-64)
												return v117
											}
										}
									}
								} else {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v76
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v75
									F_my_error(m, int32(4126), int32(0), v6+int32(-16))
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										v117 = int32(1)
										m.G0 = v8 - int32(-64)
										return v117
									}
								}
							}
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v75
							F_my_error(m, int32(4126), int32(0), v6+int32(-16))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v117 = int32(1)
								m.G0 = v8 - int32(-64)
								return v117
							}
						}
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(8777522)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v26
					F_my_error(m, int32(4125), int32(0), v6+int32(-48))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v117 = int32(1)
						m.G0 = v8 - int32(-64)
						return v117
					}
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(8777522)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v26
				F_my_error(m, int32(4125), int32(0), v6+int32(-48))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v117 = int32(1)
					m.G0 = v8 - int32(-64)
					return v117
				}
			}
		} else {
			v14 = int32(8786677)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v15
			F_my_error(m, int32(4125), int32(0), v8)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v117 = int32(1)
				m.G0 = v8 - int32(-64)
				return v117
			}
		}
	} else {
		v14 = int32(8725126)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v15
		F_my_error(m, int32(4125), int32(0), v8)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v117 = int32(1)
			m.G0 = v8 - int32(-64)
			return v117
		}
	}
}
func F__ZNK16Sys_var_keycache16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v4 = F__Z13get_key_cachePK25st_mysql_const_lex_string(m, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v9 = v4
		} else {
			v9 = int32(27475248)
		}
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		return v9 + v10
	}
}
func F__ZNK17Column_definition18check_vcol_for_keyEP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v10 == v2 {
		v67 = v2
		m.G0 = v8 + int32(48)
		return v67
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
		if v13&int32(14) == int32(0) {
			v67 = v2
			m.G0 = v8 + int32(48)
			return v67
		} else {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 8))) = int64(0)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
			if v22 == v18 {
				v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v25
			} else {
			}
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v28 = int64(4294967912)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 8))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 408, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v28
			v39 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, v8+int32(16), v8+int32(36), int32(0))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v43
				if v39|v43&int32(110) != 0 {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8739119)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v48
					F_my_error(m, int32(1901), int32(0), v8)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v67 = int32(1)
						m.G0 = v8 + int32(48)
						return v67
					}
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 696, 4)))
					v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v58, int32(1))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v67 = int32(1)
						m.G0 = v8 + int32(48)
						return v67
					}
				}
			}
		}
	}
}
func F__ZNK17TRP_ROR_INTERSECT16trace_basic_infoEP5PARAMP18Json_writer_object(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 float64
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v21 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10300, 4)))
	if v77 != 0 {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	v25 = F__ZN11Json_writer10add_memberEPKc(m, v21, int32(8631794))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v27, int32(8455673))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v31 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v36 = F__ZN11Json_writer10add_memberEPKc(m, v31, int32(8458825))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	F__ZN11Json_writer7add_ullEy(m, v38, v34)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v41 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v44 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v46 = F__ZN11Json_writer10add_memberEPKc(m, v41, int32(8436255))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v48, v44)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v51 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	v56 = F__ZN11Json_writer10add_memberEPKc(m, v51, int32(8602985))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer8add_boolEb(m, v58, v54)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v61 == int32(0) {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v66 = F__ZN11Json_writer10add_memberEPKc(m, v61, int32(8570170))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer8add_boolEb(m, v68, base.B2i32(v64 != int32(0)))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	goto L1
L18:
	;
	v106 = v18 + int32(4)
	v108 = v18 + int32(20)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v112 = v109
	goto L27
L19:
	;
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 1))) = uint8(v88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(16764744)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v92
	if v92 == v88 {
		v104 = v88
		goto L18
	} else {
		goto L24
	}
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
	if v78 == int32(0) {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 1))) = uint8(v81)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(16764744)
	v104 = v81
	goto L18
L23:
	;
	goto L22
L24:
	;
	v99 = F__ZN11Json_writer10add_memberEPKc(m, v92, int32(8609162))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	F__ZN11Json_writer11start_arrayEv(m, v92)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v104 = v92
	goto L18
L27:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v125 == v112 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	m.G0 = v18 + int32(48)
	return
L29:
	;
	goto L28
L30:
	;
	if v104 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 112, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	v143 = v138 + v140*int32(120)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 72, 4)))
	goto L39
L33:
	;
	goto L34
L34:
	;
	F__ZN11Json_writer9end_arrayEv(m, v104)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L3
	} else {
		goto L38
	}
L37:
	;
	goto L29
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	goto L42
L40:
	;
	if v222 != 0 {
		goto L78
	} else {
		goto L79
	}
L41:
	;
	v254 = int32(m.ExcTag)
	v255 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v260 = F__ZN17Json_writer_arrayD2Ev(m, v18+int32(32))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L3
	} else {
		goto L77
	}
L42:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10300, 4)))
	if v145 != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	goto L40
L44:
	;
	v240 = int32(m.ExcTag)
	v241 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v246 = F__ZN18Json_writer_objectD2Ev(m, v18+int32(16))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L41
	} else {
		goto L76
	}
L45:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10300, 4)))
	if v195 != 0 {
		goto L64
	} else {
		goto L65
	}
L46:
	;
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))) = uint8(v157)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(16259480)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v162
	if v162 == v157 {
		v193 = v157
		v194 = int32(1)
		goto L45
	} else {
		goto L51
	}
L47:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 36, 4)))
	if v146 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v149 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 1))) = uint8(v149)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(16259480)
	v193 = v149
	v194 = int32(1)
	goto L45
L50:
	;
	goto L49
L51:
	;
	goto L52
L52:
	;
	F__ZN11Json_writer12start_objectEv(m, v162)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v171 = F__ZN11Json_writer10add_memberEPKc(m, v162, int32(8631794))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L44
	} else {
		goto L56
	}
L54:
	;
	goto L41
L55:
	;
	goto L53
L56:
	;
	F__ZN11Json_writer7add_strEPKc(m, v162, int32(8570257))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L44
	} else {
		goto L57
	}
L57:
	;
	v177 = F__ZN11Json_writer10add_memberEPKc(m, v162, int32(8421124))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L44
	} else {
		goto L58
	}
L58:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 56, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v162, v179, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L44
	} else {
		goto L59
	}
L59:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16, 8)))
	v186 = F__ZN11Json_writer10add_memberEPKc(m, v162, int32(8458825))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L44
	} else {
		goto L60
	}
L60:
	;
	F__ZN11Json_writer7add_ullEy(m, v162, v184)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L44
	} else {
		goto L61
	}
L61:
	;
	v193 = v162
	v194 = int32(0)
	goto L45
L62:
	;
	goto L71
L63:
	;
	v206 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v206)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16764744)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v210
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v210
	if v210 == v206 {
		v222 = v206
		goto L62
	} else {
		goto L68
	}
L64:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 36, 4)))
	if v196 == int32(0) {
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v199 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 1))) = uint8(v199)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16764744)
	v222 = v199
	goto L62
L67:
	;
	goto L66
L68:
	;
	v217 = F__ZN11Json_writer10add_memberEPKc(m, v210, int32(8495429))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L44
	} else {
		goto L69
	}
L69:
	;
	F__ZN11Json_writer11start_arrayEv(m, v210)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L44
	} else {
		goto L70
	}
L70:
	;
	v222 = v210
	goto L62
L71:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 4)))
	F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v18, l1, v224, v225, v144)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L43
L73:
	;
	v228 = int32(m.ExcTag)
	v229 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v232 = F__ZN17Json_writer_arrayD2Ev(m, v18)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L44
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	{
		m.ExcTag = uint32(v228)
		m.ExcVals[0] = uint64(v229)
		m.ExcPending = 1
	}
	goto L44
L76:
	;
	{
		m.ExcTag = uint32(v240)
		m.ExcVals[0] = uint64(v241)
		m.ExcPending = 1
	}
	goto L41
L77:
	;
	{
		m.ExcTag = uint32(v254)
		m.ExcVals[0] = uint64(v255)
		m.ExcPending = 1
	}
	goto L3
L78:
	;
	goto L81
L79:
	;
	goto L80
L80:
	;
	if v194 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	F__ZN11Json_writer9end_arrayEv(m, v222)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L80
L83:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L3
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	goto L89
L87:
	;
	goto L88
L88:
	;
	v112 = v112 + int32(4)
	goto L27
L89:
	;
	F__ZN11Json_writer10end_objectEv(m, v193)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L3
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v83
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
	v83 = int32(0)
	goto L1
L3:
	;
	v21 = int32(4)
	v23 = v15
	v24 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v63
	F_my_error(m, int32(4082), int32(0), v12)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L8
	} else {
		goto L12
	}
L6:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	v29 = int64(32)
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v27), base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(v29)%64))), base.I32_wrap_i64(v32), base.I32_wrap_i64(int64(base.Ui64(v32)>>(uint(v29)%64))), int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	if v41 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v21)), 0, 4)))
	if v53 != 0 {
		v21 = v21 + int32(4)
		v23 = v53
		v24 = v24 + int32(1)
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v83 = int32(1)
	goto L1
}
func F__ZNK18Alter_inplace_info24report_unsupported_errorEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v9 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
		F_my_error(m, int32(1845), int32(0), v7)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			m.G0 = v7 + int32(32)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = l1
		F_my_error(m, int32(1846), int32(0), v7+int32(16))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			m.G0 = v7 + int32(32)
			return
		}
	}
}
func F__ZNK18Sp_handler_trigger16type_lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18561496, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK20Frame_range_n_bottom15get_curr_rownumEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 117, 1))))
	if v4 == int32(1) {
		if v3 != 0 {
			v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
			return v7
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v13 = base.I32_div_u_s(v9-v10, v12)
			return base.I64_extend_i32_u(v13)
		}
	} else {
		if v3 != 0 {
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
			v23 = v16
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v21 = base.I32_div_u_s(v17-v18, v20)
			v23 = base.I64_extend_i32_u(v21)
		}
		return v23 - int64(1)
	}
}
func F__ZNK20cmp_item_sort_string7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v4 != 0 {
		v8 = v4 + int32(4)
	} else {
		v8 = int32(0)
	}
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v9 != 0 {
		v13 = v9 + int32(4)
	} else {
		v13 = int32(0)
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v8, v13, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F__ZNK20store_key_const_item4nameEv(m *base.Module, l0 int32) int32 {
	return int32(8436296)
}
func F__ZNK21Charset_loader_server29raise_unknown_collation_errorEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	v11 = v8 + int32(36)
	v13 = int32(512)
	base.MemoryFill(m, v11, int32(0), v13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(16060348)
	v18 = F_strlen(m, l1)
	mBase = m.M
	v19 = int32(18486656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = v18
	v24 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v11, v13, l1, v18, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v11
		F_my_error(m, int32(1273), int32(0), v8+int32(16))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return
		} else {
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v33 != 0 {
				v34 = m.G1
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l0
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v37, int32(1), int32(1273), int32(8519084), v8)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return
				} else {
					m.G0 = v8 + int32(560)
					return
				}
			} else {
				m.G0 = v8 + int32(560)
				return
			}
		}
	}
}
func F__ZNK21sp_instr_copen_by_ref10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
	return v2
}
func F__ZNK22Append_block_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	return base.B2i32(v2 != int32(0))
}
func F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v193 int32
	_ = v193
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v219 int32
	_ = v219
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	switch v14 - int32(59) {
	case 0:
		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 152, 4)))
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 240, 4)))
		v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v82)
		mBase = m.M
		v86 = m.ExcPending
		if v86 != 0 {
			return int32(0)
		} else {
			if v85 == int32(10) {
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v235 = v89
				m.G0 = v12 + int32(48)
				return v235
			} else {
				v92 = m.G1
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(372))), 0, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1880, 4)))
				v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1884, 1))))
				if v102&int32(4) != 0 {
					v105 = int32(64)
				} else {
					v105 = int32(32)
				}
				F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v12+int32(12), v95, v96, v97&int32(58720256)|v105)
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					return int32(0)
				} else {
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
					if base.Ui32(int32(1)) < base.Ui32(v109) {
						v235 = v5
						m.G0 = v12 + int32(48)
						return v235
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v114
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v112
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v113
						v118 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 1))) = uint8(v118)
						v120 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v120
						base.Simd_p_fx136(m, l3, v12)
						v127 = v12 + int32(12)
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
						if base.Ui32(int32(9999)) < base.Ui32(v130) {
							v156 = v120
						} else {
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
							if base.Ui32(int32(12)) < base.Ui32(v133) {
								v156 = v120
							} else {
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
								if base.Ui32(int32(31)) < base.Ui32(v136) {
									v156 = v120
								} else {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 16, 4)))
									if base.Ui32(int32(59)) < base.Ui32(v139) {
										v156 = v120
									} else {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
										if base.Ui32(int32(59)) < base.Ui32(v142) {
											v156 = v120
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 4)))
											if base.Ui32(int32(999999)) < base.Ui32(v145) {
												v156 = v120
											} else {
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 32, 4)))
												if v151 == int32(2) {
													v154 = int32(838)
												} else {
													v154 = int32(23)
												}
												v156 = base.B2i32(base.Ui32(v154) < base.Ui32(v148))
											}
										}
									}
								}
							}
						}
						if v156 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = int32(-2)
						} else {
						}
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 20, 4)))
						v162 = F_alloc_root(m, v160, int32(136))
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v169 = m.ExcPending
							if v169 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v162 == int32(0) {
								v235 = v162
							} else {
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 2))))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v175 = F__ZN4ItemC2EP3THD(m, v162, v174)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = int32(11)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 12, 4))) = int32(18522012)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(16282108)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 88, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 80, 4))) = int32(16282984)
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
								v190, v190__h = base.Simd_p_v128_load_rng(m, v12, int32(28), int32(12), int32(32))
								v192, v192__h = base.Simd_p_v128_load_nc(m, v12, int32(12))
								v193 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 10, 1))) = uint8(v193)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 2))) = uint16(v173)
								base.Simd_p_v128_store(m, v175, int32(96), v192, v192__h)
								base.Simd_p_v128_store(m, v175, int32(112), v190, v190__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v188
								v235 = v162
							}
							m.G0 = v12 + int32(48)
							return v235
						}
					}
				}
			}
		}
	case 1:
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, v17)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l1
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = uint32(v20)
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 1))) = uint8(v27)
			v30 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v30
			base.Simd_p_fx136(m, l3, v12)
			v37 = v12 + int32(12)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
			if base.Ui32(int32(9999)) < base.Ui32(v40) {
				v66 = v30
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
				if base.Ui32(int32(12)) < base.Ui32(v43) {
					v66 = v30
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
					if base.Ui32(int32(31)) < base.Ui32(v46) {
						v66 = v30
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
						if base.Ui32(int32(59)) < base.Ui32(v49) {
							v66 = v30
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
							if base.Ui32(int32(59)) < base.Ui32(v52) {
								v66 = v30
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
								if base.Ui32(int32(999999)) < base.Ui32(v55) {
									v66 = v30
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
									if v61 == int32(2) {
										v64 = int32(838)
									} else {
										v64 = int32(23)
									}
									v66 = base.B2i32(base.Ui32(v64) < base.Ui32(v58))
								}
							}
						}
					}
				}
			}
			if v66 != 0 {
				v235 = v27
				m.G0 = v12 + int32(48)
				return v235
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
				if v67 != int32(1) {
					v235 = v27
					m.G0 = v12 + int32(48)
					return v235
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4)))
					v73 = F_alloc_root(m, v71, int32(136))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v73 == int32(0) {
							v235 = v27
						} else {
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 2))))
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v206 = F__ZN4ItemC2EP3THD(m, v73, v205)
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 12, 4))) = int32(18522012)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4))) = int32(11)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = int32(16282108)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 88, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 80, 4))) = int32(16282984)
							v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
							v221, v221__h = base.Simd_p_v128_load_rng(m, v12, int32(28), int32(12), int32(32))
							v223, v223__h = base.Simd_p_v128_load_nc(m, v12, int32(12))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 2))) = uint16(v204)
							v225 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v225)
							base.Simd_p_v128_store(m, v206, int32(96), v223, v223__h)
							base.Simd_p_v128_store(m, v206, int32(112), v221, v221__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 128, 4))) = v219
							v235 = v206
						}
						m.G0 = v12 + int32(48)
						return v235
					}
				}
			}
		}
	default:
		v235 = v5
		m.G0 = v12 + int32(48)
		return v235
	}
}
func F__ZNK22Frame_n_rows_following15get_curr_rownumEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v2 != 0 {
		v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
		return v3
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v9 = base.I32_div_u_s(v5-v6, v8)
		return base.I64_extend_i32_u(v9)
	}
}
func F__ZNK22Frame_n_rows_preceding15get_curr_rownumEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v2 != 0 {
		v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
		return v3
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v9 = base.I32_div_u_s(v5-v6, v8)
		return base.I64_extend_i32_u(v9)
	}
}
func F__ZNK22Frame_n_rows_preceding29is_outside_computation_boundsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	if v2 == int32(0) {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
		v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
		if v6 != v7 {
			v10 = int32(1)
		} else {
			v10 = int32(0)
		}
	} else {
		v10 = int32(0)
	}
	return v10
}
func F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int64
	_ = v29
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v77 int32
	_ = v77
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v122 int32
	_ = v122
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v130 int32
	_ = v130
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v134 int32
	_ = v134
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	v4 = int32(0)
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(4992)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4980, 4))) = v4
	v17 = v12 + int32(4944)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = v19
	v21 = int32(220)
	v25 = int32(204)
	base.Simd_p_fx143(m, l1, v17)
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = v29
	base.Simd_p_v128_store(m, l1, v21, v9, v9__h)
	base.Simd_p_v128_store(m, l1, v25, v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4))) = int32(1)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v41 = F__ZN3LEXC2Ev(m, v12+int32(136))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		return int32(0)
	} else {
		v45 = int32(18586424)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4804, 4))) = v45
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4792, 4))) = v45
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4800, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(16770108)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4796, 4))) = v41 + int32(4792)
		F__ZN3LEX5startEP3THD(m, v41, l1)
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			v58 = int32(m.ExcTag)
			v59 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			v62 = F__ZN3LEXD2Ev(m, v41)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
			} else {
				{
					m.ExcTag = uint32(v58)
					m.ExcVals[0] = uint64(v59)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v65 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4057, 1))) = uint8(v65)
			v67 = int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4162, 1))) = uint8(v67)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4396, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4396, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4444, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4444, 4))) = v71
			v73 = int32(4492)
			v77 = int32(4476)
			v78, v78__h = base.Simd_p_fx144(m, v38, v41)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v41
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4952, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = v80
			base.Simd_p_v128_store(m, v41, v77, v78, v78__h)
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 132, 4)))
			v85 = int32(0)
			v91 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v84, l1, l0, v85, v85, int32(6), int32(3), v85, v85)
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				v191 = int32(m.ExcTag)
				v192 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v195 = F__ZN3LEXD2Ev(m, v41)
				mBase = m.M
				v196 = m.ExcPending
				if v196 != 0 {
				} else {
					{
						m.ExcTag = uint32(v191)
						m.ExcVals[0] = uint64(v192)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				if v91 == int32(0) {
					v172 = int32(1)
					v176 = F__ZN18st_select_lex_unit7cleanupEv(m, v41+int32(120))
					mBase = m.M
					v177 = m.ExcPending
					if v177 != 0 {
						v191 = int32(m.ExcTag)
						v192 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v195 = F__ZN3LEXD2Ev(m, v41)
						mBase = m.M
						v196 = m.ExcPending
						if v196 != 0 {
						} else {
							{
								m.ExcTag = uint32(v191)
								m.ExcVals[0] = uint64(v192)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = int32(0)
						v180 = F__Z19close_thread_tablesP3THD(m, l1)
						mBase = m.M
						v181 = m.ExcPending
						if v181 != 0 {
							v191 = int32(m.ExcTag)
							v192 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v195 = F__ZN3LEXD2Ev(m, v41)
							mBase = m.M
							v196 = m.ExcPending
							if v196 != 0 {
							} else {
								{
									m.ExcTag = uint32(v191)
									m.ExcVals[0] = uint64(v192)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v38
							F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m, l1, v12+int32(4944))
							mBase = m.M
							v186 = m.ExcPending
							if v186 != 0 {
								v191 = int32(m.ExcTag)
								v192 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v195 = F__ZN3LEXD2Ev(m, v41)
								mBase = m.M
								v196 = m.ExcPending
								if v196 != 0 {
								} else {
									{
										m.ExcTag = uint32(v191)
										m.ExcVals[0] = uint64(v192)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v198 = F__ZN3LEXD2Ev(m, v41)
								mBase = m.M
								v199 = m.ExcPending
								if v199 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(4992)
									return v172
								}
							}
						}
					}
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 4)))
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 4)))
					if v97|v98 != 0 {
						v103 = int32(1)
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
						v103 = base.B2i32(v100 != int32(0))
					}
					v104 = F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb(m, l1, v91, v103)
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						v191 = int32(m.ExcTag)
						v192 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v195 = F__ZN3LEXD2Ev(m, v41)
						mBase = m.M
						v196 = m.ExcPending
						if v196 != 0 {
						} else {
							{
								m.ExcTag = uint32(v191)
								m.ExcVals[0] = uint64(v192)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v106 = int32(1)
						if v104 != 0 {
							v172 = v106
							v176 = F__ZN18st_select_lex_unit7cleanupEv(m, v41+int32(120))
							mBase = m.M
							v177 = m.ExcPending
							if v177 != 0 {
								v191 = int32(m.ExcTag)
								v192 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v195 = F__ZN3LEXD2Ev(m, v41)
								mBase = m.M
								v196 = m.ExcPending
								if v196 != 0 {
								} else {
									{
										m.ExcTag = uint32(v191)
										m.ExcVals[0] = uint64(v192)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = int32(0)
								v180 = F__Z19close_thread_tablesP3THD(m, l1)
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
									v191 = int32(m.ExcTag)
									v192 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v195 = F__ZN3LEXD2Ev(m, v41)
									mBase = m.M
									v196 = m.ExcPending
									if v196 != 0 {
									} else {
										{
											m.ExcTag = uint32(v191)
											m.ExcVals[0] = uint64(v192)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v38
									F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m, l1, v12+int32(4944))
									mBase = m.M
									v186 = m.ExcPending
									if v186 != 0 {
										v191 = int32(m.ExcTag)
										v192 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v195 = F__ZN3LEXD2Ev(m, v41)
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
										} else {
											{
												m.ExcTag = uint32(v191)
												m.ExcVals[0] = uint64(v192)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v198 = F__ZN3LEXD2Ev(m, v41)
										mBase = m.M
										v199 = m.ExcPending
										if v199 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(4992)
											return v172
										}
									}
								}
							}
						} else {
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 148, 4)))
							v111 = F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string(m, v108, l0+int32(20))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								v191 = int32(m.ExcTag)
								v192 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v195 = F__ZN3LEXD2Ev(m, v41)
								mBase = m.M
								v196 = m.ExcPending
								if v196 != 0 {
								} else {
									{
										m.ExcTag = uint32(v191)
										m.ExcVals[0] = uint64(v192)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v111 != 0 {
									v116 = F__ZN17Column_definitionC2EP3THDP5FieldS3_(m, v12+int32(16), l1, v111, int32(0))
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										v191 = int32(m.ExcTag)
										v192 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v195 = F__ZN3LEXD2Ev(m, v41)
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
										} else {
											{
												m.ExcTag = uint32(v191)
												m.ExcVals[0] = uint64(v192)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v118
										v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v120
										v122 = int32(16)
										base.Simd_p_fx145(m, v116, l2)
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 31, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 31, 4))) = v126
										v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 36, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 8))) = v128
										v130 = int32(44)
										v134 = int32(60)
										base.Simd_p_fx146(m, v116, l2)
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 84, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4))) = v138
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 76, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4))) = v140
										v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 104, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8))) = v142
										v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 112, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4))) = v144
										v146 = int32(88)
										base.Simd_p_fx147(m, v116, l2)
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 80, 4)))
										if v138 != 0 {
											v153 = v150
										} else {
											v153 = l2 + int32(76)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v153
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v155 & int32(-2)
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v160 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, l2, l1, v159)
										mBase = m.M
										v161 = m.ExcPending
										if v161 != 0 {
											v191 = int32(m.ExcTag)
											v192 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v195 = F__ZN3LEXD2Ev(m, v41)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
											} else {
												{
													m.ExcTag = uint32(v191)
													m.ExcVals[0] = uint64(v192)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v172 = v160
											v176 = F__ZN18st_select_lex_unit7cleanupEv(m, v41+int32(120))
											mBase = m.M
											v177 = m.ExcPending
											if v177 != 0 {
												v191 = int32(m.ExcTag)
												v192 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v195 = F__ZN3LEXD2Ev(m, v41)
												mBase = m.M
												v196 = m.ExcPending
												if v196 != 0 {
												} else {
													{
														m.ExcTag = uint32(v191)
														m.ExcVals[0] = uint64(v192)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = int32(0)
												v180 = F__Z19close_thread_tablesP3THD(m, l1)
												mBase = m.M
												v181 = m.ExcPending
												if v181 != 0 {
													v191 = int32(m.ExcTag)
													v192 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v12
													v195 = F__ZN3LEXD2Ev(m, v41)
													mBase = m.M
													v196 = m.ExcPending
													if v196 != 0 {
													} else {
														{
															m.ExcTag = uint32(v191)
															m.ExcVals[0] = uint64(v192)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v38
													F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m, l1, v12+int32(4944))
													mBase = m.M
													v186 = m.ExcPending
													if v186 != 0 {
														v191 = int32(m.ExcTag)
														v192 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v12
														v195 = F__ZN3LEXD2Ev(m, v41)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
														} else {
															{
																m.ExcTag = uint32(v191)
																m.ExcVals[0] = uint64(v192)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v198 = F__ZN3LEXD2Ev(m, v41)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return int32(0)
														} else {
															m.G0 = v12 + int32(4992)
															return v172
														}
													}
												}
											}
										}
									}
								} else {
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v163
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v162
									F_my_error(m, int32(1054), int32(0), v12)
									mBase = m.M
									v169 = m.ExcPending
									if v169 != 0 {
										v191 = int32(m.ExcTag)
										v192 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v195 = F__ZN3LEXD2Ev(m, v41)
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
										} else {
											{
												m.ExcTag = uint32(v191)
												m.ExcVals[0] = uint64(v192)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v172 = v106
										v176 = F__ZN18st_select_lex_unit7cleanupEv(m, v41+int32(120))
										mBase = m.M
										v177 = m.ExcPending
										if v177 != 0 {
											v191 = int32(m.ExcTag)
											v192 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v195 = F__ZN3LEXD2Ev(m, v41)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
											} else {
												{
													m.ExcTag = uint32(v191)
													m.ExcVals[0] = uint64(v192)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = int32(0)
											v180 = F__Z19close_thread_tablesP3THD(m, l1)
											mBase = m.M
											v181 = m.ExcPending
											if v181 != 0 {
												v191 = int32(m.ExcTag)
												v192 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v195 = F__ZN3LEXD2Ev(m, v41)
												mBase = m.M
												v196 = m.ExcPending
												if v196 != 0 {
												} else {
													{
														m.ExcTag = uint32(v191)
														m.ExcVals[0] = uint64(v192)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v38
												F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m, l1, v12+int32(4944))
												mBase = m.M
												v186 = m.ExcPending
												if v186 != 0 {
													v191 = int32(m.ExcTag)
													v192 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v12
													v195 = F__ZN3LEXD2Ev(m, v41)
													mBase = m.M
													v196 = m.ExcPending
													if v196 != 0 {
													} else {
														{
															m.ExcTag = uint32(v191)
															m.ExcVals[0] = uint64(v192)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v198 = F__ZN3LEXD2Ev(m, v41)
													mBase = m.M
													v199 = m.ExcPending
													if v199 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(4992)
														return v172
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK23Annotate_rows_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	return base.B2i32(v2 != v3) & base.B2i32(v5 != v3)
}
func F__ZNK24Duplicate_weedout_picker11is_disabledEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	return v2
}
func F__ZNK26sp_instr_set_trigger_field14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3
	return
}
func F__ZNK27sp_instr_set_ps_placeholder21type_extra_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3
	return
}
func F__ZNK28Column_definition_attributes24pack_flag_to_pack_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v9 = int32(base.Ui32(v3)>>(uint(int32(3))%32))&int32(15) - int32(1)
	if base.Ui32(v9) <= base.Ui32(int32(8)) {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16063028, 1))))
		v13 = v12
	} else {
		v13 = int32(0)
	}
	return v13
}
func F__ZNK28Func_handler_add_time_string18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 2))))
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v15 = F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m, v12, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if base.Ui32(v15) < base.Ui32(v8) {
			v20 = v8
		} else {
			v20 = v15
		}
		if v20 == int32(0) {
			v38 = int64(19)
		} else {
			if v20 != int32(39) {
				v25 = int32(6)
				if base.Ui32(v25) <= base.Ui32(v20) {
					v28 = v25
				} else {
					v28 = v20
				}
				v38 = base.I64_extend_i32_u(v28)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v28+int32(20))
			} else {
				v38 = int64(167503724570)
			}
		}
		v39 = m.G1
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2500, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v43
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v38
		v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 88, 4))))
		v52 = v49 * (v38 & int64(4294967295))
		if base.I32_wrap_i64(int64(base.Ui64(v52)>>(uint(int64(32))%64))) != 0 {
			v57 = int32(-1)
		} else {
			v57 = base.I32_wrap_i64(v52)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v57
		return int32(0)
	}
}
func F__ZNK29Sys_var_charset_collation_map16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN29Sys_var_charset_collation_map14make_value_ptrEP3THDRK24Charset_collation_map_st(m, l1, int32(27403632))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK29Sys_var_charset_collation_map17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ZN29Sys_var_charset_collation_map14make_value_ptrEP3THDRK24Charset_collation_map_st(m, l1, l1+int32(2576))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK30Func_handler_assoc_array_prior7val_strEP17Item_handled_funcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	v14 = F___dynamic_cast(m, l1, int32(16265756), int32(16888780), int32(-2))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10476, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v18, v20)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v26<<(uint(int32(2))%32))), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 152, 4)))
			if v31 != 0 {
				v35 = F___dynamic_cast(m, v31, int32(16042980), int32(16889856), int32(0))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = v35
					v38 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18521900)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v38)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(343597383680)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4)))
					v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v50, v9+int32(8))
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						v64 = int32(m.ExcTag)
						v65 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v68 == int32(1) {
							v71 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v55 == int32(0) {
							v83 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v83)
							v90 = int32(0)
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v91 == int32(1) {
								v94 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v96)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(112)
									return v90
								}
							} else {
								m.G0 = v9 + int32(112)
								return v90
							}
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 600, 4)))
							v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v37, v55, l2)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								v64 = int32(m.ExcTag)
								v65 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v68 == int32(1) {
									v71 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v73)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v64)
											m.ExcVals[0] = uint64(v65)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v61)
								if v61 != 0 {
									v88 = int32(0)
								} else {
									v88 = l2
								}
								v90 = v88
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v91 == int32(1) {
									v94 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v96)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(112)
										return v90
									}
								} else {
									m.G0 = v9 + int32(112)
									return v90
								}
							}
						}
					}
				}
			} else {
				v37 = int32(0)
				v38 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18521900)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v38)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(343597383680)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4)))
				v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v50, v9+int32(8))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v68 == int32(1) {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v55 == int32(0) {
						v83 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v83)
						v90 = int32(0)
						v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v91 == int32(1) {
							v94 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v96)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(112)
								return v90
							}
						} else {
							m.G0 = v9 + int32(112)
							return v90
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 600, 4)))
						v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v37, v55, l2)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v68 == int32(1) {
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v71)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v61)
							if v61 != 0 {
								v88 = int32(0)
							} else {
								v88 = l2
							}
							v90 = v88
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v91 == int32(1) {
								v94 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v94)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v96)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(112)
									return v90
								}
							} else {
								m.G0 = v9 + int32(112)
								return v90
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK30Item_func_json_object_to_array17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559096, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK30Item_nodeset_func_parentbyname17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8636416)
	return
}
func F__ZNK33Item_str_ascii_func_args_geometry15check_argumentsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 860, 4)))
	m.T0[v10].(func(*base.Module, int32, int32))(m, v5+int32(8), l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item(m, v5+int32(8), v18)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v5 + int32(16)
			return v19
		}
	}
}
func F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v75 int64
	_ = v75
	var v79 int64
	_ = v79
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v10 != 0 {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
		v15 = v11 & (v12 ^ int32(-1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v15)
	} else {
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 236, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 120, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v19)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 == int32(18769956) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, l1, l0)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v146 = v31
					m.G0 = v8 + int32(16)
					return v146
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v33 == int32(0) {
					v38 = base.AtomicLoad32_8u(m, int32(27751448), int32(0))
					if v38&int32(1) != 0 {
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 80, 4)))
						v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, int32(27751412), l2)
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
							return int32(0)
						} else {
							v146 = v142
							m.G0 = v8 + int32(16)
							return v146
						}
					} else {
						v42 = F___cxa_guard_acquire(m, int32(27751448))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							if v42 == int32(0) {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 80, 4)))
								v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, int32(27751412), l2)
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
									return int32(0)
								} else {
									v146 = v142
									m.G0 = v8 + int32(16)
									return v146
								}
							} else {
								F__ZN8Datetime4zeroEv(m, int32(27751412))
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									v49 = int32(m.ExcTag)
									v50 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_guard_abort(m, int32(27751448))
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
									} else {
										{
											m.ExcTag = uint32(v49)
											m.ExcVals[0] = uint64(v50)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									F___cxa_guard_release(m, int32(27751448))
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										return int32(0)
									} else {
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 80, 4)))
										v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, l1, int32(27751412), l2)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
											return int32(0)
										} else {
											v146 = v142
											m.G0 = v8 + int32(16)
											return v146
										}
									}
								}
							}
						}
					}
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v59 = v33 - int32(5)
					if base.Ui32(v59) < base.Ui32(int32(3)) {
						v67 = v59<<(uint(int32(1))%32) + int32(2)
					} else {
						v67 = int32(0)
					}
					v68 = int32(0)
					v70 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 3, 1))))
					v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2, 1))))
					v75 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1, 1))))
					v79 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v70 | v71<<(uint(int64(8))%64) | v75<<(uint(int64(16))%64) | v79<<(uint(int64(24))%64)
					if base.Ui32(int32(6)) < base.Ui32(v67) {
						v126 = v68
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v126
					} else {
						v87 = int32(1) << (uint(v67) % 32)
						if v87&int32(6) == int32(0) {
							if v87&int32(24) != 0 {
								v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 5, 1))))
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))))
								v119 = (v112 | v113<<(uint(int32(8))%32)) * int32(100)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v119
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 16951696, 4)))
								if base.Ui32(v119) <= base.Ui32(v123) {
								} else {
									v126 = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v126
								}
							} else {
								if int32(1)<<(uint(v67)%32)&int32(96) == int32(0) {
									v126 = v68
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v126
								} else {
									v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 6, 1))))
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 5, 1))))
									v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))))
									v119 = v100 | v101<<(uint(int32(8))%32) | v105<<(uint(int32(16))%32)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v119
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 16951696, 4)))
									if base.Ui32(v119) <= base.Ui32(v123) {
									} else {
										v126 = v123
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v126
									}
								}
							}
						} else {
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 1))))
							v119 = v109 * int32(10000)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v119
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 16951696, 4)))
							if base.Ui32(v119) <= base.Ui32(v123) {
							} else {
								v126 = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v126
							}
						}
					}
					v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 84, 4)))
					v134 = m.T0[v133].(func(*base.Module, int32, int32, int32) int32)(m, l1, v8, l2)
					mBase = m.M
					v135 = m.ExcPending
					if v135 != 0 {
						return int32(0)
					} else {
						v146 = v134
						m.G0 = v8 + int32(16)
						return v146
					}
				}
			}
		}
	}
}
func F__ZNK34Item_nodeset_func_descendantbyname17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8636435)
	return
}
func F__ZNK35Func_handler_bit_count_int_to_slong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int64)(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 74, 1))))
		if v12 == int32(0) {
			v24 = int32(0)
			v25 = base.I64_extend_i32_u(base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v9)>>(uint(int64(32))%64)))) + base.I32_popcnt(base.I32_wrap_i64(v9)))
		} else {
			v24 = int32(1)
			v25 = v9
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v25
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v24)
		return
	}
}
func F__ZNK35Func_handler_date_add_interval_time18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int64
	_ = v101
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 284, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
			v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v9)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 256, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v22, v13, v9)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v35 = v26
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					if v38 == int32(8) {
						if base.Ui32(int32(7)) <= base.Ui32(v35) {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v67 = m.G1
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 != 0 {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
									v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											v92 = v81
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(11)
											} else {
												v101 = int64(10)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v83 = int32(6)
									v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
									if base.Ui32(v83) <= base.Ui32(v84) {
										v87 = v83
									} else {
										v87 = v84
									}
									v92 = v87
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(11)
									} else {
										v101 = int64(10)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v105 = int64(6)
							v107 = int64(11)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					} else {
						if v38&int32(-4) == int32(16) {
							if base.Ui32(int32(7)) <= base.Ui32(v35) {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								v67 = m.G1
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
								v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									if v73 != 0 {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
										v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
											v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
												return int32(0)
											} else {
												v92 = v81
												v94 = v92 & int32(65535)
												if base.Ui32(int32(6)) <= base.Ui32(v94) {
													v97 = int32(6)
												} else {
													v97 = v94
												}
												if v94 != 0 {
													v101 = int64(11)
												} else {
													v101 = int64(10)
												}
												v105 = base.I64_extend_i32_u(v97)
												v107 = v101
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
												return int32(0)
											}
										}
									} else {
										v83 = int32(6)
										v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
										if base.Ui32(v83) <= base.Ui32(v84) {
											v87 = v83
										} else {
											v87 = v84
										}
										v92 = v87
										v94 = v92 & int32(65535)
										if base.Ui32(int32(6)) <= base.Ui32(v94) {
											v97 = int32(6)
										} else {
											v97 = v94
										}
										if v94 != 0 {
											v101 = int64(11)
										} else {
											v101 = int64(10)
										}
										v105 = base.I64_extend_i32_u(v97)
										v107 = v101
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
										return int32(0)
									}
								}
							} else {
								v105 = int64(6)
								v107 = int64(11)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
								return int32(0)
							}
						} else {
							if v38 == int32(7) {
								v47 = int32(6)
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
								v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
								if base.Ui32(v47) <= base.Ui32(v49) {
									v52 = v47
								} else {
									v52 = v49
								}
								if base.Ui32(v52) < base.Ui32(v35) {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v67 = m.G1
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
									v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										if v73 != 0 {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
											v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
												v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
													return int32(0)
												} else {
													v92 = v81
													v94 = v92 & int32(65535)
													if base.Ui32(int32(6)) <= base.Ui32(v94) {
														v97 = int32(6)
													} else {
														v97 = v94
													}
													if v94 != 0 {
														v101 = int64(11)
													} else {
														v101 = int64(10)
													}
													v105 = base.I64_extend_i32_u(v97)
													v107 = v101
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
													return int32(0)
												}
											}
										} else {
											v83 = int32(6)
											v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
											if base.Ui32(v83) <= base.Ui32(v84) {
												v87 = v83
											} else {
												v87 = v84
											}
											v92 = v87
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(11)
											} else {
												v101 = int64(10)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v54 = int32(6)
									v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
									if base.Ui32(v54) <= base.Ui32(v55) {
										v58 = v54
									} else {
										v58 = v55
									}
									v92 = v58
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(11)
									} else {
										v101 = int64(10)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							} else {
								if v35 != 0 {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v67 = m.G1
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
									v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										if v73 != 0 {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
											v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
												v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
													return int32(0)
												} else {
													v92 = v81
													v94 = v92 & int32(65535)
													if base.Ui32(int32(6)) <= base.Ui32(v94) {
														v97 = int32(6)
													} else {
														v97 = v94
													}
													if v94 != 0 {
														v101 = int64(11)
													} else {
														v101 = int64(10)
													}
													v105 = base.I64_extend_i32_u(v97)
													v107 = v101
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
													return int32(0)
												}
											}
										} else {
											v83 = int32(6)
											v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
											if base.Ui32(v83) <= base.Ui32(v84) {
												v87 = v83
											} else {
												v87 = v84
											}
											v92 = v87
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(11)
											} else {
												v101 = int64(10)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v105 = int64(0)
									v107 = int64(10)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						}
					}
				}
			}
		} else {
			v28 = int32(6)
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 2))))
			if base.Ui32(v28) <= base.Ui32(v29) {
				v32 = v28
			} else {
				v32 = v29
			}
			v35 = v32
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
			if v38 == int32(8) {
				if base.Ui32(int32(7)) <= base.Ui32(v35) {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v67 = m.G1
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
					v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 != 0 {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
							v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
								v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									v92 = v81
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(11)
									} else {
										v101 = int64(10)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v83 = int32(6)
							v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
							if base.Ui32(v83) <= base.Ui32(v84) {
								v87 = v83
							} else {
								v87 = v84
							}
							v92 = v87
							v94 = v92 & int32(65535)
							if base.Ui32(int32(6)) <= base.Ui32(v94) {
								v97 = int32(6)
							} else {
								v97 = v94
							}
							if v94 != 0 {
								v101 = int64(11)
							} else {
								v101 = int64(10)
							}
							v105 = base.I64_extend_i32_u(v97)
							v107 = v101
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					}
				} else {
					v105 = int64(6)
					v107 = int64(11)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
					return int32(0)
				}
			} else {
				if v38&int32(-4) == int32(16) {
					if base.Ui32(int32(7)) <= base.Ui32(v35) {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v67 = m.G1
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
						v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 != 0 {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
								v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
									v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										return int32(0)
									} else {
										v92 = v81
										v94 = v92 & int32(65535)
										if base.Ui32(int32(6)) <= base.Ui32(v94) {
											v97 = int32(6)
										} else {
											v97 = v94
										}
										if v94 != 0 {
											v101 = int64(11)
										} else {
											v101 = int64(10)
										}
										v105 = base.I64_extend_i32_u(v97)
										v107 = v101
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
										return int32(0)
									}
								}
							} else {
								v83 = int32(6)
								v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
								if base.Ui32(v83) <= base.Ui32(v84) {
									v87 = v83
								} else {
									v87 = v84
								}
								v92 = v87
								v94 = v92 & int32(65535)
								if base.Ui32(int32(6)) <= base.Ui32(v94) {
									v97 = int32(6)
								} else {
									v97 = v94
								}
								if v94 != 0 {
									v101 = int64(11)
								} else {
									v101 = int64(10)
								}
								v105 = base.I64_extend_i32_u(v97)
								v107 = v101
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
								return int32(0)
							}
						}
					} else {
						v105 = int64(6)
						v107 = int64(11)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
						return int32(0)
					}
				} else {
					if v38 == int32(7) {
						v47 = int32(6)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
						v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
						if base.Ui32(v47) <= base.Ui32(v49) {
							v52 = v47
						} else {
							v52 = v49
						}
						if base.Ui32(v52) < base.Ui32(v35) {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v67 = m.G1
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 != 0 {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
									v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											v92 = v81
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(11)
											} else {
												v101 = int64(10)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v83 = int32(6)
									v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
									if base.Ui32(v83) <= base.Ui32(v84) {
										v87 = v83
									} else {
										v87 = v84
									}
									v92 = v87
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(11)
									} else {
										v101 = int64(10)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v54 = int32(6)
							v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
							if base.Ui32(v54) <= base.Ui32(v55) {
								v58 = v54
							} else {
								v58 = v55
							}
							v92 = v58
							v94 = v92 & int32(65535)
							if base.Ui32(int32(6)) <= base.Ui32(v94) {
								v97 = int32(6)
							} else {
								v97 = v94
							}
							if v94 != 0 {
								v101 = int64(11)
							} else {
								v101 = int64(10)
							}
							v105 = base.I64_extend_i32_u(v97)
							v107 = v101
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					} else {
						if v35 != 0 {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v67 = m.G1
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 != 0 {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
									v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 256, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											v92 = v81
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(11)
											} else {
												v101 = int64(10)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v83 = int32(6)
									v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
									if base.Ui32(v83) <= base.Ui32(v84) {
										v87 = v83
									} else {
										v87 = v84
									}
									v92 = v87
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(11)
									} else {
										v101 = int64(10)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v105 = int64(0)
							v107 = int64(10)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F__ZNK35Func_handler_date_add_interval_time8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v9 = m.G0
	v11 = v9 - int32(96)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v17&int32(4) != 0 {
		v20 = int32(64)
	} else {
		v20 = int32(32)
	}
	v23 = base.I64_extend_i32_u(v20) | int64(4328521732)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v23
	F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v11+int32(8), l1, v11+int32(44), v14, v11)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		return int32(0)
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
		if v34 != int32(2) {
			v68 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v68)
			m.G0 = v11 + int32(96)
			return v68
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v38
			base.Simd_p_fx129(m, v11, l3)
			v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
			v55 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v51, v52, v11+int32(48))
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				if v55 != 0 {
					v68 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v68)
					m.G0 = v11 + int32(96)
					return v68
				} else {
					if v48&int32(1) != 0 {
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))))
						v61 = v59 ^ int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 1))) = uint8(v61)
					} else {
					}
					v66 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l3, v52, v11+int32(48), int32(1))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v68 = v66
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v68)
						m.G0 = v11 + int32(96)
						return v68
					}
				}
			}
		}
	}
}
func F__ZNK36Func_handler_bit_or_int_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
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
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 74, 1))))
		if v13 != 0 {
			v25 = int32(1)
			v26 = v10
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v26
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v25)
			return
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int64)(m, v16)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 74, 1))))
				if v22 != 0 {
					v23 = int64(0)
				} else {
					v23 = v19 | v10
				}
				v25 = v22
				v26 = v23
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v25)
				return
			}
		}
	}
}
func F__ZNK38Lex_exact_charset_opt_extended_collate29find_mapped_default_collationEP8Sql_usedRK24Charset_collation_map_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if v11&int32(32) != 0 {
		v23 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	if int32(0) < v24 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v17 = F_get_charset_by_csname(m, v14, int32(32), int32(16))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v17 != 0 {
		v23 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(0)
L6:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70 | int32(16)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	return v74
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v30 = v24 - int32(1)
	v34 = int32(0)
	goto L10
L8:
	;
	goto L9
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v65 | int32(16)
	return v23
L10:
	;
	v41 = int32(base.Ui32(v30+v34) >> (uint(int32(1)) % 32))
	v44 = l2 + v41<<(uint(int32(3))%32)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v46 == v27 {
		goto L6
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	v50 = base.B2i32(base.Ui32(v46) < base.Ui32(v27))
	if base.Ui32(v46) < base.Ui32(v27) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v51 = v41 + int32(1)
	goto L15
L14:
	;
	v51 = v34
	goto L15
L15:
	;
	if base.Ui32(v46) < base.Ui32(v27) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v54 = v30
	goto L18
L17:
	;
	v54 = v41 - int32(1)
	goto L18
L18:
	;
	if v51 <= v54 {
		v30 = v54
		v34 = v51
		goto L10
	} else {
		goto L19
	}
L19:
	;
	goto L11
}
func F__ZNK3LEX23vers_history_generatingEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v4 - int32(4) {
	case 0, 36, 37, 67, 68:
		v26 = int32(1)
		return v26
	case 1, 2:
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4080, 4)))
		return base.B2i32(v13 == int32(2))
	case 3:
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4692, 1))))
		return base.B2i32(v7&int32(2) == int32(0))
	default:
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 110, 1))))
		v26 = int32(base.Ui32(v21&int32(64)) >> (uint(int32(6)) % 32))
		return v26
	case 26:
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4080, 4)))
		return base.B2i32(v17 == int32(1))
	}
}
func F__ZNK3THD23binlog_need_stmt_formatEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1908, 1))))
	if v4&int32(16) == int32(0) {
		return int32(0)
	} else {
		v12 = F_thd_get_ha_data(m, l0, int32(27471048))
		mBase = m.M
		if v12 == int32(0) {
			return int32(1)
		} else {
			v18 = int32(1)
			if l1 != 0 {
				v43 = v18
				v46 = v43
			} else {
				v20 = F_thd_get_ha_data(m, l0, int32(27471048))
				mBase = m.M
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
				if v21 == int32(2) {
					v46 = int32(0)
				} else {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2455, 1))))
					if v25 != 0 {
						v46 = int32(0)
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 496, 4)))
						if v27 != 0 {
							v43 = v18
						} else {
							v29 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 528, 4))))
							v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 272, 8)))
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 312, 4)))
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 304, 4)))
							if v29 == v30+base.I64_extend_i32_s(v31-v32) {
								v43 = int32(0)
							} else {
								v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 500, 1))))
								v43 = base.B2i32(v37&int32(10) != int32(0))
							}
						}
						v46 = v43
					}
				}
			}
			if v46 != 0 {
				v49 = int32(496)
			} else {
				v49 = int32(232)
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v49)), 0, 4)))
			return base.B2i32(v51 == int32(0))
		}
	}
}
func F__ZNK40Func_handler_shift_left_int_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int64
	_ = v24
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 74, 1))))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int64)(m, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
			if v12|v19 != 0 {
				v31 = int64(0)
				v32 = int32(1)
			} else {
				v24 = int64(0)
				if v17&int64(4294967232) == v24 {
					v29 = v10 << (uint(v17) % 64)
				} else {
					v29 = v24
				}
				v31 = v29
				v32 = int32(0)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v32)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v31
			return
		}
	}
}
func F__ZNK44Func_handler_shift_left_decimal_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int64
	_ = v39
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	v4 = int64(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = F__ZN4VDecC2EP4Item(m, v9+int32(-60), v16)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		if v19 != 0 {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))))
			v23 = F__ZNK10my_decimal11to_longlongEb(m, v19, base.B2i32(v20 == int32(0)))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v25 = v23
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32) int64)(m, v27)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					v32 = int32(1)
					if v19 == int32(0) {
						v46 = v4
						v47 = v32
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
						if v35&int32(1) != 0 {
							v46 = v4
							v47 = v32
						} else {
							v39 = int64(0)
							if v30&int64(4294967232) == v39 {
								v44 = v25 << (uint(v30) % 64)
							} else {
								v44 = v39
							}
							v46 = v44
							v47 = int32(0)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v47)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v46
					m.G0 = v11 - int32(-64)
					return
				}
			}
		} else {
			v25 = v4
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32) int64)(m, v27)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				v32 = int32(1)
				if v19 == int32(0) {
					v46 = v4
					v47 = v32
				} else {
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
					if v35&int32(1) != 0 {
						v46 = v4
						v47 = v32
					} else {
						v39 = int64(0)
						if v30&int64(4294967232) == v39 {
							v44 = v25 << (uint(v30) % 64)
						} else {
							v44 = v39
						}
						v46 = v44
						v47 = int32(0)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v47)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v46
				m.G0 = v11 - int32(-64)
				return
			}
		}
	}
}
func F__ZNK4Item21type_extra_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	return
}
func F__ZNK4Item26check_type_can_return_boolERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 236, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK5Field14optimize_rangeEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 468, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32) int32)(m, v5, l1, l2, int32(1))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return int32(base.Ui32(v9&int32(8)) >> (uint(int32(3)) % 32))
	}
}
func F__ZNK5Field20charset_for_protocolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 208, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v14 = int32(18521900)
			return v14
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 444, 4)))
			v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v12
				return v14
			}
		}
	}
}
func F__ZNK5Field23type_numeric_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 304, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v7)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 1))))
		v15 = int32(base.Ui32(v11)>>(uint(int32(5))%32)) & int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v15)
		return
	}
}
func F__ZNK5Field8set_noteEji(m *base.Module, l0 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
		v15 = v10
	} else {
		v11 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
		v15 = v14
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10364, 4)))
	if int32(2) <= v16 {
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10072, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10072, 8))) = v19 + int64(1)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2516, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(1060))), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16248, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v28
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v15, int32(0), int32(1265), v27, v7)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			m.G0 = v7 + int32(16)
			return
		}
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F__ZNK6Schema22make_item_func_replaceEP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(176))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v12 != 0 {
			v22 = F__ZN4ItemC2EP3THD(m, v12, l1)
			mBase = m.M
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16279172)
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))))
			v31 = v29 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))) = uint16(v31)
			v34 = F_thd_alloc(m, l1, int32(12))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				v36 = int32(m.ExcTag)
				v37 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v40 = F__ZN16Item_basic_valueD2Ev(m, v22)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v36)
						m.ExcVals[0] = uint64(v37)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = v34
				if v34 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = int32(3)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = l2
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = l3
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = l4
				} else {
				}
				v51 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 1))) = uint8(v51)
				v53 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 104, 8))) = v53
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 8))) = v53
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16362360)
				v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 70, 2))))
				v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
				v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
				v62 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 2))) = uint16(v62)
				v64 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4))) = v64
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16543596)
				v68, v68__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v22, int32(132), v68, v68__h)
				v71 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 2))) = uint16(v71)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4))) = v64
				base.Simd_p_v128_store(m, v22, int32(156), v8, v8__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 2))) = uint16(v71)
				v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))))
				v82 = v79 | (v59 | (v61 | v60))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))) = uint16(v82)
				return v12
			}
		} else {
			return v12
		}
	}
}
func F__ZNK6String26can_be_safely_converted_toEPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 == int32(18521900) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v13, v13+v14, v14, v8+int32(8))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			v84 = base.B2i32(v24 == v25-v13)
			m.G0 = v8 + int32(32)
			return v84
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18521900)
		v30, v30__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(12), v30, v30__h)
		v33 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v33)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v33
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v43 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v8+int32(8), v39, v40, v10, l1, v8+int32(4))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			v45 = int32(m.ExcTag)
			v46 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v49 == int32(1) {
				v52 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v52)
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v54)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v45)
						m.ExcVals[0] = uint64(v46)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v45)
					m.ExcVals[0] = uint64(v46)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v65 == int32(1) {
				v68 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v68)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v70)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v84 = base.B2i32(v64 == int32(0))
					m.G0 = v8 + int32(32)
					return v84
				}
			} else {
				v84 = base.B2i32(v64 == int32(0))
				m.G0 = v8 + int32(32)
				return v84
			}
		}
	}
}
func F__ZNK6ha_seq11index_flagsEjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return int32(79)
}
func F__ZNK7ha_heap11index_flagsEjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 260, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+l1*int32(120))), 64, 4)))
	if v12 == int32(1) {
		v15 = int32(15)
	} else {
		v15 = int32(144)
	}
	return v15
}
func F__ZNK7ha_heap11table_flagsEv(m *base.Module, l0 int32) int64 {
	return int64(216172837952578217)
}
func F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v10 != int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v22 = int32(0)
	v25 = int32(0)
	goto L6
L2:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v19
	return
L3:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if v13&int64(67108864) != int64(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	goto L1
L5:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547124, 0, 4)))
	if base.Ui32(v70) < base.Ui32(v72) {
		goto L18
	} else {
		goto L19
	}
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406012, 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v22)), 0, 4)))
	v38 = v29
	v39 = v33
	goto L10
L7:
	;
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v66
	return
L8:
	;
	if v55 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v43 == int32(0) {
		v55 = int32(1)
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v55 = int32(0)
	goto L9
L12:
	;
	v46 = int32(1)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v43 == v48 {
		v38 = v38 + v46
		v39 = v39 + v46
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v62 = v25 + int32(1)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406020, 0, 4)))
	if base.Ui32(v62) <= base.Ui32(v64) {
		v22 = v22 + int32(4)
		v25 = v62
		goto L6
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L7
L17:
	;
	goto L5
L18:
	;
	v74 = v70
	goto L20
L19:
	;
	v74 = v72
	goto L20
L20:
	;
	if base.Ui32(int32(512)) <= base.Ui32(v74) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v77 = int32(512)
	goto L23
L22:
	;
	v77 = v74
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 516, 4))) = v77
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
	if v77 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	base.MemoryCopy(m, l3, v68, v77)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 516, 4)))
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v82)), 0, 1))) = uint8(v84)
	v87 = v70 - v72
	if base.Ui32(v87) <= base.Ui32(v70) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v90 = v87
	goto L29
L28:
	;
	v90 = v84
	goto L29
L29:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 516, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 104, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 36, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v80, v74+v68, v90, l3+v91, int32(512)-v91)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return
L31:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 516, 4)))
	v100 = v97 + v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 516, 4))) = v100
	v103 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+l3)), 0, 1))) = uint8(v103)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v106
	return
}
func F__ZNK7handler24max_supported_key_lengthEv(m *base.Module, l0 int32) int32 {
	return int32(3072)
}
func F__ZNK7sys_var25session_no_lock_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 56, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK8sp_instr13get_cont_destEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	return v2 + int32(1)
}
func F__ZNK9ha_myisam11auto_repairEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999872, 0, 8)))
	return base.B2i32(l1 == int32(145)) & base.B2i32(v6 != int64(32))
}
func F__ZNK9ha_myisam23max_supported_key_partsEv(m *base.Module, l0 int32) int32 {
	return int32(32)
}
func F__ZNK9trx_sys_t17clone_oldest_viewEP12ReadViewBase(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int64
	_ = v38
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int64
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int64
	_ = v217
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int64
	_ = v240
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int64
	_ = v297
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v316 int64
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v367 int32
	_ = v367
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v418 int64
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v446 int32
	_ = v446
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v515 int32
	_ = v515
	var v516, v516__h uint64
	_, _ = v516, v516__h
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v566 int64
	_ = v566
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v631 int64
	_ = v631
	var v653 int32
	_ = v653
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v727 int32
	_ = v727
	var v733 int64
	_ = v733
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v761 int64
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v809 int32
	_ = v809
	var v810 int64
	_ = v810
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v855 int32
	_ = v855
	var v861 int32
	_ = v861
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v28 = F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m, int32(27587056), int32(27587040))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587072, 0, 8))) = v28
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	if v32 == v34 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v80 = F___pthread_mutex_lock(m, int32(18640064))
	mBase = m.M
	goto L10
L4:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587048, 0, 8))) = v38
	goto L3
L5:
	;
	goto L6
L6:
	;
	v47 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v32, v34, int32(62)-base.I32_clz((v34-v32)>>(uint(int32(3))%32))<<(uint(v47)%32), v47)
	mBase = m.M
	goto L7
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587048, 0, 8))) = v55
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587072, 0, 8)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8)))
	if v58 != v60 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	if v58 != v55+base.I64_extend_i32_u((v63-v54)>>(uint(int32(3))%32)) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587072, 0, 8))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8))) = v55
	goto L3
L10:
	;
	v93 = int32(18640128)
	v97 = v23
	goto L13
L12:
	;
	m.ExcPending = 0
	m.G0 = v97
	F__ZSt9terminatev(m)
	mBase = m.M
	v861 = m.ExcPending
	if v861 != 0 {
		goto L1
	} else {
		goto L172
	}
L13:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if v102 != int32(18640128) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v117 = base.AtomicLoad32_8u(m, v102, int32(1384))
	if v117 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	goto L19
L17:
	;
	goto L18
L18:
	;
	goto L22
L19:
	;
	v106 = v102 + int32(1388)
	v107 = F___pthread_mutex_lock(m, v106)
	mBase = m.M
	goto L15
L22:
	;
	v112 = F___pthread_mutex_unlock(m, int32(18640064))
	mBase = m.M
	goto L23
L23:
	;
	m.G0 = v97 + int32(16)
	return
L25:
	;
	goto L28
L26:
	;
	v846 = v102
	v850 = v97
	goto L27
L27:
	;
	v855 = F___pthread_mutex_unlock(m, v106)
	mBase = m.M
	v93 = v846
	v97 = v850
	goto L13
L28:
	;
	v120 = m.G0
	v122 = v120 - int32(16)
	m.G0 = v122
	v125 = v102 + int32(1344)
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 8)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587072, 0, 8)))
	if base.Ui64(v126) < base.Ui64(v128) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v846 = v102
	v850 = v97
	goto L27
L30:
	;
	goto L12
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587072, 0, 8))) = v126
	goto L33
L32:
	;
	goto L33
L33:
	;
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8)))
	if base.Ui64(v132) < base.Ui64(v134) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8))) = v132
	goto L36
L35:
	;
	goto L36
L36:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
	if v140 == v141 {
		v707 = v139
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	if v707 != v727 {
		goto L148
	} else {
		goto L149
	}
L38:
	;
	v144 = v139
	v152 = v140
	goto L39
L39:
	;
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 8))) = v163
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8)))
	if base.Ui64(v166) <= base.Ui64(v163) {
		v707 = v144
		goto L37
	} else {
		goto L41
	}
L40:
	;
	v707 = v684
	goto L37
L41:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	if v144 == v169 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v704 = v152 + int32(8)
	if v704 != v141 {
		v144 = v684
		v152 = v704
		goto L39
	} else {
		goto L147
	}
L43:
	;
	F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m, int32(27587056), v122+int32(8))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L30
	} else {
		goto L146
	}
L44:
	;
	v172 = v144
	goto L45
L45:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8)))
	if base.Ui64(v191) < base.Ui64(v163) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if base.Ui64(v191) <= base.Ui64(v163) {
		v684 = v172
		goto L42
	} else {
		goto L51
	}
L47:
	;
	v194 = v172 + int32(8)
	if v169 != v194 {
		v172 = v194
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	goto L43
L51:
	;
	v198 = v122 + int32(8)
	v199 = m.G0
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587064, 0, 4)))
	if base.Ui32(v201) < base.Ui32(v203) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v684 = v653 + int32(8)
	goto L42
L53:
	;
	if v201 == v172 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v248 = (v201-v243)>>(uint(int32(3))%32) + int32(1)
	if base.Ui32(v248) < base.Ui32(int32(536870912)) {
		goto L76
	} else {
		goto L77
	}
L56:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4))) = v201 + int32(8)
	v653 = v172
	goto L52
L57:
	;
	goto L58
L58:
	;
	v212 = int32(8)
	v213 = v172 + v212
	v215 = v201 - v212
	if base.Ui32(v215) < base.Ui32(v201) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8))) = v217
	v221 = v201 + int32(8)
	goto L61
L60:
	;
	v221 = v201
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4))) = v221
	if v201 != v213 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v227 = v201 - v213
	if v227 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v233 = v221
	goto L64
L64:
	;
	if base.Ui32(v198) < base.Ui32(v233) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	base.MemoryCopy(m, v201-v227, v172, v227)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	v233 = v231
	goto L64
L68:
	;
	v235 = int32(8)
	goto L70
L69:
	;
	v235 = int32(0)
	goto L70
L70:
	;
	if base.Ui32(v172) <= base.Ui32(v198) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v238 = v235
	goto L73
L72:
	;
	v238 = int32(0)
	goto L73
L73:
	;
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v238)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 8))) = v240
	v653 = v172
	goto L52
L74:
	;
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 8))) = v320
	v323 = v318 + int32(8)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	if v325 == v172 {
		goto L110
	} else {
		goto L111
	}
L75:
	;
	v303 = v281 + int32(8)
	if v264 == int32(0) {
		v318 = v281
		v319 = v303
		goto L74
	} else {
		goto L105
	}
L76:
	;
	v251 = v172 - v243
	v253 = v203 - v243
	v255 = v253 >> (uint(int32(2)) % 32)
	if base.Ui32(v248) < base.Ui32(v255) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L30
	} else {
		goto L104
	}
L79:
	;
	v257 = v255
	goto L81
L80:
	;
	v257 = v248
	goto L81
L81:
	;
	if base.Ui32(int32(2147483640)) <= base.Ui32(v253) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v260 = int32(536870911)
	goto L84
L83:
	;
	v260 = v257
	goto L84
L84:
	;
	if v260 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v261 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, v260)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L30
	} else {
		goto L88
	}
L86:
	;
	v264 = int32(0)
	goto L87
L87:
	;
	v265 = v251 + v264
	v267 = v260 << (uint(int32(3)) % 32)
	v268 = v264 + v267
	if v251 != v267 {
		v318 = v265
		v319 = v268
		goto L74
	} else {
		goto L89
	}
L88:
	;
	v264 = v261
	goto L87
L89:
	;
	if v172 != v243 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v271 = int32(3)
	v276 = base.I32_div_s(v251>>(uint(v271)%32)+int32(1), int32(-2))
	v318 = v265 + v276<<(uint(v271)%32)
	v319 = v268
	goto L74
L91:
	;
	goto L92
L92:
	;
	goto L93
L93:
	;
	v281 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, int32(1))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v283 = int32(m.ExcTag)
	v284 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v199
	if v264 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L75
L97:
	;
	if v264 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	goto L99
L99:
	;
	{
		m.ExcTag = uint32(v283)
		m.ExcVals[0] = uint64(v284)
		m.ExcPending = 1
	}
	goto L30
L100:
	;
	goto L99
L101:
	;
	F_dlfree(m, v264)
	mBase = m.M
	goto L100
L102:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v290 == int32(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v294 = F_malloc_usable_size(m, v264)
	mBase = m.M
	v297 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v294))
	goto L101
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	if v264 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v318 = v281
	v319 = v303
	goto L74
L107:
	;
	F_dlfree(m, v264)
	mBase = m.M
	goto L106
L108:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v309 == int32(0) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v313 = F_malloc_usable_size(m, v264)
	mBase = m.M
	v316 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v313))
	goto L107
L110:
	;
	v467 = v172
	goto L112
L111:
	;
	v329 = v325 - v172 - int32(8)
	if base.Ui32(v329) < base.Ui32(int32(56)) {
		v378 = v172
		v383 = v323
		goto L114
	} else {
		goto L115
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4))) = v172
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v475 = v318 + (v473 - v172)
	if v172 != v473 {
		goto L124
	} else {
		goto L125
	}
L113:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	v467 = v446
	goto L112
L114:
	;
	v398 = v378
	v403 = v383
	goto L121
L115:
	;
	if base.Ui32(v318-v172+int32(7)) < base.Ui32(int32(15)) {
		v378 = v172
		v383 = v323
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v337 = int32(3)
	v340 = int32(base.Ui32(v329)>>(uint(v337)%32)) + int32(1)
	v342 = v340 & int32(1073741822)
	v344 = v342 << (uint(v337) % 32)
	v350 = v342
	v351 = v172
	v353 = v323
	goto L117
L117:
	;
	v367 = int32(0)
	base.Simd_p_fx0(m, v351, v353)
	v371 = int32(16)
	v376 = v350 - int32(2)
	if v376 != 0 {
		v350 = v376
		v351 = v351 + v371
		v353 = v353 + v371
		goto L117
	} else {
		goto L119
	}
L118:
	;
	if v342 == v340 {
		goto L113
	} else {
		goto L120
	}
L119:
	;
	goto L118
L120:
	;
	v378 = v344 + v172
	v383 = v323 + v344
	goto L114
L121:
	;
	v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 8))) = v418
	v420 = int32(8)
	v423 = v398 + v420
	if v423 != v325 {
		v398 = v423
		v403 = v403 + v420
		goto L121
	} else {
		goto L123
	}
L122:
	;
	goto L113
L123:
	;
	goto L122
L124:
	;
	v479 = v172 - v473 - int32(8)
	if base.Ui32(v479) < base.Ui32(int32(56)) {
		goto L129
	} else {
		goto L130
	}
L125:
	;
	v597 = v473
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587064, 0, 4))) = v319
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4))) = v323 + (v467 - v172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4))) = v475
	if v597 != 0 {
		goto L139
	} else {
		goto L140
	}
L127:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v597 = v594
	goto L126
L128:
	;
	v546 = v526
	v551 = v531
	goto L136
L129:
	;
	v526 = v473
	v531 = v475
	goto L128
L130:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v172-v318) {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v485 = int32(3)
	v488 = int32(base.Ui32(v479)>>(uint(v485)%32)) + int32(1)
	v490 = v488 & int32(1073741822)
	v492 = v490 << (uint(v485) % 32)
	v497 = v473
	v499 = v475
	v501 = v490
	goto L132
L132:
	;
	v515 = int32(0)
	base.Simd_p_fx0(m, v497, v499)
	v519 = int32(16)
	v524 = v501 - int32(2)
	if v524 != 0 {
		v497 = v497 + v519
		v499 = v499 + v519
		v501 = v524
		goto L132
	} else {
		goto L134
	}
L133:
	;
	if v490 == v488 {
		goto L127
	} else {
		goto L135
	}
L134:
	;
	goto L133
L135:
	;
	v526 = v492 + v473
	v531 = v475 + v492
	goto L128
L136:
	;
	v566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 8))) = v566
	v568 = int32(8)
	v571 = v546 + v568
	if v571 != v172 {
		v546 = v571
		v551 = v551 + v568
		goto L136
	} else {
		goto L138
	}
L137:
	;
	goto L127
L138:
	;
	goto L137
L139:
	;
	if v597 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L140:
	;
	goto L141
L141:
	;
	v653 = v318
	goto L52
L142:
	;
	goto L141
L143:
	;
	F_dlfree(m, v597)
	mBase = m.M
	goto L142
L144:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v624 == int32(0) {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v628 = F_malloc_usable_size(m, v597)
	mBase = m.M
	v631 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v628))
	goto L143
L146:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	v684 = v682
	goto L42
L147:
	;
	goto L40
L148:
	;
	v733 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8)))
	v735 = v707
	v737 = (v727 - v707) >> (uint(int32(3)) % 32)
	goto L151
L149:
	;
	v769 = v707
	goto L150
L150:
	;
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	if v727 != v769 {
		goto L160
	} else {
		goto L161
	}
L151:
	;
	v755 = int32(base.Ui32(v737) >> (uint(int32(1)) % 32))
	v758 = v735 + v755<<(uint(int32(3))%32)
	v761 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 8)))
	v762 = base.B2i32(base.Ui64(v761) < base.Ui64(v733))
	if base.Ui64(v761) < base.Ui64(v733) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v769 = v763
	goto L150
L153:
	;
	v763 = v758 + int32(8)
	goto L155
L154:
	;
	v763 = v735
	goto L155
L155:
	;
	if base.Ui64(v761) < base.Ui64(v733) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v767 = v737 + (v755 ^ int32(-1))
	goto L158
L157:
	;
	v767 = v755
	goto L158
L158:
	;
	if v767 != 0 {
		v735 = v763
		v737 = v767
		goto L151
	} else {
		goto L159
	}
L159:
	;
	goto L152
L160:
	;
	v792 = v769 + (v727 - v769)
	v793 = v727 - v792
	if v727 != v792 {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v802 = v727
	v803 = v789
	goto L162
L162:
	;
	if v802 == v803 {
		goto L169
	} else {
		goto L170
	}
L163:
	;
	if v793 != 0 {
		goto L166
	} else {
		goto L167
	}
L164:
	;
	v798 = v789
	goto L165
L165:
	;
	v800 = v769 + v793
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4))) = v800
	v802 = v800
	v803 = v798
	goto L162
L166:
	;
	base.MemoryCopy(m, v769, v792, v793)
	goto L168
L167:
	;
	goto L168
L168:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v798 = v797
	goto L165
L169:
	;
	v809 = int32(27587040)
	goto L171
L170:
	;
	v809 = v803
	goto L171
L171:
	;
	v810 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587048, 0, 8))) = v810
	m.G0 = v122 + int32(16)
	goto L29
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
