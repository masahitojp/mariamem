package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_BuildEccKeyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v347 int32
	_ = v347
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v480 int32
	_ = v480
	var v489 int32
	_ = v489
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(176)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v6
	v20 = int32(-173)
	if l0 == v6 {
		v518 = v20
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(176)
	return v518
L2:
	;
	if l1|l2 == int32(0) {
		v518 = v20
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v28 = int32(0)
	goto L6
L5:
	;
	v28 = l4
	goto L6
L6:
	;
	if v28 != 0 {
		v518 = v20
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v29 = int32(0)
	v30 = base.B2i32(l4 != v29)
	base.MemoryFill(m, v14+int32(16), v29, int32(160))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v36
	if l3 == v29 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	if l2 == int32(0) {
		v240 = v226
		goto L67
	} else {
		goto L68
	}
L9:
	;
	if l3 != 0 {
		goto L60
	} else {
		goto L61
	}
L10:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v170 == int32(0) {
		v518 = v20
		goto L1
	} else {
		goto L50
	}
L11:
	;
	v162 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 133, 1))) = uint8(v162)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 113, 1))) = uint8(v162)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 93, 1))) = uint8(v162)
	v203 = int32(0)
	v204 = v6
	goto L9
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = int32(0)
	v157 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v157)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 1))) = uint8(v157)
	if l4 != 0 {
		goto L10
	} else {
		goto L49
	}
L13:
	;
	v42 = v14 + int32(8)
	v50 = m.G0
	v52 = v50 - int32(272)
	m.G0 = v52
	goto L17
L14:
	;
	if v132 != 0 {
		goto L44
	} else {
		goto L45
	}
L15:
	;
	m.G0 = v52 + int32(272)
	goto L14
L16:
	;
	v132 = int32(-170)
	goto L15
L17:
	;
	if l0 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	if v42 == int32(0) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v58 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = int32(1)
	v65 = v59<<(uint(v60)%32) | v60
	goto L22
L21:
	;
	v65 = int32(133)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v65
	v132 = int32(-202)
	goto L15
L44:
	;
	if v132 == int32(-202) {
		goto L12
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v36
	v145 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v145
	v147 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(v147)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 1))) = uint8(v147)
	if l4 == v145 {
		goto L11
	} else {
		goto L48
	}
L47:
	;
	v225 = int32(0)
	v226 = v132
	v228 = v6
	v229 = v30
	goto L8
L48:
	;
	goto L10
L49:
	;
	goto L11
L50:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 40, 4)))
	if base.Ui32(v174) < base.Ui32(int32(128)) {
		v188 = int32(2)
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v189 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 133, 1))) = uint8(v189)
	v192 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = v192
	v195 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 1))) = uint8(v195)
	v197 = v174 + v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 4))) = v197
	if v197 < v192 {
		v225 = v192
		v226 = v197
		v228 = v197
		v229 = v30
		goto L8
	} else {
		goto L58
	}
L52:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v174) {
		v188 = int32(6)
		goto L51
	} else {
		goto L53
	}
L53:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v174) {
		v188 = int32(5)
		goto L51
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(v174) < base.Ui32(int32(256)) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v187 = int32(3)
	goto L57
L56:
	;
	v187 = int32(4)
	goto L57
L57:
	;
	v188 = v187
	goto L51
L58:
	;
	v203 = v189
	v204 = v197
	goto L9
L59:
	;
	v219 = F_SizeASN_Items(m, int32(15942176), v14+int32(16), int32(8), v14+int32(4))
	mBase = m.M
	v221 = base.B2i32(v219 == int32(0))
	if l1 != 0 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = int32(0)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v207
	goto L59
L61:
	;
	goto L62
L62:
	;
	v209 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 173, 1))) = uint8(v209)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 153, 1))) = uint8(v209)
	goto L59
L63:
	;
	v225 = v221
	v226 = v219
	v228 = v204
	v229 = v203
	goto L8
L64:
	;
	goto L65
L65:
	;
	if v219 != 0 {
		v225 = v221
		v226 = v219
		v228 = v204
		v229 = v203
		goto L8
	} else {
		goto L66
	}
L66:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v222
	v518 = int32(-202)
	goto L1
L67:
	;
	if l1 == int32(0) {
		v504 = v240
		goto L73
	} else {
		goto L74
	}
L68:
	;
	if v225 == int32(0) {
		v240 = v226
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v237) < base.Ui32(v236) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v239 = int32(-173)
	goto L72
L71:
	;
	v239 = int32(0)
	goto L72
L72:
	;
	v240 = v239
	goto L67
L73:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v504 != 0 {
		goto L142
	} else {
		goto L143
	}
L74:
	;
	if v240 != 0 {
		v504 = v240
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v247 = F_SetASN_Items(m, int32(15942176), v14+int32(16), int32(8), l1)
	mBase = m.M
	if v229 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v248 == int32(0) {
		v518 = v20
		goto L1
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	v363 = v14 + int32(12)
	v366 = int32(-173)
	if l0 == int32(0) {
		v393 = v366
		goto L103
	} else {
		goto L104
	}
L79:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 40, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
	if v252 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	v347 = v337 + v251
	if v347 < int32(0) {
		v518 = v347
		goto L1
	} else {
		goto L101
	}
L81:
	;
	v337 = v280 + int32(2)
	goto L80
L82:
	;
	if base.Ui32(v228) < base.Ui32(v251) {
		v518 = int32(-132)
		goto L1
	} else {
		goto L99
	}
L83:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v251) {
		v280 = int32(4)
		goto L89
	} else {
		goto L90
	}
L84:
	;
	if base.Ui32(v251) < base.Ui32(int32(128)) {
		v337 = int32(2)
		goto L80
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v259 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))) = uint8(v259)
	v262 = v252 + int32(1)
	if base.Ui32(int32(127)) < base.Ui32(v251) {
		v268 = v262
		goto L83
	} else {
		goto L88
	}
L87:
	;
	v268 = int32(0)
	goto L83
L88:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))) = uint8(v251)
	v316 = int32(2)
	goto L82
L89:
	;
	if v252 == int32(0) {
		goto L81
	} else {
		goto L95
	}
L90:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v251) {
		v280 = int32(3)
		goto L89
	} else {
		goto L91
	}
L91:
	;
	if base.Ui32(v251) < base.Ui32(int32(256)) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v279 = int32(1)
	goto L94
L93:
	;
	v279 = int32(2)
	goto L94
L94:
	;
	v280 = v279
	goto L89
L95:
	;
	v284 = v280 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v284)
	v288 = int32(2)
	v294 = v280
	goto L96
L96:
	;
	v299 = int32(1)
	v301 = int32(255)
	v307 = int32(base.Ui32(v251) >> (uint(v294&v301<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v268-v299)), 0, 1))) = uint8(v307)
	v310 = v288 + v299
	v312 = v294 - v299
	if v312&v301 != 0 {
		v288 = v310
		v294 = v312
		goto L96
	} else {
		goto L98
	}
L97:
	;
	v316 = v310
	goto L82
L98:
	;
	goto L97
L99:
	;
	if v251 == int32(0) {
		v337 = v316
		goto L80
	} else {
		goto L100
	}
L100:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 36, 4)))
	base.MemoryCopy(m, v316+v252, v332, v251)
	v337 = v316
	goto L80
L101:
	;
	goto L78
L102:
	;
	if l3 == int32(0) {
		v504 = v393
		goto L73
	} else {
		goto L110
	}
L103:
	;
	goto L102
L104:
	;
	if v361 == int32(0) {
		v393 = v366
		goto L103
	} else {
		goto L105
	}
L105:
	;
	if v363 == int32(0) {
		v393 = v366
		goto L103
	} else {
		goto L106
	}
L106:
	;
	v373 = int32(-170)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v374-int32(5)) < base.Ui32(int32(-6)) {
		v393 = v373
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v379 == int32(0) {
		v393 = v373
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v383&int32(-2) != int32(2) {
		v393 = int32(-173)
		goto L103
	} else {
		goto L109
	}
L109:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	v392 = F_wc_export_int(m, l0+int32(6208), v361, v363, v390, int32(2))
	mBase = m.M
	v393 = v392
	goto L103
L110:
	;
	if v393 != 0 {
		v504 = v393
		goto L73
	} else {
		goto L111
	}
L111:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4)))
	v399 = v14 + int32(8)
	v407 = m.G0
	v409 = v407 - int32(272)
	m.G0 = v409
	if v397 != 0 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v504 = v489
	goto L73
L113:
	;
	m.G0 = v409 + int32(272)
	goto L112
L114:
	;
	v425 = int32(-170)
	if v397 == int32(0) {
		v489 = v425
		goto L113
	} else {
		goto L121
	}
L115:
	;
	if l0 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	if v399 == int32(0) {
		goto L114
	} else {
		goto L117
	}
L117:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v415 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v417 = int32(1)
	v422 = v416<<(uint(v417)%32) | v417
	goto L120
L119:
	;
	v422 = int32(133)
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v422
	v489 = int32(-202)
	goto L113
L121:
	;
	if l0 == int32(0) {
		v489 = v425
		goto L113
	} else {
		goto L122
	}
L122:
	;
	if v399 == int32(0) {
		v489 = v425
		goto L113
	} else {
		goto L123
	}
L123:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v433 {
	case 0:
		goto L125
	default:
		goto L126
	case 3:
		v489 = int32(-246)
		goto L113
	}
L124:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	v443 = int32(1)
	v444 = v442 << (uint(v443) % 32)
	v446 = v444 | v443
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	if base.Ui32(v447) <= base.Ui32(v444) {
		goto L129
	} else {
		goto L130
	}
L125:
	;
	v489 = int32(-170)
	goto L113
L126:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v434-int32(5)) < base.Ui32(int32(-6)) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v439 != 0 {
		goto L124
	} else {
		goto L128
	}
L128:
	;
	goto L125
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v446
	v489 = int32(-132)
	goto L113
L130:
	;
	goto L131
L131:
	;
	v452 = l0 + int32(24)
	v453 = F_sp_unsigned_bin_size(m, v452)
	mBase = m.M
	v454 = int32(-132)
	v456 = l0 + int32(2084)
	v457 = F_sp_unsigned_bin_size(m, v456)
	mBase = m.M
	if base.Ui32(v442) < base.Ui32(v453) {
		v489 = v454
		goto L113
	} else {
		goto L132
	}
L132:
	;
	if base.Ui32(v442) < base.Ui32(v457) {
		v489 = v454
		goto L113
	} else {
		goto L133
	}
L133:
	;
	v460 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v460)
	base.MemoryFill(m, v409, int32(0), int32(257))
	v467 = F_sp_to_unsigned_bin(m, v452, v409+(v442-v453))
	mBase = m.M
	if v467 != 0 {
		v489 = v467
		goto L113
	} else {
		goto L134
	}
L134:
	;
	v469 = v397 + int32(1)
	v470 = int32(0)
	v471 = base.B2i32(v442 == v470)
	if v471 == v470 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	base.MemoryCopy(m, v469, v409, v442)
	goto L137
L136:
	;
	goto L137
L137:
	;
	base.MemoryFill(m, v409, int32(0), int32(257))
	v480 = F_sp_to_unsigned_bin(m, v456, v409+(v442-v457))
	mBase = m.M
	if v480 != 0 {
		v489 = v480
		goto L113
	} else {
		goto L138
	}
L138:
	;
	if v471 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	base.MemoryCopy(m, v469+v442, v409, v442)
	goto L141
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v446
	v489 = int32(0)
	goto L113
L142:
	;
	v510 = v504
	goto L144
L143:
	;
	v510 = v509
	goto L144
L144:
	;
	v518 = v510
	goto L1
}
func F_wc_CheckProbablePrime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v211 int64
	_ = v211
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v244 int64
	_ = v244
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v416 int64
	_ = v416
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v449 int64
	_ = v449
	var v450 int64
	_ = v450
	var v452 int64
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int64
	_ = v459
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v617 int64
	_ = v617
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v633 int32
	_ = v633
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v650 int64
	_ = v650
	var v651 int64
	_ = v651
	var v653 int64
	_ = v653
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int64
	_ = v660
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v684 int32
	_ = v684
	var v691 int32
	_ = v691
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v842 int32
	_ = v842
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v894 int32
	_ = v894
	var v902 int32
	_ = v902
	v10 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(6192)
	m.G0 = v15
	v17 = int32(-173)
	if l0 == v10 {
		v902 = v17
		m.G0 = v15 + int32(6192)
		return v902
	} else {
		if l1 == int32(0) {
			v902 = v17
			m.G0 = v15 + int32(6192)
			return v902
		} else {
			if l4 == int32(0) {
				v902 = v17
				m.G0 = v15 + int32(6192)
				return v902
			} else {
				if l5 == int32(0) {
					v902 = v17
					m.G0 = v15 + int32(6192)
					return v902
				} else {
					if l7 == int32(0) {
						v902 = v17
						m.G0 = v15 + int32(6192)
						return v902
					} else {
						if l3 != 0 {
							v29 = int32(0)
						} else {
							v29 = l2
						}
						if v29 != 0 {
							v902 = v17
							m.G0 = v15 + int32(6192)
							return v902
						} else {
							if l3 != 0 {
								v31 = l2
							} else {
								v31 = int32(1)
							}
							if v31 == int32(0) {
								v902 = v17
								m.G0 = v15 + int32(6192)
								return v902
							} else {
								v34 = int32(-251)
								v36 = v15 + int32(4128)
								v38 = v15 + int32(2064)
								if v36 != 0 {
									v42 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))) = uint16(v42)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v42
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))) = uint8(v42)
									v48 = int32(513)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 2))) = uint16(v48)
								} else {
								}
								if v38 != 0 {
									v50 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v50)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v50
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v50)
									v56 = int32(513)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v56)
								} else {
								}
								if v15 != 0 {
									v58 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v58)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v58
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v58)
									v64 = int32(513)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))) = uint16(v64)
								} else {
								}
								v92 = v15 + int32(4128)
								v99 = m.G0
								v101 = v99 - int32(16)
								v102 = int32(-98)
								if v92 == int32(0) {
									v285 = v102
								} else {
									if l1 != 0 {
										v106 = l0
									} else {
										v106 = int32(1)
									}
									if v106 == int32(0) {
										v285 = v102
									} else {
										v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 2))))
										if base.Ui32(v109<<(uint(int32(2))%32)) < base.Ui32(l1) {
											v285 = v102
										} else {
											v114 = l1 + int32(3)
											v116 = int32(base.Ui32(v114) >> (uint(int32(2)) % 32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))) = uint16(v116)
											v119 = l1 - int32(1)
											if base.Ui32(int32(4)) <= base.Ui32(l1) {
												v127 = v114
												v131 = v15 + int32(4136)
												for {
													v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v127-int32(7))), 0, 4)))
													v142 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32)) ^ base.I32_rotr(v136, v142)
													v148 = int32(4)
													v151 = v127 - v148
													if base.Ui32(int32(6)) < base.Ui32(v151) {
														v127 = v151
														v131 = v131 + v148
														continue
													} else {
														break
													}
													break
												}
												v161 = v151 - int32(4)
											} else {
												v161 = v119
											}
											v165 = int32(0)
											if v165 <= v161 {
												v169 = v15 + int32(4136)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v116<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
												switch v161 - int32(1) {
												case 0:
													v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v169-int32(2))), 0, 1))) = uint8(v187)
												case 1:
													v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v169-int32(3))), 0, 1))) = uint8(v182)
													v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v169-int32(2))), 0, 1))) = uint8(v187)
												default:
												}
												v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v119)), 0, 1))) = uint8(v190)
												v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
												v194 = v192
											} else {
												v194 = v116
											}
											v195 = int32(65535)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v195)
											v198 = v194 & v195
											if v198 == int32(0) {
												v278 = v165
											} else {
												if v194&int32(1) != 0 {
													v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))))
													v207 = v198 - int32(1)
													v211 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4136)+v207<<(uint(int32(2))%32))), 0, 4))))
													v217 = v203 & base.I32_wrap_i64(int64(base.Ui64(v211-int64(1))>>(uint(int64(32))%64)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v217)
													v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))))
													v221 = v207
													v222 = v219 + v194
												} else {
													v221 = v198
													v222 = v194
												}
												if v194&int32(65535) == int32(1) {
													v278 = v222
												} else {
													v227 = int32(2)
													v235 = v92 + v221<<(uint(v227)%32)
													v237 = v221 + v227
													v239 = v222
													for {
														v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))))
														v244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(4))), 0, 4))))
														v245 = int64(1)
														v247 = int64(32)
														v250 = v241 & base.I32_wrap_i64(int64(base.Ui64(v244-v245)>>(uint(v247)%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v250)
														v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))))
														v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))))
														v254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))))
														v260 = v253 & base.I32_wrap_i64(int64(base.Ui64(v254-v245)>>(uint(v247)%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v260)
														v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))))
														v266 = v264 + (v252 + v239)
														v267 = int32(2)
														v268 = v237 - v267
														if v267 < v268 {
															v235 = v235 - int32(8)
															v237 = v268
															v239 = v266
															continue
														} else {
															break
														}
														break
													}
													v278 = v266
												}
											}
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))) = uint16(v278)
											v285 = int32(0)
										}
									}
								}
								if l2 == int32(0) {
									v497 = v285
									v498 = v10
								} else {
									if v285 != 0 {
										v497 = v285
										v498 = v10
									} else {
										v293 = int32(0)
										v295 = v15 + int32(2064)
										v304 = m.G0
										v306 = v304 - int32(16)
										v307 = int32(-98)
										if v295 == v293 {
											v490 = v307
										} else {
											if l3 != 0 {
												v311 = l2
											} else {
												v311 = int32(1)
											}
											if v311 == int32(0) {
												v490 = v307
											} else {
												v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 2, 2))))
												if base.Ui32(v314<<(uint(int32(2))%32)) < base.Ui32(l3) {
													v490 = v307
												} else {
													v319 = l3 + int32(3)
													v321 = int32(base.Ui32(v319) >> (uint(int32(2)) % 32))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v321)
													v324 = l3 - int32(1)
													if base.Ui32(int32(4)) <= base.Ui32(l3) {
														v332 = v319
														v336 = v15 + int32(2072)
														for {
															v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v332-int32(7))), 0, 4)))
															v347 = int32(8)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = int32(base.Ui32((v341^base.I32_rotr(v341, int32(16)))&int32(-16711936))>>(uint(v347)%32)) ^ base.I32_rotr(v341, v347)
															v353 = int32(4)
															v356 = v332 - v353
															if base.Ui32(int32(6)) < base.Ui32(v356) {
																v332 = v356
																v336 = v336 + v353
																continue
															} else {
																break
															}
															break
														}
														v366 = v356 - int32(4)
													} else {
														v366 = v324
													}
													v370 = int32(0)
													if v370 <= v366 {
														v374 = v15 + int32(2072)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+v321<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
														switch v366 - int32(1) {
														case 0:
															v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v374-int32(2))), 0, 1))) = uint8(v392)
														case 1:
															v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v374-int32(3))), 0, 1))) = uint8(v387)
															v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v374-int32(2))), 0, 1))) = uint8(v392)
														default:
														}
														v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+v324)), 0, 1))) = uint8(v395)
														v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))))
														v399 = v397
													} else {
														v399 = v321
													}
													v400 = int32(65535)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))) = uint16(v400)
													v403 = v399 & v400
													if v403 == int32(0) {
														v483 = v370
													} else {
														if v399&int32(1) != 0 {
															v408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))))
															v412 = v403 - int32(1)
															v416 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(2072)+v412<<(uint(int32(2))%32))), 0, 4))))
															v422 = v408 & base.I32_wrap_i64(int64(base.Ui64(v416-int64(1))>>(uint(int64(32))%64)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))) = uint16(v422)
															v424 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))))
															v426 = v412
															v427 = v424 + v399
														} else {
															v426 = v403
															v427 = v399
														}
														if v399&int32(65535) == int32(1) {
															v483 = v427
														} else {
															v432 = int32(2)
															v440 = v295 + v426<<(uint(v432)%32)
															v442 = v426 + v432
															v444 = v427
															for {
																v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))))
																v449 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+int32(4))), 0, 4))))
																v450 = int64(1)
																v452 = int64(32)
																v455 = v446 & base.I32_wrap_i64(int64(base.Ui64(v449-v450)>>(uint(v452)%64)))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))) = uint16(v455)
																v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))))
																v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))))
																v459 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4))))
																v465 = v458 & base.I32_wrap_i64(int64(base.Ui64(v459-v450)>>(uint(v452)%64)))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))) = uint16(v465)
																v469 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 14, 2))))
																v471 = v469 + (v457 + v444)
																v472 = int32(2)
																v473 = v442 - v472
																if v472 < v473 {
																	v440 = v440 - int32(8)
																	v442 = v473
																	v444 = v471
																	continue
																} else {
																	break
																}
																break
															}
															v483 = v471
														}
													}
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v483)
													v490 = int32(0)
												}
											}
										}
										if v490 != 0 {
											v496 = v293
										} else {
											v496 = v295
										}
										v497 = v490
										v498 = v496
									}
								}
								if v497 != 0 {
									v707 = v34
									v710 = v15 + int32(4128)
									if v710 != 0 {
										v714 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 2, 2))))
										v716 = v714 << (uint(int32(2)) % 32)
										v717 = base.AtomicFence(m)
										v719 = v15 + int32(4136)
										if v719&int32(3) == int32(0) {
											v762 = v716
											v763 = v719
											if base.Ui32(int32(4)) <= base.Ui32(v762) {
												v767 = v762 & int32(-4)
												if v767 != 0 {
													base.MemoryFill(m, v763, int32(0), v767)
												} else {
												}
												v773 = v762 & int32(3)
												v774 = v763 + v767
											} else {
												v773 = v762
												v774 = v763
											}
											if v773 == int32(0) {
											} else {
												if v773 == int32(0) {
												} else {
													base.MemoryFill(m, v774, int32(0), v773)
												}
											}
											v782 = base.AtomicFence(m)
										} else {
											if v714 == int32(0) {
											} else {
												v726 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 8, 1))) = uint8(v726)
												v729 = v15 + int32(4137)
												if v729&int32(3) == v726 {
													v762 = v716 - int32(1)
													v763 = v729
												} else {
													v736 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 9, 1))) = uint8(v736)
													v739 = v15 + int32(4138)
													if v739&int32(3) == v736 {
														v762 = v716 - int32(2)
														v763 = v739
													} else {
														v746 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 10, 1))) = uint8(v746)
														v749 = v15 + int32(4139)
														if v749&int32(3) == v746 {
															v762 = v716 - int32(3)
															v763 = v749
														} else {
															v756 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 11, 1))) = uint8(v756)
															v762 = v716 - int32(4)
															v763 = v15 + int32(4140)
														}
													}
												}
												if base.Ui32(int32(4)) <= base.Ui32(v762) {
													v767 = v762 & int32(-4)
													if v767 != 0 {
														base.MemoryFill(m, v763, int32(0), v767)
													} else {
													}
													v773 = v762 & int32(3)
													v774 = v763 + v767
												} else {
													v773 = v762
													v774 = v763
												}
												if v773 == int32(0) {
												} else {
													if v773 == int32(0) {
													} else {
														base.MemoryFill(m, v774, int32(0), v773)
													}
												}
												v782 = base.AtomicFence(m)
											}
										}
										v786 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 2))) = uint16(v786)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 8, 4))) = v786
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 4, 1))) = uint8(v786)
									} else {
									}
									v796 = v15 + int32(2064)
									if v796 != 0 {
										v800 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 2, 2))))
										v802 = v800 << (uint(int32(2)) % 32)
										v803 = base.AtomicFence(m)
										v805 = v15 + int32(2072)
										if v805&int32(3) == int32(0) {
											v848 = v802
											v849 = v805
											if base.Ui32(int32(4)) <= base.Ui32(v848) {
												v853 = v848 & int32(-4)
												if v853 != 0 {
													base.MemoryFill(m, v849, int32(0), v853)
												} else {
												}
												v859 = v848 & int32(3)
												v860 = v849 + v853
											} else {
												v859 = v848
												v860 = v849
											}
											if v859 == int32(0) {
											} else {
												if v859 == int32(0) {
												} else {
													base.MemoryFill(m, v860, int32(0), v859)
												}
											}
											v868 = base.AtomicFence(m)
										} else {
											if v800 == int32(0) {
											} else {
												v812 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 8, 1))) = uint8(v812)
												v815 = v15 + int32(2073)
												if v815&int32(3) == v812 {
													v848 = v802 - int32(1)
													v849 = v815
												} else {
													v822 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 9, 1))) = uint8(v822)
													v825 = v15 + int32(2074)
													if v825&int32(3) == v822 {
														v848 = v802 - int32(2)
														v849 = v825
													} else {
														v832 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10, 1))) = uint8(v832)
														v835 = v15 + int32(2075)
														if v835&int32(3) == v832 {
															v848 = v802 - int32(3)
															v849 = v835
														} else {
															v842 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 11, 1))) = uint8(v842)
															v848 = v802 - int32(4)
															v849 = v15 + int32(2076)
														}
													}
												}
												if base.Ui32(int32(4)) <= base.Ui32(v848) {
													v853 = v848 & int32(-4)
													if v853 != 0 {
														base.MemoryFill(m, v849, int32(0), v853)
													} else {
													}
													v859 = v848 & int32(3)
													v860 = v849 + v853
												} else {
													v859 = v848
													v860 = v849
												}
												if v859 == int32(0) {
												} else {
													if v859 == int32(0) {
													} else {
														base.MemoryFill(m, v860, int32(0), v859)
													}
												}
												v868 = base.AtomicFence(m)
											}
										}
										v872 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 2))) = uint16(v872)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 8, 4))) = v872
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 4, 1))) = uint8(v872)
									} else {
									}
									if v15 != 0 {
										v882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
										if v882 == int32(0) {
										} else {
											v886 = v882 << (uint(int32(2)) % 32)
											if v886 == int32(0) {
											} else {
												base.MemoryFill(m, v15+int32(8), int32(0), v886)
											}
										}
										v894 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v894)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v894
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v894)
									} else {
									}
									v902 = v707
									m.G0 = v15 + int32(6192)
									return v902
								} else {
									v505 = m.G0
									v507 = v505 - int32(16)
									v508 = int32(-98)
									if v15 == int32(0) {
										v691 = v508
									} else {
										if l5 != 0 {
											v512 = l4
										} else {
											v512 = int32(1)
										}
										if v512 == int32(0) {
											v691 = v508
										} else {
											v515 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))))
											if base.Ui32(v515<<(uint(int32(2))%32)) < base.Ui32(l5) {
												v691 = v508
											} else {
												v520 = l5 + int32(3)
												v522 = int32(base.Ui32(v520) >> (uint(int32(2)) % 32))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v522)
												v525 = l5 - int32(1)
												if base.Ui32(int32(4)) <= base.Ui32(l5) {
													v533 = v520
													v537 = v15 + int32(8)
													for {
														v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v533-int32(7))), 0, 4)))
														v548 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4))) = int32(base.Ui32((v542^base.I32_rotr(v542, int32(16)))&int32(-16711936))>>(uint(v548)%32)) ^ base.I32_rotr(v542, v548)
														v554 = int32(4)
														v557 = v533 - v554
														if base.Ui32(int32(6)) < base.Ui32(v557) {
															v533 = v557
															v537 = v537 + v554
															continue
														} else {
															break
														}
														break
													}
													v567 = v557 - int32(4)
												} else {
													v567 = v525
												}
												v571 = int32(0)
												if v571 <= v567 {
													v575 = v15 + int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+v522<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
													switch v567 - int32(1) {
													case 0:
														v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v575-int32(2))), 0, 1))) = uint8(v593)
													case 1:
														v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v575-int32(3))), 0, 1))) = uint8(v588)
														v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v575-int32(2))), 0, 1))) = uint8(v593)
													default:
													}
													v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+v525)), 0, 1))) = uint8(v596)
													v598 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
													v600 = v598
												} else {
													v600 = v522
												}
												v601 = int32(65535)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))) = uint16(v601)
												v604 = v600 & v601
												if v604 == int32(0) {
													v684 = v571
												} else {
													if v600&int32(1) != 0 {
														v609 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))))
														v613 = v604 - int32(1)
														v617 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8)+v613<<(uint(int32(2))%32))), 0, 4))))
														v623 = v609 & base.I32_wrap_i64(int64(base.Ui64(v617-int64(1))>>(uint(int64(32))%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))) = uint16(v623)
														v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))))
														v627 = v613
														v628 = v625 + v600
													} else {
														v627 = v604
														v628 = v600
													}
													if v600&int32(65535) == int32(1) {
														v684 = v628
													} else {
														v633 = int32(2)
														v641 = v15 + v627<<(uint(v633)%32)
														v643 = v627 + v633
														v645 = v628
														for {
															v647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))))
															v650 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641+int32(4))), 0, 4))))
															v651 = int64(1)
															v653 = int64(32)
															v656 = v647 & base.I32_wrap_i64(int64(base.Ui64(v650-v651)>>(uint(v653)%64)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))) = uint16(v656)
															v658 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))))
															v659 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))))
															v660 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4))))
															v666 = v659 & base.I32_wrap_i64(int64(base.Ui64(v660-v651)>>(uint(v653)%64)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))) = uint16(v666)
															v670 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 14, 2))))
															v672 = v670 + (v658 + v645)
															v673 = int32(2)
															v674 = v643 - v673
															if v673 < v674 {
																v641 = v641 - int32(8)
																v643 = v674
																v645 = v672
																continue
															} else {
																break
															}
															break
														}
														v684 = v672
													}
												}
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v684)
												v691 = int32(0)
											}
										}
									}
									if v691 != 0 {
										v707 = v34
										v710 = v15 + int32(4128)
										if v710 != 0 {
											v714 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 2, 2))))
											v716 = v714 << (uint(int32(2)) % 32)
											v717 = base.AtomicFence(m)
											v719 = v15 + int32(4136)
											if v719&int32(3) == int32(0) {
												v762 = v716
												v763 = v719
												if base.Ui32(int32(4)) <= base.Ui32(v762) {
													v767 = v762 & int32(-4)
													if v767 != 0 {
														base.MemoryFill(m, v763, int32(0), v767)
													} else {
													}
													v773 = v762 & int32(3)
													v774 = v763 + v767
												} else {
													v773 = v762
													v774 = v763
												}
												if v773 == int32(0) {
												} else {
													if v773 == int32(0) {
													} else {
														base.MemoryFill(m, v774, int32(0), v773)
													}
												}
												v782 = base.AtomicFence(m)
											} else {
												if v714 == int32(0) {
												} else {
													v726 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 8, 1))) = uint8(v726)
													v729 = v15 + int32(4137)
													if v729&int32(3) == v726 {
														v762 = v716 - int32(1)
														v763 = v729
													} else {
														v736 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 9, 1))) = uint8(v736)
														v739 = v15 + int32(4138)
														if v739&int32(3) == v736 {
															v762 = v716 - int32(2)
															v763 = v739
														} else {
															v746 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 10, 1))) = uint8(v746)
															v749 = v15 + int32(4139)
															if v749&int32(3) == v746 {
																v762 = v716 - int32(3)
																v763 = v749
															} else {
																v756 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 11, 1))) = uint8(v756)
																v762 = v716 - int32(4)
																v763 = v15 + int32(4140)
															}
														}
													}
													if base.Ui32(int32(4)) <= base.Ui32(v762) {
														v767 = v762 & int32(-4)
														if v767 != 0 {
															base.MemoryFill(m, v763, int32(0), v767)
														} else {
														}
														v773 = v762 & int32(3)
														v774 = v763 + v767
													} else {
														v773 = v762
														v774 = v763
													}
													if v773 == int32(0) {
													} else {
														if v773 == int32(0) {
														} else {
															base.MemoryFill(m, v774, int32(0), v773)
														}
													}
													v782 = base.AtomicFence(m)
												}
											}
											v786 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 2))) = uint16(v786)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 8, 4))) = v786
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 4, 1))) = uint8(v786)
										} else {
										}
										v796 = v15 + int32(2064)
										if v796 != 0 {
											v800 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 2, 2))))
											v802 = v800 << (uint(int32(2)) % 32)
											v803 = base.AtomicFence(m)
											v805 = v15 + int32(2072)
											if v805&int32(3) == int32(0) {
												v848 = v802
												v849 = v805
												if base.Ui32(int32(4)) <= base.Ui32(v848) {
													v853 = v848 & int32(-4)
													if v853 != 0 {
														base.MemoryFill(m, v849, int32(0), v853)
													} else {
													}
													v859 = v848 & int32(3)
													v860 = v849 + v853
												} else {
													v859 = v848
													v860 = v849
												}
												if v859 == int32(0) {
												} else {
													if v859 == int32(0) {
													} else {
														base.MemoryFill(m, v860, int32(0), v859)
													}
												}
												v868 = base.AtomicFence(m)
											} else {
												if v800 == int32(0) {
												} else {
													v812 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 8, 1))) = uint8(v812)
													v815 = v15 + int32(2073)
													if v815&int32(3) == v812 {
														v848 = v802 - int32(1)
														v849 = v815
													} else {
														v822 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 9, 1))) = uint8(v822)
														v825 = v15 + int32(2074)
														if v825&int32(3) == v822 {
															v848 = v802 - int32(2)
															v849 = v825
														} else {
															v832 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10, 1))) = uint8(v832)
															v835 = v15 + int32(2075)
															if v835&int32(3) == v832 {
																v848 = v802 - int32(3)
																v849 = v835
															} else {
																v842 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 11, 1))) = uint8(v842)
																v848 = v802 - int32(4)
																v849 = v15 + int32(2076)
															}
														}
													}
													if base.Ui32(int32(4)) <= base.Ui32(v848) {
														v853 = v848 & int32(-4)
														if v853 != 0 {
															base.MemoryFill(m, v849, int32(0), v853)
														} else {
														}
														v859 = v848 & int32(3)
														v860 = v849 + v853
													} else {
														v859 = v848
														v860 = v849
													}
													if v859 == int32(0) {
													} else {
														if v859 == int32(0) {
														} else {
															base.MemoryFill(m, v860, int32(0), v859)
														}
													}
													v868 = base.AtomicFence(m)
												}
											}
											v872 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 2))) = uint16(v872)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 8, 4))) = v872
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 4, 1))) = uint8(v872)
										} else {
										}
										if v15 != 0 {
											v882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
											if v882 == int32(0) {
											} else {
												v886 = v882 << (uint(int32(2)) % 32)
												if v886 == int32(0) {
												} else {
													base.MemoryFill(m, v15+int32(8), int32(0), v886)
												}
											}
											v894 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v894)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v894
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v894)
										} else {
										}
										v902 = v707
										m.G0 = v15 + int32(6192)
										return v902
									} else {
										v701 = F__CheckProbablePrime(m, v15+int32(4128), v498, v15, l6, l7, l8)
										mBase = m.M
										v704 = m.ExcPending
										if v704 != 0 {
											return int32(0)
										} else {
											if v701 != 0 {
												v705 = int32(-251)
											} else {
												v705 = int32(0)
											}
											v707 = v705
											v710 = v15 + int32(4128)
											if v710 != 0 {
												v714 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 2, 2))))
												v716 = v714 << (uint(int32(2)) % 32)
												v717 = base.AtomicFence(m)
												v719 = v15 + int32(4136)
												if v719&int32(3) == int32(0) {
													v762 = v716
													v763 = v719
													if base.Ui32(int32(4)) <= base.Ui32(v762) {
														v767 = v762 & int32(-4)
														if v767 != 0 {
															base.MemoryFill(m, v763, int32(0), v767)
														} else {
														}
														v773 = v762 & int32(3)
														v774 = v763 + v767
													} else {
														v773 = v762
														v774 = v763
													}
													if v773 == int32(0) {
													} else {
														if v773 == int32(0) {
														} else {
															base.MemoryFill(m, v774, int32(0), v773)
														}
													}
													v782 = base.AtomicFence(m)
												} else {
													if v714 == int32(0) {
													} else {
														v726 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 8, 1))) = uint8(v726)
														v729 = v15 + int32(4137)
														if v729&int32(3) == v726 {
															v762 = v716 - int32(1)
															v763 = v729
														} else {
															v736 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 9, 1))) = uint8(v736)
															v739 = v15 + int32(4138)
															if v739&int32(3) == v736 {
																v762 = v716 - int32(2)
																v763 = v739
															} else {
																v746 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 10, 1))) = uint8(v746)
																v749 = v15 + int32(4139)
																if v749&int32(3) == v746 {
																	v762 = v716 - int32(3)
																	v763 = v749
																} else {
																	v756 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 11, 1))) = uint8(v756)
																	v762 = v716 - int32(4)
																	v763 = v15 + int32(4140)
																}
															}
														}
														if base.Ui32(int32(4)) <= base.Ui32(v762) {
															v767 = v762 & int32(-4)
															if v767 != 0 {
																base.MemoryFill(m, v763, int32(0), v767)
															} else {
															}
															v773 = v762 & int32(3)
															v774 = v763 + v767
														} else {
															v773 = v762
															v774 = v763
														}
														if v773 == int32(0) {
														} else {
															if v773 == int32(0) {
															} else {
																base.MemoryFill(m, v774, int32(0), v773)
															}
														}
														v782 = base.AtomicFence(m)
													}
												}
												v786 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 2))) = uint16(v786)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 8, 4))) = v786
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 4, 1))) = uint8(v786)
											} else {
											}
											v796 = v15 + int32(2064)
											if v796 != 0 {
												v800 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 2, 2))))
												v802 = v800 << (uint(int32(2)) % 32)
												v803 = base.AtomicFence(m)
												v805 = v15 + int32(2072)
												if v805&int32(3) == int32(0) {
													v848 = v802
													v849 = v805
													if base.Ui32(int32(4)) <= base.Ui32(v848) {
														v853 = v848 & int32(-4)
														if v853 != 0 {
															base.MemoryFill(m, v849, int32(0), v853)
														} else {
														}
														v859 = v848 & int32(3)
														v860 = v849 + v853
													} else {
														v859 = v848
														v860 = v849
													}
													if v859 == int32(0) {
													} else {
														if v859 == int32(0) {
														} else {
															base.MemoryFill(m, v860, int32(0), v859)
														}
													}
													v868 = base.AtomicFence(m)
												} else {
													if v800 == int32(0) {
													} else {
														v812 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 8, 1))) = uint8(v812)
														v815 = v15 + int32(2073)
														if v815&int32(3) == v812 {
															v848 = v802 - int32(1)
															v849 = v815
														} else {
															v822 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 9, 1))) = uint8(v822)
															v825 = v15 + int32(2074)
															if v825&int32(3) == v822 {
																v848 = v802 - int32(2)
																v849 = v825
															} else {
																v832 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 10, 1))) = uint8(v832)
																v835 = v15 + int32(2075)
																if v835&int32(3) == v832 {
																	v848 = v802 - int32(3)
																	v849 = v835
																} else {
																	v842 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 11, 1))) = uint8(v842)
																	v848 = v802 - int32(4)
																	v849 = v15 + int32(2076)
																}
															}
														}
														if base.Ui32(int32(4)) <= base.Ui32(v848) {
															v853 = v848 & int32(-4)
															if v853 != 0 {
																base.MemoryFill(m, v849, int32(0), v853)
															} else {
															}
															v859 = v848 & int32(3)
															v860 = v849 + v853
														} else {
															v859 = v848
															v860 = v849
														}
														if v859 == int32(0) {
														} else {
															if v859 == int32(0) {
															} else {
																base.MemoryFill(m, v860, int32(0), v859)
															}
														}
														v868 = base.AtomicFence(m)
													}
												}
												v872 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 2))) = uint16(v872)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 8, 4))) = v872
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 4, 1))) = uint8(v872)
											} else {
											}
											if v15 != 0 {
												v882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
												if v882 == int32(0) {
												} else {
													v886 = v882 << (uint(int32(2)) % 32)
													if v886 == int32(0) {
													} else {
														base.MemoryFill(m, v15+int32(8), int32(0), v886)
													}
												}
												v894 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v894)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v894
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v894)
											} else {
											}
											v902 = v707
											m.G0 = v15 + int32(6192)
											return v902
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
func F_wc_DerToPem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	v7 = F_wc_DerToPemEx(m, l0, l1, l2, l3, int32(0), l4)
	return v7
}
func F_wc_DerToPemEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int64
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int64
	_ = v430
	var v432 int64
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int64
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v537 int32
	_ = v537
	v13 = m.G0
	v15 = v13 - int32(192)
	m.G0 = v15
	v17 = int32(-173)
	if l0 == l2 {
		v537 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(192)
	return v537
L2:
	;
	if base.Ui32(int32(44)) < base.Ui32(l5) {
		v537 = v17
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(24189370101995))>>(uint(base.I64_extend_i32_u(l5))%64)))&int32(1) == int32(0) {
		v537 = v17
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v30 = v15 - int32(-64)
	v32 = l5 << (uint(int32(2)) % 32)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(18537056))), 0, 4)))
	v36 = int32(126)
	if (v30^v35)&int32(3) != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v212 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 125, 1))) = uint8(v212)
	v215 = v15 + int32(16)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(18537236)+v32)), 0, 4)))
	v220 = int32(38)
	if (v215^v219)&int32(3) != 0 {
		goto L59
	} else {
		goto L60
	}
L6:
	;
	if v203 != 0 {
		goto L51
	} else {
		goto L52
	}
L7:
	;
	v203 = int32(0)
	v205 = v196
	goto L6
L8:
	;
	v177 = v169
	v178 = v170
	v179 = v171
	goto L45
L9:
	;
	if v159 == int32(0) {
		v196 = v160
		goto L7
	} else {
		goto L44
	}
L10:
	;
	v159 = v36
	v160 = v30
	v161 = v35
	goto L9
L11:
	;
	goto L12
L12:
	;
	if v35&int32(3) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v123 == int32(0) {
		v196 = v121
		goto L7
	} else {
		goto L35
	}
L14:
	;
	v120 = v36
	v121 = v30
	v122 = v35
	v123 = int32(1)
	goto L13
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
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v53)
	if v53 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v203 = v36
	v205 = v30
	goto L6
L21:
	;
	goto L22
L22:
	;
	v57 = int32(1)
	v58 = v30 + v57
	v60 = int32(125)
	v64 = v35 + v57
	if v64&int32(3) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v120 = v60
	v121 = v58
	v122 = v64
	v123 = int32(1)
	goto L13
L24:
	;
	goto L25
L25:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v71)
	if v71 == int32(0) {
		v203 = v60
		v205 = v58
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v75 = int32(2)
	v76 = v30 + v75
	v78 = int32(124)
	v82 = v35 + v75
	if v82&int32(3) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v120 = v78
	v121 = v76
	v122 = v82
	v123 = int32(1)
	goto L13
L28:
	;
	goto L29
L29:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v89)
	if v89 == int32(0) {
		v203 = v78
		v205 = v76
		goto L6
	} else {
		goto L30
	}
L30:
	;
	v93 = int32(3)
	v94 = v30 + v93
	v96 = int32(123)
	v100 = v35 + v93
	if v100&v93 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v120 = v96
	v121 = v94
	v122 = v100
	v123 = int32(1)
	goto L13
L32:
	;
	goto L33
L33:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))) = uint8(v107)
	if v107 == int32(0) {
		v203 = v96
		v205 = v94
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v111 = int32(4)
	v120 = int32(122)
	v121 = v30 + v111
	v122 = v35 + v111
	v123 = int32(1)
	goto L13
L35:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v203 = v120
	v205 = v121
	goto L6
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v120) < base.Ui32(int32(4)) {
		v159 = v120
		v160 = v121
		v161 = v122
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v134 = v120
	v135 = v121
	v136 = v122
	goto L40
L40:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v144 = int32(-2139062144)
	if (int32(16843008)-v141|v141)&v144 != v144 {
		v169 = v134
		v170 = v135
		v171 = v136
		goto L8
	} else {
		goto L42
	}
L41:
	;
	v159 = v154
	v160 = v150
	v161 = v152
	goto L9
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v141
	v149 = int32(4)
	v150 = v135 + v149
	v152 = v136 + v149
	v154 = v134 - v149
	if base.Ui32(int32(3)) < base.Ui32(v154) {
		v134 = v154
		v135 = v150
		v136 = v152
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v169 = v159
	v170 = v160
	v171 = v161
	goto L8
L45:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v183)
	if v183 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v196 = v188
	goto L7
L47:
	;
	v203 = v177
	v205 = v178
	goto L6
L48:
	;
	goto L49
L49:
	;
	v187 = int32(1)
	v188 = v178 + v187
	v192 = v177 - v187
	if v192 != 0 {
		v177 = v192
		v178 = v188
		v179 = v179 + v187
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	base.MemoryFill(m, v205, int32(0), v203)
	goto L53
L52:
	;
	goto L53
L53:
	;
	goto L5
L54:
	;
	v396 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 37, 1))) = uint8(v396)
	v398 = F_strlen(m, v30)
	mBase = m.M
	v400 = int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+v30)), 0, 2))) = uint16(v400)
	v402 = F_strlen(m, v215)
	mBase = m.M
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+v215)), 0, 2))) = uint16(v400)
	if l4 == v396 {
		goto L103
	} else {
		goto L104
	}
L55:
	;
	if v387 != 0 {
		goto L100
	} else {
		goto L101
	}
L56:
	;
	v387 = int32(0)
	v389 = v380
	goto L55
L57:
	;
	v361 = v353
	v362 = v354
	v363 = v355
	goto L94
L58:
	;
	if v343 == int32(0) {
		v380 = v344
		goto L56
	} else {
		goto L93
	}
L59:
	;
	v343 = v220
	v344 = v215
	v345 = v219
	goto L58
L60:
	;
	goto L61
L61:
	;
	if v219&int32(3) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v307 == int32(0) {
		v380 = v305
		goto L56
	} else {
		goto L84
	}
L63:
	;
	v304 = v220
	v305 = v215
	v306 = v219
	v307 = int32(1)
	goto L62
L64:
	;
	goto L65
L65:
	;
	goto L67
L67:
	;
	goto L68
L68:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))) = uint8(v237)
	if v237 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v387 = v220
	v389 = v215
	goto L55
L70:
	;
	goto L71
L71:
	;
	v242 = v15 + int32(17)
	v244 = int32(37)
	v248 = v219 + int32(1)
	if v248&int32(3) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v304 = v244
	v305 = v242
	v306 = v248
	v307 = int32(1)
	goto L62
L73:
	;
	goto L74
L74:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v255)
	if v255 == int32(0) {
		v387 = v244
		v389 = v242
		goto L55
	} else {
		goto L75
	}
L75:
	;
	v260 = v15 + int32(18)
	v262 = int32(36)
	v266 = v219 + int32(2)
	if v266&int32(3) == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v304 = v262
	v305 = v260
	v306 = v266
	v307 = int32(1)
	goto L62
L77:
	;
	goto L78
L78:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 1))) = uint8(v273)
	if v273 == int32(0) {
		v387 = v262
		v389 = v260
		goto L55
	} else {
		goto L79
	}
L79:
	;
	v277 = int32(3)
	v278 = v15 + int32(19)
	v280 = int32(35)
	v284 = v219 + v277
	if v284&v277 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v304 = v280
	v305 = v278
	v306 = v284
	v307 = int32(1)
	goto L62
L81:
	;
	goto L82
L82:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v291)
	if v291 == int32(0) {
		v387 = v280
		v389 = v278
		goto L55
	} else {
		goto L83
	}
L83:
	;
	v304 = int32(34)
	v305 = v15 + int32(20)
	v306 = v219 + int32(4)
	v307 = int32(1)
	goto L62
L84:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
	if v311 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v387 = v304
	v389 = v305
	goto L55
L86:
	;
	goto L87
L87:
	;
	if base.Ui32(v304) < base.Ui32(int32(4)) {
		v343 = v304
		v344 = v305
		v345 = v306
		goto L58
	} else {
		goto L88
	}
L88:
	;
	v318 = v304
	v319 = v305
	v320 = v306
	goto L89
L89:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	v328 = int32(-2139062144)
	if (int32(16843008)-v325|v325)&v328 != v328 {
		v353 = v318
		v354 = v319
		v355 = v320
		goto L57
	} else {
		goto L91
	}
L90:
	;
	v343 = v338
	v344 = v334
	v345 = v336
	goto L58
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = v325
	v333 = int32(4)
	v334 = v319 + v333
	v336 = v320 + v333
	v338 = v318 - v333
	if base.Ui32(int32(3)) < base.Ui32(v338) {
		v318 = v338
		v319 = v334
		v320 = v336
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v353 = v343
	v354 = v344
	v355 = v345
	goto L57
L94:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))) = uint8(v367)
	if v367 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v380 = v372
	goto L56
L96:
	;
	v387 = v361
	v389 = v362
	goto L55
L97:
	;
	goto L98
L98:
	;
	v371 = int32(1)
	v372 = v362 + v371
	v376 = v361 - v371
	if v376 != 0 {
		v361 = v376
		v362 = v372
		v363 = v363 + v371
		goto L94
	} else {
		goto L99
	}
L99:
	;
	goto L95
L100:
	;
	base.MemoryFill(m, v389, int32(0), v387)
	goto L102
L101:
	;
	goto L102
L102:
	;
	goto L54
L103:
	;
	v493 = F_strlen(m, v30)
	mBase = m.M
	v494 = F_strlen(m, v215)
	mBase = m.M
	if l2 != 0 {
		goto L116
	} else {
		goto L117
	}
L104:
	;
	v408 = int32(52)
	v409 = F_strlen(m, l4)
	mBase = m.M
	if v408 <= v409 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v412 = v408
	goto L107
L106:
	;
	v412 = v409
	goto L107
L107:
	;
	v416 = F_strlen(m, v30)
	mBase = m.M
	if int32(127)-v416 < v412+int32(36) {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v420 = v30 + v416
	v421 = int32(15941887)
	v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15941887, 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 2))) = uint16(v422)
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15941887, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 8))) = v424
	v426 = F_strlen(m, v30)
	mBase = m.M
	v427 = v426 + v30
	v428 = int32(8939967)
	v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8939967, 7, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 7, 8))) = v430
	v432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8939967, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 8))) = v432
	v434 = F_strlen(m, v30)
	mBase = m.M
	v435 = v434 + v30
	v436 = int32(15941897)
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941897, 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 8, 1))) = uint8(v438)
	v440 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15941897, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 8))) = v440
	v442 = F_strlen(m, v30)
	mBase = m.M
	v443 = v442 + v30
	v444 = int32(8929880)
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8929880, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 2, 1))) = uint8(v446)
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8929880, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 2))) = uint16(v448)
	v451 = F_strlen(m, v30)
	mBase = m.M
	v452 = int32(126) - v451
	v455 = F_strlen(m, v30)
	mBase = m.M
	v456 = v455 + v30
	if v452 == int32(0) {
		v477 = v456
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v481 = F_strlen(m, v30)
	mBase = m.M
	v482 = v481 + v30
	v483 = int32(8953107)
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8953107, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 2, 1))) = uint8(v485)
	v487 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8953107, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 2))) = uint16(v487)
	goto L103
L110:
	;
	v479 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))) = uint8(v479)
	goto L109
L111:
	;
	v460 = l4
	v461 = v452
	v462 = v456
	goto L112
L112:
	;
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	if v464 == int32(0) {
		v477 = v462
		goto L110
	} else {
		goto L114
	}
L113:
	;
	v477 = v469
	goto L110
L114:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))) = uint8(v464)
	v468 = int32(1)
	v469 = v462 + v468
	v473 = v461 - v468
	if v473 != 0 {
		v460 = v460 + v468
		v461 = v473
		v462 = v469
		goto L112
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	if l0 == int32(0) {
		v537 = v17
		goto L1
	} else {
		goto L121
	}
L117:
	;
	if l3 != 0 {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v495 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v495
	v501 = F_DoBase64_Encode(m, l0, l1, v495, v15+int32(12), v495)
	mBase = m.M
	goto L119
L119:
	;
	if v501 != int32(-202) {
		v537 = v501
		goto L1
	} else {
		goto L120
	}
L120:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v537 = v504 + (v493 + v494)
	goto L1
L121:
	;
	if l2 == int32(0) {
		v537 = v17
		goto L1
	} else {
		goto L122
	}
L122:
	;
	v511 = v493 + v494
	if base.Ui32(l3) < base.Ui32(v511+l1) {
		v537 = v17
		goto L1
	} else {
		goto L123
	}
L123:
	;
	if v493 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	base.MemoryCopy(m, l2, v30, v493)
	goto L126
L125:
	;
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l3 - v511
	v521 = F_DoBase64_Encode(m, l0, l1, l2+v493, v15+int32(12), int32(0))
	mBase = m.M
	goto L127
L127:
	;
	if v521 < int32(0) {
		v537 = v521
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v526 = v525 + v493
	v527 = v526 + v494
	if l3 < v527 {
		v537 = int32(-173)
		goto L1
	} else {
		goto L129
	}
L129:
	;
	if v494 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	base.MemoryCopy(m, v526+l2, v215, v494)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v537 = v527
	goto L1
}
func F_wc_Des3_SetIV(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v9 int64
	_ = v9
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l1 != 0 {
			v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v9 = v7
		} else {
			v9 = int64(0)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v9
		return int32(0)
	}
}
func F_wc_Des_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v204 int32
	_ = v204
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v335 int64
	_ = v335
	var v336 int64
	_ = v336
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v694 int32
	_ = v694
	var v701 int32
	_ = v701
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v719 int32
	_ = v719
	var v726 int32
	_ = v726
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v791 int32
	_ = v791
	var v803 int64
	_ = v803
	var v810 int32
	_ = v810
	var v825 int32
	_ = v825
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v29 = int32(-173)
	if l0 == int32(0) {
		v825 = v29
	} else {
		if l1 == int32(0) {
			v825 = v29
		} else {
			if l2 == int32(0) {
				v825 = v29
			} else {
				v36 = int32(0)
				v38 = int32(base.Ui32(l3) >> (uint(int32(3)) % 32))
				if v38 == v36 {
					v825 = v36
				} else {
					v45 = int32(3)
					v48 = l0 + v45
					v52 = l0 + int32(2)
					v56 = l0 + int32(1)
					v60 = l1
					v61 = l2
					v74 = v38
					for {
						if (l0|v61)&int32(3) == int32(0) {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v88 ^ v89
							v93 = l0 + int32(4)
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v94 ^ v95
						} else {
							if (v61^l0)&int32(3) == int32(0) {
								if l0&v45 == int32(0) {
									v106 = int32(8)
									v148 = l0
									v149 = v61
									v150 = v106
									v151 = v61 + v106
								} else {
									v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
									v111 = v109 ^ v110
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v111)
									if v56&v45 == int32(0) {
										v143 = v61 + int32(1)
										v144 = int32(7)
										v145 = v56
									} else {
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
										v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1, 1))))
										v120 = v118 ^ v119
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v120)
										if v52&v45 == int32(0) {
											v143 = v61 + int32(2)
											v144 = int32(6)
											v145 = v52
										} else {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
											v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 1))))
											v129 = v127 ^ v128
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v129)
											if v48&v45 == int32(0) {
												v143 = v61 + int32(3)
												v144 = int32(5)
												v145 = v48
											} else {
												v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 3, 1))))
												v138 = v136 ^ v137
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v138)
												v140 = int32(4)
												v143 = v61 + v140
												v144 = v140
												v145 = l0 + int32(4)
											}
										}
									}
									v148 = v145
									v149 = v143
									v150 = v144
									v151 = v143 + int32(4)
								}
								v155 = v149 + int32(4)
								if base.Ui32(v155) < base.Ui32(v151) {
									v157 = v151
								} else {
									v157 = v155
								}
								v158 = v149 ^ int32(-1) + v157
								if base.Ui32(v158) < base.Ui32(int32(28)) {
									v222 = v148
									v225 = v149
									v246 = v222
									v249 = v225
									for {
										v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v267 ^ v268
										v271 = int32(4)
										v272 = v246 + v271
										v274 = v249 + v271
										if base.Ui32(v274) < base.Ui32(v151) {
											v246 = v272
											v249 = v274
											continue
										} else {
											break
										}
										break
									}
									v279 = v272
									v282 = v274
								} else {
									v162 = v158 & int32(-4)
									if base.B2i32(base.Ui32(v148) < base.Ui32(v155+v162))&base.B2i32(base.Ui32(v149) < base.Ui32(v148+v162+int32(4))) != 0 {
										v222 = v148
										v225 = v149
										v246 = v222
										v249 = v225
										for {
											v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
											v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v267 ^ v268
											v271 = int32(4)
											v272 = v246 + v271
											v274 = v249 + v271
											if base.Ui32(v274) < base.Ui32(v151) {
												v246 = v272
												v249 = v274
												continue
											} else {
												break
											}
											break
										}
										v279 = v272
										v282 = v274
									} else {
										v170 = int32(2)
										v173 = int32(base.Ui32(v158)>>(uint(v170)%32)) + int32(1)
										v175 = v173 & int32(2147483644)
										v177 = v175 << (uint(v170) % 32)
										v178 = v149 + v177
										v179 = v177 + v148
										v184 = v148
										v187 = v149
										v190 = v175
										for {
											v204 = int32(0)
											base.Simd_p_fx40(m, v184, v187)
											v211 = int32(16)
											v216 = v190 - int32(4)
											if v216 != 0 {
												v184 = v184 + v211
												v187 = v187 + v211
												v190 = v216
												continue
											} else {
												break
											}
											break
										}
										if v175 == v173 {
											v279 = v179
											v282 = v178
										} else {
											v222 = v179
											v225 = v178
											v246 = v222
											v249 = v225
											for {
												v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
												v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v267 ^ v268
												v271 = int32(4)
												v272 = v246 + v271
												v274 = v249 + v271
												if base.Ui32(v274) < base.Ui32(v151) {
													v246 = v272
													v249 = v274
													continue
												} else {
													break
												}
												break
											}
											v279 = v272
											v282 = v274
										}
									}
								}
								v301 = v150 & int32(3)
								if v301 == int32(0) {
								} else {
									v307 = v279
									v309 = v301
									v310 = v282
									if base.Ui32(v309) < base.Ui32(int32(8)) {
										v346 = v307
										v348 = v309
										v349 = v310
										v353 = v348 & int32(3)
										if v353 != 0 {
											v359 = v346
											v360 = v353
											v362 = v349
											for {
												v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
												v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
												v382 = v380 ^ v381
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v382)
												v384 = int32(1)
												v385 = v359 + v384
												v387 = v362 + v384
												v389 = v360 - v384
												if v389 != 0 {
													v359 = v385
													v360 = v389
													v362 = v387
													continue
												} else {
													break
												}
												break
											}
											v393 = v385
											v395 = v348 & int32(12)
											v396 = v387
										} else {
											v393 = v346
											v395 = v348
											v396 = v349
										}
										if base.Ui32(v348-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v419 = v393
											v421 = v395
											v422 = v396
											for {
												v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
												v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
												v442 = v440 ^ v441
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v442)
												v444 = int32(1)
												v445 = v419 + v444
												v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
												v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v444)), 0, 1))))
												v450 = v446 ^ v449
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v450)
												v452 = int32(2)
												v453 = v419 + v452
												v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
												v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v452)), 0, 1))))
												v458 = v454 ^ v457
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v458)
												v460 = int32(3)
												v461 = v419 + v460
												v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
												v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v460)), 0, 1))))
												v466 = v462 ^ v465
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v466)
												v468 = int32(4)
												v473 = v421 - v468
												if v473 != 0 {
													v419 = v419 + v468
													v421 = v473
													v422 = v422 + v468
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.B2i32(base.Ui32(v310) < base.Ui32(v307+v309))&base.B2i32(base.Ui32(v307) < base.Ui32(v309+v310)) != 0 {
											v346 = v307
											v348 = v309
											v349 = v310
											v353 = v348 & int32(3)
											if v353 != 0 {
												v359 = v346
												v360 = v353
												v362 = v349
												for {
													v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
													v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
													v382 = v380 ^ v381
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v382)
													v384 = int32(1)
													v385 = v359 + v384
													v387 = v362 + v384
													v389 = v360 - v384
													if v389 != 0 {
														v359 = v385
														v360 = v389
														v362 = v387
														continue
													} else {
														break
													}
													break
												}
												v393 = v385
												v395 = v348 & int32(12)
												v396 = v387
											} else {
												v393 = v346
												v395 = v348
												v396 = v349
											}
											if base.Ui32(v348-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v419 = v393
												v421 = v395
												v422 = v396
												for {
													v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
													v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
													v442 = v440 ^ v441
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v442)
													v444 = int32(1)
													v445 = v419 + v444
													v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
													v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v444)), 0, 1))))
													v450 = v446 ^ v449
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v450)
													v452 = int32(2)
													v453 = v419 + v452
													v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
													v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v452)), 0, 1))))
													v458 = v454 ^ v457
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v458)
													v460 = int32(3)
													v461 = v419 + v460
													v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
													v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v460)), 0, 1))))
													v466 = v462 ^ v465
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v466)
													v468 = int32(4)
													v473 = v421 - v468
													if v473 != 0 {
														v419 = v419 + v468
														v421 = v473
														v422 = v422 + v468
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8)))
											v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8))) = v335 ^ v336
											v340 = v309 & int32(8)
											if v309 == v340 {
											} else {
												v346 = v307 + v340
												v348 = v309 & int32(3)
												v349 = v340 + v310
												v353 = v348 & int32(3)
												if v353 != 0 {
													v359 = v346
													v360 = v353
													v362 = v349
													for {
														v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
														v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
														v382 = v380 ^ v381
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v382)
														v384 = int32(1)
														v385 = v359 + v384
														v387 = v362 + v384
														v389 = v360 - v384
														if v389 != 0 {
															v359 = v385
															v360 = v389
															v362 = v387
															continue
														} else {
															break
														}
														break
													}
													v393 = v385
													v395 = v348 & int32(12)
													v396 = v387
												} else {
													v393 = v346
													v395 = v348
													v396 = v349
												}
												if base.Ui32(v348-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v419 = v393
													v421 = v395
													v422 = v396
													for {
														v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
														v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
														v442 = v440 ^ v441
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v442)
														v444 = int32(1)
														v445 = v419 + v444
														v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
														v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v444)), 0, 1))))
														v450 = v446 ^ v449
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v450)
														v452 = int32(2)
														v453 = v419 + v452
														v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
														v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v452)), 0, 1))))
														v458 = v454 ^ v457
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v458)
														v460 = int32(3)
														v461 = v419 + v460
														v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
														v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v460)), 0, 1))))
														v466 = v462 ^ v465
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v466)
														v468 = int32(4)
														v473 = v421 - v468
														if v473 != 0 {
															v419 = v419 + v468
															v421 = v473
															v422 = v422 + v468
															continue
														} else {
															break
														}
														break
													}
												}
											}
										}
									}
								}
							} else {
								v307 = l0
								v309 = int32(8)
								v310 = v61
								if base.Ui32(v309) < base.Ui32(int32(8)) {
									v346 = v307
									v348 = v309
									v349 = v310
									v353 = v348 & int32(3)
									if v353 != 0 {
										v359 = v346
										v360 = v353
										v362 = v349
										for {
											v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
											v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
											v382 = v380 ^ v381
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v382)
											v384 = int32(1)
											v385 = v359 + v384
											v387 = v362 + v384
											v389 = v360 - v384
											if v389 != 0 {
												v359 = v385
												v360 = v389
												v362 = v387
												continue
											} else {
												break
											}
											break
										}
										v393 = v385
										v395 = v348 & int32(12)
										v396 = v387
									} else {
										v393 = v346
										v395 = v348
										v396 = v349
									}
									if base.Ui32(v348-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v419 = v393
										v421 = v395
										v422 = v396
										for {
											v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
											v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
											v442 = v440 ^ v441
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v442)
											v444 = int32(1)
											v445 = v419 + v444
											v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
											v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v444)), 0, 1))))
											v450 = v446 ^ v449
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v450)
											v452 = int32(2)
											v453 = v419 + v452
											v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
											v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v452)), 0, 1))))
											v458 = v454 ^ v457
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v458)
											v460 = int32(3)
											v461 = v419 + v460
											v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
											v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v460)), 0, 1))))
											v466 = v462 ^ v465
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v466)
											v468 = int32(4)
											v473 = v421 - v468
											if v473 != 0 {
												v419 = v419 + v468
												v421 = v473
												v422 = v422 + v468
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.B2i32(base.Ui32(v310) < base.Ui32(v307+v309))&base.B2i32(base.Ui32(v307) < base.Ui32(v309+v310)) != 0 {
										v346 = v307
										v348 = v309
										v349 = v310
										v353 = v348 & int32(3)
										if v353 != 0 {
											v359 = v346
											v360 = v353
											v362 = v349
											for {
												v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
												v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
												v382 = v380 ^ v381
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v382)
												v384 = int32(1)
												v385 = v359 + v384
												v387 = v362 + v384
												v389 = v360 - v384
												if v389 != 0 {
													v359 = v385
													v360 = v389
													v362 = v387
													continue
												} else {
													break
												}
												break
											}
											v393 = v385
											v395 = v348 & int32(12)
											v396 = v387
										} else {
											v393 = v346
											v395 = v348
											v396 = v349
										}
										if base.Ui32(v348-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v419 = v393
											v421 = v395
											v422 = v396
											for {
												v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
												v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
												v442 = v440 ^ v441
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v442)
												v444 = int32(1)
												v445 = v419 + v444
												v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
												v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v444)), 0, 1))))
												v450 = v446 ^ v449
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v450)
												v452 = int32(2)
												v453 = v419 + v452
												v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
												v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v452)), 0, 1))))
												v458 = v454 ^ v457
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v458)
												v460 = int32(3)
												v461 = v419 + v460
												v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
												v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v460)), 0, 1))))
												v466 = v462 ^ v465
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v466)
												v468 = int32(4)
												v473 = v421 - v468
												if v473 != 0 {
													v419 = v419 + v468
													v421 = v473
													v422 = v422 + v468
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8)))
										v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 8))) = v335 ^ v336
										v340 = v309 & int32(8)
										if v309 == v340 {
										} else {
											v346 = v307 + v340
											v348 = v309 & int32(3)
											v349 = v340 + v310
											v353 = v348 & int32(3)
											if v353 != 0 {
												v359 = v346
												v360 = v353
												v362 = v349
												for {
													v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
													v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
													v382 = v380 ^ v381
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v382)
													v384 = int32(1)
													v385 = v359 + v384
													v387 = v362 + v384
													v389 = v360 - v384
													if v389 != 0 {
														v359 = v385
														v360 = v389
														v362 = v387
														continue
													} else {
														break
													}
													break
												}
												v393 = v385
												v395 = v348 & int32(12)
												v396 = v387
											} else {
												v393 = v346
												v395 = v348
												v396 = v349
											}
											if base.Ui32(v348-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v419 = v393
												v421 = v395
												v422 = v396
												for {
													v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))))
													v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
													v442 = v440 ^ v441
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v442)
													v444 = int32(1)
													v445 = v419 + v444
													v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
													v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v444)), 0, 1))))
													v450 = v446 ^ v449
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v450)
													v452 = int32(2)
													v453 = v419 + v452
													v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))))
													v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v452)), 0, 1))))
													v458 = v454 ^ v457
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 1))) = uint8(v458)
													v460 = int32(3)
													v461 = v419 + v460
													v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
													v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v460)), 0, 1))))
													v466 = v462 ^ v465
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v466)
													v468 = int32(4)
													v473 = v421 - v468
													if v473 != 0 {
														v419 = v419 + v468
														v421 = v473
														v422 = v422 + v468
														continue
													} else {
														break
													}
													break
												}
											}
										}
									}
								}
							}
						}
						v498 = int32(4)
						v499 = l0 + v498
						v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
						v501 = int32(16)
						v504 = int32(-16711936)
						v506 = int32(8)
						v512 = base.I32_rotl(int32(base.Ui32((v500^base.I32_rotr(v500, v501))&v504)>>(uint(v506)%32))^base.I32_rotr(v500, v506), v498)
						v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v523 = int32(base.Ui32((v513^base.I32_rotr(v513, v501))&v504)>>(uint(v506)%32)) ^ base.I32_rotr(v513, v506)
						v526 = (v512 ^ v523) & int32(-252645136)
						v528 = int32(12)
						v529 = base.I32_rotl(v526^v512, v528)
						v530 = v523 ^ v526
						v533 = (v529 ^ v530) & int32(-65536)
						v536 = base.I32_rotl(v533^v529, int32(14))
						v537 = v530 ^ v533
						v540 = (v536 ^ v537) & int32(858993459)
						v543 = base.I32_rotl(v540^v536, int32(26))
						v544 = v537 ^ v540
						v547 = (v543 ^ v544) & int32(16711935)
						v550 = base.I32_rotl(v547^v543, int32(9))
						v551 = v544 ^ v547
						v554 = (v550 ^ v551) & int32(-1431655766)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v554 ^ v550
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = base.I32_rotl(v551^v554, int32(1))
						v562 = v27 + v528
						v564 = v27 + v506
						v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
						v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
						v583 = v576
						v584 = v577
						v585 = int32(0)
						for {
							v592 = l0 + int32(16) + v585
							v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
							v594 = int32(15945120)
							v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592+int32(8))), 0, 4)))
							v598 = int32(28)
							v600 = v593 ^ base.I32_rotl(v583, v598)
							v601 = int32(63)
							v603 = int32(2)
							v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594+v600&v601<<(uint(v603)%32))), 0, 4)))
							v608 = int32(15943584)
							v609 = int32(15944608)
							v610 = int32(6)
							v612 = int32(252)
							v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(base.Ui32(v600)>>(uint(v610)%32))&v612)), 0, 4)))
							v618 = int32(15944096)
							v619 = int32(14)
							v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618+int32(base.Ui32(v600)>>(uint(v619)%32))&v612)), 0, 4)))
							v626 = int32(22)
							v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+int32(base.Ui32(v600)>>(uint(v626)%32))&v612)), 0, 4)))
							v634 = int32(15945376)
							v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592+int32(4))), 0, 4)))
							v638 = v637 ^ v583
							v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+v638&v601<<(uint(v603)%32))), 0, 4)))
							v647 = int32(15944864)
							v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+int32(base.Ui32(v638)>>(uint(v610)%32))&v612)), 0, 4)))
							v656 = int32(15944352)
							v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656+int32(base.Ui32(v638)>>(uint(v619)%32))&v612)), 0, 4)))
							v665 = int32(15943840)
							v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665+int32(base.Ui32(v638)>>(uint(v626)%32))&v612)), 0, 4)))
							v672 = v606 ^ v584 ^ v615 ^ v624 ^ v631 ^ v644 ^ v653 ^ v662 ^ v671
							v675 = v597 ^ base.I32_rotl(v672, v598)
							v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594+v675&v601<<(uint(v603)%32))), 0, 4)))
							v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609+int32(base.Ui32(v675)>>(uint(v610)%32))&v612)), 0, 4)))
							v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618+int32(base.Ui32(v675)>>(uint(v619)%32))&v612)), 0, 4)))
							v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+int32(base.Ui32(v675)>>(uint(v626)%32))&v612)), 0, 4)))
							v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592+int32(12))), 0, 4)))
							v706 = v705 ^ v672
							v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+v706&v601<<(uint(v603)%32))), 0, 4)))
							v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+int32(base.Ui32(v706)>>(uint(v610)%32))&v612)), 0, 4)))
							v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656+int32(base.Ui32(v706)>>(uint(v619)%32))&v612)), 0, 4)))
							v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665+int32(base.Ui32(v706)>>(uint(v626)%32))&v612)), 0, 4)))
							v735 = v583 ^ (v681 ^ v687 ^ v694 ^ v701 ^ v712 ^ v719 ^ v726 ^ v733)
							v737 = v585 + int32(16)
							if v737 != int32(128) {
								v583 = v735
								v584 = v672
								v585 = v737
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = v672
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4))) = v735
						v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
						v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
						v745 = base.I32_rotl(v743, int32(31))
						v748 = (v742 ^ v745) & int32(-1431655766)
						v751 = base.I32_rotl(v748^v742, int32(23))
						v752 = v745 ^ v748
						v755 = (v751 ^ v752) & int32(16711935)
						v758 = base.I32_rotl(v755^v751, int32(6))
						v759 = v752 ^ v755
						v762 = (v758 ^ v759) & int32(858993459)
						v765 = base.I32_rotl(v762^v758, int32(18))
						v766 = v759 ^ v762
						v769 = (v765 ^ v766) & int32(-65536)
						v771 = int32(20)
						v772 = base.I32_rotl(v769^v765, v771)
						v773 = v766 ^ v769
						v776 = (v772 ^ v773) & int32(-252645136)
						v777 = v776 ^ v772
						v783 = int32(-16711936)
						v785 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4))) = int32(base.Ui32((base.I32_rotl(v777, int32(28))^base.I32_rotr(v777, v771))&v783)>>(uint(v785)%32)) ^ base.I32_rotr(v777, int32(12))
						v791 = v773 ^ v776
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v791^base.I32_rotr(v791, int32(16)))&v783)>>(uint(v785)%32)) ^ base.I32_rotr(v791, v785)
						v803 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v803
						v810 = v74 - int32(1)
						if v810 != 0 {
							v60 = v60 + v785
							v61 = v61 + v785
							v74 = v810
							continue
						} else {
							break
						}
						break
					}
					v825 = v36
				}
			}
		}
	}
	m.G0 = v27 + int32(16)
	return v825
}
func F_wc_DhCheckPubKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(6192)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == v6 {
		v117 = v13
	} else {
		if l1 == int32(0) {
			v117 = v13
		} else {
			v23 = int32(0)
			v26 = F_sp_init_multi(m, v11+int32(4128), v11+int32(2064), v11, v23, v23, v23)
			mBase = m.M
			if v26 != 0 {
				v117 = int32(-110)
			} else {
				v29 = F_sp_read_unsigned_bin(m, v11+int32(4128), l1, l2)
				mBase = m.M
				if l3 == int32(0) {
					v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
					if v36 != 0 {
						v39 = F_sp_copy(m, l0+int32(4120), v11)
						mBase = m.M
						if v39|v29 == int32(0) {
							v53 = F_sp_cmp_d(m, v11+int32(4128), int32(2))
							mBase = m.M
							if v53 == int32(-1) {
								v107 = int32(-120)
							} else {
								v59 = F_sp_copy(m, l0, v11+int32(2064))
								mBase = m.M
								if v59 != 0 {
									v107 = int32(-110)
								} else {
									v62 = v11 + int32(2064)
									v66 = F_sp_sub_d(m, v62, int32(2), v62)
									mBase = m.M
									if v66 != 0 {
										v107 = int32(-114)
									} else {
										v74 = F_sp_cmp(m, v11+int32(4128), v11+int32(2064))
										mBase = m.M
										if v74 == int32(1) {
											v77 = int32(-120)
										} else {
											v77 = int32(0)
										}
										v79 = v77
										if v79|v6 != 0 {
											v107 = v79
										} else {
											if l3 != 0 {
												v87 = F_sp_copy(m, l0, v11+int32(2064))
												mBase = m.M
												if v87 != 0 {
													v88 = int32(-110)
												} else {
													v88 = int32(0)
												}
												if l3 == int32(0) {
													v107 = v88
												} else {
													if v87 != 0 {
														v107 = v88
													} else {
														v92 = v11 + int32(4128)
														v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
														mBase = m.M
														if v97 != 0 {
															v107 = int32(-112)
														} else {
															v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
															mBase = m.M
															if v104 != 0 {
																v105 = int32(-120)
															} else {
																v105 = int32(0)
															}
															v107 = v105
														}
													}
												}
											} else {
												v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
												if v81 != 0 {
													v87 = F_sp_copy(m, l0, v11+int32(2064))
													mBase = m.M
													if v87 != 0 {
														v88 = int32(-110)
													} else {
														v88 = int32(0)
													}
													if l3 == int32(0) {
														v107 = v88
													} else {
														if v87 != 0 {
															v107 = v88
														} else {
															v92 = v11 + int32(4128)
															v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
															mBase = m.M
															if v97 != 0 {
																v107 = int32(-112)
															} else {
																v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
																mBase = m.M
																if v104 != 0 {
																	v105 = int32(-120)
																} else {
																	v105 = int32(0)
																}
																v107 = v105
															}
														}
													}
												} else {
													v107 = int32(0)
												}
											}
										}
									}
								}
							}
						} else {
							if v29 != 0 {
								v46 = int32(-111)
							} else {
								v46 = int32(0)
							}
							if v39 != 0 {
								v47 = int32(-110)
							} else {
								v47 = v46
							}
							v79 = v47
							if v79|v6 != 0 {
								v107 = v79
							} else {
								if l3 != 0 {
									v87 = F_sp_copy(m, l0, v11+int32(2064))
									mBase = m.M
									if v87 != 0 {
										v88 = int32(-110)
									} else {
										v88 = int32(0)
									}
									if l3 == int32(0) {
										v107 = v88
									} else {
										if v87 != 0 {
											v107 = v88
										} else {
											v92 = v11 + int32(4128)
											v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
											mBase = m.M
											if v97 != 0 {
												v107 = int32(-112)
											} else {
												v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
												mBase = m.M
												if v104 != 0 {
													v105 = int32(-120)
												} else {
													v105 = int32(0)
												}
												v107 = v105
											}
										}
									}
								} else {
									v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
									if v81 != 0 {
										v87 = F_sp_copy(m, l0, v11+int32(2064))
										mBase = m.M
										if v87 != 0 {
											v88 = int32(-110)
										} else {
											v88 = int32(0)
										}
										if l3 == int32(0) {
											v107 = v88
										} else {
											if v87 != 0 {
												v107 = v88
											} else {
												v92 = v11 + int32(4128)
												v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
												mBase = m.M
												if v97 != 0 {
													v107 = int32(-112)
												} else {
													v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
													mBase = m.M
													if v104 != 0 {
														v105 = int32(-120)
													} else {
														v105 = int32(0)
													}
													v107 = v105
												}
											}
										}
									} else {
										v107 = int32(0)
									}
								}
							}
						}
					} else {
						if v29 != 0 {
							v79 = int32(-111)
							if v79|v6 != 0 {
								v107 = v79
							} else {
								if l3 != 0 {
									v87 = F_sp_copy(m, l0, v11+int32(2064))
									mBase = m.M
									if v87 != 0 {
										v88 = int32(-110)
									} else {
										v88 = int32(0)
									}
									if l3 == int32(0) {
										v107 = v88
									} else {
										if v87 != 0 {
											v107 = v88
										} else {
											v92 = v11 + int32(4128)
											v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
											mBase = m.M
											if v97 != 0 {
												v107 = int32(-112)
											} else {
												v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
												mBase = m.M
												if v104 != 0 {
													v105 = int32(-120)
												} else {
													v105 = int32(0)
												}
												v107 = v105
											}
										}
									}
								} else {
									v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
									if v81 != 0 {
										v87 = F_sp_copy(m, l0, v11+int32(2064))
										mBase = m.M
										if v87 != 0 {
											v88 = int32(-110)
										} else {
											v88 = int32(0)
										}
										if l3 == int32(0) {
											v107 = v88
										} else {
											if v87 != 0 {
												v107 = v88
											} else {
												v92 = v11 + int32(4128)
												v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
												mBase = m.M
												if v97 != 0 {
													v107 = int32(-112)
												} else {
													v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
													mBase = m.M
													if v104 != 0 {
														v105 = int32(-120)
													} else {
														v105 = int32(0)
													}
													v107 = v105
												}
											}
										}
									} else {
										v107 = int32(0)
									}
								}
							}
						} else {
							v53 = F_sp_cmp_d(m, v11+int32(4128), int32(2))
							mBase = m.M
							if v53 == int32(-1) {
								v107 = int32(-120)
							} else {
								v59 = F_sp_copy(m, l0, v11+int32(2064))
								mBase = m.M
								if v59 != 0 {
									v107 = int32(-110)
								} else {
									v62 = v11 + int32(2064)
									v66 = F_sp_sub_d(m, v62, int32(2), v62)
									mBase = m.M
									if v66 != 0 {
										v107 = int32(-114)
									} else {
										v74 = F_sp_cmp(m, v11+int32(4128), v11+int32(2064))
										mBase = m.M
										if v74 == int32(1) {
											v77 = int32(-120)
										} else {
											v77 = int32(0)
										}
										v79 = v77
										if v79|v6 != 0 {
											v107 = v79
										} else {
											if l3 != 0 {
												v87 = F_sp_copy(m, l0, v11+int32(2064))
												mBase = m.M
												if v87 != 0 {
													v88 = int32(-110)
												} else {
													v88 = int32(0)
												}
												if l3 == int32(0) {
													v107 = v88
												} else {
													if v87 != 0 {
														v107 = v88
													} else {
														v92 = v11 + int32(4128)
														v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
														mBase = m.M
														if v97 != 0 {
															v107 = int32(-112)
														} else {
															v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
															mBase = m.M
															if v104 != 0 {
																v105 = int32(-120)
															} else {
																v105 = int32(0)
															}
															v107 = v105
														}
													}
												}
											} else {
												v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
												if v81 != 0 {
													v87 = F_sp_copy(m, l0, v11+int32(2064))
													mBase = m.M
													if v87 != 0 {
														v88 = int32(-110)
													} else {
														v88 = int32(0)
													}
													if l3 == int32(0) {
														v107 = v88
													} else {
														if v87 != 0 {
															v107 = v88
														} else {
															v92 = v11 + int32(4128)
															v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
															mBase = m.M
															if v97 != 0 {
																v107 = int32(-112)
															} else {
																v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
																mBase = m.M
																if v104 != 0 {
																	v105 = int32(-120)
																} else {
																	v105 = int32(0)
																}
																v107 = v105
															}
														}
													}
												} else {
													v107 = int32(0)
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					if v29 != 0 {
						v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
						if v36 != 0 {
							v39 = F_sp_copy(m, l0+int32(4120), v11)
							mBase = m.M
							if v39|v29 == int32(0) {
								v53 = F_sp_cmp_d(m, v11+int32(4128), int32(2))
								mBase = m.M
								if v53 == int32(-1) {
									v107 = int32(-120)
								} else {
									v59 = F_sp_copy(m, l0, v11+int32(2064))
									mBase = m.M
									if v59 != 0 {
										v107 = int32(-110)
									} else {
										v62 = v11 + int32(2064)
										v66 = F_sp_sub_d(m, v62, int32(2), v62)
										mBase = m.M
										if v66 != 0 {
											v107 = int32(-114)
										} else {
											v74 = F_sp_cmp(m, v11+int32(4128), v11+int32(2064))
											mBase = m.M
											if v74 == int32(1) {
												v77 = int32(-120)
											} else {
												v77 = int32(0)
											}
											v79 = v77
											if v79|v6 != 0 {
												v107 = v79
											} else {
												if l3 != 0 {
													v87 = F_sp_copy(m, l0, v11+int32(2064))
													mBase = m.M
													if v87 != 0 {
														v88 = int32(-110)
													} else {
														v88 = int32(0)
													}
													if l3 == int32(0) {
														v107 = v88
													} else {
														if v87 != 0 {
															v107 = v88
														} else {
															v92 = v11 + int32(4128)
															v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
															mBase = m.M
															if v97 != 0 {
																v107 = int32(-112)
															} else {
																v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
																mBase = m.M
																if v104 != 0 {
																	v105 = int32(-120)
																} else {
																	v105 = int32(0)
																}
																v107 = v105
															}
														}
													}
												} else {
													v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
													if v81 != 0 {
														v87 = F_sp_copy(m, l0, v11+int32(2064))
														mBase = m.M
														if v87 != 0 {
															v88 = int32(-110)
														} else {
															v88 = int32(0)
														}
														if l3 == int32(0) {
															v107 = v88
														} else {
															if v87 != 0 {
																v107 = v88
															} else {
																v92 = v11 + int32(4128)
																v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
																mBase = m.M
																if v97 != 0 {
																	v107 = int32(-112)
																} else {
																	v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
																	mBase = m.M
																	if v104 != 0 {
																		v105 = int32(-120)
																	} else {
																		v105 = int32(0)
																	}
																	v107 = v105
																}
															}
														}
													} else {
														v107 = int32(0)
													}
												}
											}
										}
									}
								}
							} else {
								if v29 != 0 {
									v46 = int32(-111)
								} else {
									v46 = int32(0)
								}
								if v39 != 0 {
									v47 = int32(-110)
								} else {
									v47 = v46
								}
								v79 = v47
								if v79|v6 != 0 {
									v107 = v79
								} else {
									if l3 != 0 {
										v87 = F_sp_copy(m, l0, v11+int32(2064))
										mBase = m.M
										if v87 != 0 {
											v88 = int32(-110)
										} else {
											v88 = int32(0)
										}
										if l3 == int32(0) {
											v107 = v88
										} else {
											if v87 != 0 {
												v107 = v88
											} else {
												v92 = v11 + int32(4128)
												v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
												mBase = m.M
												if v97 != 0 {
													v107 = int32(-112)
												} else {
													v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
													mBase = m.M
													if v104 != 0 {
														v105 = int32(-120)
													} else {
														v105 = int32(0)
													}
													v107 = v105
												}
											}
										}
									} else {
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
										if v81 != 0 {
											v87 = F_sp_copy(m, l0, v11+int32(2064))
											mBase = m.M
											if v87 != 0 {
												v88 = int32(-110)
											} else {
												v88 = int32(0)
											}
											if l3 == int32(0) {
												v107 = v88
											} else {
												if v87 != 0 {
													v107 = v88
												} else {
													v92 = v11 + int32(4128)
													v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
													mBase = m.M
													if v97 != 0 {
														v107 = int32(-112)
													} else {
														v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
														mBase = m.M
														if v104 != 0 {
															v105 = int32(-120)
														} else {
															v105 = int32(0)
														}
														v107 = v105
													}
												}
											}
										} else {
											v107 = int32(0)
										}
									}
								}
							}
						} else {
							if v29 != 0 {
								v79 = int32(-111)
								if v79|v6 != 0 {
									v107 = v79
								} else {
									if l3 != 0 {
										v87 = F_sp_copy(m, l0, v11+int32(2064))
										mBase = m.M
										if v87 != 0 {
											v88 = int32(-110)
										} else {
											v88 = int32(0)
										}
										if l3 == int32(0) {
											v107 = v88
										} else {
											if v87 != 0 {
												v107 = v88
											} else {
												v92 = v11 + int32(4128)
												v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
												mBase = m.M
												if v97 != 0 {
													v107 = int32(-112)
												} else {
													v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
													mBase = m.M
													if v104 != 0 {
														v105 = int32(-120)
													} else {
														v105 = int32(0)
													}
													v107 = v105
												}
											}
										}
									} else {
										v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
										if v81 != 0 {
											v87 = F_sp_copy(m, l0, v11+int32(2064))
											mBase = m.M
											if v87 != 0 {
												v88 = int32(-110)
											} else {
												v88 = int32(0)
											}
											if l3 == int32(0) {
												v107 = v88
											} else {
												if v87 != 0 {
													v107 = v88
												} else {
													v92 = v11 + int32(4128)
													v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
													mBase = m.M
													if v97 != 0 {
														v107 = int32(-112)
													} else {
														v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
														mBase = m.M
														if v104 != 0 {
															v105 = int32(-120)
														} else {
															v105 = int32(0)
														}
														v107 = v105
													}
												}
											}
										} else {
											v107 = int32(0)
										}
									}
								}
							} else {
								v53 = F_sp_cmp_d(m, v11+int32(4128), int32(2))
								mBase = m.M
								if v53 == int32(-1) {
									v107 = int32(-120)
								} else {
									v59 = F_sp_copy(m, l0, v11+int32(2064))
									mBase = m.M
									if v59 != 0 {
										v107 = int32(-110)
									} else {
										v62 = v11 + int32(2064)
										v66 = F_sp_sub_d(m, v62, int32(2), v62)
										mBase = m.M
										if v66 != 0 {
											v107 = int32(-114)
										} else {
											v74 = F_sp_cmp(m, v11+int32(4128), v11+int32(2064))
											mBase = m.M
											if v74 == int32(1) {
												v77 = int32(-120)
											} else {
												v77 = int32(0)
											}
											v79 = v77
											if v79|v6 != 0 {
												v107 = v79
											} else {
												if l3 != 0 {
													v87 = F_sp_copy(m, l0, v11+int32(2064))
													mBase = m.M
													if v87 != 0 {
														v88 = int32(-110)
													} else {
														v88 = int32(0)
													}
													if l3 == int32(0) {
														v107 = v88
													} else {
														if v87 != 0 {
															v107 = v88
														} else {
															v92 = v11 + int32(4128)
															v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
															mBase = m.M
															if v97 != 0 {
																v107 = int32(-112)
															} else {
																v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
																mBase = m.M
																if v104 != 0 {
																	v105 = int32(-120)
																} else {
																	v105 = int32(0)
																}
																v107 = v105
															}
														}
													}
												} else {
													v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
													if v81 != 0 {
														v87 = F_sp_copy(m, l0, v11+int32(2064))
														mBase = m.M
														if v87 != 0 {
															v88 = int32(-110)
														} else {
															v88 = int32(0)
														}
														if l3 == int32(0) {
															v107 = v88
														} else {
															if v87 != 0 {
																v107 = v88
															} else {
																v92 = v11 + int32(4128)
																v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
																mBase = m.M
																if v97 != 0 {
																	v107 = int32(-112)
																} else {
																	v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
																	mBase = m.M
																	if v104 != 0 {
																		v105 = int32(-120)
																	} else {
																		v105 = int32(0)
																	}
																	v107 = v105
																}
															}
														}
													} else {
														v107 = int32(0)
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v32 = F_sp_read_unsigned_bin(m, v11, l3, l4)
						mBase = m.M
						if v32 == int32(0) {
							v53 = F_sp_cmp_d(m, v11+int32(4128), int32(2))
							mBase = m.M
							if v53 == int32(-1) {
								v107 = int32(-120)
							} else {
								v59 = F_sp_copy(m, l0, v11+int32(2064))
								mBase = m.M
								if v59 != 0 {
									v107 = int32(-110)
								} else {
									v62 = v11 + int32(2064)
									v66 = F_sp_sub_d(m, v62, int32(2), v62)
									mBase = m.M
									if v66 != 0 {
										v107 = int32(-114)
									} else {
										v74 = F_sp_cmp(m, v11+int32(4128), v11+int32(2064))
										mBase = m.M
										if v74 == int32(1) {
											v77 = int32(-120)
										} else {
											v77 = int32(0)
										}
										v79 = v77
										if v79|v6 != 0 {
											v107 = v79
										} else {
											if l3 != 0 {
												v87 = F_sp_copy(m, l0, v11+int32(2064))
												mBase = m.M
												if v87 != 0 {
													v88 = int32(-110)
												} else {
													v88 = int32(0)
												}
												if l3 == int32(0) {
													v107 = v88
												} else {
													if v87 != 0 {
														v107 = v88
													} else {
														v92 = v11 + int32(4128)
														v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
														mBase = m.M
														if v97 != 0 {
															v107 = int32(-112)
														} else {
															v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
															mBase = m.M
															if v104 != 0 {
																v105 = int32(-120)
															} else {
																v105 = int32(0)
															}
															v107 = v105
														}
													}
												}
											} else {
												v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
												if v81 != 0 {
													v87 = F_sp_copy(m, l0, v11+int32(2064))
													mBase = m.M
													if v87 != 0 {
														v88 = int32(-110)
													} else {
														v88 = int32(0)
													}
													if l3 == int32(0) {
														v107 = v88
													} else {
														if v87 != 0 {
															v107 = v88
														} else {
															v92 = v11 + int32(4128)
															v97 = F_sp_exptmod(m, v92, v11, v11+int32(2064), v92)
															mBase = m.M
															if v97 != 0 {
																v107 = int32(-112)
															} else {
																v104 = F_sp_cmp_d(m, v11+int32(4128), int32(1))
																mBase = m.M
																if v104 != 0 {
																	v105 = int32(-120)
																} else {
																	v105 = int32(0)
																}
																v107 = v105
															}
														}
													}
												} else {
													v107 = int32(0)
												}
											}
										}
									}
								}
							}
						} else {
							v107 = int32(-111)
						}
					}
				}
				F_sp_clear(m, v11+int32(4128))
				mBase = m.M
				F_sp_clear(m, v11+int32(2064))
				mBase = m.M
				F_sp_clear(m, v11)
				mBase = m.M
				v117 = v107
			}
		}
	}
	m.G0 = v11 + int32(6192)
	return v117
}
func F_wc_DhGetNamedKeyParamSize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = base.B2i32(l0 == int32(256))
	if l1 != 0 {
		if l0 == int32(256) {
			v9 = int32(256)
		} else {
			v9 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
	} else {
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v6
	} else {
	}
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	} else {
	}
	return int32(0)
}
func F_wc_DhKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v33 = v11
	} else {
		if l1 == int32(0) {
			v33 = v11
		} else {
			if l2 == int32(0) {
				v33 = v11
			} else {
				base.MemoryFill(m, v9, int32(0), int32(112))
				v21 = int32(8)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v21)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 1))) = uint8(v21)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = l2 + int32(2060)
				v32 = F_GetASN_Items(m, int32(15940704), v9, int32(4), int32(1), l0, l1, l3)
				mBase = m.M
				v33 = v32
			}
		}
	}
	m.G0 = v9 + int32(112)
	return v33
}
func F_wc_EccPublicKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	v7 = m.G0
	v9 = v7 - int32(240)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v108 = v11
	} else {
		if l1 == int32(0) {
			v108 = v11
		} else {
			if l2 == int32(0) {
				v108 = v11
			} else {
				if l3 == int32(0) {
					v108 = v11
				} else {
					v20 = int32(0)
					base.MemoryFill(m, v9, v20, int32(168))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4))) = int32(3)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = int32(7)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = int32(15940126)
					v29 = int32(6)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v29)
					v34 = F_GetASN_Items(m, int32(15942208), v9, v29, int32(1), l0, l1, l3)
					mBase = m.M
					if v34 == v20 {
						v55 = v9 + int32(140)
						v56 = v9 + int32(84)
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 25, 1))))
						if v57 == int32(0) {
							v108 = int32(-140)
						} else {
							v61 = int32(-144)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
							v65 = v9 + int32(236)
							if v62 <= int32(2131000839) {
								if v62 == int32(0) {
									v93 = int32(-173)
								} else {
									if v62 != int32(1229554967) {
										if v62 != int32(1246332183) {
											v93 = int32(-174)
										} else {
											v86 = int32(18537492)
											if v65 != 0 {
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
											} else {
											}
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
											v93 = v91
										}
									} else {
										v86 = int32(18537544)
										if v65 != 0 {
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
										} else {
										}
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
										v93 = v91
									}
								}
							} else {
								switch v62 - int32(2131000840) {
								case 0:
									v86 = int32(18537648)
									if v65 != 0 {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
									} else {
									}
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
									v93 = v91
								case 1:
									v86 = int32(18537596)
									if v65 != 0 {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
									} else {
									}
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
									v93 = v91
								case 2:
									v86 = int32(18537440)
									if v65 != 0 {
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
									} else {
									}
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
									v93 = v91
								default:
									v93 = int32(-174)
								}
							}
							if v93 < int32(0) {
								v108 = v61
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 4)))
								if v96 == int32(0) {
									v108 = v61
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
									v104 = F_wc_ecc_import_x963_ex2(m, v101, v102, l2, v93, int32(1))
									mBase = m.M
									if v104 != 0 {
										v105 = int32(-171)
									} else {
										v105 = int32(0)
									}
									v108 = v105
								}
							}
						}
					} else {
						base.MemoryFill(m, v9, int32(0), int32(224))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = int32(3)
						v49 = F_GetASN_Items(m, int32(15942176), v9, int32(8), int32(1), l0, l1, l3)
						mBase = m.M
						if v49 != 0 {
							v108 = int32(-140)
						} else {
							v55 = v9 + int32(196)
							v56 = v9 + int32(112)
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 25, 1))))
							if v57 == int32(0) {
								v108 = int32(-140)
							} else {
								v61 = int32(-144)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
								v65 = v9 + int32(236)
								if v62 <= int32(2131000839) {
									if v62 == int32(0) {
										v93 = int32(-173)
									} else {
										if v62 != int32(1229554967) {
											if v62 != int32(1246332183) {
												v93 = int32(-174)
											} else {
												v86 = int32(18537492)
												if v65 != 0 {
													v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
												} else {
												}
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
												v93 = v91
											}
										} else {
											v86 = int32(18537544)
											if v65 != 0 {
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
											} else {
											}
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
											v93 = v91
										}
									}
								} else {
									switch v62 - int32(2131000840) {
									case 0:
										v86 = int32(18537648)
										if v65 != 0 {
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
										} else {
										}
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
										v93 = v91
									case 1:
										v86 = int32(18537596)
										if v65 != 0 {
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
										} else {
										}
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
										v93 = v91
									case 2:
										v86 = int32(18537440)
										if v65 != 0 {
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v87
										} else {
										}
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
										v93 = v91
									default:
										v93 = int32(-174)
									}
								}
								if v93 < int32(0) {
									v108 = v61
								} else {
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 4)))
									if v96 == int32(0) {
										v108 = v61
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
										v104 = F_wc_ecc_import_x963_ex2(m, v101, v102, l2, v93, int32(1))
										mBase = m.M
										if v104 != 0 {
											v105 = int32(-171)
										} else {
											v105 = int32(0)
										}
										v108 = v105
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v9 + int32(240)
	return v108
}
func F_wc_EncodeName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	v4 = l3
	v6 = l2 & int32(255)
	v8 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	v16 = int32(8953149)
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8953149, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v17)
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8953149, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 2))) = uint16(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v8
	v23 = int32(-173)
	if l0 == v8 {
		v78 = v23
		v79 = v8
	} else {
		if l1 == int32(0) {
			v78 = v23
			v79 = v8
		} else {
			v30 = int32(0)
			base.MemoryFill(m, v14+int32(32), v30, int32(80))
			v34 = F_strlen(m, l1)
			mBase = m.M
			base.Simd_p_fx379(m, v14)
			switch v4 - int32(18) {
			case 0:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15942569)
			case 1:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15942599)
			case 2:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15942589)
			case 3, 4, 5, 6:
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v4)
				v60 = v6
				v61 = int32(3)
				v62 = v14 + int32(12)
			case 7:
				v60 = v6
				v61 = int32(10)
				v62 = int32(15942579)
			default:
				if v4 != int32(152) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v4)
					v60 = v6
					v61 = int32(3)
					v62 = v14 + int32(12)
				} else {
					v60 = int32(22)
					v61 = int32(9)
					v62 = int32(15942560)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v61
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = v62
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 29, 1))) = uint8(v60)
			v75 = F_SizeASN_Items(m, v14+int32(16), v14+int32(32), int32(4), v14+int32(8))
			mBase = m.M
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v78 = v75
			v79 = v76
		}
	}
	if base.Ui32(int32(128)) < base.Ui32(v79) {
		v84 = int32(-132)
	} else {
		v84 = v78
	}
	if v78 != 0 {
		v85 = v78
	} else {
		v85 = v84
	}
	if v85 == int32(0) {
		v88 = int32(16)
		v95 = F_SetASN_Items(m, v14+v88, v14+int32(32), int32(4), l0+v88)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v79
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v4
		v100 = v79
	} else {
		v100 = v85
	}
	m.G0 = v14 + int32(112)
	return v100
}
func F_wc_GetSubjectPubKeyInfoDerFromCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	v5 = int32(0)
	v15, v15__h = 0x0, 0x0
	v18 = m.G0
	v20 = v18 - int32(1440)
	m.G0 = v20
	v22 = int32(-173)
	if l0 == v5 {
		v302 = v22
		m.G0 = v20 + int32(1440)
		return v302
	} else {
		if l1 == int32(0) {
			v302 = v22
			m.G0 = v20 + int32(1440)
			return v302
		} else {
			if l3 == int32(0) {
				v302 = v22
				m.G0 = v20 + int32(1440)
				return v302
			} else {
				v30 = v20 + int32(16)
				v31 = int32(0)
				base.MemoryFill(m, v30, v31, int32(1420))
				v34, v34__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v20, int32(1288), v34, v34__h)
				v37 = int32(12)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1164, 1))) = uint8(v37)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1152, 1))) = uint8(v37)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1140, 1))) = uint8(v37)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1128, 1))) = uint8(v37)
				v45 = int32(19)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1116, 1))) = uint8(v45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1104, 1))) = uint8(v37)
				v49 = int32(127)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1022, 2))) = uint16(v49)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 868, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 860, 4))) = l0
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 132, 1))) = uint8(v37)
				base.Simd_p_v128_store(m, v20, int32(1272), v15, v15__h)
				base.Simd_p_v128_store(m, v20, int32(1304), v15, v15__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1320, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1292, 4))) = int32(-2)
				v71 = F_DecodeCertInternal(m, v30, v31, v31, v20+v37, int32(1), v31)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					if v71 < int32(0) {
						v278 = v5
						v281 = v71
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 864, 4))) = v71
						v78 = int32(-140)
						if base.Ui32(l1) <= base.Ui32(v71) {
							v278 = v5
							v281 = v78
						} else {
							v80 = l0 + v71
							v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
							if v81 != int32(48) {
								v278 = v5
								v281 = v78
							} else {
								v85 = v71 + int32(2)
								if base.Ui32(l1) < base.Ui32(v85) {
									v278 = v5
									v281 = v78
								} else {
									v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1, 1))))
									v88 = base.I32_extend8_s(v87)
									if int32(0) <= v88 {
										v247 = v87
										v250 = v85
										if base.Ui32(l1) < base.Ui32(v247+v250) {
											v278 = v5
											v281 = v78
										} else {
											v262 = v250 - v71 + v247
											if l2 == int32(0) {
												v278 = v262
												v281 = v247
											} else {
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												if base.Ui32(v265) < base.Ui32(v262) {
													v278 = v262
													v281 = int32(-132)
												} else {
													if v262 == int32(0) {
													} else {
														base.MemoryCopy(m, l2, v80, v262)
													}
													v278 = v262
													v281 = v247
												}
											}
										}
									} else {
										v92 = v87 & int32(127)
										if v88 != int32(-128) {
											if v92 == int32(1) {
												v110 = v71 + int32(3)
												if base.Ui32(v110) <= base.Ui32(l1) {
													v113 = int32(128)
													v114 = v110
													v115 = int32(3)
													v116 = v87 & v115
													if base.Ui32(v115) <= base.Ui32(v92-int32(1)) {
														v123 = v87 & int32(124)
														v126 = v71 + v123 + int32(2)
														v132 = v123
														for {
															v145 = v132 - int32(4)
															if v145 != 0 {
																v132 = v145
																continue
															} else {
																break
															}
															break
														}
														v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v126-int32(4))), 0, 4)))
														v155 = int32(8)
														v159 = int32(base.Ui32((v149^base.I32_rotr(v149, int32(16)))&int32(-16711936))>>(uint(v155)%32)) ^ base.I32_rotr(v149, v155)
														if v116 == int32(0) {
															v210 = v159
														} else {
															v167 = v159
															v170 = v126
															v180 = l0 + v170
															v185 = v167
															v193 = v116
															for {
																v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
																v200 = v197 | v185<<(uint(int32(8))%32)
																v201 = int32(1)
																v204 = v193 - v201
																if v204 != 0 {
																	v180 = v180 + v201
																	v185 = v200
																	v193 = v204
																	continue
																} else {
																	break
																}
																break
															}
															v210 = v200
														}
													} else {
														v167 = int32(0)
														v170 = v85
														v180 = l0 + v170
														v185 = v167
														v193 = v116
														for {
															v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
															v200 = v197 | v185<<(uint(int32(8))%32)
															v201 = int32(1)
															v204 = v193 - v201
															if v204 != 0 {
																v180 = v180 + v201
																v185 = v200
																v193 = v204
																continue
															} else {
																break
															}
															break
														}
														v210 = v200
													}
													v227 = v210
													v230 = v114
													v234 = v113
													if v227 < int32(0) {
														v278 = v5
														v281 = v78
													} else {
														if base.Ui32(v234) <= base.Ui32(v227) {
															v247 = v227
															v250 = v230
															if base.Ui32(l1) < base.Ui32(v247+v250) {
																v278 = v5
																v281 = v78
															} else {
																v262 = v250 - v71 + v247
																if l2 == int32(0) {
																	v278 = v262
																	v281 = v247
																} else {
																	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																	if base.Ui32(v265) < base.Ui32(v262) {
																		v278 = v262
																		v281 = int32(-132)
																	} else {
																		if v262 == int32(0) {
																		} else {
																			base.MemoryCopy(m, l2, v80, v262)
																		}
																		v278 = v262
																		v281 = v247
																	}
																}
															}
														} else {
															v278 = v5
															v281 = v78
														}
													}
												} else {
													v278 = v5
													v281 = v78
												}
											} else {
												if base.Ui32(int32(4)) < base.Ui32(v92) {
													v278 = v5
													v281 = v78
												} else {
													v105 = int32(1) << (uint(v92<<(uint(int32(3))%32)-int32(8)) % 32)
													v106 = v85 + v92
													if base.Ui32(v106) <= base.Ui32(l1) {
														if v92 != 0 {
															v113 = v105
															v114 = v106
															v115 = int32(3)
															v116 = v87 & v115
															if base.Ui32(v115) <= base.Ui32(v92-int32(1)) {
																v123 = v87 & int32(124)
																v126 = v71 + v123 + int32(2)
																v132 = v123
																for {
																	v145 = v132 - int32(4)
																	if v145 != 0 {
																		v132 = v145
																		continue
																	} else {
																		break
																	}
																	break
																}
																v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v126-int32(4))), 0, 4)))
																v155 = int32(8)
																v159 = int32(base.Ui32((v149^base.I32_rotr(v149, int32(16)))&int32(-16711936))>>(uint(v155)%32)) ^ base.I32_rotr(v149, v155)
																if v116 == int32(0) {
																	v210 = v159
																} else {
																	v167 = v159
																	v170 = v126
																	v180 = l0 + v170
																	v185 = v167
																	v193 = v116
																	for {
																		v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
																		v200 = v197 | v185<<(uint(int32(8))%32)
																		v201 = int32(1)
																		v204 = v193 - v201
																		if v204 != 0 {
																			v180 = v180 + v201
																			v185 = v200
																			v193 = v204
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v210 = v200
																}
															} else {
																v167 = int32(0)
																v170 = v85
																v180 = l0 + v170
																v185 = v167
																v193 = v116
																for {
																	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
																	v200 = v197 | v185<<(uint(int32(8))%32)
																	v201 = int32(1)
																	v204 = v193 - v201
																	if v204 != 0 {
																		v180 = v180 + v201
																		v185 = v200
																		v193 = v204
																		continue
																	} else {
																		break
																	}
																	break
																}
																v210 = v200
															}
															v227 = v210
															v230 = v114
															v234 = v113
														} else {
															v227 = int32(0)
															v230 = v85
															v234 = v105
														}
														if v227 < int32(0) {
															v278 = v5
															v281 = v78
														} else {
															if base.Ui32(v234) <= base.Ui32(v227) {
																v247 = v227
																v250 = v230
																if base.Ui32(l1) < base.Ui32(v247+v250) {
																	v278 = v5
																	v281 = v78
																} else {
																	v262 = v250 - v71 + v247
																	if l2 == int32(0) {
																		v278 = v262
																		v281 = v247
																	} else {
																		v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		if base.Ui32(v265) < base.Ui32(v262) {
																			v278 = v262
																			v281 = int32(-132)
																		} else {
																			if v262 == int32(0) {
																			} else {
																				base.MemoryCopy(m, l2, v80, v262)
																			}
																			v278 = v262
																			v281 = v247
																		}
																	}
																}
															} else {
																v278 = v5
																v281 = v78
															}
														}
													} else {
														v278 = v5
														v281 = v78
													}
												}
											}
										} else {
											v105 = v5
											v106 = v85 + v92
											if base.Ui32(v106) <= base.Ui32(l1) {
												if v92 != 0 {
													v113 = v105
													v114 = v106
													v115 = int32(3)
													v116 = v87 & v115
													if base.Ui32(v115) <= base.Ui32(v92-int32(1)) {
														v123 = v87 & int32(124)
														v126 = v71 + v123 + int32(2)
														v132 = v123
														for {
															v145 = v132 - int32(4)
															if v145 != 0 {
																v132 = v145
																continue
															} else {
																break
															}
															break
														}
														v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v126-int32(4))), 0, 4)))
														v155 = int32(8)
														v159 = int32(base.Ui32((v149^base.I32_rotr(v149, int32(16)))&int32(-16711936))>>(uint(v155)%32)) ^ base.I32_rotr(v149, v155)
														if v116 == int32(0) {
															v210 = v159
														} else {
															v167 = v159
															v170 = v126
															v180 = l0 + v170
															v185 = v167
															v193 = v116
															for {
																v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
																v200 = v197 | v185<<(uint(int32(8))%32)
																v201 = int32(1)
																v204 = v193 - v201
																if v204 != 0 {
																	v180 = v180 + v201
																	v185 = v200
																	v193 = v204
																	continue
																} else {
																	break
																}
																break
															}
															v210 = v200
														}
													} else {
														v167 = int32(0)
														v170 = v85
														v180 = l0 + v170
														v185 = v167
														v193 = v116
														for {
															v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
															v200 = v197 | v185<<(uint(int32(8))%32)
															v201 = int32(1)
															v204 = v193 - v201
															if v204 != 0 {
																v180 = v180 + v201
																v185 = v200
																v193 = v204
																continue
															} else {
																break
															}
															break
														}
														v210 = v200
													}
													v227 = v210
													v230 = v114
													v234 = v113
												} else {
													v227 = int32(0)
													v230 = v85
													v234 = v105
												}
												if v227 < int32(0) {
													v278 = v5
													v281 = v78
												} else {
													if base.Ui32(v234) <= base.Ui32(v227) {
														v247 = v227
														v250 = v230
														if base.Ui32(l1) < base.Ui32(v247+v250) {
															v278 = v5
															v281 = v78
														} else {
															v262 = v250 - v71 + v247
															if l2 == int32(0) {
																v278 = v262
																v281 = v247
															} else {
																v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																if base.Ui32(v265) < base.Ui32(v262) {
																	v278 = v262
																	v281 = int32(-132)
																} else {
																	if v262 == int32(0) {
																	} else {
																		base.MemoryCopy(m, l2, v80, v262)
																	}
																	v278 = v262
																	v281 = v247
																}
															}
														}
													} else {
														v278 = v5
														v281 = v78
													}
												}
											} else {
												v278 = v5
												v281 = v78
											}
										}
									}
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v278
					F_FreeDecodedCert(m, v20+int32(16))
					mBase = m.M
					v295 = m.ExcPending
					if v295 != 0 {
						return int32(0)
					} else {
						v302 = v281 & (v281 >> (uint(int32(31)) % 32))
						m.G0 = v20 + int32(1440)
						return v302
					}
				}
			}
		}
	}
}
func F_wc_GetTime(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v39 int64
	_ = v39
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if base.Ui32(l1) < base.Ui32(int32(8)) {
			return int32(-132)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998076, 0, 4)))
			if v12 != 0 {
				v14 = m.T0[v12].(func(*base.Module, int32) int64)(m, int32(0))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					v39 = v14
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v39
					return int32(0)
				}
			} else {
				v21 = m.G0
				v23 = v21 - int32(16)
				m.G0 = v23
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = int64(0)
				v28 = int64(1000000000)
				v31 = F___wasi_clock_time_get(m, int32(0), v28, v23+int32(8))
				mBase = m.M
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
				v34 = base.I64_div_u_s(v32, v28)
				m.G0 = v23 + int32(16)
				v39 = v34
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v39
				return int32(0)
			}
		}
	}
}
func F_wc_GmacSetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v204 int32
	_ = v204
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v487 int32
	_ = v487
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v573 int32
	_ = v573
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v616 int32
	_ = v616
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v659 int32
	_ = v659
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v699 int32
	_ = v699
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v729 int32
	_ = v729
	var v738 int32
	_ = v738
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v794 int32
	_ = v794
	var v803 int32
	_ = v803
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v901 int32
	_ = v901
	var v907 int32
	_ = v907
	var v915 int32
	_ = v915
	var v924 int32
	_ = v924
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v948 int32
	_ = v948
	var v954 int32
	_ = v954
	var v962 int32
	_ = v962
	var v971 int32
	_ = v971
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v995 int32
	_ = v995
	var v1001 int32
	_ = v1001
	var v1009 int32
	_ = v1009
	var v1018 int32
	_ = v1018
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1056 int32
	_ = v1056
	var v1065 int32
	_ = v1065
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1089 int32
	_ = v1089
	var v1095 int32
	_ = v1095
	var v1103 int32
	_ = v1103
	var v1112 int32
	_ = v1112
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1129 int32
	_ = v1129
	var v1136 int32
	_ = v1136
	var v1142 int32
	_ = v1142
	var v1150 int32
	_ = v1150
	var v1159 int32
	_ = v1159
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1214 int32
	_ = v1214
	var v1223 int32
	_ = v1223
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1241 int32
	_ = v1241
	var v1262 int32
	_ = v1262
	var v1553 int32
	_ = v1553
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1574 int32
	_ = v1574
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v1574 = v12
	} else {
		if l1 == int32(0) {
			v1574 = v12
		} else {
			v17 = int32(16)
			v18 = l2 - v17
			if base.Ui32(v17) < base.Ui32(v18) {
				v1574 = v12
			} else {
				if int32(1)<<(uint(v18)%32)&int32(65793) == int32(0) {
					v1574 = v12
				} else {
					v27 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v27
					v29, v29__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(308), v29, v29__h)
					base.Simd_p_v128_store(m, v10, v27, v7, v7__h)
					v46 = int32(-173)
					v47 = int32(16)
					v48 = l2 - v47
					if base.Ui32(v47) < base.Ui32(v48) {
						v1553 = v46
					} else {
						if int32(1)<<(uint(v48)%32)&int32(65793) == int32(0) {
							v1553 = v46
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = int32(0)
							v61 = int32(base.Ui32(l2) >> (uint(int32(2)) % 32))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v61 + int32(6)
							v66 = l0 + int32(248)
							if v10 != 0 {
								v67 = int32(0)
								base.Simd_p_fx0(m, v10, v66)
							} else {
								v71, v71__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v66, int32(0), v71, v71__h)
							}
							v74 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v74
							v77 = base.B2i32(l2 == v74)
							if v77 == v74 {
								base.MemoryCopy(m, l0, l1, l2)
							} else {
							}
							if v61 != 0 {
								if base.Ui32(int32(16)) <= base.Ui32(l2) {
									v84 = v61 & int32(60)
									v88 = l0
									v91 = v84
									for {
										v101 = int32(0)
										base.Simd_p_fx41(m, v88, v29, v29__h)
										v110 = v91 - int32(4)
										if v110 != 0 {
											v88 = v88 + int32(16)
											v91 = v110
											continue
										} else {
											break
										}
										break
									}
									if v61 == v84 {
									} else {
										v120 = v84
										v135 = l0 + v120<<(uint(int32(2))%32)
										v139 = v61 - v120
										for {
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
											v154 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(base.Ui32((v148^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v154)%32)) ^ base.I32_rotr(v148, v154)
											v163 = v139 - int32(1)
											if v163 != 0 {
												v135 = v135 + int32(4)
												v139 = v163
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v120 = v27
									v135 = l0 + v120<<(uint(int32(2))%32)
									v139 = v61 - v120
									for {
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
										v154 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(base.Ui32((v148^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v154)%32)) ^ base.I32_rotr(v148, v154)
										v163 = v139 - int32(1)
										if v163 != 0 {
											v135 = v135 + int32(4)
											v139 = v163
											continue
										} else {
											break
										}
										break
									}
								}
								if v77 == int32(0) {
									base.MemoryCopy(m, l0, l1, l2)
								} else {
								}
								if base.Ui32(int32(16)) <= base.Ui32(l2) {
									v187 = v61 & int32(60)
									v191 = l0
									v194 = v187
									for {
										v204 = int32(0)
										base.Simd_p_fx41(m, v191, v29, v29__h)
										v213 = v194 - int32(4)
										if v213 != 0 {
											v191 = v191 + int32(16)
											v194 = v213
											continue
										} else {
											break
										}
										break
									}
									if v187 == v61 {
									} else {
										v216 = v187
										v238 = l0 + v216<<(uint(int32(2))%32)
										v242 = v61 - v216
										for {
											v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
											v257 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = int32(base.Ui32((v251^base.I32_rotr(v251, int32(16)))&int32(-16711936))>>(uint(v257)%32)) ^ base.I32_rotr(v251, v257)
											v266 = v242 - int32(1)
											if v266 != 0 {
												v238 = v238 + int32(4)
												v242 = v266
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v216 = int32(0)
									v238 = l0 + v216<<(uint(int32(2))%32)
									v242 = v61 - v216
									for {
										v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
										v257 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = int32(base.Ui32((v251^base.I32_rotr(v251, int32(16)))&int32(-16711936))>>(uint(v257)%32)) ^ base.I32_rotr(v251, v257)
										v266 = v242 - int32(1)
										if v266 != 0 {
											v238 = v238 + int32(4)
											v242 = v266
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if l2 == v74 {
								} else {
									base.MemoryCopy(m, l0, l1, l2)
								}
							}
							switch l2 - int32(16) {
							case 0:
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v287 = int32(15931136)
								v288 = int32(15933184)
								v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v290 = int32(14)
								v292 = int32(1020)
								v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v289)>>(uint(v290)%32))&v292)), 3, 1))))
								v296 = int32(24)
								v300 = int32(15934208)
								v301 = int32(6)
								v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v289)>>(uint(v301)%32))&v292)), 2, 1))))
								v307 = int32(16)
								v310 = int32(255)
								v312 = int32(2)
								v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v289&v310<<(uint(v312)%32))), 1, 1))))
								v316 = int32(8)
								v320 = int32(15932160)
								v321 = int32(22)
								v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v289)>>(uint(v321)%32))&v292)), 0, 1))))
								v327 = v286 ^ v295<<(uint(v296)%32) ^ v306<<(uint(v307)%32) ^ v315<<(uint(v316)%32) ^ v326
								v329 = v327 ^ int32(16777216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v329
								v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v332 = v329 ^ v331
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v332
								v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v335 = v334 ^ v332
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v335
								v337 = v289 ^ v335
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v337
								v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v337)>>(uint(v321)%32))&v292)), 0, 1))))
								v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v337)>>(uint(v301)%32))&v292)), 2, 1))))
								v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v337)>>(uint(v290)%32))&v292)), 3, 1))))
								v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v337&v310<<(uint(v312)%32))), 1, 1))))
								v372 = v327 ^ (v344 | (v350<<(uint(v307)%32) | v358<<(uint(v296)%32) | v367<<(uint(v316)%32)))
								v374 = v372 ^ int32(50331648)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v374
								v376 = v374 ^ v334
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v376
								v378 = v332 ^ v374
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v378
								v380 = v337 ^ v376
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v380
								v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v380)>>(uint(v321)%32))&v292)), 0, 1))))
								v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v380)>>(uint(v301)%32))&v292)), 2, 1))))
								v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v380)>>(uint(v290)%32))&v292)), 3, 1))))
								v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v380&v310<<(uint(v312)%32))), 1, 1))))
								v415 = v372 ^ (v387 | (v393<<(uint(v307)%32) | v401<<(uint(v296)%32) | v410<<(uint(v316)%32)))
								v417 = v415 ^ int32(117440512)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v417
								v419 = v417 ^ v378
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v419
								v421 = v419 ^ v337
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v421
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v419 ^ v376
								v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v421)>>(uint(v321)%32))&v292)), 0, 1))))
								v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v421)>>(uint(v301)%32))&v292)), 2, 1))))
								v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v421)>>(uint(v290)%32))&v292)), 3, 1))))
								v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v421&v310<<(uint(v312)%32))), 1, 1))))
								v458 = v415 ^ (v430 | (v436<<(uint(v307)%32) | v444<<(uint(v296)%32) | v453<<(uint(v316)%32)))
								v460 = v458 ^ int32(251658240)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v460
								v462 = v376 ^ v460
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v462
								v464 = v419 ^ v460
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v464
								v466 = v421 ^ v462
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v466
								v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v466)>>(uint(v321)%32))&v292)), 0, 1))))
								v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v466)>>(uint(v301)%32))&v292)), 2, 1))))
								v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v466)>>(uint(v290)%32))&v292)), 3, 1))))
								v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v466&v310<<(uint(v312)%32))), 1, 1))))
								v501 = v458 ^ (v473 | (v479<<(uint(v307)%32) | v487<<(uint(v296)%32) | v496<<(uint(v316)%32)))
								v503 = v501 ^ int32(520093696)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v503
								v505 = v503 ^ v464
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v505
								v507 = v505 ^ v421
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v507
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v505 ^ v462
								v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v507)>>(uint(v321)%32))&v292)), 0, 1))))
								v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v507)>>(uint(v301)%32))&v292)), 2, 1))))
								v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v507)>>(uint(v290)%32))&v292)), 3, 1))))
								v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v507&v310<<(uint(v312)%32))), 1, 1))))
								v544 = v501 ^ (v516 | (v522<<(uint(v307)%32) | v530<<(uint(v296)%32) | v539<<(uint(v316)%32)))
								v546 = v544 ^ int32(1056964608)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v546
								v548 = v462 ^ v546
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v548
								v550 = v505 ^ v546
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v550
								v552 = v507 ^ v548
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v552
								v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v552)>>(uint(v321)%32))&v292)), 0, 1))))
								v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v552)>>(uint(v301)%32))&v292)), 2, 1))))
								v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v552)>>(uint(v290)%32))&v292)), 3, 1))))
								v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v552&v310<<(uint(v312)%32))), 1, 1))))
								v587 = v544 ^ (v559 | (v565<<(uint(v307)%32) | v573<<(uint(v296)%32) | v582<<(uint(v316)%32)))
								v589 = v587 ^ int32(2130706432)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v589
								v591 = v589 ^ v550
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v591
								v593 = v507 ^ v591
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v593
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v548 ^ v591
								v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v593)>>(uint(v321)%32))&v292)), 0, 1))))
								v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v593)>>(uint(v301)%32))&v292)), 2, 1))))
								v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v593)>>(uint(v290)%32))&v292)), 3, 1))))
								v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v593&v310<<(uint(v312)%32))), 1, 1))))
								v630 = v587 ^ (v602 | (v608<<(uint(v307)%32) | v616<<(uint(v296)%32) | v625<<(uint(v316)%32)))
								v632 = v630 ^ int32(-16777216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v632
								v634 = v548 ^ v632
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v634
								v636 = v591 ^ v632
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v636
								v638 = v593 ^ v634
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v638
								v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(base.Ui32(v638)>>(uint(v321)%32))&v292)), 0, 1))))
								v651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v638)>>(uint(v301)%32))&v292)), 2, 1))))
								v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(base.Ui32(v638)>>(uint(v290)%32))&v292)), 3, 1))))
								v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v638&v310<<(uint(v312)%32))), 1, 1))))
								v673 = v630 ^ (v645 | (v651<<(uint(v307)%32) | v659<<(uint(v296)%32) | v668<<(uint(v316)%32)))
								v675 = v673 ^ int32(-469762048)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v675
								v677 = v675 ^ v636
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v677
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v634 ^ v677
								v686 = v593 ^ v677
								v1184 = v686
								v1185 = v686
								v1186 = v634
								v1187 = v677
								v1189 = int32(172)
								v1190 = v673
								v1191 = int32(168)
								v1192 = int32(164)
								v1193 = int32(156)
								v1194 = int32(-771751936)
								v1196 = int32(160)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1193)), 0, 4))) = v1185
								v1200 = int32(15931136)
								v1203 = int32(1020)
								v1206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(6))%32))&v1203)), 3074, 1))))
								v1214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(14))%32))&v1203)), 2051, 1))))
								v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+v1185&int32(255)<<(uint(int32(2))%32))), 1, 1))))
								v1232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(22))%32))&v1203)), 1024, 1))))
								v1235 = v1190 ^ (v1206<<(uint(int32(16))%32) | v1214<<(uint(int32(24))%32) | v1223<<(uint(int32(8))%32) | v1232) ^ v1194
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1196)), 0, 4))) = v1235
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1192)), 0, 4))) = v1235 ^ v1187
								v1241 = v1235 ^ v1186
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1191)), 0, 4))) = v1241
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1189)), 0, 4))) = v1184 ^ v1241
							default:
							case 8:
								v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v838 = int32(15931136)
								v839 = int32(15933184)
								v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v841 = int32(14)
								v843 = int32(1020)
								v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v840)>>(uint(v841)%32))&v843)), 3, 1))))
								v847 = int32(24)
								v851 = int32(15934208)
								v852 = int32(6)
								v857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v840)>>(uint(v852)%32))&v843)), 2, 1))))
								v858 = int32(16)
								v861 = int32(255)
								v863 = int32(2)
								v866 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v840&v861<<(uint(v863)%32))), 1, 1))))
								v867 = int32(8)
								v871 = int32(15932160)
								v872 = int32(22)
								v877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v840)>>(uint(v872)%32))&v843)), 0, 1))))
								v878 = v837 ^ v846<<(uint(v847)%32) ^ v857<<(uint(v858)%32) ^ v866<<(uint(v867)%32) ^ v877
								v880 = v878 ^ int32(16777216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v880
								v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v883 = v880 ^ v882
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v883
								v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v886 = v885 ^ v883
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v886
								v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v889 = v888 ^ v886
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v889
								v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v892 = v891 ^ v889
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v892
								v894 = v840 ^ v892
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v894
								v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v894)>>(uint(v872)%32))&v843)), 0, 1))))
								v907 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v894)>>(uint(v852)%32))&v843)), 2, 1))))
								v915 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v894)>>(uint(v841)%32))&v843)), 3, 1))))
								v924 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v894&v861<<(uint(v863)%32))), 1, 1))))
								v929 = v878 ^ (v901 | (v907<<(uint(v858)%32) | v915<<(uint(v847)%32) | v924<<(uint(v867)%32)))
								v931 = v929 ^ int32(50331648)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v931
								v933 = v931 ^ v885
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v933
								v935 = v883 ^ v931
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v935
								v937 = v933 ^ v891
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v937
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v933 ^ v889
								v941 = v894 ^ v937
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v941
								v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v941)>>(uint(v872)%32))&v843)), 0, 1))))
								v954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v941)>>(uint(v852)%32))&v843)), 2, 1))))
								v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v941)>>(uint(v841)%32))&v843)), 3, 1))))
								v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v941&v861<<(uint(v863)%32))), 1, 1))))
								v976 = v929 ^ (v948 | (v954<<(uint(v858)%32) | v962<<(uint(v847)%32) | v971<<(uint(v867)%32)))
								v978 = v976 ^ int32(117440512)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v978
								v980 = v978 ^ v935
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v980
								v982 = v889 ^ v980
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v982
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v933 ^ v980
								v986 = v894 ^ v982
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v986
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v982 ^ v937
								v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v986)>>(uint(v872)%32))&v843)), 0, 1))))
								v1001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v986)>>(uint(v852)%32))&v843)), 2, 1))))
								v1009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v986)>>(uint(v841)%32))&v843)), 3, 1))))
								v1018 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v986&v861<<(uint(v863)%32))), 1, 1))))
								v1023 = v976 ^ (v995 | (v1001<<(uint(v858)%32) | v1009<<(uint(v847)%32) | v1018<<(uint(v867)%32)))
								v1025 = v1023 ^ int32(251658240)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v1025
								v1027 = v1025 ^ v891
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v1027
								v1029 = v933 ^ v1025
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v1029
								v1031 = v980 ^ v1025
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v1031
								v1033 = v986 ^ v1027
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v1033
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v982 ^ v1029
								v1042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v1033)>>(uint(v872)%32))&v843)), 0, 1))))
								v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v1033)>>(uint(v852)%32))&v843)), 2, 1))))
								v1056 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v1033)>>(uint(v841)%32))&v843)), 3, 1))))
								v1065 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v1033&v861<<(uint(v863)%32))), 1, 1))))
								v1070 = v1023 ^ (v1042 | (v1048<<(uint(v858)%32) | v1056<<(uint(v847)%32) | v1065<<(uint(v867)%32)))
								v1072 = v1070 ^ int32(520093696)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v1072
								v1074 = v1031 ^ v1072
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v1074
								v1076 = v894 ^ v1074
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v1076
								v1078 = v982 ^ v1074
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v1078
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v1074 ^ v1029
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v1078 ^ v1027
								v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v1076)>>(uint(v872)%32))&v843)), 0, 1))))
								v1095 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v1076)>>(uint(v852)%32))&v843)), 2, 1))))
								v1103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v1076)>>(uint(v841)%32))&v843)), 3, 1))))
								v1112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v1076&v861<<(uint(v863)%32))), 1, 1))))
								v1117 = v1070 ^ (v1089 | (v1095<<(uint(v858)%32) | v1103<<(uint(v847)%32) | v1112<<(uint(v867)%32)))
								v1119 = v1117 ^ int32(1056964608)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v1119
								v1121 = v1119 ^ v1029
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v1121
								v1123 = v1119 ^ v1074
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v1123
								v1125 = v1121 ^ v1027
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v1125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v1121 ^ v1078
								v1129 = v1076 ^ v1125
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v1129
								v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(base.Ui32(v1129)>>(uint(v872)%32))&v843)), 0, 1))))
								v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(base.Ui32(v1129)>>(uint(v852)%32))&v843)), 2, 1))))
								v1150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+int32(base.Ui32(v1129)>>(uint(v841)%32))&v843)), 3, 1))))
								v1159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838+v1129&v861<<(uint(v863)%32))), 1, 1))))
								v1164 = v1117 ^ (v1136 | (v1142<<(uint(v858)%32) | v1150<<(uint(v847)%32) | v1159<<(uint(v867)%32)))
								v1166 = v1164 ^ int32(2130706432)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v1166
								v1168 = v1166 ^ v1123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v1168
								v1170 = v1168 ^ v1078
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v1170
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v1121 ^ v1168
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v1170 ^ v1125
								v1184 = v1170
								v1185 = v1170 ^ v1076
								v1186 = v1121
								v1187 = v1168
								v1189 = int32(204)
								v1190 = v1164
								v1191 = int32(200)
								v1192 = int32(196)
								v1193 = int32(188)
								v1194 = int32(-16777216)
								v1196 = int32(192)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1193)), 0, 4))) = v1185
								v1200 = int32(15931136)
								v1203 = int32(1020)
								v1206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(6))%32))&v1203)), 3074, 1))))
								v1214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(14))%32))&v1203)), 2051, 1))))
								v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+v1185&int32(255)<<(uint(int32(2))%32))), 1, 1))))
								v1232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200+int32(base.Ui32(v1185)>>(uint(int32(22))%32))&v1203)), 1024, 1))))
								v1235 = v1190 ^ (v1206<<(uint(int32(16))%32) | v1214<<(uint(int32(24))%32) | v1223<<(uint(int32(8))%32) | v1232) ^ v1194
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1196)), 0, 4))) = v1235
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1192)), 0, 4))) = v1235 ^ v1187
								v1241 = v1235 ^ v1186
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1191)), 0, 4))) = v1241
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1189)), 0, 4))) = v1184 ^ v1241
							case 16:
								v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v692 = v689
								v693 = int32(-192)
								v699 = int32(15935232)
								for {
									v707 = l0 + v693
									v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
									v711 = int32(15931136)
									v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(220))), 0, 4)))
									v717 = int32(1020)
									v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+int32(base.Ui32(v714)>>(uint(int32(14))%32))&v717)), 2051, 1))))
									v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+int32(base.Ui32(v714)>>(uint(int32(6))%32))&v717)), 3074, 1))))
									v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+v714&int32(255)<<(uint(int32(2))%32))), 1, 1))))
									v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711+int32(base.Ui32(v714)>>(uint(int32(22))%32))&v717)), 1024, 1))))
									v749 = v710 ^ (v720<<(uint(int32(24))%32) ^ v692 ^ v729<<(uint(int32(16))%32) ^ v738<<(uint(int32(8))%32) ^ v747)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(224))), 0, 4))) = v749
									v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(196))), 0, 4)))
									v756 = v755 ^ v749
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(228))), 0, 4))) = v756
									v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(200))), 0, 4)))
									v763 = v762 ^ v756
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(232))), 0, 4))) = v763
									v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(204))), 0, 4)))
									v770 = v769 ^ v763
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(236))), 0, 4))) = v770
									if v693 == int32(0) {
										break
									} else {
										v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(208))), 0, 4)))
										v779 = int32(15931136)
										v782 = int32(1020)
										v785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+int32(base.Ui32(v770)>>(uint(int32(22))%32))&v782)), 2051, 1))))
										v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+int32(base.Ui32(v770)>>(uint(int32(14))%32))&v782)), 3074, 1))))
										v803 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+int32(base.Ui32(v770)>>(uint(int32(6))%32))&v782)), 1, 1))))
										v812 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+v770&int32(255)<<(uint(int32(2))%32))), 1024, 1))))
										v813 = v778 ^ v785<<(uint(int32(24))%32) ^ v794<<(uint(int32(16))%32) ^ v803<<(uint(int32(8))%32) ^ v812
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(240))), 0, 4))) = v813
										v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(212))), 0, 4)))
										v820 = v819 ^ v813
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(244))), 0, 4))) = v820
										v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(216))), 0, 4)))
										v827 = v826 ^ v820
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(248))), 0, 4))) = v827
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707+int32(252))), 0, 4))) = v714 ^ v827
										v692 = v749
										v693 = v693 + int32(32)
										v699 = v699 + int32(4)
										continue
									}
									break
								}
							}
							v1262 = base.AtomicFence(m)
							v1553 = int32(0)
						}
					}
					if v1553 != 0 {
						v1574 = v1553
					} else {
						v1560 = int32(-226)
						v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
						if base.Ui32(int32(15)) < base.Ui32(v1561) {
							v1574 = v1560
						} else {
							v1565 = int32(base.Ui32(v1561) >> (uint(int32(1)) % 32))
							if v1565 == int32(0) {
								v1574 = v1560
							} else {
								F_AesEncrypt_C(m, l0, v10, l0+int32(292), v1565, int32(18998072))
								mBase = m.M
								v1574 = int32(0)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v1574
}
func F_wc_HKDF_Expand(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v160 int32
	_ = v160
	v11, v11__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(656)
	m.G0 = v16
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))) = uint8(v18)
	v20 = int32(-173)
	v22 = l0 - int32(3)
	if base.Ui32(int32(5)) < base.Ui32(v22) {
		v160 = v20
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v160
L2:
	;
	m.G0 = v16 + int32(656)
	goto L1
L3:
	;
	if l5 == int32(0) {
		v160 = v20
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15988472)+v22)), 0, 1))))
	v31 = base.I32_div_u_s(l6, v30)
	if base.Ui32(int32(255)) < base.Ui32(v31+base.B2i32(l6 != v31*v30)) {
		v160 = v20
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v39 = int32(0)
	base.MemoryFill(m, v16+int32(16), v39, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 560, 4))) = int32(0)
	v43, v43__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(576), v43, v43__h)
	base.Simd_p_v128_store(m, v16, int32(592), v11, v11__h)
	base.Simd_p_v128_store(m, v16, int32(608), v11, v11__h)
	base.Simd_p_v128_store(m, v16, int32(624), v11, v11__h)
	if l6 == v39 {
		v133 = v39
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v138 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v16, int32(624), v11, v11__h)
	base.Simd_p_v128_store(m, v16, int32(608), v11, v11__h)
	base.Simd_p_v128_store(m, v16, int32(592), v11, v11__h)
	base.Simd_p_v128_store(m, v16, int32(576), v11, v11__h)
	v147 = base.AtomicFence(m)
	F_wc_HmacFree(m, v16+int32(16))
	mBase = m.M
	v160 = v133
	goto L2
L7:
	;
	v64 = int32(0)
	v70 = int32(1)
	goto L8
L8:
	;
	v74 = F_wc_HmacSetKey_ex(m, v16+int32(16), l0, l1, l2, int32(1))
	mBase = m.M
	if v74 != 0 {
		v133 = v74
		goto L6
	} else {
		goto L10
	}
L9:
	;
	v133 = v100
	goto L6
L10:
	;
	if v70&int32(255) != int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v84 = v30
	goto L13
L12:
	;
	v84 = int32(0)
	goto L13
L13:
	;
	v85 = F_wc_HmacUpdate(m, v16+int32(16), v16+int32(576), v84)
	mBase = m.M
	if v85 != 0 {
		v133 = v85
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v88 = F_wc_HmacUpdate(m, v16+int32(16), l3, l4)
	mBase = m.M
	if v88 != 0 {
		v133 = v88
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v94 = F_wc_HmacUpdate(m, v16+int32(16), v16+int32(15), int32(1))
	mBase = m.M
	if v94 != 0 {
		v133 = v94
		goto L6
	} else {
		goto L16
	}
L16:
	;
	v99 = F_wc_HmacFinal(m, v16+int32(16), v16+int32(576))
	mBase = m.M
	if v99 != 0 {
		v133 = v99
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v100 = int32(0)
	v103 = l6 - v64
	if base.Ui32(v30) <= base.Ui32(v103) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v105 = int32(-1)
	goto L20
L19:
	;
	v105 = v100
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 652, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 652, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 652, 4)))
	v113 = v107&v30 | v103&(v109^int32(-1))
	if v113 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	base.MemoryCopy(m, l5+v64, v16+int32(576), v113)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))))
	v120 = v118 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))) = uint8(v120)
	v122 = v64 + v113
	if base.Ui32(v122) < base.Ui32(l6) {
		v64 = v122
		v70 = v120
		goto L8
	} else {
		goto L24
	}
L24:
	;
	goto L9
}
func F_wc_HKDF_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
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
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v241, v241__h uint64
	_, _ = v241, v241__h
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	v14, v14__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(688)
	m.G0 = v17
	v21 = l0 - int32(3)
	if base.Ui32(v21) <= base.Ui32(int32(5)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(15988472))), 0, 1))))
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v381 = int32(-173)
	goto L3
L3:
	;
	m.G0 = v17 + int32(688)
	return v381
L4:
	;
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v35 = l3
	v36 = l4
	goto L6
L6:
	;
	v38 = v17 - int32(-64)
	v39 = int32(0)
	base.MemoryFill(m, v38, v39, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 608, 4))) = l9
	v46 = F_wc_HmacSetKey_ex(m, v38, l0, v35, v36, int32(1))
	mBase = m.M
	if v46 == v39 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	base.MemoryFill(m, v17+int32(624), int32(0), v26)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v35 = v17 + int32(624)
	v36 = v26
	goto L6
L10:
	;
	v367 = base.AtomicFence(m)
	v368, v368__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(48), v368, v368__h)
	base.Simd_p_v128_store(m, v17, int32(32), v14, v14__h)
	base.Simd_p_v128_store(m, v17, int32(16), v14, v14__h)
	base.Simd_p_v128_store(m, v17, int32(0), v14, v14__h)
	v377 = base.AtomicFence(m)
	v381 = v366
	goto L3
L11:
	;
	v103 = v17 - int32(-64)
	v106 = int32(-173)
	if v103 == int32(0) {
		v191 = v106
		goto L44
	} else {
		goto L45
	}
L12:
	;
	v50 = v17 - int32(-64)
	v52 = int32(-173)
	if v50 == int32(0) {
		v82 = v52
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v87 = v46
	goto L14
L14:
	;
	v89 = v17 - int32(-64)
	if v89 != 0 {
		goto L35
	} else {
		goto L36
	}
L15:
	;
	if v84 == int32(0) {
		goto L11
	} else {
		goto L33
	}
L16:
	;
	v84 = v82
	goto L15
L17:
	;
	if l2 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v56 = l1
	goto L20
L19:
	;
	v56 = int32(1)
	goto L20
L20:
	;
	if v56 == int32(0) {
		v82 = v52
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v59 = int32(0)
	if l2 == v59 {
		v82 = v59
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 549, 1))))
	if v62 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 548, 1))))
	v68 = F_HmacKeyHashUpdate(m, v65, v50, v50+int32(224))
	mBase = m.M
	if v68 != 0 {
		v82 = v68
		goto L16
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 548, 1))))
	switch v73 - int32(3) {
	case 0:
		goto L32
	case 1:
		goto L31
	case 2:
		goto L30
	case 3:
		goto L29
	case 4:
		goto L28
	case 5:
		goto L27
	default:
		v82 = int32(0)
		goto L16
	}
L26:
	;
	v69 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 549, 1))) = uint8(v69)
	goto L25
L27:
	;
	v81 = F_wc_Sha512Update(m, v50, l1, l2)
	mBase = m.M
	v82 = v81
	goto L16
L28:
	;
	v80 = F_wc_Sha512Update(m, v50, l1, l2)
	mBase = m.M
	v84 = v80
	goto L15
L29:
	;
	v79 = F_wc_Sha256Update(m, v50, l1, l2)
	mBase = m.M
	v84 = v79
	goto L15
L30:
	;
	v78 = F_wc_Sha256Update(m, v50, l1, l2)
	mBase = m.M
	v84 = v78
	goto L15
L31:
	;
	v77 = F_wc_ShaUpdate(m, v50, l1, l2)
	mBase = m.M
	v84 = v77
	goto L15
L32:
	;
	v76 = F_wc_Md5Update(m, v50, l1, l2)
	mBase = m.M
	v84 = v76
	goto L15
L33:
	;
	v87 = v84
	goto L14
L34:
	;
	v366 = v87
	goto L10
L35:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 548, 1))))
	switch v90 - int32(5) {
	case 0:
		goto L42
	case 1:
		goto L41
	case 2:
		goto L40
	case 3:
		goto L39
	default:
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	v97 = base.AtomicFence(m)
	base.MemoryFill(m, v89, int32(0), int32(552))
	v101 = base.AtomicFence(m)
	goto L37
L39:
	;
	F_wc_Sha512Free(m, v89)
	mBase = m.M
	goto L38
L40:
	;
	F_wc_Sha512Free(m, v89)
	mBase = m.M
	goto L38
L41:
	;
	F_wc_Sha224Free(m, v89)
	mBase = m.M
	goto L38
L42:
	;
	F_wc_Sha224Free(m, v89)
	mBase = m.M
	goto L38
L43:
	;
	v194 = v17 - int32(-64)
	if v194 != 0 {
		goto L78
	} else {
		goto L79
	}
L44:
	;
	goto L43
L45:
	;
	if v17 == int32(0) {
		v191 = v106
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 549, 1))))
	if v111 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 548, 1))))
	v117 = F_HmacKeyHashUpdate(m, v114, v103, v103+int32(224))
	mBase = m.M
	if v117 != 0 {
		v191 = v117
		goto L44
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 548, 1))))
	switch v122 - int32(3) {
	case 0:
		goto L57
	case 1:
		goto L56
	case 2:
		goto L55
	case 3:
		goto L54
	case 4:
		goto L53
	case 5:
		goto L52
	default:
		v191 = int32(-173)
		goto L44
	}
L50:
	;
	v118 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 549, 1))) = uint8(v118)
	goto L49
L51:
	;
	if v187 != 0 {
		v191 = v187
		goto L44
	} else {
		goto L76
	}
L52:
	;
	v176 = v103 + int32(480)
	v177 = F_wc_Sha512Final(m, v103, v176)
	mBase = m.M
	if v177 != 0 {
		v191 = v177
		goto L44
	} else {
		goto L73
	}
L53:
	;
	v166 = v103 + int32(480)
	v167 = F_wc_Sha384Final(m, v103, v166)
	mBase = m.M
	if v167 != 0 {
		v191 = v167
		goto L44
	} else {
		goto L70
	}
L54:
	;
	v156 = v103 + int32(480)
	v157 = F_wc_Sha256Final(m, v103, v156)
	mBase = m.M
	if v157 != 0 {
		v191 = v157
		goto L44
	} else {
		goto L67
	}
L55:
	;
	v146 = v103 + int32(480)
	v147 = F_wc_Sha224Final(m, v103, v146)
	mBase = m.M
	if v147 != 0 {
		v191 = v147
		goto L44
	} else {
		goto L64
	}
L56:
	;
	v136 = v103 + int32(480)
	v137 = F_wc_ShaFinal(m, v103, v136)
	mBase = m.M
	if v137 != 0 {
		v191 = v137
		goto L44
	} else {
		goto L61
	}
L57:
	;
	v126 = v103 + int32(480)
	v127 = F_wc_Md5Final(m, v103, v126)
	mBase = m.M
	if v127 != 0 {
		v191 = v127
		goto L44
	} else {
		goto L58
	}
L58:
	;
	v131 = F_wc_Md5Update(m, v103, v103+int32(352), int32(64))
	mBase = m.M
	if v131 != 0 {
		v191 = v131
		goto L44
	} else {
		goto L59
	}
L59:
	;
	v133 = F_wc_Md5Update(m, v103, v126, int32(16))
	mBase = m.M
	if v133 != 0 {
		v191 = v133
		goto L44
	} else {
		goto L60
	}
L60:
	;
	v134 = F_wc_Md5Final(m, v103, v17)
	mBase = m.M
	v187 = v134
	goto L51
L61:
	;
	v141 = F_wc_ShaUpdate(m, v103, v103+int32(352), int32(64))
	mBase = m.M
	if v141 != 0 {
		v191 = v141
		goto L44
	} else {
		goto L62
	}
L62:
	;
	v143 = F_wc_ShaUpdate(m, v103, v136, int32(20))
	mBase = m.M
	if v143 != 0 {
		v191 = v143
		goto L44
	} else {
		goto L63
	}
L63:
	;
	v144 = F_wc_ShaFinal(m, v103, v17)
	mBase = m.M
	v187 = v144
	goto L51
L64:
	;
	v151 = F_wc_Sha256Update(m, v103, v103+int32(352), int32(64))
	mBase = m.M
	if v151 != 0 {
		v191 = v151
		goto L44
	} else {
		goto L65
	}
L65:
	;
	v153 = F_wc_Sha256Update(m, v103, v146, int32(28))
	mBase = m.M
	if v153 != 0 {
		v191 = v153
		goto L44
	} else {
		goto L66
	}
L66:
	;
	v154 = F_wc_Sha224Final(m, v103, v17)
	mBase = m.M
	v187 = v154
	goto L51
L67:
	;
	v161 = F_wc_Sha256Update(m, v103, v103+int32(352), int32(64))
	mBase = m.M
	if v161 != 0 {
		v191 = v161
		goto L44
	} else {
		goto L68
	}
L68:
	;
	v163 = F_wc_Sha256Update(m, v103, v156, int32(32))
	mBase = m.M
	if v163 != 0 {
		v191 = v163
		goto L44
	} else {
		goto L69
	}
L69:
	;
	v164 = F_wc_Sha256Final(m, v103, v17)
	mBase = m.M
	v187 = v164
	goto L51
L70:
	;
	v171 = F_wc_Sha512Update(m, v103, v103+int32(352), int32(128))
	mBase = m.M
	if v171 != 0 {
		v191 = v171
		goto L44
	} else {
		goto L71
	}
L71:
	;
	v173 = F_wc_Sha512Update(m, v103, v166, int32(48))
	mBase = m.M
	if v173 != 0 {
		v191 = v173
		goto L44
	} else {
		goto L72
	}
L72:
	;
	v174 = F_wc_Sha384Final(m, v103, v17)
	mBase = m.M
	v187 = v174
	goto L51
L73:
	;
	v181 = F_wc_Sha512Update(m, v103, v103+int32(352), int32(128))
	mBase = m.M
	if v181 != 0 {
		v191 = v181
		goto L44
	} else {
		goto L74
	}
L74:
	;
	v183 = F_wc_Sha512Update(m, v103, v176, int32(64))
	mBase = m.M
	if v183 != 0 {
		v191 = v183
		goto L44
	} else {
		goto L75
	}
L75:
	;
	v184 = F_wc_Sha512Final(m, v103, v17)
	mBase = m.M
	v187 = v184
	goto L51
L76:
	;
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 549, 1))) = uint8(v188)
	v191 = v188
	goto L44
L77:
	;
	if v191 != 0 {
		v366 = v191
		goto L10
	} else {
		goto L86
	}
L78:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 548, 1))))
	switch v195 - int32(5) {
	case 0:
		goto L85
	case 1:
		goto L84
	case 2:
		goto L83
	case 3:
		goto L82
	default:
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	v202 = base.AtomicFence(m)
	base.MemoryFill(m, v194, int32(0), int32(552))
	v206 = base.AtomicFence(m)
	goto L80
L82:
	;
	F_wc_Sha512Free(m, v194)
	mBase = m.M
	goto L81
L83:
	;
	F_wc_Sha512Free(m, v194)
	mBase = m.M
	goto L81
L84:
	;
	F_wc_Sha224Free(m, v194)
	mBase = m.M
	goto L81
L85:
	;
	F_wc_Sha224Free(m, v194)
	mBase = m.M
	goto L81
L86:
	;
	v209, v209__h = 0x0, 0x0
	v212 = m.G0
	v214 = v212 - int32(656)
	m.G0 = v214
	v216 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 15, 1))) = uint8(v216)
	v218 = int32(-173)
	v220 = l0 - int32(3)
	if base.Ui32(int32(5)) < base.Ui32(v220) {
		v358 = v218
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v366 = v358
	goto L10
L88:
	;
	m.G0 = v214 + int32(656)
	goto L87
L89:
	;
	if l7 == int32(0) {
		v358 = v218
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15988472)+v220)), 0, 1))))
	v229 = base.I32_div_u_s(l8, v228)
	if base.Ui32(int32(255)) < base.Ui32(v229+base.B2i32(l8 != v229*v228)) {
		v358 = v218
		goto L88
	} else {
		goto L91
	}
L91:
	;
	v237 = int32(0)
	base.MemoryFill(m, v214+int32(16), v237, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 560, 4))) = l9
	v241, v241__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v214, int32(576), v241, v241__h)
	base.Simd_p_v128_store(m, v214, int32(592), v209, v209__h)
	base.Simd_p_v128_store(m, v214, int32(608), v209, v209__h)
	base.Simd_p_v128_store(m, v214, int32(624), v209, v209__h)
	if l8 == v237 {
		v331 = v237
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v336 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v214, int32(624), v209, v209__h)
	base.Simd_p_v128_store(m, v214, int32(608), v209, v209__h)
	base.Simd_p_v128_store(m, v214, int32(592), v209, v209__h)
	base.Simd_p_v128_store(m, v214, int32(576), v209, v209__h)
	v345 = base.AtomicFence(m)
	F_wc_HmacFree(m, v214+int32(16))
	mBase = m.M
	v358 = v331
	goto L88
L93:
	;
	v262 = int32(0)
	v268 = int32(1)
	goto L94
L94:
	;
	v272 = F_wc_HmacSetKey_ex(m, v214+int32(16), l0, v17, v26, int32(1))
	mBase = m.M
	if v272 != 0 {
		v331 = v272
		goto L92
	} else {
		goto L96
	}
L95:
	;
	v331 = v298
	goto L92
L96:
	;
	if v268&int32(255) != int32(1) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v282 = v228
	goto L99
L98:
	;
	v282 = int32(0)
	goto L99
L99:
	;
	v283 = F_wc_HmacUpdate(m, v214+int32(16), v214+int32(576), v282)
	mBase = m.M
	if v283 != 0 {
		v331 = v283
		goto L92
	} else {
		goto L100
	}
L100:
	;
	v286 = F_wc_HmacUpdate(m, v214+int32(16), l5, l6)
	mBase = m.M
	if v286 != 0 {
		v331 = v286
		goto L92
	} else {
		goto L101
	}
L101:
	;
	v292 = F_wc_HmacUpdate(m, v214+int32(16), v214+int32(15), int32(1))
	mBase = m.M
	if v292 != 0 {
		v331 = v292
		goto L92
	} else {
		goto L102
	}
L102:
	;
	v297 = F_wc_HmacFinal(m, v214+int32(16), v214+int32(576))
	mBase = m.M
	if v297 != 0 {
		v331 = v297
		goto L92
	} else {
		goto L103
	}
L103:
	;
	v298 = int32(0)
	v301 = l8 - v262
	if base.Ui32(v228) <= base.Ui32(v301) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v303 = int32(-1)
	goto L106
L105:
	;
	v303 = v298
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 652, 4))) = v303
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 652, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 652, 4)))
	v311 = v305&v228 | v301&(v307^int32(-1))
	if v311 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	base.MemoryCopy(m, l7+v262, v214+int32(576), v311)
	goto L109
L108:
	;
	goto L109
L109:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 15, 1))))
	v318 = v316 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 15, 1))) = uint8(v318)
	v320 = v262 + v311
	if base.Ui32(v320) < base.Ui32(l8) {
		v262 = v320
		v268 = v318
		goto L94
	} else {
		goto L110
	}
L110:
	;
	goto L95
}
func F_wc_HashDelete(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
		if l0 == int32(0) {
			v31 = int32(-173)
			v33 = v31
		} else {
			switch v8 - int32(1) {
			case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
				v31 = int32(-232)
				v33 = v31
			case 2:
				v33 = int32(0)
			case 3:
				v33 = int32(0)
			case 4:
				F_wc_Sha224Free(m, l0)
				mBase = m.M
				v33 = int32(0)
			case 5:
				F_wc_Sha224Free(m, l0)
				mBase = m.M
				v33 = int32(0)
			case 6:
				F_wc_Sha512Free(m, l0)
				mBase = m.M
				v33 = int32(0)
			case 7:
				F_wc_Sha512Free(m, l0)
				mBase = m.M
				v33 = int32(0)
			case 15:
				F_wc_Sha512_224Free(m, l0)
				mBase = m.M
				v33 = int32(0)
			case 16:
				F_wc_Sha512_224Free(m, l0)
				mBase = m.M
				v33 = int32(0)
			default:
				v31 = int32(-173)
				v33 = v31
			}
		}
		if v33 < int32(0) {
			v45 = v33
			return v45
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				v40 = int32(0)
				if l1 == v40 {
					v45 = v40
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
					v45 = v40
				}
				return v45
			}
		}
	}
}
func F_wc_HashNew(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v7 = F_wolfSSL_Malloc(m, int32(232))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(0) {
			v40 = int32(-125)
			v42 = v40
			v43 = int32(0)
			if l3 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
			} else {
			}
			return v43
		} else {
			if v7 == int32(0) {
				v32 = int32(-173)
				v34 = v32
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 228, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 224, 4))) = l0
				switch l0 - int32(1) {
				case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
					v32 = int32(-232)
					v34 = v32
				case 2:
					v23 = F_wc_InitMd5_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v23
				case 3:
					v24 = F_wc_InitSha_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v24
				case 4:
					v25 = F_wc_InitSha224_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v25
				case 5:
					v26 = F_wc_InitSha256_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v26
				case 6:
					v27 = F_wc_InitSha384_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v27
				case 7:
					v28 = F_wc_InitSha512_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v28
				case 15:
					v29 = F_wc_InitSha512_224_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v29
				case 16:
					v30 = F_wc_InitSha512_256_ex(m, v7, l1, l2)
					mBase = m.M
					v34 = v30
				default:
					v32 = int32(-173)
					v34 = v32
				}
			}
			if v34 == int32(0) {
				v42 = int32(0)
				v43 = v7
				if l3 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
				} else {
				}
				return v43
			} else {
				F_wolfSSL_Free(m, v7)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					v40 = v34
					v42 = v40
					v43 = int32(0)
					if l3 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
					} else {
					}
					return v43
				}
			}
		}
	}
}
func F_wc_HmacCopy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	v4 = int32(-173)
	if l0 == int32(0) {
		v189 = v4
	} else {
		if l1 == int32(0) {
			v189 = v4
		} else {
			base.MemoryCopy(m, l1, l0, int32(552))
			v11 = int32(0)
			base.MemoryFill(m, l1, v11, int32(224))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
			switch v15 - int32(3) {
			case 0:
				v19 = int32(-173)
				if l0 == int32(0) {
					v27 = v19
				} else {
					if l1 == int32(0) {
						v27 = v19
					} else {
						base.MemoryCopy(m, l1, l0, int32(96))
						v27 = int32(0)
					}
				}
				v182 = v27
				if v182 == int32(0) {
					v189 = v11
				} else {
					base.MemoryFill(m, l1, int32(0), int32(552))
					v189 = v182
				}
			case 1:
				v29 = int32(-173)
				if l0 == int32(0) {
					v37 = v29
				} else {
					if l1 == int32(0) {
						v37 = v29
					} else {
						base.MemoryCopy(m, l1, l0, int32(100))
						v37 = int32(0)
					}
				}
				v182 = v37
				if v182 == int32(0) {
					v189 = v11
				} else {
					base.MemoryFill(m, l1, int32(0), int32(552))
					v189 = v182
				}
			case 2:
				v40 = int32(-173)
				if l0 == int32(0) {
					v72 = v40
				} else {
					if l1 == int32(0) {
						v72 = v40
					} else {
						v45 = base.AtomicFence(m)
						v47 = l1 & int32(3)
						if v47 == int32(0) {
							base.MemoryFill(m, l1, int32(0), int32(112))
						} else {
							v54 = int32(4) - v47
							if v54 != 0 {
								base.MemoryFill(m, l1, int32(0), v54)
							} else {
							}
							v57 = l1 + v54
							v58 = int32(0)
							base.MemoryFill(m, v57, v58, int32(108))
							if v47 == v58 {
							} else {
								base.MemoryFill(m, v57+int32(108), int32(0), v47)
							}
						}
						v68 = base.AtomicFence(m)
						base.MemoryCopy(m, l1, l0, int32(112))
						v72 = int32(0)
					}
				}
				v182 = v72
				if v182 == int32(0) {
					v189 = v11
				} else {
					base.MemoryFill(m, l1, int32(0), int32(552))
					v189 = v182
				}
			case 3:
				v76 = int32(-173)
				if l0 == int32(0) {
					v108 = v76
				} else {
					if l1 == int32(0) {
						v108 = v76
					} else {
						v81 = base.AtomicFence(m)
						v83 = l1 & int32(3)
						if v83 == int32(0) {
							base.MemoryFill(m, l1, int32(0), int32(112))
						} else {
							v90 = int32(4) - v83
							if v90 != 0 {
								base.MemoryFill(m, l1, int32(0), v90)
							} else {
							}
							v93 = l1 + v90
							v94 = int32(0)
							base.MemoryFill(m, v93, v94, int32(108))
							if v83 == v94 {
							} else {
								base.MemoryFill(m, v93+int32(108), int32(0), v83)
							}
						}
						v104 = base.AtomicFence(m)
						base.MemoryCopy(m, l1, l0, int32(112))
						v108 = int32(0)
					}
				}
				v182 = v108
				if v182 == int32(0) {
					v189 = v11
				} else {
					base.MemoryFill(m, l1, int32(0), int32(552))
					v189 = v182
				}
			case 4:
				v112 = int32(-173)
				if l0 == int32(0) {
					v144 = v112
				} else {
					if l1 == int32(0) {
						v144 = v112
					} else {
						v117 = base.AtomicFence(m)
						v119 = l1 & int32(3)
						if v119 == int32(0) {
							base.MemoryFill(m, l1, int32(0), int32(224))
						} else {
							v126 = int32(4) - v119
							if v126 != 0 {
								base.MemoryFill(m, l1, int32(0), v126)
							} else {
							}
							v129 = l1 + v126
							v130 = int32(0)
							base.MemoryFill(m, v129, v130, int32(220))
							if v119 == v130 {
							} else {
								base.MemoryFill(m, v129+int32(220), int32(0), v119)
							}
						}
						v140 = base.AtomicFence(m)
						base.MemoryCopy(m, l1, l0, int32(224))
						v144 = int32(0)
					}
				}
				v182 = v144
				if v182 == int32(0) {
					v189 = v11
				} else {
					base.MemoryFill(m, l1, int32(0), int32(552))
					v189 = v182
				}
			case 5:
				v148 = int32(-173)
				if l0 == int32(0) {
					v180 = v148
				} else {
					if l1 == int32(0) {
						v180 = v148
					} else {
						v153 = base.AtomicFence(m)
						v155 = l1 & int32(3)
						if v155 == int32(0) {
							base.MemoryFill(m, l1, int32(0), int32(224))
						} else {
							v162 = int32(4) - v155
							if v162 != 0 {
								base.MemoryFill(m, l1, int32(0), v162)
							} else {
							}
							v165 = l1 + v162
							v166 = int32(0)
							base.MemoryFill(m, v165, v166, int32(220))
							if v155 == v166 {
							} else {
								base.MemoryFill(m, v165+int32(220), int32(0), v155)
							}
						}
						v176 = base.AtomicFence(m)
						base.MemoryCopy(m, l1, l0, int32(224))
						v180 = int32(0)
					}
				}
				v182 = v180
				if v182 == int32(0) {
					v189 = v11
				} else {
					base.MemoryFill(m, l1, int32(0), int32(552))
					v189 = v182
				}
			default:
				v189 = v11
			}
		}
	}
	return v189
}
func F_wc_HmacInit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(0)
		base.MemoryFill(m, l0, v8, int32(552))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l1
		return v8
	}
}
func F_wc_HmacSetKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v154 int32
	_ = v154
	var v155, v155__h uint64
	_, _ = v155, v155__h
	var v158 int32
	_ = v158
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v162 int32
	_ = v162
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259, v259__h uint64
	_, _ = v259, v259__h
	var v260 int32
	_ = v260
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v351 int32
	_ = v351
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v376 int64
	_ = v376
	var v378 int32
	_ = v378
	var v379, v379__h uint64
	_, _ = v379, v379__h
	var v387, v387__h uint64
	_, _ = v387, v387__h
	var v390, v390__h uint64
	_, _ = v390, v390__h
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v430 int32
	_ = v430
	var v442 int32
	_ = v442
	var v454 int32
	_ = v454
	var v466 int32
	_ = v466
	var v478 int32
	_ = v478
	var v490 int32
	_ = v490
	var v503, v503__h uint64
	_, _ = v503, v503__h
	var v506 int32
	_ = v506
	var v507, v507__h uint64
	_, _ = v507, v507__h
	var v510, v510__h uint64
	_, _ = v510, v510__h
	var v513, v513__h uint64
	_, _ = v513, v513__h
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535, v535__h uint64
	_, _ = v535, v535__h
	var v538 int32
	_ = v538
	var v539, v539__h uint64
	_, _ = v539, v539__h
	var v542 int32
	_ = v542
	var v543, v543__h uint64
	_, _ = v543, v543__h
	var v546, v546__h uint64
	_, _ = v546, v546__h
	var v549, v549__h uint64
	_, _ = v549, v549__h
	var v552, v552__h uint64
	_, _ = v552, v552__h
	var v555, v555__h uint64
	_, _ = v555, v555__h
	var v561, v561__h uint64
	_, _ = v561, v561__h
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584, v584__h uint64
	_, _ = v584, v584__h
	var v587 int32
	_ = v587
	var v588, v588__h uint64
	_, _ = v588, v588__h
	var v591 int32
	_ = v591
	var v592, v592__h uint64
	_, _ = v592, v592__h
	var v595 int32
	_ = v595
	var v596, v596__h uint64
	_, _ = v596, v596__h
	var v599, v599__h uint64
	_, _ = v599, v599__h
	var v602, v602__h uint64
	_, _ = v602, v602__h
	var v605, v605__h uint64
	_, _ = v605, v605__h
	var v608, v608__h uint64
	_, _ = v608, v608__h
	var v614, v614__h uint64
	_, _ = v614, v614__h
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647, v647__h uint64
	_, _ = v647, v647__h
	var v649, v649__h uint64
	_, _ = v649, v649__h
	var v653, v653__h uint64
	_, _ = v653, v653__h
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	v2 = l1
	v8 = int32(-173)
	if l0 == int32(0) {
		v666 = v8
	} else {
		if l3 != 0 {
			v12 = l2
		} else {
			v12 = int32(1)
		}
		if v12 == int32(0) {
			v666 = v8
		} else {
			if base.Ui32(int32(13)) < base.Ui32(v2) {
				v666 = v8
			} else {
				if int32(1)<<(uint(v2)%32)&int32(15864) == int32(0) {
					v666 = v8
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					if v24 != 0 {
						if l0 != 0 {
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
							switch v25 - int32(5) {
							case 0:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 1:
								F_wc_Sha224Free(m, l0)
								mBase = m.M
							case 2:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							case 3:
								F_wc_Sha512Free(m, l0)
								mBase = m.M
							default:
							}
							v32 = base.AtomicFence(m)
							base.MemoryFill(m, l0, int32(0), int32(552))
							v36 = base.AtomicFence(m)
						} else {
						}
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v2)
					v38 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v38)
					switch v2 - int32(3) {
					case 0:
						v45 = F_wc_InitMd5_ex(m, l0, v23, int32(-2))
						mBase = m.M
						v56 = v45
						if v56 != 0 {
							v59 = v56
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v23
							v59 = int32(0)
						}
					case 1:
						v47 = F_wc_InitSha_ex(m, l0, v23, int32(-2))
						mBase = m.M
						v56 = v47
						if v56 != 0 {
							v59 = v56
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v23
							v59 = int32(0)
						}
					case 2:
						v49 = F_wc_InitSha224_ex(m, l0, v23, int32(-2))
						mBase = m.M
						v56 = v49
						if v56 != 0 {
							v59 = v56
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v23
							v59 = int32(0)
						}
					case 3:
						v51 = F_wc_InitSha256_ex(m, l0, v23, int32(-2))
						mBase = m.M
						v56 = v51
						if v56 != 0 {
							v59 = v56
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v23
							v59 = int32(0)
						}
					case 4:
						v53 = F_wc_InitSha384_ex(m, l0, v23, int32(-2))
						mBase = m.M
						v56 = v53
						if v56 != 0 {
							v59 = v56
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v23
							v59 = int32(0)
						}
					case 5:
						v55 = F_wc_InitSha512_ex(m, l0, v23, int32(-2))
						mBase = m.M
						v56 = v55
						if v56 != 0 {
							v59 = v56
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = v23
							v59 = int32(0)
						}
					default:
						v59 = int32(-173)
					}
					if v59 != 0 {
						v666 = v59
					} else {
						if base.Ui32(l3) <= base.Ui32(int32(13)) {
							if l4 == int32(0) {
								v666 = int32(-200)
							} else {
								v67 = l0 + int32(224)
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
								switch v69 - int32(3) {
								case 0:
									v72 = int32(64)
									if base.Ui32(l3) <= base.Ui32(v72) {
										if l2 != 0 {
											v570 = v72
											if l3 == int32(0) {
												v623 = v570
												v625 = l3
											} else {
												base.MemoryCopy(m, v67, l2, l3)
												v623 = v570
												v625 = l3
											}
										} else {
											v623 = v72
											v625 = l3
										}
										if base.Ui32(v623) <= base.Ui32(v625) {
										} else {
											v628 = v623 - v625
											if v628 == int32(0) {
											} else {
												base.MemoryFill(m, v625+v67, int32(0), v628)
											}
										}
										v637 = l0 + int32(352)
										v638 = v623
										for {
											v645 = v637 - int32(128)
											v646 = int32(0)
											v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
											v656 = int32(16)
											v660 = v638 - v656
											if v660 != 0 {
												v637 = v637 + v656
												v638 = v660
												continue
											} else {
												break
											}
											break
										}
										v666 = v646
									} else {
										v80 = m.G0
										v82 = v80 - int32(16)
										m.G0 = v82
										v84 = int32(-173)
										if l0 == int32(0) {
											v192 = v84
										} else {
											if l3 != 0 {
												v88 = l2
											} else {
												v88 = int32(1)
											}
											if v88 == int32(0) {
												v192 = v84
											} else {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if base.Ui32(int32(63)) < base.Ui32(v92) {
													v192 = int32(-132)
												} else {
													v95 = int32(0)
													if l2|l3 == v95 {
														v192 = v95
													} else {
														v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v100 = v99 + l3
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v100
														if base.Ui32(v100) < base.Ui32(v99) {
															v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v103 + int32(1)
														} else {
														}
														v108 = l0 + int32(12)
														if v92 == int32(0) {
															v136 = l2
															v137 = l3
														} else {
															v114 = int32(64) - v92
															if base.Ui32(v114) <= base.Ui32(l3) {
																v116 = int32(-1)
															} else {
																v116 = int32(0)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = v116
															v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
															v124 = v118&v114 | l3&(v120^int32(-1))
															if v124 != 0 {
																base.MemoryCopy(m, v108+v92, l2, v124)
															} else {
															}
															v127 = v124 + v92
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v127
															v129 = l3 - v124
															v130 = l2 + v124
															if v127 != int32(64) {
																v136 = v130
																v137 = v129
															} else {
																F_Transform_1(m, l0, v108)
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
																v136 = v130
																v137 = v129
															}
														}
														if base.Ui32(int32(64)) <= base.Ui32(v137) {
															v143 = v136
															v144 = v137
															for {
																v150 = int32(48)
																v154 = int32(32)
																v158 = int32(16)
																v162 = int32(0)
																v151, v151__h, v155, v155__h, v159, v159__h, v163, v163__h = base.Simd_p_fx19(m, v143, v150, v108, v154, v158, v162)
																F_Transform_1(m, l0, v108)
																mBase = m.M
																v167 = int32(-64)
																v168 = v143 - v167
																v170 = v144 + v167
																if base.Ui32(int32(63)) < base.Ui32(v170) {
																	v143 = v168
																	v144 = v170
																	continue
																} else {
																	break
																}
																break
															}
															v174 = v168
															v175 = v170
														} else {
															v174 = v136
															v175 = v137
														}
														if v175 == int32(0) {
															v192 = v95
														} else {
															if v175 != 0 {
																base.MemoryCopy(m, v108, v174, v175)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v175
															v192 = v95
														}
													}
												}
											}
										}
										m.G0 = v82 + int32(16)
										if v192 != 0 {
											v666 = v192
										} else {
											v201 = int32(-173)
											if l0 == int32(0) {
												v271 = v201
											} else {
												if v67 == int32(0) {
													v271 = v201
												} else {
													v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													if base.Ui32(int32(63)) < base.Ui32(v207) {
														v271 = int32(-132)
													} else {
														v211 = l0 + int32(12)
														v213 = int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v207)), 0, 1))) = uint8(v213)
														v216 = v207 + int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
														if base.Ui32(int32(56)) <= base.Ui32(v207) {
															if v207 == int32(63) {
															} else {
																v223 = v207 ^ int32(63)
																if v223 == int32(0) {
																} else {
																	base.MemoryFill(m, v216+v211, int32(0), v223)
																}
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
															F_Transform_1(m, l0, v211)
															mBase = m.M
															v233 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v233
															v236 = v233
														} else {
															v236 = v216
														}
														v240 = int32(56) - v236
														if v240 != 0 {
															base.MemoryFill(m, v236+v211, int32(0), v240)
														} else {
														}
														v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v245 = int32(3)
														v246 = v244 << (uint(v245) % 32)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v246
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v246
														v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														v254 = v249<<(uint(v245)%32) | int32(base.Ui32(v244)>>(uint(int32(29))%32))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v254
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v254
														F_Transform_1(m, l0, v211)
														mBase = m.M
														v258 = int32(76)
														v260 = int32(0)
														v259, v259__h = base.Simd_p_fx523(m, l0, v258, v67, v260)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v260
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
														v266, v266__h = 0xefcdab8967452301, 0x1032547698badcfe
														base.Simd_p_v128_store(m, l0, v258, v266, v266__h)
														v271 = int32(0)
													}
												}
											}
											v618 = v72
											v619 = int32(16)
											v621 = v271
											if v621 != 0 {
												v666 = v621
											} else {
												if v621 != 0 {
													v622 = l3
												} else {
													v622 = v619
												}
												v623 = v618
												v625 = v622
												if base.Ui32(v623) <= base.Ui32(v625) {
												} else {
													v628 = v623 - v625
													if v628 == int32(0) {
													} else {
														base.MemoryFill(m, v625+v67, int32(0), v628)
													}
												}
												v637 = l0 + int32(352)
												v638 = v623
												for {
													v645 = v637 - int32(128)
													v646 = int32(0)
													v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
													v656 = int32(16)
													v660 = v638 - v656
													if v660 != 0 {
														v637 = v637 + v656
														v638 = v660
														continue
													} else {
														break
													}
													break
												}
												v666 = v646
											}
										}
									}
								case 1:
									v273 = int32(64)
									if base.Ui32(l3) <= base.Ui32(v273) {
										if l2 != 0 {
											v570 = v273
											if l3 == int32(0) {
												v623 = v570
												v625 = l3
											} else {
												base.MemoryCopy(m, v67, l2, l3)
												v623 = v570
												v625 = l3
											}
										} else {
											v623 = v273
											v625 = l3
										}
										if base.Ui32(v623) <= base.Ui32(v625) {
										} else {
											v628 = v623 - v625
											if v628 == int32(0) {
											} else {
												base.MemoryFill(m, v625+v67, int32(0), v628)
											}
										}
										v637 = l0 + int32(352)
										v638 = v623
										for {
											v645 = v637 - int32(128)
											v646 = int32(0)
											v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
											v656 = int32(16)
											v660 = v638 - v656
											if v660 != 0 {
												v637 = v637 + v656
												v638 = v660
												continue
											} else {
												break
											}
											break
										}
										v666 = v646
									} else {
										v276 = F_wc_ShaUpdate(m, l0, l2, l3)
										mBase = m.M
										if v276 != 0 {
											v666 = v276
										} else {
											v278 = F_wc_ShaFinal(m, l0, v67)
											mBase = m.M
											v618 = v273
											v619 = int32(20)
											v621 = v278
											if v621 != 0 {
												v666 = v621
											} else {
												if v621 != 0 {
													v622 = l3
												} else {
													v622 = v619
												}
												v623 = v618
												v625 = v622
												if base.Ui32(v623) <= base.Ui32(v625) {
												} else {
													v628 = v623 - v625
													if v628 == int32(0) {
													} else {
														base.MemoryFill(m, v625+v67, int32(0), v628)
													}
												}
												v637 = l0 + int32(352)
												v638 = v623
												for {
													v645 = v637 - int32(128)
													v646 = int32(0)
													v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
													v656 = int32(16)
													v660 = v638 - v656
													if v660 != 0 {
														v637 = v637 + v656
														v638 = v660
														continue
													} else {
														break
													}
													break
												}
												v666 = v646
											}
										}
									}
								case 2:
									v279 = int32(64)
									if base.Ui32(l3) <= base.Ui32(v279) {
										if l2 != 0 {
											v570 = v279
											if l3 == int32(0) {
												v623 = v570
												v625 = l3
											} else {
												base.MemoryCopy(m, v67, l2, l3)
												v623 = v570
												v625 = l3
											}
										} else {
											v623 = v279
											v625 = l3
										}
										if base.Ui32(v623) <= base.Ui32(v625) {
										} else {
											v628 = v623 - v625
											if v628 == int32(0) {
											} else {
												base.MemoryFill(m, v625+v67, int32(0), v628)
											}
										}
										v637 = l0 + int32(352)
										v638 = v623
										for {
											v645 = v637 - int32(128)
											v646 = int32(0)
											v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
											v656 = int32(16)
											v660 = v638 - v656
											if v660 != 0 {
												v637 = v637 + v656
												v638 = v660
												continue
											} else {
												break
											}
											break
										}
										v666 = v646
									} else {
										v282 = F_wc_Sha256Update(m, l0, l2, l3)
										mBase = m.M
										if v282 != 0 {
											v666 = v282
										} else {
											v285 = int32(-173)
											if l0 == int32(0) {
												v393 = v285
											} else {
												if v67 == int32(0) {
													v393 = v285
												} else {
													v290 = F_Sha256Final(m, l0)
													mBase = m.M
													if v290 != 0 {
														v393 = v290
													} else {
														v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v292 = int32(16)
														v295 = int32(-16711936)
														v297 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v291^base.I32_rotr(v291, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v291, v297)
														v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v303^base.I32_rotr(v303, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v303, v297)
														v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v315^base.I32_rotr(v315, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v315, v297)
														v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v327^base.I32_rotr(v327, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v327, v297)
														v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v339^base.I32_rotr(v339, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v339, v297)
														v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v351^base.I32_rotr(v351, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v351, v297)
														v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
														v373 = int32(base.Ui32((v363^base.I32_rotr(v363, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v363, v297)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v373
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4))) = v373
														v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 8))) = v376
														v378 = int32(0)
														v379, v379__h = base.Simd_p_fx119(m, l0, v378, v67)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v378
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
														v387, v387__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
														base.Simd_p_v128_store(m, l0, v378, v387, v387__h)
														v390, v390__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
														base.Simd_p_v128_store(m, l0, v292, v390, v390__h)
														v393 = v378
													}
												}
											}
											v618 = v279
											v619 = int32(28)
											v621 = v393
											if v621 != 0 {
												v666 = v621
											} else {
												if v621 != 0 {
													v622 = l3
												} else {
													v622 = v619
												}
												v623 = v618
												v625 = v622
												if base.Ui32(v623) <= base.Ui32(v625) {
												} else {
													v628 = v623 - v625
													if v628 == int32(0) {
													} else {
														base.MemoryFill(m, v625+v67, int32(0), v628)
													}
												}
												v637 = l0 + int32(352)
												v638 = v623
												for {
													v645 = v637 - int32(128)
													v646 = int32(0)
													v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
													v656 = int32(16)
													v660 = v638 - v656
													if v660 != 0 {
														v637 = v637 + v656
														v638 = v660
														continue
													} else {
														break
													}
													break
												}
												v666 = v646
											}
										}
									}
								case 3:
									v394 = int32(64)
									if base.Ui32(l3) <= base.Ui32(v394) {
										if l2 != 0 {
											v570 = v394
											if l3 == int32(0) {
												v623 = v570
												v625 = l3
											} else {
												base.MemoryCopy(m, v67, l2, l3)
												v623 = v570
												v625 = l3
											}
										} else {
											v623 = v394
											v625 = l3
										}
										if base.Ui32(v623) <= base.Ui32(v625) {
										} else {
											v628 = v623 - v625
											if v628 == int32(0) {
											} else {
												base.MemoryFill(m, v625+v67, int32(0), v628)
											}
										}
										v637 = l0 + int32(352)
										v638 = v623
										for {
											v645 = v637 - int32(128)
											v646 = int32(0)
											v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
											v656 = int32(16)
											v660 = v638 - v656
											if v660 != 0 {
												v637 = v637 + v656
												v638 = v660
												continue
											} else {
												break
											}
											break
										}
										v666 = v646
									} else {
										v397 = F_wc_Sha256Update(m, l0, l2, l3)
										mBase = m.M
										if v397 != 0 {
											v666 = v397
										} else {
											v400 = int32(-173)
											if l0 == int32(0) {
												v521 = v400
											} else {
												if v67 == int32(0) {
													v521 = v400
												} else {
													v405 = F_Sha256Final(m, l0)
													mBase = m.M
													if v405 != 0 {
														v521 = v405
													} else {
														v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
														v407 = int32(16)
														v410 = int32(-16711936)
														v412 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v406^base.I32_rotr(v406, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v406, v412)
														v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v418^base.I32_rotr(v418, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v418, v412)
														v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v430^base.I32_rotr(v430, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v430, v412)
														v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v442^base.I32_rotr(v442, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v442, v412)
														v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v454^base.I32_rotr(v454, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v454, v412)
														v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v466^base.I32_rotr(v466, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v466, v412)
														v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v478^base.I32_rotr(v478, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v478, v412)
														v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v490^base.I32_rotr(v490, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v490, v412)
														v506 = int32(0)
														v510, v510__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
														v513, v513__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
														v503, v503__h, v507, v507__h = base.Simd_p_fx381(m, l0, v407, v67, v506, v510, v510__h, v513, v513__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v506
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
														v521 = v506
													}
												}
											}
											v618 = v394
											v619 = int32(32)
											v621 = v521
											if v621 != 0 {
												v666 = v621
											} else {
												if v621 != 0 {
													v622 = l3
												} else {
													v622 = v619
												}
												v623 = v618
												v625 = v622
												if base.Ui32(v623) <= base.Ui32(v625) {
												} else {
													v628 = v623 - v625
													if v628 == int32(0) {
													} else {
														base.MemoryFill(m, v625+v67, int32(0), v628)
													}
												}
												v637 = l0 + int32(352)
												v638 = v623
												for {
													v645 = v637 - int32(128)
													v646 = int32(0)
													v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
													v656 = int32(16)
													v660 = v638 - v656
													if v660 != 0 {
														v637 = v637 + v656
														v638 = v660
														continue
													} else {
														break
													}
													break
												}
												v666 = v646
											}
										}
									}
								case 4:
									v522 = int32(128)
									if base.Ui32(l3) <= base.Ui32(v522) {
										if l2 != 0 {
											v570 = v522
											if l3 == int32(0) {
												v623 = v570
												v625 = l3
											} else {
												base.MemoryCopy(m, v67, l2, l3)
												v623 = v570
												v625 = l3
											}
										} else {
											v623 = v522
											v625 = l3
										}
										if base.Ui32(v623) <= base.Ui32(v625) {
										} else {
											v628 = v623 - v625
											if v628 == int32(0) {
											} else {
												base.MemoryFill(m, v625+v67, int32(0), v628)
											}
										}
										v637 = l0 + int32(352)
										v638 = v623
										for {
											v645 = v637 - int32(128)
											v646 = int32(0)
											v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
											v656 = int32(16)
											v660 = v638 - v656
											if v660 != 0 {
												v637 = v637 + v656
												v638 = v660
												continue
											} else {
												break
											}
											break
										}
										v666 = v646
									} else {
										v525 = F_wc_Sha512Update(m, l0, l2, l3)
										mBase = m.M
										if v525 != 0 {
											v666 = v525
										} else {
											v528 = int32(-173)
											if l0 == int32(0) {
												v564 = v528
											} else {
												if v67 == int32(0) {
													v564 = v528
												} else {
													v533 = F_Sha512Final(m, l0)
													mBase = m.M
													if v533 != 0 {
														v564 = v533
													} else {
														v534 = int32(32)
														v538 = int32(16)
														v542 = int32(0)
														v546, v546__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
														v549, v549__h = 0x67332667ffc00b31, 0x8eb44a8768581511
														v552, v552__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
														v555, v555__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
														v535, v535__h, v539, v539__h, v543, v543__h = base.Simd_p_fx524(m, l0, v534, v67, v538, v542, v546, v546__h, v549, v549__h, v552, v552__h, v555, v555__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v542
														v561, v561__h = 0x0, 0x0
														base.Simd_p_v128_store(m, l0, int32(200), v561, v561__h)
														v564 = v542
													}
												}
											}
											v618 = v522
											v619 = int32(48)
											v621 = v564
											if v621 != 0 {
												v666 = v621
											} else {
												if v621 != 0 {
													v622 = l3
												} else {
													v622 = v619
												}
												v623 = v618
												v625 = v622
												if base.Ui32(v623) <= base.Ui32(v625) {
												} else {
													v628 = v623 - v625
													if v628 == int32(0) {
													} else {
														base.MemoryFill(m, v625+v67, int32(0), v628)
													}
												}
												v637 = l0 + int32(352)
												v638 = v623
												for {
													v645 = v637 - int32(128)
													v646 = int32(0)
													v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
													v656 = int32(16)
													v660 = v638 - v656
													if v660 != 0 {
														v637 = v637 + v656
														v638 = v660
														continue
													} else {
														break
													}
													break
												}
												v666 = v646
											}
										}
									}
								case 5:
									v565 = int32(128)
									if base.Ui32(v565) < base.Ui32(l3) {
										v574 = F_wc_Sha512Update(m, l0, l2, l3)
										mBase = m.M
										if v574 != 0 {
											v666 = v574
										} else {
											v577 = int32(-173)
											if l0 == int32(0) {
												v617 = v577
											} else {
												if v67 == int32(0) {
													v617 = v577
												} else {
													v582 = F_Sha512Final(m, l0)
													mBase = m.M
													if v582 != 0 {
														v617 = v582
													} else {
														v583 = int32(48)
														v587 = int32(32)
														v591 = int32(16)
														v595 = int32(0)
														v599, v599__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
														v602, v602__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
														v605, v605__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
														v608, v608__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
														v584, v584__h, v588, v588__h, v592, v592__h, v596, v596__h = base.Simd_p_fx513(m, l0, v583, v67, v587, v591, v595, v599, v599__h, v602, v602__h, v605, v605__h, v608, v608__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v595
														v614, v614__h = 0x0, 0x0
														base.Simd_p_v128_store(m, l0, int32(200), v614, v614__h)
														v617 = v595
													}
												}
											}
											v618 = v565
											v619 = int32(64)
											v621 = v617
											if v621 != 0 {
												v666 = v621
											} else {
												if v621 != 0 {
													v622 = l3
												} else {
													v622 = v619
												}
												v623 = v618
												v625 = v622
												if base.Ui32(v623) <= base.Ui32(v625) {
												} else {
													v628 = v623 - v625
													if v628 == int32(0) {
													} else {
														base.MemoryFill(m, v625+v67, int32(0), v628)
													}
												}
												v637 = l0 + int32(352)
												v638 = v623
												for {
													v645 = v637 - int32(128)
													v646 = int32(0)
													v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
													v656 = int32(16)
													v660 = v638 - v656
													if v660 != 0 {
														v637 = v637 + v656
														v638 = v660
														continue
													} else {
														break
													}
													break
												}
												v666 = v646
											}
										}
									} else {
										if l2 == int32(0) {
											v623 = v565
											v625 = l3
										} else {
											v570 = v565
											if l3 == int32(0) {
												v623 = v570
												v625 = l3
											} else {
												base.MemoryCopy(m, v67, l2, l3)
												v623 = v570
												v625 = l3
											}
										}
										if base.Ui32(v623) <= base.Ui32(v625) {
										} else {
											v628 = v623 - v625
											if v628 == int32(0) {
											} else {
												base.MemoryFill(m, v625+v67, int32(0), v628)
											}
										}
										v637 = l0 + int32(352)
										v638 = v623
										for {
											v645 = v637 - int32(128)
											v646 = int32(0)
											v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
											v656 = int32(16)
											v660 = v638 - v656
											if v660 != 0 {
												v637 = v637 + v656
												v638 = v660
												continue
											} else {
												break
											}
											break
										}
										v666 = v646
									}
								default:
									v666 = int32(-173)
								}
							}
						} else {
							v67 = l0 + int32(224)
							v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
							switch v69 - int32(3) {
							case 0:
								v72 = int32(64)
								if base.Ui32(l3) <= base.Ui32(v72) {
									if l2 != 0 {
										v570 = v72
										if l3 == int32(0) {
											v623 = v570
											v625 = l3
										} else {
											base.MemoryCopy(m, v67, l2, l3)
											v623 = v570
											v625 = l3
										}
									} else {
										v623 = v72
										v625 = l3
									}
									if base.Ui32(v623) <= base.Ui32(v625) {
									} else {
										v628 = v623 - v625
										if v628 == int32(0) {
										} else {
											base.MemoryFill(m, v625+v67, int32(0), v628)
										}
									}
									v637 = l0 + int32(352)
									v638 = v623
									for {
										v645 = v637 - int32(128)
										v646 = int32(0)
										v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
										v656 = int32(16)
										v660 = v638 - v656
										if v660 != 0 {
											v637 = v637 + v656
											v638 = v660
											continue
										} else {
											break
										}
										break
									}
									v666 = v646
								} else {
									v80 = m.G0
									v82 = v80 - int32(16)
									m.G0 = v82
									v84 = int32(-173)
									if l0 == int32(0) {
										v192 = v84
									} else {
										if l3 != 0 {
											v88 = l2
										} else {
											v88 = int32(1)
										}
										if v88 == int32(0) {
											v192 = v84
										} else {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if base.Ui32(int32(63)) < base.Ui32(v92) {
												v192 = int32(-132)
											} else {
												v95 = int32(0)
												if l2|l3 == v95 {
													v192 = v95
												} else {
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v100 = v99 + l3
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v100
													if base.Ui32(v100) < base.Ui32(v99) {
														v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v103 + int32(1)
													} else {
													}
													v108 = l0 + int32(12)
													if v92 == int32(0) {
														v136 = l2
														v137 = l3
													} else {
														v114 = int32(64) - v92
														if base.Ui32(v114) <= base.Ui32(l3) {
															v116 = int32(-1)
														} else {
															v116 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = v116
														v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
														v124 = v118&v114 | l3&(v120^int32(-1))
														if v124 != 0 {
															base.MemoryCopy(m, v108+v92, l2, v124)
														} else {
														}
														v127 = v124 + v92
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v127
														v129 = l3 - v124
														v130 = l2 + v124
														if v127 != int32(64) {
															v136 = v130
															v137 = v129
														} else {
															F_Transform_1(m, l0, v108)
															mBase = m.M
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
															v136 = v130
															v137 = v129
														}
													}
													if base.Ui32(int32(64)) <= base.Ui32(v137) {
														v143 = v136
														v144 = v137
														for {
															v150 = int32(48)
															v154 = int32(32)
															v158 = int32(16)
															v162 = int32(0)
															v151, v151__h, v155, v155__h, v159, v159__h, v163, v163__h = base.Simd_p_fx19(m, v143, v150, v108, v154, v158, v162)
															F_Transform_1(m, l0, v108)
															mBase = m.M
															v167 = int32(-64)
															v168 = v143 - v167
															v170 = v144 + v167
															if base.Ui32(int32(63)) < base.Ui32(v170) {
																v143 = v168
																v144 = v170
																continue
															} else {
																break
															}
															break
														}
														v174 = v168
														v175 = v170
													} else {
														v174 = v136
														v175 = v137
													}
													if v175 == int32(0) {
														v192 = v95
													} else {
														if v175 != 0 {
															base.MemoryCopy(m, v108, v174, v175)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v175
														v192 = v95
													}
												}
											}
										}
									}
									m.G0 = v82 + int32(16)
									if v192 != 0 {
										v666 = v192
									} else {
										v201 = int32(-173)
										if l0 == int32(0) {
											v271 = v201
										} else {
											if v67 == int32(0) {
												v271 = v201
											} else {
												v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												if base.Ui32(int32(63)) < base.Ui32(v207) {
													v271 = int32(-132)
												} else {
													v211 = l0 + int32(12)
													v213 = int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v207)), 0, 1))) = uint8(v213)
													v216 = v207 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v216
													if base.Ui32(int32(56)) <= base.Ui32(v207) {
														if v207 == int32(63) {
														} else {
															v223 = v207 ^ int32(63)
															if v223 == int32(0) {
															} else {
																base.MemoryFill(m, v216+v211, int32(0), v223)
															}
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(64)
														F_Transform_1(m, l0, v211)
														mBase = m.M
														v233 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v233
														v236 = v233
													} else {
														v236 = v216
													}
													v240 = int32(56) - v236
													if v240 != 0 {
														base.MemoryFill(m, v236+v211, int32(0), v240)
													} else {
													}
													v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v245 = int32(3)
													v246 = v244 << (uint(v245) % 32)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v246
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v246
													v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													v254 = v249<<(uint(v245)%32) | int32(base.Ui32(v244)>>(uint(int32(29))%32))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v254
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v254
													F_Transform_1(m, l0, v211)
													mBase = m.M
													v258 = int32(76)
													v260 = int32(0)
													v259, v259__h = base.Simd_p_fx523(m, l0, v258, v67, v260)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v260
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
													v266, v266__h = 0xefcdab8967452301, 0x1032547698badcfe
													base.Simd_p_v128_store(m, l0, v258, v266, v266__h)
													v271 = int32(0)
												}
											}
										}
										v618 = v72
										v619 = int32(16)
										v621 = v271
										if v621 != 0 {
											v666 = v621
										} else {
											if v621 != 0 {
												v622 = l3
											} else {
												v622 = v619
											}
											v623 = v618
											v625 = v622
											if base.Ui32(v623) <= base.Ui32(v625) {
											} else {
												v628 = v623 - v625
												if v628 == int32(0) {
												} else {
													base.MemoryFill(m, v625+v67, int32(0), v628)
												}
											}
											v637 = l0 + int32(352)
											v638 = v623
											for {
												v645 = v637 - int32(128)
												v646 = int32(0)
												v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
												v656 = int32(16)
												v660 = v638 - v656
												if v660 != 0 {
													v637 = v637 + v656
													v638 = v660
													continue
												} else {
													break
												}
												break
											}
											v666 = v646
										}
									}
								}
							case 1:
								v273 = int32(64)
								if base.Ui32(l3) <= base.Ui32(v273) {
									if l2 != 0 {
										v570 = v273
										if l3 == int32(0) {
											v623 = v570
											v625 = l3
										} else {
											base.MemoryCopy(m, v67, l2, l3)
											v623 = v570
											v625 = l3
										}
									} else {
										v623 = v273
										v625 = l3
									}
									if base.Ui32(v623) <= base.Ui32(v625) {
									} else {
										v628 = v623 - v625
										if v628 == int32(0) {
										} else {
											base.MemoryFill(m, v625+v67, int32(0), v628)
										}
									}
									v637 = l0 + int32(352)
									v638 = v623
									for {
										v645 = v637 - int32(128)
										v646 = int32(0)
										v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
										v656 = int32(16)
										v660 = v638 - v656
										if v660 != 0 {
											v637 = v637 + v656
											v638 = v660
											continue
										} else {
											break
										}
										break
									}
									v666 = v646
								} else {
									v276 = F_wc_ShaUpdate(m, l0, l2, l3)
									mBase = m.M
									if v276 != 0 {
										v666 = v276
									} else {
										v278 = F_wc_ShaFinal(m, l0, v67)
										mBase = m.M
										v618 = v273
										v619 = int32(20)
										v621 = v278
										if v621 != 0 {
											v666 = v621
										} else {
											if v621 != 0 {
												v622 = l3
											} else {
												v622 = v619
											}
											v623 = v618
											v625 = v622
											if base.Ui32(v623) <= base.Ui32(v625) {
											} else {
												v628 = v623 - v625
												if v628 == int32(0) {
												} else {
													base.MemoryFill(m, v625+v67, int32(0), v628)
												}
											}
											v637 = l0 + int32(352)
											v638 = v623
											for {
												v645 = v637 - int32(128)
												v646 = int32(0)
												v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
												v656 = int32(16)
												v660 = v638 - v656
												if v660 != 0 {
													v637 = v637 + v656
													v638 = v660
													continue
												} else {
													break
												}
												break
											}
											v666 = v646
										}
									}
								}
							case 2:
								v279 = int32(64)
								if base.Ui32(l3) <= base.Ui32(v279) {
									if l2 != 0 {
										v570 = v279
										if l3 == int32(0) {
											v623 = v570
											v625 = l3
										} else {
											base.MemoryCopy(m, v67, l2, l3)
											v623 = v570
											v625 = l3
										}
									} else {
										v623 = v279
										v625 = l3
									}
									if base.Ui32(v623) <= base.Ui32(v625) {
									} else {
										v628 = v623 - v625
										if v628 == int32(0) {
										} else {
											base.MemoryFill(m, v625+v67, int32(0), v628)
										}
									}
									v637 = l0 + int32(352)
									v638 = v623
									for {
										v645 = v637 - int32(128)
										v646 = int32(0)
										v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
										v656 = int32(16)
										v660 = v638 - v656
										if v660 != 0 {
											v637 = v637 + v656
											v638 = v660
											continue
										} else {
											break
										}
										break
									}
									v666 = v646
								} else {
									v282 = F_wc_Sha256Update(m, l0, l2, l3)
									mBase = m.M
									if v282 != 0 {
										v666 = v282
									} else {
										v285 = int32(-173)
										if l0 == int32(0) {
											v393 = v285
										} else {
											if v67 == int32(0) {
												v393 = v285
											} else {
												v290 = F_Sha256Final(m, l0)
												mBase = m.M
												if v290 != 0 {
													v393 = v290
												} else {
													v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v292 = int32(16)
													v295 = int32(-16711936)
													v297 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v291^base.I32_rotr(v291, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v291, v297)
													v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v303^base.I32_rotr(v303, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v303, v297)
													v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v315^base.I32_rotr(v315, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v315, v297)
													v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v327^base.I32_rotr(v327, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v327, v297)
													v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v339^base.I32_rotr(v339, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v339, v297)
													v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v351^base.I32_rotr(v351, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v351, v297)
													v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v373 = int32(base.Ui32((v363^base.I32_rotr(v363, v292))&v295)>>(uint(v297)%32)) ^ base.I32_rotr(v363, v297)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v373
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4))) = v373
													v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 8))) = v376
													v378 = int32(0)
													v379, v379__h = base.Simd_p_fx119(m, l0, v378, v67)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v378
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
													v387, v387__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
													base.Simd_p_v128_store(m, l0, v378, v387, v387__h)
													v390, v390__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
													base.Simd_p_v128_store(m, l0, v292, v390, v390__h)
													v393 = v378
												}
											}
										}
										v618 = v279
										v619 = int32(28)
										v621 = v393
										if v621 != 0 {
											v666 = v621
										} else {
											if v621 != 0 {
												v622 = l3
											} else {
												v622 = v619
											}
											v623 = v618
											v625 = v622
											if base.Ui32(v623) <= base.Ui32(v625) {
											} else {
												v628 = v623 - v625
												if v628 == int32(0) {
												} else {
													base.MemoryFill(m, v625+v67, int32(0), v628)
												}
											}
											v637 = l0 + int32(352)
											v638 = v623
											for {
												v645 = v637 - int32(128)
												v646 = int32(0)
												v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
												v656 = int32(16)
												v660 = v638 - v656
												if v660 != 0 {
													v637 = v637 + v656
													v638 = v660
													continue
												} else {
													break
												}
												break
											}
											v666 = v646
										}
									}
								}
							case 3:
								v394 = int32(64)
								if base.Ui32(l3) <= base.Ui32(v394) {
									if l2 != 0 {
										v570 = v394
										if l3 == int32(0) {
											v623 = v570
											v625 = l3
										} else {
											base.MemoryCopy(m, v67, l2, l3)
											v623 = v570
											v625 = l3
										}
									} else {
										v623 = v394
										v625 = l3
									}
									if base.Ui32(v623) <= base.Ui32(v625) {
									} else {
										v628 = v623 - v625
										if v628 == int32(0) {
										} else {
											base.MemoryFill(m, v625+v67, int32(0), v628)
										}
									}
									v637 = l0 + int32(352)
									v638 = v623
									for {
										v645 = v637 - int32(128)
										v646 = int32(0)
										v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
										v656 = int32(16)
										v660 = v638 - v656
										if v660 != 0 {
											v637 = v637 + v656
											v638 = v660
											continue
										} else {
											break
										}
										break
									}
									v666 = v646
								} else {
									v397 = F_wc_Sha256Update(m, l0, l2, l3)
									mBase = m.M
									if v397 != 0 {
										v666 = v397
									} else {
										v400 = int32(-173)
										if l0 == int32(0) {
											v521 = v400
										} else {
											if v67 == int32(0) {
												v521 = v400
											} else {
												v405 = F_Sha256Final(m, l0)
												mBase = m.M
												if v405 != 0 {
													v521 = v405
												} else {
													v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v407 = int32(16)
													v410 = int32(-16711936)
													v412 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(base.Ui32((v406^base.I32_rotr(v406, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v406, v412)
													v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(base.Ui32((v418^base.I32_rotr(v418, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v418, v412)
													v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(base.Ui32((v430^base.I32_rotr(v430, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v430, v412)
													v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(base.Ui32((v442^base.I32_rotr(v442, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v442, v412)
													v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(base.Ui32((v454^base.I32_rotr(v454, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v454, v412)
													v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(base.Ui32((v466^base.I32_rotr(v466, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v466, v412)
													v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(base.Ui32((v478^base.I32_rotr(v478, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v478, v412)
													v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32((v490^base.I32_rotr(v490, v407))&v410)>>(uint(v412)%32)) ^ base.I32_rotr(v490, v412)
													v506 = int32(0)
													v510, v510__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
													v513, v513__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
													v503, v503__h, v507, v507__h = base.Simd_p_fx381(m, l0, v407, v67, v506, v510, v510__h, v513, v513__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v506
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
													v521 = v506
												}
											}
										}
										v618 = v394
										v619 = int32(32)
										v621 = v521
										if v621 != 0 {
											v666 = v621
										} else {
											if v621 != 0 {
												v622 = l3
											} else {
												v622 = v619
											}
											v623 = v618
											v625 = v622
											if base.Ui32(v623) <= base.Ui32(v625) {
											} else {
												v628 = v623 - v625
												if v628 == int32(0) {
												} else {
													base.MemoryFill(m, v625+v67, int32(0), v628)
												}
											}
											v637 = l0 + int32(352)
											v638 = v623
											for {
												v645 = v637 - int32(128)
												v646 = int32(0)
												v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
												v656 = int32(16)
												v660 = v638 - v656
												if v660 != 0 {
													v637 = v637 + v656
													v638 = v660
													continue
												} else {
													break
												}
												break
											}
											v666 = v646
										}
									}
								}
							case 4:
								v522 = int32(128)
								if base.Ui32(l3) <= base.Ui32(v522) {
									if l2 != 0 {
										v570 = v522
										if l3 == int32(0) {
											v623 = v570
											v625 = l3
										} else {
											base.MemoryCopy(m, v67, l2, l3)
											v623 = v570
											v625 = l3
										}
									} else {
										v623 = v522
										v625 = l3
									}
									if base.Ui32(v623) <= base.Ui32(v625) {
									} else {
										v628 = v623 - v625
										if v628 == int32(0) {
										} else {
											base.MemoryFill(m, v625+v67, int32(0), v628)
										}
									}
									v637 = l0 + int32(352)
									v638 = v623
									for {
										v645 = v637 - int32(128)
										v646 = int32(0)
										v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
										v656 = int32(16)
										v660 = v638 - v656
										if v660 != 0 {
											v637 = v637 + v656
											v638 = v660
											continue
										} else {
											break
										}
										break
									}
									v666 = v646
								} else {
									v525 = F_wc_Sha512Update(m, l0, l2, l3)
									mBase = m.M
									if v525 != 0 {
										v666 = v525
									} else {
										v528 = int32(-173)
										if l0 == int32(0) {
											v564 = v528
										} else {
											if v67 == int32(0) {
												v564 = v528
											} else {
												v533 = F_Sha512Final(m, l0)
												mBase = m.M
												if v533 != 0 {
													v564 = v533
												} else {
													v534 = int32(32)
													v538 = int32(16)
													v542 = int32(0)
													v546, v546__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
													v549, v549__h = 0x67332667ffc00b31, 0x8eb44a8768581511
													v552, v552__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
													v555, v555__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
													v535, v535__h, v539, v539__h, v543, v543__h = base.Simd_p_fx524(m, l0, v534, v67, v538, v542, v546, v546__h, v549, v549__h, v552, v552__h, v555, v555__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v542
													v561, v561__h = 0x0, 0x0
													base.Simd_p_v128_store(m, l0, int32(200), v561, v561__h)
													v564 = v542
												}
											}
										}
										v618 = v522
										v619 = int32(48)
										v621 = v564
										if v621 != 0 {
											v666 = v621
										} else {
											if v621 != 0 {
												v622 = l3
											} else {
												v622 = v619
											}
											v623 = v618
											v625 = v622
											if base.Ui32(v623) <= base.Ui32(v625) {
											} else {
												v628 = v623 - v625
												if v628 == int32(0) {
												} else {
													base.MemoryFill(m, v625+v67, int32(0), v628)
												}
											}
											v637 = l0 + int32(352)
											v638 = v623
											for {
												v645 = v637 - int32(128)
												v646 = int32(0)
												v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
												v656 = int32(16)
												v660 = v638 - v656
												if v660 != 0 {
													v637 = v637 + v656
													v638 = v660
													continue
												} else {
													break
												}
												break
											}
											v666 = v646
										}
									}
								}
							case 5:
								v565 = int32(128)
								if base.Ui32(v565) < base.Ui32(l3) {
									v574 = F_wc_Sha512Update(m, l0, l2, l3)
									mBase = m.M
									if v574 != 0 {
										v666 = v574
									} else {
										v577 = int32(-173)
										if l0 == int32(0) {
											v617 = v577
										} else {
											if v67 == int32(0) {
												v617 = v577
											} else {
												v582 = F_Sha512Final(m, l0)
												mBase = m.M
												if v582 != 0 {
													v617 = v582
												} else {
													v583 = int32(48)
													v587 = int32(32)
													v591 = int32(16)
													v595 = int32(0)
													v599, v599__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
													v602, v602__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
													v605, v605__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
													v608, v608__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
													v584, v584__h, v588, v588__h, v592, v592__h, v596, v596__h = base.Simd_p_fx513(m, l0, v583, v67, v587, v591, v595, v599, v599__h, v602, v602__h, v605, v605__h, v608, v608__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v595
													v614, v614__h = 0x0, 0x0
													base.Simd_p_v128_store(m, l0, int32(200), v614, v614__h)
													v617 = v595
												}
											}
										}
										v618 = v565
										v619 = int32(64)
										v621 = v617
										if v621 != 0 {
											v666 = v621
										} else {
											if v621 != 0 {
												v622 = l3
											} else {
												v622 = v619
											}
											v623 = v618
											v625 = v622
											if base.Ui32(v623) <= base.Ui32(v625) {
											} else {
												v628 = v623 - v625
												if v628 == int32(0) {
												} else {
													base.MemoryFill(m, v625+v67, int32(0), v628)
												}
											}
											v637 = l0 + int32(352)
											v638 = v623
											for {
												v645 = v637 - int32(128)
												v646 = int32(0)
												v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
												v656 = int32(16)
												v660 = v638 - v656
												if v660 != 0 {
													v637 = v637 + v656
													v638 = v660
													continue
												} else {
													break
												}
												break
											}
											v666 = v646
										}
									}
								} else {
									if l2 == int32(0) {
										v623 = v565
										v625 = l3
									} else {
										v570 = v565
										if l3 == int32(0) {
											v623 = v570
											v625 = l3
										} else {
											base.MemoryCopy(m, v67, l2, l3)
											v623 = v570
											v625 = l3
										}
									}
									if base.Ui32(v623) <= base.Ui32(v625) {
									} else {
										v628 = v623 - v625
										if v628 == int32(0) {
										} else {
											base.MemoryFill(m, v625+v67, int32(0), v628)
										}
									}
									v637 = l0 + int32(352)
									v638 = v623
									for {
										v645 = v637 - int32(128)
										v646 = int32(0)
										v647, v647__h, v649, v649__h, v653, v653__h = base.Simd_p_fx882(m, v645, v646, v637, 0x5c5c5c5c5c5c5c5c, 0x5c5c5c5c5c5c5c5c, 0x3636363636363636, 0x3636363636363636)
										v656 = int32(16)
										v660 = v638 - v656
										if v660 != 0 {
											v637 = v637 + v656
											v638 = v660
											continue
										} else {
											break
										}
										break
									}
									v666 = v646
								}
							default:
								v666 = int32(-173)
							}
						}
					}
				}
			}
		}
	}
	return v666
}
func F_wc_HmacUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v125 int32
	_ = v125
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v129 int32
	_ = v129
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v133 int32
	_ = v133
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	v5 = int32(-173)
	if l0 == int32(0) {
		v177 = v5
		return v177
	} else {
		if l2 != 0 {
			v9 = l1
		} else {
			v9 = int32(1)
		}
		if v9 == int32(0) {
			v177 = v5
			return v177
		} else {
			v12 = int32(0)
			if l2 == v12 {
				v177 = v12
				return v177
			} else {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
				if v15 == int32(0) {
					v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					v20 = l0 + int32(224)
					switch v18 - int32(3) {
					case 0:
						v25 = F_wc_Md5Update(m, l0, v20, int32(64))
						mBase = m.M
						v38 = v25
					case 1:
						v27 = F_wc_ShaUpdate(m, l0, v20, int32(64))
						mBase = m.M
						v38 = v27
					case 2:
						v29 = F_wc_Sha256Update(m, l0, v20, int32(64))
						mBase = m.M
						v38 = v29
					case 3:
						v31 = F_wc_Sha256Update(m, l0, v20, int32(64))
						mBase = m.M
						v38 = v31
					case 4:
						v33 = F_wc_Sha512Update(m, l0, v20, int32(128))
						mBase = m.M
						v38 = v33
					case 5:
						v35 = F_wc_Sha512Update(m, l0, v20, int32(128))
						mBase = m.M
						v36 = v35
						v38 = v36
					default:
						v36 = int32(0)
						v38 = v36
					}
					if v38 != 0 {
						v177 = v38
						return v177
					} else {
						v39 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v39)
						v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
						switch v43 - int32(3) {
						case 0:
							v51 = m.G0
							v53 = v51 - int32(16)
							m.G0 = v53
							v55 = int32(-173)
							if l0 == int32(0) {
								v163 = v55
							} else {
								if l2 != 0 {
									v59 = l1
								} else {
									v59 = int32(1)
								}
								if v59 == int32(0) {
									v163 = v55
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if base.Ui32(int32(63)) < base.Ui32(v63) {
										v163 = int32(-132)
									} else {
										v66 = int32(0)
										if l1|l2 == v66 {
											v163 = v66
										} else {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v71 = v70 + l2
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71
											if base.Ui32(v71) < base.Ui32(v70) {
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v74 + int32(1)
											} else {
											}
											v79 = l0 + int32(12)
											if v63 == int32(0) {
												v107 = l1
												v108 = l2
											} else {
												v85 = int32(64) - v63
												if base.Ui32(v85) <= base.Ui32(l2) {
													v87 = int32(-1)
												} else {
													v87 = int32(0)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v87
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
												v95 = v89&v85 | l2&(v91^int32(-1))
												if v95 != 0 {
													base.MemoryCopy(m, v79+v63, l1, v95)
												} else {
												}
												v98 = v95 + v63
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v98
												v100 = l2 - v95
												v101 = l1 + v95
												if v98 != int32(64) {
													v107 = v101
													v108 = v100
												} else {
													F_Transform_1(m, l0, v79)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
													v107 = v101
													v108 = v100
												}
											}
											if base.Ui32(int32(64)) <= base.Ui32(v108) {
												v114 = v107
												v115 = v108
												for {
													v121 = int32(48)
													v125 = int32(32)
													v129 = int32(16)
													v133 = int32(0)
													v122, v122__h, v126, v126__h, v130, v130__h, v134, v134__h = base.Simd_p_fx19(m, v114, v121, v79, v125, v129, v133)
													F_Transform_1(m, l0, v79)
													mBase = m.M
													v138 = int32(-64)
													v139 = v114 - v138
													v141 = v115 + v138
													if base.Ui32(int32(63)) < base.Ui32(v141) {
														v114 = v139
														v115 = v141
														continue
													} else {
														break
													}
													break
												}
												v145 = v139
												v146 = v141
											} else {
												v145 = v107
												v146 = v108
											}
											if v146 == int32(0) {
												v163 = v66
											} else {
												if v146 != 0 {
													base.MemoryCopy(m, v79, v145, v146)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v146
												v163 = v66
											}
										}
									}
								}
							}
							m.G0 = v53 + int32(16)
							return v163
						case 1:
							v168 = F_wc_ShaUpdate(m, l0, l1, l2)
							mBase = m.M
							return v168
						case 2:
							v170 = F_wc_Sha256Update(m, l0, l1, l2)
							mBase = m.M
							return v170
						case 3:
							v172 = F_wc_Sha256Update(m, l0, l1, l2)
							mBase = m.M
							return v172
						case 4:
							v174 = F_wc_Sha512Update(m, l0, l1, l2)
							mBase = m.M
							return v174
						case 5:
							v176 = F_wc_Sha512Update(m, l0, l1, l2)
							mBase = m.M
							v177 = v176
							return v177
						default:
							v177 = int32(0)
							return v177
						}
					}
				} else {
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					switch v43 - int32(3) {
					case 0:
						v51 = m.G0
						v53 = v51 - int32(16)
						m.G0 = v53
						v55 = int32(-173)
						if l0 == int32(0) {
							v163 = v55
						} else {
							if l2 != 0 {
								v59 = l1
							} else {
								v59 = int32(1)
							}
							if v59 == int32(0) {
								v163 = v55
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if base.Ui32(int32(63)) < base.Ui32(v63) {
									v163 = int32(-132)
								} else {
									v66 = int32(0)
									if l1|l2 == v66 {
										v163 = v66
									} else {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v71 = v70 + l2
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71
										if base.Ui32(v71) < base.Ui32(v70) {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v74 + int32(1)
										} else {
										}
										v79 = l0 + int32(12)
										if v63 == int32(0) {
											v107 = l1
											v108 = l2
										} else {
											v85 = int32(64) - v63
											if base.Ui32(v85) <= base.Ui32(l2) {
												v87 = int32(-1)
											} else {
												v87 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v87
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
											v95 = v89&v85 | l2&(v91^int32(-1))
											if v95 != 0 {
												base.MemoryCopy(m, v79+v63, l1, v95)
											} else {
											}
											v98 = v95 + v63
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v98
											v100 = l2 - v95
											v101 = l1 + v95
											if v98 != int32(64) {
												v107 = v101
												v108 = v100
											} else {
												F_Transform_1(m, l0, v79)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
												v107 = v101
												v108 = v100
											}
										}
										if base.Ui32(int32(64)) <= base.Ui32(v108) {
											v114 = v107
											v115 = v108
											for {
												v121 = int32(48)
												v125 = int32(32)
												v129 = int32(16)
												v133 = int32(0)
												v122, v122__h, v126, v126__h, v130, v130__h, v134, v134__h = base.Simd_p_fx19(m, v114, v121, v79, v125, v129, v133)
												F_Transform_1(m, l0, v79)
												mBase = m.M
												v138 = int32(-64)
												v139 = v114 - v138
												v141 = v115 + v138
												if base.Ui32(int32(63)) < base.Ui32(v141) {
													v114 = v139
													v115 = v141
													continue
												} else {
													break
												}
												break
											}
											v145 = v139
											v146 = v141
										} else {
											v145 = v107
											v146 = v108
										}
										if v146 == int32(0) {
											v163 = v66
										} else {
											if v146 != 0 {
												base.MemoryCopy(m, v79, v145, v146)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v146
											v163 = v66
										}
									}
								}
							}
						}
						m.G0 = v53 + int32(16)
						return v163
					case 1:
						v168 = F_wc_ShaUpdate(m, l0, l1, l2)
						mBase = m.M
						return v168
					case 2:
						v170 = F_wc_Sha256Update(m, l0, l1, l2)
						mBase = m.M
						return v170
					case 3:
						v172 = F_wc_Sha256Update(m, l0, l1, l2)
						mBase = m.M
						return v172
					case 4:
						v174 = F_wc_Sha512Update(m, l0, l1, l2)
						mBase = m.M
						return v174
					case 5:
						v176 = F_wc_Sha512Update(m, l0, l1, l2)
						mBase = m.M
						v177 = v176
						return v177
					default:
						v177 = int32(0)
						return v177
					}
				}
			}
		}
	}
}
func F_wc_InitSha(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6, v6__h = 0xefcdab8967452301, 0x1032547698badcfe
		v7 = int32(76)
		base.Simd_p_v128_store(m, l0, v7, v6, v6__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8))) = int64(3285377520)
		v11 = int32(0)
		base.MemoryFill(m, l0, v11, v7)
		return v11
	}
}
func F_wc_InitSha512_256_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v26, v26__h uint64
	_, _ = v26, v26__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = int32(0)
		base.MemoryFill(m, l0-int32(-64), v10, int32(160))
		v13, v13__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
		base.Simd_p_v128_store(m, l0, int32(48), v13, v13__h)
		v16, v16__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
		base.Simd_p_v128_store(m, l0, int32(32), v16, v16__h)
		v19, v19__h = 0x2393b86b6f53b151, 0x963877195940eabd
		base.Simd_p_v128_store(m, l0, int32(16), v19, v19__h)
		v22, v22__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
		base.Simd_p_v128_store(m, l0, v10, v22, v22__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l1
		v26, v26__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v26, v26__h)
		return v10
	}
}
func F_wc_InitSha_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(-1009589776)
		v10, v10__h = 0xefcdab8967452301, 0x1032547698badcfe
		v11 = int32(76)
		base.Simd_p_v128_store(m, l0, v11, v10, v10__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = l1
		v14 = int32(0)
		base.MemoryFill(m, l0, v14, v11)
		return v14
	}
}
func F_wc_Poly1305_MAC(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(-173)
	if l0 == int32(0) {
		v64 = v14
	} else {
		if l3 == int32(0) {
			v64 = v14
		} else {
			if l5 == int32(0) {
				v64 = v14
			} else {
				if base.Ui32(l6) < base.Ui32(int32(16)) {
					v64 = v14
				} else {
					if l2 == int32(0) {
						v40 = F_wc_Poly1305Update(m, l0, l3, l4)
						mBase = m.M
						if v40 != 0 {
							v64 = v40
						} else {
							if l4 == int32(0) {
								v55 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
								v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
								mBase = m.M
								if v62 != 0 {
									v64 = v62
								} else {
									v63 = F_wc_Poly1305Final(m, l0, l5)
									mBase = m.M
									v64 = v63
								}
							} else {
								v43 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 8))) = v43
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v43
								v47 = int32(0)
								v50 = (v47 - l4) & int32(15)
								if v50 == v47 {
									v55 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
									v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
									mBase = m.M
									if v62 != 0 {
										v64 = v62
									} else {
										v63 = F_wc_Poly1305Final(m, l0, l5)
										mBase = m.M
										v64 = v63
									}
								} else {
									v53 = F_wc_Poly1305Update(m, l0, v12, v50)
									mBase = m.M
									if v53 != 0 {
										v64 = v53
									} else {
										v55 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
										v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
										mBase = m.M
										if v62 != 0 {
											v64 = v62
										} else {
											v63 = F_wc_Poly1305Final(m, l0, l5)
											mBase = m.M
											v64 = v63
										}
									}
								}
							}
						}
					} else {
						if l1 == int32(0) {
							v64 = v14
						} else {
							v27 = F_wc_Poly1305Update(m, l0, l1, l2)
							mBase = m.M
							if v27 != 0 {
								v64 = v27
							} else {
								v28 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 8))) = v28
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v28
								v32 = int32(0)
								v35 = (v32 - l2) & int32(15)
								if v35 == v32 {
									v40 = F_wc_Poly1305Update(m, l0, l3, l4)
									mBase = m.M
									if v40 != 0 {
										v64 = v40
									} else {
										if l4 == int32(0) {
											v55 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
											v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
											mBase = m.M
											if v62 != 0 {
												v64 = v62
											} else {
												v63 = F_wc_Poly1305Final(m, l0, l5)
												mBase = m.M
												v64 = v63
											}
										} else {
											v43 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 8))) = v43
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v43
											v47 = int32(0)
											v50 = (v47 - l4) & int32(15)
											if v50 == v47 {
												v55 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
												v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
												mBase = m.M
												if v62 != 0 {
													v64 = v62
												} else {
													v63 = F_wc_Poly1305Final(m, l0, l5)
													mBase = m.M
													v64 = v63
												}
											} else {
												v53 = F_wc_Poly1305Update(m, l0, v12, v50)
												mBase = m.M
												if v53 != 0 {
													v64 = v53
												} else {
													v55 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
													v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
													mBase = m.M
													if v62 != 0 {
														v64 = v62
													} else {
														v63 = F_wc_Poly1305Final(m, l0, l5)
														mBase = m.M
														v64 = v63
													}
												}
											}
										}
									}
								} else {
									v38 = F_wc_Poly1305Update(m, l0, v12, v35)
									mBase = m.M
									if v38 != 0 {
										v64 = v38
									} else {
										v40 = F_wc_Poly1305Update(m, l0, l3, l4)
										mBase = m.M
										if v40 != 0 {
											v64 = v40
										} else {
											if l4 == int32(0) {
												v55 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
												v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
												mBase = m.M
												if v62 != 0 {
													v64 = v62
												} else {
													v63 = F_wc_Poly1305Final(m, l0, l5)
													mBase = m.M
													v64 = v63
												}
											} else {
												v43 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 8))) = v43
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v43
												v47 = int32(0)
												v50 = (v47 - l4) & int32(15)
												if v50 == v47 {
													v55 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
													v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
													mBase = m.M
													if v62 != 0 {
														v64 = v62
													} else {
														v63 = F_wc_Poly1305Final(m, l0, l5)
														mBase = m.M
														v64 = v63
													}
												} else {
													v53 = F_wc_Poly1305Update(m, l0, v12, v50)
													mBase = m.M
													if v53 != 0 {
														v64 = v53
													} else {
														v55 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v55
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l4
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v55
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
														v62 = F_wc_Poly1305Update(m, l0, v12, int32(16))
														mBase = m.M
														if v62 != 0 {
															v64 = v62
														} else {
															v63 = F_wc_Poly1305Final(m, l0, l5)
															mBase = m.M
															v64 = v63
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
	m.G0 = v12 + int32(16)
	return v64
}
func F_wc_RsaSSL_Verify_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v8 = int32(0)
	if l4 == v8 {
		return int32(-173)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16500, 4)))
		v16 = int32(1)
		v18 = int32(4)
		v19 = l6 - v18
		if base.Ui32(v19) <= base.Ui32(v18) {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(15989280))), 0, 1))))
			v25 = v24
		} else {
			v25 = v8
		}
		v26 = int32(0)
		v29 = F_RsaPrivateDecryptEx(m, l0, l1, l2, l3, int32(0), l4, v16, v16, l5, l6, v25, v26, v26, int32(-1), v14)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			return v29
		}
	}
}
func F_wc_RsaSetRNG(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	v4 = int32(-173)
	if l0 == int32(0) {
		v11 = v4
	} else {
		if l1 == int32(0) {
			v11 = v4
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16500, 4))) = l1
			v11 = int32(0)
		}
	}
	return v11
}
func F_wc_Sha224Copy(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	v5 = int32(-173)
	if l0 == int32(0) {
		v37 = v5
	} else {
		if l1 == int32(0) {
			v37 = v5
		} else {
			v10 = base.AtomicFence(m)
			v12 = l1 & int32(3)
			if v12 == int32(0) {
				base.MemoryFill(m, l1, int32(0), int32(112))
			} else {
				v19 = int32(4) - v12
				if v19 != 0 {
					base.MemoryFill(m, l1, int32(0), v19)
				} else {
				}
				v22 = l1 + v19
				v23 = int32(0)
				base.MemoryFill(m, v22, v23, int32(108))
				if v12 == v23 {
				} else {
					base.MemoryFill(m, v22+int32(108), int32(0), v12)
				}
			}
			v33 = base.AtomicFence(m)
			base.MemoryCopy(m, l1, l0, int32(112))
			v37 = int32(0)
		}
	}
	return v37
}
func F_wc_Sha224Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v128, v128__h uint64
	_, _ = v128, v128__h
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	if v8 == v4 {
		v27 = int32(-173)
	} else {
		v15 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v15
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
		v19, v19__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
		base.Simd_p_v128_store(m, v8, int32(16), v19, v19__h)
		v22, v22__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
		base.Simd_p_v128_store(m, v8, v15, v22, v22__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v4
		v27 = v15
	}
	if v27 == int32(0) {
		v30 = F_wc_Sha256Update(m, v8, l0, l1)
		mBase = m.M
		if v30 == int32(0) {
			v34 = int32(-173)
			if v8 == int32(0) {
				v142 = v34
			} else {
				if l2 == int32(0) {
					v142 = v34
				} else {
					v39 = F_Sha256Final(m, v8)
					mBase = m.M
					if v39 != 0 {
						v142 = v39
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
						v41 = int32(16)
						v44 = int32(-16711936)
						v46 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(base.Ui32((v40^base.I32_rotr(v40, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v40, v46)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(base.Ui32((v52^base.I32_rotr(v52, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v52, v46)
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(base.Ui32((v64^base.I32_rotr(v64, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v64, v46)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(base.Ui32((v76^base.I32_rotr(v76, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v76, v46)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(base.Ui32((v88^base.I32_rotr(v88, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v88, v46)
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(base.Ui32((v100^base.I32_rotr(v100, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v100, v46)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
						v122 = int32(base.Ui32((v112^base.I32_rotr(v112, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v112, v46)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v122
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v122
						v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v125
						v127 = int32(0)
						base.Simd_p_fx0(m, v8, l2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v127
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
						v136, v136__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
						base.Simd_p_v128_store(m, v8, v127, v136, v136__h)
						v139, v139__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
						base.Simd_p_v128_store(m, v8, v41, v139, v139__h)
						v142 = v127
					}
				}
			}
			v143 = v142
		} else {
			v143 = v30
		}
		if v8 != 0 {
			v146 = base.AtomicFence(m)
			v148 = v8 & int32(3)
			if v148 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(112))
			} else {
				v155 = int32(4) - v148
				if v155 != 0 {
					base.MemoryFill(m, v8, int32(0), v155)
				} else {
				}
				v158 = v8 + v155
				v159 = int32(0)
				base.MemoryFill(m, v158, v159, int32(108))
				if v148 == v159 {
				} else {
					if v148 == int32(0) {
					} else {
						base.MemoryFill(m, v158+int32(108), int32(0), v148)
					}
				}
			}
			v172 = base.AtomicFence(m)
		} else {
		}
		v176 = v143
	} else {
		v176 = v27
	}
	m.G0 = v8 + int32(112)
	return v176
}
func F_wc_Sha256Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v140 int32
	_ = v140
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	if v8 == v4 {
		v27 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 108, 4))) = v4
		v16 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v16
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
		v20, v20__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, v8, int32(16), v20, v20__h)
		v23, v23__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		base.Simd_p_v128_store(m, v8, v16, v23, v23__h)
		v27 = v16
	}
	if v27 == int32(0) {
		v30 = F_wc_Sha256Update(m, v8, l0, l1)
		mBase = m.M
		if v30 == int32(0) {
			v34 = int32(-173)
			if v8 == int32(0) {
				v155 = v34
			} else {
				if l2 == int32(0) {
					v155 = v34
				} else {
					v39 = F_Sha256Final(m, v8)
					mBase = m.M
					if v39 != 0 {
						v155 = v39
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
						v41 = int32(16)
						v44 = int32(-16711936)
						v46 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(base.Ui32((v40^base.I32_rotr(v40, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v40, v46)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(base.Ui32((v52^base.I32_rotr(v52, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v52, v46)
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(base.Ui32((v64^base.I32_rotr(v64, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v64, v46)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = int32(base.Ui32((v76^base.I32_rotr(v76, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v76, v46)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(base.Ui32((v88^base.I32_rotr(v88, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v88, v46)
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(base.Ui32((v100^base.I32_rotr(v100, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v100, v46)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(base.Ui32((v112^base.I32_rotr(v112, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v112, v46)
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(base.Ui32((v124^base.I32_rotr(v124, v41))&v44)>>(uint(v46)%32)) ^ base.I32_rotr(v124, v46)
						v140 = int32(0)
						v144, v144__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
						v147, v147__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
						base.Simd_p_fx59(m, v8, l2, v144, v144__h, v147, v147__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v140
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
						v155 = v140
					}
				}
			}
			v156 = v155
		} else {
			v156 = v30
		}
		if v8 != 0 {
			v159 = base.AtomicFence(m)
			v161 = v8 & int32(3)
			if v161 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(112))
			} else {
				v168 = int32(4) - v161
				if v168 != 0 {
					base.MemoryFill(m, v8, int32(0), v168)
				} else {
				}
				v171 = v8 + v168
				v172 = int32(0)
				base.MemoryFill(m, v171, v172, int32(108))
				if v161 == v172 {
				} else {
					if v161 == int32(0) {
					} else {
						base.MemoryFill(m, v171+int32(108), int32(0), v161)
					}
				}
			}
			v185 = base.AtomicFence(m)
		} else {
		}
		v189 = v156
	} else {
		v189 = v27
	}
	m.G0 = v8 + int32(112)
	return v189
}
func F_wc_Sha256Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v139 int32
	_ = v139
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	if v9 == int32(0) {
		v26 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4))) = l3
		v15 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = v15
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = int64(0)
		v19, v19__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, v9, int32(16), v19, v19__h)
		v22, v22__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		base.Simd_p_v128_store(m, v9, v15, v22, v22__h)
		v26 = v15
	}
	if v26 == int32(0) {
		v29 = F_wc_Sha256Update(m, v9, l0, l1)
		mBase = m.M
		if v29 == int32(0) {
			v33 = int32(-173)
			if v9 == int32(0) {
				v154 = v33
			} else {
				if l2 == int32(0) {
					v154 = v33
				} else {
					v38 = F_Sha256Final(m, v9)
					mBase = m.M
					if v38 != 0 {
						v154 = v38
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
						v40 = int32(16)
						v43 = int32(-16711936)
						v45 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(base.Ui32((v39^base.I32_rotr(v39, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v39, v45)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(base.Ui32((v51^base.I32_rotr(v51, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v51, v45)
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(base.Ui32((v63^base.I32_rotr(v63, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v63, v45)
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(base.Ui32((v75^base.I32_rotr(v75, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v75, v45)
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(base.Ui32((v87^base.I32_rotr(v87, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v87, v45)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(base.Ui32((v99^base.I32_rotr(v99, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v99, v45)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(base.Ui32((v111^base.I32_rotr(v111, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v111, v45)
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(base.Ui32((v123^base.I32_rotr(v123, v40))&v43)>>(uint(v45)%32)) ^ base.I32_rotr(v123, v45)
						v139 = int32(0)
						v143, v143__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
						v146, v146__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
						base.Simd_p_fx59(m, v9, l2, v143, v143__h, v146, v146__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = v139
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = int64(0)
						v154 = v139
					}
				}
			}
			v155 = v154
		} else {
			v155 = v29
		}
		if v9 != 0 {
			v158 = base.AtomicFence(m)
			v160 = v9 & int32(3)
			if v160 == int32(0) {
				base.MemoryFill(m, v9, int32(0), int32(112))
			} else {
				v167 = int32(4) - v160
				if v167 != 0 {
					base.MemoryFill(m, v9, int32(0), v167)
				} else {
				}
				v170 = v9 + v167
				v171 = int32(0)
				base.MemoryFill(m, v170, v171, int32(108))
				if v160 == v171 {
				} else {
					if v160 == int32(0) {
					} else {
						base.MemoryFill(m, v170+int32(108), int32(0), v160)
					}
				}
			}
			v184 = base.AtomicFence(m)
		} else {
		}
		v188 = v155
	} else {
		v188 = v26
	}
	m.G0 = v9 + int32(112)
	return v188
}
func F_wc_Sha384Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v51 int32
	_ = v51
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v55 int32
	_ = v55
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	if v8 == v4 {
		v34 = int32(-173)
	} else {
		v15, v15__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, v8, int32(48), v15, v15__h)
		v18, v18__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, v8, int32(32), v18, v18__h)
		v21, v21__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, v8, int32(16), v21, v21__h)
		v24, v24__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v25 = int32(0)
		base.Simd_p_v128_store(m, v8, v25, v24, v24__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v25
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v4
		v30, v30__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(200), v30, v30__h)
		v34 = v25
	}
	if v34 == int32(0) {
		v37 = F_wc_Sha512Update(m, v8, l0, l1)
		mBase = m.M
		if v37 == int32(0) {
			v41 = int32(-173)
			if v8 == int32(0) {
				v77 = v41
			} else {
				if l2 == int32(0) {
					v77 = v41
				} else {
					v46 = F_Sha512Final(m, v8)
					mBase = m.M
					if v46 != 0 {
						v77 = v46
					} else {
						v47 = int32(32)
						v51 = int32(16)
						v55 = int32(0)
						v59, v59__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
						v62, v62__h = 0x67332667ffc00b31, 0x8eb44a8768581511
						v65, v65__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
						v68, v68__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
						base.Simd_p_fx290(m, v8, l2, v59, v59__h, v62, v62__h, v65, v65__h, v68, v68__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v55
						v74, v74__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(200), v74, v74__h)
						v77 = v55
					}
				}
			}
			v78 = v77
		} else {
			v78 = v37
		}
		if v8 != 0 {
			v81 = base.AtomicFence(m)
			v83 = v8 & int32(3)
			if v83 == int32(0) {
				base.MemoryFill(m, v8, int32(0), int32(224))
			} else {
				v90 = int32(4) - v83
				if v90 != 0 {
					base.MemoryFill(m, v8, int32(0), v90)
				} else {
				}
				v93 = v8 + v90
				v94 = int32(0)
				base.MemoryFill(m, v93, v94, int32(220))
				if v83 == v94 {
				} else {
					if v83 == int32(0) {
					} else {
						base.MemoryFill(m, v93+int32(220), int32(0), v83)
					}
				}
			}
			v107 = base.AtomicFence(m)
		} else {
		}
		v111 = v78
	} else {
		v111 = v34
	}
	m.G0 = v8 + int32(224)
	return v111
}
func F_wc_ShaTransform(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v619 int32
	_ = v619
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v656 int32
	_ = v656
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v675 int32
	_ = v675
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v711 int32
	_ = v711
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v730 int32
	_ = v730
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v766 int32
	_ = v766
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v785 int32
	_ = v785
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v830 int32
	_ = v830
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v918 int32
	_ = v918
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1023 int32
	_ = v1023
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1048 int32
	_ = v1048
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1077 int32
	_ = v1077
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1098 int32
	_ = v1098
	var v1111 int32
	_ = v1111
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1155 int32
	_ = v1155
	var v1166 int32
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1191 int32
	_ = v1191
	var v1196 int32
	_ = v1196
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1206 int32
	_ = v1206
	var v1215 int32
	_ = v1215
	var v1226 int32
	_ = v1226
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1247 int32
	_ = v1247
	var v1256 int32
	_ = v1256
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1271 int32
	_ = v1271
	var v1280 int32
	_ = v1280
	var v1287 int32
	_ = v1287
	var v1296 int32
	_ = v1296
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1321 int32
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1333 int32
	_ = v1333
	var v1341 int32
	_ = v1341
	var v1359 int32
	_ = v1359
	var v1379 int32
	_ = v1379
	v4 = int32(-173)
	if l0 == int32(0) {
		v1379 = v4
	} else {
		if l1 == int32(0) {
			v1379 = v4
		} else {
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v94 = int32(1)
			v95 = base.I32_rotl(v87^(v88^(v89^v90)), v94)
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v103 = base.I32_rotl(v95^(v96^(v97^v98)), v94)
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v111 = base.I32_rotl(v104^(v105^(v98^v106)), v94)
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			v118 = base.I32_rotl(v88^v113^v104^v103, v94)
			v123 = base.I32_rotl(v118^(v96^v105^v111), v94)
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v134 = base.I32_rotl(v128^(v129^v89^v125), v94)
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			v140 = base.I32_rotl(v134^(v135^v97^v87), v94)
			v143 = base.I32_rotl(v125^v88^v95^v140, v94)
			v148 = base.I32_rotl(v143^(v87^v96^v103), v94)
			v153 = base.I32_rotl(v148^(v95^v104^v118), v94)
			v156 = base.I32_rotl(v103^v111^v123^v153, v94)
			v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v162 = base.I32_rotl(v157^(v113^v129)^v111, v94)
			v167 = base.I32_rotl(v162^(v105^v135^v128), v94)
			v174 = base.I32_rotl(v104^v157^v162^v123, v94)
			v177 = base.I32_rotl(v167^(v111^v128)^v174, v94)
			v183 = base.I32_rotl(v162^v118^v174^v156, v94)
			v188 = base.I32_rotl(v183^(v123^v167^v177), v94)
			v194 = base.I32_rotl(v125^v157^v134^v167, v94)
			v199 = base.I32_rotl(v194^(v87^v128^v140), v94)
			v204 = base.I32_rotl(v199^(v95^v134^v143), v94)
			v209 = base.I32_rotl(v204^(v103^v140^v148), v94)
			v214 = base.I32_rotl(v209^(v118^v143^v153), v94)
			v219 = base.I32_rotl(v214^(v123^v148^v156), v94)
			v224 = base.I32_rotl(v219^(v153^v174^v183), v94)
			v227 = base.I32_rotl(v156^v177^v188^v224, v94)
			v232 = base.I32_rotl(v162^v134^v194^v177, v94)
			v237 = base.I32_rotl(v232^(v140^v167^v199), v94)
			v244 = base.I32_rotl(v174^v194^v232^v188, v94)
			v247 = base.I32_rotl(v237^(v177^v199)^v244, v94)
			v253 = base.I32_rotl(v183^v232^v244^v227, v94)
			v258 = base.I32_rotl(v253^(v188^v237^v247), v94)
			v264 = base.I32_rotl(v143^v194^v204^v237, v94)
			v269 = base.I32_rotl(v264^(v148^v199^v209), v94)
			v274 = base.I32_rotl(v269^(v153^v204^v214), v94)
			v279 = base.I32_rotl(v274^(v156^v209^v219), v94)
			v284 = base.I32_rotl(v279^(v183^v214^v224), v94)
			v289 = base.I32_rotl(v284^(v188^v219^v227), v94)
			v294 = base.I32_rotl(v289^(v224^v244^v253), v94)
			v297 = base.I32_rotl(v227^v247^v258^v294, v94)
			v302 = base.I32_rotl(v204^v232^v264^v247, v94)
			v307 = base.I32_rotl(v302^(v209^v237^v269), v94)
			v314 = base.I32_rotl(v244^v264^v302^v258, v94)
			v317 = base.I32_rotl(v307^(v247^v269)^v314, v94)
			v323 = base.I32_rotl(v253^v302^v314^v297, v94)
			v328 = base.I32_rotl(v323^(v258^v307^v317), v94)
			v334 = base.I32_rotl(v214^v264^v274^v307, v94)
			v339 = base.I32_rotl(v334^(v219^v269^v279), v94)
			v344 = base.I32_rotl(v339^(v224^v274^v284), v94)
			v349 = base.I32_rotl(v344^(v227^v279^v289), v94)
			v354 = base.I32_rotl(v349^(v253^v284^v294), v94)
			v359 = base.I32_rotl(v354^(v258^v289^v297), v94)
			v364 = base.I32_rotl(v359^(v294^v314^v323), v94)
			v367 = base.I32_rotl(v297^v317^v328^v364, v94)
			v372 = base.I32_rotl(v274^v302^v334^v317, v94)
			v377 = base.I32_rotl(v372^(v314^v334)^v328, v94)
			v382 = base.I32_rotl(v279^v307^v339^v372, v94)
			v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			v385 = int32(5)
			v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v396 = int32(1518500249)
			v397 = v383 + base.I32_rotl(v384, v385) + v90 + (v389&(v390^v391) ^ v390) + v396
			v398 = int32(30)
			v399 = base.I32_rotl(v397, v398)
			v402 = base.I32_rotl(v389, v398)
			v413 = v390 + ((v402^v391)&v384 ^ v391) + v106 + base.I32_rotl(v397, v385) + v396
			v415 = base.I32_rotl(v384, v398)
			v429 = v89 + v391 + (v397&(v402^v415) ^ v402) + base.I32_rotl(v413, v385) + v396
			v434 = v402 + v98 + (v413&(v399^v415) ^ v415) + base.I32_rotl(v429, v385) + v396
			v436 = base.I32_rotl(v429, v398)
			v438 = base.I32_rotl(v413, v398)
			v452 = v415 + v129 + (v429&(v399^v438) ^ v399) + base.I32_rotl(v434, v385) + v396
			v457 = v97 + v399 + (v434&(v436^v438) ^ v438) + base.I32_rotl(v452, v385) + v396
			v459 = base.I32_rotl(v457, v398)
			v462 = base.I32_rotl(v434, v398)
			v473 = v438 + v113 + (v452&(v436^v462) ^ v436) + base.I32_rotl(v457, v385) + v396
			v475 = base.I32_rotl(v452, v398)
			v489 = v436 + v135 + (v457&(v475^v462) ^ v462) + base.I32_rotl(v473, v385) + v396
			v494 = v88 + v462 + (v473&(v459^v475) ^ v475) + base.I32_rotl(v489, v385) + v396
			v496 = base.I32_rotl(v489, v398)
			v498 = base.I32_rotl(v473, v398)
			v512 = v475 + v105 + (v489&(v498^v459) ^ v459) + base.I32_rotl(v494, v385) + v396
			v517 = v125 + v459 + (v494&(v496^v498) ^ v498) + base.I32_rotl(v512, v385) + v396
			v519 = base.I32_rotl(v517, v398)
			v522 = base.I32_rotl(v494, v398)
			v533 = v498 + v96 + (v512&(v522^v496) ^ v496) + base.I32_rotl(v517, v385) + v396
			v535 = base.I32_rotl(v512, v398)
			v549 = v496 + v157 + (v517&(v535^v522) ^ v522) + base.I32_rotl(v533, v385) + v396
			v554 = v87 + v522 + (v533&(v519^v535) ^ v535) + base.I32_rotl(v549, v385) + v396
			v556 = base.I32_rotl(v549, v398)
			v558 = base.I32_rotl(v533, v398)
			v572 = v535 + v104 + (v549&(v519^v558) ^ v519) + base.I32_rotl(v554, v385) + v396
			v577 = v128 + v519 + (v554&(v556^v558) ^ v558) + base.I32_rotl(v572, v385) + v396
			v579 = base.I32_rotl(v577, v398)
			v583 = base.I32_rotl(v572, v398)
			v585 = base.I32_rotl(v554, v398)
			v599 = v95 + v558 + (v572&(v585^v556) ^ v556) + base.I32_rotl(v577, v385) + v396
			v604 = v111 + v556 + (v577&(v583^v585) ^ v585) + base.I32_rotl(v599, v385) + v396
			v606 = base.I32_rotl(v604, v398)
			v608 = base.I32_rotl(v599, v398)
			v619 = v585 + v134 + (v599&(v583^v579) ^ v583) + base.I32_rotl(v604, v385) + v396
			v631 = v583 + v103 + (v604&(v579^v608) ^ v579) + base.I32_rotl(v619, v385) + v396
			v635 = int32(1859775393)
			v636 = v162 + v579 + (v606 ^ v608 ^ v619) + base.I32_rotl(v631, v385) + v635
			v638 = base.I32_rotl(v636, v398)
			v642 = base.I32_rotl(v631, v398)
			v644 = base.I32_rotl(v619, v398)
			v656 = v608 + v140 + (v644 ^ v606 ^ v631) + base.I32_rotl(v636, v385) + v635
			v661 = v118 + v606 + (v642 ^ v644 ^ v636) + base.I32_rotl(v656, v385) + v635
			v663 = base.I32_rotl(v661, v398)
			v665 = base.I32_rotl(v656, v398)
			v675 = v644 + v167 + (v642 ^ v638 ^ v656) + base.I32_rotl(v661, v385) + v635
			v686 = v642 + v143 + (v638 ^ v665 ^ v661) + base.I32_rotl(v675, v385) + v635
			v691 = v123 + v638 + (v663 ^ v665 ^ v675) + base.I32_rotl(v686, v385) + v635
			v693 = base.I32_rotl(v691, v398)
			v697 = base.I32_rotl(v686, v398)
			v699 = base.I32_rotl(v675, v398)
			v711 = v665 + v194 + (v699 ^ v663 ^ v686) + base.I32_rotl(v691, v385) + v635
			v716 = v663 + v148 + (v697 ^ v699 ^ v691) + base.I32_rotl(v711, v385) + v635
			v718 = base.I32_rotl(v716, v398)
			v720 = base.I32_rotl(v711, v398)
			v730 = v699 + v174 + (v697 ^ v693 ^ v711) + base.I32_rotl(v716, v385) + v635
			v741 = v697 + v199 + (v693 ^ v720 ^ v716) + base.I32_rotl(v730, v385) + v635
			v746 = v153 + v693 + (v718 ^ v720 ^ v730) + base.I32_rotl(v741, v385) + v635
			v748 = base.I32_rotl(v746, v398)
			v752 = base.I32_rotl(v741, v398)
			v754 = base.I32_rotl(v730, v398)
			v766 = v720 + v177 + (v754 ^ v718 ^ v741) + base.I32_rotl(v746, v385) + v635
			v771 = v718 + v204 + (v752 ^ v754 ^ v746) + base.I32_rotl(v766, v385) + v635
			v773 = base.I32_rotl(v771, v398)
			v775 = base.I32_rotl(v766, v398)
			v785 = v754 + v156 + (v752 ^ v748 ^ v766) + base.I32_rotl(v771, v385) + v635
			v796 = v752 + v232 + (v748 ^ v775 ^ v771) + base.I32_rotl(v785, v385) + v635
			v801 = v209 + v748 + (v773 ^ v775 ^ v785) + base.I32_rotl(v796, v385) + v635
			v803 = base.I32_rotl(v801, v398)
			v806 = base.I32_rotl(v785, v398)
			v816 = v775 + v183 + (v806 ^ v773 ^ v796) + base.I32_rotl(v801, v385) + v635
			v818 = base.I32_rotl(v796, v398)
			v830 = v773 + v237 + (v806 ^ v818 ^ v801) + base.I32_rotl(v816, v385) + v635
			v835 = v214 + v806 + (v816 ^ (v803 ^ v818)) + base.I32_rotl(v830, v385) + v635
			v837 = base.I32_rotl(v830, v398)
			v840 = base.I32_rotl(v816, v398)
			v853 = v818 + v188 + (v840 ^ v803 ^ v830) + base.I32_rotl(v835, v385) + v635
			v857 = int32(1894007588)
			v858 = v264 + v803 + ((v835|v837)&v840 | v835&v837) + base.I32_rotl(v853, v385) - v857
			v860 = base.I32_rotl(v858, v398)
			v863 = base.I32_rotl(v835, v398)
			v875 = v840 + v219 + ((v863|v853)&v837 | v863&v853) + base.I32_rotl(v858, v385) - v857
			v878 = base.I32_rotl(v853, v398)
			v893 = v837 + v244 + ((v878|v858)&v863 | v878&v858) + base.I32_rotl(v875, v385) - v857
			v898 = v269 + v863 + ((v875|v860)&v878 | v875&v860) + base.I32_rotl(v893, v385) - v857
			v900 = base.I32_rotl(v893, v398)
			v903 = base.I32_rotl(v875, v398)
			v918 = v878 + v224 + ((v893|v903)&v860 | v893&v903) + base.I32_rotl(v898, v385) - v857
			v923 = v247 + v860 + ((v898|v900)&v903 | v898&v900) + base.I32_rotl(v918, v385) - v857
			v925 = base.I32_rotl(v923, v398)
			v928 = base.I32_rotl(v898, v398)
			v940 = v903 + v274 + ((v918|v928)&v900 | v918&v928) + base.I32_rotl(v923, v385) - v857
			v943 = base.I32_rotl(v918, v398)
			v958 = v900 + v227 + ((v943|v923)&v928 | v943&v923) + base.I32_rotl(v940, v385) - v857
			v963 = v302 + v928 + ((v940|v925)&v943 | v940&v925) + base.I32_rotl(v958, v385) - v857
			v965 = base.I32_rotl(v958, v398)
			v968 = base.I32_rotl(v940, v398)
			v983 = v943 + v279 + ((v958|v968)&v925 | v958&v968) + base.I32_rotl(v963, v385) - v857
			v988 = v253 + v925 + ((v963|v965)&v968 | v963&v965) + base.I32_rotl(v983, v385) - v857
			v990 = base.I32_rotl(v988, v398)
			v993 = base.I32_rotl(v963, v398)
			v1005 = v968 + v307 + ((v983|v993)&v965 | v983&v993) + base.I32_rotl(v988, v385) - v857
			v1008 = base.I32_rotl(v983, v398)
			v1023 = v965 + v284 + ((v1008|v988)&v993 | v1008&v988) + base.I32_rotl(v1005, v385) - v857
			v1028 = v258 + v993 + ((v1005|v990)&v1008 | v1005&v990) + base.I32_rotl(v1023, v385) - v857
			v1030 = base.I32_rotl(v1023, v398)
			v1033 = base.I32_rotl(v1005, v398)
			v1048 = v1008 + v334 + ((v1023|v1033)&v990 | v1023&v1033) + base.I32_rotl(v1028, v385) - v857
			v1053 = v289 + v990 + ((v1028|v1030)&v1033 | v1028&v1030) + base.I32_rotl(v1048, v385) - v857
			v1055 = base.I32_rotl(v1053, v398)
			v1059 = base.I32_rotl(v1028, v398)
			v1061 = base.I32_rotl(v1048, v398)
			v1077 = v1033 + v314 + ((v1048|v1059)&v1030 | v1048&v1059) + base.I32_rotl(v1053, v385) - v857
			v1082 = v1030 + v339 + (v1059&(v1053|v1061) | v1053&v1061) + base.I32_rotl(v1077, v385) - v857
			v1084 = base.I32_rotl(v1082, v398)
			v1086 = base.I32_rotl(v1077, v398)
			v1098 = v1059 + v294 + ((v1077|v1055)&v1061 | v1077&v1055) + base.I32_rotl(v1082, v385) - v857
			v1111 = v1061 + v317 + ((v1082|v1086)&v1055 | v1082&v1086) + base.I32_rotl(v1098, v385) - v857
			v1115 = int32(899497514)
			v1116 = v344 + v1055 + (v1084 ^ v1086 ^ v1098) + base.I32_rotl(v1111, v385) - v1115
			v1118 = base.I32_rotl(v1116, v398)
			v1122 = base.I32_rotl(v1111, v398)
			v1124 = base.I32_rotl(v1098, v398)
			v1136 = v1086 + v297 + (v1124 ^ v1084 ^ v1111) + base.I32_rotl(v1116, v385) - v1115
			v1141 = v1084 + v372 + (v1122 ^ v1124 ^ v1116) + base.I32_rotl(v1136, v385) - v1115
			v1143 = base.I32_rotl(v1141, v398)
			v1145 = base.I32_rotl(v1136, v398)
			v1155 = v1124 + v349 + (v1118 ^ v1122 ^ v1136) + base.I32_rotl(v1141, v385) - v1115
			v1166 = v1122 + v323 + (v1145 ^ v1118 ^ v1141) + base.I32_rotl(v1155, v385) - v1115
			v1171 = v382 + v1118 + (v1143 ^ v1145 ^ v1155) + base.I32_rotl(v1166, v385) - v1115
			v1173 = base.I32_rotl(v1171, v398)
			v1177 = base.I32_rotl(v1166, v398)
			v1179 = base.I32_rotl(v1155, v398)
			v1191 = v1145 + v354 + (v1179 ^ v1143 ^ v1166) + base.I32_rotl(v1171, v385) - v1115
			v1196 = v1143 + v328 + (v1177 ^ v1179 ^ v1171) + base.I32_rotl(v1191, v385) - v1115
			v1198 = base.I32_rotl(v1196, v398)
			v1200 = base.I32_rotl(v1191, v398)
			v1206 = base.I32_rotl(v284^v334^v344^v382, v94)
			v1215 = v1206 + v1179 + (v1173 ^ v1177 ^ v1191) + base.I32_rotl(v1196, v385) - v1115
			v1226 = v1177 + v359 + (v1200 ^ v1173 ^ v1196) + base.I32_rotl(v1215, v385) - v1115
			v1231 = v377 + v1173 + (v1198 ^ v1200 ^ v1215) + base.I32_rotl(v1226, v385) - v1115
			v1233 = base.I32_rotl(v1231, v398)
			v1237 = base.I32_rotl(v1226, v398)
			v1239 = base.I32_rotl(v1215, v398)
			v1247 = base.I32_rotl(v289^v339^v349^v1206, v94)
			v1256 = v1247 + v1200 + (v1239 ^ v1198 ^ v1226) + base.I32_rotl(v1231, v385) - v1115
			v1261 = v1198 + v364 + (v1237 ^ v1239 ^ v1231) + base.I32_rotl(v1256, v385) - v1115
			v1263 = base.I32_rotl(v1261, v398)
			v1265 = base.I32_rotl(v1256, v398)
			v1271 = base.I32_rotl(v317^v339^v382^v377, v94)
			v1280 = v1271 + v1239 + (v1233 ^ v1237 ^ v1256) + base.I32_rotl(v1261, v385) - v1115
			v1287 = base.I32_rotl(v294^v344^v354^v1247, v94)
			v1296 = v1287 + v1237 + (v1265 ^ v1233 ^ v1261) + base.I32_rotl(v1280, v385) - v1115
			v1301 = v367 + v1233 + (v1263 ^ v1265 ^ v1280) + base.I32_rotl(v1296, v385) - v1115
			v1303 = base.I32_rotl(v1301, v398)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v1303 + v383
			v1310 = base.I32_rotl(v344^v372^v1206^v1271, v94)
			v1313 = base.I32_rotl(v1280, v398)
			v1321 = v1310 + v1265 + (v1313 ^ v1263 ^ v1296) + base.I32_rotl(v1301, v385) - v1115
			v1323 = base.I32_rotl(v1321, v398)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v390 + v1323
			v1333 = base.I32_rotl(v1296, v398)
			v1341 = base.I32_rotl(v297^v349^v359^v1287, v94) + v1263 + (v1333 ^ v1313 ^ v1301) + base.I32_rotl(v1321, v385) - v1115
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v391 + base.I32_rotl(v1341, v398)
			v1359 = base.I32_rotl(v372^v323^v377^v367, v94) + v1313 + (v1333 ^ v1303 ^ v1321) + base.I32_rotl(v1341, v385) - v1115
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v389 + v1359
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v384 + base.I32_rotl(v349^v382^v1247^v1310, v94) + v1333 + (v1303 ^ v1323 ^ v1341) + base.I32_rotl(v1359, v385) - v1115
			v1379 = int32(0)
		}
	}
	return v1379
}
func F_wc_SignCRL_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = int32(-173)
	if l0 == int32(0) {
		v71 = v15
		m.G0 = v13 + int32(32)
		return v71
	} else {
		if l1 <= int32(0) {
			v71 = v15
			m.G0 = v13 + int32(32)
			return v71
		} else {
			if l3 == int32(0) {
				v71 = v15
				m.G0 = v13 + int32(32)
				return v71
			} else {
				if l7 == int32(0) {
					v71 = v15
					m.G0 = v13 + int32(32)
					return v71
				} else {
					if l5|l6 == int32(0) {
						v71 = v15
						m.G0 = v13 + int32(32)
						return v71
					} else {
						if l6 != 0 {
							v28 = l5
						} else {
							v28 = int32(0)
						}
						if v28 != 0 {
							v71 = v15
							m.G0 = v13 + int32(32)
							return v71
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = int64(0)
							v31, v31__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v13, int32(8), v31, v31__h)
							if base.Ui32(l4) < base.Ui32(l1) {
								v71 = int32(-132)
								m.G0 = v13 + int32(32)
								return v71
							} else {
								if l1 != 0 {
									base.MemoryCopy(m, l3, l0, l1)
								} else {
								}
								v38 = F_wolfSSL_Malloc(m, int32(1024))
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v38
									if v38 == int32(0) {
										v71 = int32(-125)
										m.G0 = v13 + int32(32)
										return v71
									} else {
										v46 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v46)
										v51 = F_MakeSignature(m, v13+int32(4), l3, l1, v38, l5, l6, v46, l7, l2)
										mBase = m.M
										v52 = m.ExcPending
										if v52 != 0 {
											return int32(0)
										} else {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
											if v51 < int32(0) {
												if v53 != 0 {
													v66 = v51
													F_wolfSSL_Free(m, v53)
													mBase = m.M
													v68 = m.ExcPending
													if v68 != 0 {
														return int32(0)
													} else {
														v71 = v66
														m.G0 = v13 + int32(32)
														return v71
													}
												} else {
													v71 = v51
													m.G0 = v13 + int32(32)
													return v71
												}
											} else {
												v56 = int32(0)
												v57 = F_AddSignature(m, v56, l1, v53, v51, l2)
												mBase = m.M
												if v57 < v56 {
													if v53 != 0 {
														v66 = v57
														F_wolfSSL_Free(m, v53)
														mBase = m.M
														v68 = m.ExcPending
														if v68 != 0 {
															return int32(0)
														} else {
															v71 = v66
															m.G0 = v13 + int32(32)
															return v71
														}
													} else {
														v71 = v57
														m.G0 = v13 + int32(32)
														return v71
													}
												} else {
													if base.Ui32(l4) < base.Ui32(v57) {
														v61 = int32(-132)
														if v53 != 0 {
															v66 = v61
															F_wolfSSL_Free(m, v53)
															mBase = m.M
															v68 = m.ExcPending
															if v68 != 0 {
																return int32(0)
															} else {
																v71 = v66
																m.G0 = v13 + int32(32)
																return v71
															}
														} else {
															v71 = v61
															m.G0 = v13 + int32(32)
															return v71
														}
													} else {
														v62 = F_AddSignature(m, l3, l1, v53, v51, l2)
														mBase = m.M
														if v53 == int32(0) {
															v71 = v62
															m.G0 = v13 + int32(32)
															return v71
														} else {
															v66 = v62
															F_wolfSSL_Free(m, v53)
															mBase = m.M
															v68 = m.ExcPending
															if v68 != 0 {
																return int32(0)
															} else {
																v71 = v66
																m.G0 = v13 + int32(32)
																return v71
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
	}
}
func F_wc_ed25519ph_verify_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	v10 = F_wc_ed25519_verify_msg_ex(m, l0, l1, l2, l3, l4, l5, int32(1), l6, l7)
	return v10
}
func F_wc_export_int(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v200 int64
	_ = v200
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v473, v473__h uint64
	_, _ = v473, v473__h
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v492, v492__h uint64
	_, _ = v492, v492__h
	var v494 int32
	_ = v494
	var v499, v499__h uint64
	_, _ = v499, v499__h
	var v501, v501__h uint64
	_, _ = v501, v501__h
	var v502, v502__h uint64
	_, _ = v502, v502__h
	var v503, v503__h uint64
	_, _ = v503, v503__h
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v542, v542__h uint64
	_, _ = v542, v542__h
	var v543, v543__h uint64
	_, _ = v543, v543__h
	var v575, v575__h uint64
	_, _ = v575, v575__h
	var v607, v607__h uint64
	_, _ = v607, v607__h
	var v639, v639__h uint64
	_, _ = v639, v639__h
	var v653, v653__h uint64
	_, _ = v653, v653__h
	var v656, v656__h uint64
	_, _ = v656, v656__h
	var v659, v659__h uint64
	_, _ = v659, v659__h
	var v662, v662__h uint64
	_, _ = v662, v662__h
	var v665, v665__h uint64
	_, _ = v665, v665__h
	var v668, v668__h uint64
	_, _ = v668, v668__h
	var v671, v671__h uint64
	_, _ = v671, v671__h
	var v674, v674__h uint64
	_, _ = v674, v674__h
	var v677, v677__h uint64
	_, _ = v677, v677__h
	var v680, v680__h uint64
	_, _ = v680, v680__h
	var v683, v683__h uint64
	_, _ = v683, v683__h
	var v686, v686__h uint64
	_, _ = v686, v686__h
	var v689, v689__h uint64
	_, _ = v689, v689__h
	var v692, v692__h uint64
	_, _ = v692, v692__h
	var v695, v695__h uint64
	_, _ = v695, v695__h
	var v698, v698__h uint64
	_, _ = v698, v698__h
	var v701, v701__h uint64
	_, _ = v701, v701__h
	var v703 int32
	_ = v703
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v769 int32
	_ = v769
	var v788 int32
	_ = v788
	var v794 int32
	_ = v794
	var v805 int32
	_ = v805
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v828 int32
	_ = v828
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v877 int32
	_ = v877
	var v886 int32
	_ = v886
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v904 int32
	_ = v904
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v915 int32
	_ = v915
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v959 int32
	_ = v959
	var v965 int32
	_ = v965
	var v971 int32
	_ = v971
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v993 int32
	_ = v993
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1015 int32
	_ = v1015
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1069 int32
	_ = v1069
	var v1075 int32
	_ = v1075
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1107 int32
	_ = v1107
	var v1124 int32
	_ = v1124
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1151 int32
	_ = v1151
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1167 int32
	_ = v1167
	var v1172 int32
	_ = v1172
	var v1178 int32
	_ = v1178
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1204 int32
	_ = v1204
	var v1210 int32
	_ = v1210
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1242 int32
	_ = v1242
	var v1247 int32
	_ = v1247
	var v1258 int32
	_ = v1258
	var v1269 int32
	_ = v1269
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(-173)
	if l0 == int32(0) {
		v1294 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v1294
L2:
	;
	if l1 == int32(0) {
		v1294 = v12
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v1294 = v12
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l4 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v21
	v25 = v10 + int32(12)
	v34 = m.G0
	v35 = int32(-98)
	if l0 == v21 {
		v309 = v35
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l3
	if base.Ui32(v959) < base.Ui32(l3) {
		v1294 = int32(-132)
		goto L1
	} else {
		goto L112
	}
L8:
	;
	if v328 != 0 {
		v1294 = v328
		goto L1
	} else {
		goto L66
	}
L9:
	;
	v328 = v309
	goto L8
L10:
	;
	if v25 == int32(0) {
		v309 = v35
		goto L9
	} else {
		goto L11
	}
L11:
	;
	switch int32(6) {
	case 0:
		goto L12
	default:
		v309 = v35
		goto L9
	case 6:
		goto L13
	}
L12:
	;
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	switch v130 {
	case 0:
		goto L32
	case 1:
		v136 = int32(3)
		goto L30
	default:
		goto L31
	}
L13:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v42 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(3)
	v328 = int32(0)
	goto L8
L15:
	;
	goto L16
L16:
	;
	v58 = v42 << (uint(int32(5)) % 32)
	v60 = v42<<(uint(int32(2))%32) + l0 + int32(4)
	v61 = v42 + int32(1)
	goto L19
L17:
	;
	v113 = v102 + int32(3)
	v114 = int32(2)
	v118 = int32(1)
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v113>>(uint(v114)%32) + int32(base.Ui32(v113)>>(uint(v114)%32))&v118 + base.B2i32(v121 == v118) + v118
	v328 = int32(0)
	goto L8
L18:
	;
	if base.Ui32(v68) <= base.Ui32(int32(65535)) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v68 != 0 {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v102 = int32(0)
	goto L17
L21:
	;
	v74 = v61 - int32(1)
	if int32(2) <= v74 {
		v58 = v58 - int32(32)
		v60 = v60 - int32(4)
		v61 = v74
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v102 = v58 - base.I32_clz(v68)
	goto L17
L24:
	;
	goto L25
L25:
	;
	if v68 < int32(0) {
		v102 = v58
		goto L17
	} else {
		goto L26
	}
L26:
	;
	v85 = v58
	v89 = v68
	goto L27
L27:
	;
	v95 = int32(1)
	v96 = v85 - v95
	v98 = v89 << (uint(v95) % 32)
	if int32(0) <= v98 {
		v85 = v96
		v89 = v98
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v102 = v96
	goto L17
L29:
	;
	goto L28
L30:
	;
	v143 = v34 - (v136<<(uint(int32(2))%32)+int32(15))&int32(1048560)
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v144) <= base.Ui32(int32(513)) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v136 = v130 + int32(2)
	goto L30
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(2)
	v328 = int32(0)
	goto L8
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))) = uint16(v144)
	if v144 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v144) < base.Ui32(int32(514)) {
		goto L63
	} else {
		goto L64
	}
L36:
	;
	v286 = int32(1)
	if v282 == v286 {
		goto L60
	} else {
		goto L61
	}
L37:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v281 = v21
	v282 = v152
	goto L36
L38:
	;
	goto L39
L39:
	;
	v156 = v144 << (uint(int32(2)) % 32) & int32(65532)
	if v156 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v157 = int32(8)
	base.MemoryCopy(m, v143+v157, l0+v157, v156)
	goto L42
L41:
	;
	goto L42
L42:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))) = uint16(v144)
	v164 = v143 + int32(4)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v165)
	v170 = v144
	v174 = v21
	goto L43
L43:
	;
	v179 = v170 & int32(65535)
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))))
	if base.Ui32(v179) <= base.Ui32(v180) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v281 = v271
	v282 = v165
	goto L36
L45:
	;
	v189 = v179 + int32(1)
	v191 = v164 + v179<<(uint(int32(2))%32)
	v192 = int32(0)
	goto L48
L46:
	;
	v262 = v170
	goto L47
L47:
	;
	v271 = v174 + int32(1)
	if v262&int32(65535) != 0 {
		v170 = v262
		v174 = v271
		goto L43
	} else {
		goto L59
	}
L48:
	;
	v200 = int64(32)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v209 = base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v192)<<(uint(v200)%64)|base.I64_extend_i32_u(v202))*int64(429496729)) >> (uint(v200) % 64)))
	v212 = v209*int32(-10) + v202
	v213 = int32(10)
	v214 = base.I32_div_u_s(v212, v213)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v214 + v209
	v222 = int32(1)
	v223 = v189 - v222
	if base.Ui32(v222) < base.Ui32(v223) {
		v189 = v223
		v191 = v191 - int32(4)
		v192 = v212 - v214*v213
		goto L48
	} else {
		goto L50
	}
L49:
	;
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))))
	if v226 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L49
L51:
	;
	v281 = v174 + int32(1)
	v282 = v165
	goto L36
L52:
	;
	goto L53
L53:
	;
	v235 = v164 + v226<<(uint(int32(2))%32)
	v237 = v226
	goto L55
L54:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))) = uint16(v256)
	v262 = v256
	goto L47
L55:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	if v245 != 0 {
		v256 = v237
		goto L54
	} else {
		goto L57
	}
L56:
	;
	v256 = int32(0)
	goto L54
L57:
	;
	if base.B2i32(v237 < int32(2)) == int32(0) {
		v235 = v235 - int32(4)
		v237 = v237 - int32(1)
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	goto L44
L60:
	;
	v289 = int32(2)
	goto L62
L61:
	;
	v289 = v286
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v289 + v281
	goto L35
L63:
	;
	v305 = int32(0)
	goto L65
L64:
	;
	v305 = int32(-98)
	goto L65
L65:
	;
	v309 = v305
	goto L9
L66:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v330
	if base.Ui32(v329) < base.Ui32(v330) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v1294 = int32(-132)
	goto L1
L68:
	;
	goto L69
L69:
	;
	v353 = int32(-98)
	if l0 == int32(0) {
		v940 = v353
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v1294 = v940
	goto L1
L71:
	;
	goto L70
L72:
	;
	if l1 == int32(0) {
		v940 = v353
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v358 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v935 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 1))) = uint8(v935)
	v940 = v935
	goto L71
L75:
	;
	v361 = int32(12336)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v361)
	v915 = l1 + int32(2)
	goto L74
L76:
	;
	goto L77
L77:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v365 != int32(1) {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	if v794 <= int32(0) {
		v915 = v788
		goto L74
	} else {
		goto L108
	}
L79:
	;
	v462 = int32(3)
	v464 = v441 + int32(4)
	if base.Ui32(v462) <= base.Ui32(v464) {
		goto L95
	} else {
		goto L96
	}
L80:
	;
	v398 = int32(24)
	v405 = v392
	v410 = v393
	goto L85
L81:
	;
	v369 = l0 + int32(8)
	v371 = v358 - int32(1)
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+v371<<(uint(int32(2))%32))), 0, 4)))
	v390 = l1
	v392 = v371
	v393 = v375
	v394 = v369
	goto L80
L82:
	;
	goto L83
L83:
	;
	v376 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v376)
	v379 = l0 + int32(8)
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v381 = int32(1)
	v382 = v380 - v381
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v382<<(uint(int32(2))%32))), 0, 4)))
	v388 = l1 + v381
	if v380 != 0 {
		v390 = v388
		v392 = v382
		v393 = v386
		v394 = v379
		goto L80
	} else {
		goto L84
	}
L84:
	;
	v441 = int32(24)
	v442 = v388
	v448 = v382
	v453 = v386
	v459 = v379
	goto L79
L85:
	;
	if int32(base.Ui32(v410)>>(uint(v398)%32))&int32(255) != 0 {
		v441 = v398
		v442 = v390
		v448 = v405
		v453 = v410
		v459 = v394
		goto L79
	} else {
		goto L87
	}
L86:
	;
	if v431 < int32(4) {
		v788 = v390
		v794 = v429
		v805 = v394
		goto L78
	} else {
		goto L92
	}
L87:
	;
	if v398 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v429 = v405
	v430 = v410
	v431 = v398
	goto L90
L89:
	;
	v423 = v405 - int32(1)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8)+v423<<(uint(int32(2))%32))), 0, 4)))
	v429 = v423
	v430 = v427
	v431 = int32(24)
	goto L90
L90:
	;
	v432 = int32(8)
	v433 = v431 - v432
	if base.B2i32(v432 <= v431)&base.B2i32(int32(0) <= v429) != 0 {
		v398 = v433
		v405 = v429
		v410 = v430
		goto L85
	} else {
		goto L91
	}
L91:
	;
	goto L86
L92:
	;
	v441 = v433
	v442 = v390
	v448 = v429
	v453 = v430
	v459 = v394
	goto L79
L93:
	;
	v788 = v769
	v794 = v448
	v805 = v459
	goto L78
L94:
	;
	v734 = v713
	v735 = v714
	goto L105
L95:
	;
	v467 = v462
	goto L97
L96:
	;
	v467 = v464
	goto L97
L97:
	;
	v470 = v441 - v467 + int32(7)
	if base.Ui32(v470) < base.Ui32(int32(60)) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v713 = v464
	v714 = v442
	goto L94
L99:
	;
	goto L100
L100:
	;
	v473, v473__h = base.Simd_p_i32x4_splat(v464)
	v482 = int32(2)
	v485 = int32(base.Ui32(v470)>>(uint(v482)%32)) + int32(1)
	v487 = v485 & int32(2147483632)
	v488 = v442 + v487
	v492, v492__h = base.Simd_p_i32x4_splat(v453)
	v494 = v442
	v499, v499__h = base.Simd_p_i32x4_add(v473, v473__h, 0xfffffffc00000000, 0xfffffff4fffffff8)
	v501, v501__h = base.Simd_p_i32x4_add(v473, v473__h, 0xffffffccffffffd0, 0xffffffc4ffffffc8)
	v502, v502__h = base.Simd_p_i32x4_add(v473, v473__h, 0xffffffdcffffffe0, 0xffffffd4ffffffd8)
	v503, v503__h = base.Simd_p_i32x4_add(v473, v473__h, 0xffffffecfffffff0, 0xffffffe4ffffffe8)
	v512 = v487
	goto L101
L101:
	;
	v514 = int32(15991024)
	v515 = int32(0)
	v516 = base.Simd_p_i32x4_extract_lane(v492, v492__h, v515)
	v521 = int32(1)
	v522 = base.Simd_p_i32x4_extract_lane(v492, v492__h, v521)
	v528 = int32(2)
	v529 = base.Simd_p_i32x4_extract_lane(v492, v492__h, v528)
	v535 = int32(3)
	v536 = base.Simd_p_i32x4_extract_lane(v492, v492__h, v535)
	v542, v542__h = 0xf0000000f, 0xf0000000f
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v516) >> (uint(base.Simd_p_i32x4_extract_lane(v501, v501__h, v515)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v521, int32(base.Ui32(v522)>>(uint(base.Simd_p_i32x4_extract_lane(v501, v501__h, v521))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v528, int32(base.Ui32(v529)>>(uint(base.Simd_p_i32x4_extract_lane(v501, v501__h, v528))%32)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v535, int32(base.Ui32(v536)>>(uint(base.Simd_p_i32x4_extract_lane(v501, v501__h, v535))%32)))
	v543, v543__h = base.Simd_p_v128_and(__sv1, __sv1__h, v542, v542__h)
	__sv8, __sv8__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v516) >> (uint(base.Simd_p_i32x4_extract_lane(v502, v502__h, v515)) % 32)))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v521, int32(base.Ui32(v522)>>(uint(base.Simd_p_i32x4_extract_lane(v502, v502__h, v521))%32)))
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v528, int32(base.Ui32(v529)>>(uint(base.Simd_p_i32x4_extract_lane(v502, v502__h, v528))%32)))
	__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v535, int32(base.Ui32(v536)>>(uint(base.Simd_p_i32x4_extract_lane(v502, v502__h, v535))%32)))
	v575, v575__h = base.Simd_p_v128_and(__sv5, __sv5__h, v542, v542__h)
	__sv12, __sv12__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v516) >> (uint(base.Simd_p_i32x4_extract_lane(v503, v503__h, v515)) % 32)))
	__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v521, int32(base.Ui32(v522)>>(uint(base.Simd_p_i32x4_extract_lane(v503, v503__h, v521))%32)))
	__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v528, int32(base.Ui32(v529)>>(uint(base.Simd_p_i32x4_extract_lane(v503, v503__h, v528))%32)))
	__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v535, int32(base.Ui32(v536)>>(uint(base.Simd_p_i32x4_extract_lane(v503, v503__h, v535))%32)))
	v607, v607__h = base.Simd_p_v128_and(__sv9, __sv9__h, v542, v542__h)
	__sv16, __sv16__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v516) >> (uint(base.Simd_p_i32x4_extract_lane(v499, v499__h, v515)) % 32)))
	__sv15, __sv15__h = base.Simd_p_i32x4_replace_lane(__sv16, __sv16__h, v521, int32(base.Ui32(v522)>>(uint(base.Simd_p_i32x4_extract_lane(v499, v499__h, v521))%32)))
	__sv14, __sv14__h = base.Simd_p_i32x4_replace_lane(__sv15, __sv15__h, v528, int32(base.Ui32(v529)>>(uint(base.Simd_p_i32x4_extract_lane(v499, v499__h, v528))%32)))
	__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v535, int32(base.Ui32(v536)>>(uint(base.Simd_p_i32x4_extract_lane(v499, v499__h, v535))%32)))
	v639, v639__h = base.Simd_p_v128_and(__sv13, __sv13__h, v542, v542__h)
	v653, v653__h = base.Simd_p_v128_load8_splat(m, v514+base.Simd_p_i32x4_extract_lane(v639, v639__h, v515), v515)
	v656, v656__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v639, v639__h, v521), v515, v521, v653, v653__h)
	v659, v659__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v639, v639__h, v528), v515, v528, v656, v656__h)
	v662, v662__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v639, v639__h, v535), v515, v535, v659, v659__h)
	v665, v665__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v607, v607__h, v515), v515, int32(4), v662, v662__h)
	v668, v668__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v607, v607__h, v521), v515, int32(5), v665, v665__h)
	v671, v671__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v607, v607__h, v528), v515, int32(6), v668, v668__h)
	v674, v674__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v607, v607__h, v535), v515, int32(7), v671, v671__h)
	v677, v677__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v575, v575__h, v515), v515, int32(8), v674, v674__h)
	v680, v680__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v575, v575__h, v521), v515, int32(9), v677, v677__h)
	v683, v683__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v575, v575__h, v528), v515, int32(10), v680, v680__h)
	v686, v686__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v575, v575__h, v535), v515, int32(11), v683, v683__h)
	v689, v689__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v543, v543__h, v515), v515, int32(12), v686, v686__h)
	v692, v692__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v543, v543__h, v521), v515, int32(13), v689, v689__h)
	v695, v695__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v543, v543__h, v528), v515, int32(14), v692, v692__h)
	v698, v698__h = base.Simd_p_v128_load8_lane(m, v514+base.Simd_p_i32x4_extract_lane(v543, v543__h, v535), v515, int32(15), v695, v695__h)
	base.Simd_p_v128_store(m, v494, v515, v698, v698__h)
	v701, v701__h = 0xffffffc0ffffffc0, 0xffffffc0ffffffc0
	v703 = int32(16)
	v709 = v512 - v703
	if v709 != 0 {
		v494 = v494 + v703
		v499, v499__h = base.Simd_p_i32x4_add(v499, v499__h, v701, v701__h)
		v501, v501__h = base.Simd_p_i32x4_add(v501, v501__h, v701, v701__h)
		v502, v502__h = base.Simd_p_i32x4_add(v502, v502__h, v701, v701__h)
		v503, v503__h = base.Simd_p_i32x4_add(v503, v503__h, v701, v701__h)
		v512 = v709
		goto L101
	} else {
		goto L103
	}
L102:
	;
	if v487 == v485 {
		v769 = v488
		goto L93
	} else {
		goto L104
	}
L103:
	;
	goto L102
L104:
	;
	v713 = v464 - v487<<(uint(v482)%32)
	v714 = v488
	goto L94
L105:
	;
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v453)>>(uint(v734)%32))&int32(15)+int32(15991024))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 1))) = uint8(v758)
	v761 = v735 + int32(1)
	if base.Ui32(int32(3)) < base.Ui32(v734) {
		v734 = v734 - int32(4)
		v735 = v761
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v769 = v761
	goto L93
L107:
	;
	goto L106
L108:
	;
	v818 = v788
	v820 = v794<<(uint(int32(2))%32) + v805 - int32(4)
	v828 = v794 + int32(1)
	goto L109
L109:
	;
	v840 = int32(15991024)
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 4)))
	v842 = int32(15)
	v845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v841&v842)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+int32(7))), 0, 1))) = uint8(v845)
	v850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(base.Ui32(v841)>>(uint(int32(28))%32)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 1))) = uint8(v850)
	v854 = int32(4)
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(base.Ui32(v841)>>(uint(v854)%32))&v842)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+int32(6))), 0, 1))) = uint8(v859)
	v863 = int32(8)
	v868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(base.Ui32(v841)>>(uint(v863)%32))&v842)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+int32(5))), 0, 1))) = uint8(v868)
	v877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(base.Ui32(v841)>>(uint(int32(12))%32))&v842)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v854)), 0, 1))) = uint8(v877)
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(base.Ui32(v841)>>(uint(int32(16))%32))&v842)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+int32(3))), 0, 1))) = uint8(v886)
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(base.Ui32(v841)>>(uint(int32(20))%32))&v842)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+int32(2))), 0, 1))) = uint8(v895)
	v897 = int32(1)
	v904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(base.Ui32(v841)>>(uint(int32(24))%32))&v842)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v897)), 0, 1))) = uint8(v904)
	v909 = v818 + v863
	v911 = v828 - v897
	if base.Ui32(v897) < base.Ui32(v911) {
		v818 = v909
		v820 = v820 - v854
		v828 = v911
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v915 = v909
	goto L74
L111:
	;
	goto L110
L112:
	;
	if l3 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	base.MemoryFill(m, l1, int32(0), l3)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v965 = int32(0)
	if l0 == v965 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v1027 = l1 + (l3 - v1025)
	v1028 = int32(0)
	v1040 = int32(-98)
	if l0 == v1028 {
		v1269 = v1040
		goto L137
	} else {
		goto L138
	}
L117:
	;
	v1025 = int32(0)
	goto L116
L118:
	;
	goto L119
L119:
	;
	v971 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v971 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v1025 = (v1015 + int32(7)) >> (uint(int32(3)) % 32)
	goto L116
L121:
	;
	v1015 = v965
	goto L120
L122:
	;
	goto L123
L123:
	;
	v983 = v971<<(uint(int32(2))%32) + l0 + int32(4)
	v985 = v971 << (uint(int32(5)) % 32)
	v986 = v971 + int32(1)
	goto L125
L124:
	;
	if base.Ui32(v987) <= base.Ui32(int32(65535)) {
		goto L129
	} else {
		goto L130
	}
L125:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 4)))
	if v987 != 0 {
		goto L124
	} else {
		goto L127
	}
L126:
	;
	v1015 = int32(0)
	goto L120
L127:
	;
	v993 = v986 - int32(1)
	if int32(2) <= v993 {
		v983 = v983 - int32(4)
		v985 = v985 - int32(32)
		v986 = v993
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	v1015 = v985 - base.I32_clz(v987)
	goto L120
L130:
	;
	goto L131
L131:
	;
	if v987 < int32(0) {
		v1015 = v985
		goto L120
	} else {
		goto L132
	}
L132:
	;
	v1004 = v987
	v1005 = v985
	goto L133
L133:
	;
	v1007 = int32(1)
	v1008 = v1005 - v1007
	v1010 = v1004 << (uint(v1007) % 32)
	if int32(0) <= v1010 {
		v1004 = v1010
		v1005 = v1008
		goto L133
	} else {
		goto L135
	}
L134:
	;
	v1015 = v1008
	goto L120
L135:
	;
	goto L134
L136:
	;
	v1294 = v1291
	goto L1
L137:
	;
	v1291 = v1269
	goto L136
L138:
	;
	v1043 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v1043 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	if v1027 == int32(0) {
		v1269 = v1040
		goto L137
	} else {
		goto L155
	}
L140:
	;
	v1107 = v1028
	goto L139
L141:
	;
	goto L142
L142:
	;
	v1057 = v1043 << (uint(int32(5)) % 32)
	v1058 = v1043 + int32(1)
	v1059 = v1043<<(uint(int32(2))%32) + l0 + int32(4)
	goto L144
L143:
	;
	if base.Ui32(v1069) <= base.Ui32(int32(65535)) {
		goto L148
	} else {
		goto L149
	}
L144:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4)))
	if v1069 != 0 {
		goto L143
	} else {
		goto L146
	}
L145:
	;
	v1107 = int32(0)
	goto L139
L146:
	;
	v1075 = v1058 - int32(1)
	if int32(2) <= v1075 {
		v1057 = v1057 - int32(32)
		v1058 = v1075
		v1059 = v1059 - int32(4)
		goto L144
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	v1107 = v1057 - base.I32_clz(v1069)
	goto L139
L149:
	;
	goto L150
L150:
	;
	if v1069 < int32(0) {
		v1107 = v1057
		goto L139
	} else {
		goto L151
	}
L151:
	;
	v1087 = v1057
	v1090 = v1069
	goto L152
L152:
	;
	v1099 = int32(1)
	v1100 = v1087 - v1099
	v1102 = v1090 << (uint(v1099) % 32)
	if int32(0) <= v1102 {
		v1087 = v1100
		v1090 = v1102
		goto L152
	} else {
		goto L154
	}
L153:
	;
	v1107 = v1100
	goto L139
L154:
	;
	goto L153
L155:
	;
	v1124 = (v1107 + int32(7)) >> (uint(int32(3)) % 32)
	if v1124 < int32(0) {
		v1269 = v1040
		goto L137
	} else {
		goto L156
	}
L156:
	;
	if v1124 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	v1258 = int32(0)
	if v1247 == v1258 {
		v1269 = v1258
		goto L137
	} else {
		goto L183
	}
L158:
	;
	if v1124 != 0 {
		v1247 = v1124
		goto L157
	} else {
		goto L182
	}
L159:
	;
	if v1043 == int32(0) {
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027+v1124-int32(1))), 0, 1))) = uint8(v1135)
	v1138 = int32(base.Ui32(v1135) >> (uint(int32(8)) % 32))
	v1139 = int32(2)
	v1142 = int32(base.Ui32(v1124+v1139) >> (uint(v1139) % 32))
	if v1142 != 0 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v1234 = int32(-98)
	if v1224 != 0 {
		goto L176
	} else {
		goto L177
	}
L162:
	;
	v1151 = int32(0)
	v1155 = v1151
	v1157 = v1138
	v1158 = v1135
	v1159 = v1151
	v1161 = int32(-1)
	v1162 = v1027 - int32(5)
	goto L165
L163:
	;
	v1210 = v1138
	goto L164
L164:
	;
	v1224 = v1210
	v1226 = v1142
	goto L161
L165:
	;
	v1167 = v1124 + v1162
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167+int32(3))), 0, 1))) = uint8(v1157)
	v1172 = int32(base.Ui32(v1158) >> (uint(int32(16)) % 32))
	if v1155 == v1124-int32(2) {
		v1224 = v1172
		v1226 = v1159
		goto L161
	} else {
		goto L167
	}
L166:
	;
	v1210 = v1204
	goto L164
L167:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167+int32(2))), 0, 1))) = uint8(v1172)
	v1178 = int32(base.Ui32(v1158) >> (uint(int32(24)) % 32))
	if base.Ui32(v1124+v1161) < base.Ui32(int32(3)) {
		v1224 = v1178
		v1226 = v1159
		goto L161
	} else {
		goto L168
	}
L168:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167+int32(1))), 0, 1))) = uint8(v1178)
	if v1155 == v1124-int32(4) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v1224 = int32(0)
	v1226 = v1159
	goto L161
L170:
	;
	goto L171
L171:
	;
	v1188 = v1159 + int32(1)
	v1189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v1189) <= base.Ui32(v1188) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v1247 = v1124 - v1155 - int32(4)
	goto L157
L173:
	;
	goto L174
L174:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155+(l0+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 1))) = uint8(v1195)
	v1197 = int32(4)
	v1204 = int32(base.Ui32(v1195) >> (uint(int32(8)) % 32))
	if v1188 != v1142 {
		v1155 = v1155 + v1197
		v1157 = v1204
		v1158 = v1195
		v1159 = v1188
		v1161 = v1161 - v1197
		v1162 = v1162 - v1197
		goto L165
	} else {
		goto L175
	}
L175:
	;
	goto L166
L176:
	;
	v1237 = v1234
	goto L178
L177:
	;
	v1237 = int32(0)
	goto L178
L178:
	;
	v1238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v1226) < base.Ui32(v1238-int32(1)) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v1242 = v1234
	goto L181
L180:
	;
	v1242 = v1237
	goto L181
L181:
	;
	v1291 = v1242
	goto L136
L182:
	;
	v1291 = int32(0)
	goto L136
L183:
	;
	base.MemoryFill(m, v1027, int32(0), v1247)
	v1269 = v1258
	goto L137
}
func F_wc_strlcpy(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v12 = l2 - int32(1)
	if v12 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v15 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v15)
	return v15
L5:
	;
	goto L6
L6:
	;
	v22 = int32(0)
	goto L8
L7:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v39)
	return v22
L8:
	;
	v26 = l0 + v22
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v22)), 0, 1))))
	if v28 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L9:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v33)), 0, 1))) = uint8(v36)
	return v12
L10:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v28)
	v33 = v22 + int32(1)
	if v12 != v33 {
		v22 = v33
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
}
