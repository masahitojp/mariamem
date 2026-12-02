package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Gcalc_dyn_listC2ERKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l0 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v7
	return l0
}
func F__ZN14Gcalc_dyn_listD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = m.G0
	v11 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	return
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	goto L6
L5:
	;
	goto L3
L6:
	;
	F_my_free(m, v11)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v14 != 0 {
		v11 = v14
		goto L4
	} else {
		goto L12
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	goto L5
}
func F__ZN14Gcalc_function14check_functionER19Gcalc_scan_iterator(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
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
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v478 int32
	_ = v478
	var v491 int32
	_ = v491
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v509
L2:
	;
	v14 = l0 + int32(48)
	v16 = l0 + int32(52)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v506 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v503, int32(1), int32(0))
	mBase = m.M
	v509 = v506
	goto L1
L5:
	;
	v28 = F__ZN19Gcalc_scan_iterator4stepEv(m, l1)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(-1)
L10:
	;
	goto L11
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v35 == v36 {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	v43 = int32(0)
	v47 = v43
	v48 = v43
	goto L14
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v48)), 0, 4))) = int32(0)
	v63 = v47 + int32(1)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v63) < base.Ui32(v64) {
		v47 = v63
		v48 = v48 + int32(4)
		goto L14
	} else {
		goto L16
	}
L15:
	;
	if v64 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v68 = int32(0)
	v72 = v68
	v73 = v68
	goto L18
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v73)), 0, 4))) = int32(0)
	v88 = v72 + int32(1)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v88) < base.Ui32(v89) {
		v72 = v88
		v73 = v73 + int32(4)
		goto L18
	} else {
		goto L20
	}
L19:
	;
	goto L12
L20:
	;
	goto L19
L21:
	;
	v102 = v38
	goto L23
L22:
	;
	v102 = v35
	goto L23
L23:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	if v104 != v39 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v108 = v104
	v111 = v39
	goto L27
L25:
	;
	v142 = v39
	goto L26
L26:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 40, 4)))
	if v148 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v119 = int32(2)
	v120 = v118 << (uint(v119) % 32)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v121)), 0, 4)))
	if v123 == v119 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v142 = v135
	goto L26
L29:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v127 = v126 + v120
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v128 ^ int32(1)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v134 = v133
	goto L31
L30:
	;
	v134 = v108
	goto L31
L31:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	if v135 != v134 {
		v108 = v134
		v111 = v135
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v491 != 0 {
		goto L5
	} else {
		goto L113
	}
L34:
	;
	v207 = v102
	goto L48
L35:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v172 = int32(0)
	v174 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v171, v172, v172)
	mBase = m.M
	if v174 != int32(2) {
		v509 = v174
		goto L1
	} else {
		goto L43
	}
L36:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 44, 4)))
	if v151&int32(17) == int32(0) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 40, 4)))
	if v166 != 0 {
		goto L34
	} else {
		goto L41
	}
L39:
	;
	if v151 != int32(16) {
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v160<<(uint(int32(2))%32))), 0, 4))) = int32(1)
	goto L35
L41:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 44, 4)))
	if v167 != int32(32) {
		goto L34
	} else {
		goto L42
	}
L42:
	;
	goto L35
L43:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v177 == int32(0) {
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v180 = int32(0)
	v185 = v180
	v187 = v180
	goto L45
L45:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+v187)), 0, 4))) = int32(0)
	v200 = v185 + int32(1)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v200) < base.Ui32(v201) {
		v185 = v200
		v187 = v187 + int32(4)
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L33
L47:
	;
	goto L46
L48:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 20, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 44, 4)))
	switch v217 - int32(2) {
	case 0, 14:
		v231 = v16
		goto L51
	default:
		goto L52
	}
L49:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v243 = int32(0)
	v245 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v242, v243, v243)
	mBase = m.M
	if v245 != int32(2) {
		v509 = v245
		goto L1
	} else {
		goto L57
	}
L50:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 40, 4)))
	if v241 != 0 {
		v207 = v241
		goto L48
	} else {
		goto L56
	}
L51:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v216<<(uint(int32(2))%32))), 0, 4))) = int32(1)
	goto L50
L52:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v221 = int32(2)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v216<<(uint(v221)%32))), 0, 4)))
	if v224 == v221 {
		v231 = v16
		goto L51
	} else {
		goto L53
	}
L53:
	;
	if v217 == int32(64) {
		v231 = v14
		goto L51
	} else {
		goto L54
	}
L54:
	;
	if v224 != int32(1) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	v231 = v14
	goto L51
L56:
	;
	goto L49
L57:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v250 == v251 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v253 = v248
	goto L60
L59:
	;
	v253 = v250
	goto L60
L60:
	;
	if v253 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v257 = v253
	goto L64
L62:
	;
	v297 = v251
	v299 = v250
	goto L63
L63:
	;
	if v297 == v299 {
		goto L33
	} else {
		goto L73
	}
L64:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 20, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 44, 4)))
	switch v267 - int32(2) {
	case 0, 14:
		v281 = v16
		goto L67
	default:
		goto L68
	}
L65:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v297 = v294
	v299 = v293
	goto L63
L66:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 40, 4)))
	if v291 != 0 {
		v257 = v291
		goto L64
	} else {
		goto L72
	}
L67:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+v266<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L66
L68:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v271 = int32(2)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v266<<(uint(v271)%32))), 0, 4)))
	if v274 == v271 {
		v281 = v16
		goto L67
	} else {
		goto L69
	}
L69:
	;
	if v267 == int32(64) {
		v281 = v14
		goto L67
	} else {
		goto L70
	}
L70:
	;
	if v274 != int32(1) {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v281 = v14
	goto L67
L72:
	;
	goto L65
L73:
	;
	v309 = v297
	v310 = v142
	v312 = v142
	goto L74
L74:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	if v309 != v318 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L33
L76:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v318 != v478 {
		v309 = v478
		v310 = v470
		v312 = v318
		goto L74
	} else {
		goto L112
	}
L77:
	;
	v323 = m.G0
	v325 = v323 - int32(32)
	m.G0 = v325
	v329 = int32(4)
	v331 = int32(12)
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v325+int32(16), v310+v329, v318+v331)
	mBase = m.M
	F__Z16gcalc_mul_coord1PjPKjS1_(m, v325, v310+v331, v318+v329)
	mBase = m.M
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 16, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	if v339 != v340 {
		v352 = v340
		v353 = v339
		goto L82
	} else {
		goto L83
	}
L78:
	;
	goto L79
L79:
	;
	if v310 != v318 {
		goto L93
	} else {
		goto L94
	}
L80:
	;
	if v366 == int32(0) {
		v470 = v310
		goto L76
	} else {
		goto L91
	}
L81:
	;
	m.G0 = v325 + int32(32)
	goto L80
L82:
	;
	if base.Ui32(v352) < base.Ui32(v353) {
		v366 = v339>>(uint(int32(31))%32) | int32(1)
		goto L81
	} else {
		goto L87
	}
L83:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 20, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	if v342 != v343 {
		v352 = v343
		v353 = v342
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 24, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	if v345 != v346 {
		v352 = v346
		v353 = v345
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 28, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4)))
	if v349 == v350 {
		v366 = int32(0)
		goto L81
	} else {
		goto L86
	}
L86:
	;
	v352 = v350
	v353 = v349
	goto L82
L87:
	;
	if int32(0) <= v340 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v363 = int32(-1)
	goto L90
L89:
	;
	v363 = int32(1)
	goto L90
L90:
	;
	v366 = v363
	goto L81
L91:
	;
	goto L79
L92:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v462 = int32(0)
	v464 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v461, v462, v462)
	mBase = m.M
	if v464 != int32(2) {
		v509 = v464
		goto L1
	} else {
		goto L111
	}
L93:
	;
	v375 = v310
	goto L96
L94:
	;
	goto L95
L95:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v445 = int32(0)
	v447 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v444, v445, v445)
	mBase = m.M
	if v447 != int32(2) {
		v509 = v447
		goto L1
	} else {
		goto L110
	}
L96:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 20, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 8, 4)))
	v386 = int32(2)
	v387 = v385 << (uint(v386) % 32)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+v388)), 0, 4)))
	if v390 == v386 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v407 = int32(0)
	v409 = F__ZN14Gcalc_function14count_internalEPKcjPS1_(m, l0, v406, v407, v407)
	mBase = m.M
	if v409 != int32(2) {
		v509 = v409
		goto L1
	} else {
		goto L103
	}
L98:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	if v404 != v318 {
		v375 = v404
		goto L96
	} else {
		goto L102
	}
L99:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+v387)), 0, 4))) = int32(1)
	goto L98
L100:
	;
	goto L101
L101:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v398 = v397 + v387
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v399 ^ int32(1)
	goto L98
L102:
	;
	goto L97
L103:
	;
	v415 = v310
	goto L104
L104:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 20, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 8, 4)))
	v425 = int32(2)
	v426 = v424 << (uint(v425) % 32)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426+v427)), 0, 4)))
	if v429 == v425 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L92
L106:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+v426)), 0, 4))) = int32(0)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v437 = v436 + v426
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4))) = v438 ^ int32(1)
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	if v442 != v318 {
		v415 = v442
		goto L104
	} else {
		goto L109
	}
L109:
	;
	goto L105
L110:
	;
	goto L92
L111:
	;
	v470 = v318
	goto L76
L112:
	;
	goto L75
L113:
	;
	goto L6
}
