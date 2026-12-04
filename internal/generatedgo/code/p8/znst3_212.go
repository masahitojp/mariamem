package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212__next_primeEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	if base.Ui32(l0) <= base.Ui32(int32(211)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v514
L2:
	;
	v13 = int32(16001696)
	v17 = int32(48)
	goto L5
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(l0) < base.Ui32(int32(-4)) {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v20 = int32(base.Ui32(v17) >> (uint(int32(1)) % 32))
	v23 = v13 + v20<<(uint(int32(2))%32)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v27 = base.B2i32(base.Ui32(v26) < base.Ui32(l0))
	if base.Ui32(v26) < base.Ui32(l0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v514 = v33
	goto L1
L7:
	;
	v28 = v23 + int32(4)
	goto L9
L8:
	;
	v28 = v13
	goto L9
L9:
	;
	if base.Ui32(v26) < base.Ui32(l0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v32 = v17 + (v20 ^ int32(-1))
	goto L12
L11:
	;
	v32 = v20
	goto L12
L12:
	;
	if v32 != 0 {
		v13 = v28
		v17 = v32
		goto L5
	} else {
		goto L13
	}
L13:
	;
	goto L6
L14:
	;
	v36 = int32(210)
	v37 = base.I32_div_u_s(l0, v36)
	v39 = v37 * v36
	v44 = int32(16001888)
	v48 = int32(48)
	goto L17
L15:
	;
	goto L16
L16:
	;
	F__ZNSt3__222__throw_overflow_errorB8ne200100EPKc(m)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L137
	} else {
		goto L138
	}
L17:
	;
	v51 = int32(base.Ui32(v48) >> (uint(int32(1)) % 32))
	v54 = v44 + v51<<(uint(int32(2))%32)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v58 = base.B2i32(base.Ui32(v57) < base.Ui32(l0-v39))
	if base.Ui32(v57) < base.Ui32(l0-v39) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v68 = (v59 - int32(16001888)) >> (uint(int32(2)) % 32)
	v72 = v39
	v74 = v37
	goto L26
L19:
	;
	v59 = v54 + int32(4)
	goto L21
L20:
	;
	v59 = v44
	goto L21
L21:
	;
	if base.Ui32(v57) < base.Ui32(l0-v39) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v63 = v48 + (v51 ^ int32(-1))
	goto L24
L23:
	;
	v63 = v51
	goto L24
L24:
	;
	if v63 != 0 {
		v44 = v59
		v48 = v63
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L18
L26:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68<<(uint(int32(2))%32))), 16001888, 4)))
	v78 = v77 + v72
	v85 = int32(-168)
	goto L29
L28:
	;
	v502 = v68 + int32(1)
	v504 = base.B2i32(v502 == int32(48))
	if v502 == int32(48) {
		goto L134
	} else {
		goto L135
	}
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(16001884))), 0, 4)))
	v90 = base.I32_div_u_s(v78, v89)
	if base.Ui32(v90) < base.Ui32(v89) {
		v514 = v78
		goto L1
	} else {
		goto L31
	}
L30:
	;
	v109 = int32(419)
	goto L36
L31:
	;
	if v78 == v89*v90 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(16001888))), 0, 4)))
	v97 = base.I32_div_u_s(v78, v96)
	if base.Ui32(v97) < base.Ui32(v96) {
		v514 = v78
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v78 == v96*v97 {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	v102 = v85 + int32(8)
	if v102 != 0 {
		v85 = v102
		goto L29
	} else {
		goto L35
	}
L35:
	;
	goto L30
L36:
	;
	v112 = v109 - int32(208)
	v113 = base.I32_div_u_s(v78, v112)
	if base.Ui32(v113) < base.Ui32(v112) {
		v514 = v78
		goto L1
	} else {
		goto L38
	}
L37:
	;
	goto L28
L38:
	;
	if v78 == v112*v113 {
		goto L28
	} else {
		goto L39
	}
L39:
	;
	v118 = v109 - int32(198)
	v119 = base.I32_div_u_s(v78, v118)
	if base.Ui32(v119) < base.Ui32(v112+int32(10)) {
		v514 = v78
		goto L1
	} else {
		goto L40
	}
L40:
	;
	if v78 == v118*v119 {
		goto L28
	} else {
		goto L41
	}
L41:
	;
	v126 = v109 - int32(196)
	v127 = base.I32_div_u_s(v78, v126)
	if base.Ui32(v127) < base.Ui32(v112+int32(12)) {
		v514 = v78
		goto L1
	} else {
		goto L42
	}
L42:
	;
	if v78 == v126*v127 {
		goto L28
	} else {
		goto L43
	}
L43:
	;
	v134 = v109 - int32(192)
	v135 = base.I32_div_u_s(v78, v134)
	if base.Ui32(v135) < base.Ui32(v112+int32(16)) {
		v514 = v78
		goto L1
	} else {
		goto L44
	}
L44:
	;
	if v78 == v134*v135 {
		goto L28
	} else {
		goto L45
	}
L45:
	;
	v142 = v109 - int32(190)
	v143 = base.I32_div_u_s(v78, v142)
	if base.Ui32(v143) < base.Ui32(v112+int32(18)) {
		v514 = v78
		goto L1
	} else {
		goto L46
	}
L46:
	;
	if v78 == v142*v143 {
		goto L28
	} else {
		goto L47
	}
L47:
	;
	v150 = v109 - int32(186)
	v151 = base.I32_div_u_s(v78, v150)
	if base.Ui32(v151) < base.Ui32(v112+int32(22)) {
		v514 = v78
		goto L1
	} else {
		goto L48
	}
L48:
	;
	if v78 == v150*v151 {
		goto L28
	} else {
		goto L49
	}
L49:
	;
	v158 = v109 - int32(180)
	v159 = base.I32_div_u_s(v78, v158)
	if base.Ui32(v159) < base.Ui32(v112+int32(28)) {
		v514 = v78
		goto L1
	} else {
		goto L50
	}
L50:
	;
	if v78 == v158*v159 {
		goto L28
	} else {
		goto L51
	}
L51:
	;
	v166 = v109 - int32(178)
	v167 = base.I32_div_u_s(v78, v166)
	if base.Ui32(v167) < base.Ui32(v112+int32(30)) {
		v514 = v78
		goto L1
	} else {
		goto L52
	}
L52:
	;
	if v78 == v166*v167 {
		goto L28
	} else {
		goto L53
	}
L53:
	;
	v174 = v109 - int32(172)
	v175 = base.I32_div_u_s(v78, v174)
	if base.Ui32(v175) < base.Ui32(v112+int32(36)) {
		v514 = v78
		goto L1
	} else {
		goto L54
	}
L54:
	;
	if v78 == v174*v175 {
		goto L28
	} else {
		goto L55
	}
L55:
	;
	v182 = v109 - int32(168)
	v183 = base.I32_div_u_s(v78, v182)
	if base.Ui32(v183) < base.Ui32(v112+int32(40)) {
		v514 = v78
		goto L1
	} else {
		goto L56
	}
L56:
	;
	if v78 == v182*v183 {
		goto L28
	} else {
		goto L57
	}
L57:
	;
	v190 = v109 - int32(166)
	v191 = base.I32_div_u_s(v78, v190)
	if base.Ui32(v191) < base.Ui32(v112+int32(42)) {
		v514 = v78
		goto L1
	} else {
		goto L58
	}
L58:
	;
	if v78 == v190*v191 {
		goto L28
	} else {
		goto L59
	}
L59:
	;
	v198 = v109 - int32(162)
	v199 = base.I32_div_u_s(v78, v198)
	if base.Ui32(v199) < base.Ui32(v112+int32(46)) {
		v514 = v78
		goto L1
	} else {
		goto L60
	}
L60:
	;
	if v78 == v198*v199 {
		goto L28
	} else {
		goto L61
	}
L61:
	;
	v206 = v109 - int32(156)
	v207 = base.I32_div_u_s(v78, v206)
	if base.Ui32(v207) < base.Ui32(v112+int32(52)) {
		v514 = v78
		goto L1
	} else {
		goto L62
	}
L62:
	;
	if v78 == v206*v207 {
		goto L28
	} else {
		goto L63
	}
L63:
	;
	v214 = v109 - int32(150)
	v215 = base.I32_div_u_s(v78, v214)
	if base.Ui32(v215) < base.Ui32(v112+int32(58)) {
		v514 = v78
		goto L1
	} else {
		goto L64
	}
L64:
	;
	if v78 == v214*v215 {
		goto L28
	} else {
		goto L65
	}
L65:
	;
	v222 = v109 - int32(148)
	v223 = base.I32_div_u_s(v78, v222)
	if base.Ui32(v223) < base.Ui32(v112+int32(60)) {
		v514 = v78
		goto L1
	} else {
		goto L66
	}
L66:
	;
	if v78 == v222*v223 {
		goto L28
	} else {
		goto L67
	}
L67:
	;
	v230 = v109 - int32(142)
	v231 = base.I32_div_u_s(v78, v230)
	if base.Ui32(v231) < base.Ui32(v112+int32(66)) {
		v514 = v78
		goto L1
	} else {
		goto L68
	}
L68:
	;
	if v78 == v230*v231 {
		goto L28
	} else {
		goto L69
	}
L69:
	;
	v238 = v109 - int32(138)
	v239 = base.I32_div_u_s(v78, v238)
	if base.Ui32(v239) < base.Ui32(v112+int32(70)) {
		v514 = v78
		goto L1
	} else {
		goto L70
	}
L70:
	;
	if v78 == v238*v239 {
		goto L28
	} else {
		goto L71
	}
L71:
	;
	v246 = v109 - int32(136)
	v247 = base.I32_div_u_s(v78, v246)
	if base.Ui32(v247) < base.Ui32(v112+int32(72)) {
		v514 = v78
		goto L1
	} else {
		goto L72
	}
L72:
	;
	if v78 == v246*v247 {
		goto L28
	} else {
		goto L73
	}
L73:
	;
	v254 = v109 - int32(130)
	v255 = base.I32_div_u_s(v78, v254)
	if base.Ui32(v255) < base.Ui32(v112+int32(78)) {
		v514 = v78
		goto L1
	} else {
		goto L74
	}
L74:
	;
	if v78 == v254*v255 {
		goto L28
	} else {
		goto L75
	}
L75:
	;
	v262 = v109 - int32(126)
	v263 = base.I32_div_u_s(v78, v262)
	if base.Ui32(v263) < base.Ui32(v112+int32(82)) {
		v514 = v78
		goto L1
	} else {
		goto L76
	}
L76:
	;
	if v78 == v262*v263 {
		goto L28
	} else {
		goto L77
	}
L77:
	;
	v270 = v109 - int32(120)
	v271 = base.I32_div_u_s(v78, v270)
	if base.Ui32(v271) < base.Ui32(v112+int32(88)) {
		v514 = v78
		goto L1
	} else {
		goto L78
	}
L78:
	;
	if v78 == v270*v271 {
		goto L28
	} else {
		goto L79
	}
L79:
	;
	v278 = v109 - int32(112)
	v279 = base.I32_div_u_s(v78, v278)
	if base.Ui32(v279) < base.Ui32(v112+int32(96)) {
		v514 = v78
		goto L1
	} else {
		goto L80
	}
L80:
	;
	if v78 == v278*v279 {
		goto L28
	} else {
		goto L81
	}
L81:
	;
	v286 = v109 - int32(108)
	v287 = base.I32_div_u_s(v78, v286)
	if base.Ui32(v287) < base.Ui32(v112+int32(100)) {
		v514 = v78
		goto L1
	} else {
		goto L82
	}
L82:
	;
	if v78 == v286*v287 {
		goto L28
	} else {
		goto L83
	}
L83:
	;
	v294 = v109 - int32(106)
	v295 = base.I32_div_u_s(v78, v294)
	if base.Ui32(v295) < base.Ui32(v112+int32(102)) {
		v514 = v78
		goto L1
	} else {
		goto L84
	}
L84:
	;
	if v78 == v294*v295 {
		goto L28
	} else {
		goto L85
	}
L85:
	;
	v302 = v109 - int32(102)
	v303 = base.I32_div_u_s(v78, v302)
	if base.Ui32(v303) < base.Ui32(v112+int32(106)) {
		v514 = v78
		goto L1
	} else {
		goto L86
	}
L86:
	;
	if v78 == v302*v303 {
		goto L28
	} else {
		goto L87
	}
L87:
	;
	v310 = v109 - int32(100)
	v311 = base.I32_div_u_s(v78, v310)
	if base.Ui32(v311) < base.Ui32(v112+int32(108)) {
		v514 = v78
		goto L1
	} else {
		goto L88
	}
L88:
	;
	if v78 == v310*v311 {
		goto L28
	} else {
		goto L89
	}
L89:
	;
	v318 = v109 - int32(96)
	v319 = base.I32_div_u_s(v78, v318)
	if base.Ui32(v319) < base.Ui32(v112+int32(112)) {
		v514 = v78
		goto L1
	} else {
		goto L90
	}
L90:
	;
	if v78 == v318*v319 {
		goto L28
	} else {
		goto L91
	}
L91:
	;
	v326 = v109 - int32(88)
	v327 = base.I32_div_u_s(v78, v326)
	if base.Ui32(v327) < base.Ui32(v112+int32(120)) {
		v514 = v78
		goto L1
	} else {
		goto L92
	}
L92:
	;
	if v78 == v326*v327 {
		goto L28
	} else {
		goto L93
	}
L93:
	;
	v334 = v109 - int32(82)
	v335 = base.I32_div_u_s(v78, v334)
	if base.Ui32(v335) < base.Ui32(v112+int32(126)) {
		v514 = v78
		goto L1
	} else {
		goto L94
	}
L94:
	;
	if v78 == v334*v335 {
		goto L28
	} else {
		goto L95
	}
L95:
	;
	v342 = v109 - int32(78)
	v343 = base.I32_div_u_s(v78, v342)
	if base.Ui32(v343) < base.Ui32(v112+int32(130)) {
		v514 = v78
		goto L1
	} else {
		goto L96
	}
L96:
	;
	if v78 == v342*v343 {
		goto L28
	} else {
		goto L97
	}
L97:
	;
	v350 = v109 - int32(72)
	v351 = base.I32_div_u_s(v78, v350)
	if base.Ui32(v351) < base.Ui32(v112+int32(136)) {
		v514 = v78
		goto L1
	} else {
		goto L98
	}
L98:
	;
	if v78 == v350*v351 {
		goto L28
	} else {
		goto L99
	}
L99:
	;
	v358 = v109 - int32(70)
	v359 = base.I32_div_u_s(v78, v358)
	if base.Ui32(v359) < base.Ui32(v112+int32(138)) {
		v514 = v78
		goto L1
	} else {
		goto L100
	}
L100:
	;
	if v78 == v358*v359 {
		goto L28
	} else {
		goto L101
	}
L101:
	;
	v366 = v109 - int32(66)
	v367 = base.I32_div_u_s(v78, v366)
	if base.Ui32(v367) < base.Ui32(v112+int32(142)) {
		v514 = v78
		goto L1
	} else {
		goto L102
	}
L102:
	;
	if v78 == v366*v367 {
		goto L28
	} else {
		goto L103
	}
L103:
	;
	v374 = v109 - int32(60)
	v375 = base.I32_div_u_s(v78, v374)
	if base.Ui32(v375) < base.Ui32(v112+int32(148)) {
		v514 = v78
		goto L1
	} else {
		goto L104
	}
L104:
	;
	if v78 == v374*v375 {
		goto L28
	} else {
		goto L105
	}
L105:
	;
	v382 = v109 - int32(58)
	v383 = base.I32_div_u_s(v78, v382)
	if base.Ui32(v383) < base.Ui32(v112+int32(150)) {
		v514 = v78
		goto L1
	} else {
		goto L106
	}
L106:
	;
	if v78 == v382*v383 {
		goto L28
	} else {
		goto L107
	}
L107:
	;
	v390 = v109 - int32(52)
	v391 = base.I32_div_u_s(v78, v390)
	if base.Ui32(v391) < base.Ui32(v112+int32(156)) {
		v514 = v78
		goto L1
	} else {
		goto L108
	}
L108:
	;
	if v78 == v390*v391 {
		goto L28
	} else {
		goto L109
	}
L109:
	;
	v398 = v109 - int32(46)
	v399 = base.I32_div_u_s(v78, v398)
	if base.Ui32(v399) < base.Ui32(v112+int32(162)) {
		v514 = v78
		goto L1
	} else {
		goto L110
	}
L110:
	;
	if v78 == v398*v399 {
		goto L28
	} else {
		goto L111
	}
L111:
	;
	v406 = v109 - int32(42)
	v407 = base.I32_div_u_s(v78, v406)
	if base.Ui32(v407) < base.Ui32(v112+int32(166)) {
		v514 = v78
		goto L1
	} else {
		goto L112
	}
L112:
	;
	if v78 == v406*v407 {
		goto L28
	} else {
		goto L113
	}
L113:
	;
	v414 = v109 - int32(40)
	v415 = base.I32_div_u_s(v78, v414)
	if base.Ui32(v415) < base.Ui32(v112+int32(168)) {
		v514 = v78
		goto L1
	} else {
		goto L114
	}
L114:
	;
	if v78 == v414*v415 {
		goto L28
	} else {
		goto L115
	}
L115:
	;
	v422 = v109 - int32(36)
	v423 = base.I32_div_u_s(v78, v422)
	if base.Ui32(v423) < base.Ui32(v112+int32(172)) {
		v514 = v78
		goto L1
	} else {
		goto L116
	}
L116:
	;
	if v78 == v422*v423 {
		goto L28
	} else {
		goto L117
	}
L117:
	;
	v430 = v109 - int32(30)
	v431 = base.I32_div_u_s(v78, v430)
	if base.Ui32(v431) < base.Ui32(v112+int32(178)) {
		v514 = v78
		goto L1
	} else {
		goto L118
	}
L118:
	;
	if v78 == v430*v431 {
		goto L28
	} else {
		goto L119
	}
L119:
	;
	v438 = v109 - int32(28)
	v439 = base.I32_div_u_s(v78, v438)
	if base.Ui32(v439) < base.Ui32(v112+int32(180)) {
		v514 = v78
		goto L1
	} else {
		goto L120
	}
L120:
	;
	if v78 == v438*v439 {
		goto L28
	} else {
		goto L121
	}
L121:
	;
	v446 = v109 - int32(22)
	v447 = base.I32_div_u_s(v78, v446)
	if base.Ui32(v447) < base.Ui32(v112+int32(186)) {
		v514 = v78
		goto L1
	} else {
		goto L122
	}
L122:
	;
	if v78 == v446*v447 {
		goto L28
	} else {
		goto L123
	}
L123:
	;
	v454 = v109 - int32(18)
	v455 = base.I32_div_u_s(v78, v454)
	if base.Ui32(v455) < base.Ui32(v112+int32(190)) {
		v514 = v78
		goto L1
	} else {
		goto L124
	}
L124:
	;
	if v78 == v454*v455 {
		goto L28
	} else {
		goto L125
	}
L125:
	;
	v462 = v109 - int32(16)
	v463 = base.I32_div_u_s(v78, v462)
	if base.Ui32(v463) < base.Ui32(v112+int32(192)) {
		v514 = v78
		goto L1
	} else {
		goto L126
	}
L126:
	;
	if v78 == v462*v463 {
		goto L28
	} else {
		goto L127
	}
L127:
	;
	v470 = v109 - int32(12)
	v471 = base.I32_div_u_s(v78, v470)
	if base.Ui32(v471) < base.Ui32(v112+int32(196)) {
		v514 = v78
		goto L1
	} else {
		goto L128
	}
L128:
	;
	if v78 == v470*v471 {
		goto L28
	} else {
		goto L129
	}
L129:
	;
	v478 = v109 - int32(10)
	v479 = base.I32_div_u_s(v78, v478)
	if base.Ui32(v479) < base.Ui32(v112+int32(198)) {
		v514 = v78
		goto L1
	} else {
		goto L130
	}
L130:
	;
	if v78 == v478*v479 {
		goto L28
	} else {
		goto L131
	}
L131:
	;
	v485 = base.I32_div_u_s(v78, v109)
	if base.Ui32(v485) < base.Ui32(v112+int32(208)) {
		v514 = v78
		goto L1
	} else {
		goto L132
	}
L132:
	;
	if v78 != v485*v109 {
		v109 = v109 + int32(210)
		goto L36
	} else {
		goto L133
	}
L133:
	;
	goto L37
L134:
	;
	v505 = int32(0)
	goto L136
L135:
	;
	v505 = v502
	goto L136
L136:
	;
	v506 = v504 + v74
	v68 = v505
	v72 = v506 * int32(210)
	v74 = v506
	goto L26
L137:
	;
	return int32(0)
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
