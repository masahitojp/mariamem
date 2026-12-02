package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL8do_mergeP6StringP16st_json_engine_tS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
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
	var v336 int32
	_ = v336
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v465 int32
	_ = v465
	v13 = m.G0
	v15 = v13 - int32(240)
	m.G0 = v15
	v17 = int32(1)
	v18 = m.G1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
	goto L2
L1:
	;
	m.G0 = v15 + int32(240)
	return v465
L2:
	;
	v23 = F__Z19check_stack_overrunP3THDlPh(m, v21, int32(16000))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v23 != 0 {
		v465 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v27 = F_json_read_value(m, l1)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v27 != 0 {
		v465 = v17
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v29 = F_json_read_value(m, l2)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v29 != 0 {
		v465 = v17
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v31 == int32(1) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v465 = int32(0)
	goto L1
L11:
	;
	v395 = F__ZN6String6appendEPKcm(m, l0, v392, v393-v392)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L3
	} else {
		goto L149
	}
L12:
	;
	v377 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v377)
	v380 = F__ZN6String6appendEPKcm(m, l0, v15, int32(1))
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L3
	} else {
		goto L138
	}
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if v34 != int32(1) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v361 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v361
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v361
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v31 != int32(2) {
		v376 = v365
		goto L12
	} else {
		goto L133
	}
L16:
	;
	v37 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v37
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v376 = v41
	goto L12
L17:
	;
	goto L18
L18:
	;
	v44 = int32(104)
	base.MemoryCopy(m, v15+int32(132), l1, v44)
	base.MemoryCopy(m, v15+int32(28), l2, v44)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v50
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 104, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v55
	goto L19
L19:
	;
	v57 = int32(123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 239, 1))) = uint8(v57)
	v59 = int32(1)
	v64 = F__ZN6String6appendEPKcm(m, l0, v15+int32(239), v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v64 != 0 {
		v465 = int32(3)
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v66 = F_json_scan_next(m, l1)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L3
	} else {
		goto L23
	}
L22:
	;
	base.MemoryCopy(m, l2, v15+int32(28), int32(104))
	v229 = F_json_scan_next(m, l2)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L3
	} else {
		goto L83
	}
L23:
	;
	if v66 != 0 {
		v220 = v59
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v68 == int32(3) {
		v220 = v59
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v72 = l0 + int32(4)
	v81 = int32(0)
	goto L26
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	goto L28
L27:
	;
	v220 = v206
	goto L22
L28:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v99 = F_json_read_keyname_chr(m, l1)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L3
	} else {
		goto L30
	}
L29:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v104 != 0 {
		v465 = int32(1)
		goto L1
	} else {
		goto L32
	}
L30:
	;
	if v99 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	if v81&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v109 = F__ZN6String6appendEPKcm(m, l0, int32(8929302), int32(2))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L3
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v116 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 239, 1))) = uint8(v116)
	v118 = int32(3)
	v122 = F__ZN6String6appendEPKcm(m, l0, v15+int32(239), int32(1))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L3
	} else {
		goto L40
	}
L36:
	;
	if v109 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v465 = int32(3)
	goto L1
L38:
	;
	goto L39
L39:
	;
	base.MemoryCopy(m, l2, v15+int32(28), int32(104))
	goto L35
L40:
	;
	if v122 != 0 {
		v465 = v118
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v124 = v98 - v85
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v126 = v124 + v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v127) <= base.Ui32(v126) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v129) <= base.Ui32(int32(4095)) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v126)), 0, 1))) = uint8(v144)
	if v98 == v85 {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v135 = v129<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v135
	v137 = v135
	goto L47
L46:
	;
	v137 = v129
	goto L47
L47:
	;
	v139 = F__ZN13Binary_string11realloc_rawEm(m, v72, v126+v137)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L3
	} else {
		goto L48
	}
L48:
	;
	if v139 != 0 {
		v465 = v118
		goto L1
	} else {
		goto L49
	}
L49:
	;
	goto L44
L50:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v153 + v124
	v158 = F__ZN6String6appendEPKcm(m, l0, int32(8807750), int32(2))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L3
	} else {
		goto L53
	}
L51:
	;
	if v124 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	base.MemoryCopy(m, v149+v150, v85, v124)
	goto L50
L53:
	;
	if v158 != 0 {
		v465 = v118
		goto L1
	} else {
		goto L54
	}
L54:
	;
	goto L57
L55:
	;
	v206 = int32(0)
	v207 = F_json_scan_next(m, l1)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L3
	} else {
		goto L79
	}
L56:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v193 != 0 {
		goto L72
	} else {
		goto L73
	}
L57:
	;
	v172 = F_json_scan_next(m, l2)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L3
	} else {
		goto L59
	}
L58:
	;
	v189 = F__ZL8do_mergeP6StringP16st_json_engine_tS2_(m, l0, l1, l2)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L3
	} else {
		goto L70
	}
L59:
	;
	if v172 != 0 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v174 == int32(3) {
		goto L56
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v85
	goto L62
L62:
	;
	v179 = F_json_key_matches(m, l2, v15)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L3
	} else {
		goto L63
	}
L63:
	;
	if v179 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v183 = int32(2)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v184 != 0 {
		v465 = v183
		goto L1
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	goto L58
L67:
	;
	v185 = F_json_skip_key(m, l2)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L3
	} else {
		goto L68
	}
L68:
	;
	if v185 == int32(0) {
		goto L57
	} else {
		goto L69
	}
L69:
	;
	v465 = v183
	goto L1
L70:
	;
	if v189 == int32(0) {
		goto L55
	} else {
		goto L71
	}
L71:
	;
	v465 = v189
	goto L1
L72:
	;
	v465 = int32(2)
	goto L1
L73:
	;
	goto L74
L74:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v197 = F_json_skip_key(m, l1)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L3
	} else {
		goto L75
	}
L75:
	;
	if v197 != 0 {
		v465 = int32(1)
		goto L1
	} else {
		goto L76
	}
L76:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v202 = F__ZL13append_simpleP6StringPKcm(m, l0, v195, v200-v195)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L3
	} else {
		goto L77
	}
L77:
	;
	if v202 != 0 {
		v465 = int32(3)
		goto L1
	} else {
		goto L78
	}
L78:
	;
	goto L55
L79:
	;
	if v207 != 0 {
		v220 = v206
		goto L22
	} else {
		goto L80
	}
L80:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v210 != int32(3) {
		v81 = int32(1)
		goto L26
	} else {
		goto L81
	}
L81:
	;
	goto L27
L82:
	;
	v351 = int32(125)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 239, 1))) = uint8(v351)
	v357 = F__ZN6String6appendEPKcm(m, l0, v15+int32(239), int32(1))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L3
	} else {
		goto L131
	}
L83:
	;
	if v229 != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v238 = v220
	goto L85
L85:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v243 == int32(3) {
		goto L82
	} else {
		goto L87
	}
L86:
	;
	goto L82
L87:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L88
L88:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v260 = F_json_read_keyname_chr(m, l2)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L3
	} else {
		goto L90
	}
L89:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v264 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	if v260 == int32(0) {
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	v465 = int32(1)
	goto L1
L93:
	;
	goto L94
L94:
	;
	base.MemoryCopy(m, l1, v15+int32(132), int32(104))
	goto L97
L95:
	;
	v335 = F_json_scan_next(m, l2)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L3
	} else {
		goto L129
	}
L96:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v308 != 0 {
		goto L116
	} else {
		goto L117
	}
L97:
	;
	v282 = F_json_scan_next(m, l1)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L3
	} else {
		goto L99
	}
L98:
	;
	v299 = F_json_skip_key(m, l2)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L3
	} else {
		goto L110
	}
L99:
	;
	if v282 != 0 {
		goto L96
	} else {
		goto L100
	}
L100:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v284 == int32(3) {
		goto L96
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v246
	goto L102
L102:
	;
	v289 = F_json_key_matches(m, l1, v15)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L3
	} else {
		goto L103
	}
L103:
	;
	if v289 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v293 = int32(2)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v294 != 0 {
		v465 = v293
		goto L1
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	goto L98
L107:
	;
	v295 = F_json_skip_key(m, l1)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L3
	} else {
		goto L108
	}
L108:
	;
	if v295 == int32(0) {
		goto L97
	} else {
		goto L109
	}
L109:
	;
	v465 = v293
	goto L1
L110:
	;
	if v299 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v465 = int32(1)
	goto L1
L112:
	;
	goto L113
L113:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v304 = F_json_skip_to_level(m, l1, v303)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L3
	} else {
		goto L114
	}
L114:
	;
	if v304 == int32(0) {
		v334 = v238
		goto L95
	} else {
		goto L115
	}
L115:
	;
	v465 = int32(1)
	goto L1
L116:
	;
	v465 = int32(2)
	goto L1
L117:
	;
	goto L118
L118:
	;
	if v238 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v318 = F_json_skip_key(m, l2)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L3
	} else {
		goto L123
	}
L120:
	;
	v312 = F__ZN6String6appendEPKcm(m, l0, int32(8929302), int32(2))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L3
	} else {
		goto L121
	}
L121:
	;
	if v312 == int32(0) {
		goto L119
	} else {
		goto L122
	}
L122:
	;
	v465 = int32(3)
	goto L1
L123:
	;
	if v318 != 0 {
		v465 = int32(1)
		goto L1
	} else {
		goto L124
	}
L124:
	;
	v320 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 239, 1))) = uint8(v320)
	v322 = int32(3)
	v326 = F__ZN6String6appendEPKcm(m, l0, v15+int32(239), int32(1))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L3
	} else {
		goto L125
	}
L125:
	;
	if v326 != 0 {
		v465 = v322
		goto L1
	} else {
		goto L126
	}
L126:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v331 = F__ZL13append_simpleP6StringPKcm(m, l0, v246, v329-v246)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L3
	} else {
		goto L127
	}
L127:
	;
	if v331 != 0 {
		v465 = v322
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v334 = int32(0)
	goto L95
L129:
	;
	if v335 == int32(0) {
		v238 = v334
		goto L85
	} else {
		goto L130
	}
L130:
	;
	goto L86
L131:
	;
	if v357 == int32(0) {
		goto L10
	} else {
		goto L132
	}
L132:
	;
	v465 = int32(3)
	goto L1
L133:
	;
	v370 = F_json_skip_level_and_count(m, l1, v15+int32(132))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L3
	} else {
		goto L134
	}
L134:
	;
	if v370 != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v465 = int32(1)
	goto L1
L136:
	;
	goto L137
L137:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v392 = v365
	v393 = v373 - v374
	goto L11
L138:
	;
	if v380 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v465 = int32(3)
	goto L1
L140:
	;
	goto L141
L141:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v383 == int32(1) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v387 = F_json_skip_to_level(m, l1, v386)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L3
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v392 = v376
	v393 = v391
	goto L11
L145:
	;
	if v387 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v465 = int32(1)
	goto L1
L147:
	;
	goto L148
L148:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v392 = v376
	v393 = v390
	goto L11
L149:
	;
	if v395 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v465 = int32(3)
	goto L1
L151:
	;
	goto L152
L152:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if int32(3) <= v398 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	if v424 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L154:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v421 = v403
	v422 = l2 + int32(56)
	goto L153
L155:
	;
	goto L156
L156:
	;
	if v398 == int32(1) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v408 = F_json_skip_to_level(m, l2, v407)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L3
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v416 = F_json_skip_level_and_count(m, l2, v15+int32(28))
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L3
	} else {
		goto L162
	}
L160:
	;
	if v408 == int32(0) {
		v421 = v406
		v422 = l2
		goto L153
	} else {
		goto L161
	}
L161:
	;
	v465 = int32(2)
	goto L1
L162:
	;
	if v416 == int32(0) {
		v421 = v413
		v422 = l2
		goto L153
	} else {
		goto L163
	}
L163:
	;
	v465 = int32(2)
	goto L1
L164:
	;
	v437 = int32(3)
	v439 = F__ZN6String6appendEPKcm(m, l0, v421, v423-v421)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L3
	} else {
		goto L169
	}
L165:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if v427 == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v432 = F__ZN6String6appendEPKcm(m, l0, int32(8929302), int32(2))
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L3
	} else {
		goto L167
	}
L167:
	;
	if v432 == int32(0) {
		goto L164
	} else {
		goto L168
	}
L168:
	;
	v465 = int32(3)
	goto L1
L169:
	;
	if v439 != 0 {
		v465 = v437
		goto L1
	} else {
		goto L170
	}
L170:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if v441 == int32(2) {
		goto L10
	} else {
		goto L171
	}
L171:
	;
	v444 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v444)
	v447 = F__ZN6String6appendEPKcm(m, l0, v15, int32(1))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L3
	} else {
		goto L172
	}
L172:
	;
	if v447 != 0 {
		v465 = v437
		goto L1
	} else {
		goto L173
	}
L173:
	;
	goto L10
}
func F__ZL8fts_syncP10fts_sync_tbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int64
	_ = v218
	var v221 int64
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281, v281__h uint64
	_, _ = v281, v281__h
	var v286, v286__h uint64
	_, _ = v286, v286__h
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int64
	_ = v506
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v585 int32
	_ = v585
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v806 int64
	_ = v806
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v822 int32
	_ = v822
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v950 int32
	_ = v950
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1080 int32
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1101 int32
	_ = v1101
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1112 int32
	_ = v1112
	var v1117 int32
	_ = v1117
	var v1118 int64
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1128 int32
	_ = v1128
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1141 int32
	_ = v1141
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1164 int64
	_ = v1164
	var v1165 int64
	_ = v1165
	var v1167 int64
	_ = v1167
	var v1169 int64
	_ = v1169
	var v1172 int64
	_ = v1172
	var v1174 int64
	_ = v1174
	var v1176 int64
	_ = v1176
	var v1178 int64
	_ = v1178
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1212 int32
	_ = v1212
	var v1216 int32
	_ = v1216
	var v1223 int32
	_ = v1223
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1244 int32
	_ = v1244
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1249 int32
	_ = v1249
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1278 int64
	_ = v1278
	var v1282 int32
	_ = v1282
	var v1288 int32
	_ = v1288
	var v1293 int32
	_ = v1293
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1315 int32
	_ = v1315
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1350 int32
	_ = v1350
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1366 int32
	_ = v1366
	var v1370 int32
	_ = v1370
	var v1373 int32
	_ = v1373
	v2 = l1
	v20 = m.G0
	v22 = v20 - int32(736)
	m.G0 = v22
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v26 != 0 {
		v1370 = v22
		v1373 = int32(54)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v1370 + int32(736)
	return v1373
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 340, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v30 = F___pthread_mutex_lock(m, v29)
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 124, 4)))
	if v31 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v1328 = F___pthread_mutex_lock(m, v29)
	mBase = m.M
	v1329 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v1329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1329
	v1334 = l0 + int32(52)
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 0, 4)))
	if v1336 == v1329 {
		goto L323
	} else {
		goto L324
	}
L4:
	;
	v1305 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1439, 1))) = uint8(v1305)
	F__ZN5trx_t4freeEv(m, v802)
	mBase = m.M
	v1308 = m.ExcPending
	if v1308 != 0 {
		goto L19
	} else {
		goto L321
	}
L5:
	;
	F__ZN2ib5errorD2Ev(m, v1255)
	mBase = m.M
	v1302 = m.ExcPending
	if v1302 != 0 {
		goto L19
	} else {
		goto L320
	}
L6:
	;
	v1370 = v22
	v1373 = int32(0)
	goto L1
L7:
	;
	v34 = F___pthread_mutex_unlock(m, v29)
	mBase = m.M
	goto L6
L8:
	;
	goto L9
L9:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v35 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v1299 = F___pthread_mutex_unlock(m, v29)
	mBase = m.M
	goto L6
L11:
	;
	if l2 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v84 = v29 + int32(124)
	v85 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v85)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))) = uint8(v2)
	v88 = F__Z10trx_createv(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	goto L15
L15:
	;
	v62 = F___pthread_cond_timedwait(m, l0+int32(52), v29, int32(0))
	mBase = m.M
	goto L17
L16:
	;
	goto L13
L17:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v63 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v88
	F__Z22trx_start_internal_lowP5trx_tb(m, v88, int32(1))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	goto L28
L22:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823092), int32(8574831), int32(202))
	mBase = m.M
	v1298 = m.ExcPending
	if v1298 != 0 {
		goto L19
	} else {
		goto L319
	}
L23:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8675994), int32(8574831), int32(130))
	mBase = m.M
	v1293 = m.ExcPending
	if v1293 != 0 {
		goto L19
	} else {
		goto L318
	}
L24:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823092), int32(8574831), int32(202))
	mBase = m.M
	v1288 = m.ExcPending
	if v1288 != 0 {
		goto L19
	} else {
		goto L317
	}
L25:
	;
	F__Z15fts_cache_clearP11fts_cache_t(m, v801)
	mBase = m.M
	v1237 = m.ExcPending
	if v1237 != 0 {
		goto L19
	} else {
		goto L301
	}
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8))) = int64(0)
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 4, 4)))
	v1091 = int32(3)
	v1093 = v1090 + v814<<(uint(v1091)%32)
	v1101 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v1090, v1093, int32(62)-base.I32_clz((v1093-v1090)>>(uint(v1091)%32))<<(uint(v1101)%32), v1101)
	mBase = m.M
	goto L288
L27:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836+int32(340))), 0, 4)))
	v840 = int32(8)
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839+v840)), 0, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 116, 4)))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843+v840)), 0, 4)))
	if v846 != 0 {
		goto L204
	} else {
		goto L205
	}
L28:
	;
	v117 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27568136), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if base.Ui32(v117) < base.Ui32(v119) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v798 != 0 {
		v822 = int32(0)
		goto L27
	} else {
		goto L200
	}
L30:
	;
	v121 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))) = uint8(v121)
	v124 = v22 + int32(32)
	base.MemoryFill(m, v124, v121, int32(140))
	v130 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v124)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L19
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(8))), 0, 4)))
	if v177 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 4))) = int32(8921326)
	goto L34
L34:
	;
	v136 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v130, v22+int32(696))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v170 = F__ZN2ib4warnD2Ev(m, v130)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L19
	} else {
		goto L44
	}
L36:
	;
	v163 = int32(m.ExcTag)
	v164 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	v167 = F__ZN2ib4warnD2Ev(m, v130)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L19
	} else {
		goto L43
	}
L37:
	;
	v138 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v136, v84)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 4))) = int32(8923387)
	v144 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v138, v22+int32(696))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v150 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v144, v147+int32(12))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 4))) = int32(8921035)
	v156 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v150, v22+int32(696))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v160 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v156, v22+int32(4))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L36
	} else {
		goto L42
	}
L42:
	;
	goto L35
L43:
	;
	{
		m.ExcTag = uint32(v163)
		m.ExcVals[0] = uint64(v164)
		m.ExcPending = 1
	}
	goto L19
L44:
	;
	goto L32
L45:
	;
	goto L29
L46:
	;
	v183 = v174
	v195 = int32(0)
	goto L47
L47:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16, 4)))
	v203 = v200 + v201*v195
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 37, 1))))
	if v205&int32(2) != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v637 == int32(0) {
		goto L45
	} else {
		goto L167
	}
L49:
	;
	v633 = v195 + int32(1)
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+int32(8))), 0, 4)))
	if base.Ui32(v633) < base.Ui32(v637) {
		v183 = v634
		v195 = v633
		goto L47
	} else {
		goto L166
	}
L50:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 1428, 4))) = int32(8421091)
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v213 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 4))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 720, 4))) = v213
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 724, 4))) = v215
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 704, 8))) = v218
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 712, 8))) = v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4)))
	v230 = v213
	v231 = v228
	goto L53
L51:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v605 != 0 {
		goto L49
	} else {
		goto L164
	}
L52:
	;
	if v230 == int32(0) {
		goto L51
	} else {
		goto L56
	}
L53:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	if v234 != v227 {
		v230 = v234
		v231 = v234
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	goto L54
L56:
	;
	v240 = int32(1)
	v248 = v230
	v250 = int32(0)
	v260 = v240
	goto L57
L57:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 20, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	if int32(1)<<(uint(v266)%32)&int32(285749250) != 0 {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	v822 = v459
	goto L27
L59:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345<<(uint(int32(3))%32))), 16857492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 720, 4))) = v348
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 28, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(8))), 0, 4)))
	if v353 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L60:
	;
	v308 = int32(0)
	v309 = F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m, v265, v264, v263)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L19
	} else {
		goto L71
	}
L61:
	;
	v278 = v22 + int32(32)
	v280 = int32(0)
	base.Simd_p_fx328(m, v278)
	goto L66
L62:
	;
	v274 = base.B2i32(base.Ui32(v266) <= base.Ui32(int32(28)))
	goto L64
L63:
	;
	v274 = int32(0)
	goto L64
L64:
	;
	if v274 != 0 {
		goto L61
	} else {
		goto L65
	}
L65:
	;
	switch v266 - int32(95) {
	case 0, 2:
		goto L61
	default:
		goto L60
	}
L66:
	;
	v289 = int32(0)
	if v264 == v289 {
		v345 = v289
		goto L59
	} else {
		goto L67
	}
L67:
	;
	if v263 == int32(0) {
		v345 = v289
		goto L59
	} else {
		goto L68
	}
L68:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 104, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 88, 4)))
	v299 = m.T0[v298].(func(*base.Module, int32, int32, int32) int32)(m, v265, v264, v264+v263)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L19
	} else {
		goto L69
	}
L69:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 108, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 36, 4)))
	m.T0[v302].(func(*base.Module, int32, int32, int32, int32))(m, v22+int32(32), v265, v264, v299)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L19
	} else {
		goto L70
	}
L70:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
	v307 = base.I32_rem_u_s(v305, int32(6))
	v345 = v307
	goto L59
L71:
	;
	if base.Ui32(v309) < base.Ui32(int32(10)) {
		v345 = v308
		goto L59
	} else {
		goto L72
	}
L72:
	;
	if v309 == int32(65) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v345 = int32(1)
	goto L59
L74:
	;
	goto L75
L75:
	;
	if base.Ui32(v309) < base.Ui32(int32(65)) {
		v345 = v308
		goto L59
	} else {
		goto L76
	}
L76:
	;
	if v309 == int32(70) {
		v345 = int32(2)
		goto L59
	} else {
		goto L77
	}
L77:
	;
	if base.Ui32(v309) < base.Ui32(int32(70)) {
		v345 = int32(1)
		goto L59
	} else {
		goto L78
	}
L78:
	;
	if v309 == int32(75) {
		v345 = int32(3)
		goto L59
	} else {
		goto L79
	}
L79:
	;
	if base.Ui32(v309) < base.Ui32(int32(75)) {
		v345 = int32(2)
		goto L59
	} else {
		goto L80
	}
L80:
	;
	if v309 == int32(80) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v345 = int32(4)
	goto L59
L82:
	;
	goto L83
L83:
	;
	if base.Ui32(v309) < base.Ui32(int32(80)) {
		v345 = int32(3)
		goto L59
	} else {
		goto L84
	}
L84:
	;
	if v309 == int32(85) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v345 = int32(5)
	goto L59
L86:
	;
	goto L87
L87:
	;
	if base.Ui32(v309) < base.Ui32(int32(85)) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v343 = int32(4)
	goto L90
L89:
	;
	v343 = int32(5)
	goto L90
L90:
	;
	v345 = v343
	goto L59
L91:
	;
	v472 = int32(27568168)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568168, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568168, 0, 4))) = v474 + v460
	if v459 != 0 {
		goto L114
	} else {
		goto L115
	}
L92:
	;
	v459 = v250
	v460 = int32(0)
	goto L91
L93:
	;
	goto L94
L94:
	;
	v358 = v248 + int32(16)
	if v211&v240 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v363 = int32(0)
	v364 = v350
	v368 = v250
	goto L98
L96:
	;
	goto L97
L97:
	;
	v406 = int32(0)
	v407 = v350
	v411 = v250
	goto L105
L98:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 16, 4)))
	v384 = v381 + v382*v363
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 32, 1))))
	if v385 != 0 {
		v396 = v368
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v459 = v396
	v460 = v402
	goto L91
L100:
	;
	v398 = v363 + int32(1)
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 28, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399+int32(8))), 0, 4)))
	if base.Ui32(v398) < base.Ui32(v402) {
		v363 = v398
		v364 = v399
		v368 = v396
		goto L98
	} else {
		goto L104
	}
L101:
	;
	v386 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 32, 1))) = uint8(v386)
	if v368 != 0 {
		v396 = v368
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
	v394 = F__Z14fts_write_nodeP5trx_tPP10que_fork_tP11fts_table_tP12fts_string_tP10fts_node_t(m, v208, v388+v345<<(uint(int32(2))%32), v22+int32(696), v358, v384)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L19
	} else {
		goto L103
	}
L103:
	;
	v396 = v394
	goto L100
L104:
	;
	goto L99
L105:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 4, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4)))
	v427 = v424 + v425*v406
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 32, 1))))
	if v428 != 0 {
		v445 = v411
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v459 = v445
	v460 = v451
	goto L91
L107:
	;
	v447 = v406 + int32(1)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 28, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(8))), 0, 4)))
	if base.Ui32(v447) < base.Ui32(v451) {
		v406 = v447
		v407 = v448
		v411 = v445
		goto L105
	} else {
		goto L111
	}
L108:
	;
	v429 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 32, 1))) = uint8(v429)
	if v411 != 0 {
		v445 = v411
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 340, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 8, 4)))
	v433 = F___pthread_mutex_unlock(m, v432)
	mBase = m.M
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
	v440 = F__Z14fts_write_nodeP5trx_tPP10que_fork_tP11fts_table_tP12fts_string_tP10fts_node_t(m, v208, v434+v345<<(uint(int32(2))%32), v22+int32(696), v358, v427)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L19
	} else {
		goto L110
	}
L110:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 340, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 8, 4)))
	v444 = F___pthread_mutex_lock(m, v443)
	mBase = m.M
	v445 = v440
	goto L107
L111:
	;
	goto L106
L112:
	;
	v551 = int32(0)
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4)))
	if v248 == v551 {
		goto L147
	} else {
		goto L148
	}
L113:
	;
	F__ZN2ib5errorD2Ev(m, v486)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L19
	} else {
		goto L145
	}
L114:
	;
	if v260 == int32(0) {
		goto L112
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v512 = int32(0)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4)))
	if v248 == v512 {
		goto L128
	} else {
		goto L129
	}
L117:
	;
	v480 = v22 + int32(32)
	base.MemoryFill(m, v480, int32(0), int32(140))
	v486 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v480)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L19
	} else {
		goto L118
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(8896120)
	goto L119
L119:
	;
	v492 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v486, v22+int32(24))
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v505 = int32(m.ExcTag)
	v506 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	F__ZN2ib5errorD2Ev(m, v486)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L19
	} else {
		goto L126
	}
L122:
	;
	v494 = F__ZN2ib6loggerlsE7dberr_t(m, v492, v459)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = int32(8921949)
	v500 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v494, v22+int32(24))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L121
	} else {
		goto L124
	}
L124:
	;
	v502 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v500, v215+int32(12))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L121
	} else {
		goto L125
	}
L125:
	;
	goto L113
L126:
	;
	{
		m.ExcTag = uint32(v505)
		m.ExcVals[0] = uint64(v506)
		m.ExcPending = 1
	}
	goto L19
L127:
	;
	if v546 != 0 {
		v248 = v546
		v250 = v512
		goto L57
	} else {
		goto L144
	}
L128:
	;
	v546 = int32(0)
	goto L127
L129:
	;
	goto L130
L130:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	if v519 == v520 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v546 = v538
	goto L127
L132:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 4, 4)))
	v524 = v248
	goto L135
L133:
	;
	goto L134
L134:
	;
	v534 = v519
	goto L141
L135:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 12, 4)))
	if v522 == v527 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v538 = v527
	goto L131
L137:
	;
	v546 = int32(0)
	goto L127
L138:
	;
	goto L139
L139:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 8, 4)))
	if v524 == v530 {
		v524 = v527
		goto L135
	} else {
		goto L140
	}
L140:
	;
	goto L136
L141:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 4, 4)))
	if v536 != v520 {
		v534 = v536
		goto L141
	} else {
		goto L143
	}
L142:
	;
	v538 = v534
	goto L131
L143:
	;
	goto L142
L144:
	;
	goto L51
L145:
	;
	goto L112
L146:
	;
	if v585 != 0 {
		v248 = v585
		v250 = v459
		v260 = v551
		goto L57
	} else {
		goto L163
	}
L147:
	;
	v585 = int32(0)
	goto L146
L148:
	;
	goto L149
L149:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	if v558 == v559 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v585 = v577
	goto L146
L151:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 4, 4)))
	v563 = v248
	goto L154
L152:
	;
	goto L153
L153:
	;
	v573 = v558
	goto L160
L154:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 12, 4)))
	if v561 == v566 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v577 = v566
	goto L150
L156:
	;
	v585 = int32(0)
	goto L146
L157:
	;
	goto L158
L158:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 8, 4)))
	if v563 == v569 {
		v563 = v566
		goto L154
	} else {
		goto L159
	}
L159:
	;
	goto L155
L160:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 4, 4)))
	if v575 != v559 {
		v573 = v575
		goto L160
	} else {
		goto L162
	}
L161:
	;
	v577 = v573
	goto L150
L162:
	;
	goto L161
L163:
	;
	goto L58
L164:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v609 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27568136), int32(0), 4)))))
	if base.Ui32(v609) <= base.Ui32(v606) {
		goto L49
	} else {
		goto L165
	}
L165:
	;
	v611 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))) = uint8(v611)
	goto L49
L166:
	;
	goto L48
L167:
	;
	v644 = v634
	v648 = int32(0)
	goto L168
L168:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 4, 4)))
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 16, 4)))
	v664 = v661 + v662*v648
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4)))
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 37, 1))))
	if v666&int32(2) != 0 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	goto L45
L170:
	;
	v772 = v648 + int32(1)
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 116, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773+int32(8))), 0, 4)))
	if base.Ui32(v772) < base.Ui32(v776) {
		v644 = v773
		v648 = v772
		goto L168
	} else {
		goto L199
	}
L171:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 4, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 4, 4)))
	v676 = int32(0)
	v677 = v674
	goto L173
L172:
	;
	if v676 == int32(0) {
		goto L170
	} else {
		goto L176
	}
L173:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 4, 4)))
	if v680 != v673 {
		v676 = v680
		v677 = v680
		goto L173
	} else {
		goto L175
	}
L174:
	;
	goto L172
L175:
	;
	goto L174
L176:
	;
	v686 = v676
	goto L177
L177:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 28, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703+int32(8))), 0, 4)))
	if v706 == int32(0) {
		goto L22
	} else {
		goto L179
	}
L178:
	;
	goto L170
L179:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 16, 4)))
	v711 = int32(1)
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709+v710*(v706-v711))), 32, 1))))
	if v715 != v711 {
		goto L28
	} else {
		goto L180
	}
L180:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 4, 4)))
	if v686 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if v751 != 0 {
		v686 = v751
		goto L177
	} else {
		goto L198
	}
L182:
	;
	v751 = int32(0)
	goto L181
L183:
	;
	goto L184
L184:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 8, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	if v724 == v725 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	v751 = v743
	goto L181
L186:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 4, 4)))
	v729 = v686
	goto L189
L187:
	;
	goto L188
L188:
	;
	v739 = v724
	goto L195
L189:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 12, 4)))
	if v727 == v732 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v743 = v732
	goto L185
L191:
	;
	v751 = int32(0)
	goto L181
L192:
	;
	goto L193
L193:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 8, 4)))
	if v729 == v735 {
		v729 = v732
		goto L189
	} else {
		goto L194
	}
L194:
	;
	goto L190
L195:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 4, 4)))
	if v741 != v725 {
		v739 = v741
		goto L195
	} else {
		goto L197
	}
L196:
	;
	v743 = v739
	goto L185
L197:
	;
	goto L196
L198:
	;
	goto L178
L199:
	;
	goto L169
L200:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 340, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 8, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 1428, 4))) = int32(8449932)
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v806 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v809 = F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t(m, v805, v806, v22+int32(8), v802)
	mBase = m.M
	v810 = m.ExcPending
	if v810 != 0 {
		goto L19
	} else {
		goto L201
	}
L201:
	;
	if v809 != 0 {
		v1223 = v809
		goto L25
	} else {
		goto L202
	}
L202:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 112, 4)))
	v813 = v811 + int32(8)
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 4)))
	if v814 != 0 {
		goto L26
	} else {
		goto L203
	}
L203:
	;
	v1223 = int32(0)
	goto L25
L204:
	;
	v850 = v843
	v853 = int32(0)
	goto L207
L205:
	;
	goto L206
L206:
	;
	v1080 = F___pthread_mutex_unlock(m, v842)
	mBase = m.M
	v1082 = F__ZN5trx_t8rollbackEPKy(m, v835, int32(0))
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L19
	} else {
		goto L286
	}
L207:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 4, 4)))
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 16, 4)))
	v870 = v867 + v868*v853
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 4, 4)))
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 4, 4)))
	v878 = int32(0)
	v879 = v876
	goto L210
L208:
	;
	goto L206
L209:
	;
	if v878 != 0 {
		goto L213
	} else {
		goto L214
	}
L210:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 4, 4)))
	if v882 != v875 {
		v878 = v882
		v879 = v882
		goto L210
	} else {
		goto L212
	}
L211:
	;
	goto L209
L212:
	;
	goto L211
L213:
	;
	v886 = v878
	goto L216
L214:
	;
	goto L215
L215:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 4)))
	if v971 != 0 {
		goto L237
	} else {
		goto L238
	}
L216:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 28, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903+int32(8))), 0, 4)))
	if v906 == int32(0) {
		goto L24
	} else {
		goto L218
	}
L217:
	;
	goto L215
L218:
	;
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 4, 4)))
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 16, 4)))
	v915 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909+v910*(v906-int32(1)))), 32, 1))) = uint8(v915)
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 4, 4)))
	if v886 == v915 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	if v950 != 0 {
		v886 = v950
		goto L216
	} else {
		goto L236
	}
L220:
	;
	v950 = int32(0)
	goto L219
L221:
	;
	goto L222
L222:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 8, 4)))
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 0, 4)))
	if v923 == v924 {
		goto L224
	} else {
		goto L225
	}
L223:
	;
	v950 = v942
	goto L219
L224:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 4, 4)))
	v928 = v886
	goto L227
L225:
	;
	goto L226
L226:
	;
	v938 = v923
	goto L233
L227:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 12, 4)))
	if v926 == v931 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v942 = v931
	goto L223
L229:
	;
	v950 = int32(0)
	goto L219
L230:
	;
	goto L231
L231:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 8, 4)))
	if v928 == v934 {
		v928 = v931
		goto L227
	} else {
		goto L232
	}
L232:
	;
	goto L228
L233:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 4, 4)))
	if v940 != v924 {
		v938 = v940
		goto L233
	} else {
		goto L235
	}
L234:
	;
	v942 = v938
	goto L223
L235:
	;
	goto L234
L236:
	;
	goto L217
L237:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v971)
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L19
	} else {
		goto L240
	}
L238:
	;
	goto L239
L239:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v977)), 0, 4)))
	if v978 != 0 {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 0, 4))) = int32(0)
	goto L239
L241:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v978)
	mBase = m.M
	v980 = m.ExcPending
	if v980 != 0 {
		goto L19
	} else {
		goto L244
	}
L242:
	;
	goto L243
L243:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 4, 4)))
	if v985 != 0 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 0, 4))) = int32(0)
	goto L243
L245:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v985)
	mBase = m.M
	v987 = m.ExcPending
	if v987 != 0 {
		goto L19
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 4, 4)))
	if v992 != 0 {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 4, 4))) = int32(0)
	goto L247
L249:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v992)
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L19
	} else {
		goto L252
	}
L250:
	;
	goto L251
L251:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 8, 4)))
	if v999 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 4, 4))) = int32(0)
	goto L251
L253:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v999)
	mBase = m.M
	v1001 = m.ExcPending
	if v1001 != 0 {
		goto L19
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 8, 4)))
	if v1006 != 0 {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 8, 4))) = int32(0)
	goto L255
L257:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1006)
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L19
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 12, 4)))
	if v1013 != 0 {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 8, 4))) = int32(0)
	goto L259
L261:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1013)
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L19
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 12, 4)))
	if v1020 != 0 {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 12, 4))) = int32(0)
	goto L263
L265:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1020)
	mBase = m.M
	v1022 = m.ExcPending
	if v1022 != 0 {
		goto L19
	} else {
		goto L268
	}
L266:
	;
	goto L267
L267:
	;
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 16, 4)))
	if v1027 != 0 {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 12, 4))) = int32(0)
	goto L267
L269:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1027)
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L19
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 16, 4)))
	if v1034 != 0 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 16, 4))) = int32(0)
	goto L271
L273:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1034)
	mBase = m.M
	v1036 = m.ExcPending
	if v1036 != 0 {
		goto L19
	} else {
		goto L276
	}
L274:
	;
	goto L275
L275:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 20, 4)))
	if v1041 != 0 {
		goto L277
	} else {
		goto L278
	}
L276:
	;
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 16, 4))) = int32(0)
	goto L275
L277:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1041)
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L19
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 20, 4)))
	if v1048 != 0 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1044)), 20, 4))) = int32(0)
	goto L279
L281:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1048)
	mBase = m.M
	v1050 = m.ExcPending
	if v1050 != 0 {
		goto L19
	} else {
		goto L284
	}
L282:
	;
	goto L283
L283:
	;
	v1055 = v853 + int32(1)
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 116, 4)))
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056+int32(8))), 0, 4)))
	if base.Ui32(v1055) < base.Ui32(v1059) {
		v850 = v1056
		v853 = v1055
		goto L207
	} else {
		goto L285
	}
L284:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 20, 4))) = int32(0)
	goto L283
L285:
	;
	goto L208
L286:
	;
	v1084 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 1439, 1))) = uint8(v1084)
	F__ZN5trx_t4freeEv(m, v835)
	mBase = m.M
	v1087 = m.ExcPending
	if v1087 != 0 {
		goto L19
	} else {
		goto L287
	}
L287:
	;
	v1312 = v22
	v1315 = v822
	goto L3
L288:
	;
	v1106 = F__Z16pars_info_createv(m)
	mBase = m.M
	v1107 = m.ExcPending
	if v1107 != 0 {
		goto L19
	} else {
		goto L289
	}
L289:
	;
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v1106, int32(8667380), v22+int32(24))
	mBase = m.M
	v1112 = m.ExcPending
	if v1112 != 0 {
		goto L19
	} else {
		goto L290
	}
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 720, 4))) = int32(8782372)
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 724, 4))) = v1117
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 704, 8))) = v1118
	v1121 = int32(0)
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v22+int32(696), v22+int32(32), v1121)
	mBase = m.M
	v1128 = m.ExcPending
	if v1128 != 0 {
		goto L19
	} else {
		goto L291
	}
L291:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v1106, int32(8637282), v22+int32(32))
	mBase = m.M
	v1133 = m.ExcPending
	if v1133 != 0 {
		goto L19
	} else {
		goto L292
	}
L292:
	;
	v1137 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, v22+int32(696), v1106, int32(8806167))
	mBase = m.M
	v1138 = m.ExcPending
	if v1138 != 0 {
		goto L19
	} else {
		goto L293
	}
L293:
	;
	v1141 = v1121
	goto L294
L294:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 4)))
	if base.Ui32(v1158) <= base.Ui32(v1141) {
		goto L23
	} else {
		goto L296
	}
L295:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v1137)
	mBase = m.M
	v1216 = m.ExcPending
	if v1216 != 0 {
		goto L19
	} else {
		goto L300
	}
L296:
	;
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 4, 4)))
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 16, 4)))
	v1164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160+v1161*v1141)), 0, 8)))
	v1165 = int64(56)
	v1167 = int64(65280)
	v1169 = int64(40)
	v1172 = int64(16711680)
	v1174 = int64(24)
	v1176 = int64(4278190080)
	v1178 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = v1164<<(uint(v1165)%64) | v1164&v1167<<(uint(v1169)%64) | (v1164&v1172<<(uint(v1174)%64) | v1164&v1176<<(uint(v1178)%64)) | (int64(base.Ui64(v1164)>>(uint(v1178)%64))&v1176 | int64(base.Ui64(v1164)>>(uint(v1174)%64))&v1172 | (int64(base.Ui64(v1164)>>(uint(v1169)%64))&v1167 | int64(base.Ui64(v1164)>>(uint(v1165)%64))))
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v1106, int32(8667380), v22+int32(16))
	mBase = m.M
	v1205 = m.ExcPending
	if v1205 != 0 {
		goto L19
	} else {
		goto L297
	}
L297:
	;
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1207 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v1206, v1137)
	mBase = m.M
	v1208 = m.ExcPending
	if v1208 != 0 {
		goto L19
	} else {
		goto L298
	}
L298:
	;
	v1212 = v1141 + int32(1)
	if base.B2i32(v1207 == int32(0))&base.B2i32(base.Ui32(v1212) < base.Ui32(v814)) != 0 {
		v1141 = v1212
		goto L294
	} else {
		goto L299
	}
L299:
	;
	goto L295
L300:
	;
	v1223 = v1207
	goto L25
L301:
	;
	F__Z14fts_cache_initP11fts_cache_t(m, v801)
	mBase = m.M
	v1239 = m.ExcPending
	if v1239 != 0 {
		goto L19
	} else {
		goto L302
	}
L302:
	;
	v1240 = F___pthread_mutex_unlock(m, v801)
	mBase = m.M
	if v1223 == int32(0) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v802)
	mBase = m.M
	v1244 = m.ExcPending
	if v1244 != 0 {
		goto L19
	} else {
		goto L306
	}
L304:
	;
	goto L305
L305:
	;
	v1246 = F__ZN5trx_t8rollbackEPKy(m, v802, int32(0))
	mBase = m.M
	v1247 = m.ExcPending
	if v1247 != 0 {
		goto L19
	} else {
		goto L307
	}
L306:
	;
	goto L4
L307:
	;
	v1249 = v22 + int32(32)
	base.MemoryFill(m, v1249, int32(0), int32(140))
	v1255 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1249)
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		goto L19
	} else {
		goto L308
	}
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 4))) = int32(8896120)
	goto L309
L309:
	;
	v1261 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1255, v22+int32(696))
	mBase = m.M
	v1262 = m.ExcPending
	if v1262 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1277 = int32(m.ExcTag)
	v1278 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	F__ZN2ib5errorD2Ev(m, v1255)
	mBase = m.M
	v1282 = m.ExcPending
	if v1282 != 0 {
		goto L19
	} else {
		goto L316
	}
L312:
	;
	v1263 = F__ZN2ib6loggerlsE7dberr_t(m, v1261, v1223)
	mBase = m.M
	v1264 = m.ExcPending
	if v1264 != 0 {
		goto L311
	} else {
		goto L313
	}
L313:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 4))) = int32(8923177)
	v1269 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1263, v22+int32(696))
	mBase = m.M
	v1270 = m.ExcPending
	if v1270 != 0 {
		goto L311
	} else {
		goto L314
	}
L314:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1274 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1269, v1271+int32(12))
	mBase = m.M
	v1275 = m.ExcPending
	if v1275 != 0 {
		goto L311
	} else {
		goto L315
	}
L315:
	;
	goto L5
L316:
	;
	{
		m.ExcTag = uint32(v1277)
		m.ExcVals[0] = uint64(v1278)
		m.ExcPending = 1
	}
	goto L19
L317:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L318:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L319:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L320:
	;
	goto L4
L321:
	;
	v1312 = v22
	v1315 = v1223
	goto L3
L322:
	;
	v1360 = F___pthread_mutex_unlock(m, v29)
	mBase = m.M
	v1362 = v29 + int32(56)
	v1363 = F___pthread_mutex_lock(m, v1362)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 8))) = int64(0)
	v1366 = F___pthread_mutex_unlock(m, v1362)
	mBase = m.M
	v1370 = v1312
	v1373 = v1315
	goto L1
L323:
	;
	v1340 = F___private_cond_signal(m, v1334, int32(-1))
	mBase = m.M
	goto L322
L324:
	;
	goto L325
L325:
	;
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 12, 4)))
	if v1341 != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1343 = l0 + int32(60)
	goto L329
L327:
	;
	goto L328
L328:
	;
	goto L322
L329:
	;
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 0, 4)))
	v1350 = base.AtomicRmwCmpxchg32(m, v1343, int32(0), v1346, v1346+int32(1))
	if v1346 != v1350 {
		goto L329
	} else {
		goto L331
	}
L330:
	;
	F___wasilibc_futex_wake_wasix(m, v1343, int32(2147483647))
	mBase = m.M
	goto L328
L331:
	;
	goto L330
}
func F__ZL8push_strP3THDP4ListI4ItemEPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(84))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v17 = F_strlen(m, l2)
			mBase = m.M
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403932, 0, 4)))
			v20 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v9, l0, l2, v17, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = int32(16352904)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16352024)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v29 = F_alloc_root(m, v27, int32(8))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v29 == int32(0) {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(0)
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(18584248)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v29
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v48
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v50 + int32(1)
						return
					}
				}
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v29 = F_alloc_root(m, v27, int32(8))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v29 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(0)
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(18584248)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v29
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v48
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v50 + int32(1)
					return
				}
			}
		}
	}
}
func F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v130 int32
	_ = v130
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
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
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v352 int64
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int64
	_ = v369
	var v370 int32
	_ = v370
	var v372 int64
	_ = v372
	var v379 int64
	_ = v379
	var v382 int64
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int64
	_ = v390
	var v396 int32
	_ = v396
	var v399 int64
	_ = v399
	var v402 int64
	_ = v402
	var v403 int64
	_ = v403
	var v407 int32
	_ = v407
	var v409 int64
	_ = v409
	var v410 int64
	_ = v410
	var v412 int64
	_ = v412
	var v417 int64
	_ = v417
	var v424 int64
	_ = v424
	var v425 int64
	_ = v425
	var v430 int64
	_ = v430
	var v437 int64
	_ = v437
	var v438 int64
	_ = v438
	var v443 int64
	_ = v443
	var v450 int64
	_ = v450
	var v451 int64
	_ = v451
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v458 int64
	_ = v458
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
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
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v588 int64
	_ = v588
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	var v663 int64
	_ = v663
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v675 int64
	_ = v675
	var v676 int32
	_ = v676
	var v678 int64
	_ = v678
	var v685 int64
	_ = v685
	var v688 int64
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int64
	_ = v696
	var v702 int32
	_ = v702
	var v705 int64
	_ = v705
	var v708 int64
	_ = v708
	var v709 int64
	_ = v709
	var v713 int32
	_ = v713
	var v715 int64
	_ = v715
	var v716 int64
	_ = v716
	var v718 int64
	_ = v718
	var v723 int64
	_ = v723
	var v730 int64
	_ = v730
	var v731 int64
	_ = v731
	var v736 int64
	_ = v736
	var v743 int64
	_ = v743
	var v744 int64
	_ = v744
	var v749 int64
	_ = v749
	var v756 int64
	_ = v756
	var v757 int64
	_ = v757
	var v759 int32
	_ = v759
	var v764 int64
	_ = v764
	v18 = int32(65535)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	if v24&int32(7) == int32(4) {
		v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(6))), 0, 1))))
		v34 = v32 & int32(255)
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		if v32 < int32(0) {
			v44 = int32(7)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v44)), 0, 1))))
			v51 = v34&int32(127) | v46<<(uint(v44)%32)
			v52 = int32(-7)
		} else {
			v51 = v34
			v52 = int32(-6)
		}
		v55 = int32(1023)
		v56 = int32(base.Ui32(v35)>>(uint(int32(10))%32)) & v55
		v57 = v51 + int32(base.Ui32(v35)>>(uint(int32(20))%32))&int32(1023)
		v59 = v57 + int32(1)
		v61 = v35 & v55
		if base.Ui32(v59) < base.Ui32(v61) {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			v66 = v61 + (v57 ^ int32(-1))
			if base.Ui32(int32(5)) <= base.Ui32(v66) {
				v78 = v66 & int32(3)
				if v78 != 0 {
					v80 = v78
				} else {
					v80 = int32(4)
				}
				v81 = v66 - v80
				v86 = v57*int32(12) + v63 + int32(48)
				v87 = v81
				v92, v92__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v56)
				for {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(12))), 0, 4)))
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(24))), 0, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(36))), 0, 4)))
					v109 = int32(0)
					v126, v126__h = base.Simd_p_fx181(m, v108, v105, v102, v99, v92, v92__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
					v130 = v87 - int32(4)
					if v130 != 0 {
						v86 = v86 + int32(48)
						v87 = v130
						v92, v92__h = v126, v126__h
						continue
					} else {
						break
					}
					break
				}
				v133, v133__h = base.Simd_p_fx96(m, v126, v126__h)
				__sv1, __sv1__h = base.Simd_p_fx97(m, v133, v133__h)
				v143 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
				v146 = v59 + v81
			} else {
				v143 = v56
				v146 = v59
			}
			v162 = v63 + v146*int32(12)
			v163 = v143
			v164 = v61 - v146
			for {
				v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
				v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
				v179 = int32(1)
				v183 = v163 + int32(base.Ui32(v176)>>(uint(int32(8))%32))&v179 - v179
				v187 = v164 - v179
				if v187 != 0 {
					v162 = v162 + int32(12)
					v163 = v183
					v164 = v187
					continue
				} else {
					break
				}
				break
			}
			v192 = v183
		} else {
			v192 = v56
		}
		v222 = l0 + v52 - int32(1)
		v230 = int32(base.Ui32(v192+int32(7)) >> (uint(int32(3)) % 32))
	} else {
		v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))))
		v222 = l0 - int32(6)
		v230 = v213
	}
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v239 = v233
	v241 = base.B2i32(base.Ui32(v18) < base.Ui32(l2)) + l2&v18
	v243 = int32(0)
	v244 = v222
	v246 = v222 - v230
	v247 = int32(1)
	for {
		v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
		v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1, 1))))
		if v253&int32(1) == int32(0) {
			v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
			v261 = v247 << (uint(int32(1)) % 32)
			if v261&int32(254) == int32(0) {
				v266 = int32(1)
				v269 = v244 - v266
				v270 = v266
			} else {
				v269 = v244
				v270 = v261
			}
			if v258&v247&int32(255) != 0 {
				v318 = int32(0)
				v320 = v243
				v321 = v269
				v322 = v246
				v323 = v270
			} else {
				v276 = v269
				v277 = v270
				v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(8))), 0, 2))))
				v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(10))), 0, 1))))
				v290 = int32(base.Ui32(v280|v283<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
				if v290 != 0 {
					v313 = v290
					v314 = v246
				} else {
					v292 = v246 - int32(1)
					v293 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
					v295 = v293 & int32(255)
					if int32(0) <= v293 {
						v313 = v295
						v314 = v292
					} else {
						v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 4)))
						if v298&int32(16711680) != 0 {
							v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
							v313 = v305 | v295<<(uint(int32(8))%32)&int32(16128)
							v314 = v246 - int32(2)
						} else {
							switch v298&int32(255) - int32(5) {
							case 0, 9:
								v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
								v313 = v305 | v295<<(uint(int32(8))%32)&int32(16128)
								v314 = v246 - int32(2)
							default:
								v313 = v295
								v314 = v292
							}
						}
					}
				}
				v318 = v313
				v320 = v313 + v243
				v321 = v276
				v322 = v314
				v323 = v277
			}
		} else {
			v276 = v244
			v277 = v247
			v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(8))), 0, 2))))
			v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(10))), 0, 1))))
			v290 = int32(base.Ui32(v280|v283<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
			if v290 != 0 {
				v313 = v290
				v314 = v246
			} else {
				v292 = v246 - int32(1)
				v293 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
				v295 = v293 & int32(255)
				if int32(0) <= v293 {
					v313 = v295
					v314 = v292
				} else {
					v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 4)))
					if v298&int32(16711680) != 0 {
						v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
						v313 = v305 | v295<<(uint(int32(8))%32)&int32(16128)
						v314 = v246 - int32(2)
					} else {
						switch v298&int32(255) - int32(5) {
						case 0, 9:
							v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
							v313 = v305 | v295<<(uint(int32(8))%32)&int32(16128)
							v314 = v246 - int32(2)
						default:
							v313 = v295
							v314 = v292
						}
					}
				}
			}
			v318 = v313
			v320 = v313 + v243
			v321 = v276
			v322 = v314
			v323 = v277
		}
		v329 = v241 - int32(1)
		if v329 != 0 {
			v239 = v239 + int32(12)
			v241 = v329
			v243 = v320
			v244 = v321
			v246 = v322
			v247 = v323
			continue
		} else {
			break
		}
		break
	}
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v339 = int32(base.Ui32(l2) >> (uint(int32(16)) % 32))
	v340 = v318 - v339
	if base.Ui32(v340) <= base.Ui32(v318) {
		v343 = v340
	} else {
		v343 = int32(0)
	}
	if v339 != 0 {
		v345 = v343
	} else {
		v345 = int32(0)
	}
	v352 = base.I64_extend_i32_u(base.I32_wrap_i64(v330)*int32(31) + base.I32_wrap_i64(int64(base.Ui64(v330)>>(uint(int64(32))%64))) ^ int32(-1))
	v353 = l0 + (v320 - v345)
	v357 = (l0 + int32(15)) & int32(-16)
	if base.Ui32(v353) < base.Ui32(v357) {
		v457 = l0
		v458 = v352
	} else {
		if l0 == v357 {
			v457 = l0
			v458 = v352
		} else {
			v360 = int32(0)
			v363 = (v360 - l0) & int32(3)
			if v363 == v360 {
				v387 = l0
				v390 = v352
			} else {
				v366 = l0
				v369 = v352
				v370 = v363
				for {
					v372 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
					v379 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v372^v369&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v382 = v379 ^ int64(base.Ui64(v369)>>(uint(int64(8))%64))
					v383 = int32(1)
					v384 = v366 + v383
					v386 = v370 - v383
					if v386 != 0 {
						v366 = v384
						v369 = v382
						v370 = v386
						continue
					} else {
						break
					}
					break
				}
				v387 = v384
				v390 = v382
			}
			if base.Ui32(int32(-4)) < base.Ui32(l0-v357) {
				v457 = v357
				v458 = v390
			} else {
				v396 = v387
				v399 = v390
				for {
					v402 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))))
					v403 = int64(255)
					v407 = int32(2)
					v409 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v402^v399&v403)<<(uint(v407)%32))), 16320896, 4))))
					v410 = int64(8)
					v412 = v409 ^ int64(base.Ui64(v399)>>(uint(v410)%64))
					v417 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+int32(1))), 0, 1))))
					v424 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v417^v412&v403)<<(uint(v407)%32))), 16320896, 4))))
					v425 = int64(base.Ui64(v412)>>(uint(v410)%64)) ^ v424
					v430 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+v407)), 0, 1))))
					v437 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v430^v425&v403)<<(uint(v407)%32))), 16320896, 4))))
					v438 = int64(base.Ui64(v425)>>(uint(v410)%64)) ^ v437
					v443 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+int32(3))), 0, 1))))
					v450 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v443^v438&v403)<<(uint(v407)%32))), 16320896, 4))))
					v451 = int64(base.Ui64(v438)>>(uint(v410)%64)) ^ v450
					v453 = v396 + int32(4)
					if v453 != v357 {
						v396 = v453
						v399 = v451
						continue
					} else {
						break
					}
					break
				}
				v457 = v357
				v458 = v451
			}
		}
	}
	v461 = v353 - v457
	if int32(16) <= v461 {
		v466 = base.I32_wrap_i64(v458)
		v468 = v457
		v470 = v353 - v457
		for {
			v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+int32(12))), 0, 4)))
			v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+int32(8))), 0, 4)))
			v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+int32(4))), 0, 4)))
			v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
			v482 = v481 ^ v466
			v483 = int32(6)
			v485 = int32(1020)
			v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v482)>>(uint(v483)%32))&v485)), 16322944, 4)))
			v488 = int32(255)
			v490 = int32(2)
			v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482&v488<<(uint(v490)%32))), 16321920, 4)))
			v494 = int32(14)
			v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v482)>>(uint(v494)%32))&v485)), 16323968, 4)))
			v500 = int32(22)
			v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v482)>>(uint(v500)%32))&v485)), 16320896, 4)))
			v506 = v480 ^ (v487 ^ v492 ^ v498 ^ v504)
			v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v506)>>(uint(v483)%32))&v485)), 16322944, 4)))
			v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506&v488<<(uint(v490)%32))), 16321920, 4)))
			v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v506)>>(uint(v494)%32))&v485)), 16323968, 4)))
			v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v506)>>(uint(v500)%32))&v485)), 16320896, 4)))
			v530 = v477 ^ (v511 ^ v516 ^ v522 ^ v528)
			v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v530)>>(uint(v483)%32))&v485)), 16322944, 4)))
			v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530&v488<<(uint(v490)%32))), 16321920, 4)))
			v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v530)>>(uint(v494)%32))&v485)), 16323968, 4)))
			v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v530)>>(uint(v500)%32))&v485)), 16320896, 4)))
			v554 = v474 ^ (v535 ^ v540 ^ v546 ^ v552)
			v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v554)>>(uint(v483)%32))&v485)), 16322944, 4)))
			v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554&v488<<(uint(v490)%32))), 16321920, 4)))
			v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v554)>>(uint(v494)%32))&v485)), 16323968, 4)))
			v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v554)>>(uint(v500)%32))&v485)), 16320896, 4)))
			v577 = v559 ^ v564 ^ v570 ^ v576
			v578 = int32(16)
			v579 = v468 + v578
			v581 = v470 - v578
			if int32(15) < v581 {
				v466 = v577
				v468 = v579
				v470 = v581
				continue
			} else {
				break
			}
			break
		}
		v587 = v579
		v588 = base.I64_extend_i32_u(v577)
		v589 = v581
	} else {
		v587 = v457
		v588 = v458
		v589 = v461
	}
	if int32(8) <= v589 {
		v595 = base.I32_wrap_i64(v588)
		v597 = v587
		v599 = v353 - v587
		for {
			v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+int32(4))), 0, 4)))
			v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
			v605 = v604 ^ v595
			v606 = int32(6)
			v608 = int32(1020)
			v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v605)>>(uint(v606)%32))&v608)), 16322944, 4)))
			v611 = int32(255)
			v613 = int32(2)
			v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605&v611<<(uint(v613)%32))), 16321920, 4)))
			v617 = int32(14)
			v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v605)>>(uint(v617)%32))&v608)), 16323968, 4)))
			v623 = int32(22)
			v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v605)>>(uint(v623)%32))&v608)), 16320896, 4)))
			v629 = v603 ^ (v610 ^ v615 ^ v621 ^ v627)
			v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v629)>>(uint(v606)%32))&v608)), 16322944, 4)))
			v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629&v611<<(uint(v613)%32))), 16321920, 4)))
			v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v629)>>(uint(v617)%32))&v608)), 16323968, 4)))
			v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v629)>>(uint(v623)%32))&v608)), 16320896, 4)))
			v652 = v634 ^ v639 ^ v645 ^ v651
			v653 = int32(8)
			v654 = v597 + v653
			v656 = v599 - v653
			if int32(7) < v656 {
				v595 = v652
				v597 = v654
				v599 = v656
				continue
			} else {
				break
			}
			break
		}
		v662 = v654
		v663 = base.I64_extend_i32_u(v652)
	} else {
		v662 = v587
		v663 = v588
	}
	if v662 == v353 {
		v764 = v663
	} else {
		v669 = (v353 - v662) & int32(3)
		if v669 == int32(0) {
			v693 = v662
			v696 = v663
		} else {
			v672 = v662
			v675 = v663
			v676 = v669
			for {
				v678 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 1))))
				v685 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v678^v675&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
				v688 = v685 ^ int64(base.Ui64(v675)>>(uint(int64(8))%64))
				v689 = int32(1)
				v690 = v672 + v689
				v692 = v676 - v689
				if v692 != 0 {
					v672 = v690
					v675 = v688
					v676 = v692
					continue
				} else {
					break
				}
				break
			}
			v693 = v690
			v696 = v688
		}
		if base.Ui32(int32(-4)) < base.Ui32(v662-v353) {
			v764 = v696
		} else {
			v702 = v693
			v705 = v696
			for {
				v708 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))))
				v709 = int64(255)
				v713 = int32(2)
				v715 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v708^v705&v709)<<(uint(v713)%32))), 16320896, 4))))
				v716 = int64(8)
				v718 = v715 ^ int64(base.Ui64(v705)>>(uint(v716)%64))
				v723 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+int32(1))), 0, 1))))
				v730 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v723^v718&v709)<<(uint(v713)%32))), 16320896, 4))))
				v731 = int64(base.Ui64(v718)>>(uint(v716)%64)) ^ v730
				v736 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v713)), 0, 1))))
				v743 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v736^v731&v709)<<(uint(v713)%32))), 16320896, 4))))
				v744 = int64(base.Ui64(v731)>>(uint(v716)%64)) ^ v743
				v749 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+int32(3))), 0, 1))))
				v756 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v749^v744&v709)<<(uint(v713)%32))), 16320896, 4))))
				v757 = int64(base.Ui64(v744)>>(uint(v716)%64)) ^ v756
				v759 = v702 + int32(4)
				if v759 != v353 {
					v702 = v759
					v705 = v757
					continue
				} else {
					break
				}
				break
			}
			v764 = v757
		}
	}
	return base.I32_wrap_i64(v764) ^ int32(-1)
}
func F__ZL8strcmpcsRK25st_mysql_const_lex_stringS1_(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 108, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v5, v6, v7, v8, v9, int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v13 != int32(0))
	}
}
