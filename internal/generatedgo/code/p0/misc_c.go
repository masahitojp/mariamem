package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CheckCertSignature_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v36 int32
	_ = v36
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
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
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int64
	_ = v309
	var v310 int64
	_ = v310
	var v311 int32
	_ = v311
	var v323 int32
	_ = v323
	var v326 int64
	_ = v326
	var v329 int64
	_ = v329
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v443 int64
	_ = v443
	var v444 int64
	_ = v444
	var v447 int64
	_ = v447
	var v448 int64
	_ = v448
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v489 int32
	_ = v489
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v525, v525__h uint64
	_, _ = v525, v525__h
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	v8 = int32(0)
	v20, v20__h = 0x0, 0x0
	v22 = m.G0
	v24 = v22 - int32(1072)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v8
	base.MemoryFill(m, v24+int32(48), v8, int32(896))
	if l0 == v8 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v24 + int32(1072)
	return v548
L2:
	;
	v548 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v36 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 848, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 624, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 568, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 4))) = v36
	v51 = F_GetASN_Items(m, int32(15942704), v24+int32(48), int32(32), v36, l0, v24+int32(12), l1)
	mBase = m.M
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 852, 4)))
	if v54 != v55 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v57 = int32(-152)
	goto L7
L6:
	;
	v57 = int32(0)
	goto L7
L7:
	;
	if v51 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v58 = v51
	goto L10
L9:
	;
	v58 = v57
	goto L10
L10:
	;
	if v51 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v154 = v141 | l4
	if v154 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L12:
	;
	v59 = int32(0)
	v141 = v58
	v142 = v59
	v143 = v8
	v144 = v8
	v145 = v8
	v146 = v8
	v147 = v8
	v149 = v8
	v150 = v8
	v153 = v59
	goto L11
L13:
	;
	goto L14
L14:
	;
	v61 = int32(0)
	if v54 != v55 {
		v141 = v58
		v142 = v61
		v143 = v8
		v144 = v8
		v145 = v8
		v146 = v8
		v147 = v8
		v149 = v8
		v150 = v8
		v153 = v61
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 297, 1))))
	if v64 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v77 = int32(-140)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 913, 1))))
	if v78 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v67 = int32(0)
	v75 = v67
	v76 = v67
	goto L16
L18:
	;
	goto L19
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 280, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 276, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 272, 4)))
	v72 = l0 + v71
	v75 = v72
	v76 = v69 + (v70 - v72)
	goto L16
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 896, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 892, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 888, 4)))
	v82 = l0 + v81
	v86 = v82
	v87 = v79 + (v80 - v82)
	goto L22
L21:
	;
	v86 = v8
	v87 = int32(0)
	goto L22
L22:
	;
	if v87 != v76 {
		v548 = v77
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 300, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 304, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 308, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 928, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 924, 4)))
	if v54 != int32(2025223208) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v100 = v76
	goto L26
L25:
	;
	v100 = int32(0)
	goto L26
L26:
	;
	if v100 != 0 {
		v548 = v77
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v101 = l0 + v89
	v103 = v93 + (v91 - v101)
	v104 = l0 + v90
	v106 = v92 - v104 + v94
	if v76 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v109 = int32(0)
	v141 = v109
	v142 = v109
	v143 = v106
	v144 = v86
	v145 = v101
	v146 = v103
	v147 = v104
	v149 = v96
	v150 = v95
	v153 = v54
	goto L11
L29:
	;
	goto L30
L30:
	;
	v112 = int32(0)
	if v76 == v112 {
		v137 = v112
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v137 != 0 {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	goto L31
L33:
	;
	v118 = v75
	v119 = v86
	v120 = v76
	goto L34
L34:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v124 == v125 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v137 = v124 - v125
	goto L32
L36:
	;
	v127 = int32(1)
	v132 = v120 - v127
	if v132 != 0 {
		v118 = v118 + v127
		v119 = v119 + v127
		v120 = v132
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	v137 = v112
	goto L32
L40:
	;
	v140 = int32(-140)
	goto L42
L41:
	;
	v140 = v112
	goto L42
L42:
	;
	v141 = v140
	v142 = v76
	v143 = v106
	v144 = v86
	v145 = v101
	v146 = v103
	v147 = v104
	v149 = v96
	v150 = v95
	v153 = v54
	goto L11
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 784, 4)))
	if v157 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v505 = v141
	v508 = l4
	v509 = l5
	v510 = l6
	goto L45
L45:
	;
	if v505 != 0 {
		v548 = v505
		goto L1
	} else {
		goto L114
	}
L46:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 4, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 16, 4)))
	v505 = v489
	v508 = v503
	v509 = v502
	v510 = v501
	goto L45
L47:
	;
	v377 = int32(-188)
	v380 = int32(0)
	v382 = m.G0
	v384 = v382 - int32(112)
	m.G0 = v384
	v388 = F_wc_InitSha_ex(m, v384, v380, int32(-2))
	mBase = m.M
	if v388 == v380 {
		goto L87
	} else {
		goto L88
	}
L48:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 788, 4)))
	v161 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 956, 4))) = v161
	if v160 == v161 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	if v154 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v166 = int32(0)
	goto L52
L51:
	;
	v166 = v160
	goto L52
L52:
	;
	goto L54
L53:
	;
	v269 = v24 + int32(16)
	v270 = int32(0)
	if l3 == v270 {
		v348 = v270
		goto L73
	} else {
		goto L74
	}
L54:
	;
	v189 = v24 + int32(960)
	v190 = int32(0)
	base.MemoryFill(m, v189, v190, int32(112))
	v193 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1040, 1))) = uint8(v193)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1004, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1024, 4))) = v24 + int32(955)
	v207 = F_GetASN_Items(m, int32(15942864), v189, int32(4), v190, v157, v24+int32(956), v166)
	mBase = m.M
	if v207 != 0 {
		goto L47
	} else {
		goto L56
	}
L55:
	;
	v247 = int32(0)
	v249 = m.G0
	v251 = v249 - int32(112)
	m.G0 = v251
	v255 = F_wc_InitSha_ex(m, v251, v247, int32(-2))
	mBase = m.M
	if v255 == v247 {
		goto L66
	} else {
		goto L67
	}
L56:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1056, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 956, 4)))
	v210 = v208 + v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 956, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1008, 4)))
	if v212 == int32(2145131946) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1052, 4)))
	v217 = v24 + int32(960)
	v218 = int32(0)
	base.MemoryFill(m, v217, v218, int32(112))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 956, 4))) = v218
	v230 = F_GetASN_Items(m, int32(15940784), v217, int32(4), int32(1), v215, v24+int32(956), v208)
	mBase = m.M
	if v230 != 0 {
		goto L47
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v210) < base.Ui32(v166) {
		goto L54
	} else {
		goto L64
	}
L61:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 996, 4)))
	if v231 == int32(0) {
		goto L47
	} else {
		goto L62
	}
L62:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1000, 4)))
	if v234 != int32(20) {
		goto L57
	} else {
		goto L63
	}
L63:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = v237
	v239 = int32(0)
	base.Simd_p_fx45(m, v231, v24)
	v267 = v239
	goto L53
L64:
	;
	goto L47
L65:
	;
	v267 = v263
	goto L53
L66:
	;
	v258 = F_wc_ShaUpdate(m, v251, v231, v234)
	mBase = m.M
	if v258 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v263 = v255
	goto L68
L68:
	;
	m.G0 = v251 + int32(112)
	goto L65
L69:
	;
	v261 = F_wc_ShaFinal(m, v251, v24+int32(16))
	mBase = m.M
	v262 = v261
	goto L71
L70:
	;
	v262 = v258
	goto L71
L71:
	;
	v263 = v262
	goto L68
L72:
	;
	if v348 != 0 {
		v480 = v348
		v489 = v267
		goto L46
	} else {
		goto L85
	}
L73:
	;
	goto L72
L74:
	;
	if v269 == int32(0) {
		v348 = v270
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 3, 1))))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 2, 1))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1, 1))))
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	v287 = l3 + int32(92)
	v288 = F_wc_LockMutex(m, v287)
	mBase = m.M
	if v288 != 0 {
		v348 = v270
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v299 = base.I32_rem_u_s(v284<<(uint(int32(16))%32)|v285<<(uint(int32(24))%32)|v283<<(uint(int32(8))%32)|v282, int32(11))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v299<<(uint(int32(2))%32))), 0, 4)))
	if v303 == int32(0) {
		v337 = v270
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v345 = F_wc_UnLockMutex(m, v287)
	mBase = m.M
	v348 = v337
	goto L73
L78:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(32))), 0, 4)))
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 8)))
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 8)))
	v311 = v303
	goto L79
L79:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+int32(92))), 0, 4)))
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 76, 8)))
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 84, 8)))
	if base.I64_extend_i32_u(v308^v323)|(v309^v326)|(v310^v329) == int64(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v337 = v270
	goto L77
L81:
	;
	v337 = v311
	goto L77
L82:
	;
	goto L83
L83:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 120, 4)))
	if v334 != 0 {
		v311 = v334
		goto L79
	} else {
		goto L84
	}
L84:
	;
	goto L80
L85:
	;
	goto L47
L86:
	;
	if v396 != 0 {
		v548 = v377
		goto L1
	} else {
		goto L93
	}
L87:
	;
	v391 = F_wc_ShaUpdate(m, v384, v145, v146)
	mBase = m.M
	if v391 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v396 = v388
	goto L89
L89:
	;
	m.G0 = v384 + int32(112)
	goto L86
L90:
	;
	v394 = F_wc_ShaFinal(m, v384, v24+int32(16))
	mBase = m.M
	v395 = v394
	goto L92
L91:
	;
	v395 = v391
	goto L92
L92:
	;
	v396 = v395
	goto L89
L93:
	;
	v400 = int32(0)
	v402 = v24 + int32(16)
	if l3 == v400 {
		v474 = v400
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v474 == int32(0) {
		v548 = v377
		goto L1
	} else {
		goto L113
	}
L95:
	;
	goto L94
L96:
	;
	v411 = l3 + int32(92)
	v412 = F_wc_LockMutex(m, v411)
	mBase = m.M
	if v412 != 0 {
		v474 = v400
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v419 = v400
	goto L98
L98:
	;
	v422 = int32(0)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v419<<(uint(int32(2))%32))), 0, 4)))
	if v426 == v422 {
		v458 = v422
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v470 = F_wc_UnLockMutex(m, v411)
	mBase = m.M
	v474 = v458
	goto L95
L100:
	;
	if v458 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L101:
	;
	v431 = v426
	goto L102
L102:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(32))), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+int32(52))), 0, 4)))
	v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8)))
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 36, 8)))
	v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 8)))
	v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 44, 8)))
	if base.I64_extend_i32_u(v437^v440)|(v443^v444)|(v447^v448) == int64(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v458 = v453
	goto L100
L104:
	;
	v453 = v431
	goto L106
L105:
	;
	v453 = int32(0)
	goto L106
L106:
	;
	if v453 != 0 {
		v458 = v453
		goto L100
	} else {
		goto L107
	}
L107:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 120, 4)))
	if v454 != 0 {
		v431 = v454
		goto L102
	} else {
		goto L108
	}
L108:
	;
	goto L103
L109:
	;
	if base.Ui32(v419) < base.Ui32(int32(10)) {
		v419 = v419 + int32(1)
		goto L98
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	goto L99
L112:
	;
	goto L111
L113:
	;
	v480 = v474
	v489 = v400
	goto L46
L114:
	;
	v525, v525__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(980), v525, v525__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1012, 4))) = int32(0)
	base.Simd_p_v128_store(m, v24, int32(996), v20, v20__h)
	base.Simd_p_v128_store(m, v24, int32(964), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 960, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 984, 4))) = int32(-2)
	v539 = F_ConfirmSignature(m, v24+int32(960), v147, v143, v508, v509, v510, v149, v150, v153, v144, v142, v24)
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	return int32(0)
L116:
	;
	F_FreeSignatureCtx(m, v24+int32(960))
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v548 = v539
	goto L1
}
func F_CheckIPAddr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	v3 = int32(0)
	v8 = F_strlen(m, l1)
	mBase = m.M
	if l0 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v59
L5:
	;
	v16 = v13
	v17 = v3
	goto L8
L6:
	;
	goto L7
L7:
	;
	v47 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v52 = F_MatchDomainName(m, v49, v50, l1, v8, v47)
	mBase = m.M
	if v52 != 0 {
		goto L22
	} else {
		goto L23
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v21 != int32(7) {
		v38 = v17
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v38 != int32(1) {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v40 != 0 {
		v16 = v40
		v17 = v38
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v27 = F_MatchDomainName(m, v24, v25, l1, v8, int32(0))
	mBase = m.M
	if v27 != 0 {
		v59 = v3
		goto L4
	} else {
		goto L12
	}
L12:
	;
	if v24 == int32(0) {
		v38 = v17
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v25 == int32(0) {
		v38 = v17
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v33 == int32(42) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v36 = int32(-1)
	goto L17
L16:
	;
	v36 = v17
	goto L17
L17:
	;
	v38 = v36
	goto L10
L18:
	;
	goto L9
L19:
	;
	v45 = int32(-322)
	goto L21
L20:
	;
	v45 = int32(0)
	goto L21
L21:
	;
	return v45
L22:
	;
	v53 = v47
	goto L24
L23:
	;
	v53 = int32(-322)
	goto L24
L24:
	;
	v59 = v53
	goto L4
}
func F_CopyString(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v3 = int32(0)
	if l0 == v3 {
		return int32(0)
	} else {
		if l1 <= int32(0) {
			v11 = F_strlen(m, l0)
			mBase = m.M
			v12 = v11
		} else {
			v12 = l1
		}
		v15 = F_wolfSSL_Malloc(m, v12+int32(1))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 != 0 {
				if v12 != 0 {
					base.MemoryCopy(m, v15, l0, v12)
				} else {
				}
				v21 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v15)), 0, 1))) = uint8(v21)
				v23 = v15
			} else {
				v23 = v3
			}
			return v23
		}
	}
}
func F_calc_daynr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	if l0|l1 == int32(0) {
		return int32(0)
	} else {
		v11 = int32(31)
		v16 = l0*int32(365) + l1*v11 + l2 - v11
		if base.Ui32(l1) <= base.Ui32(int32(2)) {
			v28 = l0 - int32(1)
			v29 = v16
		} else {
			v26 = base.I32_div_s(l1<<(uint(int32(2))%32)+int32(23), int32(-10))
			v28 = l0
			v29 = v16 + v26
		}
		v31 = base.I32_div_s(v28, int32(4))
		v34 = base.I32_div_s(v28, int32(100))
		v35 = int32(3)
		v40 = base.I32_div_s(v34*v35+v35, int32(-4))
		return v31 + v29 + v40
	}
}
func F_calloc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	v3 = int32(0)
	if l0 == v3 {
		v22 = v3
	} else {
		v10 = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		v11 = base.I32_wrap_i64(v10)
		if base.Ui32(l0|l1) < base.Ui32(int32(65536)) {
			v22 = v11
		} else {
			if base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(32))%64))) != 0 {
				v19 = int32(-1)
			} else {
				v19 = v11
			}
			v22 = v19
		}
	}
	v23 = F_dlmalloc(m, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if v23 == int32(0) {
		} else {
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(4))), 0, 1))))
			if v31&int32(3) == int32(0) {
			} else {
				if v22 == int32(0) {
				} else {
					base.MemoryFill(m, v23, int32(0), v22)
				}
			}
		}
		return v23
	}
}
func F_check_limit_named(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	return base.B2i32(base.Ui32(int32(16383)) < base.Ui32(v3))
}
func F_chk_index_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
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
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v88 int64
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int64
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int64
	_ = v167
	var v173 int64
	_ = v173
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v260 int64
	_ = v260
	var v261 int64
	_ = v261
	var v270 int64
	_ = v270
	var v278 int64
	_ = v278
	var v284 int64
	_ = v284
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v303 int64
	_ = v303
	var v314 int64
	_ = v314
	var v328 int64
	_ = v328
	var v329 int64
	_ = v329
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v349 int64
	_ = v349
	var v350 int64
	_ = v350
	var v351 int64
	_ = v351
	var v355 int64
	_ = v355
	var v359 int64
	_ = v359
	var v365 int64
	_ = v365
	var v366 int64
	_ = v366
	var v367 int64
	_ = v367
	var v371 int64
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int64
	_ = v390
	var v393 int64
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int64
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v428 int64
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v454 int64
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v465 int64
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int64
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int64
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v669 int32
	_ = v669
	var v670, v670__h uint64
	_, _ = v670, v670__h
	var v672, v672__h uint64
	_, _ = v672, v672__h
	var v678 int32
	_ = v678
	var v686 int32
	_ = v686
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v742 int64
	_ = v742
	var v749 int32
	_ = v749
	var v779 int32
	_ = v779
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v814 int64
	_ = v814
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v851 int32
	_ = v851
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v886 int32
	_ = v886
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v912 int32
	_ = v912
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v951 int32
	_ = v951
	var v952, v952__h uint64
	_, _ = v952, v952__h
	var v954, v954__h uint64
	_, _ = v954, v954__h
	var v960 int32
	_ = v960
	var v968 int32
	_ = v968
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1024 int64
	_ = v1024
	var v1031 int32
	_ = v1031
	var v1061 int32
	_ = v1061
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1195 int32
	_ = v1195
	var v1205 int32
	_ = v1205
	var v1225 int32
	_ = v1225
	var v1230 int64
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1266 int64
	_ = v1266
	var v1278 int64
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1291 int32
	_ = v1291
	var v1292 int64
	_ = v1292
	var v1299 int32
	_ = v1299
	var v1304 int64
	_ = v1304
	var v1308 int64
	_ = v1308
	var v1309 int64
	_ = v1309
	var v1316 int64
	_ = v1316
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1340 int32
	_ = v1340
	var v1345 int32
	_ = v1345
	var v1348 int64
	_ = v1348
	var v1350 int64
	_ = v1350
	var v1353 int32
	_ = v1353
	var v1354 int64
	_ = v1354
	var v1356 int32
	_ = v1356
	var v1358 int32
	_ = v1358
	var v1359 int64
	_ = v1359
	var v1363 int64
	_ = v1363
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1395 int32
	_ = v1395
	var v1397 int32
	_ = v1397
	var v1402 int32
	_ = v1402
	var v1433 int32
	_ = v1433
	var v1442 int32
	_ = v1442
	var v1464 int32
	_ = v1464
	var v1473 int32
	_ = v1473
	v8 = int32(0)
	v30 = m.G0
	v32 = v30 - int32(304)
	m.G0 = v32
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 1))))
	if v34 == int32(2) {
		v1473 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v32 + int32(304)
	return v1473
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101544, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = v32 + int32(300) - v41
	v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 2))))
	v45 = v43 + v44
	if base.Ui32(v42) <= base.Ui32(v45+int32(32768)) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	F_my_free(m, v71)
	mBase = m.M
	v1464 = m.ExcPending
	if v1464 != 0 {
		goto L10
	} else {
		goto L235
	}
L4:
	;
	v1433 = int32(1)
	if v72 != 0 {
		v1473 = v1433
		goto L1
	} else {
		goto L234
	}
L5:
	;
	F__ma_check_print_error(m, l0, int32(8580772), int32(0))
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L10
	} else {
		goto L233
	}
L6:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 42, 2))))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1380, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v78 + base.I64_extend_i32_u(v79)
	v83 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8))) = v84 + int64(1)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v83 + v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 296, 4))) = v75 + (v77 + v76)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100828, 4)))
	if base.Ui32(v94) < base.Ui32(l6) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v63 = F_my_malloc(m, v45, int32(65552))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if base.B2i32(base.Ui32(int32(4096)) < base.Ui32(v45))&base.B2i32(base.Ui32(v42) <= base.Ui32(v45+int32(65536))) != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v59 = v32 - (v45+int32(15))&int32(262128)
	m.G0 = v59
	v70 = v43
	v71 = v59
	v72 = int32(1)
	goto L6
L10:
	;
	return int32(0)
L11:
	;
	if v63 == int32(0) {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	v70 = v69
	v71 = v63
	v72 = v8
	goto L6
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100828, 4))) = l6
	goto L15
L14:
	;
	goto L15
L15:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1380, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v98-int32(4))), 0, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 45, 1))))
	if v102 != v103 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v107 = v32 + int32(272)
	v109 = F_longlong10_to_str(m, v105, v107, int32(-10))
	mBase = m.M
	goto L19
L17:
	;
	goto L18
L18:
	;
	v120 = v73 & int32(2)
	if v120 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 45, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 196, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 192, 4))) = v107
	F__ma_check_print_error(m, l0, int32(8429502), v32+int32(192))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 992, 1))))
	if v135 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 992, 1))))
	if v123 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v126 = v32 + int32(272)
	v128 = F_longlong10_to_str(m, v124, v126, int32(-10))
	mBase = m.M
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 176, 4))) = v126
	F__ma_check_print_error(m, l0, int32(8578599), v32+int32(176))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L10
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1468, 4)))
	if base.Ui32(v185) < base.Ui32(v184) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 8)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(2))), 0, 1))))
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))))
	v146 = v142<<(uint(int32(16))%32) | v145
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 3, 4)))
	if base.Ui64(base.I64_extend_i32_u(v146)<<(uint(int64(32))%64)|base.I64_extend_i32_u(v150)) <= base.Ui64(v138) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100840, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100840, 4))) = v154 + int32(1)
	if base.Ui32(int32(9)) < base.Ui32(v154) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v162 = v32 + int32(272)
	v164 = F_longlong10_to_str(m, v160, v162, int32(-10))
	mBase = m.M
	goto L30
L30:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(160))), 0, 4))) = uint32(v167)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4))) = v162
	v173 = int64(base.Ui64(v167) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 156, 4))) = uint32(v173)
	F__ma_check_print_error(m, l0, int32(8866808), v32+int32(144))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L10
	} else {
		goto L31
	}
L31:
	;
	goto L26
L32:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v189 = v32 + int32(272)
	v191 = F_longlong10_to_str(m, v187, v189, int32(-10))
	mBase = m.M
	goto L35
L33:
	;
	goto L34
L34:
	;
	v196 = v77 + v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1040, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 356, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 248, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4))) = v70 + v71
	v204 = l0 + int32(320)
	if v74&int32(1) != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v189
	F__ma_check_print_error(m, l0, int32(8589788), v32)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L10
	} else {
		goto L36
	}
L36:
	;
	goto L4
L37:
	;
	v209 = int32(131137)
	goto L39
L38:
	;
	v209 = int32(4)
	goto L39
L39:
	;
	v219 = l1 + int32(352)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
	goto L40
L40:
	;
	if v75 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v251 = F__ma_killed_ptr(m, l0)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L10
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 296, 4)))
	if base.Ui32(v396) < base.Ui32(v196) {
		goto L63
	} else {
		goto L64
	}
L45:
	;
	if v251 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 296, 4)))
	v255 = v253 - v75
	switch v75 - int32(1) {
	case 0:
		goto L49
	case 1:
		goto L50
	case 2:
		goto L51
	case 3:
		goto L52
	case 4:
		goto L53
	case 5:
		goto L54
	case 6:
		goto L55
	default:
		v390 = int64(-1)
		goto L48
	}
L47:
	;
	v394 = F_chk_index_down_2(m, l0, l1, l2, v393, v71, l4, l5, l6+int32(1))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L10
	} else {
		goto L56
	}
L48:
	;
	v393 = v390
	goto L47
L49:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v390 = base.I64_extend_i32_u(v386 * v387)
	goto L48
L50:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1, 1))))
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v393 = base.I64_extend_i32_u(v377 * (v378 | v379<<(uint(int32(8))%32)))
	goto L47
L51:
	;
	v365 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v366 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 2, 1))))
	v367 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1, 1))))
	v371 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v393 = v365 * (v366 | v367<<(uint(int64(8))%64) | v371<<(uint(int64(16))%64))
	goto L47
L52:
	;
	v349 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v350 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 3, 1))))
	v351 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 2, 1))))
	v355 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 1, 1))))
	v359 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v393 = v349 * (v350 | v351<<(uint(int64(8))%64) | v355<<(uint(int64(16))%64) | v359<<(uint(int64(24))%64))
	goto L47
L53:
	;
	v328 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v329 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(1))), 0, 4)))
	v340 = int32(8)
	v393 = v328 * (v329<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v334^base.I32_rotr(v334, int32(16)))&int32(-16711936))>>(uint(v340)%32))^base.I32_rotr(v334, v340)))
	goto L47
L54:
	;
	v292 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v293 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))))
	v303 = int64(8)
	v314 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(4))), 0, 2))))
	v393 = v292 * (v293<<(uint(int64(40))%64)&int64(280375465082880) | v293<<(uint(int64(24))%64)&int64(1095216660480) | (v293<<(uint(v303)%64)&int64(4278190080) | int64(base.Ui64(v293)>>(uint(v303)%64))&int64(16711680) | (v314<<(uint(v303)%64)&int64(65280) | int64(base.Ui64(v314<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L47
L55:
	;
	v260 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v261 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))))
	v270 = int64(16)
	v278 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 2))))
	v284 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 6, 1))))
	v393 = v260 * (v261<<(uint(int64(48))%64)&int64(71776119061217280) | (v261<<(uint(int64(32))%64)&int64(280375465082880) | v261<<(uint(v270)%64)&int64(1095216660480)) | (v261&int64(4278190080) | v278<<(uint(v270)%64)&int64(16711680) | (v284 | v278&int64(65280))))
	goto L47
L56:
	;
	if v394 != 0 {
		goto L4
	} else {
		goto L57
	}
L57:
	;
	goto L44
L58:
	;
	v1383 = v32 + int32(244)
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 12, 4)))
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 8, 4)))
	v1387 = v1385 + v1386
	if v1387 != 0 {
		goto L230
	} else {
		goto L231
	}
L59:
	;
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v1336 + base.I32_wrap_i64(v1230)
	v1340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v1340&int32(128) == int32(0) {
		goto L58
	} else {
		goto L220
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4))) = v491
	F__ma_check_print_error(m, l0, int32(8511265), v32+int32(112))
	mBase = m.M
	v1335 = m.ExcPending
	if v1335 != 0 {
		goto L10
	} else {
		goto L219
	}
L61:
	;
	v1327 = int32(0)
	if v72 == v1327 {
		v1442 = v1327
		goto L3
	} else {
		goto L218
	}
L62:
	;
	if base.Ui32(v196) < base.Ui32(v405) {
		goto L71
	} else {
		goto L72
	}
L63:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	v403 = m.T0[v402].(func(*base.Module, int32, int32, int32, int32) int32)(m, v32+int32(244), v73, v75, v32+int32(296))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L10
	} else {
		goto L66
	}
L64:
	;
	v408 = v396
	goto L65
L65:
	;
	if v408 == v196 {
		goto L61
	} else {
		goto L68
	}
L66:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 296, 4)))
	if v403 != 0 {
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v408 = v405
	goto L65
L68:
	;
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v412 = v32 + int32(272)
	v414 = F_longlong10_to_str(m, v410, v412, int32(-10))
	mBase = m.M
	goto L69
L69:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = v412
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v416
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = v419 - v415
	F__ma_check_print_error(m, l0, int32(8431540), v32+int32(16))
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L10
	} else {
		goto L70
	}
L70:
	;
	goto L4
L71:
	;
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v430 = v32 + int32(272)
	v432 = F_longlong10_to_str(m, v428, v430, int32(-10))
	mBase = m.M
	goto L74
L72:
	;
	goto L73
L73:
	;
	if v120 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4))) = v430
	F__ma_check_print_error(m, l0, int32(8515562), v32+int32(32))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L10
	} else {
		goto L75
	}
L75:
	;
	goto L4
L76:
	;
	v465 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v465 + int64(1)
	if v465 == int64(0) {
		goto L82
	} else {
		goto L83
	}
L77:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1480, 4)))
	if v439 != int32(3) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1372, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 252, 4)))
	v447 = int32(1)
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+(v443+v444)-v447)), 0, 1))))
	if v449&v447 == int32(0) {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v456 = v32 + int32(272)
	v458 = F_longlong10_to_str(m, v454, v456, int32(-10))
	mBase = m.M
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 4))) = v456
	F__ma_check_print_error(m, l0, int32(8513038), v32+int32(128))
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L10
	} else {
		goto L81
	}
L81:
	;
	goto L4
L82:
	;
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v505&int32(2) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L83:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 256, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 252, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 260, 4)))
	v485 = F_ha_key_cmp(m, v471, v472, v473, v474+v475, v477|int32(base.Ui32(v478)>>(uint(int32(1))%32))|(v209|int32(131072)), v32+int32(264))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L10
	} else {
		goto L84
	}
L84:
	;
	if v485 < int32(0) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v491 = v32 + int32(272)
	v493 = F_longlong10_to_str(m, v489, v491, int32(-10))
	mBase = m.M
	goto L86
L86:
	;
	if v485 != 0 {
		goto L60
	} else {
		goto L87
	}
L87:
	;
	if v209&int32(1) == int32(0) {
		goto L60
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4))) = v491
	F__ma_check_print_error(m, l0, int32(8511196), v32+int32(96))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L10
	} else {
		goto L89
	}
L89:
	;
	goto L4
L90:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 252, 4)))
	if v1061 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L91:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101548, 4)))
	v511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	if v511 != int64(1) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	switch v510 {
	case 0:
		goto L97
	default:
		goto L95
	case 2:
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	if v510 != int32(2) {
		goto L90
	} else {
		goto L139
	}
L95:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 264, 4)))
	v813 = l0 + int32(48) + v810<<(uint(int32(3))%32)
	v814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 8))) = v814 + int64(1)
	goto L90
L96:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	v530 = F_ha_key_cmp(m, v523, v524, v525, int32(65535), int32(65537), v32+int32(208))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L10
	} else {
		goto L99
	}
L97:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 252, 4)))
	v521 = F_ha_key_cmp(m, v514, v515, v516, v517, int32(65537), v32+int32(264))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L10
	} else {
		goto L98
	}
L98:
	;
	goto L95
L99:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 208, 4)))
	v533 = int32(24)
	v537 = v523 + v532*v533 - v533
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 212, 4)))
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 20, 1))))
	if v543 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 264, 4))) = v779
	goto L95
L101:
	;
	if v523 == v630 {
		goto L100
	} else {
		goto L128
	}
L102:
	;
	v544 = v537
	v545 = v525 + v538
	v546 = v543
	goto L105
L103:
	;
	v620 = v537
	goto L104
L104:
	;
	v630 = v620
	goto L101
L105:
	;
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+int32(21))), 0, 1))))
	if v551 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v620 = v616
	goto L104
L107:
	;
	v563 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+int32(16))), 0, 2))))
	v564 = v559 + v563
	switch v546 - int32(1) {
	case 0, 1, 18:
		goto L118
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto L115
	case 6:
		goto L116
	case 14, 15, 16, 17:
		goto L117
	default:
		v613 = v560
		goto L114
	}
L108:
	;
	v559 = v545
	v560 = v545
	goto L107
L109:
	;
	goto L110
L110:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 1))))
	if v554 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v630 = v544
	goto L101
L112:
	;
	goto L113
L113:
	;
	v558 = v545 + int32(1)
	v559 = v558
	v560 = v558
	goto L107
L114:
	;
	v616 = v544 + int32(24)
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+int32(44))), 0, 1))))
	if v619 != 0 {
		v544 = v616
		v545 = v613
		v546 = v619
		goto L105
	} else {
		goto L127
	}
L115:
	;
	v613 = v564
	goto L114
L116:
	;
	v604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+int32(14))), 0, 1))))
	if v604&int32(1) == int32(0) {
		v613 = v564
		goto L114
	} else {
		goto L126
	}
L117:
	;
	v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))))
	if v588 != int32(255) {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+int32(14))), 0, 1))))
	if v569&int32(1) == int32(0) {
		v613 = v564
		goto L114
	} else {
		goto L119
	}
L119:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))))
	if v574 != int32(255) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v584 = v574
	v585 = int32(1)
	goto L122
L121:
	;
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 2, 1))))
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 1, 1))))
	v584 = v578 | v579<<(uint(int32(8))%32)
	v585 = int32(3)
	goto L122
L122:
	;
	v613 = v559 + v585 + v584
	goto L114
L123:
	;
	v598 = v588
	v599 = int32(1)
	goto L125
L124:
	;
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 2, 1))))
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 1, 1))))
	v598 = v592 | v593<<(uint(int32(8))%32)
	v599 = int32(3)
	goto L125
L125:
	;
	v613 = v559 + v599 + v598
	goto L114
L126:
	;
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))))
	v613 = v559 + v609 + int32(1)
	goto L114
L127:
	;
	goto L106
L128:
	;
	v635 = base.I32_div_s(v630-v523, int32(24))
	if base.Ui32(int32(2)) <= base.Ui32(v635) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v639 = v635 & int32(-2)
	v648 = v204
	v649 = v639
	goto L132
L130:
	;
	v686 = int32(0)
	goto L131
L131:
	;
	v721 = v204 + v686<<(uint(int32(3))%32)
	v722 = v635 - v686
	goto L136
L132:
	;
	v669 = int32(0)
	base.Simd_p_fx101(m, v648, 0x1, 0x1)
	v678 = v649 - int32(2)
	if v678 != 0 {
		v648 = v648 + int32(16)
		v649 = v678
		goto L132
	} else {
		goto L134
	}
L133:
	;
	if v639 == v635 {
		goto L100
	} else {
		goto L135
	}
L134:
	;
	goto L133
L135:
	;
	v686 = v639
	goto L131
L136:
	;
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 8))) = v742 + int64(1)
	v749 = v722 - int32(1)
	if v749 != 0 {
		v721 = v721 + int32(8)
		v722 = v749
		goto L136
	} else {
		goto L138
	}
L137:
	;
	goto L100
L138:
	;
	goto L137
L139:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	v825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 20, 1))))
	if v825 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if v912 == v820 {
		goto L90
	} else {
		goto L167
	}
L141:
	;
	v826 = v820
	v827 = v821
	v828 = v825
	goto L144
L142:
	;
	v902 = v820
	goto L143
L143:
	;
	v912 = v902
	goto L140
L144:
	;
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+int32(21))), 0, 1))))
	if v833 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v902 = v898
	goto L143
L146:
	;
	v845 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+int32(16))), 0, 2))))
	v846 = v841 + v845
	switch v828 - int32(1) {
	case 0, 1, 18:
		goto L157
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto L154
	case 6:
		goto L155
	case 14, 15, 16, 17:
		goto L156
	default:
		v895 = v842
		goto L153
	}
L147:
	;
	v841 = v827
	v842 = v827
	goto L146
L148:
	;
	goto L149
L149:
	;
	v836 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 0, 1))))
	if v836 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v912 = v826
	goto L140
L151:
	;
	goto L152
L152:
	;
	v840 = v827 + int32(1)
	v841 = v840
	v842 = v840
	goto L146
L153:
	;
	v898 = v826 + int32(24)
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+int32(44))), 0, 1))))
	if v901 != 0 {
		v826 = v898
		v827 = v895
		v828 = v901
		goto L144
	} else {
		goto L166
	}
L154:
	;
	v895 = v846
	goto L153
L155:
	;
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+int32(14))), 0, 1))))
	if v886&int32(1) == int32(0) {
		v895 = v846
		goto L153
	} else {
		goto L165
	}
L156:
	;
	v870 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 1))))
	if v870 != int32(255) {
		goto L162
	} else {
		goto L163
	}
L157:
	;
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+int32(14))), 0, 1))))
	if v851&int32(1) == int32(0) {
		v895 = v846
		goto L153
	} else {
		goto L158
	}
L158:
	;
	v856 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 1))))
	if v856 != int32(255) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v866 = v856
	v867 = int32(1)
	goto L161
L160:
	;
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 2, 1))))
	v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 1, 1))))
	v866 = v860 | v861<<(uint(int32(8))%32)
	v867 = int32(3)
	goto L161
L161:
	;
	v895 = v841 + v867 + v866
	goto L153
L162:
	;
	v880 = v870
	v881 = int32(1)
	goto L164
L163:
	;
	v874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 2, 1))))
	v875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 1, 1))))
	v880 = v874 | v875<<(uint(int32(8))%32)
	v881 = int32(3)
	goto L164
L164:
	;
	v895 = v841 + v881 + v880
	goto L153
L165:
	;
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 1))))
	v895 = v841 + v891 + int32(1)
	goto L153
L166:
	;
	goto L145
L167:
	;
	v917 = base.I32_div_s(v912-v820, int32(24))
	if base.Ui32(int32(2)) <= base.Ui32(v917) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v921 = v917 & int32(-2)
	v930 = v204
	v931 = v921
	goto L171
L169:
	;
	v968 = int32(0)
	goto L170
L170:
	;
	v1003 = v204 + v968<<(uint(int32(3))%32)
	v1004 = v917 - v968
	goto L175
L171:
	;
	v951 = int32(0)
	base.Simd_p_fx101(m, v930, 0x1, 0x1)
	v960 = v931 - int32(2)
	if v960 != 0 {
		v930 = v930 + int32(16)
		v931 = v960
		goto L171
	} else {
		goto L173
	}
L172:
	;
	if v921 == v917 {
		goto L90
	} else {
		goto L174
	}
L173:
	;
	goto L172
L174:
	;
	v968 = v921
	goto L170
L175:
	;
	v1024 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 0, 8))) = v1024 + int64(1)
	v1031 = v1004 - int32(1)
	if v1031 != 0 {
		v1003 = v1003 + int32(8)
		v1004 = v1031
		goto L175
	} else {
		goto L177
	}
L176:
	;
	goto L90
L177:
	;
	goto L176
L178:
	;
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1225 + v1205
	v1230 = F__ma_row_pos_from_key(m, v32+int32(244))
	mBase = m.M
	v1231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 1))))
	if v1231 != int32(4) {
		goto L192
	} else {
		goto L193
	}
L179:
	;
	v1205 = int32(0)
	goto L178
L180:
	;
	goto L181
L181:
	;
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	v1067 = v1061 & int32(3)
	v1068 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v1061) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v1081 = v1065
	v1082 = v1068
	v1083 = v1061 & int32(-4)
	goto L185
L183:
	;
	v1138 = v1065
	v1139 = v1068
	goto L184
L184:
	;
	v1165 = v1067
	v1167 = v1138
	v1168 = v1139
	goto L189
L185:
	;
	v1104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081+int32(3))), 0, 1))))
	v1107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081+int32(2))), 0, 1))))
	v1108 = int32(1)
	v1110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081+v1108)), 0, 1))))
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 0, 1))))
	v1123 = v1104 + base.I32_rotl(v1107+base.I32_rotl(v1110+base.I32_rotl(v1111+base.I32_rotl(v1082, v1108), v1108), v1108), v1108)
	v1124 = int32(4)
	v1125 = v1081 + v1124
	v1127 = v1083 - v1124
	if v1127 != 0 {
		v1081 = v1125
		v1082 = v1123
		v1083 = v1127
		goto L185
	} else {
		goto L187
	}
L186:
	;
	if v1067 == int32(0) {
		v1205 = v1123
		goto L178
	} else {
		goto L188
	}
L187:
	;
	goto L186
L188:
	;
	v1138 = v1125
	v1139 = v1123
	goto L184
L189:
	;
	v1188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 1))))
	v1189 = int32(1)
	v1191 = v1188 + base.I32_rotl(v1168, v1189)
	v1195 = v1165 - v1189
	if v1195 != 0 {
		v1165 = v1195
		v1167 = v1167 + v1189
		v1168 = v1191
		goto L189
	} else {
		goto L191
	}
L190:
	;
	v1205 = v1191
	goto L178
L191:
	;
	goto L190
L192:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1480, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v1299-int32(3)) {
		goto L207
	} else {
		goto L208
	}
L193:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 244, 4)))
	v1235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 0, 1))))
	if v1235 != int32(255) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v1248 = v1247 + v1234
	v1249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248)), 0, 1))))
	v1251 = v1249 << (uint(int32(24)) % 32)
	if int32(0) <= v1251 {
		goto L192
	} else {
		goto L198
	}
L195:
	;
	v1247 = v1235 + int32(1)
	goto L194
L196:
	;
	goto L197
L197:
	;
	v1240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 2, 1))))
	v1241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 1, 1))))
	v1247 = v1240 | v1241<<(uint(int32(8))%32) + int32(3)
	goto L194
L198:
	;
	v1254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248)), 2, 1))))
	v1255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248)), 3, 1))))
	v1256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248)), 1, 1))))
	v1257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 45, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1049, 1))) = uint8(v1257)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 208, 8))) = int64(0)
	v1264 = F_chk_index_down_2(m, l0, l1, v37+int32(1004), v1230, v71, v32+int32(208), l5, int32(1))
	mBase = m.M
	v1265 = m.ExcPending
	if v1265 != 0 {
		goto L10
	} else {
		goto L199
	}
L199:
	;
	if v1264 != 0 {
		goto L4
	} else {
		goto L200
	}
L200:
	;
	v1266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 208, 8)))
	if v1266 != int64(0)-base.I64_extend_i32_s(v1254<<(uint(int32(8))%32)|v1255|v1256<<(uint(int32(16))%32)|v1251) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v1278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v1280 = v32 + int32(272)
	v1282 = F_longlong10_to_str(m, v1278, v1280, int32(-10))
	mBase = m.M
	goto L204
L202:
	;
	goto L203
L203:
	;
	v1292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v1266 + v1292 - int64(1)
	goto L58
L204:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4))) = v1280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4))) = v396 - v1283
	F__ma_check_print_error(m, l0, int32(8429793), v32+int32(48))
	mBase = m.M
	v1291 = m.ExcPending
	if v1291 != 0 {
		goto L10
	} else {
		goto L205
	}
L205:
	;
	goto L4
L206:
	;
	v1316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v1318 = v32 + int32(272)
	v1320 = F_longlong10_to_str(m, v1316, v1318, int32(-10))
	mBase = m.M
	goto L216
L207:
	;
	v1304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 8)))
	if base.Ui64(v1304) <= base.Ui64(v1230) {
		goto L206
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	if v1299 == int32(3) {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	goto L59
L211:
	;
	v1308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 8)))
	v1309 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 852, 4))))
	if base.Ui64(v1309*int64(base.Ui64(v1230)>>(uint(int64(8))%64))) < base.Ui64(v1308) {
		goto L59
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	if v1230 == int64(0) {
		goto L59
	} else {
		goto L215
	}
L214:
	;
	goto L206
L215:
	;
	goto L206
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 80, 4))) = v1318
	F__ma_check_print_error(m, l0, int32(8638873), v32+int32(80))
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L10
	} else {
		goto L217
	}
L217:
	;
	goto L4
L218:
	;
	v1473 = v1327
	goto L1
L219:
	;
	goto L4
L220:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100816, 4)))
	if v1345 == int32(0) {
		goto L58
	} else {
		goto L221
	}
L221:
	;
	v1348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v1350 = base.I64_rem_u_s(v1348, int64(100000))
	if v1350 != int64(0) {
		goto L58
	} else {
		goto L222
	}
L222:
	;
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 0, 8)))
	v1356 = v32 + int32(208)
	v1358 = F_longlong10_to_str(m, v1348, v1356, int32(-10))
	mBase = m.M
	goto L223
L223:
	;
	v1359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4))) = v1356
	if base.Ui64(v1359) < base.Ui64(v1354) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1363 = v1354
	goto L226
L225:
	;
	v1363 = v1359
	goto L226
L226:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8))) = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v1359), base.F64_convert_i64_u(v1363)), float64(100))
	F_printf(m, int32(8931094), v32-int32(-64))
	mBase = m.M
	v1373 = m.ExcPending
	if v1373 != 0 {
		goto L10
	} else {
		goto L227
	}
L227:
	;
	v1374 = F_fflush(m, v221)
	mBase = m.M
	v1375 = m.ExcPending
	if v1375 != 0 {
		goto L10
	} else {
		goto L228
	}
L228:
	;
	goto L58
L229:
	;
	goto L40
L230:
	;
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 4)))
	base.MemoryCopy(m, v1388, v1389, v1387)
	goto L232
L231:
	;
	goto L232
L232:
	;
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4))) = v1391
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 8, 4))) = v1393
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 12, 4))) = v1395
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 16, 4))) = v1397
	goto L229
L233:
	;
	v1473 = int32(-1)
	goto L1
L234:
	;
	v1442 = v1433
	goto L3
L235:
	;
	v1473 = v1442
	goto L1
}
func F_chmod(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(0)
}
func F_cmp(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v8 = v6 - v7
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v41 = v8
	goto L3
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = v7 << (uint(int32(2)) % 32)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = v9 + v11
	v18 = v11 + v13 - int32(4)
	goto L4
L3:
	;
	return v41
L4:
	;
	v23 = v17 - int32(4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v24 != v25 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v41 = int32(0)
	goto L3
L6:
	;
	if base.Ui32(v24) < base.Ui32(v25) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if base.Ui32(v9) < base.Ui32(v23) {
		v17 = v23
		v18 = v18 - int32(4)
		goto L4
	} else {
		goto L12
	}
L9:
	;
	v30 = int32(-1)
	goto L11
L10:
	;
	v30 = int32(1)
	goto L11
L11:
	;
	return v30
L12:
	;
	goto L5
}
func F_create_new_data_handle(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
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
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v418 int32
	_ = v418
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v497, v497__h uint64
	_, _ = v497, v497__h
	var v498 int32
	_ = v498
	var v501 int64
	_ = v501
	var v510 int64
	_ = v510
	var v516 int32
	_ = v516
	var v518 int64
	_ = v518
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v526, v526__h uint64
	_, _ = v526, v526__h
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int64
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	v11 = m.G0
	v13 = v11 - int32(2160)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1180, 4)))
	v21 = F_maria_open(m, v18, int32(335544320), int32(800))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4))) = v21
		v26 = int32(1)
		if v21 == int32(0) {
			v570 = v26
			m.G0 = v13 + int32(2160)
			return v570
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v31 = v29 + int32(1880)
			F_pagecache_file_set_null_hooks(m, v31)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = int32(1212)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))) = int32(1213)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1529, 1))))
			if v38 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = int32(1214)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = int32(1215)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = int32(1216)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1356, 4)))
				if v47&int32(2048) != 0 {
					v50 = int32(1217)
				} else {
					v50 = int32(1218)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))) = v50
				v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1543, 1))))
				if v52 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = int32(1219)
				} else {
				}
			}
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			F__ma_set_data_pagecache_callbacks(m, v21+int32(768), v57)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 776, 4)))
				v62 = F_my_close(m, v60, int32(16))
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					return int32(0)
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1888, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 776, 4))) = l1
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1828, 4)))
					if v70 != 0 {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1848, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2036, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2032, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1860, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1852, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1856, 4))) = v73
						v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 2048, 4))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1832, 8))) = int64(0) - v79
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1464, 4)))
						if v82 != 0 {
							base.MemoryFill(m, v70, int32(255), v82)
						} else {
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 208, 8))) = int64(0)
					} else {
					}
					v89 = F_maria_lock_database(m, v21, int32(-1))
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						return int32(0)
					} else {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4)))
						v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 2811, 1))))
						if v92&int32(4) == int32(0) {
							v495 = int32(0)
							v497, v497__h = 0x0, 0x0
							v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 336, 4))) = v495
							v501 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 192, 8))) = v501
							base.Simd_p_v128_store(m, v498, int32(24), v497, v497__h)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 64, 8))) = v501
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 328, 8))) = int64(65535)
							v510 = int64(-1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 200, 8))) = v510
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 72, 4))) = v495
							base.Simd_p_v128_store(m, v498, int32(40), v497, v497__h)
							v516 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 1534, 2))) = uint16(v516)
							v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 784, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 56, 8))) = v518
							v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
							v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 72, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 48, 8))) = v521
							v526, v526__h = base.Simd_p_fx102(m, v520, v498, v495, v497, v497__h)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 264, 8))) = v510
							v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 892, 4)))
							if v533 != 0 {
								v535 = int32(0)
								v537 = v495
								for {
									v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 260, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539+v537)), 0, 8))) = int64(-1)
									v546 = v535 + int32(1)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 892, 4)))
									if base.Ui32(v546) < base.Ui32(v547) {
										v535 = v546
										v537 = v537 + int32(8)
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							v554 = F__ma_initialize_data_file(m, v553, l1)
							mBase = m.M
							v555 = m.ExcPending
							if v555 != 0 {
								return int32(0)
							} else {
								if v554 != 0 {
									v570 = v26
								} else {
									v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
									v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 64, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v557
									v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
									v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
									v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 1304, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 1304, 4))) = v561
									v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
									v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
									v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 1308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 1308, 4))) = v565
									v570 = int32(0)
								}
								m.G0 = v13 + int32(2160)
								return v570
							}
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 1480, 4)))
							if v98 != int32(2) {
								v495 = int32(0)
								v497, v497__h = 0x0, 0x0
								v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 336, 4))) = v495
								v501 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 192, 8))) = v501
								base.Simd_p_v128_store(m, v498, int32(24), v497, v497__h)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 64, 8))) = v501
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 328, 8))) = int64(65535)
								v510 = int64(-1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 200, 8))) = v510
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 72, 4))) = v495
								base.Simd_p_v128_store(m, v498, int32(40), v497, v497__h)
								v516 = int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 1534, 2))) = uint16(v516)
								v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 784, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 56, 8))) = v518
								v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
								v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 72, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 48, 8))) = v521
								v526, v526__h = base.Simd_p_fx102(m, v520, v498, v495, v497, v497__h)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 264, 8))) = v510
								v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 892, 4)))
								if v533 != 0 {
									v535 = int32(0)
									v537 = v495
									for {
										v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 260, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539+v537)), 0, 8))) = int64(-1)
										v546 = v535 + int32(1)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 892, 4)))
										if base.Ui32(v546) < base.Ui32(v547) {
											v535 = v546
											v537 = v537 + int32(8)
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								v554 = F__ma_initialize_data_file(m, v553, l1)
								mBase = m.M
								v555 = m.ExcPending
								if v555 != 0 {
									return int32(0)
								} else {
									if v554 != 0 {
										v570 = v26
									} else {
										v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
										v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 64, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v557
										v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
										v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
										v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 1304, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 1304, 4))) = v561
										v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
										v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
										v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 1308, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 1308, 4))) = v565
										v570 = int32(0)
									}
									m.G0 = v13 + int32(2160)
									return v570
								}
							} else {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1228, 4)))
								v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v101)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1236, 4)))
									m.T0[v106].(func(*base.Module, int32))(m, v21)
									mBase = m.M
									v108 = m.ExcPending
									if v108 != 0 {
										return int32(0)
									} else {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
										v110 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1136, 4))) = v110
										v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 23, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1480, 4))) = v112
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 22, 1))) = uint8(v112)
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1356, 4)))
										v117 = v115 & int32(-5)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 5, 1))) = uint8(v117)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1356, 4))) = v117
										v120 = int32(8)
										v121 = int32(base.Ui32(v115) >> (uint(v120) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))) = uint8(v121)
										v124 = v13 + v120
										base.MemoryCopy(m, v124, v109, int32(2152))
										v131 = int32(1287)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1308, 4))) = v131
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1304, 4))) = v131
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1272, 4))) = int32(1288)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1264, 4))) = int32(1289)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1260, 4))) = int32(1290)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1256, 4))) = int32(1291)
										v143 = int32(1292)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1252, 4))) = v143
										v145 = int32(1293)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1244, 4))) = v145
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1236, 4))) = v143
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1232, 4))) = v145
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1228, 4))) = int32(1294)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1224, 4))) = int32(1295)
										v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1480, 4)))
										switch v155 {
										case 0:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1284, 4))) = int32(1311)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1280, 4))) = int32(1312)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1248, 4))) = int32(1313)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1240, 4))) = int32(1314)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1276, 4))) = int32(1315)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1308, 4))) = int32(1316)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1304, 4))) = int32(1317)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1300, 4))) = int32(1318)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1268, 4))) = int32(1319)
											v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 23, 1))))
											if v220 != 0 {
												v227 = int32(1301)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 4))) = v227
												v291 = v227
											} else {
												v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1357, 1))))
												if v221&int32(4) != 0 {
													v227 = int32(1301)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 4))) = v227
													v291 = v227
												} else {
													v224 = int32(1300)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 4))) = v224
													v291 = v224
												}
											}
										case 1:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1300, 4))) = int32(1302)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1284, 4))) = int32(1303)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1280, 4))) = int32(1304)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1248, 4))) = int32(1305)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1240, 4))) = int32(1306)
											v188 = int32(1301)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1292, 4))) = v188
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 4))) = v188
											v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 900, 4)))
											if v193 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1268, 4))) = int32(1307)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1276, 4))) = int32(1308)
												v291 = v188
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1276, 4))) = int32(1309)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1268, 4))) = int32(1310)
												v291 = v188
											}
										case 2:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1248, 4))) = int32(1296)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1240, 4))) = int32(1297)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1228, 4))) = int32(1298)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1224, 4))) = int32(1299)
											v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 23, 1))))
											if v165 == int32(0) {
												v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1357, 1))))
												if v169&int32(4) == int32(0) {
													v175 = int32(1300)
												} else {
													v175 = int32(1301)
												}
											} else {
												v175 = int32(1301)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1292, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 4))) = v175
											v291 = v175
										case 3:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1272, 4))) = int32(1326)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1264, 4))) = int32(1327)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1236, 4))) = int32(1328)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1232, 4))) = int32(1329)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1228, 4))) = int32(1330)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1224, 4))) = int32(1331)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1252, 4))) = int32(1332)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1244, 4))) = int32(1333)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1260, 4))) = int32(1334)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1256, 4))) = int32(1335)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1248, 4))) = int32(1336)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1284, 4))) = int32(1337)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1280, 4))) = int32(1338)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1240, 4))) = int32(1339)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1276, 4))) = int32(1340)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1300, 4))) = int32(1341)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1268, 4))) = int32(1342)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1308, 4))) = int32(1343)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1304, 4))) = int32(1344)
											v286 = int32(1301)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 4))) = v286
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1292, 4))) = int32(0)
											v291 = v286
										case 4:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1280, 4))) = int32(1320)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1248, 4))) = int32(1321)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1240, 4))) = int32(1322)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1276, 4))) = int32(1323)
											v238 = int32(1324)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1308, 4))) = v238
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1268, 4))) = int32(1325)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1304, 4))) = v238
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1300, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1284, 8))) = int64(0)
											v291 = v110
										default:
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 4)))
											v291 = v156
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1320, 4))) = int32(1210)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1316, 4))) = int32(1211)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1296, 4))) = v291
										if v155 == int32(2) {
										} else {
											v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1356, 4)))
											if v299&int32(32) != 0 {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1288, 8))) = int64(0)
											}
										}
										v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1312, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1304, 4))) = v304
										v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1316, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1308, 4))) = v306
										v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
										v311 = int32(1287)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1308, 4))) = v311
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1304, 4))) = v311
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1272, 4))) = int32(1288)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1264, 4))) = int32(1289)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1260, 4))) = int32(1290)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1256, 4))) = int32(1291)
										v323 = int32(1292)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1252, 4))) = v323
										v325 = int32(1293)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1244, 4))) = v325
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1236, 4))) = v323
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1232, 4))) = v325
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1228, 4))) = int32(1294)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1224, 4))) = int32(1295)
										v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1480, 4)))
										switch v335 {
										case 0:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1284, 4))) = int32(1311)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1280, 4))) = int32(1312)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1248, 4))) = int32(1313)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1240, 4))) = int32(1314)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1276, 4))) = int32(1315)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1308, 4))) = int32(1316)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1304, 4))) = int32(1317)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1300, 4))) = int32(1318)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1268, 4))) = int32(1319)
											v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 23, 1))))
											if v400 != 0 {
												v407 = int32(1301)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 4))) = v407
												v471 = v407
											} else {
												v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1357, 1))))
												if v401&int32(4) != 0 {
													v407 = int32(1301)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 4))) = v407
													v471 = v407
												} else {
													v404 = int32(1300)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 4))) = v404
													v471 = v404
												}
											}
										case 1:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1300, 4))) = int32(1302)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1284, 4))) = int32(1303)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1280, 4))) = int32(1304)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1248, 4))) = int32(1305)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1240, 4))) = int32(1306)
											v368 = int32(1301)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1292, 4))) = v368
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 4))) = v368
											v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 900, 4)))
											if v373 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1268, 4))) = int32(1307)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1276, 4))) = int32(1308)
												v471 = v368
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1276, 4))) = int32(1309)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1268, 4))) = int32(1310)
												v471 = v368
											}
										case 2:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1248, 4))) = int32(1296)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1240, 4))) = int32(1297)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1228, 4))) = int32(1298)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1224, 4))) = int32(1299)
											v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 23, 1))))
											if v345 == int32(0) {
												v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1357, 1))))
												if v349&int32(4) == int32(0) {
													v355 = int32(1300)
												} else {
													v355 = int32(1301)
												}
											} else {
												v355 = int32(1301)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1292, 4))) = v355
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 4))) = v355
											v471 = v355
										case 3:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1272, 4))) = int32(1326)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1264, 4))) = int32(1327)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1236, 4))) = int32(1328)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1232, 4))) = int32(1329)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1228, 4))) = int32(1330)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1224, 4))) = int32(1331)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1252, 4))) = int32(1332)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1244, 4))) = int32(1333)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1260, 4))) = int32(1334)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1256, 4))) = int32(1335)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1248, 4))) = int32(1336)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1284, 4))) = int32(1337)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1280, 4))) = int32(1338)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1240, 4))) = int32(1339)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1276, 4))) = int32(1340)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1300, 4))) = int32(1341)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1268, 4))) = int32(1342)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1308, 4))) = int32(1343)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1304, 4))) = int32(1344)
											v466 = int32(1301)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 4))) = v466
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1292, 4))) = int32(0)
											v471 = v466
										case 4:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1280, 4))) = int32(1320)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1248, 4))) = int32(1321)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1240, 4))) = int32(1322)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1276, 4))) = int32(1323)
											v418 = int32(1324)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1308, 4))) = v418
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1268, 4))) = int32(1325)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1304, 4))) = v418
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1300, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1284, 8))) = int64(0)
											v471 = int32(0)
										default:
											v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 4)))
											v471 = v336
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1320, 4))) = int32(1210)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1316, 4))) = int32(1211)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1296, 4))) = v471
										if v335 == int32(2) {
										} else {
											v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1356, 4)))
											if v479&int32(32) != 0 {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 1288, 8))) = int64(0)
											}
										}
										v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
										v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 1224, 4)))
										v486 = m.T0[v485].(func(*base.Module, int32, int32) int32)(m, v484, l1)
										mBase = m.M
										v487 = m.ExcPending
										if v487 != 0 {
											return int32(0)
										} else {
											if v486 != 0 {
												v570 = v26
												m.G0 = v13 + int32(2160)
												return v570
											} else {
												v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
												v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1232, 4)))
												v490 = m.T0[v489].(func(*base.Module, int32) int32)(m, v21)
												mBase = m.M
												v491 = m.ExcPending
												if v491 != 0 {
													return int32(0)
												} else {
													if v490 != 0 {
														v570 = v26
														m.G0 = v13 + int32(2160)
														return v570
													} else {
														v495 = int32(0)
														v497, v497__h = 0x0, 0x0
														v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 336, 4))) = v495
														v501 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 192, 8))) = v501
														base.Simd_p_v128_store(m, v498, int32(24), v497, v497__h)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 64, 8))) = v501
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 328, 8))) = int64(65535)
														v510 = int64(-1)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 200, 8))) = v510
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 72, 4))) = v495
														base.Simd_p_v128_store(m, v498, int32(40), v497, v497__h)
														v516 = int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 1534, 2))) = uint16(v516)
														v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 784, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 56, 8))) = v518
														v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
														v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 72, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 48, 8))) = v521
														v526, v526__h = base.Simd_p_fx102(m, v520, v498, v495, v497, v497__h)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 264, 8))) = v510
														v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 892, 4)))
														if v533 != 0 {
															v535 = int32(0)
															v537 = v495
															for {
																v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 260, 4)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539+v537)), 0, 8))) = int64(-1)
																v546 = v535 + int32(1)
																v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 892, 4)))
																if base.Ui32(v546) < base.Ui32(v547) {
																	v535 = v546
																	v537 = v537 + int32(8)
																	continue
																} else {
																	break
																}
																break
															}
														} else {
														}
														v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
														v554 = F__ma_initialize_data_file(m, v553, l1)
														mBase = m.M
														v555 = m.ExcPending
														if v555 != 0 {
															return int32(0)
														} else {
															if v554 != 0 {
																v570 = v26
															} else {
																v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
																v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 64, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v557
																v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
																v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
																v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 1304, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 1304, 4))) = v561
																v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
																v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
																v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 1308, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 1308, 4))) = v565
																v570 = int32(0)
															}
															m.G0 = v13 + int32(2160)
															return v570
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
