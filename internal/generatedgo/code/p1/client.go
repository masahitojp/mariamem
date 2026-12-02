package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SendClientHello(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v2 {
		v416 = int32(-173)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v416
L2:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v15 != int32(3) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v25 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v18) < base.Ui32(int32(4)) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v21 = F_SendTls13ClientHello(m, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v416 = v21
	goto L1
L8:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v41&int32(128) != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v28 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v31 == int32(0) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v34 == int32(16) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v37 & int32(-32769)
	goto L8
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 100, 1))))
	v46 = v45
	goto L15
L14:
	;
	v46 = v2
	goto L15
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v47 != 0 {
		v51 = v47
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if v25 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 116, 4)))
	if v49 != 0 {
		v51 = v49
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v416 = int32(-371)
	goto L1
L19:
	;
	v71 = F_TLSX_PopulateExtensions(m, l0, int32(0))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L6
	} else {
		goto L25
	}
L20:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v69 = v46 + v65 + int32(39)
	goto L19
L21:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v54 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v57 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v60 == int32(16) {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v69 = v46 + int32(41)
	goto L19
L25:
	;
	if v71 != 0 {
		v416 = v71
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v73 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v73
	v75 = int32(1)
	v77 = v10 + int32(8)
	v80 = m.G0
	v82 = v80 - int32(32)
	m.G0 = v82
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 30, 2))) = uint16(v73)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 24, 1))) = uint8(v73)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 8))) = int64(0)
	if l0 == v73 {
		v221 = v73
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v221 != 0 {
		v416 = v221
		goto L1
	} else {
		goto L81
	}
L28:
	;
	m.G0 = v82 + int32(32)
	goto L27
L29:
	;
	v92 = F_IsTLS(m, l0)
	mBase = m.M
	if v92 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v95 != int32(254) {
		v221 = v73
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L36
L33:
	;
	goto L32
L34:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v167 != 0 {
		goto L62
	} else {
		goto L63
	}
L35:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 21, 1))) = uint8(v116)
	goto L34
L36:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v100 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v103 = v100
	goto L41
L40:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 116, 4)))
	v103 = v102
	goto L41
L41:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 2, 2))))
	if v104 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v107 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 17, 1))) = uint8(v107)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v110 = F_IsAtLeastTLSv1_2(m, l0)
	mBase = m.M
	if v110 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v113 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 21, 1))) = uint8(v113)
	v116 = int32(136)
	goto L47
L46:
	;
	v116 = int32(128)
	goto L47
L47:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 14, 2))) = uint16(v117)
	v121 = F_IsAtLeastTLSv1_3(m, v82+int32(14))
	mBase = m.M
	if v121 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v124 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 22, 1))) = uint8(v124)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(494))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 2))) = uint16(v128)
	v132 = F_IsAtLeastTLSv1_3(m, v82+int32(12))
	mBase = m.M
	if v132 == int32(0) {
		goto L35
	} else {
		goto L51
	}
L51:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
	if v135 != 0 {
		goto L34
	} else {
		goto L52
	}
L52:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 68, 4)))
	if v137 == int32(0) {
		goto L35
	} else {
		goto L53
	}
L53:
	;
	goto L34
L62:
	;
	v172 = F_TLSX_GetSize(m, v167, v82+int32(16), v75, v82+int32(30))
	mBase = m.M
	if v172 != 0 {
		v221 = v172
		goto L28
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v174 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L64
L66:
	;
	goto L72
L67:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 344, 4)))
	if v177 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v184 = F_TLSX_GetSize(m, v177, v82+int32(16), v75, v82+int32(30))
	mBase = m.M
	if v184 != 0 {
		v221 = v184
		goto L28
	} else {
		goto L69
	}
L69:
	;
	goto L66
L70:
	;
	v208 = int32(0)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v207&int32(65535) != 0 {
		goto L78
	} else {
		goto L79
	}
L71:
	;
	v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 30, 2))))
	v207 = v206
	goto L70
L72:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v188&int32(64) == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 10, 2))) = uint16(v193)
	v197 = F_IsAtLeastTLSv1_3(m, v82+int32(10))
	mBase = m.M
	if v197 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v198&int32(64) == int32(0) {
		goto L71
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 30, 2))))
	v207 = v203 + int32(4)
	goto L70
L77:
	;
	goto L76
L78:
	;
	v215 = v207 + int32(2)
	goto L80
L79:
	;
	v215 = v208
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v209 + v215&int32(65535)
	v221 = v208
	goto L28
L81:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v226 = v225 + v69
	v228 = v226 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v228
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v231 == int32(0) {
		v416 = int32(-173)
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v234 == int32(0) {
		v243 = v228
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v244 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v244)
	v246 = F_CheckAvailableSize(m, l0, v243)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L6
	} else {
		goto L86
	}
L84:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v237 == int32(0) {
		v243 = v228
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v241 = v226 + int32(111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v241
	v243 = v241
	goto L83
L86:
	;
	if v246 != 0 {
		v416 = v246
		goto L1
	} else {
		goto L87
	}
L87:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v252 = v248 + (v249 + v250)
	v253 = int32(1)
	if v252 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 9, 1))) = uint8(v295)
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 10, 1))) = uint8(v297)
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 2))) = uint16(v299)
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	if v301 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L89:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 8, 1))) = uint8(v226)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 5, 1))) = uint8(v253)
	v290 = int32(base.Ui32(v226) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 7, 1))) = uint8(v290)
	v293 = int32(base.Ui32(v226) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 6, 1))) = uint8(v293)
	goto L88
L90:
	;
	v258 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))) = uint8(v258)
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1, 1))) = uint8(v260)
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v262) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v266 = int32(3)
	goto L93
L92:
	;
	v266 = v262
	goto L93
L93:
	;
	if v260 != int32(3) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v269 = v262
	goto L96
L95:
	;
	v269 = v266
	goto L96
L96:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 2, 1))) = uint8(v269)
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v271&int32(64) != 0 {
		goto L89
	} else {
		goto L97
	}
L97:
	;
	v275 = v226 + int32(4)
	v276 = int32(8)
	v282 = v275<<(uint(v276)%32) | int32(base.Ui32(v275&int32(65280))>>(uint(v276)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 3, 2))) = uint16(v282)
	goto L89
L98:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v306 = v252 + int32(11)
	v308 = F_wc_RNG_GenerateBlock(m, v304, v306, int32(32))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L6
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 43, 1))) = uint8(v46)
	if v46 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	if v308 != 0 {
		v416 = v308
		goto L1
	} else {
		goto L102
	}
L102:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	base.Simd_p_fx216(m, v306, v310)
	goto L100
L103:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 100, 1))))
	if v323 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v336 = int32(44)
	goto L105
L105:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v337 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	base.MemoryCopy(m, v252+int32(44), v322+int32(68), v323)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 100, 1))))
	v336 = v330 + int32(44)
	goto L105
L109:
	;
	v378 = v252 + v377
	v379 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))) = uint8(v379)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v387 = v381 << (uint(int32(4)) % 32) >> (uint(int32(31)) % 32) & int32(221)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 1, 1))) = uint8(v387)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
	v392 = v377 + int32(2)
	v397 = F_TLSX_WriteRequest(m, l0, v252+v392, v379, v10+int32(8))
	mBase = m.M
	if v397 != 0 {
		v416 = v397
		goto L1
	} else {
		goto L118
	}
L110:
	;
	v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v360 = int32(8)
	v364 = v359<<(uint(v360)%32) | int32(base.Ui32(v359)>>(uint(v360)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+v252)), 0, 2))) = uint16(v364)
	v367 = v336 + int32(2)
	v368 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	if v368 != 0 {
		goto L115
	} else {
		goto L116
	}
L111:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	if v340 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v343 == int32(0) {
		goto L110
	} else {
		goto L113
	}
L113:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v346 == int32(16) {
		goto L110
	} else {
		goto L114
	}
L114:
	;
	v349 = v336 + v252
	v350 = int32(512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))) = uint16(v350)
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 2, 1))) = uint8(v352)
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 3, 1))) = uint8(v354)
	v377 = v336 + int32(4)
	goto L109
L115:
	;
	base.MemoryCopy(m, v367+v252, v51+int32(4), v368)
	goto L117
L116:
	;
	goto L117
L117:
	;
	v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v377 = v367 + v373
	goto L109
L118:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v403 = F_BuildMsgOrHashOutput(m, l0, v252, v10+int32(12), v400+v392, int32(1))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L6
	} else {
		goto L119
	}
L119:
	;
	if v403 != 0 {
		v416 = v403
		goto L1
	} else {
		goto L120
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
	v407 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v407)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v409 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	m.T0[v409].(func(*base.Module, int32, int32, int32))(m, l0, int32(4097), int32(1))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L6
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v414 = F_SendBuffered(m, l0)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L6
	} else {
		goto L125
	}
L124:
	;
	goto L123
L125:
	;
	v416 = v414
	goto L1
}
