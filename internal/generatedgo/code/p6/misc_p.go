package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ParseCRL_ReasonCode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v535 int32
	_ = v535
	if base.Ui32(l2) <= base.Ui32(l1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if l0 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = l1
	goto L4
L4:
	;
	if base.Ui32(l2) <= base.Ui32(v17) {
		goto L1
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	v29 = l0 + v17
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v30 != int32(48) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v34 = v17 + int32(2)
	if base.Ui32(l2) < base.Ui32(v34) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	v37 = base.I32_extend8_s(v36)
	if int32(0) <= v37 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v179 = v172 + v173
	if base.Ui32(l2) < base.Ui32(v179) {
		goto L1
	} else {
		goto L37
	}
L10:
	;
	v172 = v36
	v173 = v34
	goto L9
L11:
	;
	goto L12
L12:
	;
	v41 = v36 & int32(127)
	if v37 != int32(-128) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	if v157 < int32(0) {
		goto L1
	} else {
		goto L35
	}
L14:
	;
	v65 = int32(3)
	v66 = v36 & v65
	if base.Ui32(v65) <= base.Ui32(v41-int32(1)) {
		goto L25
	} else {
		goto L26
	}
L15:
	;
	v61 = v17 + int32(3)
	if base.Ui32(l2) < base.Ui32(v61) {
		goto L1
	} else {
		goto L23
	}
L16:
	;
	if v41 == int32(1) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	v55 = int32(0)
	goto L18
L18:
	;
	v56 = v34 + v41
	if base.Ui32(l2) < base.Ui32(v56) {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	if base.Ui32(int32(4)) < base.Ui32(v41) {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v55 = int32(1) << (uint(v41<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L18
L21:
	;
	if v41 != 0 {
		v63 = v55
		v64 = v56
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v157 = int32(0)
	v158 = v34
	v160 = v55
	goto L13
L23:
	;
	v63 = int32(128)
	v64 = v61
	goto L14
L24:
	;
	v157 = v145
	v158 = v64
	v160 = v63
	goto L13
L25:
	;
	v73 = v36 & int32(124)
	v76 = v17 + v73 + int32(2)
	v81 = v73
	goto L28
L26:
	;
	v112 = int32(0)
	v113 = v34
	goto L27
L27:
	;
	v124 = l0 + v113
	v125 = v112
	v130 = v66
	goto L32
L28:
	;
	v90 = v81 - int32(4)
	if v90 != 0 {
		v81 = v90
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v76-int32(4))), 0, 4)))
	v100 = int32(8)
	v104 = int32(base.Ui32((v94^base.I32_rotr(v94, int32(16)))&int32(-16711936))>>(uint(v100)%32)) ^ base.I32_rotr(v94, v100)
	if v66 == int32(0) {
		v145 = v104
		goto L24
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v112 = v104
	v113 = v76
	goto L27
L32:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v135 = v132 | v125<<(uint(int32(8))%32)
	v136 = int32(1)
	v139 = v130 - v136
	if v139 != 0 {
		v124 = v124 + v136
		v125 = v135
		v130 = v139
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v145 = v135
	goto L24
L34:
	;
	goto L33
L35:
	;
	if base.Ui32(v157) < base.Ui32(v160) {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v172 = v157
	v173 = v158
	goto L9
L37:
	;
	if base.Ui32(v172) < base.Ui32(int32(5)) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if base.Ui32(v179) < base.Ui32(l2) {
		v17 = v179
		goto L4
	} else {
		goto L113
	}
L39:
	;
	v183 = l0 + v173
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	if v184 != int32(6) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+int32(1))), 0, 1))))
	if v189 != int32(3) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 2, 2))))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+int32(4))), 0, 1))))
	if v192^int32(7509)|(v197^int32(21)) != 0 {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	v202 = v173 + int32(5)
	if base.Ui32(v179) < base.Ui32(v173+int32(6)) {
		v218 = v202
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v221 = v218 + int32(1)
	if base.Ui32(v179) < base.Ui32(v221) {
		goto L38
	} else {
		goto L48
	}
L44:
	;
	v206 = l0 + v202
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	if v207 != int32(1) {
		v218 = v202
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v211 = v173 + int32(8)
	if base.Ui32(v179) < base.Ui32(v211) {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v213 = int32(1)
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v213)), 0, 1))))
	if v215 != v213 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v218 = v211
	goto L43
L48:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v218)), 0, 1))))
	if v224 != int32(4) {
		goto L38
	} else {
		goto L49
	}
L49:
	;
	v228 = v218 + int32(2)
	if base.Ui32(v179) < base.Ui32(v228) {
		goto L38
	} else {
		goto L50
	}
L50:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v221)), 0, 1))))
	v232 = base.I32_extend8_s(v231)
	if int32(0) <= v232 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if base.Ui32(v179) < base.Ui32(v367+v368) {
		goto L38
	} else {
		goto L79
	}
L52:
	;
	v367 = v231
	v368 = v228
	goto L51
L53:
	;
	goto L54
L54:
	;
	v236 = v231 & int32(127)
	if v232 != int32(-128) {
		goto L58
	} else {
		goto L59
	}
L55:
	;
	if v352 < int32(0) {
		goto L38
	} else {
		goto L77
	}
L56:
	;
	v260 = int32(3)
	v261 = v231 & v260
	if base.Ui32(v260) <= base.Ui32(v236-int32(1)) {
		goto L67
	} else {
		goto L68
	}
L57:
	;
	v256 = v218 + int32(3)
	if base.Ui32(v179) < base.Ui32(v256) {
		goto L38
	} else {
		goto L65
	}
L58:
	;
	if v236 == int32(1) {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	v250 = int32(0)
	goto L60
L60:
	;
	v251 = v228 + v236
	if base.Ui32(v179) < base.Ui32(v251) {
		goto L38
	} else {
		goto L63
	}
L61:
	;
	if base.Ui32(int32(4)) < base.Ui32(v236) {
		goto L38
	} else {
		goto L62
	}
L62:
	;
	v250 = int32(1) << (uint(v236<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L60
L63:
	;
	if v236 != 0 {
		v258 = v250
		v259 = v251
		goto L56
	} else {
		goto L64
	}
L64:
	;
	v352 = int32(0)
	v353 = v228
	v356 = v250
	goto L55
L65:
	;
	v258 = int32(128)
	v259 = v256
	goto L56
L66:
	;
	v352 = v340
	v353 = v259
	v356 = v258
	goto L55
L67:
	;
	v268 = v231 & int32(124)
	v271 = v218 + v268 + int32(2)
	v277 = v268
	goto L70
L68:
	;
	v307 = int32(0)
	v308 = v228
	goto L69
L69:
	;
	v319 = l0 + v308
	v320 = v307
	v325 = v261
	goto L74
L70:
	;
	v285 = v277 - int32(4)
	if v285 != 0 {
		v277 = v285
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v271-int32(4))), 0, 4)))
	v295 = int32(8)
	v299 = int32(base.Ui32((v289^base.I32_rotr(v289, int32(16)))&int32(-16711936))>>(uint(v295)%32)) ^ base.I32_rotr(v289, v295)
	if v261 == int32(0) {
		v340 = v299
		goto L66
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v307 = v299
	v308 = v271
	goto L69
L74:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	v330 = v327 | v320<<(uint(int32(8))%32)
	v331 = int32(1)
	v334 = v325 - v331
	if v334 != 0 {
		v319 = v319 + v331
		v320 = v330
		v325 = v334
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v340 = v330
	goto L66
L76:
	;
	goto L75
L77:
	;
	if base.Ui32(v352) < base.Ui32(v356) {
		goto L38
	} else {
		goto L78
	}
L78:
	;
	v367 = v352
	v368 = v353
	goto L51
L79:
	;
	v377 = v368 + int32(1)
	if base.Ui32(v179) < base.Ui32(v377) {
		goto L38
	} else {
		goto L80
	}
L80:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v368)), 0, 1))))
	if v380 != int32(10) {
		goto L38
	} else {
		goto L81
	}
L81:
	;
	v384 = v368 + int32(2)
	if base.Ui32(v179) < base.Ui32(v384) {
		goto L38
	} else {
		goto L82
	}
L82:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v377)), 0, 1))))
	v388 = base.I32_extend8_s(v387)
	if int32(0) <= v388 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v523 != int32(1) {
		goto L38
	} else {
		goto L111
	}
L84:
	;
	v523 = v387
	v525 = v384
	goto L83
L85:
	;
	goto L86
L86:
	;
	v392 = v387 & int32(127)
	if v388 != int32(-128) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	if v508 < int32(0) {
		goto L38
	} else {
		goto L109
	}
L88:
	;
	v416 = int32(3)
	v417 = v387 & v416
	if base.Ui32(v416) <= base.Ui32(v392-int32(1)) {
		goto L99
	} else {
		goto L100
	}
L89:
	;
	v412 = v368 + int32(3)
	if base.Ui32(v179) < base.Ui32(v412) {
		goto L38
	} else {
		goto L97
	}
L90:
	;
	if v392 == int32(1) {
		goto L89
	} else {
		goto L93
	}
L91:
	;
	v406 = int32(0)
	goto L92
L92:
	;
	v407 = v384 + v392
	if base.Ui32(v179) < base.Ui32(v407) {
		goto L38
	} else {
		goto L95
	}
L93:
	;
	if base.Ui32(int32(4)) < base.Ui32(v392) {
		goto L38
	} else {
		goto L94
	}
L94:
	;
	v406 = int32(1) << (uint(v392<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L92
L95:
	;
	if v392 != 0 {
		v414 = v406
		v415 = v407
		goto L88
	} else {
		goto L96
	}
L96:
	;
	v508 = int32(0)
	v510 = v384
	v512 = v406
	goto L87
L97:
	;
	v414 = int32(128)
	v415 = v412
	goto L88
L98:
	;
	v508 = v496
	v510 = v415
	v512 = v414
	goto L87
L99:
	;
	v424 = v387 & int32(124)
	v427 = v368 + v424 + int32(2)
	v432 = v424
	goto L102
L100:
	;
	v463 = int32(0)
	v465 = v384
	goto L101
L101:
	;
	v475 = l0 + v465
	v476 = v463
	v481 = v417
	goto L106
L102:
	;
	v441 = v432 - int32(4)
	if v441 != 0 {
		v432 = v441
		goto L102
	} else {
		goto L104
	}
L103:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v427-int32(4))), 0, 4)))
	v451 = int32(8)
	v455 = int32(base.Ui32((v445^base.I32_rotr(v445, int32(16)))&int32(-16711936))>>(uint(v451)%32)) ^ base.I32_rotr(v445, v451)
	if v417 == int32(0) {
		v496 = v455
		goto L98
	} else {
		goto L105
	}
L104:
	;
	goto L103
L105:
	;
	v463 = v455
	v465 = v427
	goto L101
L106:
	;
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))))
	v486 = v483 | v476<<(uint(int32(8))%32)
	v487 = int32(1)
	v490 = v481 - v487
	if v490 != 0 {
		v475 = v475 + v487
		v476 = v486
		v481 = v490
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v496 = v486
	goto L98
L108:
	;
	goto L107
L109:
	;
	if base.Ui32(v508) < base.Ui32(v512) {
		goto L38
	} else {
		goto L110
	}
L110:
	;
	v523 = v508
	v525 = v510
	goto L83
L111:
	;
	if base.Ui32(v179) < base.Ui32(v523+v525) {
		goto L38
	} else {
		goto L112
	}
L112:
	;
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v525)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v535
	goto L38
L113:
	;
	goto L5
}
func F_ProcessPeerCertParse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v33 int32
	_ = v33
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v162 int64
	_ = v162
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	v10 = int32(-173)
	if l0 == int32(0) {
		v218 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v218
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v13 == int32(0) {
		v218 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v18 < v17 {
		v218 = int32(-132)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 42, 1))))
	if v20&int32(4) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = v25 + v17<<(uint(int32(3))%32)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v32, v32__h = 0x0, 0x0
	if v13 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v76 = v13
	goto L7
L7:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v77 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 42, 1))))
	v69 = v67 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 42, 1))) = uint8(v69)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1276, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v76 = v74
	goto L7
L9:
	;
	v33 = int32(0)
	base.MemoryFill(m, v13, v33, int32(1420))
	v36, v36__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(1272), v36, v36__h)
	v39 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1148, 1))) = uint8(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1136, 1))) = uint8(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1124, 1))) = uint8(v39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1112, 1))) = uint8(v39)
	v47 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1100, 1))) = uint8(v47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1088, 1))) = uint8(v39)
	v51 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1006, 2))) = uint16(v51)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 856, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 852, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 844, 4))) = v29
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 1))) = uint8(v39)
	base.Simd_p_v128_store(m, v13, int32(1256), v32, v32__h)
	base.Simd_p_v128_store(m, v13, int32(1288), v32, v32__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1304, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1252, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1276, 4))) = int32(-2)
	goto L11
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v89 = int32(0)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v92 = F_ParseCertRelative(m, v76, l2, l3, v90, v89)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v88 = v77 + int32(4)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 328, 4)))
	if v81 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v88 = v81 + int32(4)
	goto L12
L17:
	;
	goto L18
L18:
	;
	v88 = v80 + int32(104)
	goto L12
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v212
	v218 = v92
	goto L1
L20:
	;
	return int32(0)
L21:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v92+int32(151)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v92 != 0 {
		v211 = v89
		v212 = int32(0)
		goto L19
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1316, 1))))
	if v104&int32(4) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L24
L26:
	;
	v107 = int32(940)
	goto L28
L27:
	;
	v107 = int32(64)
	goto L28
L28:
	;
	v108 = v101 + v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v109 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v122 = int32(0)
	if v121 == v122 {
		v201 = v122
		goto L37
	} else {
		goto L38
	}
L30:
	;
	v120 = v109 + int32(4)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 328, 4)))
	if v113 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v120 = v113 + int32(4)
	goto L29
L34:
	;
	goto L35
L35:
	;
	v120 = v112 + int32(104)
	goto L29
L36:
	;
	v211 = v108
	v212 = v201
	goto L19
L37:
	;
	goto L36
L38:
	;
	if v108 == int32(0) {
		v201 = v122
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 3, 1))))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 2, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 1))))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v139 = v121 + int32(92)
	v140 = F_wc_LockMutex(m, v139)
	mBase = m.M
	if v140 != 0 {
		v201 = v122
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v151 = base.I32_rem_u_s(v136<<(uint(int32(16))%32)|v137<<(uint(int32(24))%32)|v135<<(uint(int32(8))%32)|v134, int32(11))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v151<<(uint(int32(2))%32))), 0, 4)))
	if v155 == int32(0) {
		v190 = v122
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v198 = F_wc_UnLockMutex(m, v139)
	mBase = m.M
	v201 = v190
	goto L37
L42:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(16))), 0, 4)))
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 8)))
	v163 = v155
	goto L43
L43:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(92))), 0, 4)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 76, 8)))
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 84, 8)))
	if base.I64_extend_i32_u(v160^v175)|(v161^v178)|(v162^v181) != int64(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v190 = int32(1)
	goto L41
L45:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 120, 4)))
	if v186 != 0 {
		v163 = v186
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	goto L44
L48:
	;
	v190 = v122
	goto L41
}
func F_ProcessReplyEx(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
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
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int64
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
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
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v531 int32
	_ = v531
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643, v643__h uint64
	_, _ = v643, v643__h
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v697, v697__h uint64
	_, _ = v697, v697__h
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v717, v717__h uint64
	_, _ = v717, v717__h
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v726, v726__h uint64
	_, _ = v726, v726__h
	var v731 int32
	_ = v731
	var v736 int32
	_ = v736
	var v747 int32
	_ = v747
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v838 int32
	_ = v838
	var v844 int32
	_ = v844
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v867, v867__h uint64
	_, _ = v867, v867__h
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v887, v887__h uint64
	_, _ = v887, v887__h
	var v888 int32
	_ = v888
	var v893 int32
	_ = v893
	var v896, v896__h uint64
	_, _ = v896, v896__h
	var v901 int32
	_ = v901
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1010 int32
	_ = v1010
	var v1017 int32
	_ = v1017
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1032 int32
	_ = v1032
	var v1039 int32
	_ = v1039
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1071 int32
	_ = v1071
	var v1089 int32
	_ = v1089
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1157 int32
	_ = v1157
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1196 int32
	_ = v1196
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1256 int32
	_ = v1256
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1279 int32
	_ = v1279
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1302 int32
	_ = v1302
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1314 int32
	_ = v1314
	var v1317 int32
	_ = v1317
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1338 int32
	_ = v1338
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1398 int32
	_ = v1398
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1408 int32
	_ = v1408
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1420 int32
	_ = v1420
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1429 int32
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1443 int32
	_ = v1443
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1465 int32
	_ = v1465
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1486 int32
	_ = v1486
	var v1491 int32
	_ = v1491
	var v1493 int32
	_ = v1493
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1501 int32
	_ = v1501
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1510 int32
	_ = v1510
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1584 int32
	_ = v1584
	var v1588 int32
	_ = v1588
	var v1591 int32
	_ = v1591
	var v1592 int32
	_ = v1592
	var v1595 int32
	_ = v1595
	var v1613 int32
	_ = v1613
	var v1616 int32
	_ = v1616
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1635 int32
	_ = v1635
	var v1638 int32
	_ = v1638
	var v1641 int32
	_ = v1641
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1660 int32
	_ = v1660
	var v1663 int32
	_ = v1663
	var v1665 int32
	_ = v1665
	var v1668 int32
	_ = v1668
	var v1671 int32
	_ = v1671
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1687 int32
	_ = v1687
	var v1688 int32
	_ = v1688
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1712 int32
	_ = v1712
	var v1717 int32
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1723 int32
	_ = v1723
	var v1726 int32
	_ = v1726
	var v1728 int32
	_ = v1728
	var v1731 int32
	_ = v1731
	var v1734 int32
	_ = v1734
	var v1737 int32
	_ = v1737
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1743 int32
	_ = v1743
	var v1745 int32
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1755 int32
	_ = v1755
	var v1757 int32
	_ = v1757
	var v1759 int32
	_ = v1759
	var v1765 int32
	_ = v1765
	var v1767 int32
	_ = v1767
	var v1769 int32
	_ = v1769
	var v1772 int32
	_ = v1772
	var v1782 int32
	_ = v1782
	var v1796 int32
	_ = v1796
	var v1801 int32
	_ = v1801
	var v1817 int32
	_ = v1817
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1831 int32
	_ = v1831
	var v1832 int32
	_ = v1832
	var v1835 int32
	_ = v1835
	var v1836 int32
	_ = v1836
	var v1837 int32
	_ = v1837
	var v1840 int32
	_ = v1840
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1869 int32
	_ = v1869
	var v1873 int32
	_ = v1873
	var v1874 int32
	_ = v1874
	var v1875 int32
	_ = v1875
	var v1878 int32
	_ = v1878
	var v1880 int32
	_ = v1880
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1886 int32
	_ = v1886
	var v1889 int32
	_ = v1889
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1908 int32
	_ = v1908
	var v1910 int32
	_ = v1910
	var v1913 int32
	_ = v1913
	var v1914 int32
	_ = v1914
	var v1918 int32
	_ = v1918
	var v1923 int32
	_ = v1923
	var v1927 int32
	_ = v1927
	var v1928 int32
	_ = v1928
	var v1930 int32
	_ = v1930
	var v1938 int32
	_ = v1938
	var v1942 int32
	_ = v1942
	var v1944 int32
	_ = v1944
	var v1950 int32
	_ = v1950
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1957 int32
	_ = v1957
	var v1960 int32
	_ = v1960
	var v1961 int32
	_ = v1961
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1970 int32
	_ = v1970
	var v1972 int32
	_ = v1972
	var v1979 int32
	_ = v1979
	var v1985 int32
	_ = v1985
	var v1988 int32
	_ = v1988
	var v1991 int32
	_ = v1991
	var v1992 int32
	_ = v1992
	var v1995 int32
	_ = v1995
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2008 int32
	_ = v2008
	var v2009 int32
	_ = v2009
	var v2014 int32
	_ = v2014
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2030 int32
	_ = v2030
	var v2033 int32
	_ = v2033
	var v2034 int32
	_ = v2034
	var v2037 int32
	_ = v2037
	var v2044 int32
	_ = v2044
	var v2046 int32
	_ = v2046
	var v2049 int32
	_ = v2049
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2055 int32
	_ = v2055
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2068 int32
	_ = v2068
	var v2075 int32
	_ = v2075
	var v2076 int32
	_ = v2076
	var v2084 int32
	_ = v2084
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2089 int32
	_ = v2089
	var v2092 int32
	_ = v2092
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2101 int32
	_ = v2101
	var v2103 int32
	_ = v2103
	var v2108 int32
	_ = v2108
	var v2111 int32
	_ = v2111
	var v2112 int32
	_ = v2112
	var v2113 int32
	_ = v2113
	var v2114 int32
	_ = v2114
	var v2120 int32
	_ = v2120
	var v2123 int32
	_ = v2123
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2130 int32
	_ = v2130
	var v2133 int32
	_ = v2133
	var v2136 int32
	_ = v2136
	var v2137 int32
	_ = v2137
	var v2138 int32
	_ = v2138
	var v2139 int32
	_ = v2139
	var v2140 int32
	_ = v2140
	var v2144 int32
	_ = v2144
	var v2147 int32
	_ = v2147
	var v2151 int32
	_ = v2151
	var v2152 int32
	_ = v2152
	var v2156 int32
	_ = v2156
	var v2159 int32
	_ = v2159
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2166 int32
	_ = v2166
	var v2169 int32
	_ = v2169
	var v2172 int32
	_ = v2172
	var v2173 int32
	_ = v2173
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2176 int32
	_ = v2176
	var v2180 int32
	_ = v2180
	var v2183 int32
	_ = v2183
	var v2187 int32
	_ = v2187
	var v2190 int32
	_ = v2190
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2200 int32
	_ = v2200
	var v2206 int32
	_ = v2206
	var v2209 int32
	_ = v2209
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2226 int32
	_ = v2226
	var v2228 int32
	_ = v2228
	var v2229 int32
	_ = v2229
	var v2231 int32
	_ = v2231
	var v2235 int32
	_ = v2235
	var v2238 int32
	_ = v2238
	var v2239 int32
	_ = v2239
	var v2240 int32
	_ = v2240
	var v2243 int32
	_ = v2243
	var v2245 int32
	_ = v2245
	var v2248 int32
	_ = v2248
	var v2251 int32
	_ = v2251
	var v2254 int32
	_ = v2254
	var v2256 int32
	_ = v2256
	var v2260 int32
	_ = v2260
	var v2263 int32
	_ = v2263
	var v2266 int32
	_ = v2266
	var v2267 int32
	_ = v2267
	var v2272 int32
	_ = v2272
	var v2273 int32
	_ = v2273
	var v2274 int32
	_ = v2274
	var v2275 int32
	_ = v2275
	var v2282 int32
	_ = v2282
	var v2284 int32
	_ = v2284
	var v2285 int32
	_ = v2285
	var v2287 int32
	_ = v2287
	var v2294 int32
	_ = v2294
	var v2296 int32
	_ = v2296
	var v2297 int32
	_ = v2297
	var v2299 int32
	_ = v2299
	var v2306 int32
	_ = v2306
	var v2308 int32
	_ = v2308
	var v2309 int32
	_ = v2309
	var v2311 int32
	_ = v2311
	var v2318 int32
	_ = v2318
	var v2320 int32
	_ = v2320
	var v2324 int32
	_ = v2324
	var v2325 int32
	_ = v2325
	var v2331 int32
	_ = v2331
	var v2337 int32
	_ = v2337
	var v2338 int32
	_ = v2338
	var v2346 int32
	_ = v2346
	var v2351 int32
	_ = v2351
	var v2352 int32
	_ = v2352
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2383 int32
	_ = v2383
	var v2384 int32
	_ = v2384
	var v2389 int32
	_ = v2389
	var v2390 int32
	_ = v2390
	var v2395 int32
	_ = v2395
	var v2403 int32
	_ = v2403
	var v2404 int32
	_ = v2404
	var v2410 int32
	_ = v2410
	var v2413 int32
	_ = v2413
	var v2416 int32
	_ = v2416
	var v2419 int32
	_ = v2419
	var v2420 int32
	_ = v2420
	var v2423 int32
	_ = v2423
	var v2424 int32
	_ = v2424
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2437 int32
	_ = v2437
	var v2444 int32
	_ = v2444
	v22 = m.G0
	v24 = v22 + int32(-64)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	switch v26 + int32(327) {
	case 0, 4:
		goto L2
	case 1, 2, 3:
		goto L3
	default:
		goto L4
	}
L1:
	;
	m.G0 = v2444 - int32(-64)
	return v2437
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v37 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if l1 != int32(1) {
		v2437 = v26
		v2444 = v24
		goto L1
	} else {
		goto L7
	}
L4:
	;
	if v26 == int32(-441) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v26 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	if v26 != int32(-308) {
		v2437 = v26
		v2444 = v24
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L2
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
	v41 = F_SendAlert_ex(m, l0, v37, v38)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v55 = l0
	v58 = int32(0)
	v64 = v24
	v65 = l0 + int32(256)
	v66 = l0 + int32(485)
	v70 = l0 + int32(240)
	v73 = l0 + int32(489)
	goto L18
L12:
	;
	return int32(0)
L13:
	;
	if v41 != 0 {
		v2437 = v41
		v2444 = v24
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v2413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 444, 4)))
	if v2413 == int32(0) {
		goto L613
	} else {
		goto L614
	}
L16:
	;
	v2403 = F_SendAlert(m, v55, int32(2), int32(20))
	mBase = m.M
	v2404 = m.ExcPending
	if v2404 != 0 {
		goto L12
	} else {
		goto L611
	}
L17:
	;
	v2395 = int32(-375)
	goto L16
L18:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 816, 1))))
	switch v77 {
	case 0:
		goto L28
	default:
		v2437 = int32(-301)
		v2444 = v64
		goto L1
	case 2:
		goto L27
	case 3:
		goto L29
	case 4:
		v284 = v58
		goto L25
	case 5:
		v293 = v58
		goto L24
	case 6:
		v616 = v58
		goto L23
	case 7:
		v1276 = v55
		v1279 = v58
		v1285 = v64
		v1286 = v65
		v1287 = v66
		v1291 = v70
		v1294 = v73
		goto L22
	case 8:
		v1299 = v55
		v1302 = v58
		v1308 = v64
		v1309 = v65
		v1310 = v66
		v1314 = v70
		v1317 = v73
		goto L21
	}
L19:
	;
	v2383 = int32(-312)
	v2384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 806, 1))))
	if v2384&int32(64) != 0 {
		v2437 = v2383
		v2444 = v64
		goto L1
	} else {
		goto L609
	}
L20:
	;
	goto L19
L21:
	;
	v1320 = int32(-328)
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 252, 4)))
	if base.Ui32(v1322) <= base.Ui32(v1321) {
		v2437 = v1320
		v2444 = v1308
		goto L1
	} else {
		goto L270
	}
L22:
	;
	v1297 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 816, 1))) = uint8(v1297)
	v1299 = v1276
	v1302 = v1279
	v1308 = v1285
	v1309 = v1286
	v1310 = v1287
	v1314 = v1291
	v1317 = v1294
	goto L21
L23:
	;
	v621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 796, 1))))
	if v621 == int32(0) {
		v1256 = v616
		goto L174
	} else {
		goto L175
	}
L24:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 796, 1))))
	if v298 == int32(0) {
		v607 = v293
		goto L98
	} else {
		goto L99
	}
L25:
	;
	v289 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 816, 1))) = uint8(v289)
	v293 = v284
	goto L24
L26:
	;
	if v223&int32(4194304) != 0 {
		v246 = v225
		goto L79
	} else {
		goto L80
	}
L27:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 804, 4)))
	v90 = v88 & int32(4194304)
	if v90 != 0 {
		goto L34
	} else {
		goto L35
	}
L28:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 806, 1))))
	if v79&int32(64) != 0 {
		goto L27
	} else {
		goto L30
	}
L29:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 804, 4)))
	v223 = v78
	v225 = v58
	goto L26
L30:
	;
	v83 = F_GetInputData(m, v55, int32(5))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L12
	} else {
		goto L31
	}
L31:
	;
	if v83 < int32(0) {
		v2437 = v83
		v2444 = v64
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	v125 = v121 & int32(255)
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 494, 1))))
	v127 = base.B2i32(v125 != v126)
	if v125 != v126 {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 486, 1))))
	v121 = v91
	goto L33
L35:
	;
	goto L36
L36:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 248, 4)))
	v94 = v92 + v93
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 485, 1))) = uint8(v95)
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 486, 1))) = uint8(v99)
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(2))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 487, 1))) = uint8(v103)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 488, 1))) = uint8(v107)
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(4))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4))) = v92 + int32(5)
	v118 = v111 | v107<<(uint(int32(8))%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))) = uint16(v118)
	v121 = v99
	goto L33
L37:
	;
	v194 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 797, 1))) = uint8(v194)
	if v126 != int32(3) {
		goto L69
	} else {
		goto L70
	}
L38:
	;
	v192 = F_SendAlert(m, v55, int32(2), int32(70))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L12
	} else {
		goto L68
	}
L39:
	;
	v171 = int32(-341)
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	if base.Ui32(int32(base.Ui32(v88)>>(uint(int32(17))%32))&int32(1024)|int32(16486)) < base.Ui32(v172) {
		v2437 = v171
		v2444 = v64
		goto L1
	} else {
		goto L62
	}
L40:
	;
	v140 = v88 & int32(768)
	if v140 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 487, 1))))
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 495, 1))))
	if v128 == v129 {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	if v128 != int32(3) {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	if v125 != int32(3) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	if base.Ui32(int32(3)) < base.Ui32(v129) {
		goto L39
	} else {
		goto L45
	}
L45:
	;
	goto L40
L46:
	;
	if v90 != 0 {
		goto L53
	} else {
		goto L54
	}
L47:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 831, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v143) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v88&int32(17152) != int32(16640) {
		goto L46
	} else {
		goto L51
	}
L50:
	;
	goto L39
L51:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 830, 1))))
	if base.Ui32(v150) < base.Ui32(int32(4)) {
		goto L39
	} else {
		goto L52
	}
L52:
	;
	goto L46
L53:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v153 == int32(22) {
		goto L39
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v156 = int32(-326)
	if v140 != int32(256) {
		v2437 = v156
		v2444 = v64
		goto L1
	} else {
		goto L57
	}
L56:
	;
	goto L55
L57:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 830, 1))))
	if v159 != int32(1) {
		goto L38
	} else {
		goto L58
	}
L58:
	;
	if v125 != v126 {
		goto L38
	} else {
		goto L59
	}
L59:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v162 != int32(21) {
		goto L38
	} else {
		goto L60
	}
L60:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 487, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 495, 1))))
	if base.Ui32(v166) <= base.Ui32(v165) {
		goto L38
	} else {
		goto L61
	}
L61:
	;
	goto L39
L62:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v172 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	if v180 != int32(23) {
		v2437 = v171
		v2444 = v64
		goto L1
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	if v180&int32(252) == int32(20) {
		goto L37
	} else {
		goto L67
	}
L66:
	;
	goto L37
L67:
	;
	v2437 = int32(-311)
	v2444 = v64
	goto L1
L68:
	;
	v2437 = v156
	v2444 = v64
	goto L1
L69:
	;
	v220 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 816, 1))) = uint8(v220)
	v223 = v88
	v225 = int32(0)
	goto L26
L70:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 495, 1))))
	if base.Ui32(v198) < base.Ui32(int32(4)) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 796, 1))))
	if v201 == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 237, 1))))
	if v204 == int32(0) {
		goto L69
	} else {
		goto L73
	}
L73:
	;
	if int32(1)<<(uint(v180)%32)&int32(11534336) != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v214 = base.B2i32(base.Ui32(v180) <= base.Ui32(int32(23)))
	goto L76
L75:
	;
	v214 = int32(0)
	goto L76
L76:
	;
	if v214 != 0 {
		goto L69
	} else {
		goto L77
	}
L77:
	;
	v217 = F_SendAlert(m, v55, int32(2), int32(10))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L12
	} else {
		goto L78
	}
L78:
	;
	v2437 = int32(-306)
	v2444 = v64
	goto L1
L79:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 796, 1))))
	if v247 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L80:
	;
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	v234 = F_GetInputData(m, v55, v233)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L12
	} else {
		goto L81
	}
L81:
	;
	if int32(0) <= v234 {
		v246 = int32(0)
		goto L79
	} else {
		goto L82
	}
L82:
	;
	v238 = int32(-323)
	if v234 == v238 {
		v2437 = v238
		v2444 = v64
		goto L1
	} else {
		goto L83
	}
L83:
	;
	v243 = F_SendAlert(m, v55, int32(2), int32(20))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L12
	} else {
		goto L84
	}
L84:
	;
	v2437 = v234
	v2444 = v64
	goto L1
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 792, 4))) = int32(0)
	v284 = v246
	goto L25
L86:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 237, 1))))
	if v250 == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 494, 1))))
	if v254 != int32(3) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	if base.Ui32(int32(18432)) < base.Ui32(v253&int32(65535)) {
		goto L15
	} else {
		goto L97
	}
L89:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 495, 1))))
	if base.Ui32(v257) < base.Ui32(int32(4)) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v261 = v253 & int32(65535)
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 504, 2))))
	if base.Ui32(v262) < base.Ui32(v261) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	if base.Ui32(int32(16640)) < base.Ui32(v261) {
		goto L15
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	if base.Ui32(v261) < base.Ui32(int32(16641)) {
		goto L85
	} else {
		goto L96
	}
L94:
	;
	if base.Ui32(int32(16385)) < base.Ui32((v253-v262)&int32(65535)) {
		goto L15
	} else {
		goto L95
	}
L95:
	;
	goto L85
L96:
	;
	goto L15
L97:
	;
	goto L85
L98:
	;
	v612 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 816, 1))) = uint8(v612)
	v616 = v607
	goto L23
L99:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 237, 1))))
	if v301 == int32(0) {
		v607 = v293
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 797, 1))))
	if v304 != 0 {
		v607 = v293
		goto L98
	} else {
		goto L101
	}
L101:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 494, 1))))
	if v305 != int32(3) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 511, 1))))
	v317 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	switch v318 - int32(1) {
	case 0:
		goto L108
	case 1:
		goto L107
	default:
		v343 = v316
		goto L106
	}
L103:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 495, 1))))
	if base.Ui32(v308) < base.Ui32(int32(4)) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	if v311&int32(254) == int32(20) {
		v607 = v293
		goto L98
	} else {
		goto L105
	}
L105:
	;
	goto L102
L106:
	;
	if base.Ui32(v317) < base.Ui32(v343) {
		goto L17
	} else {
		goto L115
	}
L107:
	;
	v334 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 504, 2))))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 806, 1))))
	if v335&int32(32) != 0 {
		v343 = v334
		goto L106
	} else {
		goto L113
	}
L108:
	;
	v321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 502, 2))))
	v322 = base.I32_rem_u_s(v317, v321)
	if v322 != 0 {
		goto L17
	} else {
		goto L109
	}
L109:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 804, 4)))
	v330 = v316 + int32(1)
	if base.Ui32(v321) < base.Ui32(v330) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v332 = v330
	goto L112
L111:
	;
	v332 = v321
	goto L112
L112:
	;
	v343 = v323<<(uint(int32(11))%32)>>(uint(int32(31))%32)&v321 + v332
	goto L106
L113:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 506, 1))))
	if v338 == int32(9) {
		v343 = v334
		goto L106
	} else {
		goto L114
	}
L114:
	;
	v343 = v334 + int32(8)
	goto L106
L115:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 248, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4)))
	v348 = v346 + v347
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 806, 1))))
	if v349&int32(32) == int32(0) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if v566 < int32(0) {
		goto L165
	} else {
		goto L166
	}
L117:
	;
	v354 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 236, 1))) = uint8(v354)
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 506, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v356) {
		v391 = v356
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L119
L119:
	;
	v562 = F_DecryptTls13(m, v55, v348, v348, v317, v66, int32(5))
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L12
	} else {
		goto L164
	}
L120:
	;
	v393 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 236, 1))) = uint8(v393)
	switch v391&int32(255) - int32(4) {
	case 0:
		goto L139
	default:
		v479 = int32(-312)
		goto L135
	case 2:
		goto L138
	case 3, 4:
		goto L137
	case 5:
		goto L136
	}
L121:
	;
	if int32(1)<<(uint(v356)%32)&int32(16768) == int32(0) {
		v391 = v356
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 224, 4)))
	if v365 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 506, 1))))
	v391 = v390
	goto L120
L124:
	;
	v379 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L12
	} else {
		goto L132
	}
L125:
	;
	v369 = F_wolfSSL_Malloc(m, int32(13))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L12
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 228, 4)))
	if v376 != 0 {
		goto L123
	} else {
		goto L131
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 224, 4))) = v369
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 228, 4)))
	if v372 == int32(0) {
		goto L124
	} else {
		goto L129
	}
L129:
	;
	if v369 != 0 {
		goto L123
	} else {
		goto L130
	}
L130:
	;
	v2395 = int32(-125)
	goto L16
L131:
	;
	goto L124
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 228, 4))) = v379
	v382 = int32(-125)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 224, 4)))
	if v383 == int32(0) {
		v2395 = v382
		goto L16
	} else {
		goto L133
	}
L133:
	;
	if v379 == int32(0) {
		v2395 = v382
		goto L16
	} else {
		goto L134
	}
L134:
	;
	goto L123
L135:
	;
	v483 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 236, 1))) = uint8(v483)
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 506, 1))))
	if base.Ui32((v485-int32(7))&int32(255)) <= base.Ui32(int32(1)) {
		goto L144
	} else {
		goto L145
	}
L136:
	;
	v476 = F_ChachaAEADDecrypt(m, v55, v348, v348, v317)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L12
	} else {
		goto L143
	}
L137:
	;
	v405 = v317 - int32(8)
	v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 504, 2))))
	v407 = v405 - v406
	v408 = int32(0)
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 806, 1))))
	if v410&int32(64) != 0 {
		v423 = v408
		v424 = v408
		goto L140
	} else {
		goto L141
	}
L138:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 220, 4)))
	v403 = F_wc_AesCbcDecrypt(m, v402, v348, v348, v317)
	mBase = m.M
	v479 = v403
	goto L135
L139:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 216, 4)))
	v401 = F_wc_Des3_CbcDecrypt(m, v400, v348, v348, v317)
	mBase = m.M
	v479 = v401
	goto L135
L140:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 224, 4)))
	v426 = int32(16)
	v429 = int32(-16711936)
	v431 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 4))) = int32(base.Ui32((v423^base.I32_rotr(v423, v426))&v429)>>(uint(v431)%32)) ^ base.I32_rotr(v423, v431)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = int32(base.Ui32((v424^base.I32_rotr(v424, v426))&v429)>>(uint(v431)%32)) ^ base.I32_rotr(v424, v431)
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 485, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 1))) = uint8(v448)
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 486, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 9, 1))) = uint8(v450)
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 487, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 12, 1))) = uint8(v407)
	v455 = int32(base.Ui32(v407) >> (uint(v431) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 11, 1))) = uint8(v455)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 10, 1))) = uint8(v452)
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 228, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4))) = v459
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 228, 4)))
	v462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 8))) = v462
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 220, 4)))
	v466 = v348 + v431
	v467 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 504, 2))))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 228, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 224, 4)))
	v475 = F_wc_AesGcmDecrypt(m, v464, v466, v466, v405-v467, v469, int32(12), v317+v348-v467, v467, v473, int32(13))
	mBase = m.M
	v479 = v475
	goto L135
L141:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 776, 4)))
	v415 = v413 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 776, 4))) = v415
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 772, 4)))
	if v415 != 0 {
		v423 = v413
		v424 = v417
		goto L140
	} else {
		goto L142
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 772, 4))) = v417 + int32(1)
	v423 = int32(-1)
	v424 = v417
	goto L140
L143:
	;
	v479 = v476
	goto L135
L144:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 228, 4)))
	if v492 != 0 {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v557 = v479
	goto L146
L146:
	;
	v559 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 236, 1))) = uint8(v559)
	v566 = v557
	goto L116
L147:
	;
	v493 = base.AtomicFence(m)
	if v492&int32(3) != 0 {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	goto L149
L149:
	;
	if v479 < int32(0) {
		goto L161
	} else {
		goto L162
	}
L150:
	;
	v547 = base.AtomicFence(m)
	goto L149
L151:
	;
	v496 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))) = uint8(v496)
	v498 = int32(3)
	v500 = v492 + int32(1)
	if v500&v498 == v496 {
		v521 = v500
		v522 = v498
		goto L155
	} else {
		goto L156
	}
L152:
	;
	v538 = v492
	v539 = int32(12)
	goto L153
L153:
	;
	if v539 == int32(0) {
		goto L150
	} else {
		goto L160
	}
L154:
	;
	v531 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 3, 1))) = uint8(v531)
	v538 = v492 + int32(4)
	v539 = int32(8)
	goto L153
L155:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 8))) = int64(0)
	if v522 == int32(0) {
		goto L150
	} else {
		goto L159
	}
L156:
	;
	v505 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 1, 1))) = uint8(v505)
	v507 = int32(2)
	v509 = v492 + v507
	if v509&int32(3) == v505 {
		v521 = v509
		v522 = v507
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v514 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 2, 1))) = uint8(v514)
	v516 = int32(3)
	v517 = v492 + v516
	if v517&v516 != 0 {
		goto L154
	} else {
		goto L158
	}
L158:
	;
	v521 = v517
	v522 = int32(1)
	goto L155
L159:
	;
	base.MemoryFill(m, v521+int32(8), int32(0), v522)
	goto L150
L160:
	;
	base.MemoryFill(m, v538, int32(0), v539)
	goto L150
L161:
	;
	v554 = int32(-305)
	goto L163
L162:
	;
	v554 = v479
	goto L163
L163:
	;
	v557 = v554
	goto L146
L164:
	;
	v566 = v562
	goto L116
L165:
	;
	v2395 = v566
	goto L16
L166:
	;
	goto L167
L167:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 804, 4)))
	if v573&int32(1048576) == int32(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	if v573&int32(2097152) != 0 {
		v607 = v566
		goto L98
	} else {
		goto L171
	}
L169:
	;
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	if v578 != int32(1) {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	v581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 502, 2))))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4))) = v581 + v582
	v585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	v586 = v585 - v581
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))) = uint16(v586)
	goto L168
L171:
	;
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	if v591 != int32(2) {
		v607 = v566
		goto L98
	} else {
		goto L172
	}
L172:
	;
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 506, 1))))
	if v594 == int32(9) {
		v607 = v566
		goto L98
	} else {
		goto L173
	}
L173:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4)))
	v598 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4))) = v597 + v598
	v601 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	v603 = v601 - v598
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))) = uint16(v603)
	v607 = v566
	goto L98
L174:
	;
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 480, 4))) = v1274
	v1276 = v55
	v1279 = v1256
	v1285 = v64
	v1286 = v65
	v1287 = v66
	v1291 = v70
	v1294 = v73
	goto L22
L175:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 237, 1))))
	if v624 == int32(0) {
		v1256 = v616
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 797, 1))))
	switch v627 {
	case 0:
		goto L178
	case 1:
		v1071 = v616
		goto L177
	default:
		v1256 = v616
		goto L174
	}
L177:
	;
	v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 806, 1))))
	if v1089&int32(32) != 0 {
		goto L243
	} else {
		goto L244
	}
L178:
	;
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 485, 1))))
	v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 494, 1))))
	if v629 != int32(3) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 511, 1))))
	v640 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 248, 4)))
	v643, v643__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v64, int32(48), v643, v643__h)
	base.Simd_p_v128_store(m, v64, int32(32), v643, v643__h)
	base.Simd_p_v128_store(m, v64, int32(16), v643, v643__h)
	v650 = int32(0)
	base.Simd_p_v128_store(m, v64, v650, v643, v643__h)
	v652 = v641 + v642
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	switch v655 {
	case 0:
		goto L185
	case 1:
		goto L186
	default:
		v1028 = v655
		v1032 = v650
		v1039 = v650
		goto L183
	}
L180:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 495, 1))))
	if base.Ui32(v632) < base.Ui32(int32(4)) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	if v628&int32(254) == int32(20) {
		v1256 = v616
		goto L174
	} else {
		goto L182
	}
L182:
	;
	goto L179
L183:
	;
	if v1028&int32(255) == int32(2) {
		goto L231
	} else {
		goto L232
	}
L184:
	;
	v1026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	v1028 = v1026
	v1032 = v1010
	v1039 = v1017
	goto L183
L185:
	;
	v844 = int32(1)
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 188, 4)))
	v850 = m.T0[v849].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v55, v64, v652, v640-v639, int32(-1), v628, v844, v844)
	mBase = m.M
	v851 = m.ExcPending
	if v851 != 0 {
		goto L12
	} else {
		goto L213
	}
L186:
	;
	v656 = v652 + v640
	v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656-int32(1))), 0, 1))))
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 806, 1))))
	if v660&int32(8) != 0 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v663 = F_TimingPadVerify(m, v55, v652, v659, v639, v640, v628)
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L12
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v666 = int32(1)
	v667 = v640 - v639
	v670 = v667 - v666
	if base.Ui32(v659) <= base.Ui32(v670) {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	if v663 != 0 {
		goto L20
	} else {
		goto L191
	}
L191:
	;
	v1010 = v659
	v1017 = int32(1)
	goto L184
L192:
	;
	v672 = v659
	goto L194
L193:
	;
	v672 = int32(0)
	goto L194
L194:
	;
	v674 = v672 ^ int32(-1)
	v676 = int32(1)
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 188, 4)))
	v679 = m.T0[v678].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v55, v64, v652, v667+v674, v672, v628, v676, v676)
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L12
	} else {
		goto L195
	}
L195:
	;
	if v639 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v682 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v639) {
		goto L200
	} else {
		goto L201
	}
L197:
	;
	v838 = int32(1)
	goto L198
L198:
	;
	if v838 == int32(0) {
		goto L20
	} else {
		goto L210
	}
L199:
	;
	v838 = base.B2i32(v797 == int32(0))
	goto L198
L200:
	;
	v689 = v639 & int32(252)
	v691 = v64
	v692 = v674 + (v656 - v639)
	v693 = v689
	v697, v697__h = v643, v643__h
	goto L203
L201:
	;
	v736 = v682
	v747 = v682
	goto L202
L202:
	;
	v764 = v64 + v747
	v765 = v642 + (v747 + v641 + v640 - v672 - v639) - int32(1)
	v766 = v736
	v767 = v639 - v747
	goto L207
L203:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 4)))
	v717, v717__h = base.Simd_p_fx235(m, v711^v712, v697, v697__h)
	v718 = int32(4)
	v723 = v693 - v718
	if v723 != 0 {
		v691 = v691 + v718
		v692 = v692 + v718
		v693 = v723
		v697, v697__h = v717, v717__h
		goto L203
	} else {
		goto L205
	}
L204:
	;
	v726, v726__h = base.Simd_p_fx236(m, v717, v717__h)
	__sv1, __sv1__h = base.Simd_p_fx222(m, v726, v726__h)
	v731 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v639 == v689 {
		v797 = v731
		goto L199
	} else {
		goto L206
	}
L205:
	;
	goto L204
L206:
	;
	v736 = v731
	v747 = v689
	goto L202
L207:
	;
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 0, 1))))
	v785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 0, 1))))
	v787 = v766 | (v784 ^ v785)
	v788 = int32(1)
	v793 = v767 - v788
	if v793 != 0 {
		v764 = v764 + v788
		v765 = v765 + v788
		v766 = v787
		v767 = v793
		goto L207
	} else {
		goto L209
	}
L208:
	;
	v797 = v787
	goto L199
L209:
	;
	goto L208
L210:
	;
	if base.Ui32(v670) < base.Ui32(v659) {
		goto L20
	} else {
		goto L211
	}
L211:
	;
	if v679 == int32(0) {
		v1010 = v672
		v1017 = v666
		goto L184
	} else {
		goto L212
	}
L212:
	;
	goto L20
L213:
	;
	if v639 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v852 = v652 + v640
	v853 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v639) {
		goto L218
	} else {
		goto L219
	}
L215:
	;
	v1000 = v844
	goto L216
L216:
	;
	if v1000 == int32(0) {
		goto L20
	} else {
		goto L228
	}
L217:
	;
	v1000 = base.B2i32(v959 == int32(0))
	goto L216
L218:
	;
	v859 = v639 & int32(252)
	v861 = v64
	v862 = v852 - v639
	v863 = v859
	v867, v867__h = v643, v643__h
	goto L221
L219:
	;
	v906 = v853
	v907 = v853
	goto L220
L220:
	;
	v927 = v907 + v64
	v928 = v907 - v639
	v929 = v906
	goto L225
L221:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 0, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 0, 4)))
	v887, v887__h = base.Simd_p_fx235(m, v881^v882, v867, v867__h)
	v888 = int32(4)
	v893 = v863 - v888
	if v893 != 0 {
		v861 = v861 + v888
		v862 = v862 + v888
		v863 = v893
		v867, v867__h = v887, v887__h
		goto L221
	} else {
		goto L223
	}
L222:
	;
	v896, v896__h = base.Simd_p_fx236(m, v887, v887__h)
	__sv2, __sv2__h = base.Simd_p_fx222(m, v896, v896__h)
	v901 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
	if v859 == v639 {
		v959 = v901
		goto L217
	} else {
		goto L224
	}
L223:
	;
	goto L222
L224:
	;
	v906 = v901
	v907 = v859
	goto L220
L225:
	;
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928+v852)), 0, 1))))
	v949 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 0, 1))))
	v951 = v929 | (v948 ^ v949)
	v952 = int32(1)
	v955 = v928 + v952
	if v955 != 0 {
		v927 = v927 + v952
		v928 = v955
		v929 = v951
		goto L225
	} else {
		goto L227
	}
L226:
	;
	v959 = v951
	goto L217
L227:
	;
	goto L226
L228:
	;
	if v850 != 0 {
		goto L20
	} else {
		goto L229
	}
L229:
	;
	v1003 = int32(0)
	v1010 = v1003
	v1017 = v1003
	goto L184
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 792, 4))) = v1054
	v1056 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 797, 1))) = uint8(v1056)
	v1058 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 788, 4))) = v1058
	v1060 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 796, 1))))
	if v1060 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L231:
	;
	v1052 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 504, 2))))
	v1054 = v1052
	goto L230
L232:
	;
	goto L233
L233:
	;
	v1054 = v1032 + v1039
	goto L230
L234:
	;
	v1256 = int32(0)
	goto L174
L235:
	;
	goto L236
L236:
	;
	v1064 = int32(0)
	v1065 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 237, 1))))
	if v1065 == v1064 {
		v1256 = v1064
		goto L174
	} else {
		goto L237
	}
L237:
	;
	v1071 = v1064
	goto L177
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 792, 4))) = v1233
	v1256 = v1234
	goto L174
L239:
	;
	v1223 = int32(-306)
	F_WOLFSSL_ERROR_LINE(m, v1223, int32(8607654), int32(22558), int32(8706883), int32(0))
	mBase = m.M
	v1230 = m.ExcPending
	if v1230 != 0 {
		goto L12
	} else {
		goto L269
	}
L240:
	;
	v1220 = F_SendAlert_ex(m, v55, int32(2), int32(10))
	mBase = m.M
	v1221 = m.ExcPending
	if v1221 != 0 {
		goto L12
	} else {
		goto L268
	}
L241:
	;
	v1233 = v1094 - v1196
	v1234 = int32(0)
	goto L238
L242:
	;
	v1177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157+v1107)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v1177)
	if v1177 != 0 {
		v1196 = v1157
		goto L241
	} else {
		goto L263
	}
L243:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 256, 4)))
	v1093 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 476, 2))))
	v1094 = v1092 + v1093
	v1095 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	if v1095 == int32(2) {
		goto L249
	} else {
		goto L250
	}
L244:
	;
	goto L245
L245:
	;
	v1149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 507, 1))))
	if v1149 == int32(2) {
		v1256 = v1071
		goto L174
	} else {
		goto L262
	}
L246:
	;
	v1122 = v1109
	goto L256
L247:
	;
	v1112 = int32(-328)
	F_WOLFSSL_ERROR_LINE(m, v1112, int32(8607654), int32(22544), int32(8706883), int32(0))
	mBase = m.M
	v1119 = m.ExcPending
	if v1119 != 0 {
		goto L12
	} else {
		goto L255
	}
L248:
	;
	if v1094 == v1102 {
		goto L247
	} else {
		goto L252
	}
L249:
	;
	v1098 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 504, 2))))
	v1102 = v1098
	goto L248
L250:
	;
	goto L251
L251:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 792, 4)))
	v1100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 511, 1))))
	v1102 = v1099 + v1100
	goto L248
L252:
	;
	v1104 = v1094 - v1102
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 252, 4)))
	if base.Ui32(v1105) < base.Ui32(v1104) {
		goto L247
	} else {
		goto L253
	}
L253:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 248, 4)))
	v1109 = v1104 - int32(1)
	if base.Ui32(v1092) < base.Ui32(v1109) {
		goto L246
	} else {
		goto L254
	}
L254:
	;
	v1157 = v1109
	goto L242
L255:
	;
	v2437 = v1112
	v2444 = v64
	goto L1
L256:
	;
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122+v1107)), 0, 1))))
	if v1142 == int32(0) {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v1142)
	v1196 = v1122
	goto L241
L258:
	;
	v1146 = v1122 - int32(1)
	if base.Ui32(v1092) < base.Ui32(v1146) {
		v1122 = v1146
		goto L256
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	goto L257
L261:
	;
	v1157 = v1146
	goto L242
L262:
	;
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 792, 4)))
	v1153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 511, 1))))
	v1233 = v1152 + v1153
	v1234 = v1071
	goto L238
L263:
	;
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 444, 4)))
	if v1179 == int32(0) {
		goto L240
	} else {
		goto L264
	}
L264:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 440, 8))) = int64(0)
	v1185 = F_SendAlert_ex(m, v55, v1179, v1182)
	mBase = m.M
	v1186 = m.ExcPending
	if v1186 != 0 {
		goto L12
	} else {
		goto L265
	}
L265:
	;
	if v1185 == int32(0) {
		goto L240
	} else {
		goto L266
	}
L266:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 444, 4)))
	if v1189 == int32(2) {
		goto L239
	} else {
		goto L267
	}
L267:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 440, 8))) = int64(8589934602)
	goto L239
L268:
	;
	goto L239
L269:
	;
	v2437 = v1223
	v2444 = v64
	goto L1
L270:
	;
	v1324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 494, 1))))
	v1327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 495, 1))))
	v1330 = base.B2i32(v1324 != int32(3)) | base.B2i32(base.Ui32(v1327) < base.Ui32(int32(4)))
	if v1330 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1310)), 0, 1))))
	switch v1358 - int32(20) {
	case 0:
		goto L288
	case 1:
		goto L286
	case 2:
		goto L289
	case 3:
		goto L287
	default:
		goto L284
	}
L272:
	;
	v1333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 476, 2))))
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 792, 4)))
	if base.Ui32(v1333-v1334) < base.Ui32(int32(16385)) {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1338 == int32(0) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1356 = F_SendAlert_ex(m, v1299, int32(2), int32(22))
	mBase = m.M
	v1357 = m.ExcPending
	if v1357 != 0 {
		goto L12
	} else {
		goto L279
	}
L275:
	;
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(0)
	v1344 = F_SendAlert_ex(m, v1299, v1338, v1341)
	mBase = m.M
	v1345 = m.ExcPending
	if v1345 != 0 {
		goto L12
	} else {
		goto L276
	}
L276:
	;
	if v1344 == int32(0) {
		goto L274
	} else {
		goto L277
	}
L277:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1348 == int32(2) {
		v2437 = v1320
		v2444 = v1308
		goto L1
	} else {
		goto L278
	}
L278:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(8589934614)
	v2437 = v1320
	v2444 = v1308
	goto L1
L279:
	;
	v2437 = v1320
	v2444 = v1308
	goto L1
L280:
	;
	v2226 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 816, 1))) = uint8(v2226)
	v2228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	v2229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 252, 4)))
	if base.Ui32(v2229) <= base.Ui32(v2228) {
		goto L552
	} else {
		goto L553
	}
L281:
	;
	v2206 = int32(-327)
	if v2200 == v2206 {
		goto L547
	} else {
		goto L548
	}
L282:
	;
	v2084 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 796, 1))) = uint8(v2084)
	v2087 = F_SetKeysSide(m, v1299, int32(2))
	mBase = m.M
	v2088 = m.ExcPending
	if v2088 != 0 {
		goto L12
	} else {
		goto L510
	}
L283:
	;
	if v1757 == int32(0) {
		v2437 = v2076
		v2444 = v1308
		goto L1
	} else {
		goto L509
	}
L284:
	;
	v2068 = int32(-311)
	F_WOLFSSL_ERROR_LINE(m, v2068, int32(8421663), int32(23707), int32(8706883), int32(0))
	mBase = m.M
	v2075 = m.ExcPending
	if v2075 != 0 {
		goto L12
	} else {
		goto L508
	}
L285:
	;
	v2065 = F_SendAlert(m, v1299, int32(2), int32(47))
	mBase = m.M
	v2066 = m.ExcPending
	if v2066 != 0 {
		goto L12
	} else {
		goto L507
	}
L286:
	;
	v1835 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 476, 2))))
	v1836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	v1837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 1049, 1))))
	if v1837 == int32(0) {
		goto L447
	} else {
		goto L448
	}
L287:
	;
	v1817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 799, 1))))
	if v1817 != 0 {
		goto L438
	} else {
		goto L439
	}
L288:
	;
	v1588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 1049, 1))))
	if v1588 == int32(0) {
		goto L376
	} else {
		goto L377
	}
L289:
	;
	v1361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 806, 1))))
	if v1361&int32(64) == int32(0) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	if v1330 != 0 {
		goto L295
	} else {
		goto L296
	}
L291:
	;
	v1584 = v1302
	goto L292
L292:
	;
	if v1584 != 0 {
		v2200 = v1584
		goto L281
	} else {
		goto L374
	}
L293:
	;
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 490, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 490, 4))) = v1576 & int32(-262145)
	v1580 = F_DoTls13HandShakeMsg(m, v1299, v1377, v1309, v1376)
	mBase = m.M
	v1581 = m.ExcPending
	if v1581 != 0 {
		goto L12
	} else {
		goto L373
	}
L294:
	;
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	if v1394 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L295:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	v1389 = v1322
	v1391 = v1366
	v1392 = v1321
	goto L294
L296:
	;
	goto L297
L297:
	;
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 0, 4)))
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 0, 4)))
	v1369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 1, 1))))
	v1370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 0, 1))))
	if v1299 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 252, 4)))
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	if v1375&int32(536870912) != 0 {
		goto L302
	} else {
		goto L303
	}
L299:
	;
	v1375 = int32(0)
	goto L298
L300:
	;
	goto L301
L301:
	;
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 800, 4)))
	v1375 = v1374
	goto L298
L302:
	;
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 0, 4)))
	v1389 = v1376
	v1391 = v1377
	v1392 = v1388
	goto L294
L303:
	;
	if v1370&int32(255) != int32(3) {
		goto L302
	} else {
		goto L304
	}
L304:
	;
	if base.Ui32(int32(3)) < base.Ui32(v1369&int32(255)) {
		goto L293
	} else {
		goto L305
	}
L305:
	;
	goto L302
L306:
	;
	v1571 = F_SendFatalAlertOnly(m, v1299, v1563)
	mBase = m.M
	v1572 = m.ExcPending
	if v1572 != 0 {
		goto L12
	} else {
		goto L369
	}
L307:
	;
	F_WOLFSSL_ERROR_LINE(m, v1504, int32(8595499), int32(18892), int32(8706883), int32(0))
	mBase = m.M
	v1561 = m.ExcPending
	if v1561 != 0 {
		goto L12
	} else {
		goto L368
	}
L308:
	;
	if v1548 != 0 {
		v1563 = v1548
		goto L306
	} else {
		goto L367
	}
L309:
	;
	v1545 = F_DoHandShakeMsgType(m, v1299, v1391, v1309, v1403, v1412, v1389)
	mBase = m.M
	v1546 = m.ExcPending
	if v1546 != 0 {
		goto L12
	} else {
		goto L366
	}
L310:
	;
	v1398 = v1392 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 0, 4))) = v1398
	if base.Ui32(v1389) < base.Ui32(v1398) {
		goto L313
	} else {
		goto L314
	}
L311:
	;
	goto L312
L312:
	;
	v1424 = v1389 - v1392
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 12, 4)))
	if v1425 == int32(0) {
		goto L322
	} else {
		goto L323
	}
L313:
	;
	v1563 = int32(-306)
	goto L306
L314:
	;
	goto L315
L315:
	;
	v1402 = v1391 + v1392
	v1403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 0, 1))))
	v1404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 3, 1))))
	v1405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 2, 1))))
	v1408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 1, 1))))
	v1412 = v1404 | (v1405<<(uint(int32(8))%32) | v1408<<(uint(int32(16))%32))
	v1413 = F_EarlySanityCheckMsgReceived(m, v1299, v1403, v1412)
	mBase = m.M
	v1414 = m.ExcPending
	if v1414 != 0 {
		goto L12
	} else {
		goto L316
	}
L316:
	;
	if v1413 != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	F_WOLFSSL_ERROR_LINE(m, v1413, int32(8595499), int32(18817), int32(8706883), int32(0))
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L12
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	if base.Ui32(v1412) <= base.Ui32(int32(18462)) {
		goto L309
	} else {
		goto L321
	}
L320:
	;
	v1563 = v1413
	goto L306
L321:
	;
	v1563 = int32(-404)
	goto L306
L322:
	;
	v1429 = v1392 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 0, 4))) = v1429
	if base.Ui32(v1389) < base.Ui32(v1429) {
		goto L325
	} else {
		goto L326
	}
L323:
	;
	goto L324
L324:
	;
	v1499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 213, 1))))
	v1500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 16, 4)))
	v1501 = v1425 - v1500
	if base.Ui32(v1424) < base.Ui32(v1501) {
		goto L350
	} else {
		goto L351
	}
L325:
	;
	v1563 = int32(-306)
	goto L306
L326:
	;
	goto L327
L327:
	;
	v1433 = v1391 + v1392
	v1434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1433)), 0, 1))))
	v1438 = v1424 - int32(4)
	v1439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1433)), 3, 1))))
	v1440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1433)), 2, 1))))
	v1443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1433)), 1, 1))))
	v1447 = v1439 | (v1440<<(uint(int32(8))%32) | v1443<<(uint(int32(16))%32))
	v1448 = base.B2i32(base.Ui32(v1447) <= base.Ui32(v1438))
	if base.Ui32(v1447) <= base.Ui32(v1438) {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	v1449 = int32(-1)
	goto L330
L329:
	;
	v1449 = int32(0)
	goto L330
L330:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 4))) = v1449
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 4)))
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 4)))
	v1458 = F_EarlySanityCheckMsgReceived(m, v1299, v1434, v1451&v1447|v1438&(v1453^int32(-1)))
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L12
	} else {
		goto L331
	}
L331:
	;
	if v1458 != 0 {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	F_WOLFSSL_ERROR_LINE(m, v1458, int32(8595499), int32(18847), int32(8706883), int32(0))
	mBase = m.M
	v1465 = m.ExcPending
	if v1465 != 0 {
		goto L12
	} else {
		goto L335
	}
L333:
	;
	goto L334
L334:
	;
	if base.Ui32(int32(18462)) < base.Ui32(v1447) {
		goto L336
	} else {
		goto L337
	}
L335:
	;
	v1563 = v1458
	goto L306
L336:
	;
	v1563 = int32(-404)
	goto L306
L337:
	;
	goto L338
L338:
	;
	if v1448 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471)), 213, 1))) = uint8(v1434)
	v1473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v1475 = v1447 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1473)), 12, 4))) = v1475
	v1477 = F_wolfSSL_Malloc(m, v1475)
	mBase = m.M
	v1478 = m.ExcPending
	if v1478 != 0 {
		goto L12
	} else {
		goto L342
	}
L340:
	;
	goto L341
L341:
	;
	v1497 = F_DoHandShakeMsgType(m, v1299, v1391, v1309, v1434, v1447, v1389)
	mBase = m.M
	v1498 = m.ExcPending
	if v1498 != 0 {
		goto L12
	} else {
		goto L349
	}
L342:
	;
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 4))) = v1477
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1481)), 0, 4)))
	if v1482 == int32(0) {
		goto L343
	} else {
		goto L344
	}
L343:
	;
	v1563 = int32(-125)
	goto L306
L344:
	;
	goto L345
L345:
	;
	if v1424 != 0 {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v1486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	base.MemoryCopy(m, v1482, v1391+v1486-int32(4), v1424)
	goto L348
L347:
	;
	goto L348
L348:
	;
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 16, 4))) = v1424
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v1493 + v1438
	v2218 = int32(0)
	goto L280
L349:
	;
	v1548 = v1497
	goto L308
L350:
	;
	v1503 = v1424
	goto L352
L351:
	;
	v1503 = v1501
	goto L352
L352:
	;
	v1504 = F_EarlySanityCheckMsgReceived(m, v1299, v1499, v1503)
	mBase = m.M
	v1505 = m.ExcPending
	if v1505 != 0 {
		goto L12
	} else {
		goto L353
	}
L353:
	;
	if v1504 != 0 {
		goto L307
	} else {
		goto L354
	}
L354:
	;
	if v1503 != 0 {
		goto L355
	} else {
		goto L356
	}
L355:
	;
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 0, 4)))
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 16, 4)))
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	base.MemoryCopy(m, v1507+v1508, v1391+v1510, v1503)
	goto L357
L356:
	;
	goto L357
L357:
	;
	v1514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 16, 4))) = v1515 + v1503
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v1518 + v1503
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 16, 4)))
	v1523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 12, 4)))
	if v1522 != v1523 {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v2218 = int32(0)
	goto L280
L359:
	;
	goto L360
L360:
	;
	v1526 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 4))) = v1526
	v1528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 0, 4)))
	v1529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 213, 1))))
	v1532 = F_DoHandShakeMsgType(m, v1299, v1528, v1308, v1529, v1522-v1526, v1522)
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L12
	} else {
		goto L361
	}
L361:
	;
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 0, 4)))
	if v1535 != 0 {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	F_wolfSSL_Free(m, v1535)
	mBase = m.M
	v1537 = m.ExcPending
	if v1537 != 0 {
		goto L12
	} else {
		goto L365
	}
L363:
	;
	v1539 = v1534
	goto L364
L364:
	;
	v1540 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1539)), 0, 4))) = v1540
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 12, 4))) = v1540
	v1548 = v1532
	goto L308
L365:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v1539 = v1538
	goto L364
L366:
	;
	v1548 = v1545
	goto L308
L367:
	;
	v2218 = int32(0)
	goto L280
L368:
	;
	v1563 = v1504
	goto L306
L369:
	;
	if v1571 == int32(-308) {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v1575 = int32(-308)
	goto L372
L371:
	;
	v1575 = v1563
	goto L372
L372:
	;
	v2200 = v1575
	goto L281
L373:
	;
	v1584 = v1580
	goto L292
L374:
	;
	v2218 = int32(0)
	goto L280
L375:
	;
	if v1625&int32(255) != int32(3) {
		goto L382
	} else {
		goto L383
	}
L376:
	;
	v1622 = v1302
	v1624 = v1321
	v1625 = v1324
	v1626 = v1327
	goto L375
L377:
	;
	goto L378
L378:
	;
	v1591 = int32(0)
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 1040, 4)))
	if v1592 == v1591 {
		v1622 = v1591
		v1624 = v1321
		v1625 = v1324
		v1626 = v1327
		goto L375
	} else {
		goto L379
	}
L379:
	;
	v1595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 796, 1))))
	if v1595 == int32(1) {
		v1622 = v1591
		v1624 = v1321
		v1625 = v1324
		v1626 = v1327
		goto L375
	} else {
		goto L380
	}
L380:
	;
	v1613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	v1616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 1044, 4)))
	m.T0[v1592].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(0), (v1324<<(uint(int32(12))%32)|v1324<<(uint(int32(8))%32)|v1327)&int32(986895)+v1327<<(uint(int32(4))%32)&int32(3840), int32(20), v1613+v1321, int32(1), v1299, v1616)
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L12
	} else {
		goto L381
	}
L381:
	;
	v1619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	v1620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 495, 1))))
	v1621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 494, 1))))
	v1622 = v1591
	v1624 = v1619
	v1625 = v1621
	v1626 = v1620
	goto L375
L382:
	;
	v1720 = int32(-341)
	v1721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 252, 4)))
	if base.Ui32(v1721) <= base.Ui32(v1624) {
		v2437 = v1720
		v2444 = v1308
		goto L1
	} else {
		goto L412
	}
L383:
	;
	if base.Ui32(v1626&int32(255)) < base.Ui32(int32(4)) {
		goto L382
	} else {
		goto L384
	}
L384:
	;
	v1635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 827, 1))))
	if v1635 == int32(16) {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1638 == int32(0) {
		goto L388
	} else {
		goto L389
	}
L386:
	;
	goto L387
L387:
	;
	v1660 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 476, 2))))
	if v1660 == int32(1) {
		goto L395
	} else {
		goto L396
	}
L388:
	;
	v1657 = F_SendAlert_ex(m, v1299, int32(2), int32(10))
	mBase = m.M
	v1658 = m.ExcPending
	if v1658 != 0 {
		goto L12
	} else {
		goto L393
	}
L389:
	;
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(0)
	v1644 = F_SendAlert_ex(m, v1299, v1638, v1641)
	mBase = m.M
	v1645 = m.ExcPending
	if v1645 != 0 {
		goto L12
	} else {
		goto L390
	}
L390:
	;
	if v1644 == int32(0) {
		goto L388
	} else {
		goto L391
	}
L391:
	;
	v1648 = int32(-311)
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1649 == int32(2) {
		v2437 = v1648
		v2444 = v1308
		goto L1
	} else {
		goto L392
	}
L392:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(8589934602)
	v2437 = v1648
	v2444 = v1308
	goto L1
L393:
	;
	v2437 = int32(-311)
	v2444 = v1308
	goto L1
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v1624 + int32(1)
	v1693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 490, 4)))
	if v1693&int32(768)|v1696&int32(6) == int32(0) {
		goto L405
	} else {
		goto L406
	}
L395:
	;
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	v1665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663+v1624)), 0, 1))))
	if v1665 == int32(1) {
		goto L394
	} else {
		goto L398
	}
L396:
	;
	goto L397
L397:
	;
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1668 == int32(0) {
		goto L399
	} else {
		goto L400
	}
L398:
	;
	goto L397
L399:
	;
	v1687 = F_SendAlert_ex(m, v1299, int32(2), int32(10))
	mBase = m.M
	v1688 = m.ExcPending
	if v1688 != 0 {
		goto L12
	} else {
		goto L404
	}
L400:
	;
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(0)
	v1674 = F_SendAlert_ex(m, v1299, v1668, v1671)
	mBase = m.M
	v1675 = m.ExcPending
	if v1675 != 0 {
		goto L12
	} else {
		goto L401
	}
L401:
	;
	if v1674 == int32(0) {
		goto L399
	} else {
		goto L402
	}
L402:
	;
	v1678 = int32(-311)
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1679 == int32(2) {
		v2437 = v1678
		v2444 = v1308
		goto L1
	} else {
		goto L403
	}
L403:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(8589934602)
	v2437 = v1678
	v2444 = v1308
	goto L1
L404:
	;
	v2437 = int32(-311)
	v2444 = v1308
	goto L1
L405:
	;
	v1704 = F_SendAlert(m, v1299, int32(2), int32(10))
	mBase = m.M
	v1705 = m.ExcPending
	if v1705 != 0 {
		goto L12
	} else {
		goto L408
	}
L406:
	;
	goto L407
L407:
	;
	if v1696&int32(262144) != 0 {
		goto L285
	} else {
		goto L409
	}
L408:
	;
	v2437 = int32(-311)
	v2444 = v1308
	goto L1
L409:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 490, 4))) = v1696 | int32(262144)
	v1712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 797, 1))))
	if v1712 != int32(1) {
		v2218 = v1622
		goto L280
	} else {
		goto L410
	}
L410:
	;
	v1717 = F_SendAlert(m, v1299, int32(2), int32(10))
	mBase = m.M
	v1718 = m.ExcPending
	if v1718 != 0 {
		goto L12
	} else {
		goto L411
	}
L411:
	;
	v2437 = int32(-311)
	v2444 = v1308
	goto L1
L412:
	;
	v1723 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 476, 2))))
	if v1723 == int32(0) {
		v2437 = v1720
		v2444 = v1308
		goto L1
	} else {
		goto L413
	}
L413:
	;
	v1726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	v1728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1726+v1624)), 0, 1))))
	if v1728 != int32(1) {
		v2437 = v1720
		v2444 = v1308
		goto L1
	} else {
		goto L414
	}
L414:
	;
	v1731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 796, 1))))
	if v1731 == int32(0) {
		v1745 = v1723
		v1747 = v1624
		goto L415
	} else {
		goto L416
	}
L415:
	;
	if v1745&int32(65535) != int32(1) {
		v2437 = v1720
		v2444 = v1308
		goto L1
	} else {
		goto L419
	}
L416:
	;
	v1734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 237, 1))))
	if v1734 == int32(0) {
		v1745 = v1723
		v1747 = v1624
		goto L415
	} else {
		goto L417
	}
L417:
	;
	v1737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 828, 1))))
	if v1737 == int32(0) {
		v1745 = v1723
		v1747 = v1624
		goto L415
	} else {
		goto L418
	}
L418:
	;
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 792, 4)))
	v1741 = v1723 - v1740
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 476, 2))) = uint16(v1741)
	v1743 = v1740 + v1624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v1743
	v1745 = v1741
	v1747 = v1743
	goto L415
L419:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v1747 + int32(1)
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	v1757 = v1755 & int32(4194304)
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 490, 4)))
	if v1759&int32(262144) != 0 {
		v2076 = int32(-395)
		goto L283
	} else {
		goto L420
	}
L420:
	;
	if v1757 == int32(0) {
		goto L421
	} else {
		goto L422
	}
L421:
	;
	v1765 = v1759 | int32(262144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 490, 4))) = v1765
	v1767 = v1765
	goto L423
L422:
	;
	v1767 = v1759
	goto L423
L423:
	;
	v1769 = v1755 & int32(768)
	if v1769 != 0 {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	if v1757 == int32(0) {
		goto L282
	} else {
		goto L437
	}
L425:
	;
	if v1769 != int32(256) {
		goto L424
	} else {
		goto L428
	}
L426:
	;
	goto L427
L427:
	;
	v1782 = int32(-373)
	if v1767&int32(6) == int32(0) {
		v2076 = v1782
		goto L283
	} else {
		goto L431
	}
L428:
	;
	v1772 = int32(-373)
	if v1767&int32(8) == int32(0) {
		v2076 = v1772
		goto L283
	} else {
		goto L429
	}
L429:
	;
	if v1767&int32(8192)|v1755&int32(32768) != 0 {
		goto L424
	} else {
		goto L430
	}
L430:
	;
	v2076 = v1772
	goto L283
L431:
	;
	if (v1767|v1755)&int32(32768) == int32(0) {
		v2076 = v1782
		goto L283
	} else {
		goto L432
	}
L432:
	;
	if v1755&int32(1024) == int32(0) {
		goto L424
	} else {
		goto L433
	}
L433:
	;
	v1796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 808, 4)))
	if v1796&int32(8) == int32(0) {
		goto L424
	} else {
		goto L434
	}
L434:
	;
	v1801 = int32(-378)
	if v1767&int32(16384) == int32(0) {
		v2076 = v1801
		goto L283
	} else {
		goto L435
	}
L435:
	;
	if v1796&int32(16) == int32(0) {
		v2076 = v1801
		goto L283
	} else {
		goto L436
	}
L436:
	;
	goto L424
L437:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 490, 4))) = v1767 | int32(262144)
	goto L282
L438:
	;
	v2437 = int32(-394)
	v2444 = v1308
	goto L1
L439:
	;
	goto L440
L440:
	;
	v1819 = int32(0)
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	v1822 = F_DoApplicationData(m, v1299, v1820, v1309, v1819)
	mBase = m.M
	v1823 = m.ExcPending
	if v1823 != 0 {
		goto L12
	} else {
		goto L441
	}
L441:
	;
	if v1822 == int32(0) {
		v2218 = v1819
		goto L280
	} else {
		goto L442
	}
L442:
	;
	F_WOLFSSL_ERROR_LINE(m, v1822, int32(8421663), int32(23643), int32(8706883), int32(0))
	mBase = m.M
	v1831 = m.ExcPending
	if v1831 != 0 {
		goto L12
	} else {
		goto L443
	}
L443:
	;
	v1832 = int32(-441)
	if v1822 == v1832 {
		v2218 = v1832
		goto L280
	} else {
		goto L444
	}
L444:
	;
	v2437 = v1822
	v2444 = v1308
	goto L1
L445:
	;
	if v1880 != int32(2) {
		goto L454
	} else {
		goto L455
	}
L446:
	;
	v1874 = int32(0)
	v1875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 237, 1))))
	if v1875 == v1874 {
		v1880 = v1835
		v1882 = v1874
		v1883 = v1873
		goto L445
	} else {
		goto L453
	}
L447:
	;
	v1869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 796, 1))))
	if v1869 != 0 {
		v1873 = v1869
		goto L446
	} else {
		goto L452
	}
L448:
	;
	v1840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 1040, 4)))
	if v1840 == int32(0) {
		goto L447
	} else {
		goto L449
	}
L449:
	;
	v1843 = int32(1)
	v1844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 796, 1))))
	if v1844 == v1843 {
		v1873 = v1843
		goto L446
	} else {
		goto L450
	}
L450:
	;
	v1864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 1044, 4)))
	m.T0[v1840].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(0), (v1324<<(uint(int32(12))%32)|v1324<<(uint(int32(8))%32)|v1327)&int32(986895)+v1327<<(uint(int32(4))%32)&int32(3840), int32(21), v1836+v1321, int32(2), v1299, v1864)
	mBase = m.M
	v1866 = m.ExcPending
	if v1866 != 0 {
		goto L12
	} else {
		goto L451
	}
L451:
	;
	goto L447
L452:
	;
	v1880 = v1835
	v1882 = int32(1)
	v1883 = int32(0)
	goto L445
L453:
	;
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 792, 4)))
	v1880 = v1835 - v1878
	v1882 = v1874
	v1883 = v1873
	goto L445
L454:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1886 == int32(0) {
		goto L457
	} else {
		goto L458
	}
L455:
	;
	goto L456
L456:
	;
	v1908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	v1910 = v1908 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v1910
	v1913 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836+v1908)), 0, 1))))
	v1914 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v1908 + v1914
	v1918 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836+v1910)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 428, 4))) = v1913
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 424, 4))) = v1918
	if v1913 == v1914 {
		goto L463
	} else {
		goto L464
	}
L457:
	;
	v1905 = F_SendAlert_ex(m, v1299, int32(2), int32(10))
	mBase = m.M
	v1906 = m.ExcPending
	if v1906 != 0 {
		goto L12
	} else {
		goto L462
	}
L458:
	;
	v1889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(0)
	v1892 = F_SendAlert_ex(m, v1299, v1886, v1889)
	mBase = m.M
	v1893 = m.ExcPending
	if v1893 != 0 {
		goto L12
	} else {
		goto L459
	}
L459:
	;
	if v1892 == int32(0) {
		goto L457
	} else {
		goto L460
	}
L460:
	;
	v1896 = int32(-132)
	v1897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1897 == int32(2) {
		v2437 = v1896
		v2444 = v1308
		goto L1
	} else {
		goto L461
	}
L461:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(8589934602)
	v2437 = v1896
	v2444 = v1308
	goto L1
L462:
	;
	v2437 = int32(-132)
	v2444 = v1308
	goto L1
L463:
	;
	v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4))) = v1923 | int32(16777216)
	goto L465
L464:
	;
	goto L465
L465:
	;
	v1927 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 494, 1))))
	v1928 = int32(3)
	v1930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 495, 1))))
	if base.B2i32(v1927 == v1928)&base.B2i32(base.Ui32(v1928) < base.Ui32(v1930)) != 0 {
		goto L469
	} else {
		goto L470
	}
L466:
	;
	if v1918 == int32(0) {
		goto L493
	} else {
		goto L494
	}
L467:
	;
	v2008 = F_SendAlert_ex(m, v1299, int32(2), int32(10))
	mBase = m.M
	v2009 = m.ExcPending
	if v2009 != 0 {
		goto L12
	} else {
		goto L491
	}
L468:
	;
	v1979 = int32(-427)
	if base.B2i32(v1918 == int32(0))&base.B2i32(v1913 == int32(1)) != 0 {
		v2437 = v1979
		v2444 = v1308
		goto L1
	} else {
		goto L484
	}
L469:
	;
	if v1918 == int32(0) {
		goto L472
	} else {
		goto L473
	}
L470:
	;
	goto L471
L471:
	;
	v1970 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 834, 1))))
	v1972 = v1970 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 834, 1))) = uint8(v1972)
	if base.Ui32(v1972&int32(255)) < base.Ui32(int32(5)) {
		goto L466
	} else {
		goto L483
	}
L472:
	;
	v1942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 834, 1))))
	v1944 = v1942 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 834, 1))) = uint8(v1944)
	if base.Ui32(int32(4)) < base.Ui32(v1944&int32(255)) {
		goto L468
	} else {
		goto L475
	}
L473:
	;
	if v1918 == int32(90) {
		goto L472
	} else {
		goto L474
	}
L474:
	;
	v1938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4))) = v1938 | int32(16777216)
	goto L472
L475:
	;
	if v1882 != 0 {
		goto L466
	} else {
		goto L476
	}
L476:
	;
	v1950 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 237, 1))))
	if v1950 == int32(0) {
		goto L466
	} else {
		goto L477
	}
L477:
	;
	v1953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 797, 1))))
	if v1953 != 0 {
		goto L466
	} else {
		goto L478
	}
L478:
	;
	v1954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1954 == int32(0) {
		goto L467
	} else {
		goto L479
	}
L479:
	;
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(0)
	v1960 = F_SendAlert_ex(m, v1299, v1954, v1957)
	mBase = m.M
	v1961 = m.ExcPending
	if v1961 != 0 {
		goto L12
	} else {
		goto L480
	}
L480:
	;
	if v1960 == int32(0) {
		goto L467
	} else {
		goto L481
	}
L481:
	;
	v1964 = int32(-306)
	v1965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1965 == int32(2) {
		v2437 = v1964
		v2444 = v1308
		goto L1
	} else {
		goto L482
	}
L482:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(8589934602)
	v2437 = v1964
	v2444 = v1308
	goto L1
L483:
	;
	goto L468
L484:
	;
	v1985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1985 == int32(0) {
		goto L485
	} else {
		goto L486
	}
L485:
	;
	v2003 = F_SendAlert_ex(m, v1299, int32(2), int32(10))
	mBase = m.M
	v2004 = m.ExcPending
	if v2004 != 0 {
		goto L12
	} else {
		goto L490
	}
L486:
	;
	v1988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(0)
	v1991 = F_SendAlert_ex(m, v1299, v1985, v1988)
	mBase = m.M
	v1992 = m.ExcPending
	if v1992 != 0 {
		goto L12
	} else {
		goto L487
	}
L487:
	;
	if v1991 == int32(0) {
		goto L485
	} else {
		goto L488
	}
L488:
	;
	v1995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 444, 4)))
	if v1995 == int32(2) {
		v2437 = v1979
		v2444 = v1308
		goto L1
	} else {
		goto L489
	}
L489:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 440, 8))) = int64(8589934602)
	v2437 = v1979
	v2444 = v1308
	goto L1
L490:
	;
	v2437 = v1979
	v2444 = v1308
	goto L1
L491:
	;
	v2437 = int32(-306)
	v2444 = v1308
	goto L1
L492:
	;
	if v2025&int32(255) == int32(0) {
		goto L497
	} else {
		goto L498
	}
L493:
	;
	v2014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4))) = v2014 | int32(33554432)
	v2025 = v1883
	goto L492
L494:
	;
	goto L495
L495:
	;
	F_WOLFSSL_ERROR_LINE(m, v1918, int32(8442508), int32(22234), int32(8706883), int32(0))
	mBase = m.M
	v2023 = m.ExcPending
	if v2023 != 0 {
		goto L12
	} else {
		goto L496
	}
L496:
	;
	v2024 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 796, 1))))
	v2025 = v2024
	goto L492
L497:
	;
	v2037 = int32(-313)
	if v1913 == int32(2) {
		v2437 = v2037
		v2444 = v1308
		goto L1
	} else {
		goto L500
	}
L498:
	;
	v2030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 237, 1))))
	if v2030 == int32(0) {
		goto L497
	} else {
		goto L499
	}
L499:
	;
	v2033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4)))
	v2034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v2033 + v2034
	goto L497
L500:
	;
	if v1918 == int32(51) {
		v2437 = v2037
		v2444 = v1308
		goto L1
	} else {
		goto L501
	}
L501:
	;
	if v1918 == int32(0) {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	v2044 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 816, 1))) = uint8(v2044)
	v2046 = int32(-343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 448, 4))) = v2046
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 4))) = v2049
	v2437 = v2046
	v2444 = v1308
	goto L1
L503:
	;
	goto L504
L504:
	;
	v2051 = int32(0)
	v2052 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 494, 1))))
	v2053 = int32(3)
	v2055 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 495, 1))))
	if base.B2i32(v2052 == v2053)&base.B2i32(base.Ui32(v2053) < base.Ui32(v2055)) == v2051 {
		v2218 = v2051
		goto L280
	} else {
		goto L505
	}
L505:
	;
	if v1918 != int32(90) {
		v2437 = v2037
		v2444 = v1308
		goto L1
	} else {
		goto L506
	}
L506:
	;
	v2218 = v2051
	goto L280
L507:
	;
	v2437 = int32(-311)
	v2444 = v1308
	goto L1
L508:
	;
	v2437 = v2068
	v2444 = v1308
	goto L1
L509:
	;
	goto L282
L510:
	;
	if v2087 != 0 {
		v2437 = v2087
		v2444 = v1308
		goto L1
	} else {
		goto L511
	}
L511:
	;
	v2089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 120, 4)))
	v2092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	if v2092&int32(768) == int32(256) {
		goto L512
	} else {
		goto L513
	}
L512:
	;
	v2097 = int32(15921421)
	goto L514
L513:
	;
	v2097 = int32(15921416)
	goto L514
L514:
	;
	v2098 = int32(0)
	v2101 = m.G0
	v2103 = v2101 - int32(144)
	m.G0 = v2103
	if v1299 == v2098 {
		goto L517
	} else {
		goto L518
	}
L515:
	;
	if v2192 != 0 {
		v2437 = v2192
		v2444 = v1308
		goto L1
	} else {
		goto L546
	}
L516:
	;
	m.G0 = v2103 + int32(144)
	goto L515
L517:
	;
	v2192 = int32(-173)
	goto L516
L518:
	;
	goto L519
L519:
	;
	v2108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	if v2108&int32(524288) != 0 {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	v2111 = F_BuildTlsFinished(m, v1299, v2089, v2097)
	mBase = m.M
	v2112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	v2113 = v2111
	v2114 = v2112
	goto L522
L521:
	;
	v2113 = v2098
	v2114 = v2108
	goto L522
L522:
	;
	if v2114&int32(524288) != 0 {
		v2192 = v2113
		goto L516
	} else {
		goto L523
	}
L523:
	;
	base.MemoryFill(m, v2103, int32(0), int32(96))
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 120, 4)))
	v2123 = F_wc_Md5Copy(m, v2120+int32(460), v2103)
	mBase = m.M
	if v2123 != 0 {
		v2192 = v2123
		goto L516
	} else {
		goto L524
	}
L524:
	;
	v2125 = F_wc_Md5Update(m, v2103, v2097, int32(4))
	mBase = m.M
	if v2125 != 0 {
		v2192 = v2125
		goto L516
	} else {
		goto L525
	}
L525:
	;
	v2126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v2130 = F_wc_Md5Update(m, v2103, v2126+int32(165), int32(48))
	mBase = m.M
	if v2130 != 0 {
		v2192 = v2130
		goto L516
	} else {
		goto L526
	}
L526:
	;
	v2133 = F_wc_Md5Update(m, v2103, int32(15921440), int32(48))
	mBase = m.M
	if v2133 != 0 {
		v2192 = v2133
		goto L516
	} else {
		goto L527
	}
L527:
	;
	v2136 = F_wc_Md5Final(m, v2103, v2103+int32(112))
	mBase = m.M
	if v2136 != 0 {
		v2192 = v2136
		goto L516
	} else {
		goto L528
	}
L528:
	;
	v2137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 144, 4)))
	v2138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 4484, 4)))
	v2139 = F_wc_InitMd5_ex(m, v2103, v2137, v2138)
	mBase = m.M
	if v2139 != 0 {
		v2192 = v2139
		goto L516
	} else {
		goto L529
	}
L529:
	;
	v2140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v2144 = F_wc_Md5Update(m, v2103, v2140+int32(165), int32(48))
	mBase = m.M
	if v2144 != 0 {
		v2192 = v2144
		goto L516
	} else {
		goto L530
	}
L530:
	;
	v2147 = F_wc_Md5Update(m, v2103, int32(15921488), int32(48))
	mBase = m.M
	if v2147 != 0 {
		v2192 = v2147
		goto L516
	} else {
		goto L531
	}
L531:
	;
	v2151 = F_wc_Md5Update(m, v2103, v2103+int32(112), int32(16))
	mBase = m.M
	if v2151 != 0 {
		goto L532
	} else {
		goto L533
	}
L532:
	;
	v2192 = v2151
	goto L516
L533:
	;
	goto L534
L534:
	;
	v2152 = F_wc_Md5Final(m, v2103, v2089)
	mBase = m.M
	if v2152 != 0 {
		v2192 = v2152
		goto L516
	} else {
		goto L535
	}
L535:
	;
	base.MemoryFill(m, v2103, int32(0), int32(100))
	v2156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 120, 4)))
	v2159 = F_wc_ShaCopy(m, v2156+int32(360), v2103)
	mBase = m.M
	if v2159 != 0 {
		v2192 = v2159
		goto L516
	} else {
		goto L536
	}
L536:
	;
	v2161 = F_wc_ShaUpdate(m, v2103, v2097, int32(4))
	mBase = m.M
	if v2161 != 0 {
		v2192 = v2161
		goto L516
	} else {
		goto L537
	}
L537:
	;
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v2166 = F_wc_ShaUpdate(m, v2103, v2162+int32(165), int32(48))
	mBase = m.M
	if v2166 != 0 {
		v2192 = v2166
		goto L516
	} else {
		goto L538
	}
L538:
	;
	v2169 = F_wc_ShaUpdate(m, v2103, int32(15921440), int32(40))
	mBase = m.M
	if v2169 != 0 {
		v2192 = v2169
		goto L516
	} else {
		goto L539
	}
L539:
	;
	v2172 = F_wc_ShaFinal(m, v2103, v2103+int32(112))
	mBase = m.M
	if v2172 != 0 {
		v2192 = v2172
		goto L516
	} else {
		goto L540
	}
L540:
	;
	v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 144, 4)))
	v2174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 4484, 4)))
	v2175 = F_wc_InitSha_ex(m, v2103, v2173, v2174)
	mBase = m.M
	if v2175 != 0 {
		v2192 = v2175
		goto L516
	} else {
		goto L541
	}
L541:
	;
	v2176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 20, 4)))
	v2180 = F_wc_ShaUpdate(m, v2103, v2176+int32(165), int32(48))
	mBase = m.M
	if v2180 != 0 {
		v2191 = v2180
		goto L542
	} else {
		goto L543
	}
L542:
	;
	v2192 = v2191
	goto L516
L543:
	;
	v2183 = F_wc_ShaUpdate(m, v2103, int32(15921488), int32(40))
	mBase = m.M
	if v2183 != 0 {
		v2191 = v2183
		goto L542
	} else {
		goto L544
	}
L544:
	;
	v2187 = F_wc_ShaUpdate(m, v2103, v2103+int32(112), int32(20))
	mBase = m.M
	if v2187 != 0 {
		v2191 = v2187
		goto L542
	} else {
		goto L545
	}
L545:
	;
	v2190 = F_wc_ShaFinal(m, v2103, v2089+int32(16))
	mBase = m.M
	v2191 = v2190
	goto L542
L546:
	;
	v2218 = int32(0)
	goto L280
L547:
	;
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 804, 4)))
	if v2209&int32(4194304) != 0 {
		v2218 = v2206
		goto L280
	} else {
		goto L550
	}
L548:
	;
	goto L549
L549:
	;
	F_WOLFSSL_ERROR_LINE(m, v2200, int32(8421663), int32(23448), int32(8706883), int32(0))
	mBase = m.M
	v2217 = m.ExcPending
	if v2217 != 0 {
		goto L12
	} else {
		goto L551
	}
L550:
	;
	goto L549
L551:
	;
	v2437 = v2200
	v2444 = v1308
	goto L1
L552:
	;
	if v2218 != 0 {
		v2437 = v2218
		v2444 = v1308
		goto L1
	} else {
		goto L555
	}
L553:
	;
	goto L554
L554:
	;
	v2239 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 476, 2))))
	v2240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 480, 4)))
	if base.Ui32(v2239) <= base.Ui32(v2228-v2240) {
		v2256 = v2228
		goto L560
	} else {
		goto L561
	}
L555:
	;
	v2231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 264, 1))))
	if v2231 == int32(0) {
		goto L556
	} else {
		goto L557
	}
L556:
	;
	v2437 = int32(0)
	v2444 = v1308
	goto L1
L557:
	;
	goto L558
L558:
	;
	v2235 = int32(0)
	F_ShrinkInputBuffer(m, v1299, v2235)
	mBase = m.M
	v2238 = m.ExcPending
	if v2238 != 0 {
		goto L12
	} else {
		goto L559
	}
L559:
	;
	v2437 = v2235
	v2444 = v1308
	goto L1
L560:
	;
	if v2218 != 0 {
		goto L567
	} else {
		goto L568
	}
L561:
	;
	v2243 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 816, 1))) = uint8(v2243)
	v2245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 796, 1))))
	if v2245 == int32(0) {
		v2256 = v2228
		goto L560
	} else {
		goto L562
	}
L562:
	;
	v2248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 237, 1))))
	if v2248 == int32(0) {
		v2256 = v2228
		goto L560
	} else {
		goto L563
	}
L563:
	;
	v2251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 792, 4)))
	if base.Ui32(v2228) < base.Ui32(v2251) {
		goto L564
	} else {
		goto L565
	}
L564:
	;
	v2437 = int32(-313)
	v2444 = v1308
	goto L1
L565:
	;
	goto L566
L566:
	;
	v2254 = v2228 - v2251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 0, 4))) = v2254
	v2256 = v2254
	goto L560
L567:
	;
	if v2218 != int32(-441) {
		v55 = v1299
		v58 = v2218
		v64 = v1308
		v65 = v1309
		v66 = v1310
		v70 = v1314
		v73 = v1317
		goto L18
	} else {
		goto L570
	}
L568:
	;
	goto L569
L569:
	;
	v2260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 264, 1))))
	if v2260 == int32(0) {
		v55 = v1299
		v58 = v2218
		v64 = v1308
		v65 = v1309
		v66 = v1310
		v70 = v1314
		v73 = v1317
		goto L18
	} else {
		goto L571
	}
L570:
	;
	v2437 = v2218
	v2444 = v1308
	goto L1
L571:
	;
	v2263 = v2229 - v2256
	if int32(5) < v2263 {
		v55 = v1299
		v58 = v2218
		v64 = v1308
		v65 = v1309
		v66 = v1310
		v70 = v1314
		v73 = v1317
		goto L18
	} else {
		goto L572
	}
L572:
	;
	v2266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 316, 4)))
	if v2266 != 0 {
		v55 = v1299
		v58 = v2218
		v64 = v1308
		v65 = v1309
		v66 = v1310
		v70 = v1314
		v73 = v1317
		goto L18
	} else {
		goto L573
	}
L573:
	;
	v2267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	if int32(0) < v2263 {
		goto L574
	} else {
		goto L575
	}
L574:
	;
	if v2263 != 0 {
		goto L577
	} else {
		goto L578
	}
L575:
	;
	v2273 = v2267
	goto L576
L576:
	;
	v2274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 260, 4)))
	v2275 = base.AtomicFence(m)
	if v2273&int32(3) == int32(0) {
		v2324 = v2274
		v2325 = v2273
		goto L581
	} else {
		goto L582
	}
L577:
	;
	base.MemoryCopy(m, v1314, v2256+v2267, v2263)
	goto L579
L578:
	;
	goto L579
L579:
	;
	v2272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	v2273 = v2272
	goto L576
L580:
	;
	v2351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4)))
	if v2351 != 0 {
		goto L605
	} else {
		goto L606
	}
L581:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2324) {
		goto L596
	} else {
		goto L597
	}
L582:
	;
	if v2274 == int32(0) {
		goto L580
	} else {
		goto L583
	}
L583:
	;
	v2282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2273)), 0, 1))) = uint8(v2282)
	v2284 = int32(1)
	v2285 = v2274 - v2284
	v2287 = v2273 + v2284
	if v2287&int32(3) == v2282 {
		goto L584
	} else {
		goto L585
	}
L584:
	;
	v2324 = v2285
	v2325 = v2287
	goto L581
L585:
	;
	goto L586
L586:
	;
	if v2285 == int32(0) {
		goto L580
	} else {
		goto L587
	}
L587:
	;
	v2294 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2273)), 1, 1))) = uint8(v2294)
	v2296 = int32(2)
	v2297 = v2274 - v2296
	v2299 = v2273 + v2296
	if v2299&int32(3) == v2294 {
		goto L588
	} else {
		goto L589
	}
L588:
	;
	v2324 = v2297
	v2325 = v2299
	goto L581
L589:
	;
	goto L590
L590:
	;
	if v2297 == int32(0) {
		goto L580
	} else {
		goto L591
	}
L591:
	;
	v2306 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2273)), 2, 1))) = uint8(v2306)
	v2308 = int32(3)
	v2309 = v2274 - v2308
	v2311 = v2273 + v2308
	if v2311&v2308 == v2306 {
		goto L592
	} else {
		goto L593
	}
L592:
	;
	v2324 = v2309
	v2325 = v2311
	goto L581
L593:
	;
	goto L594
L594:
	;
	if v2309 == int32(0) {
		goto L580
	} else {
		goto L595
	}
L595:
	;
	v2318 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2273)), 3, 1))) = uint8(v2318)
	v2320 = int32(4)
	v2324 = v2274 - v2320
	v2325 = v2273 + v2320
	goto L581
L596:
	;
	v2331 = v2324 & int32(-4)
	if v2331 != 0 {
		goto L599
	} else {
		goto L600
	}
L597:
	;
	v2337 = v2324
	v2338 = v2325
	goto L598
L598:
	;
	if v2337 == int32(0) {
		goto L602
	} else {
		goto L603
	}
L599:
	;
	base.MemoryFill(m, v2325, int32(0), v2331)
	goto L601
L600:
	;
	goto L601
L601:
	;
	v2337 = v2324 & int32(3)
	v2338 = v2325 + v2331
	goto L598
L602:
	;
	v2346 = base.AtomicFence(m)
	goto L580
L603:
	;
	if v2337 == int32(0) {
		goto L602
	} else {
		goto L604
	}
L604:
	;
	base.MemoryFill(m, v2338, int32(0), v2337)
	goto L602
L605:
	;
	v2352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 265, 1))))
	F_wolfSSL_Free(m, v2351-v2352)
	mBase = m.M
	v2355 = m.ExcPending
	if v2355 != 0 {
		goto L12
	} else {
		goto L608
	}
L606:
	;
	goto L607
L607:
	;
	v2356 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 264, 2))) = uint16(v2356)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 248, 4))) = v1314
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 256, 8))) = int64(21474836480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 252, 4))) = v2263
	v55 = v1299
	v58 = v2218
	v64 = v1308
	v65 = v1309
	v66 = v1310
	v70 = v1314
	v73 = v1317
	goto L18
L608:
	;
	goto L607
L609:
	;
	v2389 = F_SendAlert(m, v55, int32(2), int32(20))
	mBase = m.M
	v2390 = m.ExcPending
	if v2390 != 0 {
		goto L12
	} else {
		goto L610
	}
L610:
	;
	v2437 = v2383
	v2444 = v64
	goto L1
L611:
	;
	F_WOLFSSL_ERROR_LINE(m, v2395, int32(8421663), int32(23157), int32(8706883), int32(0))
	mBase = m.M
	v2410 = m.ExcPending
	if v2410 != 0 {
		goto L12
	} else {
		goto L612
	}
L612:
	;
	v2437 = v2395
	v2444 = v64
	goto L1
L613:
	;
	v2432 = F_SendAlert_ex(m, v55, int32(2), int32(22))
	mBase = m.M
	v2433 = m.ExcPending
	if v2433 != 0 {
		goto L12
	} else {
		goto L618
	}
L614:
	;
	v2416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 440, 8))) = int64(0)
	v2419 = F_SendAlert_ex(m, v55, v2413, v2416)
	mBase = m.M
	v2420 = m.ExcPending
	if v2420 != 0 {
		goto L12
	} else {
		goto L615
	}
L615:
	;
	if v2419 == int32(0) {
		goto L613
	} else {
		goto L616
	}
L616:
	;
	v2423 = int32(-328)
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 444, 4)))
	if v2424 == int32(2) {
		v2437 = v2423
		v2444 = v64
		goto L1
	} else {
		goto L617
	}
L617:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 440, 8))) = int64(8589934614)
	v2437 = v2423
	v2444 = v64
	goto L1
L618:
	;
	v2437 = int32(-328)
	v2444 = v64
	goto L1
}
func F_partition_info_compare_column_values(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v73 int32
	_ = v73
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v73
L2:
	;
	v12 = l0
	v13 = l1
	v14 = v8 + int32(4)
	v16 = v9
	goto L5
L3:
	;
	goto L4
L4:
	;
	v73 = int32(0)
	goto L1
L5:
	;
	v18 = int32(16)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v18)), 0, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v18)), 0, 1))))
	if v23 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	v54 = int32(20)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v58 != 0 {
		v12 = v12 + v54
		v13 = v13 + v54
		v14 = v14 + int32(4)
		v16 = v58
		goto L5
	} else {
		goto L19
	}
L8:
	;
	if v31&int32(1) == int32(0) {
		v73 = v26
		goto L1
	} else {
		goto L18
	}
L9:
	;
	v26 = int32(-1)
	if v20&int32(1) != 0 {
		v73 = v26
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	return v20 ^ int32(1)
L12:
	;
	v29 = int32(17)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v29)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v29)), 0, 1))))
	if v34 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v35 = int32(1)
	if v31&v35 != 0 {
		v73 = v35
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 268, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32, int32) int32)(m, v16, v38, v39)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v42 != 0 {
		v73 = v42
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L7
L18:
	;
	goto L7
L19:
	;
	goto L6
}
func F_partition_info_list_part_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int64
	_ = v6
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	return base.B2i32(v6 < v5) - base.B2i32(v5 < v6)
}
func F_pk_bn_field_print_fp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v197 int64
	_ = v197
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v606 int32
	_ = v606
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(224)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4))) = v5
	if l3 == v5 {
		v606 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(224)
	return v606
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v17 == int32(0) {
		v606 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = v11 + int32(220)
	v23 = int32(0)
	v31 = m.G0
	v32 = int32(-98)
	if v17 == v23 {
		v306 = v32
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v325 != 0 {
		v606 = v5
		goto L1
	} else {
		goto L62
	}
L5:
	;
	v325 = v306
	goto L4
L6:
	;
	if v22 == int32(0) {
		v306 = v32
		goto L5
	} else {
		goto L7
	}
L7:
	;
	switch int32(6) {
	case 0:
		goto L8
	default:
		v306 = v32
		goto L5
	case 6:
		goto L9
	}
L8:
	;
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	switch v127 {
	case 0:
		goto L28
	case 1:
		v133 = int32(3)
		goto L26
	default:
		goto L27
	}
L9:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v39 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(3)
	v325 = int32(0)
	goto L4
L11:
	;
	goto L12
L12:
	;
	v55 = v39 << (uint(int32(5)) % 32)
	v57 = v39<<(uint(int32(2))%32) + v17 + int32(4)
	v58 = v39 + int32(1)
	goto L15
L13:
	;
	v110 = v99 + int32(3)
	v111 = int32(2)
	v115 = int32(1)
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v110>>(uint(v111)%32) + int32(base.Ui32(v110)>>(uint(v111)%32))&v115 + base.B2i32(v118 == v115) + v115
	v325 = int32(0)
	goto L4
L14:
	;
	if base.Ui32(v65) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v65 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v99 = int32(0)
	goto L13
L17:
	;
	v71 = v58 - int32(1)
	if int32(2) <= v71 {
		v55 = v55 - int32(32)
		v57 = v57 - int32(4)
		v58 = v71
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v99 = v55 - base.I32_clz(v65)
	goto L13
L20:
	;
	goto L21
L21:
	;
	if v65 < int32(0) {
		v99 = v55
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v82 = v55
	v86 = v65
	goto L23
L23:
	;
	v92 = int32(1)
	v93 = v82 - v92
	v95 = v86 << (uint(v92) % 32)
	if int32(0) <= v95 {
		v82 = v93
		v86 = v95
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v99 = v93
	goto L13
L25:
	;
	goto L24
L26:
	;
	v140 = v31 - (v133<<(uint(int32(2))%32)+int32(15))&int32(1048560)
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(v141) <= base.Ui32(int32(513)) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v133 = v127 + int32(2)
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(2)
	v325 = int32(0)
	goto L4
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 2, 2))) = uint16(v141)
	if v141 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v141) < base.Ui32(int32(514)) {
		goto L59
	} else {
		goto L60
	}
L32:
	;
	v283 = int32(1)
	if v279 == v283 {
		goto L56
	} else {
		goto L57
	}
L33:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	v278 = v23
	v279 = v149
	goto L32
L34:
	;
	goto L35
L35:
	;
	v153 = v141 << (uint(int32(2)) % 32) & int32(65532)
	if v153 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v154 = int32(8)
	base.MemoryCopy(m, v140+v154, v17+v154, v153)
	goto L38
L37:
	;
	goto L38
L38:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))) = uint16(v141)
	v161 = v140 + int32(4)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v162)
	v167 = v141
	v171 = v23
	goto L39
L39:
	;
	v176 = v167 & int32(65535)
	v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 2, 2))))
	if base.Ui32(v176) <= base.Ui32(v177) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v278 = v268
	v279 = v162
	goto L32
L41:
	;
	v186 = v176 + int32(1)
	v188 = v161 + v176<<(uint(int32(2))%32)
	v189 = int32(0)
	goto L44
L42:
	;
	v259 = v167
	goto L43
L43:
	;
	v268 = v171 + int32(1)
	if v259&int32(65535) != 0 {
		v167 = v259
		v171 = v268
		goto L39
	} else {
		goto L55
	}
L44:
	;
	v197 = int64(32)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v206 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v189)<<(uint(v197)%64)|base.I64_extend_i32_u(v199))*int64(429496729)) >> (uint(v197) % 64)))
	v209 = v206*int32(-10) + v199
	v210 = int32(10)
	v211 = base.I32_div_u_s(v209, v210)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v211 + v206
	v219 = int32(1)
	v220 = v186 - v219
	if base.Ui32(v219) < base.Ui32(v220) {
		v186 = v220
		v188 = v188 - int32(4)
		v189 = v209 - v211*v210
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))))
	if v223 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L45
L47:
	;
	v278 = v171 + int32(1)
	v279 = v162
	goto L32
L48:
	;
	goto L49
L49:
	;
	v232 = v161 + v223<<(uint(int32(2))%32)
	v234 = v223
	goto L51
L50:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))) = uint16(v253)
	v259 = v253
	goto L43
L51:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v242 != 0 {
		v253 = v234
		goto L50
	} else {
		goto L53
	}
L52:
	;
	v253 = int32(0)
	goto L50
L53:
	;
	if base.B2i32(v234 < int32(2)) == int32(0) {
		v232 = v232 - int32(4)
		v234 = v234 - int32(1)
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	goto L40
L56:
	;
	v286 = int32(2)
	goto L58
L57:
	;
	v286 = v283
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v286 + v278
	goto L31
L59:
	;
	v302 = int32(0)
	goto L61
L60:
	;
	v302 = int32(-98)
	goto L61
L61:
	;
	v306 = v302
	goto L5
L62:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 220, 4)))
	v327 = F_wolfSSL_Malloc(m, v326)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	return int32(0)
L64:
	;
	if v327 == int32(0) {
		v606 = v5
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v336 = int32(-98)
	if v333 == int32(0) {
		v345 = v336
		goto L68
	} else {
		goto L69
	}
L66:
	;
	F_wolfSSL_Free(m, v327)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L63
	} else {
		goto L143
	}
L67:
	;
	if v347 != 0 {
		v596 = v5
		goto L66
	} else {
		goto L73
	}
L68:
	;
	v347 = v345
	goto L67
L69:
	;
	if v327 == int32(0) {
		v345 = v336
		goto L68
	} else {
		goto L70
	}
L70:
	;
	switch int32(6) {
	case 0:
		goto L71
	default:
		v345 = v336
		goto L68
	case 6:
		goto L72
	}
L71:
	;
	v344 = F_sp_todecimal(m, v333, v327)
	mBase = m.M
	v345 = v344
	goto L68
L72:
	;
	v343 = F_sp_tohex(m, v333, v327)
	mBase = m.M
	v347 = v343
	goto L67
L73:
	;
	if l1 <= int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 144, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4))) = int32(8953159)
	v393 = F_fprintf(m, l0, int32(8505395), v11+int32(144))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L63
	} else {
		goto L86
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 208, 4))) = l2
	v354 = F_fprintf(m, l0, int32(8947021), v11+int32(208))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L63
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 196, 4))) = int32(8953159)
	v364 = F_fprintf(m, l0, int32(8505395), v11+int32(192))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L63
	} else {
		goto L80
	}
L78:
	;
	if int32(0) <= v354 {
		goto L74
	} else {
		goto L79
	}
L79:
	;
	v596 = v5
	goto L66
L80:
	;
	if v364 < int32(0) {
		v596 = v5
		goto L66
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4))) = l2
	v372 = F_fprintf(m, l0, int32(8947021), v11+int32(176))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L63
	} else {
		goto L82
	}
L82:
	;
	if v372 < int32(0) {
		v596 = v5
		goto L66
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = int32(8953159)
	v382 = F_fprintf(m, l0, int32(8505395), v11+int32(160))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L63
	} else {
		goto L84
	}
L84:
	;
	if v382 < int32(0) {
		v596 = v5
		goto L66
	} else {
		goto L85
	}
L85:
	;
	goto L74
L86:
	;
	if v393 < int32(0) {
		v596 = v5
		goto L66
	} else {
		goto L87
	}
L87:
	;
	v397 = int32(0)
	v398 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	if v398 == v397 {
		v422 = v397
		goto L88
	} else {
		goto L89
	}
L88:
	;
	if l1 <= int32(0) {
		goto L96
	} else {
		goto L97
	}
L89:
	;
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 1, 1))))
	if v401 == int32(0) {
		v422 = v397
		goto L88
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v398
	v408 = F_fprintf(m, l0, int32(8707558), v11+int32(128))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L63
	} else {
		goto L91
	}
L91:
	;
	if v408 < int32(0) {
		v596 = v5
		goto L66
	} else {
		goto L92
	}
L92:
	;
	v412 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 112, 4))) = v412
	v418 = F_fprintf(m, l0, int32(8707558), v11+int32(112))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L63
	} else {
		goto L93
	}
L93:
	;
	if v418 < int32(0) {
		v596 = v5
		goto L66
	} else {
		goto L94
	}
L94:
	;
	v422 = int32(2)
	goto L88
L95:
	;
	v583 = int32(0)
	v586 = F_fprintf(m, l0, int32(8953108), v583)
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L63
	} else {
		goto L139
	}
L96:
	;
	v428 = v422
	v431 = v422 + v327
	goto L99
L97:
	;
	goto L98
L98:
	;
	v499 = v422
	v502 = v422 + v327
	goto L118
L99:
	;
	v435 = base.I32_rem_u_s(v428, int32(30))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
	if v436 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v578 = v446
	goto L95
L101:
	;
	v578 = int32(1)
	goto L95
L102:
	;
	goto L103
L103:
	;
	v440 = int32(1)
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+v440)), 0, 1))))
	if v443 == int32(0) {
		v578 = v440
		goto L95
	} else {
		goto L104
	}
L104:
	;
	v446 = int32(0)
	v449 = F_fprintf(m, l0, int32(8809481), v446)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L63
	} else {
		goto L105
	}
L105:
	;
	if v449 < int32(0) {
		v578 = v446
		goto L95
	} else {
		goto L106
	}
L106:
	;
	if v435 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v457 = F_fprintf(m, l0, int32(8953108), int32(0))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L63
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v472 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v472
	v477 = F_fprintf(m, l0, int32(8707558), v11+int32(80))
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L63
	} else {
		goto L114
	}
L110:
	;
	if v457 < int32(0) {
		v578 = v446
		goto L95
	} else {
		goto L111
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4))) = int32(8953159)
	v468 = F_fprintf(m, l0, int32(8505395), v11+int32(96))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L63
	} else {
		goto L112
	}
L112:
	;
	if v468 < int32(0) {
		v578 = v446
		goto L95
	} else {
		goto L113
	}
L113:
	;
	goto L109
L114:
	;
	if v477 < int32(0) {
		v578 = v446
		goto L95
	} else {
		goto L115
	}
L115:
	;
	v483 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+int32(1))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v483
	v485 = int32(2)
	v492 = F_fprintf(m, l0, int32(8707558), v11-int32(-64))
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L63
	} else {
		goto L116
	}
L116:
	;
	if int32(0) <= v492 {
		v428 = v428 + v485
		v431 = v431 + v485
		goto L99
	} else {
		goto L117
	}
L117:
	;
	goto L100
L118:
	;
	v506 = base.I32_rem_u_s(v499, int32(30))
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))))
	if v507 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v578 = v517
	goto L95
L120:
	;
	v578 = int32(1)
	goto L95
L121:
	;
	goto L122
L122:
	;
	v511 = int32(1)
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502+v511)), 0, 1))))
	if v514 == int32(0) {
		v578 = v511
		goto L95
	} else {
		goto L123
	}
L123:
	;
	v517 = int32(0)
	v520 = F_fprintf(m, l0, int32(8809481), v517)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L63
	} else {
		goto L124
	}
L124:
	;
	if v520 < int32(0) {
		v578 = v517
		goto L95
	} else {
		goto L125
	}
L125:
	;
	if v506 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v528 = F_fprintf(m, l0, int32(8953108), int32(0))
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L63
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v553 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v553
	v558 = F_fprintf(m, l0, int32(8707558), v11+int32(16))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L63
	} else {
		goto L135
	}
L129:
	;
	if v528 < int32(0) {
		v578 = v517
		goto L95
	} else {
		goto L130
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = int32(8953159)
	v538 = F_fprintf(m, l0, int32(8505395), v11+int32(48))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L63
	} else {
		goto L131
	}
L131:
	;
	if v538 < int32(0) {
		v578 = v517
		goto L95
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = int32(8953159)
	v549 = F_fprintf(m, l0, int32(8505395), v11+int32(32))
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L63
	} else {
		goto L133
	}
L133:
	;
	if v549 < int32(0) {
		v578 = v517
		goto L95
	} else {
		goto L134
	}
L134:
	;
	goto L128
L135:
	;
	if v558 < int32(0) {
		v578 = v517
		goto L95
	} else {
		goto L136
	}
L136:
	;
	v564 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502+int32(1))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v564
	v566 = int32(2)
	v571 = F_fprintf(m, l0, int32(8707558), v11)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L63
	} else {
		goto L137
	}
L137:
	;
	if int32(0) <= v571 {
		v499 = v499 + v566
		v502 = v502 + v566
		goto L118
	} else {
		goto L138
	}
L138:
	;
	goto L119
L139:
	;
	if int32(0) <= v586 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v590 = v578
	goto L142
L141:
	;
	v590 = v583
	goto L142
L142:
	;
	v596 = v590
	goto L66
L143:
	;
	v606 = v596
	goto L1
}
func F_prepare_table_for_close(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 352, 8)))
	if l1 <= v6 {
		v16 = v5
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 8))) = v18
		v21, v21__h, v25, v25__h, v29, v29__h = base.Simd_p_fx799(m, v16, v17)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 992, 1))))
		if v33 != v34 {
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))))
			if v36 != 0 {
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v39)
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 992, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))) = uint8(v41)
				if v41 == v39 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1484, 4))) = int32(2)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 8))) = v49
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v53
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					F__ma_reset_history(m, v55)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return
					} else {
						v58 = int32(80)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v32 + v58
						v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 8))) = v61
						v64, v64__h, v68, v68__h, v72, v72__h = base.Simd_p_fx800(m, v32, v58)
						F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v32)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return
						} else {
							v80 = v32 + int32(1388)
							F_pagecache_file_set_null_hooks(m, v80)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4))) = int32(1212)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4))) = v32
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4))) = int32(1213)
							v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1529, 1))))
							if v87 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = int32(1214)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1215)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1285)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1356, 4)))
								if v96&int32(2048) != 0 {
									v99 = int32(1286)
								} else {
									v99 = int32(1261)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = v99
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
								if v101 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4))) = int32(1262)
								}
							}
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 956, 1))))
							if v106&int32(1) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4))) = int32(1240)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = int32(1244)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1245)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4))) = int32(1243)
							} else {
							}
							v118 = v32 + int32(1880)
							F_pagecache_file_set_null_hooks(m, v118)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(1212)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 4))) = v32
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4))) = int32(1213)
							v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1529, 1))))
							if v125 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = int32(1214)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(1215)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(1216)
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1356, 4)))
								if v134&int32(2048) != 0 {
									v137 = int32(1217)
								} else {
									v137 = int32(1218)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = v137
								v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
								if v139 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(1219)
								} else {
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						}
					}
				}
			} else {
				v37 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				return
			}
		} else {
			v37 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v37)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			return
		}
	} else {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2120, 8)))
		if l1 <= v8 {
			v16 = v5
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 8))) = v18
			v21, v21__h, v25, v25__h, v29, v29__h = base.Simd_p_fx799(m, v16, v17)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 992, 1))))
			if v33 != v34 {
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))))
				if v36 != 0 {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v39)
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 992, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))) = uint8(v41)
					if v41 == v39 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1484, 4))) = int32(2)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 8))) = v49
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v53
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						F__ma_reset_history(m, v55)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return
						} else {
							v58 = int32(80)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v32 + v58
							v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 8))) = v61
							v64, v64__h, v68, v68__h, v72, v72__h = base.Simd_p_fx800(m, v32, v58)
							F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v32)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return
							} else {
								v80 = v32 + int32(1388)
								F_pagecache_file_set_null_hooks(m, v80)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4))) = int32(1212)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4))) = v32
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4))) = int32(1213)
								v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1529, 1))))
								if v87 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = int32(1214)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1215)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1285)
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1356, 4)))
									if v96&int32(2048) != 0 {
										v99 = int32(1286)
									} else {
										v99 = int32(1261)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = v99
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
									if v101 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4))) = int32(1262)
									}
								}
								v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 956, 1))))
								if v106&int32(1) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4))) = int32(1240)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = int32(1244)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1245)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4))) = int32(1243)
								} else {
								}
								v118 = v32 + int32(1880)
								F_pagecache_file_set_null_hooks(m, v118)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(1212)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 4))) = v32
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4))) = int32(1213)
								v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1529, 1))))
								if v125 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = int32(1214)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(1215)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(1216)
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1356, 4)))
									if v134&int32(2048) != 0 {
										v137 = int32(1217)
									} else {
										v137 = int32(1218)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = v137
									v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
									if v139 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(1219)
									} else {
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
								return
							}
						}
					}
				} else {
					v37 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v37)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			} else {
				v37 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				return
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 352, 8))) = l1
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1396, 4)))
			v13 = F__ma_state_info_write_sub(m, v11, v5, int32(1))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v16 = v15
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 8))) = v18
				v21, v21__h, v25, v25__h, v29, v29__h = base.Simd_p_fx799(m, v16, v17)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 992, 1))))
				if v33 != v34 {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))))
					if v36 != 0 {
						v39 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v39)
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 992, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))) = uint8(v41)
						if v41 == v39 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1484, 4))) = int32(2)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 8))) = v49
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v53
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							F__ma_reset_history(m, v55)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return
							} else {
								v58 = int32(80)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v32 + v58
								v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 8))) = v61
								v64, v64__h, v68, v68__h, v72, v72__h = base.Simd_p_fx800(m, v32, v58)
								F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v32)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return
								} else {
									v80 = v32 + int32(1388)
									F_pagecache_file_set_null_hooks(m, v80)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4))) = int32(1212)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4))) = v32
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4))) = int32(1213)
									v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1529, 1))))
									if v87 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = int32(1214)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1215)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1285)
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1356, 4)))
										if v96&int32(2048) != 0 {
											v99 = int32(1286)
										} else {
											v99 = int32(1261)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = v99
										v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
										if v101 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4))) = int32(1262)
										}
									}
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 956, 1))))
									if v106&int32(1) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4))) = int32(1240)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = int32(1244)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = int32(1245)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4))) = int32(1243)
									} else {
									}
									v118 = v32 + int32(1880)
									F_pagecache_file_set_null_hooks(m, v118)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(1212)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 32, 4))) = v32
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4))) = int32(1213)
									v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1529, 1))))
									if v125 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = int32(1214)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(1215)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(1216)
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1356, 4)))
										if v134&int32(2048) != 0 {
											v137 = int32(1217)
										} else {
											v137 = int32(1218)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = v137
										v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1543, 1))))
										if v139 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(1219)
										} else {
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
									return
								}
							}
						}
					} else {
						v37 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v37)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						return
					}
				} else {
					v37 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v37)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					return
				}
			}
		}
	}
}
func F_process_str_arg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	v9 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v20 = base.I32_wrap_i64(l3)
	if l3 < int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = v9 - v20
	goto L3
L2:
	;
	v24 = v20
	goto L3
L3:
	;
	if l5 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = l5
	goto L6
L5:
	;
	v26 = int32(8877547)
	goto L6
L6:
	;
	v27 = l2 - l1
	v29 = v27 + int32(1)
	if l7 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 92, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v26, v26+v63, l4, v17+int32(8))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L43
	} else {
		goto L44
	}
L8:
	;
	v31 = l4 + int32(1)
	v34 = F_memchr(m, v26, int32(0), v31)
	mBase = m.M
	if v34 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	v54 = F_memchr(m, v26, int32(0), l4)
	mBase = m.M
	if v54 != 0 {
		goto L34
	} else {
		goto L35
	}
L11:
	;
	if base.Ui32(v36) < base.Ui32(l4) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v36 = v34 - v26
	goto L14
L13:
	;
	v36 = v31
	goto L14
L14:
	;
	goto L11
L15:
	;
	v38 = v36
	goto L17
L16:
	;
	v38 = l4
	goto L17
L17:
	;
	v39 = base.B2i32(base.Ui32(v38) < base.Ui32(v29))
	if base.Ui32(v38) < base.Ui32(v29) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v40 = v24
	goto L20
L19:
	;
	v40 = v27
	goto L20
L20:
	;
	if base.Ui32(v38) < base.Ui32(v29) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v41 = v38
	goto L23
L22:
	;
	v41 = v27
	goto L23
L23:
	;
	if base.Ui32(v36) <= base.Ui32(v41) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v61 = v9
	v62 = v40
	v63 = v41
	goto L7
L25:
	;
	goto L26
L26:
	;
	v44 = v41 - int32(3)
	if base.Ui32(v44) <= base.Ui32(v41) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v47 = v44
	goto L29
L28:
	;
	v47 = int32(0)
	goto L29
L29:
	;
	v48 = int32(3)
	if base.Ui32(v48) <= base.Ui32(v41) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v51 = v48
	goto L32
L31:
	;
	v51 = v41
	goto L32
L32:
	;
	v61 = v51
	v62 = v40
	v63 = v47
	goto L7
L33:
	;
	v57 = base.B2i32(base.Ui32(v56) < base.Ui32(v29))
	if base.Ui32(v56) < base.Ui32(v29) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v56 = v54 - v26
	goto L36
L35:
	;
	v56 = l4
	goto L36
L36:
	;
	goto L33
L37:
	;
	v58 = v56
	goto L39
L38:
	;
	v58 = v27
	goto L39
L39:
	;
	if base.Ui32(v56) < base.Ui32(v29) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v59 = v24
	goto L42
L41:
	;
	v59 = v27
	goto L42
L42:
	;
	v61 = v9
	v62 = v59
	v63 = v58
	goto L7
L43:
	;
	return int32(0)
L44:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v75 = v74 - v26
	v76 = v75 + v61
	if l6 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if int64(0) <= l3 {
		v259 = v238
		goto L106
	} else {
		goto L107
	}
L46:
	;
	if base.Ui32(v27) <= base.Ui32(v76) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	if l3 < int64(0) {
		v202 = l1
		goto L79
	} else {
		goto L80
	}
L49:
	;
	v237 = v181 - l1
	v238 = v181
	v241 = int32(0)
	goto L45
L50:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v174)
	v181 = l1
	goto L49
L51:
	;
	v78 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v78)
	v81 = l1 + int32(1)
	if v76 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v82 = v26 + v76
	v88 = v26
	v92 = v81
	goto L55
L53:
	;
	v150 = v81
	goto L54
L54:
	;
	v156 = v150 + int32(1)
	if base.Ui32(l2) <= base.Ui32(v156) {
		goto L50
	} else {
		goto L78
	}
L55:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 88, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32, int32) int32)(m, l0, v88, v82)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L43
	} else {
		goto L58
	}
L56:
	;
	v150 = v135
	goto L54
L57:
	;
	if int32(1) < v100 {
		goto L66
	} else {
		goto L67
	}
L58:
	;
	v103 = base.B2i32(int32(1) < v100)
	if int32(1) < v100 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v113 = v92
	goto L57
L60:
	;
	goto L61
L61:
	;
	if v97&int32(255) != int32(96) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v113 = v92
	goto L57
L63:
	;
	goto L64
L64:
	;
	v109 = v92 + int32(1)
	if base.Ui32(l2) <= base.Ui32(v109) {
		goto L50
	} else {
		goto L65
	}
L65:
	;
	v111 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v111)
	v113 = v109
	goto L57
L66:
	;
	v115 = v100
	goto L68
L67:
	;
	v115 = int32(1)
	goto L68
L68:
	;
	if base.Ui32(l2) <= base.Ui32(v113+v115) {
		goto L50
	} else {
		goto L69
	}
L69:
	;
	if v115 == int32(0) {
		v135 = v113
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v139 = v115 + v88
	if base.Ui32(v139) < base.Ui32(v82) {
		v88 = v139
		v92 = v135
		goto L55
	} else {
		goto L77
	}
L71:
	;
	goto L70
L72:
	;
	v121 = v113
	v122 = v88
	v123 = v115
	goto L73
L73:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v125)
	if v125 == int32(0) {
		v135 = v121
		goto L71
	} else {
		goto L75
	}
L74:
	;
	v135 = v130
	goto L71
L75:
	;
	v129 = int32(1)
	v130 = v121 + v129
	v134 = v123 - v129
	if v134 != 0 {
		v121 = v130
		v122 = v122 + v129
		v123 = v134
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	goto L56
L78:
	;
	v158 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v158)
	v181 = v156
	goto L49
L79:
	;
	if v75 == int32(0) {
		v220 = v202
		goto L90
	} else {
		goto L91
	}
L80:
	;
	if base.Ui32(v62) <= base.Ui32(v76) {
		v202 = l1
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v195 = v62 - v76
	if v195 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v202 = v199
	goto L79
L83:
	;
	if v195 != 0 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v199 = l1
	goto L85
L85:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v200)
	goto L82
L86:
	;
	base.MemoryFill(m, l1, int32(32), v195)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v199 = l1 + v195
	goto L85
L89:
	;
	if v61 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L90:
	;
	goto L89
L91:
	;
	v206 = v202
	v207 = v26
	v208 = v75
	goto L92
L92:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))) = uint8(v210)
	if v210 == int32(0) {
		v220 = v206
		goto L90
	} else {
		goto L94
	}
L93:
	;
	v220 = v215
	goto L90
L94:
	;
	v214 = int32(1)
	v215 = v206 + v214
	v219 = v208 - v214
	if v219 != 0 {
		v206 = v215
		v207 = v207 + v214
		v208 = v219
		goto L92
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v237 = v75
	v238 = v220
	v241 = int32(0)
	goto L45
L97:
	;
	goto L98
L98:
	;
	if v61 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v237 = v75
	v238 = v230
	v241 = v61
	goto L45
L100:
	;
	if v61 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v230 = v220
	goto L102
L102:
	;
	v231 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v231)
	goto L99
L103:
	;
	base.MemoryFill(m, v220, int32(46), v61)
	goto L105
L104:
	;
	goto L105
L105:
	;
	v230 = v220 + v61
	goto L102
L106:
	;
	m.G0 = v17 + int32(16)
	return v259
L107:
	;
	v249 = v237 + v241
	if base.Ui32(v62) <= base.Ui32(v249) {
		v259 = v238
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v251 = v62 - v249
	if v251 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v259 = v255
	goto L106
L110:
	;
	if v251 != 0 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v255 = v238
	goto L112
L112:
	;
	v256 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v256)
	goto L109
L113:
	;
	base.MemoryFill(m, v238, int32(32), v251)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v255 = v238 + v251
	goto L112
}
func F_processblock_3(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v89 int32
	_ = v89
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v116 int32
	_ = v116
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v149 int32
	_ = v149
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var __phi163 int64
	_ = __phi163
	var v164 int32
	_ = v164
	var __phi164 int32
	_ = __phi164
	var v167 int64
	_ = v167
	var __phi167 int64
	_ = __phi167
	var v168 int64
	_ = v168
	var __phi168 int64
	_ = __phi168
	var v169 int64
	_ = v169
	var __phi169 int64
	_ = __phi169
	var v170 int64
	_ = v170
	var __phi170 int64
	_ = __phi170
	var v171 int64
	_ = v171
	var __phi171 int64
	_ = __phi171
	var v172 int64
	_ = v172
	var __phi172 int64
	_ = __phi172
	var v173 int64
	_ = v173
	var __phi173 int64
	_ = __phi173
	var v184 int64
	_ = v184
	var v187 int64
	_ = v187
	var v202 int64
	_ = v202
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	var v219 int32
	_ = v219
	v23 = m.G0
	v25 = v23 - int32(640)
	m.G0 = v25
	v30 = int32(0)
	for {
		v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v30)), 0, 8)))
		v52 = int64(56)
		v54 = int64(65280)
		v56 = int64(40)
		v59 = int64(16711680)
		v61 = int64(24)
		v63 = int64(4278190080)
		v65 = int64(8)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v25)), 0, 8))) = v51<<(uint(v52)%64) | v51&v54<<(uint(v56)%64) | (v51&v59<<(uint(v61)%64) | v51&v63<<(uint(v65)%64)) | (int64(base.Ui64(v51)>>(uint(v65)%64))&v63 | int64(base.Ui64(v51)>>(uint(v61)%64))&v59 | (int64(base.Ui64(v51)>>(uint(v56)%64))&v54 | int64(base.Ui64(v51)>>(uint(v52)%64))))
		v89 = v30 + int32(8)
		if v89 != int32(128) {
			v30 = v89
			continue
		} else {
			break
		}
		break
	}
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	v95 = int32(0)
	v98 = v93
	for {
		v116 = v95 + v25
		v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+int32(72))), 0, 8)))
		v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+int32(112))), 0, 8)))
		v135 = int32(8)
		v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v135)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+int32(128))), 0, 8))) = v121 + (base.I64_rotl(v124, int64(45)) ^ base.I64_rotl(v124, int64(3)) ^ int64(base.Ui64(v124)>>(uint(int64(6))%64))) + v98 + (base.I64_rotl(v137, int64(63)) ^ base.I64_rotl(v137, int64(56)) ^ int64(base.Ui64(v137)>>(uint(int64(7))%64)))
		v149 = v95 + v135
		if v149 != int32(512) {
			v95 = v149
			v98 = v137
			continue
		} else {
			break
		}
		break
	}
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	__phi163 = v159
	__phi164 = int32(0)
	__phi167 = v156
	__phi168 = v153
	__phi169 = v158
	__phi170 = v154
	__phi171 = v160
	__phi172 = v155
	__phi173 = v157
	v163 = __phi163
	v164 = __phi164
	v167 = __phi167
	v168 = __phi168
	v169 = __phi169
	v170 = __phi170
	v171 = __phi171
	v172 = __phi172
	v173 = __phi173
	for {
		v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v25)), 0, 8)))
		v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(16518448))), 0, 8)))
		v202 = v184 + (v187 + (v168 + (base.I64_rotl(v167, int64(50)) ^ base.I64_rotl(v167, int64(46)) ^ base.I64_rotl(v167, int64(23))) + ((v170^v172)&v167 ^ v170)))
		v216 = v202 + (v169&(v163|v171) | v171&v163 + (base.I64_rotl(v171, int64(36)) ^ base.I64_rotl(v171, int64(30)) ^ base.I64_rotl(v171, int64(25))))
		v217 = v202 + v173
		v219 = v164 + int32(8)
		if v219 != int32(640) {
			__phi163 = v171
			__phi164 = v219
			__phi167 = v217
			__phi168 = v170
			__phi169 = v163
			__phi170 = v172
			__phi171 = v216
			__phi172 = v167
			__phi173 = v169
			v163 = __phi163
			v164 = __phi164
			v167 = __phi167
			v168 = __phi168
			v169 = __phi169
			v170 = __phi170
			v171 = __phi171
			v172 = __phi172
			v173 = __phi173
			continue
		} else {
			break
		}
		break
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v170 + v153
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v172 + v154
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v167 + v155
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v217 + v156
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v169 + v157
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v163 + v158
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v171 + v159
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v216 + v160
	m.G0 = v25 + int32(640)
	return
}
