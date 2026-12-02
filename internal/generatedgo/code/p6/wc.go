package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AesCbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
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
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v217 int32
	_ = v217
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v220, v220__h uint64
	_, _ = v220, v220__h
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v336 int32
	_ = v336
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v339, v339__h uint64
	_, _ = v339, v339__h
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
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
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v490 int32
	_ = v490
	var v491, v491__h uint64
	_, _ = v491, v491__h
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v526 int32
	_ = v526
	v22 = m.G0
	v24 = v22 - int32(16)
	m.G0 = v24
	v26 = int32(-173)
	if l0 == int32(0) {
		v526 = v26
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v24 + int32(16)
	return v526
L2:
	;
	if l1 == int32(0) {
		v526 = v26
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v526 = v26
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	if l3&int32(15) != 0 {
		v526 = v26
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v526 = int32(0)
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = int32(0)
	v40 = l0 + int32(251)
	v42 = l0 + int32(250)
	v44 = l0 + int32(249)
	v46 = l0 + int32(264)
	v50 = l0 + int32(248)
	v54 = l1
	v55 = l2
	v69 = int32(base.Ui32(l3) >> (uint(int32(4)) % 32))
	goto L9
L9:
	;
	v74 = int32(0)
	base.Simd_p_fx0(m, v55, v46)
	v78 = int32(-226)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v79) {
		v526 = v78
		goto L1
	} else {
		goto L11
	}
L10:
	;
	goto L7
L11:
	;
	v83 = int32(base.Ui32(v79) >> (uint(int32(1)) % 32))
	if v83 == int32(0) {
		v526 = v78
		goto L1
	} else {
		goto L12
	}
L12:
	;
	F_AesDecrypt_C(m, l0, v55, v54, v83, v24+int32(12))
	mBase = m.M
	if (v54|v50)&int32(3) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v490 = int32(0)
	base.Simd_p_fx0(m, v46, v50)
	v494 = int32(16)
	v499 = v69 - int32(1)
	if v499 != 0 {
		v54 = v54 + v494
		v55 = v55 + v494
		v69 = v499
		goto L9
	} else {
		goto L64
	}
L14:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v94 ^ v95
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v98 ^ v99
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v102 ^ v103
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v106 ^ v107
	goto L13
L15:
	;
	goto L16
L16:
	;
	if (v50^v54)&int32(3) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if l1&int32(3) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v311 = v50
	v312 = v54
	v314 = int32(16)
	goto L19
L19:
	;
	if base.Ui32(v314) < base.Ui32(int32(16)) {
		v350 = v311
		v351 = v312
		v353 = v314
		goto L50
	} else {
		goto L51
	}
L20:
	;
	v171 = v165 + int32(4)
	if base.Ui32(v171) < base.Ui32(v167) {
		goto L37
	} else {
		goto L38
	}
L21:
	;
	v164 = v54
	v165 = v50
	v166 = int32(16)
	v167 = v46
	goto L20
L22:
	;
	goto L23
L23:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v121 = v119 ^ v120
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v121)
	v124 = v54 + int32(1)
	if v124&int32(3) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v164 = v159
	v165 = v161
	v166 = v160
	v167 = v161 + int32(12)
	goto L20
L25:
	;
	v159 = v124
	v160 = int32(15)
	v161 = v44
	goto L24
L26:
	;
	goto L27
L27:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v132 = v130 ^ v131
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))) = uint8(v132)
	v135 = v54 + int32(2)
	if v135&int32(3) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v159 = v135
	v160 = int32(14)
	v161 = v42
	goto L24
L29:
	;
	goto L30
L30:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 1))))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v143 = v141 ^ v142
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 1))) = uint8(v143)
	v145 = int32(3)
	v146 = v54 + v145
	if v146&v145 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v159 = v146
	v160 = int32(13)
	v161 = v40
	goto L24
L32:
	;
	goto L33
L33:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 3, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v154 = v152 ^ v153
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 3, 1))) = uint8(v154)
	v159 = v54 + int32(4)
	v160 = int32(12)
	v161 = l0 + int32(252)
	goto L24
L34:
	;
	v305 = v166 & int32(3)
	if v305 == int32(0) {
		goto L13
	} else {
		goto L49
	}
L35:
	;
	v256 = v235
	v257 = v236
	goto L46
L36:
	;
	v235 = v165
	v236 = v164
	goto L35
L37:
	;
	v173 = v167
	goto L39
L38:
	;
	v173 = v171
	goto L39
L39:
	;
	v174 = v165 ^ int32(-1) + v173
	if base.Ui32(v174) < base.Ui32(int32(28)) {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v178 = v174 & int32(-4)
	if base.B2i32(base.Ui32(v164) < base.Ui32(v171+v178))&base.B2i32(base.Ui32(v165) < base.Ui32(v164+v178+int32(4))) != 0 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v186 = int32(2)
	v189 = int32(base.Ui32(v174)>>(uint(v186)%32)) + int32(1)
	v191 = v189 & int32(2147483644)
	v193 = v191 << (uint(v186) % 32)
	v194 = v165 + v193
	v195 = v193 + v164
	v201 = v164
	v203 = v165
	v206 = v191
	goto L42
L42:
	;
	v217 = int32(0)
	base.Simd_p_fx40(m, v201, v203)
	v224 = int32(16)
	v229 = v206 - int32(4)
	if v229 != 0 {
		v201 = v201 + v224
		v203 = v203 + v224
		v206 = v229
		goto L42
	} else {
		goto L44
	}
L43:
	;
	if v191 == v189 {
		v286 = v194
		v287 = v195
		goto L34
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	v235 = v194
	v236 = v195
	goto L35
L46:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4))) = v274 ^ v275
	v278 = int32(4)
	v279 = v257 + v278
	v281 = v256 + v278
	if base.Ui32(v281) < base.Ui32(v167) {
		v256 = v281
		v257 = v279
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v286 = v281
	v287 = v279
	goto L34
L48:
	;
	goto L47
L49:
	;
	v311 = v286
	v312 = v287
	v314 = v305
	goto L19
L50:
	;
	v357 = v353 & int32(3)
	if v357 != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	if base.B2i32(base.Ui32(v311) < base.Ui32(v312+v314))&base.B2i32(base.Ui32(v312) < base.Ui32(v311+v314)) != 0 {
		v350 = v311
		v351 = v312
		v353 = v314
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v336 = int32(0)
	base.Simd_p_fx40(m, v312, v311)
	v344 = v314 & int32(16)
	if v314 == v344 {
		goto L13
	} else {
		goto L53
	}
L53:
	;
	v350 = v311 + v344
	v351 = v312 + v344
	v353 = v314 & int32(3)
	goto L50
L54:
	;
	v363 = v350
	v364 = v351
	v365 = v357
	goto L57
L55:
	;
	v394 = v350
	v395 = v351
	v397 = v353
	goto L56
L56:
	;
	if base.Ui32(v353-int32(1)) < base.Ui32(int32(3)) {
		goto L13
	} else {
		goto L60
	}
L57:
	;
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v383 = v381 ^ v382
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v383)
	v385 = int32(1)
	v386 = v364 + v385
	v388 = v363 + v385
	v390 = v365 - v385
	if v390 != 0 {
		v363 = v388
		v364 = v386
		v365 = v390
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v394 = v388
	v395 = v386
	v397 = v353 & int32(28)
	goto L56
L59:
	;
	goto L58
L60:
	;
	v417 = v394
	v418 = v395
	v420 = v397
	goto L61
L61:
	;
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 1))))
	v437 = v435 ^ v436
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))) = uint8(v437)
	v439 = int32(1)
	v440 = v418 + v439
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 1))))
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v439)), 0, 1))))
	v445 = v441 ^ v444
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 1))) = uint8(v445)
	v447 = int32(2)
	v448 = v418 + v447
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v447)), 0, 1))))
	v453 = v449 ^ v452
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))) = uint8(v453)
	v455 = int32(3)
	v456 = v418 + v455
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))))
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v455)), 0, 1))))
	v461 = v457 ^ v460
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))) = uint8(v461)
	v463 = int32(4)
	v468 = v420 - v463
	if v468 != 0 {
		v417 = v417 + v463
		v418 = v418 + v463
		v420 = v468
		goto L61
	} else {
		goto L63
	}
L62:
	;
	goto L13
L63:
	;
	goto L62
L64:
	;
	goto L10
}
func F_wc_AesEcbEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v52 int32
	_ = v52
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v52 = v11
	} else {
		if l1 == int32(0) {
			v52 = v11
		} else {
			if l2 == int32(0) {
				v52 = v11
			} else {
				if l3&int32(15) != 0 {
					v52 = int32(-279)
				} else {
					v21 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v21
					if l3 != 0 {
						v28 = v21
						for {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
							F_AesEncrypt_C(m, l0, l2+v28, l1+v28, int32(base.Ui32(v32)>>(uint(int32(1))%32)), v9+int32(12))
							mBase = m.M
							v39 = v28 + int32(16)
							if base.Ui32(v39) < base.Ui32(l3) {
								v28 = v39
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v52 = int32(0)
				}
			}
		}
	}
	m.G0 = v9 + int32(16)
	return v52
}
func F_wc_AesGetKeySize(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v4 = int32(-173)
	if l0 == int32(0) {
		v27 = v4
	} else {
		if l1 == int32(0) {
			v27 = v4
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
			v11 = v9 - int32(10)
			if base.Ui32(int32(4)) < base.Ui32(v11) {
				v23 = v4
				v24 = int32(0)
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11<<(uint(int32(2))%32)+int32(15937512))), 0, 4)))
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(15937504))), 0, 1))))
				v23 = v19
				v24 = v22
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
			v27 = v23
		}
	}
	return v27
}
func F_wc_Chacha_Process(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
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
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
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
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v384, v384__h uint64
	_, _ = v384, v384__h
	var v386, v386__h uint64
	_, _ = v386, v386__h
	var v387, v387__h uint64
	_, _ = v387, v387__h
	var v390 int32
	_ = v390
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530, v530__h uint64
	_, _ = v530, v530__h
	var v532, v532__h uint64
	_, _ = v532, v532__h
	var v533, v533__h uint64
	_, _ = v533, v533__h
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v691 int32
	_ = v691
	var v705 int32
	_ = v705
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727, v727__h uint64
	_, _ = v727, v727__h
	var v729, v729__h uint64
	_, _ = v729, v729__h
	var v730, v730__h uint64
	_, _ = v730, v730__h
	var v733 int32
	_ = v733
	var v740 int32
	_ = v740
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v762 int32
	_ = v762
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v804 int32
	_ = v804
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v871 int32
	_ = v871
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v967 int64
	_ = v967
	var v969 int64
	_ = v969
	var v971 int64
	_ = v971
	var v973 int64
	_ = v973
	var v975 int64
	_ = v975
	var v977 int64
	_ = v977
	var v979 int64
	_ = v979
	var v981 int64
	_ = v981
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1188 int32
	_ = v1188
	var v1191 int32
	_ = v1191
	var v1194 int32
	_ = v1194
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1239 int32
	_ = v1239
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1289 int32
	_ = v1289
	var v1292 int32
	_ = v1292
	var v1293, v1293__h uint64
	_, _ = v1293, v1293__h
	var v1295, v1295__h uint64
	_, _ = v1295, v1295__h
	var v1296, v1296__h uint64
	_, _ = v1296, v1296__h
	var v1299 int32
	_ = v1299
	var v1302, v1302__h uint64
	_, _ = v1302, v1302__h
	var v1306, v1306__h uint64
	_, _ = v1306, v1306__h
	var v1307, v1307__h uint64
	_, _ = v1307, v1307__h
	var v1310 int32
	_ = v1310
	var v1313, v1313__h uint64
	_, _ = v1313, v1313__h
	var v1317, v1317__h uint64
	_, _ = v1317, v1317__h
	var v1318, v1318__h uint64
	_, _ = v1318, v1318__h
	var v1321 int32
	_ = v1321
	var v1324, v1324__h uint64
	_, _ = v1324, v1324__h
	var v1328, v1328__h uint64
	_, _ = v1328, v1328__h
	var v1329, v1329__h uint64
	_, _ = v1329, v1329__h
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1418 int32
	_ = v1418
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1468 int64
	_ = v1468
	var v1470 int64
	_ = v1470
	var v1472 int64
	_ = v1472
	var v1474 int64
	_ = v1474
	var v1476 int64
	_ = v1476
	var v1478 int64
	_ = v1478
	var v1480 int64
	_ = v1480
	var v1482 int64
	_ = v1482
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1499 int32
	_ = v1499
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
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1531 int32
	_ = v1531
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
	var v1543 int32
	_ = v1543
	var v1544 int32
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1583 int32
	_ = v1583
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1619 int32
	_ = v1619
	var v1620 int32
	_ = v1620
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1635 int32
	_ = v1635
	var v1636 int32
	_ = v1636
	var v1639 int32
	_ = v1639
	var v1642 int32
	_ = v1642
	var v1643 int32
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1658 int32
	_ = v1658
	var v1660 int32
	_ = v1660
	var v1677 int32
	_ = v1677
	var v1680 int32
	_ = v1680
	var v1683 int32
	_ = v1683
	var v1686 int32
	_ = v1686
	var v1689 int32
	_ = v1689
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1704 int32
	_ = v1704
	var v1707 int32
	_ = v1707
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1716 int32
	_ = v1716
	var v1719 int32
	_ = v1719
	var v1722 int32
	_ = v1722
	var v1734 int32
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1748 int32
	_ = v1748
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1776 int32
	_ = v1776
	var v1777, v1777__h uint64
	_, _ = v1777, v1777__h
	var v1779, v1779__h uint64
	_, _ = v1779, v1779__h
	var v1780, v1780__h uint64
	_, _ = v1780, v1780__h
	var v1783 int32
	_ = v1783
	var v1790 int32
	_ = v1790
	var v1799 int32
	_ = v1799
	var v1800 int32
	_ = v1800
	var v1803 int32
	_ = v1803
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1820 int32
	_ = v1820
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1830 int32
	_ = v1830
	var v1831 int32
	_ = v1831
	var v1833 int32
	_ = v1833
	var v1835 int32
	_ = v1835
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1848 int32
	_ = v1848
	var v1855 int32
	_ = v1855
	var v1865 int32
	_ = v1865
	var v1866 int32
	_ = v1866
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1886 int32
	_ = v1886
	var v1892 int32
	_ = v1892
	var v1897 int32
	_ = v1897
	var v1898 int32
	_ = v1898
	var v1901 int32
	_ = v1901
	var v1907 int32
	_ = v1907
	var v1908, v1908__h uint64
	_, _ = v1908, v1908__h
	var v1910, v1910__h uint64
	_, _ = v1910, v1910__h
	var v1911, v1911__h uint64
	_, _ = v1911, v1911__h
	var v1914 int32
	_ = v1914
	var v1921 int32
	_ = v1921
	var v1924 int32
	_ = v1924
	var v1927 int32
	_ = v1927
	var v1928 int32
	_ = v1928
	var v1929 int32
	_ = v1929
	var v1943 int32
	_ = v1943
	var v1950 int32
	_ = v1950
	var v1951 int32
	_ = v1951
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1963 int32
	_ = v1963
	var v1964 int32
	_ = v1964
	var v1965 int32
	_ = v1965
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1970 int32
	_ = v1970
	var v1972 int32
	_ = v1972
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v1981 int32
	_ = v1981
	var v1995 int32
	_ = v1995
	var v1998 int32
	_ = v1998
	var v1999 int32
	_ = v1999
	var v2000 int32
	_ = v2000
	var v2011 int32
	_ = v2011
	var v2012 int32
	_ = v2012
	var v2013 int32
	_ = v2013
	var v2015 int32
	_ = v2015
	var v2019 int32
	_ = v2019
	var v2022 int32
	_ = v2022
	var v2023 int32
	_ = v2023
	var v2025 int32
	_ = v2025
	var v2029 int32
	_ = v2029
	var v2032 int32
	_ = v2032
	var v2033 int32
	_ = v2033
	var v2035 int32
	_ = v2035
	var v2039 int32
	_ = v2039
	var v2042 int32
	_ = v2042
	var v2043 int32
	_ = v2043
	var v2045 int32
	_ = v2045
	var v2052 int32
	_ = v2052
	var v2096 int32
	_ = v2096
	v18 = m.G0
	v20 = v18 + int32(-64)
	m.G0 = v20
	v22 = int32(-173)
	if l1 == int32(0) {
		v2096 = v22
	} else {
		if l0 == int32(0) {
			v2096 = v22
		} else {
			if l2 == int32(0) {
				v2096 = v22
			} else {
				if l3 == int32(0) {
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					if v31 != 0 {
						if base.Ui32(v31) <= base.Ui32(l3) {
							v35 = int32(-1)
						} else {
							v35 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v35
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 8))) = v67
						v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 8))) = v69
						v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8))) = v71
						v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v73
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8))) = v75
						v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 8))) = v77
						v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v79
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v81
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v102 = base.I32_wrap_i64(v71)
						v103 = base.I32_wrap_i64(v79)
						v104 = v93
						v105 = v97
						v106 = base.I32_wrap_i64(v67)
						v107 = base.I32_wrap_i64(v73)
						v108 = base.I32_wrap_i64(v75)
						v109 = base.I32_wrap_i64(v77)
						v110 = base.I32_wrap_i64(v81)
						v111 = v91
						v112 = v92
						v113 = v96
						v114 = v98
						v115 = base.I32_wrap_i64(v69)
						v116 = v94
						v117 = v95
						v118 = int32(-20)
						for {
							v130 = v104 + v116
							v132 = int32(16)
							v133 = base.I32_rotl(v112^v130, v132)
							v134 = v111 + v133
							v136 = int32(12)
							v137 = base.I32_rotl(v134^v104, v136)
							v138 = v137 + v130
							v139 = v103 + v110
							v142 = base.I32_rotl(v109^v139, v132)
							v143 = v108 + v142
							v146 = base.I32_rotl(v143^v103, v136)
							v147 = v146 + v139
							v149 = int32(8)
							v150 = base.I32_rotl(v147^v142, v149)
							v151 = v150 + v143
							v153 = int32(7)
							v154 = base.I32_rotl(v151^v146, v153)
							v155 = v138 + v154
							v156 = v102 + v107
							v159 = base.I32_rotl(v115^v156, v132)
							v160 = v106 + v159
							v163 = base.I32_rotl(v160^v102, v136)
							v164 = v163 + v156
							v167 = base.I32_rotl(v164^v159, v149)
							v170 = base.I32_rotl(v155^v167, v132)
							v171 = v105 + v114
							v174 = base.I32_rotl(v113^v171, v132)
							v175 = v117 + v174
							v178 = base.I32_rotl(v175^v105, v136)
							v179 = v178 + v171
							v182 = base.I32_rotl(v179^v174, v149)
							v183 = v182 + v175
							v184 = v170 + v183
							v187 = base.I32_rotl(v184^v154, v136)
							v188 = v187 + v155
							v191 = base.I32_rotl(v188^v170, v149)
							v192 = v191 + v184
							v195 = base.I32_rotl(v192^v187, v153)
							v198 = base.I32_rotl(v133^v138, v149)
							v199 = v198 + v134
							v202 = base.I32_rotl(v199^v137, v153)
							v203 = v202 + v164
							v206 = base.I32_rotl(v203^v182, v132)
							v207 = v206 + v151
							v210 = base.I32_rotl(v207^v202, v136)
							v211 = v210 + v203
							v214 = base.I32_rotl(v211^v206, v149)
							v215 = v214 + v207
							v218 = base.I32_rotl(v215^v210, v153)
							v219 = v160 + v167
							v222 = base.I32_rotl(v219^v163, v153)
							v223 = v222 + v179
							v226 = base.I32_rotl(v223^v150, v132)
							v227 = v199 + v226
							v230 = base.I32_rotl(v227^v222, v136)
							v231 = v230 + v223
							v234 = base.I32_rotl(v231^v226, v149)
							v235 = v234 + v227
							v238 = base.I32_rotl(v235^v230, v153)
							v241 = base.I32_rotl(v178^v183, v153)
							v242 = v241 + v147
							v245 = base.I32_rotl(v198^v242, v132)
							v246 = v245 + v219
							v249 = base.I32_rotl(v246^v241, v136)
							v250 = v249 + v242
							v253 = base.I32_rotl(v250^v245, v149)
							v254 = v253 + v246
							v257 = base.I32_rotl(v254^v249, v153)
							v259 = v118 + int32(2)
							if v259 != 0 {
								v102 = v238
								v103 = v195
								v104 = v218
								v105 = v257
								v106 = v254
								v107 = v211
								v108 = v215
								v109 = v234
								v110 = v250
								v111 = v235
								v112 = v253
								v113 = v214
								v114 = v231
								v115 = v191
								v116 = v188
								v117 = v192
								v118 = v259
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v234
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v195
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v250
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v215
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v214
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v257
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v231
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v192
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v191
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v238
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v211
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v254
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v253
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v218
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v188
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v235
						v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v276 + v250
						v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v279 + v231
						v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v282 + v211
						v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v285 + v188
						v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v288 + v195
						v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v291 + v257
						v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v294 + v238
						v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v297 + v218
						v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v300 + v215
						v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v303 + v192
						v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v306 + v254
						v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v309 + v235
						v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v312 + v234
						v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v315 + v214
						v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v318 + v191
						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v321 + v253
						v328 = v31&v38 | l3&(v37^int32(-1))
						v331 = v20 - v31 - int32(-64)
						if (v331|(l1|l2))&int32(3) == int32(0) {
							if base.Ui32(v328) < base.Ui32(int32(4)) {
								v662 = l1
								v663 = l2
								v666 = v331
							} else {
								v344 = l2 + v328&int32(-4)
								v346 = l2 + int32(4)
								if base.Ui32(v346) < base.Ui32(v344) {
									v348 = v344
								} else {
									v348 = v346
								}
								v349 = l2 ^ int32(-1) + v348
								if base.Ui32(v349) < base.Ui32(int32(12)) {
									v617 = l1
									v618 = l2
									v621 = v331
									v634 = v617
									v635 = v618
									v638 = v621
									for {
										v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4)))
										v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = v644 ^ v645
										v648 = int32(4)
										v649 = v634 + v648
										v651 = v638 + v648
										v653 = v635 + v648
										if base.Ui32(v653) < base.Ui32(v344) {
											v634 = v649
											v635 = v653
											v638 = v651
											continue
										} else {
											break
										}
										break
									}
									v662 = v649
									v663 = v653
									v666 = v651
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(l2-l1) {
										v617 = l1
										v618 = l2
										v621 = v331
										v634 = v617
										v635 = v618
										v638 = v621
										for {
											v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4)))
											v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = v644 ^ v645
											v648 = int32(4)
											v649 = v634 + v648
											v651 = v638 + v648
											v653 = v635 + v648
											if base.Ui32(v653) < base.Ui32(v344) {
												v634 = v649
												v635 = v653
												v638 = v651
												continue
											} else {
												break
											}
											break
										}
										v662 = v649
										v663 = v653
										v666 = v651
									} else {
										v355 = int32(2)
										v358 = int32(base.Ui32(v349)>>(uint(v355)%32)) + int32(1)
										v360 = v358 & int32(2147483644)
										v362 = v360 << (uint(v355) % 32)
										v363 = l2 + v362
										v364 = v362 + v331
										v365 = l1 + v362
										v370 = l1
										v371 = v331
										v372 = l2
										v376 = v360
										for {
											v383 = int32(0)
											base.Simd_p_fx230(m, v371, v372, v370)
											v390 = int32(16)
											v397 = v376 - int32(4)
											if v397 != 0 {
												v370 = v370 + v390
												v371 = v371 + v390
												v372 = v372 + v390
												v376 = v397
												continue
											} else {
												break
											}
											break
										}
										if v360 == v358 {
											v662 = v365
											v663 = v363
											v666 = v364
										} else {
											v617 = v365
											v618 = v363
											v621 = v364
											v634 = v617
											v635 = v618
											v638 = v621
											for {
												v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4)))
												v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = v644 ^ v645
												v648 = int32(4)
												v649 = v634 + v648
												v651 = v638 + v648
												v653 = v635 + v648
												if base.Ui32(v653) < base.Ui32(v344) {
													v634 = v649
													v635 = v653
													v638 = v651
													continue
												} else {
													break
												}
												break
											}
											v662 = v649
											v663 = v653
											v666 = v651
										}
									}
								}
							}
							v681 = v662
							v682 = v663
							v685 = v666
							v691 = v328 & int32(3)
						} else {
							v399 = int32(3)
							v400 = l2 & v399
							if v400 != l1&v399 {
								v681 = l1
								v682 = l2
								v685 = v331
								v691 = v328
							} else {
								v405 = v331 & int32(3)
								if v400 != v405 {
									v681 = l1
									v682 = l2
									v685 = v331
									v691 = v328
								} else {
									if v405 == int32(0) {
										v477 = l2
										v478 = l1
										v479 = v331
										v480 = v328
									} else {
										if v328 == int32(0) {
											v477 = l2
											v478 = l1
											v479 = v331
											v480 = v328
										} else {
											v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
											v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
											v413 = v411 ^ v412
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v413)
											v415 = int32(1)
											v416 = v328 - v415
											v418 = l1 + v415
											v420 = v331 + v415
											v422 = l2 + v415
											if v422&int32(3) == int32(0) {
												v477 = v422
												v478 = v418
												v479 = v420
												v480 = v416
											} else {
												if v416 == int32(0) {
													v477 = v422
													v478 = v418
													v479 = v420
													v480 = v416
												} else {
													v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 1, 1))))
													v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
													v431 = v429 ^ v430
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v431)
													v433 = int32(2)
													v434 = v328 - v433
													v436 = l1 + v433
													v438 = v331 + v433
													v440 = l2 + v433
													if v440&int32(3) == int32(0) {
														v477 = v440
														v478 = v436
														v479 = v438
														v480 = v434
													} else {
														if v434 == int32(0) {
															v477 = v440
															v478 = v436
															v479 = v438
															v480 = v434
														} else {
															v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 2, 1))))
															v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
															v449 = v447 ^ v448
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v449)
															v451 = int32(3)
															v452 = v328 - v451
															v454 = l1 + v451
															v456 = v331 + v451
															v458 = l2 + v451
															if v458&v451 == int32(0) {
																v477 = v458
																v478 = v454
																v479 = v456
																v480 = v452
															} else {
																if v452 == int32(0) {
																	v477 = v458
																	v478 = v454
																	v479 = v456
																	v480 = v452
																} else {
																	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 3, 1))))
																	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
																	v467 = v465 ^ v466
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v467)
																	v469 = int32(4)
																	v477 = l2 + v469
																	v478 = l1 + v469
																	v479 = v331 + v469
																	v480 = v328 - v469
																}
															}
														}
													}
												}
											}
										}
									}
									if base.Ui32(v480) < base.Ui32(int32(4)) {
										v597 = v478
										v598 = v477
										v601 = v479
									} else {
										v487 = v477 + v480&int32(-4)
										v489 = v477 + int32(4)
										if base.Ui32(v489) < base.Ui32(v487) {
											v491 = v487
										} else {
											v491 = v489
										}
										v492 = v477 ^ int32(-1) + v491
										if base.Ui32(v492) < base.Ui32(int32(28)) {
											v552 = v478
											v553 = v477
											v556 = v479
											v569 = v552
											v570 = v553
											v573 = v556
											for {
												v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
												v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = v579 ^ v580
												v583 = int32(4)
												v584 = v569 + v583
												v586 = v573 + v583
												v588 = v570 + v583
												if base.Ui32(v588) < base.Ui32(v487) {
													v569 = v584
													v570 = v588
													v573 = v586
													continue
												} else {
													break
												}
												break
											}
											v597 = v584
											v598 = v588
											v601 = v586
										} else {
											if base.Ui32(int32(-16)) < base.Ui32(v477-v478) {
												v552 = v478
												v553 = v477
												v556 = v479
												v569 = v552
												v570 = v553
												v573 = v556
												for {
													v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
													v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = v579 ^ v580
													v583 = int32(4)
													v584 = v569 + v583
													v586 = v573 + v583
													v588 = v570 + v583
													if base.Ui32(v588) < base.Ui32(v487) {
														v569 = v584
														v570 = v588
														v573 = v586
														continue
													} else {
														break
													}
													break
												}
												v597 = v584
												v598 = v588
												v601 = v586
											} else {
												if base.Ui32(int32(-16)) < base.Ui32(v479-v478) {
													v552 = v478
													v553 = v477
													v556 = v479
													v569 = v552
													v570 = v553
													v573 = v556
													for {
														v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
														v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = v579 ^ v580
														v583 = int32(4)
														v584 = v569 + v583
														v586 = v573 + v583
														v588 = v570 + v583
														if base.Ui32(v588) < base.Ui32(v487) {
															v569 = v584
															v570 = v588
															v573 = v586
															continue
														} else {
															break
														}
														break
													}
													v597 = v584
													v598 = v588
													v601 = v586
												} else {
													v501 = int32(2)
													v504 = int32(base.Ui32(v492)>>(uint(v501)%32)) + int32(1)
													v506 = v504 & int32(2147483644)
													v508 = v506 << (uint(v501) % 32)
													v509 = v477 + v508
													v510 = v508 + v479
													v511 = v478 + v508
													v516 = v477
													v518 = v478
													v522 = v479
													v526 = v506
													for {
														v529 = int32(0)
														base.Simd_p_fx230(m, v522, v516, v518)
														v536 = int32(16)
														v543 = v526 - int32(4)
														if v543 != 0 {
															v516 = v516 + v536
															v518 = v518 + v536
															v522 = v522 + v536
															v526 = v543
															continue
														} else {
															break
														}
														break
													}
													if v506 == v504 {
														v597 = v511
														v598 = v509
														v601 = v510
													} else {
														v552 = v511
														v553 = v509
														v556 = v510
														v569 = v552
														v570 = v553
														v573 = v556
														for {
															v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
															v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = v579 ^ v580
															v583 = int32(4)
															v584 = v569 + v583
															v586 = v573 + v583
															v588 = v570 + v583
															if base.Ui32(v588) < base.Ui32(v487) {
																v569 = v584
																v570 = v588
																v573 = v586
																continue
															} else {
																break
															}
															break
														}
														v597 = v584
														v598 = v588
														v601 = v586
													}
												}
											}
										}
									}
									v681 = v597
									v682 = v598
									v685 = v601
									v691 = v480 & int32(3)
								}
							}
						}
						if v691 == int32(0) {
						} else {
							if base.Ui32(v691) < base.Ui32(int32(16)) {
								v746 = v682
								v747 = v685
								v748 = v681
								v752 = v691
								v762 = v752 & int32(3)
								if v762 != 0 {
									v769 = v746
									v770 = v747
									v771 = v748
									v772 = v762
									for {
										v782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))))
										v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))))
										v784 = v782 ^ v783
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v784)
										v786 = int32(1)
										v787 = v771 + v786
										v789 = v770 + v786
										v791 = v769 + v786
										v793 = v772 - v786
										if v793 != 0 {
											v769 = v791
											v770 = v789
											v771 = v787
											v772 = v793
											continue
										} else {
											break
										}
										break
									}
									v798 = v791
									v799 = v789
									v800 = v787
									v804 = v752 & int32(-4)
								} else {
									v798 = v746
									v799 = v747
									v800 = v748
									v804 = v752
								}
								if base.Ui32(v752-int32(1)) < base.Ui32(int32(3)) {
								} else {
									v817 = v798
									v818 = v799
									v819 = v800
									v823 = v804
									for {
										v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 1))))
										v831 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 0, 1))))
										v832 = v830 ^ v831
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 1))) = uint8(v832)
										v834 = int32(1)
										v838 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v834)), 0, 1))))
										v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v834)), 0, 1))))
										v842 = v838 ^ v841
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v834)), 0, 1))) = uint8(v842)
										v844 = int32(2)
										v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v844)), 0, 1))))
										v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v844)), 0, 1))))
										v852 = v848 ^ v851
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v844)), 0, 1))) = uint8(v852)
										v854 = int32(3)
										v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v854)), 0, 1))))
										v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v854)), 0, 1))))
										v862 = v858 ^ v861
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v854)), 0, 1))) = uint8(v862)
										v864 = int32(4)
										v871 = v823 - v864
										if v871 != 0 {
											v817 = v817 + v864
											v818 = v818 + v864
											v819 = v819 + v864
											v823 = v871
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if base.Ui32(int32(-16)) < base.Ui32(v682-v681) {
									v746 = v682
									v747 = v685
									v748 = v681
									v752 = v691
									v762 = v752 & int32(3)
									if v762 != 0 {
										v769 = v746
										v770 = v747
										v771 = v748
										v772 = v762
										for {
											v782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))))
											v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))))
											v784 = v782 ^ v783
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v784)
											v786 = int32(1)
											v787 = v771 + v786
											v789 = v770 + v786
											v791 = v769 + v786
											v793 = v772 - v786
											if v793 != 0 {
												v769 = v791
												v770 = v789
												v771 = v787
												v772 = v793
												continue
											} else {
												break
											}
											break
										}
										v798 = v791
										v799 = v789
										v800 = v787
										v804 = v752 & int32(-4)
									} else {
										v798 = v746
										v799 = v747
										v800 = v748
										v804 = v752
									}
									if base.Ui32(v752-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v817 = v798
										v818 = v799
										v819 = v800
										v823 = v804
										for {
											v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 1))))
											v831 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 0, 1))))
											v832 = v830 ^ v831
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 1))) = uint8(v832)
											v834 = int32(1)
											v838 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v834)), 0, 1))))
											v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v834)), 0, 1))))
											v842 = v838 ^ v841
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v834)), 0, 1))) = uint8(v842)
											v844 = int32(2)
											v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v844)), 0, 1))))
											v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v844)), 0, 1))))
											v852 = v848 ^ v851
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v844)), 0, 1))) = uint8(v852)
											v854 = int32(3)
											v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v854)), 0, 1))))
											v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v854)), 0, 1))))
											v862 = v858 ^ v861
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v854)), 0, 1))) = uint8(v862)
											v864 = int32(4)
											v871 = v823 - v864
											if v871 != 0 {
												v817 = v817 + v864
												v818 = v818 + v864
												v819 = v819 + v864
												v823 = v871
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v685-v681) {
										v746 = v682
										v747 = v685
										v748 = v681
										v752 = v691
										v762 = v752 & int32(3)
										if v762 != 0 {
											v769 = v746
											v770 = v747
											v771 = v748
											v772 = v762
											for {
												v782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))))
												v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))))
												v784 = v782 ^ v783
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v784)
												v786 = int32(1)
												v787 = v771 + v786
												v789 = v770 + v786
												v791 = v769 + v786
												v793 = v772 - v786
												if v793 != 0 {
													v769 = v791
													v770 = v789
													v771 = v787
													v772 = v793
													continue
												} else {
													break
												}
												break
											}
											v798 = v791
											v799 = v789
											v800 = v787
											v804 = v752 & int32(-4)
										} else {
											v798 = v746
											v799 = v747
											v800 = v748
											v804 = v752
										}
										if base.Ui32(v752-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v817 = v798
											v818 = v799
											v819 = v800
											v823 = v804
											for {
												v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 1))))
												v831 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 0, 1))))
												v832 = v830 ^ v831
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 1))) = uint8(v832)
												v834 = int32(1)
												v838 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v834)), 0, 1))))
												v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v834)), 0, 1))))
												v842 = v838 ^ v841
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v834)), 0, 1))) = uint8(v842)
												v844 = int32(2)
												v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v844)), 0, 1))))
												v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v844)), 0, 1))))
												v852 = v848 ^ v851
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v844)), 0, 1))) = uint8(v852)
												v854 = int32(3)
												v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v854)), 0, 1))))
												v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v854)), 0, 1))))
												v862 = v858 ^ v861
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v854)), 0, 1))) = uint8(v862)
												v864 = int32(4)
												v871 = v823 - v864
												if v871 != 0 {
													v817 = v817 + v864
													v818 = v818 + v864
													v819 = v819 + v864
													v823 = v871
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v705 = v691 & int32(-16)
										v716 = v681
										v717 = v682
										v720 = v685
										v723 = v705
										for {
											v726 = int32(0)
											base.Simd_p_fx230(m, v720, v717, v716)
											v733 = int32(16)
											v740 = v723 - v733
											if v740 != 0 {
												v716 = v716 + v733
												v717 = v717 + v733
												v720 = v720 + v733
												v723 = v740
												continue
											} else {
												break
											}
											break
										}
										if v691 == v705 {
										} else {
											v746 = v682 + v705
											v747 = v685 + v705
											v748 = v681 + v705
											v752 = v691 & int32(15)
											v762 = v752 & int32(3)
											if v762 != 0 {
												v769 = v746
												v770 = v747
												v771 = v748
												v772 = v762
												for {
													v782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))))
													v783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 0, 1))))
													v784 = v782 ^ v783
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v784)
													v786 = int32(1)
													v787 = v771 + v786
													v789 = v770 + v786
													v791 = v769 + v786
													v793 = v772 - v786
													if v793 != 0 {
														v769 = v791
														v770 = v789
														v771 = v787
														v772 = v793
														continue
													} else {
														break
													}
													break
												}
												v798 = v791
												v799 = v789
												v800 = v787
												v804 = v752 & int32(-4)
											} else {
												v798 = v746
												v799 = v747
												v800 = v748
												v804 = v752
											}
											if base.Ui32(v752-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v817 = v798
												v818 = v799
												v819 = v800
												v823 = v804
												for {
													v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 1))))
													v831 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 0, 1))))
													v832 = v830 ^ v831
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 1))) = uint8(v832)
													v834 = int32(1)
													v838 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v834)), 0, 1))))
													v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v834)), 0, 1))))
													v842 = v838 ^ v841
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v834)), 0, 1))) = uint8(v842)
													v844 = int32(2)
													v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v844)), 0, 1))))
													v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v844)), 0, 1))))
													v852 = v848 ^ v851
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v844)), 0, 1))) = uint8(v852)
													v854 = int32(3)
													v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818+v854)), 0, 1))))
													v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v854)), 0, 1))))
													v862 = v858 ^ v861
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819+v854)), 0, 1))) = uint8(v862)
													v864 = int32(4)
													v871 = v823 - v864
													if v871 != 0 {
														v817 = v817 + v864
														v818 = v818 + v864
														v819 = v819 + v864
														v823 = v871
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
						v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v889 - v328
						if v889 == v328 {
							v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v893 + int32(1)
						} else {
						}
						v901 = l1 + v328
						v902 = l2 + v328
						v903 = l3 - v328
					} else {
						v901 = l1
						v902 = l2
						v903 = l3
					}
					if base.Ui32(int32(64)) <= base.Ui32(v903) {
						v923 = v901
						v924 = v902
						v925 = v903
						for {
							v967 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 8))) = v967
							v969 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 8))) = v969
							v971 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8))) = v971
							v973 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v973
							v975 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8))) = v975
							v977 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 8))) = v977
							v979 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v979
							v981 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v981
							v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
							v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
							v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
							v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
							v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
							v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
							v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
							v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
							v1002 = base.I32_wrap_i64(v971)
							v1003 = base.I32_wrap_i64(v979)
							v1004 = v993
							v1005 = v997
							v1006 = base.I32_wrap_i64(v967)
							v1007 = base.I32_wrap_i64(v973)
							v1008 = base.I32_wrap_i64(v975)
							v1009 = base.I32_wrap_i64(v977)
							v1010 = base.I32_wrap_i64(v981)
							v1011 = v991
							v1012 = v992
							v1013 = v996
							v1014 = v998
							v1015 = base.I32_wrap_i64(v969)
							v1016 = v994
							v1017 = v995
							v1018 = int32(-20)
							for {
								v1030 = v1004 + v1016
								v1032 = int32(16)
								v1033 = base.I32_rotl(v1012^v1030, v1032)
								v1034 = v1011 + v1033
								v1036 = int32(12)
								v1037 = base.I32_rotl(v1034^v1004, v1036)
								v1038 = v1037 + v1030
								v1039 = v1003 + v1010
								v1042 = base.I32_rotl(v1009^v1039, v1032)
								v1043 = v1008 + v1042
								v1046 = base.I32_rotl(v1043^v1003, v1036)
								v1047 = v1046 + v1039
								v1049 = int32(8)
								v1050 = base.I32_rotl(v1047^v1042, v1049)
								v1051 = v1050 + v1043
								v1053 = int32(7)
								v1054 = base.I32_rotl(v1051^v1046, v1053)
								v1055 = v1038 + v1054
								v1056 = v1002 + v1007
								v1059 = base.I32_rotl(v1015^v1056, v1032)
								v1060 = v1006 + v1059
								v1063 = base.I32_rotl(v1060^v1002, v1036)
								v1064 = v1063 + v1056
								v1067 = base.I32_rotl(v1064^v1059, v1049)
								v1070 = base.I32_rotl(v1055^v1067, v1032)
								v1071 = v1005 + v1014
								v1074 = base.I32_rotl(v1013^v1071, v1032)
								v1075 = v1017 + v1074
								v1078 = base.I32_rotl(v1075^v1005, v1036)
								v1079 = v1078 + v1071
								v1082 = base.I32_rotl(v1079^v1074, v1049)
								v1083 = v1082 + v1075
								v1084 = v1070 + v1083
								v1087 = base.I32_rotl(v1084^v1054, v1036)
								v1088 = v1087 + v1055
								v1091 = base.I32_rotl(v1088^v1070, v1049)
								v1092 = v1091 + v1084
								v1095 = base.I32_rotl(v1092^v1087, v1053)
								v1098 = base.I32_rotl(v1033^v1038, v1049)
								v1099 = v1098 + v1034
								v1102 = base.I32_rotl(v1099^v1037, v1053)
								v1103 = v1102 + v1064
								v1106 = base.I32_rotl(v1103^v1082, v1032)
								v1107 = v1106 + v1051
								v1110 = base.I32_rotl(v1107^v1102, v1036)
								v1111 = v1110 + v1103
								v1114 = base.I32_rotl(v1111^v1106, v1049)
								v1115 = v1114 + v1107
								v1118 = base.I32_rotl(v1115^v1110, v1053)
								v1119 = v1060 + v1067
								v1122 = base.I32_rotl(v1119^v1063, v1053)
								v1123 = v1122 + v1079
								v1126 = base.I32_rotl(v1123^v1050, v1032)
								v1127 = v1099 + v1126
								v1130 = base.I32_rotl(v1127^v1122, v1036)
								v1131 = v1130 + v1123
								v1134 = base.I32_rotl(v1131^v1126, v1049)
								v1135 = v1134 + v1127
								v1138 = base.I32_rotl(v1135^v1130, v1053)
								v1141 = base.I32_rotl(v1078^v1083, v1053)
								v1142 = v1141 + v1047
								v1145 = base.I32_rotl(v1098^v1142, v1032)
								v1146 = v1145 + v1119
								v1149 = base.I32_rotl(v1146^v1141, v1036)
								v1150 = v1149 + v1142
								v1153 = base.I32_rotl(v1150^v1145, v1049)
								v1154 = v1153 + v1146
								v1157 = base.I32_rotl(v1154^v1149, v1053)
								v1159 = v1018 + int32(2)
								if v1159 != 0 {
									v1002 = v1138
									v1003 = v1095
									v1004 = v1118
									v1005 = v1157
									v1006 = v1154
									v1007 = v1111
									v1008 = v1115
									v1009 = v1134
									v1010 = v1150
									v1011 = v1135
									v1012 = v1153
									v1013 = v1114
									v1014 = v1131
									v1015 = v1091
									v1016 = v1088
									v1017 = v1092
									v1018 = v1159
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v1134
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v1095
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v1150
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v1115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v1114
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v1157
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v1131
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v1092
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v1091
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v1138
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v1111
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v1154
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v1153
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v1118
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v1088
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v1135
							v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v1176 + v1150
							v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v1179 + v1131
							v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v1182 + v1111
							v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v1185 + v1088
							v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v1188 + v1095
							v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v1191 + v1157
							v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v1194 + v1138
							v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v1197 + v1118
							v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v1200 + v1115
							v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v1203 + v1092
							v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v1206 + v1154
							v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v1209 + v1135
							v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v1212 + v1134
							v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v1215 + v1114
							v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v1218 + v1091
							v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v1221 + v1153
							v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v1224 + int32(1)
							if (v923|v924)&int32(3) != 0 {
								if base.B2i32(base.Ui32(v902-v901) < base.Ui32(int32(-15))) == int32(0) {
									v1239 = int32(0)
									for {
										v1251 = v923 + v1239
										v1252 = v1239 + v20
										v1253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 0, 1))))
										v1254 = v924 + v1239
										v1255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 1))))
										v1256 = v1253 ^ v1255
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 1))) = uint8(v1256)
										v1258 = int32(1)
										v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252+v1258)), 0, 1))))
										v1265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254+v1258)), 0, 1))))
										v1266 = v1262 ^ v1265
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v1258)), 0, 1))) = uint8(v1266)
										v1268 = int32(2)
										v1272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252+v1268)), 0, 1))))
										v1275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254+v1268)), 0, 1))))
										v1276 = v1272 ^ v1275
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v1268)), 0, 1))) = uint8(v1276)
										v1278 = int32(3)
										v1282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252+v1278)), 0, 1))))
										v1285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254+v1278)), 0, 1))))
										v1286 = v1282 ^ v1285
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v1278)), 0, 1))) = uint8(v1286)
										v1289 = v1239 + int32(4)
										if v1289 != int32(64) {
											v1239 = v1289
											continue
										} else {
											break
										}
										break
									}
								} else {
									v1292 = int32(0)
									v1299 = int32(16)
									v1310 = int32(32)
									v1321 = int32(48)
									base.Simd_p_fx792(m, v20, v924, v923)
								}
							} else {
								v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
								v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 0, 4))) = v1332 ^ v1333
								v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
								v1337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 4, 4))) = v1336 ^ v1337
								v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
								v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 8, 4))) = v1340 ^ v1341
								v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
								v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 12, 4))) = v1344 ^ v1345
								v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
								v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 16, 4))) = v1348 ^ v1349
								v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
								v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 20, 4))) = v1352 ^ v1353
								v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
								v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 24, 4))) = v1356 ^ v1357
								v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
								v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 28, 4))) = v1360 ^ v1361
								v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
								v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 32, 4))) = v1364 ^ v1365
								v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
								v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 36, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 36, 4))) = v1368 ^ v1369
								v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
								v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 40, 4))) = v1372 ^ v1373
								v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
								v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 44, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 44, 4))) = v1376 ^ v1377
								v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4)))
								v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 48, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 48, 4))) = v1380 ^ v1381
								v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
								v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 52, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 52, 4))) = v1384 ^ v1385
								v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4)))
								v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 56, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 56, 4))) = v1388 ^ v1389
								v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
								v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 60, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 60, 4))) = v1392 ^ v1393
							}
							v1413 = int32(-64)
							v1414 = v924 - v1413
							v1416 = v923 - v1413
							v1418 = v925 + v1413
							if base.Ui32(int32(63)) < base.Ui32(v1418) {
								v923 = v1416
								v924 = v1414
								v925 = v1418
								continue
							} else {
								break
							}
							break
						}
						v1422 = v1416
						v1423 = v1414
						v1424 = v1418
					} else {
						v1422 = v901
						v1423 = v902
						v1424 = v903
					}
					if v1424 == int32(0) {
					} else {
						v1468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 8))) = v1468
						v1470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 8))) = v1470
						v1472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8))) = v1472
						v1474 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v1474
						v1476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8))) = v1476
						v1478 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 8))) = v1478
						v1480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v1480
						v1482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v1482
						v1492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
						v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
						v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
						v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
						v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
						v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
						v1498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
						v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v1503 = base.I32_wrap_i64(v1472)
						v1504 = base.I32_wrap_i64(v1480)
						v1505 = v1494
						v1506 = v1498
						v1507 = base.I32_wrap_i64(v1468)
						v1508 = base.I32_wrap_i64(v1474)
						v1509 = base.I32_wrap_i64(v1476)
						v1510 = base.I32_wrap_i64(v1478)
						v1511 = base.I32_wrap_i64(v1482)
						v1512 = v1492
						v1513 = v1493
						v1514 = v1497
						v1515 = v1499
						v1516 = base.I32_wrap_i64(v1470)
						v1517 = v1495
						v1518 = v1496
						v1519 = int32(-20)
						for {
							v1531 = v1505 + v1517
							v1533 = int32(16)
							v1534 = base.I32_rotl(v1513^v1531, v1533)
							v1535 = v1512 + v1534
							v1537 = int32(12)
							v1538 = base.I32_rotl(v1535^v1505, v1537)
							v1539 = v1538 + v1531
							v1540 = v1504 + v1511
							v1543 = base.I32_rotl(v1510^v1540, v1533)
							v1544 = v1509 + v1543
							v1547 = base.I32_rotl(v1544^v1504, v1537)
							v1548 = v1547 + v1540
							v1550 = int32(8)
							v1551 = base.I32_rotl(v1548^v1543, v1550)
							v1552 = v1551 + v1544
							v1554 = int32(7)
							v1555 = base.I32_rotl(v1552^v1547, v1554)
							v1556 = v1539 + v1555
							v1557 = v1503 + v1508
							v1560 = base.I32_rotl(v1516^v1557, v1533)
							v1561 = v1507 + v1560
							v1564 = base.I32_rotl(v1561^v1503, v1537)
							v1565 = v1564 + v1557
							v1568 = base.I32_rotl(v1565^v1560, v1550)
							v1571 = base.I32_rotl(v1556^v1568, v1533)
							v1572 = v1506 + v1515
							v1575 = base.I32_rotl(v1514^v1572, v1533)
							v1576 = v1518 + v1575
							v1579 = base.I32_rotl(v1576^v1506, v1537)
							v1580 = v1579 + v1572
							v1583 = base.I32_rotl(v1580^v1575, v1550)
							v1584 = v1583 + v1576
							v1585 = v1571 + v1584
							v1588 = base.I32_rotl(v1585^v1555, v1537)
							v1589 = v1588 + v1556
							v1592 = base.I32_rotl(v1589^v1571, v1550)
							v1593 = v1592 + v1585
							v1596 = base.I32_rotl(v1593^v1588, v1554)
							v1599 = base.I32_rotl(v1534^v1539, v1550)
							v1600 = v1599 + v1535
							v1603 = base.I32_rotl(v1600^v1538, v1554)
							v1604 = v1603 + v1565
							v1607 = base.I32_rotl(v1604^v1583, v1533)
							v1608 = v1607 + v1552
							v1611 = base.I32_rotl(v1608^v1603, v1537)
							v1612 = v1611 + v1604
							v1615 = base.I32_rotl(v1612^v1607, v1550)
							v1616 = v1615 + v1608
							v1619 = base.I32_rotl(v1616^v1611, v1554)
							v1620 = v1561 + v1568
							v1623 = base.I32_rotl(v1620^v1564, v1554)
							v1624 = v1623 + v1580
							v1627 = base.I32_rotl(v1624^v1551, v1533)
							v1628 = v1600 + v1627
							v1631 = base.I32_rotl(v1628^v1623, v1537)
							v1632 = v1631 + v1624
							v1635 = base.I32_rotl(v1632^v1627, v1550)
							v1636 = v1635 + v1628
							v1639 = base.I32_rotl(v1636^v1631, v1554)
							v1642 = base.I32_rotl(v1579^v1584, v1554)
							v1643 = v1642 + v1548
							v1646 = base.I32_rotl(v1599^v1643, v1533)
							v1647 = v1646 + v1620
							v1650 = base.I32_rotl(v1647^v1642, v1537)
							v1651 = v1650 + v1643
							v1654 = base.I32_rotl(v1651^v1646, v1550)
							v1655 = v1654 + v1647
							v1658 = base.I32_rotl(v1655^v1650, v1554)
							v1660 = v1519 + int32(2)
							if v1660 != 0 {
								v1503 = v1639
								v1504 = v1596
								v1505 = v1619
								v1506 = v1658
								v1507 = v1655
								v1508 = v1612
								v1509 = v1616
								v1510 = v1635
								v1511 = v1651
								v1512 = v1636
								v1513 = v1654
								v1514 = v1615
								v1515 = v1632
								v1516 = v1592
								v1517 = v1589
								v1518 = v1593
								v1519 = v1660
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v1635
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v1596
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v1651
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v1616
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v1615
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v1658
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v1632
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v1593
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v1592
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v1639
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v1612
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v1655
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v1654
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v1619
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v1589
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v1636
						v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v1677 + v1651
						v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v1680 + v1632
						v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v1683 + v1612
						v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v1686 + v1589
						v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v1689 + v1596
						v1692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v1692 + v1658
						v1695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v1695 + v1639
						v1698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v1698 + v1619
						v1701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v1701 + v1616
						v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v1704 + v1593
						v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v1707 + v1655
						v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v1710 + v1636
						v1713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v1713 + v1635
						v1716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v1716 + v1615
						v1719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4))) = v1719 + v1592
						v1722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4))) = v1722 + v1654
						if (v1422|v1423)&int32(3) != 0 {
							v1865 = v20
							v1866 = v1422
							v1868 = v1424
							v1869 = v1423
							if base.Ui32(v1868) < base.Ui32(int32(16)) {
								v1924 = v1868
								v1927 = v1869
								v1928 = v1865
								v1929 = v1866
								v1943 = v1924 & int32(3)
								if v1943 != 0 {
									v1950 = v1927
									v1951 = v1928
									v1952 = v1929
									v1953 = v1943
									for {
										v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
										v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
										v1965 = v1963 ^ v1964
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
										v1967 = int32(1)
										v1968 = v1952 + v1967
										v1970 = v1951 + v1967
										v1972 = v1950 + v1967
										v1974 = v1953 - v1967
										if v1974 != 0 {
											v1950 = v1972
											v1951 = v1970
											v1952 = v1968
											v1953 = v1974
											continue
										} else {
											break
										}
										break
									}
									v1976 = v1924 & int32(-4)
									v1979 = v1972
									v1980 = v1970
									v1981 = v1968
								} else {
									v1976 = v1924
									v1979 = v1927
									v1980 = v1928
									v1981 = v1929
								}
								if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
								} else {
									v1995 = v1976
									v1998 = v1979
									v1999 = v1980
									v2000 = v1981
									for {
										v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
										v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
										v2013 = v2011 ^ v2012
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
										v2015 = int32(1)
										v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
										v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
										v2023 = v2019 ^ v2022
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
										v2025 = int32(2)
										v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
										v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
										v2033 = v2029 ^ v2032
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
										v2035 = int32(3)
										v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
										v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
										v2043 = v2039 ^ v2042
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
										v2045 = int32(4)
										v2052 = v1995 - v2045
										if v2052 != 0 {
											v1995 = v2052
											v1998 = v1998 + v2045
											v1999 = v1999 + v2045
											v2000 = v2000 + v2045
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if base.Ui32(int32(-16)) < base.Ui32(v1869-v1866) {
									v1924 = v1868
									v1927 = v1869
									v1928 = v1865
									v1929 = v1866
									v1943 = v1924 & int32(3)
									if v1943 != 0 {
										v1950 = v1927
										v1951 = v1928
										v1952 = v1929
										v1953 = v1943
										for {
											v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
											v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
											v1965 = v1963 ^ v1964
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
											v1967 = int32(1)
											v1968 = v1952 + v1967
											v1970 = v1951 + v1967
											v1972 = v1950 + v1967
											v1974 = v1953 - v1967
											if v1974 != 0 {
												v1950 = v1972
												v1951 = v1970
												v1952 = v1968
												v1953 = v1974
												continue
											} else {
												break
											}
											break
										}
										v1976 = v1924 & int32(-4)
										v1979 = v1972
										v1980 = v1970
										v1981 = v1968
									} else {
										v1976 = v1924
										v1979 = v1927
										v1980 = v1928
										v1981 = v1929
									}
									if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v1995 = v1976
										v1998 = v1979
										v1999 = v1980
										v2000 = v1981
										for {
											v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
											v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
											v2013 = v2011 ^ v2012
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
											v2015 = int32(1)
											v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
											v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
											v2023 = v2019 ^ v2022
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
											v2025 = int32(2)
											v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
											v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
											v2033 = v2029 ^ v2032
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
											v2035 = int32(3)
											v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
											v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
											v2043 = v2039 ^ v2042
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
											v2045 = int32(4)
											v2052 = v1995 - v2045
											if v2052 != 0 {
												v1995 = v2052
												v1998 = v1998 + v2045
												v1999 = v1999 + v2045
												v2000 = v2000 + v2045
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v1865-v1866) {
										v1924 = v1868
										v1927 = v1869
										v1928 = v1865
										v1929 = v1866
										v1943 = v1924 & int32(3)
										if v1943 != 0 {
											v1950 = v1927
											v1951 = v1928
											v1952 = v1929
											v1953 = v1943
											for {
												v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
												v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
												v1965 = v1963 ^ v1964
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
												v1967 = int32(1)
												v1968 = v1952 + v1967
												v1970 = v1951 + v1967
												v1972 = v1950 + v1967
												v1974 = v1953 - v1967
												if v1974 != 0 {
													v1950 = v1972
													v1951 = v1970
													v1952 = v1968
													v1953 = v1974
													continue
												} else {
													break
												}
												break
											}
											v1976 = v1924 & int32(-4)
											v1979 = v1972
											v1980 = v1970
											v1981 = v1968
										} else {
											v1976 = v1924
											v1979 = v1927
											v1980 = v1928
											v1981 = v1929
										}
										if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v1995 = v1976
											v1998 = v1979
											v1999 = v1980
											v2000 = v1981
											for {
												v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
												v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
												v2013 = v2011 ^ v2012
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
												v2015 = int32(1)
												v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
												v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
												v2023 = v2019 ^ v2022
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
												v2025 = int32(2)
												v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
												v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
												v2033 = v2029 ^ v2032
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
												v2035 = int32(3)
												v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
												v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
												v2043 = v2039 ^ v2042
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
												v2045 = int32(4)
												v2052 = v1995 - v2045
												if v2052 != 0 {
													v1995 = v2052
													v1998 = v1998 + v2045
													v1999 = v1999 + v2045
													v2000 = v2000 + v2045
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v1886 = v1868 & int32(-16)
										v1892 = v1886
										v1897 = v1865
										v1898 = v1866
										v1901 = v1869
										for {
											v1907 = int32(0)
											v1908, v1908__h, v1910, v1910__h, v1911, v1911__h = base.Simd_p_fx793(m, v1897, v1907, v1901, v1898)
											v1914 = int32(16)
											v1921 = v1892 - v1914
											if v1921 != 0 {
												v1892 = v1921
												v1897 = v1897 + v1914
												v1898 = v1898 + v1914
												v1901 = v1901 + v1914
												continue
											} else {
												break
											}
											break
										}
										if v1868 == v1886 {
										} else {
											v1924 = v1868 & int32(15)
											v1927 = v1869 + v1886
											v1928 = v1865 + v1886
											v1929 = v1866 + v1886
											v1943 = v1924 & int32(3)
											if v1943 != 0 {
												v1950 = v1927
												v1951 = v1928
												v1952 = v1929
												v1953 = v1943
												for {
													v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
													v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
													v1965 = v1963 ^ v1964
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
													v1967 = int32(1)
													v1968 = v1952 + v1967
													v1970 = v1951 + v1967
													v1972 = v1950 + v1967
													v1974 = v1953 - v1967
													if v1974 != 0 {
														v1950 = v1972
														v1951 = v1970
														v1952 = v1968
														v1953 = v1974
														continue
													} else {
														break
													}
													break
												}
												v1976 = v1924 & int32(-4)
												v1979 = v1972
												v1980 = v1970
												v1981 = v1968
											} else {
												v1976 = v1924
												v1979 = v1927
												v1980 = v1928
												v1981 = v1929
											}
											if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v1995 = v1976
												v1998 = v1979
												v1999 = v1980
												v2000 = v1981
												for {
													v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
													v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
													v2013 = v2011 ^ v2012
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
													v2015 = int32(1)
													v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
													v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
													v2023 = v2019 ^ v2022
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
													v2025 = int32(2)
													v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
													v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
													v2033 = v2029 ^ v2032
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
													v2035 = int32(3)
													v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
													v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
													v2043 = v2039 ^ v2042
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
													v2045 = int32(4)
													v2052 = v1995 - v2045
													if v2052 != 0 {
														v1995 = v2052
														v1998 = v1998 + v2045
														v1999 = v1999 + v2045
														v2000 = v2000 + v2045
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
							if base.Ui32(v1424) < base.Ui32(int32(4)) {
								v1844 = v20
								v1845 = v1422
								v1848 = v1423
							} else {
								v1734 = v1423 + v1424&int32(60)
								v1736 = v1423 + int32(4)
								if base.Ui32(v1736) < base.Ui32(v1734) {
									v1738 = v1734
								} else {
									v1738 = v1736
								}
								v1739 = v1423 ^ int32(-1) + v1738
								if base.Ui32(v1739) < base.Ui32(int32(28)) {
									v1799 = v20
									v1800 = v1422
									v1803 = v1423
									v1816 = v1799
									v1817 = v1800
									v1820 = v1803
									for {
										v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1816)), 0, 4)))
										v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1820)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 0, 4))) = v1826 ^ v1827
										v1830 = int32(4)
										v1831 = v1817 + v1830
										v1833 = v1816 + v1830
										v1835 = v1820 + v1830
										if base.Ui32(v1835) < base.Ui32(v1734) {
											v1816 = v1833
											v1817 = v1831
											v1820 = v1835
											continue
										} else {
											break
										}
										break
									}
									v1844 = v1833
									v1845 = v1831
									v1848 = v1835
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v1423-v1422) {
										v1799 = v20
										v1800 = v1422
										v1803 = v1423
										v1816 = v1799
										v1817 = v1800
										v1820 = v1803
										for {
											v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1816)), 0, 4)))
											v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1820)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 0, 4))) = v1826 ^ v1827
											v1830 = int32(4)
											v1831 = v1817 + v1830
											v1833 = v1816 + v1830
											v1835 = v1820 + v1830
											if base.Ui32(v1835) < base.Ui32(v1734) {
												v1816 = v1833
												v1817 = v1831
												v1820 = v1835
												continue
											} else {
												break
											}
											break
										}
										v1844 = v1833
										v1845 = v1831
										v1848 = v1835
									} else {
										if base.Ui32(int32(-16)) < base.Ui32(v20-v1422) {
											v1799 = v20
											v1800 = v1422
											v1803 = v1423
											v1816 = v1799
											v1817 = v1800
											v1820 = v1803
											for {
												v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1816)), 0, 4)))
												v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1820)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 0, 4))) = v1826 ^ v1827
												v1830 = int32(4)
												v1831 = v1817 + v1830
												v1833 = v1816 + v1830
												v1835 = v1820 + v1830
												if base.Ui32(v1835) < base.Ui32(v1734) {
													v1816 = v1833
													v1817 = v1831
													v1820 = v1835
													continue
												} else {
													break
												}
												break
											}
											v1844 = v1833
											v1845 = v1831
											v1848 = v1835
										} else {
											v1748 = int32(2)
											v1751 = int32(base.Ui32(v1739)>>(uint(v1748)%32)) + int32(1)
											v1753 = v1751 & int32(2147483644)
											v1755 = v1753 << (uint(v1748) % 32)
											v1756 = v1423 + v1755
											v1757 = v1422 + v1755
											v1758 = v1755 + v20
											v1760 = v1422
											v1761 = v1423
											v1763 = v20
											v1765 = v1753
											for {
												v1776 = int32(0)
												base.Simd_p_fx230(m, v1763, v1761, v1760)
												v1783 = int32(16)
												v1790 = v1765 - int32(4)
												if v1790 != 0 {
													v1760 = v1760 + v1783
													v1761 = v1761 + v1783
													v1763 = v1763 + v1783
													v1765 = v1790
													continue
												} else {
													break
												}
												break
											}
											if v1753 == v1751 {
												v1844 = v1758
												v1845 = v1757
												v1848 = v1756
											} else {
												v1799 = v1758
												v1800 = v1757
												v1803 = v1756
												v1816 = v1799
												v1817 = v1800
												v1820 = v1803
												for {
													v1826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1816)), 0, 4)))
													v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1820)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 0, 4))) = v1826 ^ v1827
													v1830 = int32(4)
													v1831 = v1817 + v1830
													v1833 = v1816 + v1830
													v1835 = v1820 + v1830
													if base.Ui32(v1835) < base.Ui32(v1734) {
														v1816 = v1833
														v1817 = v1831
														v1820 = v1835
														continue
													} else {
														break
													}
													break
												}
												v1844 = v1833
												v1845 = v1831
												v1848 = v1835
											}
										}
									}
								}
							}
							v1855 = v1424 & int32(3)
							if v1855 == int32(0) {
							} else {
								v1865 = v1844
								v1866 = v1845
								v1868 = v1855
								v1869 = v1848
								if base.Ui32(v1868) < base.Ui32(int32(16)) {
									v1924 = v1868
									v1927 = v1869
									v1928 = v1865
									v1929 = v1866
									v1943 = v1924 & int32(3)
									if v1943 != 0 {
										v1950 = v1927
										v1951 = v1928
										v1952 = v1929
										v1953 = v1943
										for {
											v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
											v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
											v1965 = v1963 ^ v1964
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
											v1967 = int32(1)
											v1968 = v1952 + v1967
											v1970 = v1951 + v1967
											v1972 = v1950 + v1967
											v1974 = v1953 - v1967
											if v1974 != 0 {
												v1950 = v1972
												v1951 = v1970
												v1952 = v1968
												v1953 = v1974
												continue
											} else {
												break
											}
											break
										}
										v1976 = v1924 & int32(-4)
										v1979 = v1972
										v1980 = v1970
										v1981 = v1968
									} else {
										v1976 = v1924
										v1979 = v1927
										v1980 = v1928
										v1981 = v1929
									}
									if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v1995 = v1976
										v1998 = v1979
										v1999 = v1980
										v2000 = v1981
										for {
											v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
											v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
											v2013 = v2011 ^ v2012
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
											v2015 = int32(1)
											v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
											v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
											v2023 = v2019 ^ v2022
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
											v2025 = int32(2)
											v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
											v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
											v2033 = v2029 ^ v2032
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
											v2035 = int32(3)
											v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
											v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
											v2043 = v2039 ^ v2042
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
											v2045 = int32(4)
											v2052 = v1995 - v2045
											if v2052 != 0 {
												v1995 = v2052
												v1998 = v1998 + v2045
												v1999 = v1999 + v2045
												v2000 = v2000 + v2045
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v1869-v1866) {
										v1924 = v1868
										v1927 = v1869
										v1928 = v1865
										v1929 = v1866
										v1943 = v1924 & int32(3)
										if v1943 != 0 {
											v1950 = v1927
											v1951 = v1928
											v1952 = v1929
											v1953 = v1943
											for {
												v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
												v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
												v1965 = v1963 ^ v1964
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
												v1967 = int32(1)
												v1968 = v1952 + v1967
												v1970 = v1951 + v1967
												v1972 = v1950 + v1967
												v1974 = v1953 - v1967
												if v1974 != 0 {
													v1950 = v1972
													v1951 = v1970
													v1952 = v1968
													v1953 = v1974
													continue
												} else {
													break
												}
												break
											}
											v1976 = v1924 & int32(-4)
											v1979 = v1972
											v1980 = v1970
											v1981 = v1968
										} else {
											v1976 = v1924
											v1979 = v1927
											v1980 = v1928
											v1981 = v1929
										}
										if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v1995 = v1976
											v1998 = v1979
											v1999 = v1980
											v2000 = v1981
											for {
												v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
												v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
												v2013 = v2011 ^ v2012
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
												v2015 = int32(1)
												v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
												v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
												v2023 = v2019 ^ v2022
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
												v2025 = int32(2)
												v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
												v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
												v2033 = v2029 ^ v2032
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
												v2035 = int32(3)
												v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
												v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
												v2043 = v2039 ^ v2042
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
												v2045 = int32(4)
												v2052 = v1995 - v2045
												if v2052 != 0 {
													v1995 = v2052
													v1998 = v1998 + v2045
													v1999 = v1999 + v2045
													v2000 = v2000 + v2045
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.Ui32(int32(-16)) < base.Ui32(v1865-v1866) {
											v1924 = v1868
											v1927 = v1869
											v1928 = v1865
											v1929 = v1866
											v1943 = v1924 & int32(3)
											if v1943 != 0 {
												v1950 = v1927
												v1951 = v1928
												v1952 = v1929
												v1953 = v1943
												for {
													v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
													v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
													v1965 = v1963 ^ v1964
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
													v1967 = int32(1)
													v1968 = v1952 + v1967
													v1970 = v1951 + v1967
													v1972 = v1950 + v1967
													v1974 = v1953 - v1967
													if v1974 != 0 {
														v1950 = v1972
														v1951 = v1970
														v1952 = v1968
														v1953 = v1974
														continue
													} else {
														break
													}
													break
												}
												v1976 = v1924 & int32(-4)
												v1979 = v1972
												v1980 = v1970
												v1981 = v1968
											} else {
												v1976 = v1924
												v1979 = v1927
												v1980 = v1928
												v1981 = v1929
											}
											if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v1995 = v1976
												v1998 = v1979
												v1999 = v1980
												v2000 = v1981
												for {
													v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
													v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
													v2013 = v2011 ^ v2012
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
													v2015 = int32(1)
													v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
													v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
													v2023 = v2019 ^ v2022
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
													v2025 = int32(2)
													v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
													v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
													v2033 = v2029 ^ v2032
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
													v2035 = int32(3)
													v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
													v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
													v2043 = v2039 ^ v2042
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
													v2045 = int32(4)
													v2052 = v1995 - v2045
													if v2052 != 0 {
														v1995 = v2052
														v1998 = v1998 + v2045
														v1999 = v1999 + v2045
														v2000 = v2000 + v2045
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v1886 = v1868 & int32(-16)
											v1892 = v1886
											v1897 = v1865
											v1898 = v1866
											v1901 = v1869
											for {
												v1907 = int32(0)
												v1908, v1908__h, v1910, v1910__h, v1911, v1911__h = base.Simd_p_fx793(m, v1897, v1907, v1901, v1898)
												v1914 = int32(16)
												v1921 = v1892 - v1914
												if v1921 != 0 {
													v1892 = v1921
													v1897 = v1897 + v1914
													v1898 = v1898 + v1914
													v1901 = v1901 + v1914
													continue
												} else {
													break
												}
												break
											}
											if v1868 == v1886 {
											} else {
												v1924 = v1868 & int32(15)
												v1927 = v1869 + v1886
												v1928 = v1865 + v1886
												v1929 = v1866 + v1886
												v1943 = v1924 & int32(3)
												if v1943 != 0 {
													v1950 = v1927
													v1951 = v1928
													v1952 = v1929
													v1953 = v1943
													for {
														v1963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1951)), 0, 1))))
														v1964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 0, 1))))
														v1965 = v1963 ^ v1964
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952)), 0, 1))) = uint8(v1965)
														v1967 = int32(1)
														v1968 = v1952 + v1967
														v1970 = v1951 + v1967
														v1972 = v1950 + v1967
														v1974 = v1953 - v1967
														if v1974 != 0 {
															v1950 = v1972
															v1951 = v1970
															v1952 = v1968
															v1953 = v1974
															continue
														} else {
															break
														}
														break
													}
													v1976 = v1924 & int32(-4)
													v1979 = v1972
													v1980 = v1970
													v1981 = v1968
												} else {
													v1976 = v1924
													v1979 = v1927
													v1980 = v1928
													v1981 = v1929
												}
												if base.Ui32(v1924-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v1995 = v1976
													v1998 = v1979
													v1999 = v1980
													v2000 = v1981
													for {
														v2011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 1))))
														v2012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998)), 0, 1))))
														v2013 = v2011 ^ v2012
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))) = uint8(v2013)
														v2015 = int32(1)
														v2019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2015)), 0, 1))))
														v2022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2015)), 0, 1))))
														v2023 = v2019 ^ v2022
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2015)), 0, 1))) = uint8(v2023)
														v2025 = int32(2)
														v2029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2025)), 0, 1))))
														v2032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2025)), 0, 1))))
														v2033 = v2029 ^ v2032
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2025)), 0, 1))) = uint8(v2033)
														v2035 = int32(3)
														v2039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+v2035)), 0, 1))))
														v2042 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1998+v2035)), 0, 1))))
														v2043 = v2039 ^ v2042
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+v2035)), 0, 1))) = uint8(v2043)
														v2045 = int32(4)
														v2052 = v1995 - v2045
														if v2052 != 0 {
															v1995 = v2052
															v1998 = v1998 + v2045
															v1999 = v1999 + v2045
															v2000 = v2000 + v2045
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
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(64) - v1424
					}
				}
				v2096 = int32(0)
			}
		}
	}
	m.G0 = v20 - int32(-64)
	return v2096
}
func F_wc_CreatePKCS8Key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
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
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	v8 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(176)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v8
	if l1 != 0 {
		v22 = l0
	} else {
		v22 = int32(1)
	}
	if v22 != 0 {
		if l2 != 0 {
			v25 = int32(0)
		} else {
			v25 = int32(-173)
		}
		if l1 != 0 {
			v27 = v25
		} else {
			v27 = int32(-173)
		}
		if l0 != 0 {
			v29 = v27
		} else {
			v29 = int32(-173)
		}
		v30 = v29
	} else {
		v30 = v8
	}
	v32 = v14 + int32(8)
	v35 = int32(0)
	v38 = m.G0
	v40 = v38 - int32(288)
	m.G0 = v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 31, 1))) = uint8(v35)
	v44 = int32(-173)
	if l2 == v35 {
		v151 = v44
	} else {
		if v32 == int32(0) {
			v151 = v44
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 4))) = v49
			v52 = v40 + int32(32)
			v53 = int32(0)
			base.MemoryFill(m, v52, v53, int32(252))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 160, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 132, 4))) = int32(2)
			v60 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 1))) = uint8(v60)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 68, 4))) = v40 + int32(31)
			v72 = F_GetASN_Items(m, int32(15938368), v52, int32(9), v60, l2, v40+int32(24), l3)
			mBase = m.M
			v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 31, 1))))
			if base.Ui32(v60) < base.Ui32(v75) {
				v78 = int32(-140)
			} else {
				v78 = v53
			}
			if v72 != 0 {
				v79 = v72
			} else {
				v79 = v78
			}
			if v79 != 0 {
				v151 = v79
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 136, 4)))
				if v72 != 0 {
					v82 = int32(9)
				} else {
					v82 = v81
				}
				if v82 <= int32(2058777634) {
					switch v82 - int32(2025223203) {
					case 0:
						v96 = int32(-140)
						v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 197, 1))))
						if v97 == int32(0) {
							v151 = v96
						} else {
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 169, 1))))
							if v100 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
								v151 = v148
							} else {
								v151 = v96
							}
						}
					case 1, 2, 3, 4:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
						v151 = v148
					case 5:
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 225, 1))))
						if v104 == int32(0) {
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 197, 1))))
							if v109 != 0 {
								v110 = int32(-140)
							} else {
								v110 = int32(0)
							}
							if v110 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
								v151 = v148
							} else {
								v151 = v110
							}
						} else {
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 200, 4)))
							v114 = l2 + v113
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 208, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 204, 4)))
							v125 = F_DecodeRsaPssParams(m, v114, v115+(v116-v114), v40+int32(20), v40+int32(16), v40+int32(12))
							mBase = m.M
							if v125 != 0 {
								v151 = int32(-140)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
								v151 = v148
							}
						}
					default:
						if v82 != int32(826901527) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
							v151 = v148
						} else {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 197, 1))))
							if v130 != 0 {
								v131 = int32(-140)
							} else {
								v131 = int32(0)
							}
							if v131 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
								v151 = v148
							} else {
								v151 = v131
							}
						}
					}
				} else {
					if v82 == int32(2058777635) {
						v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 197, 1))))
						v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 169, 1))))
						if v136|v137 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
							v151 = v148
						} else {
							v151 = int32(-140)
						}
					} else {
						if v82 != int32(2140104148) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
							v151 = v148
						} else {
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 197, 1))))
							v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 169, 1))))
							if v91|v92 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4))) = v82
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v145 - l2
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 240, 4)))
								v151 = v148
							} else {
								v151 = int32(-140)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v40 + int32(288)
	if int32(0) <= v151 {
		v157 = int32(-140)
	} else {
		v157 = v30
	}
	if v157 != 0 {
		v226 = v157
	} else {
		v160 = int32(0)
		base.MemoryFill(m, v14+int32(16), v160, int32(160))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v160
		v165 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 1))) = uint8(v165)
		v167 = int32(9)
		if l4 <= int32(2058777634) {
			switch l4 - int32(2025223203) {
			case 0:
				v186 = v167
				v187 = int32(15937980)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v186
				v191 = v187
			case 1, 2, 3, 4:
				v191 = v8
			case 5:
				v186 = v167
				v187 = int32(15937989)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v186
				v191 = v187
			default:
				if l4 != int32(826901527) {
					v191 = v8
				} else {
					v186 = int32(7)
					v187 = int32(15937998)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v186
					v191 = v187
				}
			}
		} else {
			if l4 == int32(2058777635) {
				v186 = v167
				v187 = int32(15938008)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v186
				v191 = v187
			} else {
				if l4 != int32(2140104148) {
					v191 = v8
				} else {
					v186 = int32(3)
					v187 = int32(15938005)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v186
					v191 = v187
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v191
		if l5 == int32(0) {
			v199 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 113, 1))) = uint8(v199)
		} else {
			if l6 == int32(0) {
				v199 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 113, 1))) = uint8(v199)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 4))) = l6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = l5
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = l2
		v203 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 153, 1))) = uint8(v203)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 133, 1))) = uint8(base.B2i32(l4 != int32(2025223203)))
		v214 = F_SizeASN_Items(m, int32(15938368), v14+int32(16), int32(8), v14+int32(12))
		mBase = m.M
		if v214 != 0 {
			v226 = v214
		} else {
			v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v215
			if l0 == int32(0) {
				v226 = int32(-202)
			} else {
				v224 = F_SetASN_Items(m, int32(15938368), v14+int32(16), int32(8), l0)
				mBase = m.M
				v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				v226 = v225
			}
		}
	}
	m.G0 = v14 + int32(176)
	return v226
}
func F_wc_DeleteRsaKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = F_wc_FreeRsaKey(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
				} else {
				}
				return int32(0)
			}
		}
	}
}
func F_wc_Des3_CbcDecryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(416)
	m.G0 = v10
	if v10 == v6 {
		v19 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 400, 4))) = v6
		v19 = int32(0)
	}
	if v19 == int32(0) {
		v22 = int32(1)
		v24 = int32(-173)
		if v10 == int32(0) {
			v64 = v24
		} else {
			if l3 == int32(0) {
				v64 = v24
			} else {
				v31 = int32(0)
				base.MemoryFill(m, v10, v31, int32(128))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 392, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 384, 4))) = v31
				F_DesSetKey(m, l3+int32(16), v22, v10)
				mBase = m.M
				F_DesSetKey(m, l3+int32(8), int32(0), v10+int32(128))
				mBase = m.M
				F_DesSetKey(m, l3+int32(0), v22, v10+int32(256))
				mBase = m.M
				if l4 != 0 {
					v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
					v61 = v59
				} else {
					v61 = int64(0)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 384, 8))) = v61
				v64 = int32(0)
			}
		}
		if v64 == int32(0) {
			v67 = F_wc_Des3_CbcDecrypt(m, v10, l0, l1, l2)
			mBase = m.M
			v68 = v67
		} else {
			v68 = v64
		}
		v69 = v68
	} else {
		v69 = v19
	}
	m.G0 = v10 + int32(416)
	return v69
}
func F_wc_Des_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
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
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v504 int32
	_ = v504
	var v505, v505__h uint64
	_, _ = v505, v505__h
	var v507, v507__h uint64
	_, _ = v507, v507__h
	var v508, v508__h uint64
	_, _ = v508, v508__h
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v631 int64
	_ = v631
	var v632 int64
	_ = v632
	var v636 int32
	_ = v636
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v766 int32
	_ = v766
	var v790 int64
	_ = v790
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v809 int32
	_ = v809
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v28 = int32(-173)
	if l0 == int32(0) {
		v809 = v28
	} else {
		if l1 == int32(0) {
			v809 = v28
		} else {
			if l2 == int32(0) {
				v809 = v28
			} else {
				v35 = int32(0)
				v37 = int32(base.Ui32(l3) >> (uint(int32(3)) % 32))
				if v37 == v35 {
					v809 = v35
				} else {
					v42 = int32(3)
					v43 = l0 + v42
					v45 = l0 + int32(2)
					v47 = l0 + int32(1)
					v55 = l1
					v56 = l2
					v66 = v37
					for {
						v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v77
						v81 = base.I32_wrap_i64(int64(base.Ui64(v77) >> (uint(int64(32)) % 64)))
						v82 = int32(16)
						v85 = int32(-16711936)
						v87 = int32(8)
						v93 = base.I32_rotl(int32(base.Ui32((v81^base.I32_rotr(v81, v82))&v85)>>(uint(v87)%32))^base.I32_rotr(v81, v87), int32(4))
						v94 = base.I32_wrap_i64(v77)
						v104 = int32(base.Ui32((v94^base.I32_rotr(v94, v82))&v85)>>(uint(v87)%32)) ^ base.I32_rotr(v94, v87)
						v107 = (v93 ^ v104) & int32(-252645136)
						v109 = int32(12)
						v110 = base.I32_rotl(v107^v93, v109)
						v111 = v104 ^ v107
						v114 = (v110 ^ v111) & int32(-65536)
						v117 = base.I32_rotl(v114^v110, int32(14))
						v118 = v111 ^ v114
						v121 = (v117 ^ v118) & int32(858993459)
						v124 = base.I32_rotl(v121^v117, int32(26))
						v125 = v118 ^ v121
						v128 = (v124 ^ v125) & int32(16711935)
						v131 = base.I32_rotl(v128^v124, int32(9))
						v132 = v125 ^ v128
						v135 = (v131 ^ v132) & int32(-1431655766)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v135 ^ v131
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = base.I32_rotl(v132^v135, int32(1))
						v143 = v26 + v109
						v145 = v26 + v87
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
						v164 = v157
						v165 = v158
						v166 = int32(0)
						for {
							v173 = l0 + int32(16) + v166
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
							v175 = int32(15942992)
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(8))), 0, 4)))
							v179 = int32(28)
							v181 = v174 ^ base.I32_rotl(v164, v179)
							v182 = int32(63)
							v184 = int32(2)
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v181&v182<<(uint(v184)%32))), 0, 4)))
							v189 = int32(15941456)
							v190 = int32(15942480)
							v191 = int32(6)
							v193 = int32(252)
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(base.Ui32(v181)>>(uint(v191)%32))&v193)), 0, 4)))
							v199 = int32(15941968)
							v200 = int32(14)
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(base.Ui32(v181)>>(uint(v200)%32))&v193)), 0, 4)))
							v207 = int32(22)
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(base.Ui32(v181)>>(uint(v207)%32))&v193)), 0, 4)))
							v215 = int32(15943248)
							v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(4))), 0, 4)))
							v219 = v218 ^ v164
							v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v219&v182<<(uint(v184)%32))), 0, 4)))
							v228 = int32(15942736)
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(base.Ui32(v219)>>(uint(v191)%32))&v193)), 0, 4)))
							v237 = int32(15942224)
							v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(base.Ui32(v219)>>(uint(v200)%32))&v193)), 0, 4)))
							v246 = int32(15941712)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+int32(base.Ui32(v219)>>(uint(v207)%32))&v193)), 0, 4)))
							v253 = v187 ^ v165 ^ v196 ^ v205 ^ v212 ^ v225 ^ v234 ^ v243 ^ v252
							v256 = v178 ^ base.I32_rotl(v253, v179)
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v256&v182<<(uint(v184)%32))), 0, 4)))
							v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(base.Ui32(v256)>>(uint(v191)%32))&v193)), 0, 4)))
							v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(base.Ui32(v256)>>(uint(v200)%32))&v193)), 0, 4)))
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(base.Ui32(v256)>>(uint(v207)%32))&v193)), 0, 4)))
							v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(12))), 0, 4)))
							v287 = v286 ^ v253
							v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v287&v182<<(uint(v184)%32))), 0, 4)))
							v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(base.Ui32(v287)>>(uint(v191)%32))&v193)), 0, 4)))
							v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(base.Ui32(v287)>>(uint(v200)%32))&v193)), 0, 4)))
							v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+int32(base.Ui32(v287)>>(uint(v207)%32))&v193)), 0, 4)))
							v316 = v164 ^ (v262 ^ v268 ^ v275 ^ v282 ^ v293 ^ v300 ^ v307 ^ v314)
							v318 = v166 + int32(16)
							if v318 != int32(128) {
								v164 = v316
								v165 = v253
								v166 = v318
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v253
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v316
						v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
						v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
						v326 = base.I32_rotl(v324, int32(31))
						v329 = (v323 ^ v326) & int32(-1431655766)
						v332 = base.I32_rotl(v329^v323, int32(23))
						v333 = v329 ^ v326
						v336 = (v332 ^ v333) & int32(16711935)
						v339 = base.I32_rotl(v336^v332, int32(6))
						v340 = v336 ^ v333
						v343 = (v339 ^ v340) & int32(858993459)
						v346 = base.I32_rotl(v343^v339, int32(18))
						v347 = v343 ^ v340
						v350 = (v346 ^ v347) & int32(-65536)
						v352 = int32(20)
						v353 = base.I32_rotl(v350^v346, v352)
						v354 = v350 ^ v347
						v357 = (v353 ^ v354) & int32(-252645136)
						v358 = v357 ^ v353
						v364 = int32(-16711936)
						v366 = int32(8)
						v370 = int32(base.Ui32((base.I32_rotl(v358, int32(28))^base.I32_rotr(v358, v352))&v364)>>(uint(v366)%32)) ^ base.I32_rotr(v358, int32(12))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v370
						v372 = v357 ^ v354
						v382 = int32(base.Ui32((v372^base.I32_rotr(v372, int32(16)))&v364)>>(uint(v366)%32)) ^ base.I32_rotr(v372, v366)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v382
						if (l0|v55)&int32(3) == int32(0) {
							v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v389 ^ v382
							v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v392 ^ v370
						} else {
							if (l0^v55)&int32(3) == int32(0) {
								if l1&v42 == int32(0) {
									v449 = v55
									v450 = l0
									v451 = int32(8)
									v452 = l0 + int32(8)
								} else {
									v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
									v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									v406 = v404 ^ v405
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v406)
									v409 = v55 + int32(1)
									if v409&int32(3) == int32(0) {
										v444 = v409
										v445 = int32(7)
										v446 = v47
									} else {
										v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))))
										v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
										v417 = v415 ^ v416
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))) = uint8(v417)
										v420 = v55 + int32(2)
										if v420&int32(3) == int32(0) {
											v444 = v420
											v445 = int32(6)
											v446 = v45
										} else {
											v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))))
											v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
											v428 = v426 ^ v427
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v428)
											v430 = int32(3)
											v431 = v55 + v430
											if v431&v430 == int32(0) {
												v444 = v431
												v445 = int32(5)
												v446 = v43
											} else {
												v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 3, 1))))
												v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
												v439 = v437 ^ v438
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 3, 1))) = uint8(v439)
												v441 = int32(4)
												v444 = v55 + v441
												v445 = v441
												v446 = l0 + int32(4)
											}
										}
									}
									v449 = v444
									v450 = v446
									v451 = v445
									v452 = v446 + int32(4)
								}
								v456 = v450 + int32(4)
								if base.Ui32(v456) < base.Ui32(v452) {
									v458 = v452
								} else {
									v458 = v456
								}
								v459 = v450 ^ int32(-1) + v458
								if base.Ui32(v459) < base.Ui32(int32(28)) {
									v522 = v449
									v524 = v450
									v545 = v522
									v547 = v524
									for {
										v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
										v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v565 ^ v566
										v569 = int32(4)
										v570 = v545 + v569
										v572 = v547 + v569
										if base.Ui32(v572) < base.Ui32(v452) {
											v545 = v570
											v547 = v572
											continue
										} else {
											break
										}
										break
									}
									v577 = v570
									v579 = v572
								} else {
									v463 = v459 & int32(-4)
									if base.B2i32(base.Ui32(v449) < base.Ui32(v456+v463))&base.B2i32(base.Ui32(v450) < base.Ui32(v449+v463+int32(4))) != 0 {
										v522 = v449
										v524 = v450
										v545 = v522
										v547 = v524
										for {
											v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
											v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v565 ^ v566
											v569 = int32(4)
											v570 = v545 + v569
											v572 = v547 + v569
											if base.Ui32(v572) < base.Ui32(v452) {
												v545 = v570
												v547 = v572
												continue
											} else {
												break
											}
											break
										}
										v577 = v570
										v579 = v572
									} else {
										v471 = int32(2)
										v474 = int32(base.Ui32(v459)>>(uint(v471)%32)) + int32(1)
										v476 = v474 & int32(2147483644)
										v478 = v476 << (uint(v471) % 32)
										v479 = v450 + v478
										v480 = v478 + v449
										v485 = v449
										v488 = v450
										v491 = v476
										for {
											v504 = int32(0)
											base.Simd_p_fx40(m, v485, v488)
											v511 = int32(16)
											v516 = v491 - int32(4)
											if v516 != 0 {
												v485 = v485 + v511
												v488 = v488 + v511
												v491 = v516
												continue
											} else {
												break
											}
											break
										}
										if v476 == v474 {
											v577 = v480
											v579 = v479
										} else {
											v522 = v480
											v524 = v479
											v545 = v522
											v547 = v524
											for {
												v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
												v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v565 ^ v566
												v569 = int32(4)
												v570 = v545 + v569
												v572 = v547 + v569
												if base.Ui32(v572) < base.Ui32(v452) {
													v545 = v570
													v547 = v572
													continue
												} else {
													break
												}
												break
											}
											v577 = v570
											v579 = v572
										}
									}
								}
								v598 = v451 & int32(3)
								if v598 == int32(0) {
								} else {
									v604 = v577
									v606 = v579
									v607 = v598
									if base.Ui32(v607) < base.Ui32(int32(8)) {
										v642 = v604
										v644 = v606
										v645 = v607
										v649 = v645 & int32(3)
										if v649 != 0 {
											v655 = v642
											v656 = v649
											v657 = v644
											for {
												v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
												v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
												v677 = v675 ^ v676
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v677)
												v679 = int32(1)
												v680 = v655 + v679
												v682 = v657 + v679
												v684 = v656 - v679
												if v684 != 0 {
													v655 = v680
													v656 = v684
													v657 = v682
													continue
												} else {
													break
												}
												break
											}
											v688 = v680
											v690 = v682
											v691 = v645 & int32(12)
										} else {
											v688 = v642
											v690 = v644
											v691 = v645
										}
										if base.Ui32(v645-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v713 = v688
											v715 = v690
											v716 = v691
											for {
												v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
												v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 1))))
												v735 = v733 ^ v734
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v735)
												v737 = int32(1)
												v738 = v713 + v737
												v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))))
												v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v737)), 0, 1))))
												v743 = v739 ^ v742
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v743)
												v745 = int32(2)
												v746 = v713 + v745
												v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
												v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v745)), 0, 1))))
												v751 = v747 ^ v750
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v751)
												v753 = int32(3)
												v754 = v713 + v753
												v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
												v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v753)), 0, 1))))
												v759 = v755 ^ v758
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))) = uint8(v759)
												v761 = int32(4)
												v766 = v716 - v761
												if v766 != 0 {
													v713 = v713 + v761
													v715 = v715 + v761
													v716 = v766
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.B2i32(base.Ui32(v606) < base.Ui32(v604+v607))&base.B2i32(base.Ui32(v604) < base.Ui32(v606+v607)) != 0 {
											v642 = v604
											v644 = v606
											v645 = v607
											v649 = v645 & int32(3)
											if v649 != 0 {
												v655 = v642
												v656 = v649
												v657 = v644
												for {
													v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
													v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
													v677 = v675 ^ v676
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v677)
													v679 = int32(1)
													v680 = v655 + v679
													v682 = v657 + v679
													v684 = v656 - v679
													if v684 != 0 {
														v655 = v680
														v656 = v684
														v657 = v682
														continue
													} else {
														break
													}
													break
												}
												v688 = v680
												v690 = v682
												v691 = v645 & int32(12)
											} else {
												v688 = v642
												v690 = v644
												v691 = v645
											}
											if base.Ui32(v645-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v713 = v688
												v715 = v690
												v716 = v691
												for {
													v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
													v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 1))))
													v735 = v733 ^ v734
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v735)
													v737 = int32(1)
													v738 = v713 + v737
													v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))))
													v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v737)), 0, 1))))
													v743 = v739 ^ v742
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v743)
													v745 = int32(2)
													v746 = v713 + v745
													v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
													v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v745)), 0, 1))))
													v751 = v747 ^ v750
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v751)
													v753 = int32(3)
													v754 = v713 + v753
													v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
													v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v753)), 0, 1))))
													v759 = v755 ^ v758
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))) = uint8(v759)
													v761 = int32(4)
													v766 = v716 - v761
													if v766 != 0 {
														v713 = v713 + v761
														v715 = v715 + v761
														v716 = v766
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v631 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 8)))
											v632 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 8))) = v631 ^ v632
											v636 = v607 & int32(8)
											if v607 == v636 {
											} else {
												v642 = v604 + v636
												v644 = v636 + v606
												v645 = v607 & int32(3)
												v649 = v645 & int32(3)
												if v649 != 0 {
													v655 = v642
													v656 = v649
													v657 = v644
													for {
														v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
														v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
														v677 = v675 ^ v676
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v677)
														v679 = int32(1)
														v680 = v655 + v679
														v682 = v657 + v679
														v684 = v656 - v679
														if v684 != 0 {
															v655 = v680
															v656 = v684
															v657 = v682
															continue
														} else {
															break
														}
														break
													}
													v688 = v680
													v690 = v682
													v691 = v645 & int32(12)
												} else {
													v688 = v642
													v690 = v644
													v691 = v645
												}
												if base.Ui32(v645-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v713 = v688
													v715 = v690
													v716 = v691
													for {
														v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
														v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 1))))
														v735 = v733 ^ v734
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v735)
														v737 = int32(1)
														v738 = v713 + v737
														v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))))
														v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v737)), 0, 1))))
														v743 = v739 ^ v742
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v743)
														v745 = int32(2)
														v746 = v713 + v745
														v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
														v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v745)), 0, 1))))
														v751 = v747 ^ v750
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v751)
														v753 = int32(3)
														v754 = v713 + v753
														v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
														v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v753)), 0, 1))))
														v759 = v755 ^ v758
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))) = uint8(v759)
														v761 = int32(4)
														v766 = v716 - v761
														if v766 != 0 {
															v713 = v713 + v761
															v715 = v715 + v761
															v716 = v766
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
								v604 = v55
								v606 = l0
								v607 = int32(8)
								if base.Ui32(v607) < base.Ui32(int32(8)) {
									v642 = v604
									v644 = v606
									v645 = v607
									v649 = v645 & int32(3)
									if v649 != 0 {
										v655 = v642
										v656 = v649
										v657 = v644
										for {
											v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
											v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
											v677 = v675 ^ v676
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v677)
											v679 = int32(1)
											v680 = v655 + v679
											v682 = v657 + v679
											v684 = v656 - v679
											if v684 != 0 {
												v655 = v680
												v656 = v684
												v657 = v682
												continue
											} else {
												break
											}
											break
										}
										v688 = v680
										v690 = v682
										v691 = v645 & int32(12)
									} else {
										v688 = v642
										v690 = v644
										v691 = v645
									}
									if base.Ui32(v645-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v713 = v688
										v715 = v690
										v716 = v691
										for {
											v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
											v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 1))))
											v735 = v733 ^ v734
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v735)
											v737 = int32(1)
											v738 = v713 + v737
											v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))))
											v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v737)), 0, 1))))
											v743 = v739 ^ v742
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v743)
											v745 = int32(2)
											v746 = v713 + v745
											v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
											v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v745)), 0, 1))))
											v751 = v747 ^ v750
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v751)
											v753 = int32(3)
											v754 = v713 + v753
											v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
											v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v753)), 0, 1))))
											v759 = v755 ^ v758
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))) = uint8(v759)
											v761 = int32(4)
											v766 = v716 - v761
											if v766 != 0 {
												v713 = v713 + v761
												v715 = v715 + v761
												v716 = v766
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.B2i32(base.Ui32(v606) < base.Ui32(v604+v607))&base.B2i32(base.Ui32(v604) < base.Ui32(v606+v607)) != 0 {
										v642 = v604
										v644 = v606
										v645 = v607
										v649 = v645 & int32(3)
										if v649 != 0 {
											v655 = v642
											v656 = v649
											v657 = v644
											for {
												v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
												v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
												v677 = v675 ^ v676
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v677)
												v679 = int32(1)
												v680 = v655 + v679
												v682 = v657 + v679
												v684 = v656 - v679
												if v684 != 0 {
													v655 = v680
													v656 = v684
													v657 = v682
													continue
												} else {
													break
												}
												break
											}
											v688 = v680
											v690 = v682
											v691 = v645 & int32(12)
										} else {
											v688 = v642
											v690 = v644
											v691 = v645
										}
										if base.Ui32(v645-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v713 = v688
											v715 = v690
											v716 = v691
											for {
												v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
												v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 1))))
												v735 = v733 ^ v734
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v735)
												v737 = int32(1)
												v738 = v713 + v737
												v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))))
												v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v737)), 0, 1))))
												v743 = v739 ^ v742
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v743)
												v745 = int32(2)
												v746 = v713 + v745
												v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
												v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v745)), 0, 1))))
												v751 = v747 ^ v750
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v751)
												v753 = int32(3)
												v754 = v713 + v753
												v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
												v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v753)), 0, 1))))
												v759 = v755 ^ v758
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))) = uint8(v759)
												v761 = int32(4)
												v766 = v716 - v761
												if v766 != 0 {
													v713 = v713 + v761
													v715 = v715 + v761
													v716 = v766
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v631 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 8)))
										v632 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 8))) = v631 ^ v632
										v636 = v607 & int32(8)
										if v607 == v636 {
										} else {
											v642 = v604 + v636
											v644 = v636 + v606
											v645 = v607 & int32(3)
											v649 = v645 & int32(3)
											if v649 != 0 {
												v655 = v642
												v656 = v649
												v657 = v644
												for {
													v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
													v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))))
													v677 = v675 ^ v676
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))) = uint8(v677)
													v679 = int32(1)
													v680 = v655 + v679
													v682 = v657 + v679
													v684 = v656 - v679
													if v684 != 0 {
														v655 = v680
														v656 = v684
														v657 = v682
														continue
													} else {
														break
													}
													break
												}
												v688 = v680
												v690 = v682
												v691 = v645 & int32(12)
											} else {
												v688 = v642
												v690 = v644
												v691 = v645
											}
											if base.Ui32(v645-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v713 = v688
												v715 = v690
												v716 = v691
												for {
													v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
													v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 1))))
													v735 = v733 ^ v734
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v735)
													v737 = int32(1)
													v738 = v713 + v737
													v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))))
													v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v737)), 0, 1))))
													v743 = v739 ^ v742
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 1))) = uint8(v743)
													v745 = int32(2)
													v746 = v713 + v745
													v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
													v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v745)), 0, 1))))
													v751 = v747 ^ v750
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v751)
													v753 = int32(3)
													v754 = v713 + v753
													v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))))
													v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v753)), 0, 1))))
													v759 = v755 ^ v758
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 1))) = uint8(v759)
													v761 = int32(4)
													v766 = v716 - v761
													if v766 != 0 {
														v713 = v713 + v761
														v715 = v715 + v761
														v716 = v766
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
						v790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v790
						v792 = int32(8)
						v797 = v66 - int32(1)
						if v797 != 0 {
							v55 = v55 + v792
							v56 = v56 + v792
							v66 = v797
							continue
						} else {
							break
						}
						break
					}
					v809 = v35
				}
			}
		}
	}
	m.G0 = v26 + int32(16)
	return v809
}
func F_wc_Dh_ffdhe2048_Get(m *base.Module) int32 {
	return int32(18535240)
}
func F_wc_EccPublicKeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	v6 = F_SetEccPublicKey(m, l1, l0, l2, l3, int32(0))
	return v6
}
func F_wc_FreeCertList(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	if v8 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	F_wolfSSL_Free(m, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	F_wolfSSL_Free(m, v4)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L9
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	if v7 != 0 {
		v4 = v7
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
}
func F_wc_FreeDhKey(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	if l0 != 0 {
		if l0 != 0 {
			v3 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
			if v3 == int32(0) {
			} else {
				v7 = v3 << (uint(int32(2)) % 32)
				if v7 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(8), int32(0), v7)
				}
			}
			v15 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v15)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v15
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v15)
		} else {
		}
		v23 = l0 + int32(2060)
		if v23 != 0 {
			v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
			if v25 == int32(0) {
			} else {
				v29 = v25 << (uint(int32(2)) % 32)
				if v29 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(2068), int32(0), v29)
				}
			}
			v37 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))) = uint16(v37)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v37
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 1))) = uint8(v37)
		} else {
		}
		v45 = l0 + int32(4120)
		if v45 != 0 {
			v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))))
			if v47 == int32(0) {
			} else {
				v51 = v47 << (uint(int32(2)) % 32)
				if v51 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(4128), int32(0), v51)
				}
			}
			v59 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))) = uint16(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = v59
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 1))) = uint8(v59)
		} else {
		}
	} else {
	}
	return int32(0)
}
func F_wc_FreeMutex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if int32(128) < v6 {
		v10 = int32(-106)
	} else {
		v10 = int32(0)
	}
	return v10
}
func F_wc_GetDecodedCertSerial(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v6 = int32(-173)
	if l0 == int32(0) {
		v31 = v6
	} else {
		if l2 == int32(0) {
			v31 = v6
		} else {
			if l1 == int32(0) {
				v26 = int32(-202)
				v28 = l0 + int32(892)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29
				v31 = v26
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if base.Ui32(v18) < base.Ui32(v17) {
					v31 = int32(-132)
				} else {
					if v17 != 0 {
						base.MemoryCopy(m, l1, l0+int32(860), v17)
					} else {
					}
					v26 = int32(0)
					v28 = l0 + int32(892)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29
					v31 = v26
				}
			}
		}
	}
	return v31
}
func F_wc_GmacVerify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v228, v228__h uint64
	_, _ = v228, v228__h
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v379 int32
	_ = v379
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v422 int32
	_ = v422
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v508 int32
	_ = v508
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v551 int32
	_ = v551
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v623 int32
	_ = v623
	var v629 int32
	_ = v629
	var v637 int32
	_ = v637
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v680 int32
	_ = v680
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v750 int32
	_ = v750
	var v759 int32
	_ = v759
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v815 int32
	_ = v815
	var v824 int32
	_ = v824
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v922 int32
	_ = v922
	var v928 int32
	_ = v928
	var v936 int32
	_ = v936
	var v945 int32
	_ = v945
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v962 int32
	_ = v962
	var v969 int32
	_ = v969
	var v975 int32
	_ = v975
	var v983 int32
	_ = v983
	var v992 int32
	_ = v992
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1016 int32
	_ = v1016
	var v1022 int32
	_ = v1022
	var v1030 int32
	_ = v1030
	var v1039 int32
	_ = v1039
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1063 int32
	_ = v1063
	var v1069 int32
	_ = v1069
	var v1077 int32
	_ = v1077
	var v1086 int32
	_ = v1086
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1110 int32
	_ = v1110
	var v1116 int32
	_ = v1116
	var v1124 int32
	_ = v1124
	var v1133 int32
	_ = v1133
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1150 int32
	_ = v1150
	var v1157 int32
	_ = v1157
	var v1163 int32
	_ = v1163
	var v1171 int32
	_ = v1171
	var v1180 int32
	_ = v1180
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1227 int32
	_ = v1227
	var v1235 int32
	_ = v1235
	var v1244 int32
	_ = v1244
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1262 int32
	_ = v1262
	var v1283 int32
	_ = v1283
	var v1574 int32
	_ = v1574
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1586 int32
	_ = v1586
	var v1595 int32
	_ = v1595
	var v1598 int32
	_ = v1598
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	v12, v12__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(352)
	m.G0 = v15
	v17 = int32(-173)
	if l0 == int32(0) {
		v1607 = v17
	} else {
		if l2 == int32(0) {
			v1607 = v17
		} else {
			v22 = int32(0)
			if base.B2i32(l4 == v22)&base.B2i32(l5 != v22) != 0 {
				v1607 = v17
			} else {
				if l6 == int32(0) {
					v1607 = v17
				} else {
					if base.Ui32(l7-int32(17)) < base.Ui32(int32(-16)) {
						v1607 = v17
					} else {
						base.MemoryFill(m, v15, int32(0), int32(336))
						v36 = int32(16)
						v37 = l1 - v36
						if base.Ui32(v36) < base.Ui32(v37) {
							v1600 = v17
						} else {
							if int32(1)<<(uint(v37)%32)&int32(65793) == int32(0) {
								v1600 = v17
							} else {
								v46 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 324, 4))) = v46
								v48, v48__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v15, int32(308), v48, v48__h)
								v51 = int32(336)
								base.Simd_p_v128_store(m, v15, v51, v12, v12__h)
								v54 = v15 + v51
								v67 = int32(-173)
								v68 = int32(16)
								v69 = l1 - v68
								if base.Ui32(v68) < base.Ui32(v69) {
									v1574 = v67
								} else {
									if int32(1)<<(uint(v69)%32)&int32(65793) == int32(0) {
										v1574 = v67
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 244, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 328, 4))) = int32(0)
										v82 = int32(base.Ui32(l1) >> (uint(int32(2)) % 32))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 240, 4))) = v82 + int32(6)
										v87 = v15 + int32(248)
										if v54 != 0 {
											v88 = int32(0)
											base.Simd_p_fx0(m, v54, v87)
										} else {
											v92, v92__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v87, int32(0), v92, v92__h)
										}
										v95 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 328, 4))) = v95
										v98 = base.B2i32(l1 == v95)
										if v98 == v95 {
											base.MemoryCopy(m, v15, l0, l1)
										} else {
										}
										if v82 != 0 {
											if base.Ui32(int32(16)) <= base.Ui32(l1) {
												v105 = v82 & int32(60)
												v109 = v15
												v112 = v105
												for {
													v122 = int32(0)
													base.Simd_p_fx41(m, v109, v48, v48__h)
													v131 = v112 - int32(4)
													if v131 != 0 {
														v109 = v109 + int32(16)
														v112 = v131
														continue
													} else {
														break
													}
													break
												}
												if v82 == v105 {
												} else {
													v141 = v105
													v156 = v15 + v141<<(uint(int32(2))%32)
													v160 = v82 - v141
													for {
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
														v175 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(base.Ui32((v169^base.I32_rotr(v169, int32(16)))&int32(-16711936))>>(uint(v175)%32)) ^ base.I32_rotr(v169, v175)
														v184 = v160 - int32(1)
														if v184 != 0 {
															v156 = v156 + int32(4)
															v160 = v184
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												v141 = v46
												v156 = v15 + v141<<(uint(int32(2))%32)
												v160 = v82 - v141
												for {
													v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
													v175 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(base.Ui32((v169^base.I32_rotr(v169, int32(16)))&int32(-16711936))>>(uint(v175)%32)) ^ base.I32_rotr(v169, v175)
													v184 = v160 - int32(1)
													if v184 != 0 {
														v156 = v156 + int32(4)
														v160 = v184
														continue
													} else {
														break
													}
													break
												}
											}
											if v98 == int32(0) {
												base.MemoryCopy(m, v15, l0, l1)
											} else {
											}
											if base.Ui32(int32(16)) <= base.Ui32(l1) {
												v208 = v82 & int32(60)
												v212 = v15
												v215 = v208
												for {
													v225 = int32(0)
													base.Simd_p_fx41(m, v212, v48, v48__h)
													v234 = v215 - int32(4)
													if v234 != 0 {
														v212 = v212 + int32(16)
														v215 = v234
														continue
													} else {
														break
													}
													break
												}
												if v208 == v82 {
												} else {
													v237 = v208
													v259 = v15 + v237<<(uint(int32(2))%32)
													v263 = v82 - v237
													for {
														v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
														v278 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(base.Ui32((v272^base.I32_rotr(v272, int32(16)))&int32(-16711936))>>(uint(v278)%32)) ^ base.I32_rotr(v272, v278)
														v287 = v263 - int32(1)
														if v287 != 0 {
															v259 = v259 + int32(4)
															v263 = v287
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												v237 = int32(0)
												v259 = v15 + v237<<(uint(int32(2))%32)
												v263 = v82 - v237
												for {
													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
													v278 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(base.Ui32((v272^base.I32_rotr(v272, int32(16)))&int32(-16711936))>>(uint(v278)%32)) ^ base.I32_rotr(v272, v278)
													v287 = v263 - int32(1)
													if v287 != 0 {
														v259 = v259 + int32(4)
														v263 = v287
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											if l1 == v95 {
											} else {
												base.MemoryCopy(m, v15, l0, l1)
											}
										}
										switch l1 - int32(16) {
										case 0:
											v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
											v308 = int32(15929008)
											v309 = int32(15931056)
											v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
											v311 = int32(14)
											v313 = int32(1020)
											v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v310)>>(uint(v311)%32))&v313)), 3, 1))))
											v317 = int32(24)
											v321 = int32(15932080)
											v322 = int32(6)
											v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v310)>>(uint(v322)%32))&v313)), 2, 1))))
											v328 = int32(16)
											v331 = int32(255)
											v333 = int32(2)
											v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v310&v331<<(uint(v333)%32))), 1, 1))))
											v337 = int32(8)
											v341 = int32(15930032)
											v342 = int32(22)
											v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v310)>>(uint(v342)%32))&v313)), 0, 1))))
											v348 = v307 ^ v316<<(uint(v317)%32) ^ v327<<(uint(v328)%32) ^ v336<<(uint(v337)%32) ^ v347
											v350 = v348 ^ int32(16777216)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v350
											v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
											v353 = v350 ^ v352
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v353
											v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
											v356 = v355 ^ v353
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v356
											v358 = v310 ^ v356
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v358
											v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v358)>>(uint(v342)%32))&v313)), 0, 1))))
											v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v358)>>(uint(v322)%32))&v313)), 2, 1))))
											v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v358)>>(uint(v311)%32))&v313)), 3, 1))))
											v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v358&v331<<(uint(v333)%32))), 1, 1))))
											v393 = v348 ^ (v365 | (v371<<(uint(v328)%32) | v379<<(uint(v317)%32) | v388<<(uint(v337)%32)))
											v395 = v393 ^ int32(50331648)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v395
											v397 = v395 ^ v355
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v397
											v399 = v353 ^ v395
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v399
											v401 = v358 ^ v397
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v401
											v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v401)>>(uint(v342)%32))&v313)), 0, 1))))
											v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v401)>>(uint(v322)%32))&v313)), 2, 1))))
											v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v401)>>(uint(v311)%32))&v313)), 3, 1))))
											v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v401&v331<<(uint(v333)%32))), 1, 1))))
											v436 = v393 ^ (v408 | (v414<<(uint(v328)%32) | v422<<(uint(v317)%32) | v431<<(uint(v337)%32)))
											v438 = v436 ^ int32(117440512)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v438
											v440 = v438 ^ v399
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v440
											v442 = v440 ^ v358
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v442
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v440 ^ v397
											v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v442)>>(uint(v342)%32))&v313)), 0, 1))))
											v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v442)>>(uint(v322)%32))&v313)), 2, 1))))
											v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v442)>>(uint(v311)%32))&v313)), 3, 1))))
											v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v442&v331<<(uint(v333)%32))), 1, 1))))
											v479 = v436 ^ (v451 | (v457<<(uint(v328)%32) | v465<<(uint(v317)%32) | v474<<(uint(v337)%32)))
											v481 = v479 ^ int32(251658240)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v481
											v483 = v397 ^ v481
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v483
											v485 = v440 ^ v481
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4))) = v485
											v487 = v442 ^ v483
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4))) = v487
											v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v487)>>(uint(v342)%32))&v313)), 0, 1))))
											v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v487)>>(uint(v322)%32))&v313)), 2, 1))))
											v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v487)>>(uint(v311)%32))&v313)), 3, 1))))
											v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v487&v331<<(uint(v333)%32))), 1, 1))))
											v522 = v479 ^ (v494 | (v500<<(uint(v328)%32) | v508<<(uint(v317)%32) | v517<<(uint(v337)%32)))
											v524 = v522 ^ int32(520093696)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v524
											v526 = v524 ^ v485
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4))) = v526
											v528 = v526 ^ v442
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = v528
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = v526 ^ v483
											v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v528)>>(uint(v342)%32))&v313)), 0, 1))))
											v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v528)>>(uint(v322)%32))&v313)), 2, 1))))
											v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v528)>>(uint(v311)%32))&v313)), 3, 1))))
											v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v528&v331<<(uint(v333)%32))), 1, 1))))
											v565 = v522 ^ (v537 | (v543<<(uint(v328)%32) | v551<<(uint(v317)%32) | v560<<(uint(v337)%32)))
											v567 = v565 ^ int32(1056964608)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = v567
											v569 = v483 ^ v567
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = v569
											v571 = v526 ^ v567
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = v571
											v573 = v528 ^ v569
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4))) = v573
											v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v573)>>(uint(v342)%32))&v313)), 0, 1))))
											v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v573)>>(uint(v322)%32))&v313)), 2, 1))))
											v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v573)>>(uint(v311)%32))&v313)), 3, 1))))
											v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v573&v331<<(uint(v333)%32))), 1, 1))))
											v608 = v565 ^ (v580 | (v586<<(uint(v328)%32) | v594<<(uint(v317)%32) | v603<<(uint(v337)%32)))
											v610 = v608 ^ int32(2130706432)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4))) = v610
											v612 = v610 ^ v571
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4))) = v612
											v614 = v528 ^ v612
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4))) = v614
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 4))) = v569 ^ v612
											v623 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v614)>>(uint(v342)%32))&v313)), 0, 1))))
											v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v614)>>(uint(v322)%32))&v313)), 2, 1))))
											v637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v614)>>(uint(v311)%32))&v313)), 3, 1))))
											v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v614&v331<<(uint(v333)%32))), 1, 1))))
											v651 = v608 ^ (v623 | (v629<<(uint(v328)%32) | v637<<(uint(v317)%32) | v646<<(uint(v337)%32)))
											v653 = v651 ^ int32(-16777216)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4))) = v653
											v655 = v569 ^ v653
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = v655
											v657 = v612 ^ v653
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v657
											v659 = v614 ^ v655
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = v659
											v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+int32(base.Ui32(v659)>>(uint(v342)%32))&v313)), 0, 1))))
											v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(base.Ui32(v659)>>(uint(v322)%32))&v313)), 2, 1))))
											v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(base.Ui32(v659)>>(uint(v311)%32))&v313)), 3, 1))))
											v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v659&v331<<(uint(v333)%32))), 1, 1))))
											v694 = v651 ^ (v666 | (v672<<(uint(v328)%32) | v680<<(uint(v317)%32) | v689<<(uint(v337)%32)))
											v696 = v694 ^ int32(-469762048)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 4))) = v696
											v698 = v696 ^ v657
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4))) = v698
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4))) = v655 ^ v698
											v707 = v614 ^ v698
											v1205 = v707
											v1206 = v707
											v1207 = v655
											v1208 = v698
											v1210 = int32(172)
											v1211 = v694
											v1212 = int32(168)
											v1213 = int32(164)
											v1214 = int32(156)
											v1215 = int32(-771751936)
											v1217 = int32(160)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1214)), 0, 4))) = v1206
											v1221 = int32(15929008)
											v1224 = int32(1020)
											v1227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+int32(base.Ui32(v1206)>>(uint(int32(6))%32))&v1224)), 3074, 1))))
											v1235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+int32(base.Ui32(v1206)>>(uint(int32(14))%32))&v1224)), 2051, 1))))
											v1244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+v1206&int32(255)<<(uint(int32(2))%32))), 1, 1))))
											v1253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+int32(base.Ui32(v1206)>>(uint(int32(22))%32))&v1224)), 1024, 1))))
											v1256 = v1211 ^ (v1227<<(uint(int32(16))%32) | v1235<<(uint(int32(24))%32) | v1244<<(uint(int32(8))%32) | v1253) ^ v1215
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1217)), 0, 4))) = v1256
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1213)), 0, 4))) = v1256 ^ v1208
											v1262 = v1256 ^ v1207
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1212)), 0, 4))) = v1262
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1210)), 0, 4))) = v1205 ^ v1262
										default:
										case 8:
											v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
											v859 = int32(15929008)
											v860 = int32(15931056)
											v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
											v862 = int32(14)
											v864 = int32(1020)
											v867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(base.Ui32(v861)>>(uint(v862)%32))&v864)), 3, 1))))
											v868 = int32(24)
											v872 = int32(15932080)
											v873 = int32(6)
											v878 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(base.Ui32(v861)>>(uint(v873)%32))&v864)), 2, 1))))
											v879 = int32(16)
											v882 = int32(255)
											v884 = int32(2)
											v887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v861&v882<<(uint(v884)%32))), 1, 1))))
											v888 = int32(8)
											v892 = int32(15930032)
											v893 = int32(22)
											v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(base.Ui32(v861)>>(uint(v893)%32))&v864)), 0, 1))))
											v899 = v858 ^ v867<<(uint(v868)%32) ^ v878<<(uint(v879)%32) ^ v887<<(uint(v888)%32) ^ v898
											v901 = v899 ^ int32(16777216)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v901
											v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
											v904 = v901 ^ v903
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v904
											v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
											v907 = v906 ^ v904
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v907
											v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
											v910 = v909 ^ v907
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v910
											v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
											v913 = v912 ^ v910
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v913
											v915 = v861 ^ v913
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v915
											v922 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(base.Ui32(v915)>>(uint(v893)%32))&v864)), 0, 1))))
											v928 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(base.Ui32(v915)>>(uint(v873)%32))&v864)), 2, 1))))
											v936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(base.Ui32(v915)>>(uint(v862)%32))&v864)), 3, 1))))
											v945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v915&v882<<(uint(v884)%32))), 1, 1))))
											v950 = v899 ^ (v922 | (v928<<(uint(v879)%32) | v936<<(uint(v868)%32) | v945<<(uint(v888)%32)))
											v952 = v950 ^ int32(50331648)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v952
											v954 = v952 ^ v906
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v954
											v956 = v904 ^ v952
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v956
											v958 = v954 ^ v912
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v958
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v954 ^ v910
											v962 = v915 ^ v958
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4))) = v962
											v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(base.Ui32(v962)>>(uint(v893)%32))&v864)), 0, 1))))
											v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(base.Ui32(v962)>>(uint(v873)%32))&v864)), 2, 1))))
											v983 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(base.Ui32(v962)>>(uint(v862)%32))&v864)), 3, 1))))
											v992 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v962&v882<<(uint(v884)%32))), 1, 1))))
											v997 = v950 ^ (v969 | (v975<<(uint(v879)%32) | v983<<(uint(v868)%32) | v992<<(uint(v888)%32)))
											v999 = v997 ^ int32(117440512)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v999
											v1001 = v999 ^ v956
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4))) = v1001
											v1003 = v910 ^ v1001
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4))) = v1003
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v954 ^ v1001
											v1007 = v915 ^ v1003
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = v1007
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = v1003 ^ v958
											v1016 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(base.Ui32(v1007)>>(uint(v893)%32))&v864)), 0, 1))))
											v1022 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(base.Ui32(v1007)>>(uint(v873)%32))&v864)), 2, 1))))
											v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(base.Ui32(v1007)>>(uint(v862)%32))&v864)), 3, 1))))
											v1039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v1007&v882<<(uint(v884)%32))), 1, 1))))
											v1044 = v997 ^ (v1016 | (v1022<<(uint(v879)%32) | v1030<<(uint(v868)%32) | v1039<<(uint(v888)%32)))
											v1046 = v1044 ^ int32(251658240)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = v1046
											v1048 = v1046 ^ v912
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4))) = v1048
											v1050 = v954 ^ v1046
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = v1050
											v1052 = v1001 ^ v1046
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = v1052
											v1054 = v1007 ^ v1048
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4))) = v1054
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4))) = v1003 ^ v1050
											v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(base.Ui32(v1054)>>(uint(v893)%32))&v864)), 0, 1))))
											v1069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(base.Ui32(v1054)>>(uint(v873)%32))&v864)), 2, 1))))
											v1077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(base.Ui32(v1054)>>(uint(v862)%32))&v864)), 3, 1))))
											v1086 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v1054&v882<<(uint(v884)%32))), 1, 1))))
											v1091 = v1044 ^ (v1063 | (v1069<<(uint(v879)%32) | v1077<<(uint(v868)%32) | v1086<<(uint(v888)%32)))
											v1093 = v1091 ^ int32(520093696)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 4))) = v1093
											v1095 = v1052 ^ v1093
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4))) = v1095
											v1097 = v915 ^ v1095
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4))) = v1097
											v1099 = v1003 ^ v1095
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v1099
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4))) = v1095 ^ v1050
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4))) = v1099 ^ v1048
											v1110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(base.Ui32(v1097)>>(uint(v893)%32))&v864)), 0, 1))))
											v1116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(base.Ui32(v1097)>>(uint(v873)%32))&v864)), 2, 1))))
											v1124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(base.Ui32(v1097)>>(uint(v862)%32))&v864)), 3, 1))))
											v1133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v1097&v882<<(uint(v884)%32))), 1, 1))))
											v1138 = v1091 ^ (v1110 | (v1116<<(uint(v879)%32) | v1124<<(uint(v868)%32) | v1133<<(uint(v888)%32)))
											v1140 = v1138 ^ int32(1056964608)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 4))) = v1140
											v1142 = v1140 ^ v1050
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4))) = v1142
											v1144 = v1140 ^ v1095
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4))) = v1144
											v1146 = v1142 ^ v1048
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4))) = v1146
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = v1142 ^ v1099
											v1150 = v1097 ^ v1146
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4))) = v1150
											v1157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(base.Ui32(v1150)>>(uint(v893)%32))&v864)), 0, 1))))
											v1163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(base.Ui32(v1150)>>(uint(v873)%32))&v864)), 2, 1))))
											v1171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860+int32(base.Ui32(v1150)>>(uint(v862)%32))&v864)), 3, 1))))
											v1180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+v1150&v882<<(uint(v884)%32))), 1, 1))))
											v1185 = v1138 ^ (v1157 | (v1163<<(uint(v879)%32) | v1171<<(uint(v868)%32) | v1180<<(uint(v888)%32)))
											v1187 = v1185 ^ int32(2130706432)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 168, 4))) = v1187
											v1189 = v1187 ^ v1144
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v1189
											v1191 = v1189 ^ v1099
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v1191
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4))) = v1142 ^ v1189
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4))) = v1191 ^ v1146
											v1205 = v1191
											v1206 = v1191 ^ v1097
											v1207 = v1142
											v1208 = v1189
											v1210 = int32(204)
											v1211 = v1185
											v1212 = int32(200)
											v1213 = int32(196)
											v1214 = int32(188)
											v1215 = int32(-16777216)
											v1217 = int32(192)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1214)), 0, 4))) = v1206
											v1221 = int32(15929008)
											v1224 = int32(1020)
											v1227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+int32(base.Ui32(v1206)>>(uint(int32(6))%32))&v1224)), 3074, 1))))
											v1235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+int32(base.Ui32(v1206)>>(uint(int32(14))%32))&v1224)), 2051, 1))))
											v1244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+v1206&int32(255)<<(uint(int32(2))%32))), 1, 1))))
											v1253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221+int32(base.Ui32(v1206)>>(uint(int32(22))%32))&v1224)), 1024, 1))))
											v1256 = v1211 ^ (v1227<<(uint(int32(16))%32) | v1235<<(uint(int32(24))%32) | v1244<<(uint(int32(8))%32) | v1253) ^ v1215
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1217)), 0, 4))) = v1256
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1213)), 0, 4))) = v1256 ^ v1208
											v1262 = v1256 ^ v1207
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1212)), 0, 4))) = v1262
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v1210)), 0, 4))) = v1205 ^ v1262
										case 16:
											v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
											v713 = v710
											v714 = int32(-192)
											v720 = int32(15933104)
											for {
												v728 = v15 + v714
												v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 4)))
												v732 = int32(15929008)
												v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(220))), 0, 4)))
												v738 = int32(1020)
												v741 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(base.Ui32(v735)>>(uint(int32(14))%32))&v738)), 2051, 1))))
												v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(base.Ui32(v735)>>(uint(int32(6))%32))&v738)), 3074, 1))))
												v759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+v735&int32(255)<<(uint(int32(2))%32))), 1, 1))))
												v768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732+int32(base.Ui32(v735)>>(uint(int32(22))%32))&v738)), 1024, 1))))
												v770 = v731 ^ (v741<<(uint(int32(24))%32) ^ v713 ^ v750<<(uint(int32(16))%32) ^ v759<<(uint(int32(8))%32) ^ v768)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(224))), 0, 4))) = v770
												v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(196))), 0, 4)))
												v777 = v776 ^ v770
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(228))), 0, 4))) = v777
												v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(200))), 0, 4)))
												v784 = v783 ^ v777
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(232))), 0, 4))) = v784
												v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(204))), 0, 4)))
												v791 = v790 ^ v784
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(236))), 0, 4))) = v791
												if v714 == int32(0) {
													break
												} else {
													v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(208))), 0, 4)))
													v800 = int32(15929008)
													v803 = int32(1020)
													v806 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+int32(base.Ui32(v791)>>(uint(int32(22))%32))&v803)), 2051, 1))))
													v815 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+int32(base.Ui32(v791)>>(uint(int32(14))%32))&v803)), 3074, 1))))
													v824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+int32(base.Ui32(v791)>>(uint(int32(6))%32))&v803)), 1, 1))))
													v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+v791&int32(255)<<(uint(int32(2))%32))), 1024, 1))))
													v834 = v799 ^ v806<<(uint(int32(24))%32) ^ v815<<(uint(int32(16))%32) ^ v824<<(uint(int32(8))%32) ^ v833
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(240))), 0, 4))) = v834
													v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(212))), 0, 4)))
													v841 = v840 ^ v834
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(244))), 0, 4))) = v841
													v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(216))), 0, 4)))
													v848 = v847 ^ v841
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(248))), 0, 4))) = v848
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+int32(252))), 0, 4))) = v735 ^ v848
													v713 = v770
													v714 = v714 + int32(32)
													v720 = v720 + int32(4)
													continue
												}
												break
											}
										}
										v1283 = base.AtomicFence(m)
										v1574 = int32(0)
									}
								}
								if v1574 != 0 {
									v1600 = v1574
								} else {
									v1581 = int32(-226)
									v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 240, 4)))
									if base.Ui32(int32(15)) < base.Ui32(v1582) {
										v1600 = v1581
									} else {
										v1586 = int32(base.Ui32(v1582) >> (uint(int32(1)) % 32))
										if v1586 == int32(0) {
											v1600 = v1581
										} else {
											F_AesEncrypt_C(m, v15, v15+int32(336), v15+int32(292), v1586, int32(18995896))
											mBase = m.M
											v1595 = int32(0)
											v1598 = F_wc_AesGcmDecrypt(m, v15, v1595, v1595, v1595, l2, l3, l6, l7, l4, l5)
											mBase = m.M
											v1600 = v1598
										}
									}
								}
							}
						}
						v1601 = base.AtomicFence(m)
						base.MemoryFill(m, v15, int32(0), int32(336))
						v1605 = base.AtomicFence(m)
						v1607 = v1600
					}
				}
			}
		}
	}
	m.G0 = v15 + int32(352)
	return v1607
}
func F_wc_HKDF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	v10 = int32(0)
	v13, v13__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(688)
	m.G0 = v16
	v20 = l0 - int32(3)
	if base.Ui32(v20) <= base.Ui32(int32(5)) {
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(15986344))), 0, 1))))
		if l3 == int32(0) {
			if v25 != 0 {
				base.MemoryFill(m, v16+int32(624), int32(0), v25)
			} else {
			}
			v34 = v16 + int32(624)
			v35 = v25
		} else {
			v34 = l3
			v35 = l4
		}
		v37 = v16 - int32(-64)
		v38 = int32(0)
		base.MemoryFill(m, v37, v38, int32(552))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 608, 4))) = v10
		v45 = F_wc_HmacSetKey_ex(m, v37, l0, v34, v35, int32(1))
		mBase = m.M
		if v45 == v38 {
			v50 = F_wc_HmacUpdate(m, v16-int32(-64), l1, l2)
			mBase = m.M
			if v50 == int32(0) {
				v58 = v16 - int32(-64)
				v59 = F_wc_HmacFinal(m, v58, v16)
				mBase = m.M
				F_wc_HmacFree(m, v58)
				mBase = m.M
				if v59 != 0 {
					v64 = v59
				} else {
					v63 = F_wc_HKDF_Expand_ex(m, l0, v16, v25, l5, l6, l7, l8, v10, v16)
					mBase = m.M
					v64 = v63
				}
			} else {
				v53 = v50
				F_wc_HmacFree(m, v16-int32(-64))
				mBase = m.M
				v64 = v53
			}
		} else {
			v53 = v45
			F_wc_HmacFree(m, v16-int32(-64))
			mBase = m.M
			v64 = v53
		}
		v65 = base.AtomicFence(m)
		v66, v66__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v16, int32(48), v66, v66__h)
		base.Simd_p_v128_store(m, v16, int32(32), v13, v13__h)
		base.Simd_p_v128_store(m, v16, int32(16), v13, v13__h)
		base.Simd_p_v128_store(m, v16, int32(0), v13, v13__h)
		v75 = base.AtomicFence(m)
		v79 = v64
	} else {
		v79 = int32(-173)
	}
	m.G0 = v16 + int32(688)
	return v79
}
func F_wc_InitMd5_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8, v8__h = 0xefcdab8967452301, 0x1032547698badcfe
		base.Simd_p_v128_store(m, l0, int32(76), v8, v8__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = l1
		v12 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		return v12
	}
}
func F_wc_InitRsaKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	if l0 == int32(0) {
		return int32(-173)
	} else {
		base.MemoryFill(m, l0, int32(0), int32(16508))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16480, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16488, 4))) = int32(-1)
		v16 = l0 + int32(2060)
		if l0 != 0 {
			v21 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v21)
			v27 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v27)
		} else {
		}
		if v16 != 0 {
			v29 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v29
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v29)
			v35 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))) = uint16(v35)
		} else {
		}
		v72 = l0 + int32(4120)
		v74 = l0 + int32(6180)
		v76 = l0 + int32(8240)
		v78 = l0 + int32(10300)
		v80 = l0 + int32(12360)
		v82 = l0 + int32(14420)
		if v72 != 0 {
			v83 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))) = uint16(v83)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v83
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v83)
			v89 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2, 2))) = uint16(v89)
		} else {
		}
		if v74 != 0 {
			v91 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v91)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v91
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v91)
			v97 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))) = uint16(v97)
		} else {
		}
		if v76 != 0 {
			v99 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))) = uint16(v99)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v99
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 1))) = uint8(v99)
			v105 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 2))) = uint16(v105)
		} else {
		}
		if v78 != 0 {
			v107 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v107)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = v107
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 1))) = uint8(v107)
			v113 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 2, 2))) = uint16(v113)
		} else {
		}
		if v80 != 0 {
			v115 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))) = uint16(v115)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v115
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))) = uint8(v115)
			v121 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2, 2))) = uint16(v121)
		} else {
		}
		if v82 != 0 {
			v123 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))) = uint16(v123)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v123
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 1))) = uint8(v123)
			v129 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2, 2))) = uint16(v129)
		} else {
		}
		return int32(0)
	}
}
func F_wc_InitSha512_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		v13, v13__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
		base.Simd_p_v128_store(m, l0, int32(48), v13, v13__h)
		v16, v16__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
		base.Simd_p_v128_store(m, l0, int32(32), v16, v16__h)
		v19, v19__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
		base.Simd_p_v128_store(m, l0, int32(16), v19, v19__h)
		v22, v22__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
		base.Simd_p_v128_store(m, l0, v10, v22, v22__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l1
		v26, v26__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(200), v26, v26__h)
		return v10
	}
}
func F_wc_MakeCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v7 = int32(0)
	v10 = F_MakeAnyCert(m, l0, l1, l2, l3, l4, l5, v7, v7, v7)
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_wc_PBKDF2_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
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
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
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
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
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
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v437 int32
	_ = v437
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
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
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v804 int32
	_ = v804
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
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
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v980 int32
	_ = v980
	var v981, v981__h uint64
	_, _ = v981, v981__h
	var v983, v983__h uint64
	_, _ = v983, v983__h
	var v984, v984__h uint64
	_, _ = v984, v984__h
	var v987 int32
	_ = v987
	var v992 int32
	_ = v992
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1093 int32
	_ = v1093
	var v1106 int32
	_ = v1106
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1130 int32
	_ = v1130
	var v1139 int32
	_ = v1139
	var v1140, v1140__h uint64
	_, _ = v1140, v1140__h
	var v1142, v1142__h uint64
	_, _ = v1142, v1142__h
	var v1143, v1143__h uint64
	_, _ = v1143, v1143__h
	var v1146 int32
	_ = v1146
	var v1151 int32
	_ = v1151
	var v1155 int32
	_ = v1155
	var v1161 int32
	_ = v1161
	var v1164 int32
	_ = v1164
	var v1186 int32
	_ = v1186
	var v1191 int32
	_ = v1191
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1237 int32
	_ = v1237
	var v1240 int32
	_ = v1240
	var v1263 int32
	_ = v1263
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1324 int32
	_ = v1324
	var v1356 int32
	_ = v1356
	var v1362 int32
	_ = v1362
	var v1374 int32
	_ = v1374
	var v1393 int32
	_ = v1393
	var v1400 int32
	_ = v1400
	var v1404 int32
	_ = v1404
	var v1416 int32
	_ = v1416
	var v1435 int32
	_ = v1435
	var v1441 int32
	_ = v1441
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1459 int32
	_ = v1459
	var v1471 int32
	_ = v1471
	v31 = m.G0
	v33 = v31 - int32(640)
	m.G0 = v33
	v35 = int32(-173)
	if l0 == int32(0) {
		v1471 = v35
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v33 + int32(640)
	return v1471
L2:
	;
	if l2|l4|l6 < int32(0) {
		v1471 = v35
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(l7-int32(1)) < base.Ui32(int32(20)) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v51 = v47 - int32(1)
	if base.Ui32(v51) <= base.Ui32(int32(19)) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v47 = l7
	goto L7
L6:
	;
	v47 = int32(0)
	goto L7
L7:
	;
	goto L4
L8:
	;
	if v59 < int32(0) {
		v1471 = v35
		goto L1
	} else {
		goto L12
	}
L9:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v59 = v58
	goto L11
L10:
	;
	v59 = int32(-173)
	goto L11
L11:
	;
	goto L8
L12:
	;
	if v33 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v70 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v70 = int32(-173)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v65 = int32(0)
	base.MemoryFill(m, v33, v65, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 544, 4))) = l8
	v70 = v65
	goto L13
L17:
	;
	v74 = F_wc_HmacSetKey_ex(m, v33, l7, l1, l2, int32(1))
	mBase = m.M
	goto L21
L18:
	;
	v1416 = v70
	goto L19
L19:
	;
	v1435 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v59) {
		goto L409
	} else {
		goto L410
	}
L20:
	;
	if v33 != 0 {
		goto L401
	} else {
		goto L402
	}
L21:
	;
	if v74 != 0 {
		v1374 = v74
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if l6 == int32(0) {
		v1374 = v74
		goto L20
	} else {
		goto L23
	}
L23:
	;
	if l5 <= int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v80 = l0
	v82 = int32(1)
	v86 = l6
	goto L27
L25:
	;
	goto L26
L26:
	;
	v414 = v33 + int32(560)
	v416 = v414 | int32(4)
	v422 = l0
	v428 = l6
	v437 = int32(1)
	goto L166
L27:
	;
	v111 = int32(-173)
	if v33 == int32(0) {
		v141 = v111
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v1374 = v393
	goto L20
L29:
	;
	if v143 != 0 {
		v1374 = v143
		goto L20
	} else {
		goto L47
	}
L30:
	;
	v143 = v141
	goto L29
L31:
	;
	if l4 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v115 = l3
	goto L34
L33:
	;
	v115 = int32(1)
	goto L34
L34:
	;
	if v115 == int32(0) {
		v141 = v111
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v118 = int32(0)
	if l4 == v118 {
		v141 = v118
		goto L30
	} else {
		goto L36
	}
L36:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v121 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v127 = F_HmacKeyHashUpdate(m, v124, v33, v33+int32(224))
	mBase = m.M
	if v127 != 0 {
		v141 = v127
		goto L30
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v132 - int32(3) {
	case 0:
		goto L46
	case 1:
		goto L45
	case 2:
		goto L44
	case 3:
		goto L43
	case 4:
		goto L42
	case 5:
		goto L41
	default:
		v141 = int32(0)
		goto L30
	}
L40:
	;
	v128 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v128)
	goto L39
L41:
	;
	v140 = F_wc_Sha512Update(m, v33, l3, l4)
	mBase = m.M
	v141 = v140
	goto L30
L42:
	;
	v139 = F_wc_Sha512Update(m, v33, l3, l4)
	mBase = m.M
	v143 = v139
	goto L29
L43:
	;
	v138 = F_wc_Sha256Update(m, v33, l3, l4)
	mBase = m.M
	v143 = v138
	goto L29
L44:
	;
	v137 = F_wc_Sha256Update(m, v33, l3, l4)
	mBase = m.M
	v143 = v137
	goto L29
L45:
	;
	v136 = F_wc_ShaUpdate(m, v33, l3, l4)
	mBase = m.M
	v143 = v136
	goto L29
L46:
	;
	v135 = F_wc_Md5Update(m, v33, l3, l4)
	mBase = m.M
	v143 = v135
	goto L29
L47:
	;
	v145 = int32(base.Ui32(v82) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v145)
	v148 = v33 + int32(636)
	v149 = int32(1)
	v151 = int32(-173)
	if v33 == int32(0) {
		v181 = v151
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v183 != 0 {
		v1374 = v183
		goto L20
	} else {
		goto L66
	}
L49:
	;
	v183 = v181
	goto L48
L50:
	;
	goto L51
L51:
	;
	goto L53
L53:
	;
	if v148 == int32(0) {
		v181 = v151
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L55
L55:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v161 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v167 = F_HmacKeyHashUpdate(m, v164, v33, v33+int32(224))
	mBase = m.M
	if v167 != 0 {
		v181 = v167
		goto L49
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v172 - int32(3) {
	case 0:
		goto L65
	case 1:
		goto L64
	case 2:
		goto L63
	case 3:
		goto L62
	case 4:
		goto L61
	case 5:
		goto L60
	default:
		v181 = int32(0)
		goto L49
	}
L59:
	;
	v168 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v168)
	goto L58
L60:
	;
	v180 = F_wc_Sha512Update(m, v33, v148, v149)
	mBase = m.M
	v181 = v180
	goto L49
L61:
	;
	v179 = F_wc_Sha512Update(m, v33, v148, v149)
	mBase = m.M
	v183 = v179
	goto L48
L62:
	;
	v178 = F_wc_Sha256Update(m, v33, v148, v149)
	mBase = m.M
	v183 = v178
	goto L48
L63:
	;
	v177 = F_wc_Sha256Update(m, v33, v148, v149)
	mBase = m.M
	v183 = v177
	goto L48
L64:
	;
	v176 = F_wc_ShaUpdate(m, v33, v148, v149)
	mBase = m.M
	v183 = v176
	goto L48
L65:
	;
	v175 = F_wc_Md5Update(m, v33, v148, v149)
	mBase = m.M
	v183 = v175
	goto L48
L66:
	;
	v185 = int32(base.Ui32(v82) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v185)
	v188 = v33 + int32(636)
	v189 = int32(1)
	v191 = int32(-173)
	if v33 == int32(0) {
		v221 = v191
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v223 != 0 {
		v1374 = v223
		goto L20
	} else {
		goto L85
	}
L68:
	;
	v223 = v221
	goto L67
L69:
	;
	goto L70
L70:
	;
	goto L72
L72:
	;
	if v188 == int32(0) {
		v221 = v191
		goto L68
	} else {
		goto L73
	}
L73:
	;
	goto L74
L74:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v201 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v207 = F_HmacKeyHashUpdate(m, v204, v33, v33+int32(224))
	mBase = m.M
	if v207 != 0 {
		v221 = v207
		goto L68
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v212 - int32(3) {
	case 0:
		goto L84
	case 1:
		goto L83
	case 2:
		goto L82
	case 3:
		goto L81
	case 4:
		goto L80
	case 5:
		goto L79
	default:
		v221 = int32(0)
		goto L68
	}
L78:
	;
	v208 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v208)
	goto L77
L79:
	;
	v220 = F_wc_Sha512Update(m, v33, v188, v189)
	mBase = m.M
	v221 = v220
	goto L68
L80:
	;
	v219 = F_wc_Sha512Update(m, v33, v188, v189)
	mBase = m.M
	v223 = v219
	goto L67
L81:
	;
	v218 = F_wc_Sha256Update(m, v33, v188, v189)
	mBase = m.M
	v223 = v218
	goto L67
L82:
	;
	v217 = F_wc_Sha256Update(m, v33, v188, v189)
	mBase = m.M
	v223 = v217
	goto L67
L83:
	;
	v216 = F_wc_ShaUpdate(m, v33, v188, v189)
	mBase = m.M
	v223 = v216
	goto L67
L84:
	;
	v215 = F_wc_Md5Update(m, v33, v188, v189)
	mBase = m.M
	v223 = v215
	goto L67
L85:
	;
	v225 = int32(base.Ui32(v82) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v225)
	v228 = v33 + int32(636)
	v229 = int32(1)
	v231 = int32(-173)
	if v33 == int32(0) {
		v261 = v231
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v263 != 0 {
		v1374 = v263
		goto L20
	} else {
		goto L104
	}
L87:
	;
	v263 = v261
	goto L86
L88:
	;
	goto L89
L89:
	;
	goto L91
L91:
	;
	if v228 == int32(0) {
		v261 = v231
		goto L87
	} else {
		goto L92
	}
L92:
	;
	goto L93
L93:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v241 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v247 = F_HmacKeyHashUpdate(m, v244, v33, v33+int32(224))
	mBase = m.M
	if v247 != 0 {
		v261 = v247
		goto L87
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v252 - int32(3) {
	case 0:
		goto L103
	case 1:
		goto L102
	case 2:
		goto L101
	case 3:
		goto L100
	case 4:
		goto L99
	case 5:
		goto L98
	default:
		v261 = int32(0)
		goto L87
	}
L97:
	;
	v248 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v248)
	goto L96
L98:
	;
	v260 = F_wc_Sha512Update(m, v33, v228, v229)
	mBase = m.M
	v261 = v260
	goto L87
L99:
	;
	v259 = F_wc_Sha512Update(m, v33, v228, v229)
	mBase = m.M
	v263 = v259
	goto L86
L100:
	;
	v258 = F_wc_Sha256Update(m, v33, v228, v229)
	mBase = m.M
	v263 = v258
	goto L86
L101:
	;
	v257 = F_wc_Sha256Update(m, v33, v228, v229)
	mBase = m.M
	v263 = v257
	goto L86
L102:
	;
	v256 = F_wc_ShaUpdate(m, v33, v228, v229)
	mBase = m.M
	v263 = v256
	goto L86
L103:
	;
	v255 = F_wc_Md5Update(m, v33, v228, v229)
	mBase = m.M
	v263 = v255
	goto L86
L104:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v82)
	v266 = v33 + int32(636)
	v267 = int32(1)
	v269 = int32(-173)
	if v33 == int32(0) {
		v299 = v269
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v301 != 0 {
		v1374 = v301
		goto L20
	} else {
		goto L123
	}
L106:
	;
	v301 = v299
	goto L105
L107:
	;
	goto L108
L108:
	;
	goto L110
L110:
	;
	if v266 == int32(0) {
		v299 = v269
		goto L106
	} else {
		goto L111
	}
L111:
	;
	goto L112
L112:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v279 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v285 = F_HmacKeyHashUpdate(m, v282, v33, v33+int32(224))
	mBase = m.M
	if v285 != 0 {
		v299 = v285
		goto L106
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v290 - int32(3) {
	case 0:
		goto L122
	case 1:
		goto L121
	case 2:
		goto L120
	case 3:
		goto L119
	case 4:
		goto L118
	case 5:
		goto L117
	default:
		v299 = int32(0)
		goto L106
	}
L116:
	;
	v286 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v286)
	goto L115
L117:
	;
	v298 = F_wc_Sha512Update(m, v33, v266, v267)
	mBase = m.M
	v299 = v298
	goto L106
L118:
	;
	v297 = F_wc_Sha512Update(m, v33, v266, v267)
	mBase = m.M
	v301 = v297
	goto L105
L119:
	;
	v296 = F_wc_Sha256Update(m, v33, v266, v267)
	mBase = m.M
	v301 = v296
	goto L105
L120:
	;
	v295 = F_wc_Sha256Update(m, v33, v266, v267)
	mBase = m.M
	v301 = v295
	goto L105
L121:
	;
	v294 = F_wc_ShaUpdate(m, v33, v266, v267)
	mBase = m.M
	v301 = v294
	goto L105
L122:
	;
	v293 = F_wc_Md5Update(m, v33, v266, v267)
	mBase = m.M
	v301 = v293
	goto L105
L123:
	;
	v303 = v33 + int32(560)
	v306 = int32(-173)
	if v33 == int32(0) {
		v391 = v306
		goto L125
	} else {
		goto L126
	}
L124:
	;
	if v391 != 0 {
		v1374 = v391
		goto L20
	} else {
		goto L158
	}
L125:
	;
	goto L124
L126:
	;
	if v303 == int32(0) {
		v391 = v306
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v311 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v317 = F_HmacKeyHashUpdate(m, v314, v33, v33+int32(224))
	mBase = m.M
	if v317 != 0 {
		v391 = v317
		goto L125
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v322 - int32(3) {
	case 0:
		goto L138
	case 1:
		goto L137
	case 2:
		goto L136
	case 3:
		goto L135
	case 4:
		goto L134
	case 5:
		goto L133
	default:
		v391 = int32(-173)
		goto L125
	}
L131:
	;
	v318 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v318)
	goto L130
L132:
	;
	if v387 != 0 {
		v391 = v387
		goto L125
	} else {
		goto L157
	}
L133:
	;
	v376 = v33 + int32(480)
	v377 = F_wc_Sha512Final(m, v33, v376)
	mBase = m.M
	if v377 != 0 {
		v391 = v377
		goto L125
	} else {
		goto L154
	}
L134:
	;
	v366 = v33 + int32(480)
	v367 = F_wc_Sha384Final(m, v33, v366)
	mBase = m.M
	if v367 != 0 {
		v391 = v367
		goto L125
	} else {
		goto L151
	}
L135:
	;
	v356 = v33 + int32(480)
	v357 = F_wc_Sha256Final(m, v33, v356)
	mBase = m.M
	if v357 != 0 {
		v391 = v357
		goto L125
	} else {
		goto L148
	}
L136:
	;
	v346 = v33 + int32(480)
	v347 = F_wc_Sha224Final(m, v33, v346)
	mBase = m.M
	if v347 != 0 {
		v391 = v347
		goto L125
	} else {
		goto L145
	}
L137:
	;
	v336 = v33 + int32(480)
	v337 = F_wc_ShaFinal(m, v33, v336)
	mBase = m.M
	if v337 != 0 {
		v391 = v337
		goto L125
	} else {
		goto L142
	}
L138:
	;
	v326 = v33 + int32(480)
	v327 = F_wc_Md5Final(m, v33, v326)
	mBase = m.M
	if v327 != 0 {
		v391 = v327
		goto L125
	} else {
		goto L139
	}
L139:
	;
	v331 = F_wc_Md5Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v331 != 0 {
		v391 = v331
		goto L125
	} else {
		goto L140
	}
L140:
	;
	v333 = F_wc_Md5Update(m, v33, v326, int32(16))
	mBase = m.M
	if v333 != 0 {
		v391 = v333
		goto L125
	} else {
		goto L141
	}
L141:
	;
	v334 = F_wc_Md5Final(m, v33, v303)
	mBase = m.M
	v387 = v334
	goto L132
L142:
	;
	v341 = F_wc_ShaUpdate(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v341 != 0 {
		v391 = v341
		goto L125
	} else {
		goto L143
	}
L143:
	;
	v343 = F_wc_ShaUpdate(m, v33, v336, int32(20))
	mBase = m.M
	if v343 != 0 {
		v391 = v343
		goto L125
	} else {
		goto L144
	}
L144:
	;
	v344 = F_wc_ShaFinal(m, v33, v303)
	mBase = m.M
	v387 = v344
	goto L132
L145:
	;
	v351 = F_wc_Sha256Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v351 != 0 {
		v391 = v351
		goto L125
	} else {
		goto L146
	}
L146:
	;
	v353 = F_wc_Sha256Update(m, v33, v346, int32(28))
	mBase = m.M
	if v353 != 0 {
		v391 = v353
		goto L125
	} else {
		goto L147
	}
L147:
	;
	v354 = F_wc_Sha224Final(m, v33, v303)
	mBase = m.M
	v387 = v354
	goto L132
L148:
	;
	v361 = F_wc_Sha256Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v361 != 0 {
		v391 = v361
		goto L125
	} else {
		goto L149
	}
L149:
	;
	v363 = F_wc_Sha256Update(m, v33, v356, int32(32))
	mBase = m.M
	if v363 != 0 {
		v391 = v363
		goto L125
	} else {
		goto L150
	}
L150:
	;
	v364 = F_wc_Sha256Final(m, v33, v303)
	mBase = m.M
	v387 = v364
	goto L132
L151:
	;
	v371 = F_wc_Sha512Update(m, v33, v33+int32(352), int32(128))
	mBase = m.M
	if v371 != 0 {
		v391 = v371
		goto L125
	} else {
		goto L152
	}
L152:
	;
	v373 = F_wc_Sha512Update(m, v33, v366, int32(48))
	mBase = m.M
	if v373 != 0 {
		v391 = v373
		goto L125
	} else {
		goto L153
	}
L153:
	;
	v374 = F_wc_Sha384Final(m, v33, v303)
	mBase = m.M
	v387 = v374
	goto L132
L154:
	;
	v381 = F_wc_Sha512Update(m, v33, v33+int32(352), int32(128))
	mBase = m.M
	if v381 != 0 {
		v391 = v381
		goto L125
	} else {
		goto L155
	}
L155:
	;
	v383 = F_wc_Sha512Update(m, v33, v376, int32(64))
	mBase = m.M
	if v383 != 0 {
		v391 = v383
		goto L125
	} else {
		goto L156
	}
L156:
	;
	v384 = F_wc_Sha512Final(m, v33, v303)
	mBase = m.M
	v387 = v384
	goto L132
L157:
	;
	v388 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v388)
	v391 = v388
	goto L125
L158:
	;
	v393 = int32(0)
	if base.Ui32(v59) <= base.Ui32(v86) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v397 = int32(-1)
	goto L161
L160:
	;
	v397 = v393
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 4))) = v397
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 4)))
	v405 = v399&v59 | v86&(v401^int32(-1))
	if v405 != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	base.MemoryCopy(m, v80, v33+int32(560), v405)
	goto L164
L163:
	;
	goto L164
L164:
	;
	v412 = v86 - v405
	if v412 != 0 {
		v80 = v80 + v405
		v82 = v82 + int32(1)
		v86 = v412
		goto L27
	} else {
		goto L165
	}
L165:
	;
	goto L28
L166:
	;
	v453 = int32(-173)
	if v33 == int32(0) {
		v483 = v453
		goto L169
	} else {
		goto L170
	}
L167:
	;
	v1374 = int32(0)
	goto L20
L168:
	;
	if v485 != 0 {
		v1374 = v485
		goto L20
	} else {
		goto L186
	}
L169:
	;
	v485 = v483
	goto L168
L170:
	;
	if l4 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v457 = l3
	goto L173
L172:
	;
	v457 = int32(1)
	goto L173
L173:
	;
	if v457 == int32(0) {
		v483 = v453
		goto L169
	} else {
		goto L174
	}
L174:
	;
	v460 = int32(0)
	if l4 == v460 {
		v483 = v460
		goto L169
	} else {
		goto L175
	}
L175:
	;
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v463 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v469 = F_HmacKeyHashUpdate(m, v466, v33, v33+int32(224))
	mBase = m.M
	if v469 != 0 {
		v483 = v469
		goto L169
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v474 - int32(3) {
	case 0:
		goto L185
	case 1:
		goto L184
	case 2:
		goto L183
	case 3:
		goto L182
	case 4:
		goto L181
	case 5:
		goto L180
	default:
		v483 = int32(0)
		goto L169
	}
L179:
	;
	v470 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v470)
	goto L178
L180:
	;
	v482 = F_wc_Sha512Update(m, v33, l3, l4)
	mBase = m.M
	v483 = v482
	goto L169
L181:
	;
	v481 = F_wc_Sha512Update(m, v33, l3, l4)
	mBase = m.M
	v485 = v481
	goto L168
L182:
	;
	v480 = F_wc_Sha256Update(m, v33, l3, l4)
	mBase = m.M
	v485 = v480
	goto L168
L183:
	;
	v479 = F_wc_Sha256Update(m, v33, l3, l4)
	mBase = m.M
	v485 = v479
	goto L168
L184:
	;
	v478 = F_wc_ShaUpdate(m, v33, l3, l4)
	mBase = m.M
	v485 = v478
	goto L168
L185:
	;
	v477 = F_wc_Md5Update(m, v33, l3, l4)
	mBase = m.M
	v485 = v477
	goto L168
L186:
	;
	v487 = int32(base.Ui32(v437) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v487)
	v490 = v33 + int32(636)
	v491 = int32(1)
	v493 = int32(-173)
	if v33 == int32(0) {
		v523 = v493
		goto L188
	} else {
		goto L189
	}
L187:
	;
	if v525 != 0 {
		v1374 = v525
		goto L20
	} else {
		goto L205
	}
L188:
	;
	v525 = v523
	goto L187
L189:
	;
	goto L190
L190:
	;
	goto L192
L192:
	;
	if v490 == int32(0) {
		v523 = v493
		goto L188
	} else {
		goto L193
	}
L193:
	;
	goto L194
L194:
	;
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v503 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v509 = F_HmacKeyHashUpdate(m, v506, v33, v33+int32(224))
	mBase = m.M
	if v509 != 0 {
		v523 = v509
		goto L188
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v514 - int32(3) {
	case 0:
		goto L204
	case 1:
		goto L203
	case 2:
		goto L202
	case 3:
		goto L201
	case 4:
		goto L200
	case 5:
		goto L199
	default:
		v523 = int32(0)
		goto L188
	}
L198:
	;
	v510 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v510)
	goto L197
L199:
	;
	v522 = F_wc_Sha512Update(m, v33, v490, v491)
	mBase = m.M
	v523 = v522
	goto L188
L200:
	;
	v521 = F_wc_Sha512Update(m, v33, v490, v491)
	mBase = m.M
	v525 = v521
	goto L187
L201:
	;
	v520 = F_wc_Sha256Update(m, v33, v490, v491)
	mBase = m.M
	v525 = v520
	goto L187
L202:
	;
	v519 = F_wc_Sha256Update(m, v33, v490, v491)
	mBase = m.M
	v525 = v519
	goto L187
L203:
	;
	v518 = F_wc_ShaUpdate(m, v33, v490, v491)
	mBase = m.M
	v525 = v518
	goto L187
L204:
	;
	v517 = F_wc_Md5Update(m, v33, v490, v491)
	mBase = m.M
	v525 = v517
	goto L187
L205:
	;
	v527 = int32(base.Ui32(v437) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v527)
	v530 = v33 + int32(636)
	v531 = int32(1)
	v533 = int32(-173)
	if v33 == int32(0) {
		v563 = v533
		goto L207
	} else {
		goto L208
	}
L206:
	;
	if v565 != 0 {
		v1374 = v565
		goto L20
	} else {
		goto L224
	}
L207:
	;
	v565 = v563
	goto L206
L208:
	;
	goto L209
L209:
	;
	goto L211
L211:
	;
	if v530 == int32(0) {
		v563 = v533
		goto L207
	} else {
		goto L212
	}
L212:
	;
	goto L213
L213:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v543 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v549 = F_HmacKeyHashUpdate(m, v546, v33, v33+int32(224))
	mBase = m.M
	if v549 != 0 {
		v563 = v549
		goto L207
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v554 - int32(3) {
	case 0:
		goto L223
	case 1:
		goto L222
	case 2:
		goto L221
	case 3:
		goto L220
	case 4:
		goto L219
	case 5:
		goto L218
	default:
		v563 = int32(0)
		goto L207
	}
L217:
	;
	v550 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v550)
	goto L216
L218:
	;
	v562 = F_wc_Sha512Update(m, v33, v530, v531)
	mBase = m.M
	v563 = v562
	goto L207
L219:
	;
	v561 = F_wc_Sha512Update(m, v33, v530, v531)
	mBase = m.M
	v565 = v561
	goto L206
L220:
	;
	v560 = F_wc_Sha256Update(m, v33, v530, v531)
	mBase = m.M
	v565 = v560
	goto L206
L221:
	;
	v559 = F_wc_Sha256Update(m, v33, v530, v531)
	mBase = m.M
	v565 = v559
	goto L206
L222:
	;
	v558 = F_wc_ShaUpdate(m, v33, v530, v531)
	mBase = m.M
	v565 = v558
	goto L206
L223:
	;
	v557 = F_wc_Md5Update(m, v33, v530, v531)
	mBase = m.M
	v565 = v557
	goto L206
L224:
	;
	v567 = int32(base.Ui32(v437) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v567)
	v570 = v33 + int32(636)
	v571 = int32(1)
	v573 = int32(-173)
	if v33 == int32(0) {
		v603 = v573
		goto L226
	} else {
		goto L227
	}
L225:
	;
	if v605 != 0 {
		v1374 = v605
		goto L20
	} else {
		goto L243
	}
L226:
	;
	v605 = v603
	goto L225
L227:
	;
	goto L228
L228:
	;
	goto L230
L230:
	;
	if v570 == int32(0) {
		v603 = v573
		goto L226
	} else {
		goto L231
	}
L231:
	;
	goto L232
L232:
	;
	v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v583 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v589 = F_HmacKeyHashUpdate(m, v586, v33, v33+int32(224))
	mBase = m.M
	if v589 != 0 {
		v603 = v589
		goto L226
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v594 - int32(3) {
	case 0:
		goto L242
	case 1:
		goto L241
	case 2:
		goto L240
	case 3:
		goto L239
	case 4:
		goto L238
	case 5:
		goto L237
	default:
		v603 = int32(0)
		goto L226
	}
L236:
	;
	v590 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v590)
	goto L235
L237:
	;
	v602 = F_wc_Sha512Update(m, v33, v570, v571)
	mBase = m.M
	v603 = v602
	goto L226
L238:
	;
	v601 = F_wc_Sha512Update(m, v33, v570, v571)
	mBase = m.M
	v605 = v601
	goto L225
L239:
	;
	v600 = F_wc_Sha256Update(m, v33, v570, v571)
	mBase = m.M
	v605 = v600
	goto L225
L240:
	;
	v599 = F_wc_Sha256Update(m, v33, v570, v571)
	mBase = m.M
	v605 = v599
	goto L225
L241:
	;
	v598 = F_wc_ShaUpdate(m, v33, v570, v571)
	mBase = m.M
	v605 = v598
	goto L225
L242:
	;
	v597 = F_wc_Md5Update(m, v33, v570, v571)
	mBase = m.M
	v605 = v597
	goto L225
L243:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 1))) = uint8(v437)
	v608 = v33 + int32(636)
	v609 = int32(1)
	v611 = int32(-173)
	if v33 == int32(0) {
		v641 = v611
		goto L245
	} else {
		goto L246
	}
L244:
	;
	if v643 != 0 {
		v1374 = v643
		goto L20
	} else {
		goto L262
	}
L245:
	;
	v643 = v641
	goto L244
L246:
	;
	goto L247
L247:
	;
	goto L249
L249:
	;
	if v608 == int32(0) {
		v641 = v611
		goto L245
	} else {
		goto L250
	}
L250:
	;
	goto L251
L251:
	;
	v621 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v621 == int32(0) {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v627 = F_HmacKeyHashUpdate(m, v624, v33, v33+int32(224))
	mBase = m.M
	if v627 != 0 {
		v641 = v627
		goto L245
	} else {
		goto L255
	}
L253:
	;
	goto L254
L254:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v632 - int32(3) {
	case 0:
		goto L261
	case 1:
		goto L260
	case 2:
		goto L259
	case 3:
		goto L258
	case 4:
		goto L257
	case 5:
		goto L256
	default:
		v641 = int32(0)
		goto L245
	}
L255:
	;
	v628 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v628)
	goto L254
L256:
	;
	v640 = F_wc_Sha512Update(m, v33, v608, v609)
	mBase = m.M
	v641 = v640
	goto L245
L257:
	;
	v639 = F_wc_Sha512Update(m, v33, v608, v609)
	mBase = m.M
	v643 = v639
	goto L244
L258:
	;
	v638 = F_wc_Sha256Update(m, v33, v608, v609)
	mBase = m.M
	v643 = v638
	goto L244
L259:
	;
	v637 = F_wc_Sha256Update(m, v33, v608, v609)
	mBase = m.M
	v643 = v637
	goto L244
L260:
	;
	v636 = F_wc_ShaUpdate(m, v33, v608, v609)
	mBase = m.M
	v643 = v636
	goto L244
L261:
	;
	v635 = F_wc_Md5Update(m, v33, v608, v609)
	mBase = m.M
	v643 = v635
	goto L244
L262:
	;
	v645 = v33 + int32(560)
	v648 = int32(-173)
	if v33 == int32(0) {
		v733 = v648
		goto L264
	} else {
		goto L265
	}
L263:
	;
	if v733 != 0 {
		v1374 = v733
		goto L20
	} else {
		goto L297
	}
L264:
	;
	goto L263
L265:
	;
	if v645 == int32(0) {
		v733 = v648
		goto L264
	} else {
		goto L266
	}
L266:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v653 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v659 = F_HmacKeyHashUpdate(m, v656, v33, v33+int32(224))
	mBase = m.M
	if v659 != 0 {
		v733 = v659
		goto L264
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v664 - int32(3) {
	case 0:
		goto L277
	case 1:
		goto L276
	case 2:
		goto L275
	case 3:
		goto L274
	case 4:
		goto L273
	case 5:
		goto L272
	default:
		v733 = int32(-173)
		goto L264
	}
L270:
	;
	v660 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v660)
	goto L269
L271:
	;
	if v729 != 0 {
		v733 = v729
		goto L264
	} else {
		goto L296
	}
L272:
	;
	v718 = v33 + int32(480)
	v719 = F_wc_Sha512Final(m, v33, v718)
	mBase = m.M
	if v719 != 0 {
		v733 = v719
		goto L264
	} else {
		goto L293
	}
L273:
	;
	v708 = v33 + int32(480)
	v709 = F_wc_Sha384Final(m, v33, v708)
	mBase = m.M
	if v709 != 0 {
		v733 = v709
		goto L264
	} else {
		goto L290
	}
L274:
	;
	v698 = v33 + int32(480)
	v699 = F_wc_Sha256Final(m, v33, v698)
	mBase = m.M
	if v699 != 0 {
		v733 = v699
		goto L264
	} else {
		goto L287
	}
L275:
	;
	v688 = v33 + int32(480)
	v689 = F_wc_Sha224Final(m, v33, v688)
	mBase = m.M
	if v689 != 0 {
		v733 = v689
		goto L264
	} else {
		goto L284
	}
L276:
	;
	v678 = v33 + int32(480)
	v679 = F_wc_ShaFinal(m, v33, v678)
	mBase = m.M
	if v679 != 0 {
		v733 = v679
		goto L264
	} else {
		goto L281
	}
L277:
	;
	v668 = v33 + int32(480)
	v669 = F_wc_Md5Final(m, v33, v668)
	mBase = m.M
	if v669 != 0 {
		v733 = v669
		goto L264
	} else {
		goto L278
	}
L278:
	;
	v673 = F_wc_Md5Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v673 != 0 {
		v733 = v673
		goto L264
	} else {
		goto L279
	}
L279:
	;
	v675 = F_wc_Md5Update(m, v33, v668, int32(16))
	mBase = m.M
	if v675 != 0 {
		v733 = v675
		goto L264
	} else {
		goto L280
	}
L280:
	;
	v676 = F_wc_Md5Final(m, v33, v645)
	mBase = m.M
	v729 = v676
	goto L271
L281:
	;
	v683 = F_wc_ShaUpdate(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v683 != 0 {
		v733 = v683
		goto L264
	} else {
		goto L282
	}
L282:
	;
	v685 = F_wc_ShaUpdate(m, v33, v678, int32(20))
	mBase = m.M
	if v685 != 0 {
		v733 = v685
		goto L264
	} else {
		goto L283
	}
L283:
	;
	v686 = F_wc_ShaFinal(m, v33, v645)
	mBase = m.M
	v729 = v686
	goto L271
L284:
	;
	v693 = F_wc_Sha256Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v693 != 0 {
		v733 = v693
		goto L264
	} else {
		goto L285
	}
L285:
	;
	v695 = F_wc_Sha256Update(m, v33, v688, int32(28))
	mBase = m.M
	if v695 != 0 {
		v733 = v695
		goto L264
	} else {
		goto L286
	}
L286:
	;
	v696 = F_wc_Sha224Final(m, v33, v645)
	mBase = m.M
	v729 = v696
	goto L271
L287:
	;
	v703 = F_wc_Sha256Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v703 != 0 {
		v733 = v703
		goto L264
	} else {
		goto L288
	}
L288:
	;
	v705 = F_wc_Sha256Update(m, v33, v698, int32(32))
	mBase = m.M
	if v705 != 0 {
		v733 = v705
		goto L264
	} else {
		goto L289
	}
L289:
	;
	v706 = F_wc_Sha256Final(m, v33, v645)
	mBase = m.M
	v729 = v706
	goto L271
L290:
	;
	v713 = F_wc_Sha512Update(m, v33, v33+int32(352), int32(128))
	mBase = m.M
	if v713 != 0 {
		v733 = v713
		goto L264
	} else {
		goto L291
	}
L291:
	;
	v715 = F_wc_Sha512Update(m, v33, v708, int32(48))
	mBase = m.M
	if v715 != 0 {
		v733 = v715
		goto L264
	} else {
		goto L292
	}
L292:
	;
	v716 = F_wc_Sha384Final(m, v33, v645)
	mBase = m.M
	v729 = v716
	goto L271
L293:
	;
	v723 = F_wc_Sha512Update(m, v33, v33+int32(352), int32(128))
	mBase = m.M
	if v723 != 0 {
		v733 = v723
		goto L264
	} else {
		goto L294
	}
L294:
	;
	v725 = F_wc_Sha512Update(m, v33, v718, int32(64))
	mBase = m.M
	if v725 != 0 {
		v733 = v725
		goto L264
	} else {
		goto L295
	}
L295:
	;
	v726 = F_wc_Sha512Final(m, v33, v645)
	mBase = m.M
	v729 = v726
	goto L271
L296:
	;
	v730 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v730)
	v733 = v730
	goto L264
L297:
	;
	if base.Ui32(v59) <= base.Ui32(v428) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v738 = int32(-1)
	goto L300
L299:
	;
	v738 = int32(0)
	goto L300
L300:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 4))) = v738
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 4)))
	v746 = v740&v59 | v428&(v742^int32(-1))
	if v746 != 0 {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	base.MemoryCopy(m, v422, v33+int32(560), v746)
	goto L303
L302:
	;
	goto L303
L303:
	;
	v750 = int32(3)
	v751 = v746 & v750
	v753 = v422 & v750
	if v753 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v754 = v746
	goto L306
L305:
	;
	v754 = v751
	goto L306
L306:
	;
	v760 = v33 + int32(560) + v746&int32(-4)
	if base.Ui32(v416) < base.Ui32(v760) {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v762 = v760
	goto L309
L308:
	;
	v762 = v416
	goto L309
L309:
	;
	v763 = v414 ^ int32(-1) + v762
	v764 = int32(2)
	v767 = int32(base.Ui32(v763)>>(uint(v764)%32)) + int32(1)
	v769 = v767 & int32(2147483644)
	v773 = v769 << (uint(v764) % 32)
	v774 = v422 + v773
	v777 = v33 + int32(560) + v773
	v804 = int32(1)
	goto L310
L310:
	;
	v816 = v33 + int32(560)
	v818 = int32(-173)
	if v33 == int32(0) {
		v848 = v818
		goto L313
	} else {
		goto L314
	}
L311:
	;
	v1362 = v428 - v746
	if v1362 != 0 {
		v422 = v422 + v746
		v428 = v1362
		v437 = v437 + int32(1)
		goto L166
	} else {
		goto L399
	}
L312:
	;
	if v850 != 0 {
		v1374 = v850
		goto L20
	} else {
		goto L330
	}
L313:
	;
	v850 = v848
	goto L312
L314:
	;
	if v59 != 0 {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v822 = v816
	goto L317
L316:
	;
	v822 = int32(1)
	goto L317
L317:
	;
	if v822 == int32(0) {
		v848 = v818
		goto L313
	} else {
		goto L318
	}
L318:
	;
	v825 = int32(0)
	if v59 == v825 {
		v848 = v825
		goto L313
	} else {
		goto L319
	}
L319:
	;
	v828 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v828 == int32(0) {
		goto L320
	} else {
		goto L321
	}
L320:
	;
	v831 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v834 = F_HmacKeyHashUpdate(m, v831, v33, v33+int32(224))
	mBase = m.M
	if v834 != 0 {
		v848 = v834
		goto L313
	} else {
		goto L323
	}
L321:
	;
	goto L322
L322:
	;
	v839 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v839 - int32(3) {
	case 0:
		goto L329
	case 1:
		goto L328
	case 2:
		goto L327
	case 3:
		goto L326
	case 4:
		goto L325
	case 5:
		goto L324
	default:
		v848 = int32(0)
		goto L313
	}
L323:
	;
	v835 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v835)
	goto L322
L324:
	;
	v847 = F_wc_Sha512Update(m, v33, v816, v59)
	mBase = m.M
	v848 = v847
	goto L313
L325:
	;
	v846 = F_wc_Sha512Update(m, v33, v816, v59)
	mBase = m.M
	v850 = v846
	goto L312
L326:
	;
	v845 = F_wc_Sha256Update(m, v33, v816, v59)
	mBase = m.M
	v850 = v845
	goto L312
L327:
	;
	v844 = F_wc_Sha256Update(m, v33, v816, v59)
	mBase = m.M
	v850 = v844
	goto L312
L328:
	;
	v843 = F_wc_ShaUpdate(m, v33, v816, v59)
	mBase = m.M
	v850 = v843
	goto L312
L329:
	;
	v842 = F_wc_Md5Update(m, v33, v816, v59)
	mBase = m.M
	v850 = v842
	goto L312
L330:
	;
	v852 = v33 + int32(560)
	v855 = int32(-173)
	if v33 == int32(0) {
		v940 = v855
		goto L332
	} else {
		goto L333
	}
L331:
	;
	if v940 != 0 {
		v1374 = v940
		goto L20
	} else {
		goto L365
	}
L332:
	;
	goto L331
L333:
	;
	if v852 == int32(0) {
		v940 = v855
		goto L332
	} else {
		goto L334
	}
L334:
	;
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))))
	if v860 == int32(0) {
		goto L335
	} else {
		goto L336
	}
L335:
	;
	v863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	v866 = F_HmacKeyHashUpdate(m, v863, v33, v33+int32(224))
	mBase = m.M
	if v866 != 0 {
		v940 = v866
		goto L332
	} else {
		goto L338
	}
L336:
	;
	goto L337
L337:
	;
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v871 - int32(3) {
	case 0:
		goto L345
	case 1:
		goto L344
	case 2:
		goto L343
	case 3:
		goto L342
	case 4:
		goto L341
	case 5:
		goto L340
	default:
		v940 = int32(-173)
		goto L332
	}
L338:
	;
	v867 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v867)
	goto L337
L339:
	;
	if v936 != 0 {
		v940 = v936
		goto L332
	} else {
		goto L364
	}
L340:
	;
	v925 = v33 + int32(480)
	v926 = F_wc_Sha512Final(m, v33, v925)
	mBase = m.M
	if v926 != 0 {
		v940 = v926
		goto L332
	} else {
		goto L361
	}
L341:
	;
	v915 = v33 + int32(480)
	v916 = F_wc_Sha384Final(m, v33, v915)
	mBase = m.M
	if v916 != 0 {
		v940 = v916
		goto L332
	} else {
		goto L358
	}
L342:
	;
	v905 = v33 + int32(480)
	v906 = F_wc_Sha256Final(m, v33, v905)
	mBase = m.M
	if v906 != 0 {
		v940 = v906
		goto L332
	} else {
		goto L355
	}
L343:
	;
	v895 = v33 + int32(480)
	v896 = F_wc_Sha224Final(m, v33, v895)
	mBase = m.M
	if v896 != 0 {
		v940 = v896
		goto L332
	} else {
		goto L352
	}
L344:
	;
	v885 = v33 + int32(480)
	v886 = F_wc_ShaFinal(m, v33, v885)
	mBase = m.M
	if v886 != 0 {
		v940 = v886
		goto L332
	} else {
		goto L349
	}
L345:
	;
	v875 = v33 + int32(480)
	v876 = F_wc_Md5Final(m, v33, v875)
	mBase = m.M
	if v876 != 0 {
		v940 = v876
		goto L332
	} else {
		goto L346
	}
L346:
	;
	v880 = F_wc_Md5Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v880 != 0 {
		v940 = v880
		goto L332
	} else {
		goto L347
	}
L347:
	;
	v882 = F_wc_Md5Update(m, v33, v875, int32(16))
	mBase = m.M
	if v882 != 0 {
		v940 = v882
		goto L332
	} else {
		goto L348
	}
L348:
	;
	v883 = F_wc_Md5Final(m, v33, v852)
	mBase = m.M
	v936 = v883
	goto L339
L349:
	;
	v890 = F_wc_ShaUpdate(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v890 != 0 {
		v940 = v890
		goto L332
	} else {
		goto L350
	}
L350:
	;
	v892 = F_wc_ShaUpdate(m, v33, v885, int32(20))
	mBase = m.M
	if v892 != 0 {
		v940 = v892
		goto L332
	} else {
		goto L351
	}
L351:
	;
	v893 = F_wc_ShaFinal(m, v33, v852)
	mBase = m.M
	v936 = v893
	goto L339
L352:
	;
	v900 = F_wc_Sha256Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v900 != 0 {
		v940 = v900
		goto L332
	} else {
		goto L353
	}
L353:
	;
	v902 = F_wc_Sha256Update(m, v33, v895, int32(28))
	mBase = m.M
	if v902 != 0 {
		v940 = v902
		goto L332
	} else {
		goto L354
	}
L354:
	;
	v903 = F_wc_Sha224Final(m, v33, v852)
	mBase = m.M
	v936 = v903
	goto L339
L355:
	;
	v910 = F_wc_Sha256Update(m, v33, v33+int32(352), int32(64))
	mBase = m.M
	if v910 != 0 {
		v940 = v910
		goto L332
	} else {
		goto L356
	}
L356:
	;
	v912 = F_wc_Sha256Update(m, v33, v905, int32(32))
	mBase = m.M
	if v912 != 0 {
		v940 = v912
		goto L332
	} else {
		goto L357
	}
L357:
	;
	v913 = F_wc_Sha256Final(m, v33, v852)
	mBase = m.M
	v936 = v913
	goto L339
L358:
	;
	v920 = F_wc_Sha512Update(m, v33, v33+int32(352), int32(128))
	mBase = m.M
	if v920 != 0 {
		v940 = v920
		goto L332
	} else {
		goto L359
	}
L359:
	;
	v922 = F_wc_Sha512Update(m, v33, v915, int32(48))
	mBase = m.M
	if v922 != 0 {
		v940 = v922
		goto L332
	} else {
		goto L360
	}
L360:
	;
	v923 = F_wc_Sha384Final(m, v33, v852)
	mBase = m.M
	v936 = v923
	goto L339
L361:
	;
	v930 = F_wc_Sha512Update(m, v33, v33+int32(352), int32(128))
	mBase = m.M
	if v930 != 0 {
		v940 = v930
		goto L332
	} else {
		goto L362
	}
L362:
	;
	v932 = F_wc_Sha512Update(m, v33, v925, int32(64))
	mBase = m.M
	if v932 != 0 {
		v940 = v932
		goto L332
	} else {
		goto L363
	}
L363:
	;
	v933 = F_wc_Sha512Final(m, v33, v852)
	mBase = m.M
	v936 = v933
	goto L339
L364:
	;
	v937 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 549, 1))) = uint8(v937)
	v940 = v937
	goto L332
L365:
	;
	if base.B2i32(v753 != int32(0))|base.B2i32(base.Ui32(v746) < base.Ui32(int32(4))) != 0 {
		v1070 = v422
		v1072 = v33 + int32(560)
		v1093 = v754
		goto L367
	} else {
		goto L368
	}
L366:
	;
	v1356 = v804 + int32(1)
	if v1356 != l5 {
		v804 = v1356
		goto L310
	} else {
		goto L398
	}
L367:
	;
	if v1093 == int32(0) {
		goto L366
	} else {
		goto L379
	}
L368:
	;
	if base.B2i32(base.Ui32(v763) < base.Ui32(int32(12))) == int32(0) {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	v952 = v33 + int32(560)
	v957 = v769
	v961 = v422
	goto L372
L370:
	;
	v1001 = v422
	v1003 = v33 + int32(560)
	goto L371
L371:
	;
	v1031 = v1001
	v1033 = v1003
	goto L376
L372:
	;
	v980 = int32(0)
	base.Simd_p_fx40(m, v961, v952)
	v987 = int32(16)
	v992 = v957 - int32(4)
	if v992 != 0 {
		v952 = v952 + v987
		v957 = v992
		v961 = v961 + v987
		goto L372
	} else {
		goto L374
	}
L373:
	;
	if v767 == v769 {
		v1070 = v774
		v1072 = v777
		v1093 = v751
		goto L367
	} else {
		goto L375
	}
L374:
	;
	goto L373
L375:
	;
	v1001 = v774
	v1003 = v777
	goto L371
L376:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 0, 4)))
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 0, 4))) = v1054 ^ v1055
	v1058 = int32(4)
	v1059 = v1031 + v1058
	v1061 = v1033 + v1058
	if base.Ui32(v1061) < base.Ui32(v760) {
		v1031 = v1059
		v1033 = v1061
		goto L376
	} else {
		goto L378
	}
L377:
	;
	v1070 = v1059
	v1072 = v1061
	v1093 = v751
	goto L367
L378:
	;
	goto L377
L379:
	;
	if base.Ui32(v1093) < base.Ui32(int32(16)) {
		goto L381
	} else {
		goto L382
	}
L380:
	;
	v1186 = v1161 & int32(3)
	if v1186 != 0 {
		goto L388
	} else {
		goto L389
	}
L381:
	;
	v1155 = v1072
	v1161 = v1093
	v1164 = v1070
	goto L380
L382:
	;
	if base.B2i32(base.Ui32(v1072) < base.Ui32(v1070+v1093))&base.B2i32(base.Ui32(v1070) < base.Ui32(v1072+v1093)) != 0 {
		goto L381
	} else {
		goto L383
	}
L383:
	;
	v1106 = v1093 & int32(-16)
	v1116 = v1070
	v1118 = v1072
	v1130 = v1106
	goto L384
L384:
	;
	v1139 = int32(0)
	base.Simd_p_fx40(m, v1116, v1118)
	v1146 = int32(16)
	v1151 = v1130 - v1146
	if v1151 != 0 {
		v1116 = v1116 + v1146
		v1118 = v1118 + v1146
		v1130 = v1151
		goto L384
	} else {
		goto L386
	}
L385:
	;
	if v1093 == v1106 {
		goto L366
	} else {
		goto L387
	}
L386:
	;
	goto L385
L387:
	;
	v1155 = v1072 + v1106
	v1161 = v1093 & int32(15)
	v1164 = v1070 + v1106
	goto L380
L388:
	;
	v1191 = v1155
	v1196 = v1186
	v1200 = v1164
	goto L391
L389:
	;
	v1231 = v1155
	v1237 = v1161
	v1240 = v1164
	goto L390
L390:
	;
	if base.Ui32(v1161-int32(1)) < base.Ui32(int32(3)) {
		goto L366
	} else {
		goto L394
	}
L391:
	;
	v1219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 1))))
	v1220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 1))))
	v1221 = v1219 ^ v1220
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 1))) = uint8(v1221)
	v1223 = int32(1)
	v1224 = v1200 + v1223
	v1226 = v1191 + v1223
	v1228 = v1196 - v1223
	if v1228 != 0 {
		v1191 = v1226
		v1196 = v1228
		v1200 = v1224
		goto L391
	} else {
		goto L393
	}
L392:
	;
	v1231 = v1226
	v1237 = v1161 & int32(-4)
	v1240 = v1224
	goto L390
L393:
	;
	goto L392
L394:
	;
	v1263 = v1231
	v1269 = v1237
	v1272 = v1240
	goto L395
L395:
	;
	v1291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 0, 1))))
	v1292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 0, 1))))
	v1293 = v1291 ^ v1292
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 0, 1))) = uint8(v1293)
	v1295 = int32(1)
	v1296 = v1272 + v1295
	v1297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1296)), 0, 1))))
	v1300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263+v1295)), 0, 1))))
	v1301 = v1297 ^ v1300
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1296)), 0, 1))) = uint8(v1301)
	v1303 = int32(2)
	v1304 = v1272 + v1303
	v1305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 0, 1))))
	v1308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263+v1303)), 0, 1))))
	v1309 = v1305 ^ v1308
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 0, 1))) = uint8(v1309)
	v1311 = int32(3)
	v1312 = v1272 + v1311
	v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 0, 1))))
	v1316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263+v1311)), 0, 1))))
	v1317 = v1313 ^ v1316
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1312)), 0, 1))) = uint8(v1317)
	v1319 = int32(4)
	v1324 = v1269 - v1319
	if v1324 != 0 {
		v1263 = v1263 + v1319
		v1269 = v1324
		v1272 = v1272 + v1319
		goto L395
	} else {
		goto L397
	}
L396:
	;
	goto L366
L397:
	;
	goto L396
L398:
	;
	goto L311
L399:
	;
	goto L167
L400:
	;
	v1416 = v1374
	goto L19
L401:
	;
	v1393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 548, 1))))
	switch v1393 - int32(5) {
	case 0:
		goto L408
	case 1:
		goto L407
	case 2:
		goto L406
	case 3:
		goto L405
	default:
		goto L404
	}
L402:
	;
	goto L403
L403:
	;
	goto L400
L404:
	;
	v1400 = base.AtomicFence(m)
	base.MemoryFill(m, v33, int32(0), int32(552))
	v1404 = base.AtomicFence(m)
	goto L403
L405:
	;
	F_wc_Sha512Free(m, v33)
	mBase = m.M
	goto L404
L406:
	;
	F_wc_Sha512Free(m, v33)
	mBase = m.M
	goto L404
L407:
	;
	F_wc_Sha224Free(m, v33)
	mBase = m.M
	goto L404
L408:
	;
	F_wc_Sha224Free(m, v33)
	mBase = m.M
	goto L404
L409:
	;
	v1441 = v59 & int32(2147483644)
	if v1441 != 0 {
		goto L412
	} else {
		goto L413
	}
L410:
	;
	v1451 = v33 + int32(560)
	v1452 = v59
	goto L411
L411:
	;
	if v1452 == int32(0) {
		goto L415
	} else {
		goto L416
	}
L412:
	;
	base.MemoryFill(m, v33+int32(560), int32(0), v1441)
	goto L414
L413:
	;
	goto L414
L414:
	;
	v1451 = v33 + int32(560) + v1441
	v1452 = v59 & int32(3)
	goto L411
L415:
	;
	v1459 = base.AtomicFence(m)
	v1471 = v1416
	goto L1
L416:
	;
	if v1452 == int32(0) {
		goto L415
	} else {
		goto L417
	}
L417:
	;
	base.MemoryFill(m, v1451, int32(0), v1452)
	goto L415
}
func F_wc_ParseCRLReasonFromExtensions(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v542 int32
	_ = v542
	var v569 int32
	_ = v569
	v5 = int32(-173)
	if l0 == int32(0) {
		v569 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v569
L2:
	;
	if l2 == int32(0) {
		v569 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = int32(0)
	if base.Ui32(l1) <= base.Ui32(v10) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v569 = v10
	goto L1
L5:
	;
	goto L4
L6:
	;
	if l0 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v24 = v10
	goto L8
L8:
	;
	if base.Ui32(l1) <= base.Ui32(v24) {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	goto L5
L10:
	;
	v36 = l0 + v24
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v37 != int32(48) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v41 = v24 + int32(2)
	if base.Ui32(l1) < base.Ui32(v41) {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v44 = base.I32_extend8_s(v43)
	if int32(0) <= v44 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v186 = v179 + v180
	if base.Ui32(l1) < base.Ui32(v186) {
		goto L5
	} else {
		goto L41
	}
L14:
	;
	v179 = v43
	v180 = v41
	goto L13
L15:
	;
	goto L16
L16:
	;
	v48 = v43 & int32(127)
	if v44 != int32(-128) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	if v164 < int32(0) {
		goto L5
	} else {
		goto L39
	}
L18:
	;
	v72 = int32(3)
	v73 = v43 & v72
	if base.Ui32(v72) <= base.Ui32(v48-int32(1)) {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v68 = v24 + int32(3)
	if base.Ui32(l1) < base.Ui32(v68) {
		goto L5
	} else {
		goto L27
	}
L20:
	;
	if v48 == int32(1) {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	v62 = int32(0)
	goto L22
L22:
	;
	v63 = v41 + v48
	if base.Ui32(l1) < base.Ui32(v63) {
		goto L5
	} else {
		goto L25
	}
L23:
	;
	if base.Ui32(int32(4)) < base.Ui32(v48) {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v62 = int32(1) << (uint(v48<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L22
L25:
	;
	if v48 != 0 {
		v70 = v62
		v71 = v63
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v164 = int32(0)
	v165 = v41
	v167 = v62
	goto L17
L27:
	;
	v70 = int32(128)
	v71 = v68
	goto L18
L28:
	;
	v164 = v152
	v165 = v71
	v167 = v70
	goto L17
L29:
	;
	v80 = v43 & int32(124)
	v83 = v24 + v80 + int32(2)
	v88 = v80
	goto L32
L30:
	;
	v119 = int32(0)
	v120 = v41
	goto L31
L31:
	;
	v131 = l0 + v120
	v132 = v119
	v137 = v73
	goto L36
L32:
	;
	v97 = v88 - int32(4)
	if v97 != 0 {
		v88 = v97
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v83-int32(4))), 0, 4)))
	v107 = int32(8)
	v111 = int32(base.Ui32((v101^base.I32_rotr(v101, int32(16)))&int32(-16711936))>>(uint(v107)%32)) ^ base.I32_rotr(v101, v107)
	if v73 == int32(0) {
		v152 = v111
		goto L28
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v119 = v111
	v120 = v83
	goto L31
L36:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	v142 = v139 | v132<<(uint(int32(8))%32)
	v143 = int32(1)
	v146 = v137 - v143
	if v146 != 0 {
		v131 = v131 + v143
		v132 = v142
		v137 = v146
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v152 = v142
	goto L28
L38:
	;
	goto L37
L39:
	;
	if base.Ui32(v164) < base.Ui32(v167) {
		goto L5
	} else {
		goto L40
	}
L40:
	;
	v179 = v164
	v180 = v165
	goto L13
L41:
	;
	if base.Ui32(v179) < base.Ui32(int32(5)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	if base.Ui32(v186) < base.Ui32(l1) {
		v24 = v186
		goto L8
	} else {
		goto L117
	}
L43:
	;
	v190 = l0 + v180
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v191 != int32(6) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(1))), 0, 1))))
	if v196 != int32(3) {
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 2, 2))))
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(4))), 0, 1))))
	if v199^int32(7509)|(v204^int32(21)) != 0 {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v209 = v180 + int32(5)
	if base.Ui32(v186) < base.Ui32(v180+int32(6)) {
		v225 = v209
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v228 = v225 + int32(1)
	if base.Ui32(v186) < base.Ui32(v228) {
		goto L42
	} else {
		goto L52
	}
L48:
	;
	v213 = l0 + v209
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	if v214 != int32(1) {
		v225 = v209
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v218 = v180 + int32(8)
	if base.Ui32(v186) < base.Ui32(v218) {
		goto L5
	} else {
		goto L50
	}
L50:
	;
	v220 = int32(1)
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v220)), 0, 1))))
	if v222 != v220 {
		goto L5
	} else {
		goto L51
	}
L51:
	;
	v225 = v218
	goto L47
L52:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v225)), 0, 1))))
	if v231 != int32(4) {
		goto L42
	} else {
		goto L53
	}
L53:
	;
	v235 = v225 + int32(2)
	if base.Ui32(v186) < base.Ui32(v235) {
		goto L42
	} else {
		goto L54
	}
L54:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v228)), 0, 1))))
	v239 = base.I32_extend8_s(v238)
	if int32(0) <= v239 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if base.Ui32(v186) < base.Ui32(v374+v375) {
		goto L42
	} else {
		goto L83
	}
L56:
	;
	v374 = v238
	v375 = v235
	goto L55
L57:
	;
	goto L58
L58:
	;
	v243 = v238 & int32(127)
	if v239 != int32(-128) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	if v359 < int32(0) {
		goto L42
	} else {
		goto L81
	}
L60:
	;
	v267 = int32(3)
	v268 = v238 & v267
	if base.Ui32(v267) <= base.Ui32(v243-int32(1)) {
		goto L71
	} else {
		goto L72
	}
L61:
	;
	v263 = v225 + int32(3)
	if base.Ui32(v186) < base.Ui32(v263) {
		goto L42
	} else {
		goto L69
	}
L62:
	;
	if v243 == int32(1) {
		goto L61
	} else {
		goto L65
	}
L63:
	;
	v257 = int32(0)
	goto L64
L64:
	;
	v258 = v235 + v243
	if base.Ui32(v186) < base.Ui32(v258) {
		goto L42
	} else {
		goto L67
	}
L65:
	;
	if base.Ui32(int32(4)) < base.Ui32(v243) {
		goto L42
	} else {
		goto L66
	}
L66:
	;
	v257 = int32(1) << (uint(v243<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L64
L67:
	;
	if v243 != 0 {
		v265 = v257
		v266 = v258
		goto L60
	} else {
		goto L68
	}
L68:
	;
	v359 = int32(0)
	v360 = v235
	v363 = v257
	goto L59
L69:
	;
	v265 = int32(128)
	v266 = v263
	goto L60
L70:
	;
	v359 = v347
	v360 = v266
	v363 = v265
	goto L59
L71:
	;
	v275 = v238 & int32(124)
	v278 = v225 + v275 + int32(2)
	v284 = v275
	goto L74
L72:
	;
	v314 = int32(0)
	v315 = v235
	goto L73
L73:
	;
	v326 = l0 + v315
	v327 = v314
	v332 = v268
	goto L78
L74:
	;
	v292 = v284 - int32(4)
	if v292 != 0 {
		v284 = v292
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v278-int32(4))), 0, 4)))
	v302 = int32(8)
	v306 = int32(base.Ui32((v296^base.I32_rotr(v296, int32(16)))&int32(-16711936))>>(uint(v302)%32)) ^ base.I32_rotr(v296, v302)
	if v268 == int32(0) {
		v347 = v306
		goto L70
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v314 = v306
	v315 = v278
	goto L73
L78:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v337 = v334 | v327<<(uint(int32(8))%32)
	v338 = int32(1)
	v341 = v332 - v338
	if v341 != 0 {
		v326 = v326 + v338
		v327 = v337
		v332 = v341
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v347 = v337
	goto L70
L80:
	;
	goto L79
L81:
	;
	if base.Ui32(v359) < base.Ui32(v363) {
		goto L42
	} else {
		goto L82
	}
L82:
	;
	v374 = v359
	v375 = v360
	goto L55
L83:
	;
	v384 = v375 + int32(1)
	if base.Ui32(v186) < base.Ui32(v384) {
		goto L42
	} else {
		goto L84
	}
L84:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v375)), 0, 1))))
	if v387 != int32(10) {
		goto L42
	} else {
		goto L85
	}
L85:
	;
	v391 = v375 + int32(2)
	if base.Ui32(v186) < base.Ui32(v391) {
		goto L42
	} else {
		goto L86
	}
L86:
	;
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v384)), 0, 1))))
	v395 = base.I32_extend8_s(v394)
	if int32(0) <= v395 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v530 != int32(1) {
		goto L42
	} else {
		goto L115
	}
L88:
	;
	v530 = v394
	v532 = v391
	goto L87
L89:
	;
	goto L90
L90:
	;
	v399 = v394 & int32(127)
	if v395 != int32(-128) {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	if v515 < int32(0) {
		goto L42
	} else {
		goto L113
	}
L92:
	;
	v423 = int32(3)
	v424 = v394 & v423
	if base.Ui32(v423) <= base.Ui32(v399-int32(1)) {
		goto L103
	} else {
		goto L104
	}
L93:
	;
	v419 = v375 + int32(3)
	if base.Ui32(v186) < base.Ui32(v419) {
		goto L42
	} else {
		goto L101
	}
L94:
	;
	if v399 == int32(1) {
		goto L93
	} else {
		goto L97
	}
L95:
	;
	v413 = int32(0)
	goto L96
L96:
	;
	v414 = v391 + v399
	if base.Ui32(v186) < base.Ui32(v414) {
		goto L42
	} else {
		goto L99
	}
L97:
	;
	if base.Ui32(int32(4)) < base.Ui32(v399) {
		goto L42
	} else {
		goto L98
	}
L98:
	;
	v413 = int32(1) << (uint(v399<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L96
L99:
	;
	if v399 != 0 {
		v421 = v413
		v422 = v414
		goto L92
	} else {
		goto L100
	}
L100:
	;
	v515 = int32(0)
	v517 = v391
	v519 = v413
	goto L91
L101:
	;
	v421 = int32(128)
	v422 = v419
	goto L92
L102:
	;
	v515 = v503
	v517 = v422
	v519 = v421
	goto L91
L103:
	;
	v431 = v394 & int32(124)
	v434 = v375 + v431 + int32(2)
	v439 = v431
	goto L106
L104:
	;
	v470 = int32(0)
	v472 = v391
	goto L105
L105:
	;
	v482 = l0 + v472
	v483 = v470
	v488 = v424
	goto L110
L106:
	;
	v448 = v439 - int32(4)
	if v448 != 0 {
		v439 = v448
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v434-int32(4))), 0, 4)))
	v458 = int32(8)
	v462 = int32(base.Ui32((v452^base.I32_rotr(v452, int32(16)))&int32(-16711936))>>(uint(v458)%32)) ^ base.I32_rotr(v452, v458)
	if v424 == int32(0) {
		v503 = v462
		goto L102
	} else {
		goto L109
	}
L108:
	;
	goto L107
L109:
	;
	v470 = v462
	v472 = v434
	goto L105
L110:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))))
	v493 = v490 | v483<<(uint(int32(8))%32)
	v494 = int32(1)
	v497 = v488 - v494
	if v497 != 0 {
		v482 = v482 + v494
		v483 = v493
		v488 = v497
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v503 = v493
	goto L102
L112:
	;
	goto L111
L113:
	;
	if base.Ui32(v515) < base.Ui32(v519) {
		goto L42
	} else {
		goto L114
	}
L114:
	;
	v530 = v515
	v532 = v517
	goto L87
L115:
	;
	if base.Ui32(v186) < base.Ui32(v530+v532) {
		goto L42
	} else {
		goto L116
	}
L116:
	;
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v532)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v542
	goto L42
L117:
	;
	goto L9
}
func F_wc_PeekErrorNode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	v6 = int32(-106)
	v10 = F___pthread_mutex_lock(m, int32(18995920))
	mBase = m.M
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v11 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v11 = v6
	goto L4
L3:
	;
	v11 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	if int32(0) <= l0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v65 = v6
	goto L7
L7:
	;
	return v65
L8:
	;
	v59 = F___pthread_mutex_unlock(m, int32(18995920))
	mBase = m.M
	goto L29
L9:
	;
	if v37 == int32(0) {
		v55 = int32(-192)
		goto L8
	} else {
		goto L18
	}
L10:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4)))
	if l0 == int32(0) {
		v37 = v17
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4)))
	v37 = v32
	goto L9
L13:
	;
	v20 = l0
	v24 = v17
	goto L14
L14:
	;
	if v24 == int32(0) {
		v55 = int32(-173)
		goto L8
	} else {
		goto L16
	}
L15:
	;
	v37 = v28
	goto L9
L16:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v30 = v20 - int32(1)
	if v30 != 0 {
		v20 = v30
		v24 = v28
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	if l1 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37 + int32(92)
	goto L21
L20:
	;
	goto L21
L21:
	;
	if l2 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v37 + int32(12)
	goto L24
L23:
	;
	goto L24
L24:
	;
	if l3 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v47
	goto L27
L26:
	;
	goto L27
L27:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 172, 4)))
	v55 = v49
	goto L8
L28:
	;
	v65 = v55
	goto L7
L29:
	;
	goto L31
L31:
	;
	goto L28
}
func F_wc_PemCertToDer_ex(m *base.Module, l0 int32, l1 int32) int32 {
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	v7 = m.G0
	v9 = v7 - int32(1024)
	m.G0 = v9
	if l0 == int32(0) {
		v62 = int32(-173)
		m.G0 = v9 + int32(1024)
		return v62
	} else {
		v14 = int32(-291)
		v16 = F_fopen(m, l0, int32(8707508))
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				v62 = v14
				m.G0 = v9 + int32(1024)
				return v62
			} else {
				v24 = F_fseek(m, v16, int32(0), int32(2))
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v24 != 0 {
						v59 = F_fclose(m, v16)
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							v62 = v14
							m.G0 = v9 + int32(1024)
							return v62
						}
					} else {
						v26 = F_ftell(m, v16)
						if v26 <= int32(0) {
							v59 = F_fclose(m, v16)
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								v62 = v14
								m.G0 = v9 + int32(1024)
								return v62
							}
						} else {
							v29 = int32(0)
							v31 = F_fseek(m, v16, v29, v29)
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v31 != 0 {
									v59 = F_fclose(m, v16)
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v62 = v14
										m.G0 = v9 + int32(1024)
										return v62
									}
								} else {
									if base.Ui32(v26) < base.Ui32(int32(1025)) {
										v40 = v9
										v42 = F_fread(m, v40, int32(1), v26, v16)
										v43 = m.ExcPending
										if v43 != 0 {
											return int32(0)
										} else {
											if v42 == v26 {
												v46 = int32(0)
												v49 = F_PemToDer(m, v40, v26, int32(6), l1, v46, v46, v46)
												v50 = m.ExcPending
												if v50 != 0 {
													return int32(0)
												} else {
													v51 = v49
													v52 = F_fclose(m, v16)
													v53 = m.ExcPending
													if v53 != 0 {
														return int32(0)
													} else {
														if base.Ui32(v26) < base.Ui32(int32(1025)) {
															v62 = v51
															m.G0 = v9 + int32(1024)
															return v62
														} else {
															F_wolfSSL_Free(m, v40)
															v57 = m.ExcPending
															if v57 != 0 {
																return int32(0)
															} else {
																v62 = v51
																m.G0 = v9 + int32(1024)
																return v62
															}
														}
													}
												}
											} else {
												v51 = v14
												v52 = F_fclose(m, v16)
												v53 = m.ExcPending
												if v53 != 0 {
													return int32(0)
												} else {
													if base.Ui32(v26) < base.Ui32(int32(1025)) {
														v62 = v51
														m.G0 = v9 + int32(1024)
														return v62
													} else {
														F_wolfSSL_Free(m, v40)
														v57 = m.ExcPending
														if v57 != 0 {
															return int32(0)
														} else {
															v62 = v51
															m.G0 = v9 + int32(1024)
															return v62
														}
													}
												}
											}
										}
									} else {
										v35 = F_wolfSSL_Malloc(m, v26)
										v36 = m.ExcPending
										if v36 != 0 {
											return int32(0)
										} else {
											if v35 != 0 {
												v40 = v35
												v42 = F_fread(m, v40, int32(1), v26, v16)
												v43 = m.ExcPending
												if v43 != 0 {
													return int32(0)
												} else {
													if v42 == v26 {
														v46 = int32(0)
														v49 = F_PemToDer(m, v40, v26, int32(6), l1, v46, v46, v46)
														v50 = m.ExcPending
														if v50 != 0 {
															return int32(0)
														} else {
															v51 = v49
															v52 = F_fclose(m, v16)
															v53 = m.ExcPending
															if v53 != 0 {
																return int32(0)
															} else {
																if base.Ui32(v26) < base.Ui32(int32(1025)) {
																	v62 = v51
																	m.G0 = v9 + int32(1024)
																	return v62
																} else {
																	F_wolfSSL_Free(m, v40)
																	v57 = m.ExcPending
																	if v57 != 0 {
																		return int32(0)
																	} else {
																		v62 = v51
																		m.G0 = v9 + int32(1024)
																		return v62
																	}
																}
															}
														}
													} else {
														v51 = v14
														v52 = F_fclose(m, v16)
														v53 = m.ExcPending
														if v53 != 0 {
															return int32(0)
														} else {
															if base.Ui32(v26) < base.Ui32(int32(1025)) {
																v62 = v51
																m.G0 = v9 + int32(1024)
																return v62
															} else {
																F_wolfSSL_Free(m, v40)
																v57 = m.ExcPending
																if v57 != 0 {
																	return int32(0)
																} else {
																	v62 = v51
																	m.G0 = v9 + int32(1024)
																	return v62
																}
															}
														}
													}
												}
											} else {
												v37 = F_fclose(m, v16)
												v38 = m.ExcPending
												if v38 != 0 {
													return int32(0)
												} else {
													v62 = int32(-125)
													m.G0 = v9 + int32(1024)
													return v62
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
func F_wc_PullErrorNode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v5 = int32(-106)
	v9 = F___pthread_mutex_lock(m, int32(18995920))
	mBase = m.M
	if v9 != 0 {
		v10 = v5
	} else {
		v10 = int32(0)
	}
	if v10 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4)))
		if v14 != 0 {
			if l0 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14 + int32(92)
			} else {
			}
			if l1 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v14 + int32(12)
			} else {
			}
			if l2 != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v21
			} else {
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4)))
			v28 = v26
		} else {
			v28 = int32(-192)
		}
		v32 = F___pthread_mutex_unlock(m, int32(18995920))
		mBase = m.M
		v34 = v28
	} else {
		v34 = v5
	}
	return v34
}
func F_wc_RemoveErrorNode(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v82 int32
	_ = v82
	v7 = F___pthread_mutex_lock(m, int32(18995920))
	mBase = m.M
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v8 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v8 = int32(-106)
	goto L4
L3:
	;
	v8 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	if l0 != int32(-1) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	return
L8:
	;
	if v32 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4)))
	if l0 <= int32(0) {
		v32 = v14
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4)))
	v32 = v30
	goto L8
L12:
	;
	if v14 == int32(0) {
		v32 = v14
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v19 = l0
	v20 = v14
	goto L14
L14:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v22 == int32(0) {
		v32 = v22
		goto L8
	} else {
		goto L16
	}
L15:
	;
	v32 = v22
	goto L8
L16:
	;
	v25 = int32(1)
	if base.Ui32(v25) < base.Ui32(v19) {
		v19 = v19 - v25
		v20 = v22
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v82 = F___pthread_mutex_unlock(m, int32(18995920))
	mBase = m.M
	goto L39
L19:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	if v37 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v36
	goto L22
L21:
	;
	goto L22
L22:
	;
	if v36 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v39
	goto L25
L24:
	;
	goto L25
L25:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4)))
	if v32 == v42 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4))) = v45
	goto L28
L27:
	;
	goto L28
L28:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4)))
	if v32 == v48 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4))) = v51
	goto L31
L30:
	;
	goto L31
L31:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4)))
	if v32 == v54 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v57
	goto L34
L33:
	;
	goto L34
L34:
	;
	F_wolfSSL_Free(m, v32)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return
L36:
	;
	v61 = int32(18995904)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4)))
	v64 = v62 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4))) = v64
	if v64 != 0 {
		goto L18
	} else {
		goto L37
	}
L37:
	;
	v67 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v67
	goto L18
L38:
	;
	goto L7
L39:
	;
	goto L41
L41:
	;
	goto L38
}
func F_wc_RsaKeyToPublicDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(208)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v5
	v14 = int32(-173)
	if l0 == v5 {
		v59 = v14
		v60 = v5
		v61 = int32(0)
	} else {
		if l1 != 0 {
			if l2 < int32(6) {
				v59 = v14
				v60 = v5
				v61 = int32(0)
			} else {
				v23 = int32(0)
				base.MemoryFill(m, v10+int32(16), v23, int32(180))
				v26 = int32(8)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 1))) = uint8(v26)
				v28 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 113, 1))) = uint8(v28)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = int32(15937980)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 192, 1))) = uint8(v26)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 184, 4))) = l0 + int32(2060)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(9)
				if l3 != 0 {
					v42 = v23
				} else {
					v42 = int32(6)
				}
				if l3 != 0 {
					v51 = int32(0)
				} else {
					v51 = int32(120)
				}
				v57 = F_SizeASN_Items(m, v42<<(uint(int32(2))%32)+int32(15938528), v10+int32(16)+v51, int32(9)-v42, v10+int32(12))
				mBase = m.M
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				v59 = v57
				v60 = v42
				v61 = v58
			}
		} else {
			v23 = int32(0)
			base.MemoryFill(m, v10+int32(16), v23, int32(180))
			v26 = int32(8)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 1))) = uint8(v26)
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 113, 1))) = uint8(v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = int32(15937980)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 192, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 184, 4))) = l0 + int32(2060)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(9)
			if l3 != 0 {
				v42 = v23
			} else {
				v42 = int32(6)
			}
			if l3 != 0 {
				v51 = int32(0)
			} else {
				v51 = int32(120)
			}
			v57 = F_SizeASN_Items(m, v42<<(uint(int32(2))%32)+int32(15938528), v10+int32(16)+v51, int32(9)-v42, v10+int32(12))
			mBase = m.M
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v59 = v57
			v60 = v42
			v61 = v58
		}
	}
	if base.Ui32(l2) < base.Ui32(v61) {
		v65 = int32(-132)
	} else {
		v65 = int32(0)
	}
	if v59 != 0 {
		v66 = v59
	} else {
		v66 = v65
	}
	if l1 != 0 {
		v67 = v66
	} else {
		v67 = v59
	}
	if l1 == int32(0) {
	} else {
		if v67 != 0 {
		} else {
			v81 = F_SetASN_Items(m, v60<<(uint(int32(2))%32)+int32(15938528), v10+int32(16)+v60*int32(20), int32(9)-v60, l1)
			mBase = m.M
		}
	}
	m.G0 = v10 + int32(208)
	if v67 != 0 {
		v85 = v67
	} else {
		v85 = v61
	}
	return v85
}
func F_wc_RsaPad_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v232 int32
	_ = v232
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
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
	var v400 int32
	_ = v400
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460, v460__h uint64
	_, _ = v460, v460__h
	var v462, v462__h uint64
	_, _ = v462, v462__h
	var v463, v463__h uint64
	_, _ = v463, v463__h
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591, v591__h uint64
	_, _ = v591, v591__h
	var v593, v593__h uint64
	_, _ = v593, v593__h
	var v594, v594__h uint64
	_, _ = v594, v594__h
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718, v718__h uint64
	_, _ = v718, v718__h
	var v720, v720__h uint64
	_, _ = v720, v720__h
	var v721, v721__h uint64
	_, _ = v721, v721__h
	var v724 int32
	_ = v724
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v880 int32
	_ = v880
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v906, v906__h uint64
	_, _ = v906, v906__h
	var v908, v908__h uint64
	_, _ = v908, v908__h
	var v909, v909__h uint64
	_, _ = v909, v909__h
	var v912 int32
	_ = v912
	var v917 int32
	_ = v917
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v993 int32
	_ = v993
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1036 int32
	_ = v1036
	var v1037, v1037__h uint64
	_, _ = v1037, v1037__h
	var v1039, v1039__h uint64
	_, _ = v1039, v1039__h
	var v1040, v1040__h uint64
	_, _ = v1040, v1040__h
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1095 int32
	_ = v1095
	var v1097 int32
	_ = v1097
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1151 int32
	_ = v1151
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1163 int32
	_ = v1163
	var v1164, v1164__h uint64
	_, _ = v1164, v1164__h
	var v1166, v1166__h uint64
	_, _ = v1166, v1166__h
	var v1167, v1167__h uint64
	_, _ = v1167, v1167__h
	var v1170 int32
	_ = v1170
	var v1175 int32
	_ = v1175
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1195 int32
	_ = v1195
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1264 int32
	_ = v1264
	var v1276 int32
	_ = v1276
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1295 int32
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1312 int32
	_ = v1312
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1332 int32
	_ = v1332
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1347 int32
	_ = v1347
	var v1356 int32
	_ = v1356
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1372 int32
	_ = v1372
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1388 int32
	_ = v1388
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1396 int32
	_ = v1396
	var v1406 int32
	_ = v1406
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1416 int32
	_ = v1416
	var v1418 int32
	_ = v1418
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1428 int32
	_ = v1428
	var v1431 int32
	_ = v1431
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1462 int32
	_ = v1462
	var v1464 int32
	_ = v1464
	var v1466 int32
	_ = v1466
	var v1469 int32
	_ = v1469
	var v1473 int32
	_ = v1473
	var v1478 int32
	_ = v1478
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1485 int32
	_ = v1485
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1505 int32
	_ = v1505
	var v1511 int32
	_ = v1511
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1521 int32
	_ = v1521
	var v1526 int32
	_ = v1526
	var v1536 int32
	_ = v1536
	var v1548 int32
	_ = v1548
	var v1556 int32
	_ = v1556
	var v1562 int32
	_ = v1562
	var v1568 int32
	_ = v1568
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1602 int32
	_ = v1602
	var v1608 int32
	_ = v1608
	var v1611 int32
	_ = v1611
	var v1615 int32
	_ = v1615
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1636 int32
	_ = v1636
	var v1641 int32
	_ = v1641
	var v1648 int32
	_ = v1648
	var v1651 int32
	_ = v1651
	var v1652, v1652__h uint64
	_, _ = v1652, v1652__h
	var v1654, v1654__h uint64
	_, _ = v1654, v1654__h
	var v1655, v1655__h uint64
	_, _ = v1655, v1655__h
	var v1658 int32
	_ = v1658
	var v1663 int32
	_ = v1663
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1686 int32
	_ = v1686
	var v1687 int32
	_ = v1687
	var v1700 int32
	_ = v1700
	var v1701 int32
	_ = v1701
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1707 int32
	_ = v1707
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1738 int32
	_ = v1738
	var v1743 int32
	_ = v1743
	var v1756 int32
	_ = v1756
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1768 int32
	_ = v1768
	var v1775 int32
	_ = v1775
	var v1776, v1776__h uint64
	_, _ = v1776, v1776__h
	var v1778, v1778__h uint64
	_, _ = v1778, v1778__h
	var v1779, v1779__h uint64
	_, _ = v1779, v1779__h
	var v1782 int32
	_ = v1782
	var v1787 int32
	_ = v1787
	var v1790 int32
	_ = v1790
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1808 int32
	_ = v1808
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1827 int32
	_ = v1827
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1831 int32
	_ = v1831
	var v1832 int32
	_ = v1832
	var v1834 int32
	_ = v1834
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1856 int32
	_ = v1856
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1871 int32
	_ = v1871
	var v1872 int32
	_ = v1872
	var v1873 int32
	_ = v1873
	var v1875 int32
	_ = v1875
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1880 int32
	_ = v1880
	var v1881 int32
	_ = v1881
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1885 int32
	_ = v1885
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1899 int32
	_ = v1899
	var v1904 int32
	_ = v1904
	var v1918 int32
	_ = v1918
	var v1924 int32
	_ = v1924
	var v1938 int32
	_ = v1938
	var v1952 int32
	_ = v1952
	v5 = l4
	v17 = m.G0
	v19 = v17 - int32(1168)
	m.G0 = v19
	switch l6 {
	case 0:
		goto L4
	case 1:
		goto L3
	case 2:
		goto L2
	default:
		v1938 = int32(-201)
		goto L1
	}
L1:
	;
	m.G0 = v19 + int32(1168)
	return v1938
L2:
	;
	v1356 = l7 - int32(1)
	if base.Ui32(v1356) <= base.Ui32(int32(19)) {
		goto L310
	} else {
		goto L311
	}
L3:
	;
	if l10 != 0 {
		goto L81
	} else {
		goto L82
	}
L4:
	;
	v22 = int32(-173)
	if l0 == int32(0) {
		v1938 = v22
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l1 == int32(0) {
		v1938 = v22
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if l2 == int32(0) {
		v1938 = v22
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if l3 == int32(0) {
		v1938 = v22
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(l3-int32(11)) < base.Ui32(l1) {
		v1938 = int32(-201)
		goto L1
	} else {
		goto L9
	}
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v5)
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v36)
	if v5 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v287 = int32(0)
	v288 = l2 + l3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+(l1^int32(-1)))), 0, 1))) = uint8(v287)
	if l1 == v287 {
		v1938 = v287
		goto L1
	} else {
		goto L80
	}
L11:
	;
	v42 = l3 - l1 - int32(3)
	if v42 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v49 = int32(2)
	v51 = l3 - l1
	v53 = v51 - v49
	v54 = F_wc_RNG_GenerateBlock(m, l5, l2+v49, v53)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	base.MemoryFill(m, l2+int32(2), int32(255), v42)
	goto L10
L15:
	;
	return int32(0)
L16:
	;
	if v54 != 0 {
		v1938 = v54
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v53) < base.Ui32(int32(2)) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v62 = v51 - int32(3)
	if base.Ui32(int32(16)) <= base.Ui32(v62) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v66 = v62 & int32(-16)
	v76 = int32(0)
	goto L22
L20:
	;
	v232 = int32(1)
	goto L21
L21:
	;
	v252 = l1 + v232 - l3 + int32(2)
	v259 = l2 + v232 + int32(1)
	goto L74
L22:
	;
	v86 = l2 + v76
	v88 = v86 + int32(2)
	v89 = int32(0)
	v92, v92__h = base.Simd_p_fx791(m, v88, 0x0, 0x0)
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, v89)&int32(1) != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v62 == v66 {
		goto L10
	} else {
		goto L73
	}
L24:
	;
	v97 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v97)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v99 = int32(1)
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, v99)&v99 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v105 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(3))), 0, 1))) = uint8(v105)
	goto L29
L28:
	;
	goto L29
L29:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(2))&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v113 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(4))), 0, 1))) = uint8(v113)
	goto L32
L31:
	;
	goto L32
L32:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(3))&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v121 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(5))), 0, 1))) = uint8(v121)
	goto L35
L34:
	;
	goto L35
L35:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(4))&int32(1) != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v129 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(6))), 0, 1))) = uint8(v129)
	goto L38
L37:
	;
	goto L38
L38:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(5))&int32(1) != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v137 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(7))), 0, 1))) = uint8(v137)
	goto L41
L40:
	;
	goto L41
L41:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(6))&int32(1) != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v145 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(8))), 0, 1))) = uint8(v145)
	goto L44
L43:
	;
	goto L44
L44:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(7))&int32(1) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v153 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(9))), 0, 1))) = uint8(v153)
	goto L47
L46:
	;
	goto L47
L47:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(8))&int32(1) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v161 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(10))), 0, 1))) = uint8(v161)
	goto L50
L49:
	;
	goto L50
L50:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(9))&int32(1) != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(11))), 0, 1))) = uint8(v169)
	goto L53
L52:
	;
	goto L53
L53:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(10))&int32(1) != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v177 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(12))), 0, 1))) = uint8(v177)
	goto L56
L55:
	;
	goto L56
L56:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(11))&int32(1) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v185 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(13))), 0, 1))) = uint8(v185)
	goto L59
L58:
	;
	goto L59
L59:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(12))&int32(1) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v193 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(14))), 0, 1))) = uint8(v193)
	goto L62
L61:
	;
	goto L62
L62:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(13))&int32(1) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v201 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(15))), 0, 1))) = uint8(v201)
	goto L65
L64:
	;
	goto L65
L65:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(14))&int32(1) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v209 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(16))), 0, 1))) = uint8(v209)
	goto L68
L67:
	;
	goto L68
L68:
	;
	if base.Simd_p_i8x16_extract_lane_u(v92, v92__h, int32(15))&int32(1) != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v217 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(17))), 0, 1))) = uint8(v217)
	goto L71
L70:
	;
	goto L71
L71:
	;
	v220 = v76 + int32(16)
	if v66 != v220 {
		v76 = v220
		goto L22
	} else {
		goto L72
	}
L72:
	;
	goto L23
L73:
	;
	v232 = v66 | int32(1)
	goto L21
L74:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	if v262 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L10
L76:
	;
	v265 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v265)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v267 = int32(1)
	v270 = v252 + v267
	if v270 != 0 {
		v252 = v270
		v259 = v259 + v267
		goto L74
	} else {
		goto L79
	}
L79:
	;
	goto L75
L80:
	;
	base.MemoryCopy(m, v288-l1, l0, l1)
	v1938 = v287
	goto L1
L81:
	;
	v300 = l9
	goto L83
L82:
	;
	v300 = int32(1)
	goto L83
L83:
	;
	if v300 == int32(0) {
		v1938 = int32(-132)
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v306 = l7 - int32(1)
	if base.Ui32(v306) <= base.Ui32(int32(19)) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v314 < int32(0) {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v314 = v313
	goto L88
L87:
	;
	v314 = int32(-173)
	goto L88
L88:
	;
	goto L85
L89:
	;
	v1938 = v314
	goto L1
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(int32(64)) < base.Ui32(v314) {
		v1938 = int32(-125)
		goto L1
	} else {
		goto L92
	}
L92:
	;
	v324 = F_wc_Hash_ex(m, l7, l9, l10, v19-int32(-64), v314, int32(0), int32(-2))
	mBase = m.M
	goto L93
L93:
	;
	if v324 != 0 {
		v1938 = v324
		goto L1
	} else {
		goto L94
	}
L94:
	;
	v325 = int32(-173)
	v327 = v314 << (uint(int32(1)) % 32)
	if base.Ui32(l3) < base.Ui32(v327+int32(2)) {
		v1938 = v325
		goto L1
	} else {
		goto L95
	}
L95:
	;
	if base.Ui32(l3-v327-int32(2)) < base.Ui32(l1) {
		v1938 = v325
		goto L1
	} else {
		goto L96
	}
L96:
	;
	if base.Ui32(l3) < base.Ui32(l1) {
		v1938 = int32(-132)
		goto L1
	} else {
		goto L97
	}
L97:
	;
	v337 = l3 - l1
	if l1 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	base.MemoryCopy(m, l2+v337, l0, l1)
	goto L100
L99:
	;
	goto L100
L100:
	;
	v342 = l3 + (l1 ^ int32(-1))
	v344 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v342)), 0, 1))) = uint8(v344)
	v347 = v342 - v344
	v348 = v337 - v327
	v350 = v348 - int32(2)
	if v350 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	base.MemoryFill(m, v347+l2-v348+int32(3), int32(0), v350)
	goto L103
L102:
	;
	goto L103
L103:
	;
	if v314 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	base.MemoryCopy(m, l2+(v347-(v314+v348))+int32(3), v19-int32(-64), v314)
	goto L106
L105:
	;
	goto L106
L106:
	;
	v365 = F_wc_RNG_GenerateBlock(m, l5, v19, v314)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L15
	} else {
		goto L107
	}
L107:
	;
	if v365 != 0 {
		v1938 = v365
		goto L1
	} else {
		goto L108
	}
L108:
	;
	v370 = l3 + (v314 ^ int32(-1))
	if base.Ui32(int32(1032)) < base.Ui32(v370) {
		v1938 = int32(-125)
		goto L1
	} else {
		goto L109
	}
L109:
	;
	if v370 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	base.MemoryFill(m, v19+int32(128), int32(0), v370)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v380 = int32(-173)
	v382 = l8 - int32(1)
	if base.Ui32(int32(25)) < base.Ui32(v382) {
		v395 = v380
		goto L114
	} else {
		goto L115
	}
L113:
	;
	if v395 != 0 {
		v1938 = v395
		goto L1
	} else {
		goto L117
	}
L114:
	;
	goto L113
L115:
	;
	if int32(base.Ui32(int32(33554495))>>(uint(v382)%32))&int32(1) == int32(0) {
		v395 = v380
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(15987160))), 0, 1))))
	v394 = F_RsaMGF1(m, v393, v19, v314, v19+int32(128), v370)
	mBase = m.M
	v395 = v394
	goto L114
L117:
	;
	v397 = l2 + int32(1)
	v398 = v397 + v314
	v400 = v19 + int32(128)
	if (v398|v400)&int32(3) == int32(0) {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	v828 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v828)
	v831 = int32(-173)
	v833 = l8 - int32(1)
	if base.Ui32(int32(25)) < base.Ui32(v833) {
		v846 = v831
		goto L199
	} else {
		goto L200
	}
L119:
	;
	if v686 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L120:
	;
	v686 = v370 & int32(3)
	v687 = v676
	v689 = v678
	goto L119
L121:
	;
	v658 = v649
	v660 = v651
	goto L175
L122:
	;
	v649 = v398
	v651 = v400
	goto L121
L123:
	;
	if base.Ui32(v370) < base.Ui32(int32(4)) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	if (v398^v400)&int32(3) != 0 {
		goto L141
	} else {
		goto L142
	}
L126:
	;
	v676 = v398
	v678 = v400
	goto L120
L127:
	;
	goto L128
L128:
	;
	v416 = v400 + v370&int32(-4)
	v418 = v19 + int32(132)
	if base.Ui32(v418) < base.Ui32(v416) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v420 = v416
	goto L131
L130:
	;
	v420 = v418
	goto L131
L131:
	;
	v422 = v400 ^ int32(-1)
	v423 = v420 + v422
	if base.Ui32(v423) < base.Ui32(int32(76)) {
		goto L122
	} else {
		goto L132
	}
L132:
	;
	v427 = v19 + int32(132)
	if base.Ui32(v427) < base.Ui32(v416) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v429 = v416
	goto L135
L134:
	;
	v429 = v427
	goto L135
L135:
	;
	v434 = (v429+v422)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v398) < base.Ui32(v400+v434))&base.B2i32(base.Ui32(v400) < base.Ui32(v398+v434)) != 0 {
		goto L122
	} else {
		goto L136
	}
L136:
	;
	v440 = int32(2)
	v443 = int32(base.Ui32(v423)>>(uint(v440)%32)) + int32(1)
	v445 = v443 & int32(2147483644)
	v447 = v445 << (uint(v440) % 32)
	v448 = v400 + v447
	v449 = v398 + v447
	v450 = v398
	v451 = v400
	v456 = v445
	goto L137
L137:
	;
	v459 = int32(0)
	base.Simd_p_fx40(m, v450, v451)
	v466 = int32(16)
	v471 = v456 - int32(4)
	if v471 != 0 {
		v450 = v450 + v466
		v451 = v451 + v466
		v456 = v471
		goto L137
	} else {
		goto L139
	}
L138:
	;
	if v445 == v443 {
		v676 = v449
		v678 = v448
		goto L120
	} else {
		goto L140
	}
L139:
	;
	goto L138
L140:
	;
	v649 = v449
	v651 = v448
	goto L121
L141:
	;
	v686 = v370
	v687 = v398
	v689 = v400
	goto L119
L142:
	;
	goto L143
L143:
	;
	if v398&int32(3) == int32(0) {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if base.Ui32(v542) < base.Ui32(int32(4)) {
		goto L155
	} else {
		goto L156
	}
L145:
	;
	v540 = v398
	v541 = v400
	v542 = v370
	goto L144
L146:
	;
	if v370 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	v484 = v482 ^ v483
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))) = uint8(v484)
	v486 = int32(1)
	v487 = v370 - v486
	v489 = v19 + int32(129)
	v491 = v398 + v486
	if v491&int32(3) == int32(0) {
		v540 = v491
		v541 = v489
		v542 = v487
		goto L144
	} else {
		goto L148
	}
L148:
	;
	if v487 == int32(0) {
		v540 = v491
		v541 = v489
		v542 = v487
		goto L144
	} else {
		goto L149
	}
L149:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 1, 1))))
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 1, 1))))
	v500 = v498 ^ v499
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 1, 1))) = uint8(v500)
	v502 = int32(2)
	v503 = v370 - v502
	v505 = v19 + int32(130)
	v507 = v398 + v502
	if v507&int32(3) == int32(0) {
		v540 = v507
		v541 = v505
		v542 = v503
		goto L144
	} else {
		goto L150
	}
L150:
	;
	if v503 == int32(0) {
		v540 = v507
		v541 = v505
		v542 = v503
		goto L144
	} else {
		goto L151
	}
L151:
	;
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 2, 1))))
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 2, 1))))
	v516 = v514 ^ v515
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 2, 1))) = uint8(v516)
	v518 = int32(3)
	v519 = v370 - v518
	v521 = v19 + int32(131)
	v523 = v398 + v518
	if v523&v518 == int32(0) {
		v540 = v523
		v541 = v521
		v542 = v519
		goto L144
	} else {
		goto L152
	}
L152:
	;
	if v519 == int32(0) {
		v540 = v523
		v541 = v521
		v542 = v519
		goto L144
	} else {
		goto L153
	}
L153:
	;
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 3, 1))))
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 3, 1))))
	v532 = v530 ^ v531
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 3, 1))) = uint8(v532)
	v534 = int32(4)
	v540 = v398 + v534
	v541 = v19 + int32(132)
	v542 = v370 - v534
	goto L144
L154:
	;
	v686 = v542 & int32(3)
	v687 = v636
	v689 = v638
	goto L119
L155:
	;
	v636 = v540
	v638 = v541
	goto L154
L156:
	;
	goto L157
L157:
	;
	v547 = v541 + v542&int32(-4)
	v549 = v541 + int32(4)
	if base.Ui32(v549) < base.Ui32(v547) {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	v618 = v609
	v620 = v611
	goto L172
L159:
	;
	v609 = v540
	v611 = v541
	goto L158
L160:
	;
	v551 = v547
	goto L162
L161:
	;
	v551 = v549
	goto L162
L162:
	;
	v553 = v541 ^ int32(-1)
	v554 = v551 + v553
	if base.Ui32(v554) < base.Ui32(int32(76)) {
		goto L159
	} else {
		goto L163
	}
L163:
	;
	v558 = v541 + int32(4)
	if base.Ui32(v558) < base.Ui32(v547) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v560 = v547
	goto L166
L165:
	;
	v560 = v558
	goto L166
L166:
	;
	v565 = (v560+v553)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v540) < base.Ui32(v541+v565))&base.B2i32(base.Ui32(v541) < base.Ui32(v565+v540)) != 0 {
		goto L159
	} else {
		goto L167
	}
L167:
	;
	v571 = int32(2)
	v574 = int32(base.Ui32(v554)>>(uint(v571)%32)) + int32(1)
	v576 = v574 & int32(2147483644)
	v578 = v576 << (uint(v571) % 32)
	v579 = v541 + v578
	v580 = v578 + v540
	v582 = v576
	v585 = v540
	v587 = v541
	goto L168
L168:
	;
	v590 = int32(0)
	base.Simd_p_fx40(m, v585, v587)
	v597 = int32(16)
	v602 = v582 - int32(4)
	if v602 != 0 {
		v582 = v602
		v585 = v585 + v597
		v587 = v587 + v597
		goto L168
	} else {
		goto L170
	}
L169:
	;
	if v576 == v574 {
		v636 = v580
		v638 = v579
		goto L154
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	v609 = v580
	v611 = v579
	goto L158
L172:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = v624 ^ v625
	v628 = int32(4)
	v629 = v618 + v628
	v631 = v620 + v628
	if base.Ui32(v631) < base.Ui32(v547) {
		v618 = v629
		v620 = v631
		goto L172
	} else {
		goto L174
	}
L173:
	;
	v636 = v629
	v638 = v631
	goto L154
L174:
	;
	goto L173
L175:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4)))
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4))) = v664 ^ v665
	v668 = int32(4)
	v669 = v658 + v668
	v671 = v660 + v668
	if base.Ui32(v671) < base.Ui32(v416) {
		v658 = v669
		v660 = v671
		goto L175
	} else {
		goto L177
	}
L176:
	;
	v676 = v669
	v678 = v671
	goto L120
L177:
	;
	goto L176
L178:
	;
	goto L118
L179:
	;
	if base.Ui32(v686) < base.Ui32(int32(16)) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v743 = v735 & int32(3)
	if v743 != 0 {
		goto L188
	} else {
		goto L189
	}
L181:
	;
	v731 = v687
	v732 = v689
	v735 = v686
	goto L180
L182:
	;
	if base.B2i32(base.Ui32(v689) < base.Ui32(v686+v687))&base.B2i32(base.Ui32(v687) < base.Ui32(v686+v689)) != 0 {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v705 = v686 & int32(-16)
	v711 = v687
	v713 = v689
	v714 = v705
	goto L184
L184:
	;
	v717 = int32(0)
	base.Simd_p_fx40(m, v711, v713)
	v724 = int32(16)
	v729 = v714 - v724
	if v729 != 0 {
		v711 = v711 + v724
		v713 = v713 + v724
		v714 = v729
		goto L184
	} else {
		goto L186
	}
L185:
	;
	if v686 == v705 {
		goto L178
	} else {
		goto L187
	}
L186:
	;
	goto L185
L187:
	;
	v731 = v687 + v705
	v732 = v689 + v705
	v735 = v686 & int32(15)
	goto L180
L188:
	;
	v746 = v731
	v747 = v732
	v749 = v743
	goto L191
L189:
	;
	v765 = v731
	v766 = v732
	v769 = v735
	goto L190
L190:
	;
	if base.Ui32(v735-int32(1)) < base.Ui32(int32(3)) {
		goto L178
	} else {
		goto L194
	}
L191:
	;
	v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))))
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 0, 1))))
	v757 = v755 ^ v756
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 1))) = uint8(v757)
	v759 = int32(1)
	v760 = v746 + v759
	v762 = v747 + v759
	v764 = v749 - v759
	if v764 != 0 {
		v746 = v760
		v747 = v762
		v749 = v764
		goto L191
	} else {
		goto L193
	}
L192:
	;
	v765 = v760
	v766 = v762
	v769 = v735 & int32(-4)
	goto L190
L193:
	;
	goto L192
L194:
	;
	v776 = v765
	v777 = v766
	v780 = v769
	goto L195
L195:
	;
	v785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))))
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 1))))
	v787 = v785 ^ v786
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 1))) = uint8(v787)
	v789 = int32(1)
	v790 = v776 + v789
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 1))))
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777+v789)), 0, 1))))
	v795 = v791 ^ v794
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 1))) = uint8(v795)
	v797 = int32(2)
	v798 = v776 + v797
	v799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 1))))
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777+v797)), 0, 1))))
	v803 = v799 ^ v802
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 1))) = uint8(v803)
	v805 = int32(3)
	v806 = v776 + v805
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 1))))
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777+v805)), 0, 1))))
	v811 = v807 ^ v810
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 1))) = uint8(v811)
	v813 = int32(4)
	v818 = v780 - v813
	if v818 != 0 {
		v776 = v776 + v813
		v777 = v777 + v813
		v780 = v818
		goto L195
	} else {
		goto L197
	}
L196:
	;
	goto L178
L197:
	;
	goto L196
L198:
	;
	if v846 != 0 {
		v1938 = v846
		goto L1
	} else {
		goto L202
	}
L199:
	;
	goto L198
L200:
	;
	if int32(base.Ui32(int32(33554495))>>(uint(v833)%32))&int32(1) == int32(0) {
		v846 = v831
		goto L199
	} else {
		goto L201
	}
L201:
	;
	v844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+int32(15987160))), 0, 1))))
	v845 = F_RsaMGF1(m, v844, v398, v370, v397, v314)
	mBase = m.M
	v846 = v845
	goto L199
L202:
	;
	if (v397|v19)&int32(3) == int32(0) {
		goto L208
	} else {
		goto L209
	}
L203:
	;
	v1276 = base.AtomicFence(m)
	if v19&int32(3) == int32(0) {
		v1325 = v19
		v1326 = v314
		goto L285
	} else {
		goto L286
	}
L204:
	;
	if v1132 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L205:
	;
	v1132 = v314 & int32(3)
	v1133 = v1122
	v1135 = v1124
	goto L204
L206:
	;
	v1104 = v1095
	v1106 = v1097
	goto L260
L207:
	;
	v1095 = v397
	v1097 = v19
	goto L206
L208:
	;
	if base.Ui32(v314) < base.Ui32(int32(4)) {
		goto L211
	} else {
		goto L212
	}
L209:
	;
	goto L210
L210:
	;
	if (v397^v19)&int32(3) != 0 {
		goto L226
	} else {
		goto L227
	}
L211:
	;
	v1122 = v397
	v1124 = v19
	goto L205
L212:
	;
	goto L213
L213:
	;
	v862 = v19 + v314&int32(-4)
	v864 = v19 + int32(4)
	if base.Ui32(v864) < base.Ui32(v862) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v866 = v862
	goto L216
L215:
	;
	v866 = v864
	goto L216
L216:
	;
	v868 = v19 ^ int32(-1)
	v869 = v866 + v868
	if base.Ui32(v869) < base.Ui32(int32(76)) {
		goto L207
	} else {
		goto L217
	}
L217:
	;
	v873 = v19 + int32(4)
	if base.Ui32(v873) < base.Ui32(v862) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v875 = v862
	goto L220
L219:
	;
	v875 = v873
	goto L220
L220:
	;
	v880 = (v875+v868)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v397) < base.Ui32(v19+v880))&base.B2i32(base.Ui32(v19) < base.Ui32(v397+v880)) != 0 {
		goto L207
	} else {
		goto L221
	}
L221:
	;
	v886 = int32(2)
	v889 = int32(base.Ui32(v869)>>(uint(v886)%32)) + int32(1)
	v891 = v889 & int32(2147483644)
	v893 = v891 << (uint(v886) % 32)
	v894 = v19 + v893
	v895 = v397 + v893
	v896 = v397
	v897 = v19
	v902 = v891
	goto L222
L222:
	;
	v905 = int32(0)
	base.Simd_p_fx40(m, v896, v897)
	v912 = int32(16)
	v917 = v902 - int32(4)
	if v917 != 0 {
		v896 = v896 + v912
		v897 = v897 + v912
		v902 = v917
		goto L222
	} else {
		goto L224
	}
L223:
	;
	if v891 == v889 {
		v1122 = v895
		v1124 = v894
		goto L205
	} else {
		goto L225
	}
L224:
	;
	goto L223
L225:
	;
	v1095 = v895
	v1097 = v894
	goto L206
L226:
	;
	v1132 = v314
	v1133 = v397
	v1135 = v19
	goto L204
L227:
	;
	goto L228
L228:
	;
	if v397&int32(3) == int32(0) {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	if base.Ui32(v988) < base.Ui32(int32(4)) {
		goto L240
	} else {
		goto L241
	}
L230:
	;
	v986 = v397
	v987 = v19
	v988 = v314
	goto L229
L231:
	;
	if v314 == int32(0) {
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v928 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v930 = v928 ^ v929
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v930)
	v932 = int32(1)
	v933 = v314 - v932
	v935 = v19 + v932
	v937 = l2 + int32(2)
	if v937&int32(3) == int32(0) {
		v986 = v937
		v987 = v935
		v988 = v933
		goto L229
	} else {
		goto L233
	}
L233:
	;
	if v933 == int32(0) {
		v986 = v937
		v987 = v935
		v988 = v933
		goto L229
	} else {
		goto L234
	}
L234:
	;
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 1, 1))))
	v945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v946 = v944 ^ v945
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 1, 1))) = uint8(v946)
	v948 = int32(2)
	v949 = v314 - v948
	v951 = v19 + v948
	v1952 = int32(3)
	v953 = l2 + v1952
	if v953&v1952 == int32(0) {
		v986 = v953
		v987 = v951
		v988 = v949
		goto L229
	} else {
		goto L235
	}
L235:
	;
	if v949 == int32(0) {
		v986 = v953
		v987 = v951
		v988 = v949
		goto L229
	} else {
		goto L236
	}
L236:
	;
	v960 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 2, 1))))
	v961 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	v962 = v960 ^ v961
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 2, 1))) = uint8(v962)
	v964 = int32(3)
	v965 = v314 - v964
	v967 = v19 + v964
	v969 = l2 + int32(4)
	if v969&v964 == int32(0) {
		v986 = v969
		v987 = v967
		v988 = v965
		goto L229
	} else {
		goto L237
	}
L237:
	;
	if v965 == int32(0) {
		v986 = v969
		v987 = v967
		v988 = v965
		goto L229
	} else {
		goto L238
	}
L238:
	;
	v976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 3, 1))))
	v977 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))))
	v978 = v976 ^ v977
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 3, 1))) = uint8(v978)
	v980 = int32(4)
	v986 = l2 + int32(5)
	v987 = v19 + v980
	v988 = v314 - v980
	goto L229
L239:
	;
	v1132 = v988 & int32(3)
	v1133 = v1082
	v1135 = v1084
	goto L204
L240:
	;
	v1082 = v986
	v1084 = v987
	goto L239
L241:
	;
	goto L242
L242:
	;
	v993 = v987 + v988&int32(-4)
	v995 = v987 + int32(4)
	if base.Ui32(v995) < base.Ui32(v993) {
		goto L245
	} else {
		goto L246
	}
L243:
	;
	v1064 = v1055
	v1066 = v1057
	goto L257
L244:
	;
	v1055 = v986
	v1057 = v987
	goto L243
L245:
	;
	v997 = v993
	goto L247
L246:
	;
	v997 = v995
	goto L247
L247:
	;
	v999 = v987 ^ int32(-1)
	v1000 = v997 + v999
	if base.Ui32(v1000) < base.Ui32(int32(76)) {
		goto L244
	} else {
		goto L248
	}
L248:
	;
	v1004 = v987 + int32(4)
	if base.Ui32(v1004) < base.Ui32(v993) {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1006 = v993
	goto L251
L250:
	;
	v1006 = v1004
	goto L251
L251:
	;
	v1011 = (v1006+v999)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v986) < base.Ui32(v987+v1011))&base.B2i32(base.Ui32(v987) < base.Ui32(v1011+v986)) != 0 {
		goto L244
	} else {
		goto L252
	}
L252:
	;
	v1017 = int32(2)
	v1020 = int32(base.Ui32(v1000)>>(uint(v1017)%32)) + int32(1)
	v1022 = v1020 & int32(2147483644)
	v1024 = v1022 << (uint(v1017) % 32)
	v1025 = v987 + v1024
	v1026 = v1024 + v986
	v1028 = v1022
	v1031 = v986
	v1033 = v987
	goto L253
L253:
	;
	v1036 = int32(0)
	base.Simd_p_fx40(m, v1031, v1033)
	v1043 = int32(16)
	v1048 = v1028 - int32(4)
	if v1048 != 0 {
		v1028 = v1048
		v1031 = v1031 + v1043
		v1033 = v1033 + v1043
		goto L253
	} else {
		goto L255
	}
L254:
	;
	if v1022 == v1020 {
		v1082 = v1026
		v1084 = v1025
		goto L239
	} else {
		goto L256
	}
L255:
	;
	goto L254
L256:
	;
	v1055 = v1026
	v1057 = v1025
	goto L243
L257:
	;
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 4)))
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 4))) = v1070 ^ v1071
	v1074 = int32(4)
	v1075 = v1064 + v1074
	v1077 = v1066 + v1074
	if base.Ui32(v1077) < base.Ui32(v993) {
		v1064 = v1075
		v1066 = v1077
		goto L257
	} else {
		goto L259
	}
L258:
	;
	v1082 = v1075
	v1084 = v1077
	goto L239
L259:
	;
	goto L258
L260:
	;
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 0, 4)))
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 0, 4))) = v1110 ^ v1111
	v1114 = int32(4)
	v1115 = v1104 + v1114
	v1117 = v1106 + v1114
	if base.Ui32(v1117) < base.Ui32(v862) {
		v1104 = v1115
		v1106 = v1117
		goto L260
	} else {
		goto L262
	}
L261:
	;
	v1122 = v1115
	v1124 = v1117
	goto L205
L262:
	;
	goto L261
L263:
	;
	goto L203
L264:
	;
	if base.Ui32(v1132) < base.Ui32(int32(16)) {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	v1189 = v1181 & int32(3)
	if v1189 != 0 {
		goto L273
	} else {
		goto L274
	}
L266:
	;
	v1177 = v1133
	v1178 = v1135
	v1181 = v1132
	goto L265
L267:
	;
	if base.B2i32(base.Ui32(v1135) < base.Ui32(v1132+v1133))&base.B2i32(base.Ui32(v1133) < base.Ui32(v1132+v1135)) != 0 {
		goto L266
	} else {
		goto L268
	}
L268:
	;
	v1151 = v1132 & int32(-16)
	v1157 = v1133
	v1159 = v1135
	v1160 = v1151
	goto L269
L269:
	;
	v1163 = int32(0)
	base.Simd_p_fx40(m, v1157, v1159)
	v1170 = int32(16)
	v1175 = v1160 - v1170
	if v1175 != 0 {
		v1157 = v1157 + v1170
		v1159 = v1159 + v1170
		v1160 = v1175
		goto L269
	} else {
		goto L271
	}
L270:
	;
	if v1132 == v1151 {
		goto L263
	} else {
		goto L272
	}
L271:
	;
	goto L270
L272:
	;
	v1177 = v1133 + v1151
	v1178 = v1135 + v1151
	v1181 = v1132 & int32(15)
	goto L265
L273:
	;
	v1192 = v1177
	v1193 = v1178
	v1195 = v1189
	goto L276
L274:
	;
	v1211 = v1177
	v1212 = v1178
	v1215 = v1181
	goto L275
L275:
	;
	if base.Ui32(v1181-int32(1)) < base.Ui32(int32(3)) {
		goto L263
	} else {
		goto L279
	}
L276:
	;
	v1201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 1))))
	v1202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 0, 1))))
	v1203 = v1201 ^ v1202
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 1))) = uint8(v1203)
	v1205 = int32(1)
	v1206 = v1192 + v1205
	v1208 = v1193 + v1205
	v1210 = v1195 - v1205
	if v1210 != 0 {
		v1192 = v1206
		v1193 = v1208
		v1195 = v1210
		goto L276
	} else {
		goto L278
	}
L277:
	;
	v1211 = v1206
	v1212 = v1208
	v1215 = v1181 & int32(-4)
	goto L275
L278:
	;
	goto L277
L279:
	;
	v1222 = v1211
	v1223 = v1212
	v1226 = v1215
	goto L280
L280:
	;
	v1231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 1))))
	v1232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 0, 1))))
	v1233 = v1231 ^ v1232
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 1))) = uint8(v1233)
	v1235 = int32(1)
	v1236 = v1222 + v1235
	v1237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 1))))
	v1240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+v1235)), 0, 1))))
	v1241 = v1237 ^ v1240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 1))) = uint8(v1241)
	v1243 = int32(2)
	v1244 = v1222 + v1243
	v1245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 0, 1))))
	v1248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+v1243)), 0, 1))))
	v1249 = v1245 ^ v1248
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1244)), 0, 1))) = uint8(v1249)
	v1251 = int32(3)
	v1252 = v1222 + v1251
	v1253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 0, 1))))
	v1256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+v1251)), 0, 1))))
	v1257 = v1253 ^ v1256
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 0, 1))) = uint8(v1257)
	v1259 = int32(4)
	v1264 = v1226 - v1259
	if v1264 != 0 {
		v1222 = v1222 + v1259
		v1223 = v1223 + v1259
		v1226 = v1264
		goto L280
	} else {
		goto L282
	}
L281:
	;
	goto L263
L282:
	;
	goto L281
L283:
	;
	v1938 = int32(0)
	goto L1
L284:
	;
	goto L283
L285:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1326) {
		goto L300
	} else {
		goto L301
	}
L286:
	;
	if v314 == int32(0) {
		goto L284
	} else {
		goto L287
	}
L287:
	;
	v1283 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v1283)
	v1285 = int32(1)
	v1286 = v314 - v1285
	v1288 = v19 + v1285
	if v1288&int32(3) == v1283 {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1325 = v1288
	v1326 = v1286
	goto L285
L289:
	;
	goto L290
L290:
	;
	if v1286 == int32(0) {
		goto L284
	} else {
		goto L291
	}
L291:
	;
	v1295 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))) = uint8(v1295)
	v1297 = int32(2)
	v1298 = v314 - v1297
	v1300 = v19 + v1297
	if v1300&int32(3) == v1295 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1325 = v1300
	v1326 = v1298
	goto L285
L293:
	;
	goto L294
L294:
	;
	if v1298 == int32(0) {
		goto L284
	} else {
		goto L295
	}
L295:
	;
	v1307 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))) = uint8(v1307)
	v1309 = int32(3)
	v1310 = v314 - v1309
	v1312 = v19 + v1309
	if v1312&v1309 == v1307 {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v1325 = v1312
	v1326 = v1310
	goto L285
L297:
	;
	goto L298
L298:
	;
	if v1310 == int32(0) {
		goto L284
	} else {
		goto L299
	}
L299:
	;
	v1319 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3, 1))) = uint8(v1319)
	v1321 = int32(4)
	v1325 = v19 + v1321
	v1326 = v314 - v1321
	goto L285
L300:
	;
	v1332 = v1326 & int32(-4)
	if v1332 != 0 {
		goto L303
	} else {
		goto L304
	}
L301:
	;
	v1338 = v1325
	v1339 = v1326
	goto L302
L302:
	;
	if v1339 == int32(0) {
		goto L306
	} else {
		goto L307
	}
L303:
	;
	base.MemoryFill(m, v1325, int32(0), v1332)
	goto L305
L304:
	;
	goto L305
L305:
	;
	v1338 = v1325 + v1332
	v1339 = v1326 & int32(3)
	goto L302
L306:
	;
	v1347 = base.AtomicFence(m)
	goto L284
L307:
	;
	if v1339 == int32(0) {
		goto L306
	} else {
		goto L308
	}
L308:
	;
	base.MemoryFill(m, v1338, int32(0), v1339)
	goto L306
L309:
	;
	if v1364 < int32(0) {
		v1938 = v1364
		goto L1
	} else {
		goto L313
	}
L310:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v1364 = v1363
	goto L312
L311:
	;
	v1364 = int32(-173)
	goto L312
L312:
	;
	goto L309
L313:
	;
	if l1 != v1364 {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v1938 = int32(-173)
	goto L1
L315:
	;
	goto L316
L316:
	;
	v1372 = (l12 - int32(1)) & int32(7)
	if v1372 == int32(0) {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	v1375 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v1375)
	v1377 = int32(1)
	v1381 = l2 + v1377
	v1382 = l3 - v1377
	goto L319
L318:
	;
	v1381 = l2
	v1382 = l3
	goto L319
L319:
	;
	if l11 == int32(-1) {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	if v1382-l1 < v1396+int32(2) {
		goto L332
	} else {
		goto L333
	}
L321:
	;
	if l12 == int32(1024) {
		goto L324
	} else {
		goto L325
	}
L322:
	;
	goto L323
L323:
	;
	v1392 = int32(-250)
	if l11 < int32(-1) {
		v1938 = v1392
		goto L1
	} else {
		goto L330
	}
L324:
	;
	v1388 = int32(62)
	goto L326
L325:
	;
	v1388 = l1
	goto L326
L326:
	;
	if l1 == int32(64) {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1391 = v1388
	goto L329
L328:
	;
	v1391 = l1
	goto L329
L329:
	;
	v1396 = v1391
	goto L320
L330:
	;
	if l1 < l11 {
		v1938 = v1392
		goto L1
	} else {
		goto L331
	}
L331:
	;
	v1396 = l11
	goto L320
L332:
	;
	v1938 = int32(-250)
	goto L1
L333:
	;
	goto L334
L334:
	;
	v1406 = l1 + v1396 + int32(8)
	if v1406 <= v1382 {
		v1411 = v1381
		v1412 = int32(0)
		goto L335
	} else {
		goto L336
	}
L335:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 0, 8))) = int64(0)
	v1416 = v1411 + int32(8)
	if l1 != 0 {
		goto L339
	} else {
		goto L340
	}
L336:
	;
	v1408 = F_wolfSSL_Malloc(m, v1406)
	mBase = m.M
	v1409 = m.ExcPending
	if v1409 != 0 {
		goto L15
	} else {
		goto L337
	}
L337:
	;
	if v1408 != 0 {
		v1411 = v1408
		v1412 = v1408
		goto L335
	} else {
		goto L338
	}
L338:
	;
	v1938 = int32(-125)
	goto L1
L339:
	;
	base.MemoryCopy(m, v1416, l0, l1)
	goto L341
L340:
	;
	goto L341
L341:
	;
	v1418 = l1 + v1416
	if v1396 != 0 {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	if v1412 == int32(0) {
		v1938 = v1918
		goto L1
	} else {
		goto L440
	}
L343:
	;
	v1421 = F_wc_RNG_GenerateBlock(m, l5, v19+int32(128), v1396)
	mBase = m.M
	v1422 = m.ExcPending
	if v1422 != 0 {
		goto L15
	} else {
		goto L346
	}
L344:
	;
	v1428 = v1418
	goto L345
L345:
	;
	v1431 = v1382 - int32(1)
	v1432 = v1431 - l1
	v1433 = v1381 + v1432
	v1436 = F_wc_Hash_ex(m, l7, v1411, v1428-v1411, v1433, l1, int32(0), int32(-2))
	mBase = m.M
	goto L351
L346:
	;
	if v1421 != 0 {
		v1918 = v1421
		goto L342
	} else {
		goto L347
	}
L347:
	;
	if v1396 != 0 {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	base.MemoryCopy(m, v1418, v19+int32(128), v1396)
	goto L350
L349:
	;
	goto L350
L350:
	;
	v1428 = v1418 + v1396
	goto L345
L351:
	;
	if v1436 != 0 {
		v1918 = v1436
		goto L342
	} else {
		goto L352
	}
L352:
	;
	v1438 = int32(188)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381+v1431)), 0, 1))) = uint8(v1438)
	v1440 = int32(-173)
	v1442 = l8 - int32(1)
	if base.Ui32(int32(25)) < base.Ui32(v1442) {
		v1918 = v1440
		goto L342
	} else {
		goto L353
	}
L353:
	;
	if int32(base.Ui32(int32(33554495))>>(uint(v1442)%32))&int32(1) == int32(0) {
		v1918 = v1440
		goto L342
	} else {
		goto L354
	}
L354:
	;
	v1453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1442+int32(15987160))), 0, 1))))
	v1454 = int32(0)
	v1462 = m.G0
	v1464 = v1462 - int32(1024)
	m.G0 = v1464
	v1466 = F_wc_HashGetDigestSize(m, v1453)
	mBase = m.M
	if v1466 < v1454 {
		v1568 = v1466
		goto L356
	} else {
		goto L357
	}
L355:
	;
	if v1568 != 0 {
		v1918 = v1568
		goto L342
	} else {
		goto L395
	}
L356:
	;
	m.G0 = v1464 + int32(1024)
	goto L355
L357:
	;
	v1469 = int32(68)
	v1473 = l1 + int32(4)
	if base.B2i32(base.Ui32(v1466) < base.Ui32(int32(69)))&base.B2i32(base.Ui32(v1473) <= base.Ui32(v1469)) != 0 {
		v1482 = v1469
		goto L358
	} else {
		goto L359
	}
L358:
	;
	v1483 = l1 + v1464
	if v1466 != 0 {
		goto L364
	} else {
		goto L365
	}
L359:
	;
	if base.Ui32(v1466) < base.Ui32(v1473) {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1478 = v1473
	goto L362
L361:
	;
	v1478 = v1466
	goto L362
L362:
	;
	if base.Ui32(v1478) <= base.Ui32(int32(1024)) {
		v1482 = v1478
		goto L358
	} else {
		goto L363
	}
L363:
	;
	v1568 = int32(-173)
	goto L356
L364:
	;
	v1485 = v1466 - int32(1)
	v1493 = v1454
	v1494 = v1454
	goto L367
L365:
	;
	goto L366
L366:
	;
	if v1432 != 0 {
		goto L383
	} else {
		goto L384
	}
L367:
	;
	if l1 != 0 {
		goto L369
	} else {
		goto L370
	}
L368:
	;
	v1568 = int32(0)
	goto L356
L369:
	;
	base.MemoryCopy(m, v1464, v1433, l1)
	goto L371
L370:
	;
	goto L371
L371:
	;
	v1505 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1483)), 0, 4))) = int32(base.Ui32((v1493^base.I32_rotr(v1493, int32(16)))&int32(-16711936))>>(uint(v1505)%32)) ^ base.I32_rotr(v1493, v1505)
	v1511 = F_wc_Hash(m, v1453, v1464, v1473, v1464, v1482)
	mBase = m.M
	if v1511 != 0 {
		v1568 = v1511
		goto L356
	} else {
		goto L372
	}
L372:
	;
	if base.Ui32(v1494) < base.Ui32(v1432) {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	v1517 = v1432 + (v1494 ^ int32(-1))
	if base.Ui32(v1517) < base.Ui32(v1485) {
		goto L376
	} else {
		goto L377
	}
L374:
	;
	v1526 = v1494
	goto L375
L375:
	;
	if base.Ui32(v1526) < base.Ui32(v1432) {
		v1493 = v1493 + int32(1)
		v1494 = v1526
		goto L367
	} else {
		goto L382
	}
L376:
	;
	v1519 = v1517
	goto L378
L377:
	;
	v1519 = v1485
	goto L378
L378:
	;
	v1521 = v1519 + int32(1)
	if v1521 != 0 {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	base.MemoryCopy(m, v1381+v1494, v1464, v1521)
	goto L381
L380:
	;
	goto L381
L381:
	;
	v1526 = v1521 + v1494
	goto L375
L382:
	;
	goto L368
L383:
	;
	v1536 = v1454
	goto L386
L384:
	;
	goto L385
L385:
	;
	if l1 != 0 {
		goto L392
	} else {
		goto L393
	}
L386:
	;
	if l1 != 0 {
		goto L388
	} else {
		goto L389
	}
L387:
	;
	v1568 = v1556
	goto L356
L388:
	;
	base.MemoryCopy(m, v1464, v1433, l1)
	goto L390
L389:
	;
	goto L390
L390:
	;
	v1548 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1483)), 0, 4))) = int32(base.Ui32((v1536^base.I32_rotr(v1536, int32(16)))&int32(-16711936))>>(uint(v1548)%32)) ^ base.I32_rotr(v1536, v1548)
	v1556 = F_wc_Hash(m, v1453, v1464, v1473, v1464, v1482)
	mBase = m.M
	if v1556 == int32(0) {
		v1536 = v1536 + int32(1)
		goto L386
	} else {
		goto L391
	}
L391:
	;
	goto L387
L392:
	;
	base.MemoryCopy(m, v1464, v1433, l1)
	goto L394
L393:
	;
	goto L394
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1483)), 0, 4))) = int32(0)
	v1562 = F_wc_Hash(m, v1453, v1464, v1473, v1464, v1482)
	mBase = m.M
	v1568 = v1562
	goto L356
L395:
	;
	if v1372 != 0 {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	v1579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 0, 1))))
	v1580 = int32(-1)
	v1584 = v1579 & (v1580<<(uint(v1372)%32) ^ v1580)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 0, 1))) = uint8(v1584)
	goto L398
L397:
	;
	goto L398
L398:
	;
	v1586 = v1433 - v1396
	v1587 = int32(1)
	v1588 = v1586 - v1587
	v1589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 0, 1))))
	v1591 = v1589 ^ v1587
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 0, 1))) = uint8(v1591)
	if v1586&int32(3) != 0 {
		goto L400
	} else {
		goto L401
	}
L399:
	;
	v1743 = int32(0)
	if v1738 == v1743 {
		v1918 = v1743
		goto L342
	} else {
		goto L421
	}
L400:
	;
	v1729 = v1586
	v1730 = v19 + int32(128)
	v1738 = v1396
	goto L399
L401:
	;
	goto L402
L402:
	;
	if base.Ui32(v1396) < base.Ui32(int32(4)) {
		goto L404
	} else {
		goto L405
	}
L403:
	;
	v1729 = v1711
	v1730 = v1712
	v1738 = v1396 & int32(3)
	goto L399
L404:
	;
	v1711 = v1586
	v1712 = v19 + int32(128)
	goto L403
L405:
	;
	goto L406
L406:
	;
	v1602 = v19 + int32(128)
	v1608 = v1396 & int32(-4)
	v1611 = v1608 + v1602
	v1615 = v1602 | int32(4)
	if base.Ui32(v1615) < base.Ui32(v1611) {
		goto L408
	} else {
		goto L409
	}
L407:
	;
	v1686 = v1667
	v1687 = v1668
	goto L418
L408:
	;
	v1617 = v1611
	goto L410
L409:
	;
	v1617 = v1615
	goto L410
L410:
	;
	v1618 = v1602 ^ int32(-1) + v1617
	if base.Ui32(v1618) < base.Ui32(int32(12)) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1667 = v1586
	v1668 = v1602
	goto L407
L412:
	;
	goto L413
L413:
	;
	v1621 = int32(2)
	v1624 = int32(base.Ui32(v1618)>>(uint(v1621)%32)) + int32(1)
	v1626 = v1624 & int32(2147483644)
	v1628 = v1626 << (uint(v1621) % 32)
	v1629 = v1586 + v1628
	v1631 = v19 + int32(128)
	v1632 = v1631 + v1628
	v1636 = v1631
	v1641 = v1626
	v1648 = v1586
	goto L414
L414:
	;
	v1651 = int32(0)
	base.Simd_p_fx40(m, v1648, v1636)
	v1658 = int32(16)
	v1663 = v1641 - int32(4)
	if v1663 != 0 {
		v1636 = v1636 + v1658
		v1641 = v1663
		v1648 = v1648 + v1658
		goto L414
	} else {
		goto L416
	}
L415:
	;
	if v1624 == v1626 {
		v1711 = v1629
		v1712 = v1632
		goto L403
	} else {
		goto L417
	}
L416:
	;
	goto L415
L417:
	;
	v1667 = v1629
	v1668 = v1632
	goto L407
L418:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 0, 4)))
	v1701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686)), 0, 4))) = v1700 ^ v1701
	v1704 = int32(4)
	v1705 = v1686 + v1704
	v1707 = v1687 + v1704
	if base.Ui32(v1707) < base.Ui32(v19+int32(128)+v1608) {
		v1686 = v1705
		v1687 = v1707
		goto L418
	} else {
		goto L420
	}
L419:
	;
	v1711 = v1705
	v1712 = v1707
	goto L403
L420:
	;
	goto L419
L421:
	;
	if base.Ui32(v1738) < base.Ui32(int32(16)) {
		goto L423
	} else {
		goto L424
	}
L422:
	;
	v1808 = v1796 & int32(3)
	if v1808 != 0 {
		goto L430
	} else {
		goto L431
	}
L423:
	;
	v1790 = v1729
	v1795 = v1730
	v1796 = v1738
	goto L422
L424:
	;
	if base.B2i32(base.Ui32(v1730) < base.Ui32(v1729+v1738))&base.B2i32(base.Ui32(v1729) < base.Ui32(v1730+v1738)) != 0 {
		goto L423
	} else {
		goto L425
	}
L425:
	;
	v1756 = v1738 & int32(-16)
	v1761 = v1729
	v1762 = v1730
	v1768 = v1756
	goto L426
L426:
	;
	v1775 = int32(0)
	base.Simd_p_fx40(m, v1761, v1762)
	v1782 = int32(16)
	v1787 = v1768 - v1782
	if v1787 != 0 {
		v1761 = v1761 + v1782
		v1762 = v1762 + v1782
		v1768 = v1787
		goto L426
	} else {
		goto L428
	}
L427:
	;
	if v1756 == v1738 {
		v1918 = v1743
		goto L342
	} else {
		goto L429
	}
L428:
	;
	goto L427
L429:
	;
	v1790 = v1729 + v1756
	v1795 = v1756 + v1730
	v1796 = v1738 & int32(15)
	goto L422
L430:
	;
	v1812 = v1790
	v1813 = v1808
	v1817 = v1795
	goto L433
L431:
	;
	v1838 = v1790
	v1843 = v1795
	v1844 = v1796
	goto L432
L432:
	;
	if base.Ui32(v1796-int32(1)) < base.Ui32(int32(3)) {
		v1918 = v1743
		goto L342
	} else {
		goto L436
	}
L433:
	;
	v1827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1812)), 0, 1))))
	v1828 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1817)), 0, 1))))
	v1829 = v1827 ^ v1828
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1812)), 0, 1))) = uint8(v1829)
	v1831 = int32(1)
	v1832 = v1812 + v1831
	v1834 = v1817 + v1831
	v1836 = v1813 - v1831
	if v1836 != 0 {
		v1812 = v1832
		v1813 = v1836
		v1817 = v1834
		goto L433
	} else {
		goto L435
	}
L434:
	;
	v1838 = v1832
	v1843 = v1834
	v1844 = v1796 & int32(-4)
	goto L432
L435:
	;
	goto L434
L436:
	;
	v1856 = v1838
	v1861 = v1843
	v1862 = v1844
	goto L437
L437:
	;
	v1871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1856)), 0, 1))))
	v1872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 0, 1))))
	v1873 = v1871 ^ v1872
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1856)), 0, 1))) = uint8(v1873)
	v1875 = int32(1)
	v1876 = v1856 + v1875
	v1877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1876)), 0, 1))))
	v1880 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861+v1875)), 0, 1))))
	v1881 = v1877 ^ v1880
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1876)), 0, 1))) = uint8(v1881)
	v1883 = int32(2)
	v1884 = v1856 + v1883
	v1885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884)), 0, 1))))
	v1888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861+v1883)), 0, 1))))
	v1889 = v1885 ^ v1888
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884)), 0, 1))) = uint8(v1889)
	v1891 = int32(3)
	v1892 = v1856 + v1891
	v1893 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1892)), 0, 1))))
	v1896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861+v1891)), 0, 1))))
	v1897 = v1893 ^ v1896
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1892)), 0, 1))) = uint8(v1897)
	v1899 = int32(4)
	v1904 = v1862 - v1899
	if v1904 != 0 {
		v1856 = v1856 + v1899
		v1861 = v1861 + v1899
		v1862 = v1904
		goto L437
	} else {
		goto L439
	}
L438:
	;
	v1918 = v1743
	goto L342
L439:
	;
	goto L438
L440:
	;
	F_wolfSSL_Free(m, v1412)
	mBase = m.M
	v1924 = m.ExcPending
	if v1924 != 0 {
		goto L15
	} else {
		goto L441
	}
L441:
	;
	v1938 = v1918
	goto L1
}
func F_wc_RsaUnPad_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v241 int32
	_ = v241
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v442 int32
	_ = v442
	var v454 int32
	_ = v454
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v488 int32
	_ = v488
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v547 int32
	_ = v547
	var v548, v548__h uint64
	_, _ = v548, v548__h
	var v550, v550__h uint64
	_, _ = v550, v550__h
	var v551, v551__h uint64
	_, _ = v551, v551__h
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v661 int32
	_ = v661
	var v674 int32
	_ = v674
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v699 int32
	_ = v699
	var v700, v700__h uint64
	_, _ = v700, v700__h
	var v702, v702__h uint64
	_, _ = v702, v702__h
	var v703, v703__h uint64
	_, _ = v703, v703__h
	var v706 int32
	_ = v706
	var v711 int32
	_ = v711
	var v716 int32
	_ = v716
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v824 int32
	_ = v824
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v849 int32
	_ = v849
	var v856 int32
	_ = v856
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v934, v934__h uint64
	_, _ = v934, v934__h
	var v936, v936__h uint64
	_, _ = v936, v936__h
	var v937, v937__h uint64
	_, _ = v937, v937__h
	var v940 int32
	_ = v940
	var v945 int32
	_ = v945
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1039 int32
	_ = v1039
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1065, v1065__h uint64
	_, _ = v1065, v1065__h
	var v1067, v1067__h uint64
	_, _ = v1067, v1067__h
	var v1068, v1068__h uint64
	_, _ = v1068, v1068__h
	var v1071 int32
	_ = v1071
	var v1076 int32
	_ = v1076
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1110 int32
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1179 int32
	_ = v1179
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1188 int32
	_ = v1188
	var v1191 int32
	_ = v1191
	var v1192, v1192__h uint64
	_, _ = v1192, v1192__h
	var v1194, v1194__h uint64
	_, _ = v1194, v1194__h
	var v1195, v1195__h uint64
	_, _ = v1195, v1195__h
	var v1198 int32
	_ = v1198
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1292 int32
	_ = v1292
	var v1303 int32
	_ = v1303
	var v1330 int32
	_ = v1330
	var v1336 int32
	_ = v1336
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1357 int32
	_ = v1357
	var v1364 int32
	_ = v1364
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1391 int32
	_ = v1391
	var v1396 int32
	_ = v1396
	var v1404 int32
	_ = v1404
	var v1407 int32
	_ = v1407
	var v1420 int32
	_ = v1420
	var v1428 int32
	_ = v1428
	var v1431 int32
	_ = v1431
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1466 int32
	_ = v1466
	var v1471 int32
	_ = v1471
	var v1494 int32
	_ = v1494
	var v1496 int32
	_ = v1496
	var v1507 int32
	_ = v1507
	var v1509 int32
	_ = v1509
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1537 int32
	_ = v1537
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1564 int32
	_ = v1564
	var v1570 int32
	_ = v1570
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1585 int32
	_ = v1585
	var v1595 int32
	_ = v1595
	var v1607 int32
	_ = v1607
	var v1615 int32
	_ = v1615
	var v1621 int32
	_ = v1621
	var v1627 int32
	_ = v1627
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1648 int32
	_ = v1648
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1681 int32
	_ = v1681
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1686 int32
	_ = v1686
	var v1688 int32
	_ = v1688
	var v1692 int32
	_ = v1692
	var v1695 int32
	_ = v1695
	var v1698 int32
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1709 int32
	_ = v1709
	var v1711 int32
	_ = v1711
	var v1717 int32
	_ = v1717
	var v1727 int32
	_ = v1727
	var v1728, v1728__h uint64
	_, _ = v1728, v1728__h
	var v1730, v1730__h uint64
	_, _ = v1730, v1730__h
	var v1731, v1731__h uint64
	_, _ = v1731, v1731__h
	var v1734 int32
	_ = v1734
	var v1739 int32
	_ = v1739
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1793 int32
	_ = v1793
	var v1804 int32
	_ = v1804
	var v1805 int32
	_ = v1805
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1830 int32
	_ = v1830
	var v1832 int32
	_ = v1832
	var v1833 int32
	_ = v1833
	var v1835 int32
	_ = v1835
	var v1837 int32
	_ = v1837
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1851 int32
	_ = v1851
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1864 int32
	_ = v1864
	var v1865 int32
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1869 int32
	_ = v1869
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1880 int32
	_ = v1880
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1893 int32
	_ = v1893
	var v1895 int32
	_ = v1895
	var v1897 int32
	_ = v1897
	var v1899 int32
	_ = v1899
	var v1900 int32
	_ = v1900
	var v1904 int32
	_ = v1904
	var v1906 int32
	_ = v1906
	var v1911 int32
	_ = v1911
	var v1917 int32
	_ = v1917
	var v1920 int32
	_ = v1920
	var v1922 int32
	_ = v1922
	var v1924 int32
	_ = v1924
	var v1925 int32
	_ = v1925
	var v1926 int32
	_ = v1926
	var v1931 int32
	_ = v1931
	var v1938 int32
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1949 int32
	_ = v1949
	var v1950, v1950__h uint64
	_, _ = v1950, v1950__h
	var v1952, v1952__h uint64
	_, _ = v1952, v1952__h
	var v1953, v1953__h uint64
	_, _ = v1953, v1953__h
	var v1956 int32
	_ = v1956
	var v1961 int32
	_ = v1961
	var v1974 int32
	_ = v1974
	var v1975 int32
	_ = v1975
	var v1996 int32
	_ = v1996
	var v1997 int32
	_ = v1997
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2016 int32
	_ = v2016
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2058 int32
	_ = v2058
	var v2076 int32
	_ = v2076
	var v2088 int32
	_ = v2088
	var v2089 int32
	_ = v2089
	var v2090 int32
	_ = v2090
	var v2101 int32
	_ = v2101
	var v2102, v2102__h uint64
	_, _ = v2102, v2102__h
	var v2104, v2104__h uint64
	_, _ = v2104, v2104__h
	var v2105, v2105__h uint64
	_, _ = v2105, v2105__h
	var v2108 int32
	_ = v2108
	var v2113 int32
	_ = v2113
	var v2119 int32
	_ = v2119
	var v2121 int32
	_ = v2121
	var v2127 int32
	_ = v2127
	var v2140 int32
	_ = v2140
	var v2147 int32
	_ = v2147
	var v2153 int32
	_ = v2153
	var v2155 int32
	_ = v2155
	var v2165 int32
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2169 int32
	_ = v2169
	var v2170 int32
	_ = v2170
	var v2172 int32
	_ = v2172
	var v2174 int32
	_ = v2174
	var v2179 int32
	_ = v2179
	var v2181 int32
	_ = v2181
	var v2187 int32
	_ = v2187
	var v2203 int32
	_ = v2203
	var v2205 int32
	_ = v2205
	var v2211 int32
	_ = v2211
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2225 int32
	_ = v2225
	var v2226 int32
	_ = v2226
	var v2227 int32
	_ = v2227
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2233 int32
	_ = v2233
	var v2234 int32
	_ = v2234
	var v2235 int32
	_ = v2235
	var v2238 int32
	_ = v2238
	var v2239 int32
	_ = v2239
	var v2241 int32
	_ = v2241
	var v2242 int32
	_ = v2242
	var v2243 int32
	_ = v2243
	var v2246 int32
	_ = v2246
	var v2247 int32
	_ = v2247
	var v2249 int32
	_ = v2249
	var v2254 int32
	_ = v2254
	var v2277 int32
	_ = v2277
	var v2283 int32
	_ = v2283
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2301 int32
	_ = v2301
	var v2302 int32
	_ = v2302
	var v2304 int32
	_ = v2304
	var v2313 int32
	_ = v2313
	var v2315 int32
	_ = v2315
	var v2322 int32
	_ = v2322
	var v2324 int32
	_ = v2324
	var v2325 int32
	_ = v2325
	var v2336 int32
	_ = v2336
	var v2342 int32
	_ = v2342
	var v2344 int32
	_ = v2344
	var v2354 int32
	_ = v2354
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2360 int32
	_ = v2360
	var v2361 int32
	_ = v2361
	var v2364 int32
	_ = v2364
	var v2369 int32
	_ = v2369
	var v2371 int32
	_ = v2371
	var v2373 int32
	_ = v2373
	var v2375 int32
	_ = v2375
	var v2380 int32
	_ = v2380
	var v2402 int32
	_ = v2402
	var v2406 int32
	_ = v2406
	var v2413 int32
	_ = v2413
	var v2419 int32
	_ = v2419
	var v2426 int32
	_ = v2426
	var v2429 int32
	_ = v2429
	var v2432, v2432__h uint64
	_, _ = v2432, v2432__h
	var v2436 int32
	_ = v2436
	var v2437 int32
	_ = v2437
	var v2442, v2442__h uint64
	_, _ = v2442, v2442__h
	var v2443 int32
	_ = v2443
	var v2448 int32
	_ = v2448
	var v2451, v2451__h uint64
	_, _ = v2451, v2451__h
	var v2456 int32
	_ = v2456
	var v2465 int32
	_ = v2465
	var v2468 int32
	_ = v2468
	var v2493 int32
	_ = v2493
	var v2495 int32
	_ = v2495
	var v2496 int32
	_ = v2496
	var v2500 int32
	_ = v2500
	var v2510 int32
	_ = v2510
	var v2511 int32
	_ = v2511
	var v2513 int32
	_ = v2513
	var v2514 int32
	_ = v2514
	var v2519 int32
	_ = v2519
	var v2527 int32
	_ = v2527
	var v2543 int32
	_ = v2543
	var v2545 int32
	_ = v2545
	var v2546 int32
	_ = v2546
	var v2550 int32
	_ = v2550
	var v2551 int32
	_ = v2551
	var v2556 int32
	_ = v2556
	var v2557 int32
	_ = v2557
	var v2573 int32
	_ = v2573
	v23 = m.G0
	v25 = v23 - int32(1120)
	m.G0 = v25
	switch l4 {
	case 0:
		goto L7
	case 1:
		goto L6
	case 2:
		goto L5
	default:
		v2573 = int32(-201)
		goto L1
	}
L1:
	;
	m.G0 = v25 + int32(1120)
	return v2573
L2:
	;
	v1494 = int32(-173)
	v1496 = l6 - int32(1)
	if base.Ui32(int32(25)) < base.Ui32(v1496) {
		v1641 = v1494
		goto L269
	} else {
		goto L270
	}
L3:
	;
	v1357 = v1347 & int32(3)
	if v1357 != 0 {
		goto L258
	} else {
		goto L259
	}
L4:
	;
	v1336 = v648
	v1344 = v649
	v1347 = v661
	goto L3
L5:
	;
	v716 = l5 - int32(1)
	if base.Ui32(v716) <= base.Ui32(int32(19)) {
		goto L126
	} else {
		goto L127
	}
L6:
	;
	if l7 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L7:
	;
	v28 = int32(-173)
	if l2 == int32(0) {
		v2573 = v28
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(l1-int32(65536)) < base.Ui32(int32(-65534)) {
		v2573 = v28
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if l3 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v37 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v117 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))) = uint16(v117)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 1))) = uint8(v117)
	if base.Ui32(l1) < base.Ui32(int32(3)) {
		v241 = v117
		goto L31
	} else {
		goto L32
	}
L13:
	;
	v2573 = int32(-201)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v39 != int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v2573 = int32(-201)
	goto L1
L17:
	;
	goto L18
L18:
	;
	v43 = int32(2)
	v49 = (l1+int32(65534))&int32(65535) + v43
	if l1 == v43 {
		v87 = v49
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(v87&int32(65535)) < base.Ui32(int32(11)) {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v64 = v43
	goto L21
L21:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v64)), 0, 1))))
	if v75 == int32(255) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v87 = v64 + int32(1)
	goto L19
L23:
	;
	v79 = v64 + int32(1)
	if v79 != l1 {
		v64 = v79
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	v87 = v49
	goto L19
L27:
	;
	v2573 = int32(-201)
	goto L1
L28:
	;
	goto L29
L29:
	;
	v111 = l0 + v87
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111-int32(1))), 0, 1))))
	if v114 != 0 {
		v2573 = int32(-201)
		goto L1
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v111
	v2573 = l1 - v87
	goto L1
L31:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v241
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 1))))
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))))
	v267 = int32(31)
	v269 = int32(1)
	v270 = int32(base.Ui32(int32(10)-v241)>>(uint(v267)%32)) - v269
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 1))) = uint8(v270)
	v272 = int32(-1)
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 1))))
	v299 = int32(base.Ui32(v259+(l3^v272))>>(uint(v267)%32)) - v269 | (int32(base.Ui32(v259^v272+l3)>>(uint(v267)%32)) - v269 | (int32(base.Ui32(v260-v269)>>(uint(v267)%32)) - v269 | (v292 | (v263 | (v264 ^ v272)))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 1))) = uint8(v299)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = int32(base.Ui32(v299&int32(128))>>(uint(int32(7))%32)) - v269
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	v2573 = v308 & (l1 - v241)
	goto L1
L32:
	;
	if l1 == int32(3) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
	v221 = int32(1)
	v224 = (v220 - v221) >> (uint(int32(31)) % 32)
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))))
	v226 = v224 | v225
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))) = uint16(v226)
	v241 = (v208+v221)&(v224&(v218^int32(-1)))&int32(65535) | v200
	goto L31
L34:
	;
	v200 = v117
	v208 = int32(2)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v136 = v117
	v144 = int32(2)
	goto L37
L37:
	;
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))))
	v155 = l0 + v144
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	v157 = int32(1)
	v159 = int32(31)
	v160 = (v156 - v157) >> (uint(v159) % 32)
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))))
	v162 = v160 | v161
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))) = uint16(v162)
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v157)), 0, 1))))
	v171 = (v167 - v157) >> (uint(v159) % 32)
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))))
	v173 = v171 | v172
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1056, 2))) = uint16(v173)
	v178 = v144 + int32(2)
	v179 = int32(-1)
	v183 = int32(65535)
	v192 = v178&(v171&(v164^v179))&v183 | ((v144+v157)&(v160&(v154^v179))&v183 | v136)
	if l1&int32(65534) != v178 {
		v136 = v192
		v144 = v178
		goto L37
	} else {
		goto L39
	}
L38:
	;
	if l1&int32(1) == int32(0) {
		v241 = v192
		goto L31
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v200 = v192
	v208 = v178
	goto L33
L41:
	;
	if l8 != 0 {
		v2573 = int32(-132)
		goto L1
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v315 = int32(-173)
	v319 = l5 - int32(1)
	if base.Ui32(v319) <= base.Ui32(int32(19)) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L43
L45:
	;
	if v327 < int32(0) {
		v2573 = v315
		goto L1
	} else {
		goto L49
	}
L46:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v327 = v326
	goto L48
L47:
	;
	v327 = v315
	goto L48
L48:
	;
	goto L45
L49:
	;
	v331 = v327 << (uint(int32(1)) % 32)
	if base.Ui32(l1) < base.Ui32(v331+int32(2)) {
		v2573 = v315
		goto L1
	} else {
		goto L50
	}
L50:
	;
	if l1 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	base.MemoryFill(m, v25+int32(16), int32(0), l1)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v340 = l6 - int32(1)
	if base.Ui32(int32(25)) < base.Ui32(v340) {
		v2573 = v315
		goto L1
	} else {
		goto L54
	}
L54:
	;
	if int32(base.Ui32(int32(33554495))>>(uint(v340)%32))&int32(1) == int32(0) {
		v2573 = v315
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(15987160))), 0, 1))))
	v353 = v327 + int32(1)
	v354 = l0 + v353
	v357 = l1 + (v327 ^ int32(-1))
	v360 = int32(0)
	v368 = m.G0
	v370 = v368 - int32(1024)
	m.G0 = v370
	v372 = F_wc_HashGetDigestSize(m, v351)
	mBase = m.M
	if v372 < v360 {
		v474 = v372
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v474 != 0 {
		v2573 = v474
		goto L1
	} else {
		goto L96
	}
L57:
	;
	m.G0 = v370 + int32(1024)
	goto L56
L58:
	;
	v375 = int32(68)
	v379 = v357 + int32(4)
	if base.B2i32(base.Ui32(v372) < base.Ui32(int32(69)))&base.B2i32(base.Ui32(v379) <= base.Ui32(v375)) != 0 {
		v388 = v375
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v389 = v357 + v370
	if v372 != 0 {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	if base.Ui32(v372) < base.Ui32(v379) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v384 = v379
	goto L63
L62:
	;
	v384 = v372
	goto L63
L63:
	;
	if base.Ui32(v384) <= base.Ui32(int32(1024)) {
		v388 = v384
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v474 = int32(-173)
	goto L57
L65:
	;
	v391 = v372 - int32(1)
	v399 = v360
	v400 = v360
	goto L68
L66:
	;
	goto L67
L67:
	;
	if v327 != 0 {
		goto L84
	} else {
		goto L85
	}
L68:
	;
	if v357 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v474 = int32(0)
	goto L57
L70:
	;
	base.MemoryCopy(m, v370, v354, v357)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v411 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(base.Ui32((v399^base.I32_rotr(v399, int32(16)))&int32(-16711936))>>(uint(v411)%32)) ^ base.I32_rotr(v399, v411)
	v417 = F_wc_Hash(m, v351, v370, v379, v370, v388)
	mBase = m.M
	if v417 != 0 {
		v474 = v417
		goto L57
	} else {
		goto L73
	}
L73:
	;
	if base.Ui32(v400) < base.Ui32(v327) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v423 = v327 + (v400 ^ int32(-1))
	if base.Ui32(v423) < base.Ui32(v391) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v432 = v400
	goto L76
L76:
	;
	if base.Ui32(v432) < base.Ui32(v327) {
		v399 = v399 + int32(1)
		v400 = v432
		goto L68
	} else {
		goto L83
	}
L77:
	;
	v425 = v423
	goto L79
L78:
	;
	v425 = v391
	goto L79
L79:
	;
	v427 = v425 + int32(1)
	if v427 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	base.MemoryCopy(m, v25+int32(16)+v400, v370, v427)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v432 = v427 + v400
	goto L76
L83:
	;
	goto L69
L84:
	;
	v442 = v360
	goto L87
L85:
	;
	goto L86
L86:
	;
	if v357 != 0 {
		goto L93
	} else {
		goto L94
	}
L87:
	;
	if v357 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v474 = v462
	goto L57
L89:
	;
	base.MemoryCopy(m, v370, v354, v357)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v454 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(base.Ui32((v442^base.I32_rotr(v442, int32(16)))&int32(-16711936))>>(uint(v454)%32)) ^ base.I32_rotr(v442, v454)
	v462 = F_wc_Hash(m, v351, v370, v379, v370, v388)
	mBase = m.M
	if v462 == int32(0) {
		v442 = v442 + int32(1)
		goto L87
	} else {
		goto L92
	}
L92:
	;
	goto L88
L93:
	;
	base.MemoryCopy(m, v370, v354, v357)
	goto L95
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(0)
	v468 = F_wc_Hash(m, v351, v370, v379, v370, v388)
	mBase = m.M
	v474 = v468
	goto L57
L96:
	;
	v488 = l0 + int32(1)
	if v488&int32(3) != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v661 == int32(0) {
		goto L2
	} else {
		goto L118
	}
L98:
	;
	v648 = v488
	v649 = v25 + int32(16)
	v661 = v327
	goto L97
L99:
	;
	goto L100
L100:
	;
	if base.Ui32(v327) < base.Ui32(int32(4)) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v648 = v624
	v649 = v625
	v661 = v327 & int32(3)
	goto L97
L102:
	;
	v624 = v488
	v625 = v25 + int32(16)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v498 = v327 & int32(2147483644)
	v501 = v498 + l0 + int32(1)
	v503 = l0 + int32(5)
	if base.Ui32(v503) < base.Ui32(v501) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v505 = v501
	goto L107
L106:
	;
	v505 = v503
	goto L107
L107:
	;
	v508 = v505 - l0 - int32(2)
	if base.Ui32(int32(12)) <= base.Ui32(v508) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v511 = int32(2)
	v514 = int32(base.Ui32(v508)>>(uint(v511)%32)) + int32(1)
	v516 = v514 & int32(2147483644)
	v518 = v516 << (uint(v511) % 32)
	v519 = v488 + v518
	v521 = v25 + int32(16)
	v522 = v521 + v518
	v529 = v488
	v537 = v521
	v540 = v516
	goto L111
L109:
	;
	v570 = v488
	v571 = v25 + int32(16)
	goto L110
L110:
	;
	v593 = v570
	v594 = v571
	goto L115
L111:
	;
	v547 = int32(0)
	base.Simd_p_fx40(m, v537, v529)
	v554 = int32(16)
	v559 = v540 - int32(4)
	if v559 != 0 {
		v529 = v529 + v554
		v537 = v537 + v554
		v540 = v559
		goto L111
	} else {
		goto L113
	}
L112:
	;
	if v516 == v514 {
		v624 = v519
		v625 = v522
		goto L101
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	v570 = v519
	v571 = v522
	goto L110
L115:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4))) = v606 ^ v607
	v610 = int32(4)
	v611 = v594 + v610
	v613 = v593 + v610
	if base.Ui32(v613) < base.Ui32(v488+v498) {
		v593 = v613
		v594 = v611
		goto L115
	} else {
		goto L117
	}
L116:
	;
	v624 = v613
	v625 = v611
	goto L101
L117:
	;
	goto L116
L118:
	;
	if base.Ui32(v661) < base.Ui32(int32(16)) {
		goto L4
	} else {
		goto L119
	}
L119:
	;
	if base.B2i32(base.Ui32(v648) < base.Ui32(v649+v661))&base.B2i32(base.Ui32(v649) < base.Ui32(v648+v661)) != 0 {
		goto L4
	} else {
		goto L120
	}
L120:
	;
	v674 = v661 & int32(2147483632)
	v686 = v648
	v687 = v649
	v688 = v674
	goto L121
L121:
	;
	v699 = int32(0)
	base.Simd_p_fx40(m, v687, v686)
	v706 = int32(16)
	v711 = v688 - v706
	if v711 != 0 {
		v686 = v686 + v706
		v687 = v687 + v706
		v688 = v711
		goto L121
	} else {
		goto L123
	}
L122:
	;
	if v661 == v674 {
		goto L2
	} else {
		goto L124
	}
L123:
	;
	goto L122
L124:
	;
	v1336 = v648 + v674
	v1344 = v649 + v674
	v1347 = v661 & int32(15)
	goto L3
L125:
	;
	if v724 < int32(0) {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v724 = v723
	goto L128
L127:
	;
	v724 = int32(-173)
	goto L128
L128:
	;
	goto L125
L129:
	;
	v2573 = v724
	goto L1
L130:
	;
	goto L131
L131:
	;
	v728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v732 = (l10 - int32(1)) & int32(7)
	if int32(base.Ui32(v728)>>(uint(v732)%32)) != 0 {
		v2573 = int32(-193)
		goto L1
	} else {
		goto L132
	}
L132:
	;
	v734 = int32(0)
	v735 = base.B2i32(v732 == v734)
	v738 = v735 ^ int32(-1) + l1
	v739 = v738 - v724
	if v739 < v734 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v2573 = int32(-234)
	goto L1
L134:
	;
	goto L135
L135:
	;
	if l9 == int32(-1) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if base.Ui32(v739) <= base.Ui32(v756) {
		v2573 = int32(-250)
		goto L1
	} else {
		goto L148
	}
L137:
	;
	if v724 == int32(64) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	goto L139
L139:
	;
	v752 = int32(-250)
	if l9 < int32(-1) {
		v2573 = v752
		goto L1
	} else {
		goto L146
	}
L140:
	;
	v748 = int32(62)
	goto L142
L141:
	;
	v748 = v724
	goto L142
L142:
	;
	if l10 == int32(1024) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v751 = v748
	goto L145
L144:
	;
	v751 = v724
	goto L145
L145:
	;
	v756 = v751
	goto L136
L146:
	;
	if v724 < l9 {
		v2573 = v752
		goto L1
	} else {
		goto L147
	}
L147:
	;
	v756 = l9
	goto L136
L148:
	;
	v761 = l0 + v735
	v763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+v738)), 0, 1))))
	if v763 != int32(188) {
		v2573 = int32(-193)
		goto L1
	} else {
		goto L149
	}
L149:
	;
	v766 = F_wolfSSL_Malloc(m, v739)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	return int32(0)
L151:
	;
	if v766 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v2573 = int32(-125)
	goto L1
L153:
	;
	goto L154
L154:
	;
	if v739 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	base.MemoryFill(m, v766, int32(0), v739)
	goto L157
L156:
	;
	goto L157
L157:
	;
	v775 = v761 + v739
	v777 = int32(-173)
	v779 = l6 - int32(1)
	if base.Ui32(int32(25)) < base.Ui32(v779) {
		v792 = v777
		goto L159
	} else {
		goto L160
	}
L158:
	;
	if v792 != 0 {
		goto L162
	} else {
		goto L163
	}
L159:
	;
	goto L158
L160:
	;
	if int32(base.Ui32(int32(33554495))>>(uint(v779)%32))&int32(1) == int32(0) {
		v792 = v777
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+int32(15987160))), 0, 1))))
	v791 = F_RsaMGF1(m, v790, v775, v724, v766, v739)
	mBase = m.M
	v792 = v791
	goto L159
L162:
	;
	F_wolfSSL_Free(m, v766)
	mBase = m.M
	v794 = m.ExcPending
	if v794 != 0 {
		goto L150
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v795 = int32(-1)
	v798 = v795<<(uint(v732)%32) ^ v795
	v799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 1))))
	v800 = v798 & v799
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 1))) = uint8(v800)
	v802 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 1))))
	v803 = v802 & v798
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 1))) = uint8(v803)
	v807 = v739 + (v756 ^ v795)
	if v807 <= int32(0) {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	v2573 = v792
	goto L1
L166:
	;
	F_wolfSSL_Free(m, v766)
	mBase = m.M
	v1330 = m.ExcPending
	if v1330 != 0 {
		goto L150
	} else {
		goto L257
	}
L167:
	;
	v866 = v849 + v766
	v867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 1))))
	if v867^v856&int32(255) != int32(1) {
		goto L166
	} else {
		goto L175
	}
L168:
	;
	v849 = int32(0)
	v856 = v803
	goto L167
L169:
	;
	goto L170
L170:
	;
	v824 = int32(0)
	goto L171
L171:
	;
	v835 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766+v824)), 0, 1))))
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+v824)), 0, 1))))
	if v835 != v837 {
		goto L166
	} else {
		goto L173
	}
L172:
	;
	v843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+v807)), 0, 1))))
	v849 = v807
	v856 = v843
	goto L167
L173:
	;
	v840 = v824 + int32(1)
	if v840 < v807 {
		v824 = v840
		goto L171
	} else {
		goto L174
	}
L174:
	;
	goto L172
L175:
	;
	v873 = v761 + v849
	v874 = v739 - v849
	if (v873|v866)&int32(3) == int32(0) {
		goto L181
	} else {
		goto L182
	}
L176:
	;
	F_wolfSSL_Free(m, v766)
	mBase = m.M
	v1303 = m.ExcPending
	if v1303 != 0 {
		goto L150
	} else {
		goto L256
	}
L177:
	;
	if v1160 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L178:
	;
	v1160 = v874 & int32(3)
	v1161 = v1150
	v1163 = v1152
	goto L177
L179:
	;
	v1132 = v1123
	v1134 = v1125
	goto L233
L180:
	;
	v1123 = v873
	v1125 = v866
	goto L179
L181:
	;
	if base.Ui32(v874) < base.Ui32(int32(4)) {
		goto L184
	} else {
		goto L185
	}
L182:
	;
	goto L183
L183:
	;
	if (v873^v866)&int32(3) != 0 {
		goto L199
	} else {
		goto L200
	}
L184:
	;
	v1150 = v873
	v1152 = v866
	goto L178
L185:
	;
	goto L186
L186:
	;
	v890 = v866 + v874&int32(-4)
	v892 = v866 + int32(4)
	if base.Ui32(v892) < base.Ui32(v890) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v894 = v890
	goto L189
L188:
	;
	v894 = v892
	goto L189
L189:
	;
	v896 = v866 ^ int32(-1)
	v897 = v894 + v896
	if base.Ui32(v897) < base.Ui32(int32(76)) {
		goto L180
	} else {
		goto L190
	}
L190:
	;
	v901 = v866 + int32(4)
	if base.Ui32(v901) < base.Ui32(v890) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v903 = v890
	goto L193
L192:
	;
	v903 = v901
	goto L193
L193:
	;
	v908 = (v903+v896)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v873) < base.Ui32(v866+v908))&base.B2i32(base.Ui32(v866) < base.Ui32(v873+v908)) != 0 {
		goto L180
	} else {
		goto L194
	}
L194:
	;
	v914 = int32(2)
	v917 = int32(base.Ui32(v897)>>(uint(v914)%32)) + int32(1)
	v919 = v917 & int32(2147483644)
	v921 = v919 << (uint(v914) % 32)
	v922 = v866 + v921
	v923 = v873 + v921
	v924 = v873
	v925 = v866
	v930 = v919
	goto L195
L195:
	;
	v933 = int32(0)
	base.Simd_p_fx40(m, v924, v925)
	v940 = int32(16)
	v945 = v930 - int32(4)
	if v945 != 0 {
		v924 = v924 + v940
		v925 = v925 + v940
		v930 = v945
		goto L195
	} else {
		goto L197
	}
L196:
	;
	if v919 == v917 {
		v1150 = v923
		v1152 = v922
		goto L178
	} else {
		goto L198
	}
L197:
	;
	goto L196
L198:
	;
	v1123 = v923
	v1125 = v922
	goto L179
L199:
	;
	v1160 = v874
	v1161 = v873
	v1163 = v866
	goto L177
L200:
	;
	goto L201
L201:
	;
	if v873&int32(3) == int32(0) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	if base.Ui32(v1016) < base.Ui32(int32(4)) {
		goto L213
	} else {
		goto L214
	}
L203:
	;
	v1014 = v873
	v1015 = v866
	v1016 = v874
	goto L202
L204:
	;
	if v874 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v956 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 0, 1))))
	v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 1))))
	v958 = v956 ^ v957
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 0, 1))) = uint8(v958)
	v960 = int32(1)
	v961 = v874 - v960
	v963 = v866 + v960
	v965 = v873 + v960
	if v965&int32(3) == int32(0) {
		v1014 = v965
		v1015 = v963
		v1016 = v961
		goto L202
	} else {
		goto L206
	}
L206:
	;
	if v961 == int32(0) {
		v1014 = v965
		v1015 = v963
		v1016 = v961
		goto L202
	} else {
		goto L207
	}
L207:
	;
	v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 1, 1))))
	v973 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 1, 1))))
	v974 = v972 ^ v973
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 1, 1))) = uint8(v974)
	v976 = int32(2)
	v977 = v874 - v976
	v979 = v866 + v976
	v981 = v873 + v976
	if v981&int32(3) == int32(0) {
		v1014 = v981
		v1015 = v979
		v1016 = v977
		goto L202
	} else {
		goto L208
	}
L208:
	;
	if v977 == int32(0) {
		v1014 = v981
		v1015 = v979
		v1016 = v977
		goto L202
	} else {
		goto L209
	}
L209:
	;
	v988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 2, 1))))
	v989 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 2, 1))))
	v990 = v988 ^ v989
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 2, 1))) = uint8(v990)
	v992 = int32(3)
	v993 = v874 - v992
	v995 = v866 + v992
	v997 = v873 + v992
	if v997&v992 == int32(0) {
		v1014 = v997
		v1015 = v995
		v1016 = v993
		goto L202
	} else {
		goto L210
	}
L210:
	;
	if v993 == int32(0) {
		v1014 = v997
		v1015 = v995
		v1016 = v993
		goto L202
	} else {
		goto L211
	}
L211:
	;
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 3, 1))))
	v1005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 3, 1))))
	v1006 = v1004 ^ v1005
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 3, 1))) = uint8(v1006)
	v1008 = int32(4)
	v1014 = v873 + v1008
	v1015 = v866 + v1008
	v1016 = v874 - v1008
	goto L202
L212:
	;
	v1160 = v1016 & int32(3)
	v1161 = v1110
	v1163 = v1112
	goto L177
L213:
	;
	v1110 = v1014
	v1112 = v1015
	goto L212
L214:
	;
	goto L215
L215:
	;
	v1021 = v1015 + v1016&int32(-4)
	v1023 = v1015 + int32(4)
	if base.Ui32(v1023) < base.Ui32(v1021) {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	v1092 = v1083
	v1094 = v1085
	goto L230
L217:
	;
	v1083 = v1014
	v1085 = v1015
	goto L216
L218:
	;
	v1025 = v1021
	goto L220
L219:
	;
	v1025 = v1023
	goto L220
L220:
	;
	v1027 = v1015 ^ int32(-1)
	v1028 = v1025 + v1027
	if base.Ui32(v1028) < base.Ui32(int32(76)) {
		goto L217
	} else {
		goto L221
	}
L221:
	;
	v1032 = v1015 + int32(4)
	if base.Ui32(v1032) < base.Ui32(v1021) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1034 = v1021
	goto L224
L223:
	;
	v1034 = v1032
	goto L224
L224:
	;
	v1039 = (v1034+v1027)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v1014) < base.Ui32(v1015+v1039))&base.B2i32(base.Ui32(v1015) < base.Ui32(v1039+v1014)) != 0 {
		goto L217
	} else {
		goto L225
	}
L225:
	;
	v1045 = int32(2)
	v1048 = int32(base.Ui32(v1028)>>(uint(v1045)%32)) + int32(1)
	v1050 = v1048 & int32(2147483644)
	v1052 = v1050 << (uint(v1045) % 32)
	v1053 = v1015 + v1052
	v1054 = v1052 + v1014
	v1056 = v1050
	v1059 = v1014
	v1061 = v1015
	goto L226
L226:
	;
	v1064 = int32(0)
	base.Simd_p_fx40(m, v1059, v1061)
	v1071 = int32(16)
	v1076 = v1056 - int32(4)
	if v1076 != 0 {
		v1056 = v1076
		v1059 = v1059 + v1071
		v1061 = v1061 + v1071
		goto L226
	} else {
		goto L228
	}
L227:
	;
	if v1050 == v1048 {
		v1110 = v1054
		v1112 = v1053
		goto L212
	} else {
		goto L229
	}
L228:
	;
	goto L227
L229:
	;
	v1083 = v1054
	v1085 = v1053
	goto L216
L230:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 4))) = v1098 ^ v1099
	v1102 = int32(4)
	v1103 = v1092 + v1102
	v1105 = v1094 + v1102
	if base.Ui32(v1105) < base.Ui32(v1021) {
		v1092 = v1103
		v1094 = v1105
		goto L230
	} else {
		goto L232
	}
L231:
	;
	v1110 = v1103
	v1112 = v1105
	goto L212
L232:
	;
	goto L231
L233:
	;
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 0, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 0, 4))) = v1138 ^ v1139
	v1142 = int32(4)
	v1143 = v1132 + v1142
	v1145 = v1134 + v1142
	if base.Ui32(v1145) < base.Ui32(v890) {
		v1132 = v1143
		v1134 = v1145
		goto L233
	} else {
		goto L235
	}
L234:
	;
	v1150 = v1143
	v1152 = v1145
	goto L178
L235:
	;
	goto L234
L236:
	;
	goto L176
L237:
	;
	if base.Ui32(v1160) < base.Ui32(int32(16)) {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v1217 = v1209 & int32(3)
	if v1217 != 0 {
		goto L246
	} else {
		goto L247
	}
L239:
	;
	v1205 = v1161
	v1206 = v1163
	v1209 = v1160
	goto L238
L240:
	;
	if base.B2i32(base.Ui32(v1163) < base.Ui32(v1160+v1161))&base.B2i32(base.Ui32(v1161) < base.Ui32(v1160+v1163)) != 0 {
		goto L239
	} else {
		goto L241
	}
L241:
	;
	v1179 = v1160 & int32(-16)
	v1185 = v1161
	v1187 = v1163
	v1188 = v1179
	goto L242
L242:
	;
	v1191 = int32(0)
	base.Simd_p_fx40(m, v1185, v1187)
	v1198 = int32(16)
	v1203 = v1188 - v1198
	if v1203 != 0 {
		v1185 = v1185 + v1198
		v1187 = v1187 + v1198
		v1188 = v1203
		goto L242
	} else {
		goto L244
	}
L243:
	;
	if v1160 == v1179 {
		goto L236
	} else {
		goto L245
	}
L244:
	;
	goto L243
L245:
	;
	v1205 = v1161 + v1179
	v1206 = v1163 + v1179
	v1209 = v1160 & int32(15)
	goto L238
L246:
	;
	v1220 = v1205
	v1221 = v1206
	v1223 = v1217
	goto L249
L247:
	;
	v1239 = v1205
	v1240 = v1206
	v1243 = v1209
	goto L248
L248:
	;
	if base.Ui32(v1209-int32(1)) < base.Ui32(int32(3)) {
		goto L236
	} else {
		goto L252
	}
L249:
	;
	v1229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 0, 1))))
	v1230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 1))))
	v1231 = v1229 ^ v1230
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 0, 1))) = uint8(v1231)
	v1233 = int32(1)
	v1234 = v1220 + v1233
	v1236 = v1221 + v1233
	v1238 = v1223 - v1233
	if v1238 != 0 {
		v1220 = v1234
		v1221 = v1236
		v1223 = v1238
		goto L249
	} else {
		goto L251
	}
L250:
	;
	v1239 = v1234
	v1240 = v1236
	v1243 = v1209 & int32(-4)
	goto L248
L251:
	;
	goto L250
L252:
	;
	v1250 = v1239
	v1251 = v1240
	v1254 = v1243
	goto L253
L253:
	;
	v1259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 0, 1))))
	v1260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 1))))
	v1261 = v1259 ^ v1260
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 0, 1))) = uint8(v1261)
	v1263 = int32(1)
	v1264 = v1250 + v1263
	v1265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 0, 1))))
	v1268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v1263)), 0, 1))))
	v1269 = v1265 ^ v1268
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 0, 1))) = uint8(v1269)
	v1271 = int32(2)
	v1272 = v1250 + v1271
	v1273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 0, 1))))
	v1276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v1271)), 0, 1))))
	v1277 = v1273 ^ v1276
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 0, 1))) = uint8(v1277)
	v1279 = int32(3)
	v1280 = v1250 + v1279
	v1281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 0, 1))))
	v1284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251+v1279)), 0, 1))))
	v1285 = v1281 ^ v1284
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 0, 1))) = uint8(v1285)
	v1287 = int32(4)
	v1292 = v1254 - v1287
	if v1292 != 0 {
		v1250 = v1250 + v1287
		v1251 = v1251 + v1287
		v1254 = v1292
		goto L253
	} else {
		goto L255
	}
L254:
	;
	goto L236
L255:
	;
	goto L254
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v775 - v756
	v2573 = v724 + v756
	goto L1
L257:
	;
	v2573 = int32(-250)
	goto L1
L258:
	;
	v1364 = v1336
	v1370 = v1357
	v1372 = v1344
	goto L261
L259:
	;
	v1396 = v1336
	v1404 = v1344
	v1407 = v1347
	goto L260
L260:
	;
	if base.Ui32(v1347-int32(1)) < base.Ui32(int32(3)) {
		goto L2
	} else {
		goto L264
	}
L261:
	;
	v1382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 0, 1))))
	v1383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 1))))
	v1384 = v1382 ^ v1383
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 0, 1))) = uint8(v1384)
	v1386 = int32(1)
	v1387 = v1372 + v1386
	v1389 = v1364 + v1386
	v1391 = v1370 - v1386
	if v1391 != 0 {
		v1364 = v1389
		v1370 = v1391
		v1372 = v1387
		goto L261
	} else {
		goto L263
	}
L262:
	;
	v1396 = v1389
	v1404 = v1387
	v1407 = v1347 & int32(-4)
	goto L260
L263:
	;
	goto L262
L264:
	;
	v1420 = v1396
	v1428 = v1404
	v1431 = v1407
	goto L265
L265:
	;
	v1438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 1))))
	v1439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 0, 1))))
	v1440 = v1438 ^ v1439
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1428)), 0, 1))) = uint8(v1440)
	v1442 = int32(1)
	v1443 = v1428 + v1442
	v1444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 0, 1))))
	v1447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420+v1442)), 0, 1))))
	v1448 = v1444 ^ v1447
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 0, 1))) = uint8(v1448)
	v1450 = int32(2)
	v1451 = v1428 + v1450
	v1452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1451)), 0, 1))))
	v1455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420+v1450)), 0, 1))))
	v1456 = v1452 ^ v1455
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1451)), 0, 1))) = uint8(v1456)
	v1458 = int32(3)
	v1459 = v1428 + v1458
	v1460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459)), 0, 1))))
	v1463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420+v1458)), 0, 1))))
	v1464 = v1460 ^ v1463
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459)), 0, 1))) = uint8(v1464)
	v1466 = int32(4)
	v1471 = v1431 - v1466
	if v1471 != 0 {
		v1420 = v1420 + v1466
		v1428 = v1428 + v1466
		v1431 = v1471
		goto L265
	} else {
		goto L267
	}
L266:
	;
	goto L2
L267:
	;
	goto L266
L268:
	;
	v1667 = l0 + v327
	v1669 = v1667 + int32(1)
	if (v1669|v1512)&int32(3) == int32(0) {
		goto L323
	} else {
		goto L324
	}
L269:
	;
	v1642 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v327) {
		goto L313
	} else {
		goto L314
	}
L270:
	;
	if int32(base.Ui32(int32(33554495))>>(uint(v1496)%32))&int32(1) == int32(0) {
		v1641 = v1494
		goto L269
	} else {
		goto L271
	}
L271:
	;
	v1507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1496+int32(15987160))), 0, 1))))
	v1509 = v25 + int32(16)
	v1512 = v1509 + v327
	v1513 = int32(0)
	v1521 = m.G0
	v1523 = v1521 - int32(1024)
	m.G0 = v1523
	v1525 = F_wc_HashGetDigestSize(m, v1507)
	mBase = m.M
	if v1525 < v1513 {
		v1627 = v1525
		goto L273
	} else {
		goto L274
	}
L272:
	;
	if v1627 == int32(0) {
		goto L268
	} else {
		goto L312
	}
L273:
	;
	m.G0 = v1523 + int32(1024)
	goto L272
L274:
	;
	v1528 = int32(68)
	v1532 = v327 + int32(4)
	if base.B2i32(base.Ui32(v1525) < base.Ui32(int32(69)))&base.B2i32(base.Ui32(v1532) <= base.Ui32(v1528)) != 0 {
		v1541 = v1528
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v1542 = v327 + v1523
	if v1525 != 0 {
		goto L281
	} else {
		goto L282
	}
L276:
	;
	if base.Ui32(v1525) < base.Ui32(v1532) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1537 = v1532
	goto L279
L278:
	;
	v1537 = v1525
	goto L279
L279:
	;
	if base.Ui32(v1537) <= base.Ui32(int32(1024)) {
		v1541 = v1537
		goto L275
	} else {
		goto L280
	}
L280:
	;
	v1627 = int32(-173)
	goto L273
L281:
	;
	v1544 = v1525 - int32(1)
	v1552 = v1513
	v1553 = v1513
	goto L284
L282:
	;
	goto L283
L283:
	;
	if v357 != 0 {
		goto L300
	} else {
		goto L301
	}
L284:
	;
	if v327 != 0 {
		goto L286
	} else {
		goto L287
	}
L285:
	;
	v1627 = int32(0)
	goto L273
L286:
	;
	base.MemoryCopy(m, v1523, v1509, v327)
	goto L288
L287:
	;
	goto L288
L288:
	;
	v1564 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 4))) = int32(base.Ui32((v1552^base.I32_rotr(v1552, int32(16)))&int32(-16711936))>>(uint(v1564)%32)) ^ base.I32_rotr(v1552, v1564)
	v1570 = F_wc_Hash(m, v1507, v1523, v1532, v1523, v1541)
	mBase = m.M
	if v1570 != 0 {
		v1627 = v1570
		goto L273
	} else {
		goto L289
	}
L289:
	;
	if base.Ui32(v1553) < base.Ui32(v357) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1576 = v357 + (v1553 ^ int32(-1))
	if base.Ui32(v1576) < base.Ui32(v1544) {
		goto L293
	} else {
		goto L294
	}
L291:
	;
	v1585 = v1553
	goto L292
L292:
	;
	if base.Ui32(v1585) < base.Ui32(v357) {
		v1552 = v1552 + int32(1)
		v1553 = v1585
		goto L284
	} else {
		goto L299
	}
L293:
	;
	v1578 = v1576
	goto L295
L294:
	;
	v1578 = v1544
	goto L295
L295:
	;
	v1580 = v1578 + int32(1)
	if v1580 != 0 {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	base.MemoryCopy(m, v1512+v1553, v1523, v1580)
	goto L298
L297:
	;
	goto L298
L298:
	;
	v1585 = v1580 + v1553
	goto L292
L299:
	;
	goto L285
L300:
	;
	v1595 = v1513
	goto L303
L301:
	;
	goto L302
L302:
	;
	if v327 != 0 {
		goto L309
	} else {
		goto L310
	}
L303:
	;
	if v327 != 0 {
		goto L305
	} else {
		goto L306
	}
L304:
	;
	v1627 = v1615
	goto L273
L305:
	;
	base.MemoryCopy(m, v1523, v1509, v327)
	goto L307
L306:
	;
	goto L307
L307:
	;
	v1607 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 4))) = int32(base.Ui32((v1595^base.I32_rotr(v1595, int32(16)))&int32(-16711936))>>(uint(v1607)%32)) ^ base.I32_rotr(v1595, v1607)
	v1615 = F_wc_Hash(m, v1507, v1523, v1532, v1523, v1541)
	mBase = m.M
	if v1615 == int32(0) {
		v1595 = v1595 + int32(1)
		goto L303
	} else {
		goto L308
	}
L308:
	;
	goto L304
L309:
	;
	base.MemoryCopy(m, v1523, v1509, v327)
	goto L311
L310:
	;
	goto L311
L311:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 4))) = int32(0)
	v1621 = F_wc_Hash(m, v1507, v1523, v1532, v1523, v1541)
	mBase = m.M
	v1627 = v1621
	goto L273
L312:
	;
	v1641 = v1627
	goto L269
L313:
	;
	v1648 = v327 & int32(2147483644)
	if v1648 != 0 {
		goto L316
	} else {
		goto L317
	}
L314:
	;
	v1658 = v25 + int32(16)
	v1659 = v327
	goto L315
L315:
	;
	if v1659 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L316:
	;
	base.MemoryFill(m, v25+int32(16), int32(0), v1648)
	goto L318
L317:
	;
	goto L318
L318:
	;
	v1658 = v25 + int32(16) + v1648
	v1659 = v327 & int32(3)
	goto L315
L319:
	;
	v1666 = base.AtomicFence(m)
	v2573 = v1641
	goto L1
L320:
	;
	if v1659 == int32(0) {
		goto L319
	} else {
		goto L321
	}
L321:
	;
	base.MemoryFill(m, v1658, int32(0), v1659)
	goto L319
L322:
	;
	if v2058 == int32(0) {
		goto L377
	} else {
		goto L378
	}
L323:
	;
	if base.Ui32(v357) < base.Ui32(int32(4)) {
		goto L327
	} else {
		goto L328
	}
L324:
	;
	goto L325
L325:
	;
	if (v1512^v1669)&int32(3) != 0 {
		goto L343
	} else {
		goto L344
	}
L326:
	;
	v2051 = v1804
	v2052 = v1805
	v2058 = v357 & int32(3)
	goto L322
L327:
	;
	v1804 = v1512
	v1805 = v1669
	goto L326
L328:
	;
	goto L329
L329:
	;
	v1681 = v327 + (v25 + int32(16))
	v1683 = v357 & int32(-4)
	v1684 = v1681 + v1683
	v1686 = v1681 + int32(4)
	if base.Ui32(v1686) < base.Ui32(v1684) {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	v1688 = v1684
	goto L332
L331:
	;
	v1688 = v1686
	goto L332
L332:
	;
	v1692 = v327 ^ int32(-1) + v1688 - (v25 + int32(16))
	if base.Ui32(int32(12)) <= base.Ui32(v1692) {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	v1695 = int32(2)
	v1698 = int32(base.Ui32(v1692)>>(uint(v1695)%32)) + int32(1)
	v1700 = v1698 & int32(2147483644)
	v1702 = v1700 << (uint(v1695) % 32)
	v1703 = v1512 + v1702
	v1704 = v1669 + v1702
	v1709 = v1512
	v1711 = v1700
	v1717 = v1669
	goto L336
L334:
	;
	v1750 = v1512
	v1751 = v1669
	goto L335
L335:
	;
	v1773 = v1750
	v1774 = v1751
	goto L340
L336:
	;
	v1727 = int32(0)
	base.Simd_p_fx40(m, v1717, v1709)
	v1734 = int32(16)
	v1739 = v1711 - int32(4)
	if v1739 != 0 {
		v1709 = v1709 + v1734
		v1711 = v1739
		v1717 = v1717 + v1734
		goto L336
	} else {
		goto L338
	}
L337:
	;
	if v1700 == v1698 {
		v1804 = v1703
		v1805 = v1704
		goto L326
	} else {
		goto L339
	}
L338:
	;
	goto L337
L339:
	;
	v1750 = v1703
	v1751 = v1704
	goto L335
L340:
	;
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 0, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 0, 4))) = v1786 ^ v1787
	v1790 = int32(4)
	v1791 = v1774 + v1790
	v1793 = v1773 + v1790
	if base.Ui32(v1793) < base.Ui32(v1512+v1683) {
		v1773 = v1793
		v1774 = v1791
		goto L340
	} else {
		goto L342
	}
L341:
	;
	v1804 = v1793
	v1805 = v1791
	goto L326
L342:
	;
	goto L341
L343:
	;
	v2051 = v1512
	v2052 = v1669
	v2058 = v357
	goto L322
L344:
	;
	goto L345
L345:
	;
	if v357 == int32(0) {
		goto L347
	} else {
		goto L348
	}
L346:
	;
	if base.Ui32(v1888) < base.Ui32(int32(4)) {
		goto L357
	} else {
		goto L358
	}
L347:
	;
	v1886 = v1512
	v1887 = v1669
	v1888 = v357
	goto L346
L348:
	;
	if v1669&int32(3) == int32(0) {
		goto L347
	} else {
		goto L349
	}
L349:
	;
	v1828 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 1, 1))))
	v1829 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 0, 1))))
	v1830 = v1828 ^ v1829
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 1, 1))) = uint8(v1830)
	v1832 = int32(1)
	v1833 = v357 - v1832
	v1835 = v1512 + v1832
	v1837 = v1667 + int32(2)
	if v1837&int32(3) == int32(0) {
		v1886 = v1835
		v1887 = v1837
		v1888 = v1833
		goto L346
	} else {
		goto L350
	}
L350:
	;
	if v1833 == int32(0) {
		v1886 = v1835
		v1887 = v1837
		v1888 = v1833
		goto L346
	} else {
		goto L351
	}
L351:
	;
	v1844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 2, 1))))
	v1845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 1, 1))))
	v1846 = v1844 ^ v1845
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 2, 1))) = uint8(v1846)
	v1848 = int32(2)
	v1849 = v357 - v1848
	v1851 = v1512 + v1848
	v1852 = int32(3)
	v1853 = v1667 + v1852
	if v1853&v1852 == int32(0) {
		v1886 = v1851
		v1887 = v1853
		v1888 = v1849
		goto L346
	} else {
		goto L352
	}
L352:
	;
	if v1849 == int32(0) {
		v1886 = v1851
		v1887 = v1853
		v1888 = v1849
		goto L346
	} else {
		goto L353
	}
L353:
	;
	v1860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 3, 1))))
	v1861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 2, 1))))
	v1862 = v1860 ^ v1861
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 3, 1))) = uint8(v1862)
	v1864 = int32(3)
	v1865 = v357 - v1864
	v1867 = v1512 + v1864
	v1869 = v1667 + int32(4)
	if v1869&v1864 == int32(0) {
		v1886 = v1867
		v1887 = v1869
		v1888 = v1865
		goto L346
	} else {
		goto L354
	}
L354:
	;
	if v1865 == int32(0) {
		v1886 = v1867
		v1887 = v1869
		v1888 = v1865
		goto L346
	} else {
		goto L355
	}
L355:
	;
	v1876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 4, 1))))
	v1877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 3, 1))))
	v1878 = v1876 ^ v1877
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 4, 1))) = uint8(v1878)
	v1880 = int32(4)
	v1886 = v1512 + v1880
	v1887 = v1667 + int32(5)
	v1888 = v357 - v1880
	goto L346
L356:
	;
	v2051 = v2027
	v2052 = v2028
	v2058 = v1888 & int32(3)
	goto L322
L357:
	;
	v2027 = v1886
	v2028 = v1887
	goto L356
L358:
	;
	goto L359
L359:
	;
	v1893 = v1886 + v1888&int32(-4)
	v1895 = v1886 + int32(4)
	if base.Ui32(v1895) < base.Ui32(v1893) {
		goto L362
	} else {
		goto L363
	}
L360:
	;
	v1996 = v1974
	v1997 = v1975
	goto L374
L361:
	;
	v1974 = v1886
	v1975 = v1887
	goto L360
L362:
	;
	v1897 = v1893
	goto L364
L363:
	;
	v1897 = v1895
	goto L364
L364:
	;
	v1899 = v1886 ^ int32(-1)
	v1900 = v1897 + v1899
	if base.Ui32(v1900) < base.Ui32(int32(76)) {
		goto L361
	} else {
		goto L365
	}
L365:
	;
	v1904 = v1886 + int32(4)
	if base.Ui32(v1904) < base.Ui32(v1893) {
		goto L366
	} else {
		goto L367
	}
L366:
	;
	v1906 = v1893
	goto L368
L367:
	;
	v1906 = v1904
	goto L368
L368:
	;
	v1911 = (v1906+v1899)&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v1887) < base.Ui32(v1886+v1911))&base.B2i32(base.Ui32(v1886) < base.Ui32(v1911+v1887)) != 0 {
		goto L361
	} else {
		goto L369
	}
L369:
	;
	v1917 = int32(2)
	v1920 = int32(base.Ui32(v1900)>>(uint(v1917)%32)) + int32(1)
	v1922 = v1920 & int32(2147483644)
	v1924 = v1922 << (uint(v1917) % 32)
	v1925 = v1886 + v1924
	v1926 = v1924 + v1887
	v1931 = v1886
	v1938 = v1922
	v1939 = v1887
	goto L370
L370:
	;
	v1949 = int32(0)
	base.Simd_p_fx40(m, v1939, v1931)
	v1956 = int32(16)
	v1961 = v1938 - int32(4)
	if v1961 != 0 {
		v1931 = v1931 + v1956
		v1938 = v1961
		v1939 = v1939 + v1956
		goto L370
	} else {
		goto L372
	}
L371:
	;
	if v1922 == v1920 {
		v2027 = v1925
		v2028 = v1926
		goto L356
	} else {
		goto L373
	}
L372:
	;
	goto L371
L373:
	;
	v1974 = v1925
	v1975 = v1926
	goto L360
L374:
	;
	v2009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1997)), 0, 4)))
	v2010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1996)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1997)), 0, 4))) = v2009 ^ v2010
	v2013 = int32(4)
	v2014 = v1997 + v2013
	v2016 = v1996 + v2013
	if base.Ui32(v2016) < base.Ui32(v1893) {
		v1996 = v2016
		v1997 = v2014
		goto L374
	} else {
		goto L376
	}
L375:
	;
	v2027 = v2016
	v2028 = v2014
	goto L356
L376:
	;
	goto L375
L377:
	;
	v2277 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(l1) {
		goto L397
	} else {
		goto L398
	}
L378:
	;
	if base.Ui32(v2058) < base.Ui32(int32(16)) {
		goto L380
	} else {
		goto L381
	}
L379:
	;
	v2140 = v2121 & int32(3)
	if v2140 != 0 {
		goto L387
	} else {
		goto L388
	}
L380:
	;
	v2119 = v2051
	v2121 = v2058
	v2127 = v2052
	goto L379
L381:
	;
	if base.B2i32(base.Ui32(v2051) < base.Ui32(v2052+v2058))&base.B2i32(base.Ui32(v2052) < base.Ui32(v2051+v2058)) != 0 {
		goto L380
	} else {
		goto L382
	}
L382:
	;
	v2076 = v2058 & int32(-16)
	v2088 = v2051
	v2089 = v2052
	v2090 = v2076
	goto L383
L383:
	;
	v2101 = int32(0)
	base.Simd_p_fx40(m, v2089, v2088)
	v2108 = int32(16)
	v2113 = v2090 - v2108
	if v2113 != 0 {
		v2088 = v2088 + v2108
		v2089 = v2089 + v2108
		v2090 = v2113
		goto L383
	} else {
		goto L385
	}
L384:
	;
	if v2076 == v2058 {
		goto L377
	} else {
		goto L386
	}
L385:
	;
	goto L384
L386:
	;
	v2119 = v2051 + v2076
	v2121 = v2058 & int32(15)
	v2127 = v2052 + v2076
	goto L379
L387:
	;
	v2147 = v2119
	v2153 = v2140
	v2155 = v2127
	goto L390
L388:
	;
	v2179 = v2119
	v2181 = v2121
	v2187 = v2127
	goto L389
L389:
	;
	if base.Ui32(v2121-int32(1)) < base.Ui32(int32(3)) {
		goto L377
	} else {
		goto L393
	}
L390:
	;
	v2165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2155)), 0, 1))))
	v2166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2147)), 0, 1))))
	v2167 = v2165 ^ v2166
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2155)), 0, 1))) = uint8(v2167)
	v2169 = int32(1)
	v2170 = v2155 + v2169
	v2172 = v2147 + v2169
	v2174 = v2153 - v2169
	if v2174 != 0 {
		v2147 = v2172
		v2153 = v2174
		v2155 = v2170
		goto L390
	} else {
		goto L392
	}
L391:
	;
	v2179 = v2172
	v2181 = v2121 & int32(-4)
	v2187 = v2170
	goto L389
L392:
	;
	goto L391
L393:
	;
	v2203 = v2179
	v2205 = v2181
	v2211 = v2187
	goto L394
L394:
	;
	v2221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2211)), 0, 1))))
	v2222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2203)), 0, 1))))
	v2223 = v2221 ^ v2222
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2211)), 0, 1))) = uint8(v2223)
	v2225 = int32(1)
	v2226 = v2211 + v2225
	v2227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2226)), 0, 1))))
	v2230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2203+v2225)), 0, 1))))
	v2231 = v2227 ^ v2230
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2226)), 0, 1))) = uint8(v2231)
	v2233 = int32(2)
	v2234 = v2211 + v2233
	v2235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2234)), 0, 1))))
	v2238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2203+v2233)), 0, 1))))
	v2239 = v2235 ^ v2238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2234)), 0, 1))) = uint8(v2239)
	v2241 = int32(3)
	v2242 = v2211 + v2241
	v2243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 0, 1))))
	v2246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2203+v2241)), 0, 1))))
	v2247 = v2243 ^ v2246
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 0, 1))) = uint8(v2247)
	v2249 = int32(4)
	v2254 = v2205 - v2249
	if v2254 != 0 {
		v2203 = v2203 + v2249
		v2205 = v2254
		v2211 = v2211 + v2249
		goto L394
	} else {
		goto L396
	}
L395:
	;
	goto L377
L396:
	;
	goto L395
L397:
	;
	v2283 = l1 & int32(-4)
	if v2283 != 0 {
		goto L400
	} else {
		goto L401
	}
L398:
	;
	v2293 = v25 + int32(16)
	v2294 = l1
	goto L399
L399:
	;
	if v2294 == int32(0) {
		goto L403
	} else {
		goto L404
	}
L400:
	;
	base.MemoryFill(m, v25+int32(16), int32(0), v2283)
	goto L402
L401:
	;
	goto L402
L402:
	;
	v2293 = v25 + int32(16) + v2283
	v2294 = l1 & int32(3)
	goto L399
L403:
	;
	v2301 = base.AtomicFence(m)
	v2302 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4))) = v2302
	v2304 = v327 + v353
	if base.Ui32(l1-v2302) <= base.Ui32(v2304) {
		v2380 = v2304
		goto L406
	} else {
		goto L407
	}
L404:
	;
	if v2294 == int32(0) {
		goto L403
	} else {
		goto L405
	}
L405:
	;
	base.MemoryFill(m, v2293, int32(0), v2294)
	goto L403
L406:
	;
	v2402 = F_wc_Hash_ex(m, l5, l7, l8, v25+int32(1056), v327, int32(0), int32(-2))
	mBase = m.M
	goto L416
L407:
	;
	if l1&int32(1) == int32(0) {
		goto L409
	} else {
		goto L410
	}
L408:
	;
	if l1-v331 == int32(3) {
		v2380 = v2324
		goto L406
	} else {
		goto L412
	}
L409:
	;
	v2324 = v2304
	v2325 = v2304
	goto L408
L410:
	;
	goto L411
L411:
	;
	v2313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4)))
	v2315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2304)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4))) = v2313 & base.B2i32(v2315 == int32(0))
	v2322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4)))
	v2324 = v2322 + v2304
	v2325 = v2304 + int32(1)
	goto L408
L412:
	;
	v2336 = v2324
	v2342 = v2325 ^ int32(-1) + l1
	v2344 = l0 + v2325
	goto L413
L413:
	;
	v2354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4)))
	v2355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2344)), 0, 1))))
	v2356 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4))) = v2354 & base.B2i32(v2355 == v2356)
	v2360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4)))
	v2361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4)))
	v2364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2344+int32(1))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4))) = v2361 & base.B2i32(v2364 == v2356)
	v2369 = int32(2)
	v2371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1052, 4)))
	v2373 = v2371 + (v2336 + v2360)
	v2375 = v2342 - v2369
	if v2375 != 0 {
		v2336 = v2373
		v2342 = v2375
		v2344 = v2344 + v2369
		goto L413
	} else {
		goto L415
	}
L414:
	;
	v2380 = v2373
	goto L406
L415:
	;
	goto L414
L416:
	;
	if v2402 != 0 {
		v2573 = v2402
		goto L1
	} else {
		goto L417
	}
L417:
	;
	if v327 == int32(0) {
		goto L419
	} else {
		goto L420
	}
L418:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v2527
	v2543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v2545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2380)), 0, 1))))
	v2546 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v2543 + (v2545 ^ v2546)
	v2550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v2551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4))) = v2550 + v2551
	v2556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	if v2556 != 0 {
		goto L432
	} else {
		goto L433
	}
L419:
	;
	v2527 = int32(0)
	goto L418
L420:
	;
	goto L421
L421:
	;
	v2406 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v327) {
		goto L422
	} else {
		goto L423
	}
L422:
	;
	v2413 = v327 & int32(2147483644)
	v2419 = v2413
	v2426 = v25 + int32(1056)
	v2429 = v1669
	v2432, v2432__h = 0x0, 0x0
	goto L425
L423:
	;
	v2465 = v2406
	v2468 = v2406
	goto L424
L424:
	;
	v2493 = v25 + int32(1056) + v2468
	v2495 = v2465
	v2496 = v327 - v2468
	v2500 = v327 + v2468 + l0 + int32(1)
	goto L429
L425:
	;
	v2436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2426)), 0, 4)))
	v2437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2429)), 0, 4)))
	v2442, v2442__h = base.Simd_p_fx235(m, v2436^v2437, v2432, v2432__h)
	v2443 = int32(4)
	v2448 = v2419 - v2443
	if v2448 != 0 {
		v2419 = v2448
		v2426 = v2426 + v2443
		v2429 = v2429 + v2443
		v2432, v2432__h = v2442, v2442__h
		goto L425
	} else {
		goto L427
	}
L426:
	;
	v2451, v2451__h = base.Simd_p_fx236(m, v2442, v2442__h)
	__sv1, __sv1__h = base.Simd_p_fx222(m, v2451, v2451__h)
	v2456 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v327 == v2413 {
		v2527 = v2456
		goto L418
	} else {
		goto L428
	}
L427:
	;
	goto L426
L428:
	;
	v2465 = v2456
	v2468 = v2413
	goto L424
L429:
	;
	v2510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2493)), 0, 1))))
	v2511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2500)), 0, 1))))
	v2513 = v2495 | (v2510 ^ v2511)
	v2514 = int32(1)
	v2519 = v2496 - v2514
	if v2519 != 0 {
		v2493 = v2493 + v2514
		v2495 = v2513
		v2496 = v2519
		v2500 = v2500 + v2514
		goto L429
	} else {
		goto L431
	}
L430:
	;
	v2527 = v2513
	goto L418
L431:
	;
	goto L430
L432:
	;
	v2557 = l1
	goto L434
L433:
	;
	v2557 = v2380 + v2546
	goto L434
L434:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v2557
	v2573 = l1 - v2557
	goto L1
}
func F_wc_SetIssuer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	v3 = int32(0)
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(1440)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v3
	v15 = int32(-173)
	if l0 == v3 {
		v185 = v15
		m.G0 = v11 + int32(1440)
		return v185
	} else {
		if l1 == int32(0) {
			v185 = v15
			m.G0 = v11 + int32(1440)
			return v185
		} else {
			v22 = F_wc_PemCertToDer_ex(m, l1, v11+int32(12))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v22 != 0 {
					v185 = v22
					m.G0 = v11 + int32(1440)
					return v185
				} else {
					v26 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2204, 4))) = v26
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
					if v26 <= v29 {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
						v34 = v11 + int32(16)
						v35 = int32(0)
						base.MemoryFill(m, v34, v35, int32(1420))
						v38, v38__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v11, int32(1288), v38, v38__h)
						v41 = int32(12)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1164, 1))) = uint8(v41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1152, 1))) = uint8(v41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1140, 1))) = uint8(v41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1128, 1))) = uint8(v41)
						v49 = int32(19)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1116, 1))) = uint8(v49)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1104, 1))) = uint8(v41)
						v53 = int32(127)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1022, 2))) = uint16(v53)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 868, 4))) = v29
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 860, 4))) = v32
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 1))) = uint8(v41)
						base.Simd_p_v128_store(m, v11, int32(1272), v8, v8__h)
						base.Simd_p_v128_store(m, v11, int32(1304), v8, v8__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1320, 4))) = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1292, 4))) = int32(-2)
						v72 = F_ParseCertRelative(m, v34, int32(6), v35, v35, v11)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							if int32(0) <= v72 {
								F_SetNameFromDcert(m, l0+int32(32), v11+int32(16))
								mBase = m.M
							} else {
							}
							F_FreeDecodedCert(m, v11+int32(16))
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								v89 = v72 & (v72 >> (uint(int32(31)) % 32))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
								v91 = int32(1)
								if base.Ui32(v91) < base.Ui32(v90-v91) {
								} else {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
									if v95 == int32(0) {
									} else {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
										v99 = base.AtomicFence(m)
										if v95&int32(3) == int32(0) {
											v148 = v98
											v149 = v95
											if base.Ui32(int32(4)) <= base.Ui32(v148) {
												v155 = v148 & int32(-4)
												if v155 != 0 {
													base.MemoryFill(m, v149, int32(0), v155)
												} else {
												}
												v161 = v148 & int32(3)
												v162 = v149 + v155
											} else {
												v161 = v148
												v162 = v149
											}
											if v161 == int32(0) {
											} else {
												if v161 == int32(0) {
												} else {
													base.MemoryFill(m, v162, int32(0), v161)
												}
											}
											v170 = base.AtomicFence(m)
										} else {
											if v98 == int32(0) {
											} else {
												v106 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v106)
												v108 = int32(1)
												v109 = v98 - v108
												v111 = v95 + v108
												if v111&int32(3) == v106 {
													v148 = v109
													v149 = v111
													if base.Ui32(int32(4)) <= base.Ui32(v148) {
														v155 = v148 & int32(-4)
														if v155 != 0 {
															base.MemoryFill(m, v149, int32(0), v155)
														} else {
														}
														v161 = v148 & int32(3)
														v162 = v149 + v155
													} else {
														v161 = v148
														v162 = v149
													}
													if v161 == int32(0) {
													} else {
														if v161 == int32(0) {
														} else {
															base.MemoryFill(m, v162, int32(0), v161)
														}
													}
													v170 = base.AtomicFence(m)
												} else {
													if v109 == int32(0) {
													} else {
														v118 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1, 1))) = uint8(v118)
														v120 = int32(2)
														v121 = v98 - v120
														v123 = v95 + v120
														if v123&int32(3) == v118 {
															v148 = v121
															v149 = v123
															if base.Ui32(int32(4)) <= base.Ui32(v148) {
																v155 = v148 & int32(-4)
																if v155 != 0 {
																	base.MemoryFill(m, v149, int32(0), v155)
																} else {
																}
																v161 = v148 & int32(3)
																v162 = v149 + v155
															} else {
																v161 = v148
																v162 = v149
															}
															if v161 == int32(0) {
															} else {
																if v161 == int32(0) {
																} else {
																	base.MemoryFill(m, v162, int32(0), v161)
																}
															}
															v170 = base.AtomicFence(m)
														} else {
															if v121 == int32(0) {
															} else {
																v130 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 2, 1))) = uint8(v130)
																v132 = int32(3)
																v133 = v98 - v132
																v135 = v95 + v132
																if v135&v132 == v130 {
																	v148 = v133
																	v149 = v135
																	if base.Ui32(int32(4)) <= base.Ui32(v148) {
																		v155 = v148 & int32(-4)
																		if v155 != 0 {
																			base.MemoryFill(m, v149, int32(0), v155)
																		} else {
																		}
																		v161 = v148 & int32(3)
																		v162 = v149 + v155
																	} else {
																		v161 = v148
																		v162 = v149
																	}
																	if v161 == int32(0) {
																	} else {
																		if v161 == int32(0) {
																		} else {
																			base.MemoryFill(m, v162, int32(0), v161)
																		}
																	}
																	v170 = base.AtomicFence(m)
																} else {
																	if v133 == int32(0) {
																	} else {
																		v142 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 3, 1))) = uint8(v142)
																		v144 = int32(4)
																		v148 = v98 - v144
																		v149 = v95 + v144
																		if base.Ui32(int32(4)) <= base.Ui32(v148) {
																			v155 = v148 & int32(-4)
																			if v155 != 0 {
																				base.MemoryFill(m, v149, int32(0), v155)
																			} else {
																			}
																			v161 = v148 & int32(3)
																			v162 = v149 + v155
																		} else {
																			v161 = v148
																			v162 = v149
																		}
																		if v161 == int32(0) {
																		} else {
																			if v161 == int32(0) {
																			} else {
																				base.MemoryFill(m, v162, int32(0), v161)
																			}
																		}
																		v170 = base.AtomicFence(m)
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
								v175 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v175
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v175
								F_wolfSSL_Free(m, v28)
								mBase = m.M
								v180 = m.ExcPending
								if v180 != 0 {
									return int32(0)
								} else {
									v185 = v89
									m.G0 = v11 + int32(1440)
									return v185
								}
							}
						}
					} else {
						v89 = v29
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
						v91 = int32(1)
						if base.Ui32(v91) < base.Ui32(v90-v91) {
						} else {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							if v95 == int32(0) {
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
								v99 = base.AtomicFence(m)
								if v95&int32(3) == int32(0) {
									v148 = v98
									v149 = v95
									if base.Ui32(int32(4)) <= base.Ui32(v148) {
										v155 = v148 & int32(-4)
										if v155 != 0 {
											base.MemoryFill(m, v149, int32(0), v155)
										} else {
										}
										v161 = v148 & int32(3)
										v162 = v149 + v155
									} else {
										v161 = v148
										v162 = v149
									}
									if v161 == int32(0) {
									} else {
										if v161 == int32(0) {
										} else {
											base.MemoryFill(m, v162, int32(0), v161)
										}
									}
									v170 = base.AtomicFence(m)
								} else {
									if v98 == int32(0) {
									} else {
										v106 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v106)
										v108 = int32(1)
										v109 = v98 - v108
										v111 = v95 + v108
										if v111&int32(3) == v106 {
											v148 = v109
											v149 = v111
											if base.Ui32(int32(4)) <= base.Ui32(v148) {
												v155 = v148 & int32(-4)
												if v155 != 0 {
													base.MemoryFill(m, v149, int32(0), v155)
												} else {
												}
												v161 = v148 & int32(3)
												v162 = v149 + v155
											} else {
												v161 = v148
												v162 = v149
											}
											if v161 == int32(0) {
											} else {
												if v161 == int32(0) {
												} else {
													base.MemoryFill(m, v162, int32(0), v161)
												}
											}
											v170 = base.AtomicFence(m)
										} else {
											if v109 == int32(0) {
											} else {
												v118 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1, 1))) = uint8(v118)
												v120 = int32(2)
												v121 = v98 - v120
												v123 = v95 + v120
												if v123&int32(3) == v118 {
													v148 = v121
													v149 = v123
													if base.Ui32(int32(4)) <= base.Ui32(v148) {
														v155 = v148 & int32(-4)
														if v155 != 0 {
															base.MemoryFill(m, v149, int32(0), v155)
														} else {
														}
														v161 = v148 & int32(3)
														v162 = v149 + v155
													} else {
														v161 = v148
														v162 = v149
													}
													if v161 == int32(0) {
													} else {
														if v161 == int32(0) {
														} else {
															base.MemoryFill(m, v162, int32(0), v161)
														}
													}
													v170 = base.AtomicFence(m)
												} else {
													if v121 == int32(0) {
													} else {
														v130 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 2, 1))) = uint8(v130)
														v132 = int32(3)
														v133 = v98 - v132
														v135 = v95 + v132
														if v135&v132 == v130 {
															v148 = v133
															v149 = v135
															if base.Ui32(int32(4)) <= base.Ui32(v148) {
																v155 = v148 & int32(-4)
																if v155 != 0 {
																	base.MemoryFill(m, v149, int32(0), v155)
																} else {
																}
																v161 = v148 & int32(3)
																v162 = v149 + v155
															} else {
																v161 = v148
																v162 = v149
															}
															if v161 == int32(0) {
															} else {
																if v161 == int32(0) {
																} else {
																	base.MemoryFill(m, v162, int32(0), v161)
																}
															}
															v170 = base.AtomicFence(m)
														} else {
															if v133 == int32(0) {
															} else {
																v142 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 3, 1))) = uint8(v142)
																v144 = int32(4)
																v148 = v98 - v144
																v149 = v95 + v144
																if base.Ui32(int32(4)) <= base.Ui32(v148) {
																	v155 = v148 & int32(-4)
																	if v155 != 0 {
																		base.MemoryFill(m, v149, int32(0), v155)
																	} else {
																	}
																	v161 = v148 & int32(3)
																	v162 = v149 + v155
																} else {
																	v161 = v148
																	v162 = v149
																}
																if v161 == int32(0) {
																} else {
																	if v161 == int32(0) {
																	} else {
																		base.MemoryFill(m, v162, int32(0), v161)
																	}
																}
																v170 = base.AtomicFence(m)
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
						v175 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v175
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v175
						F_wolfSSL_Free(m, v28)
						mBase = m.M
						v180 = m.ExcPending
						if v180 != 0 {
							return int32(0)
						} else {
							v185 = v89
							m.G0 = v11 + int32(1440)
							return v185
						}
					}
				}
			}
		}
	}
}
func F_wc_SetSubject(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	v3 = int32(0)
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(1440)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v3
	v15 = int32(-173)
	if l0 == v3 {
		v183 = v15
		m.G0 = v11 + int32(1440)
		return v183
	} else {
		if l1 == int32(0) {
			v183 = v15
			m.G0 = v11 + int32(1440)
			return v183
		} else {
			v22 = F_wc_PemCertToDer_ex(m, l1, v11+int32(12))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v22 != 0 {
					v183 = v22
					m.G0 = v11 + int32(1440)
					return v183
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
					if int32(0) <= v27 {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v32 = v11 + int32(16)
						v33 = int32(0)
						base.MemoryFill(m, v32, v33, int32(1420))
						v36, v36__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v11, int32(1288), v36, v36__h)
						v39 = int32(12)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1164, 1))) = uint8(v39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1152, 1))) = uint8(v39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1140, 1))) = uint8(v39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1128, 1))) = uint8(v39)
						v47 = int32(19)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1116, 1))) = uint8(v47)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1104, 1))) = uint8(v39)
						v51 = int32(127)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1022, 2))) = uint16(v51)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 868, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 860, 4))) = v30
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 1))) = uint8(v39)
						base.Simd_p_v128_store(m, v11, int32(1272), v8, v8__h)
						base.Simd_p_v128_store(m, v11, int32(1304), v8, v8__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1320, 4))) = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1292, 4))) = int32(-2)
						v70 = F_ParseCertRelative(m, v32, int32(6), v33, v33, v11)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return int32(0)
						} else {
							if int32(0) <= v70 {
								F_SetNameFromDcert(m, l0+int32(1116), v11+int32(16))
								mBase = m.M
							} else {
							}
							F_FreeDecodedCert(m, v11+int32(16))
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								v87 = v70 & (v70 >> (uint(int32(31)) % 32))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
								v89 = int32(1)
								if base.Ui32(v89) < base.Ui32(v88-v89) {
								} else {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
									if v93 == int32(0) {
									} else {
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
										v97 = base.AtomicFence(m)
										if v93&int32(3) == int32(0) {
											v146 = v96
											v147 = v93
											if base.Ui32(int32(4)) <= base.Ui32(v146) {
												v153 = v146 & int32(-4)
												if v153 != 0 {
													base.MemoryFill(m, v147, int32(0), v153)
												} else {
												}
												v159 = v146 & int32(3)
												v160 = v147 + v153
											} else {
												v159 = v146
												v160 = v147
											}
											if v159 == int32(0) {
											} else {
												if v159 == int32(0) {
												} else {
													base.MemoryFill(m, v160, int32(0), v159)
												}
											}
											v168 = base.AtomicFence(m)
										} else {
											if v96 == int32(0) {
											} else {
												v104 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v104)
												v106 = int32(1)
												v107 = v96 - v106
												v109 = v93 + v106
												if v109&int32(3) == v104 {
													v146 = v107
													v147 = v109
													if base.Ui32(int32(4)) <= base.Ui32(v146) {
														v153 = v146 & int32(-4)
														if v153 != 0 {
															base.MemoryFill(m, v147, int32(0), v153)
														} else {
														}
														v159 = v146 & int32(3)
														v160 = v147 + v153
													} else {
														v159 = v146
														v160 = v147
													}
													if v159 == int32(0) {
													} else {
														if v159 == int32(0) {
														} else {
															base.MemoryFill(m, v160, int32(0), v159)
														}
													}
													v168 = base.AtomicFence(m)
												} else {
													if v107 == int32(0) {
													} else {
														v116 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1, 1))) = uint8(v116)
														v118 = int32(2)
														v119 = v96 - v118
														v121 = v93 + v118
														if v121&int32(3) == v116 {
															v146 = v119
															v147 = v121
															if base.Ui32(int32(4)) <= base.Ui32(v146) {
																v153 = v146 & int32(-4)
																if v153 != 0 {
																	base.MemoryFill(m, v147, int32(0), v153)
																} else {
																}
																v159 = v146 & int32(3)
																v160 = v147 + v153
															} else {
																v159 = v146
																v160 = v147
															}
															if v159 == int32(0) {
															} else {
																if v159 == int32(0) {
																} else {
																	base.MemoryFill(m, v160, int32(0), v159)
																}
															}
															v168 = base.AtomicFence(m)
														} else {
															if v119 == int32(0) {
															} else {
																v128 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2, 1))) = uint8(v128)
																v130 = int32(3)
																v131 = v96 - v130
																v133 = v93 + v130
																if v133&v130 == v128 {
																	v146 = v131
																	v147 = v133
																	if base.Ui32(int32(4)) <= base.Ui32(v146) {
																		v153 = v146 & int32(-4)
																		if v153 != 0 {
																			base.MemoryFill(m, v147, int32(0), v153)
																		} else {
																		}
																		v159 = v146 & int32(3)
																		v160 = v147 + v153
																	} else {
																		v159 = v146
																		v160 = v147
																	}
																	if v159 == int32(0) {
																	} else {
																		if v159 == int32(0) {
																		} else {
																			base.MemoryFill(m, v160, int32(0), v159)
																		}
																	}
																	v168 = base.AtomicFence(m)
																} else {
																	if v131 == int32(0) {
																	} else {
																		v140 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 3, 1))) = uint8(v140)
																		v142 = int32(4)
																		v146 = v96 - v142
																		v147 = v93 + v142
																		if base.Ui32(int32(4)) <= base.Ui32(v146) {
																			v153 = v146 & int32(-4)
																			if v153 != 0 {
																				base.MemoryFill(m, v147, int32(0), v153)
																			} else {
																			}
																			v159 = v146 & int32(3)
																			v160 = v147 + v153
																		} else {
																			v159 = v146
																			v160 = v147
																		}
																		if v159 == int32(0) {
																		} else {
																			if v159 == int32(0) {
																			} else {
																				base.MemoryFill(m, v160, int32(0), v159)
																			}
																		}
																		v168 = base.AtomicFence(m)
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
								v173 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v173
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v173
								F_wolfSSL_Free(m, v26)
								mBase = m.M
								v178 = m.ExcPending
								if v178 != 0 {
									return int32(0)
								} else {
									v183 = v87
									m.G0 = v11 + int32(1440)
									return v183
								}
							}
						}
					} else {
						v87 = v27
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
						v89 = int32(1)
						if base.Ui32(v89) < base.Ui32(v88-v89) {
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
							if v93 == int32(0) {
							} else {
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
								v97 = base.AtomicFence(m)
								if v93&int32(3) == int32(0) {
									v146 = v96
									v147 = v93
									if base.Ui32(int32(4)) <= base.Ui32(v146) {
										v153 = v146 & int32(-4)
										if v153 != 0 {
											base.MemoryFill(m, v147, int32(0), v153)
										} else {
										}
										v159 = v146 & int32(3)
										v160 = v147 + v153
									} else {
										v159 = v146
										v160 = v147
									}
									if v159 == int32(0) {
									} else {
										if v159 == int32(0) {
										} else {
											base.MemoryFill(m, v160, int32(0), v159)
										}
									}
									v168 = base.AtomicFence(m)
								} else {
									if v96 == int32(0) {
									} else {
										v104 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v104)
										v106 = int32(1)
										v107 = v96 - v106
										v109 = v93 + v106
										if v109&int32(3) == v104 {
											v146 = v107
											v147 = v109
											if base.Ui32(int32(4)) <= base.Ui32(v146) {
												v153 = v146 & int32(-4)
												if v153 != 0 {
													base.MemoryFill(m, v147, int32(0), v153)
												} else {
												}
												v159 = v146 & int32(3)
												v160 = v147 + v153
											} else {
												v159 = v146
												v160 = v147
											}
											if v159 == int32(0) {
											} else {
												if v159 == int32(0) {
												} else {
													base.MemoryFill(m, v160, int32(0), v159)
												}
											}
											v168 = base.AtomicFence(m)
										} else {
											if v107 == int32(0) {
											} else {
												v116 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1, 1))) = uint8(v116)
												v118 = int32(2)
												v119 = v96 - v118
												v121 = v93 + v118
												if v121&int32(3) == v116 {
													v146 = v119
													v147 = v121
													if base.Ui32(int32(4)) <= base.Ui32(v146) {
														v153 = v146 & int32(-4)
														if v153 != 0 {
															base.MemoryFill(m, v147, int32(0), v153)
														} else {
														}
														v159 = v146 & int32(3)
														v160 = v147 + v153
													} else {
														v159 = v146
														v160 = v147
													}
													if v159 == int32(0) {
													} else {
														if v159 == int32(0) {
														} else {
															base.MemoryFill(m, v160, int32(0), v159)
														}
													}
													v168 = base.AtomicFence(m)
												} else {
													if v119 == int32(0) {
													} else {
														v128 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2, 1))) = uint8(v128)
														v130 = int32(3)
														v131 = v96 - v130
														v133 = v93 + v130
														if v133&v130 == v128 {
															v146 = v131
															v147 = v133
															if base.Ui32(int32(4)) <= base.Ui32(v146) {
																v153 = v146 & int32(-4)
																if v153 != 0 {
																	base.MemoryFill(m, v147, int32(0), v153)
																} else {
																}
																v159 = v146 & int32(3)
																v160 = v147 + v153
															} else {
																v159 = v146
																v160 = v147
															}
															if v159 == int32(0) {
															} else {
																if v159 == int32(0) {
																} else {
																	base.MemoryFill(m, v160, int32(0), v159)
																}
															}
															v168 = base.AtomicFence(m)
														} else {
															if v131 == int32(0) {
															} else {
																v140 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 3, 1))) = uint8(v140)
																v142 = int32(4)
																v146 = v96 - v142
																v147 = v93 + v142
																if base.Ui32(int32(4)) <= base.Ui32(v146) {
																	v153 = v146 & int32(-4)
																	if v153 != 0 {
																		base.MemoryFill(m, v147, int32(0), v153)
																	} else {
																	}
																	v159 = v146 & int32(3)
																	v160 = v147 + v153
																} else {
																	v159 = v146
																	v160 = v147
																}
																if v159 == int32(0) {
																} else {
																	if v159 == int32(0) {
																	} else {
																		base.MemoryFill(m, v160, int32(0), v159)
																	}
																}
																v168 = base.AtomicFence(m)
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
						v173 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v173
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v173
						F_wolfSSL_Free(m, v26)
						mBase = m.M
						v178 = m.ExcPending
						if v178 != 0 {
							return int32(0)
						} else {
							v183 = v87
							m.G0 = v11 + int32(1440)
							return v183
						}
					}
				}
			}
		}
	}
}
func F_wc_Sha224Free(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	if l0 != 0 {
		v4 = base.AtomicFence(m)
		v6 = l0 & int32(3)
		if v6 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(112))
		} else {
			v13 = int32(4) - v6
			if v13 != 0 {
				base.MemoryFill(m, l0, int32(0), v13)
			} else {
			}
			v16 = l0 + v13
			v17 = int32(0)
			base.MemoryFill(m, v16, v17, int32(108))
			if v6 == v17 {
			} else {
				if v6 == int32(0) {
				} else {
					base.MemoryFill(m, v16+int32(108), int32(0), v6)
				}
			}
		}
		v30 = base.AtomicFence(m)
	} else {
	}
	return
}
func F_wc_ShaCopy(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	v4 = int32(-173)
	if l0 == int32(0) {
		v12 = v4
	} else {
		if l1 == int32(0) {
			v12 = v4
		} else {
			base.MemoryCopy(m, l1, l0, int32(100))
			v12 = int32(0)
		}
	}
	return v12
}
func F_wc_ShaHash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	if v9 == int32(0) {
		v24 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(-1009589776)
		v16, v16__h = 0xefcdab8967452301, 0x1032547698badcfe
		v17 = int32(76)
		base.Simd_p_v128_store(m, v9, v17, v16, v16__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = l3
		v20 = int32(0)
		base.MemoryFill(m, v9, v20, v17)
		v24 = v20
	}
	if v24 == int32(0) {
		v27 = F_wc_ShaUpdate(m, v9, l0, l1)
		mBase = m.M
		if v27 == int32(0) {
			v30 = F_wc_ShaFinal(m, v9, l2)
			mBase = m.M
			v31 = v30
		} else {
			v31 = v27
		}
		v32 = v31
	} else {
		v32 = v24
	}
	m.G0 = v9 + int32(112)
	return v32
}
func F_wc_Tls13_HKDF_Expand_Label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	v2 = l1
	v10 = l9
	v15 = m.G0
	v17 = v15 - int32(112)
	m.G0 = v17
	v20 = l5 + l7
	if base.Ui32(v20+v10+int32(4)) <= base.Ui32(int32(111)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))) = uint8(v20)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))) = uint8(v2)
	v29 = int32(base.Ui32(v2) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v29)
	if l5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v232 = int32(-132)
	goto L3
L3:
	;
	m.G0 = v17 + int32(112)
	return v232
L4:
	;
	if l5 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v37 = int32(3)
	goto L6
L6:
	;
	if l7 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	base.MemoryCopy(m, v17|int32(3), l4, l5)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v37 = l5 + int32(3)
	goto L6
L10:
	;
	if l7 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v41 = v37
	goto L12
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v17)), 0, 1))) = uint8(v10)
	v45 = v41 + int32(1)
	if v10 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	base.MemoryCopy(m, v37+v17, l6, l7)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v41 = v37 + l7
	goto L12
L16:
	;
	if v10 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v49 = v45
	goto L18
L18:
	;
	v54, v54__h = 0x0, 0x0
	v57 = m.G0
	v59 = v57 - int32(656)
	m.G0 = v59
	v61 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 15, 1))) = uint8(v61)
	v63 = int32(-173)
	v65 = l10 - int32(3)
	if base.Ui32(int32(5)) < base.Ui32(v65) {
		v203 = v63
		goto L23
	} else {
		goto L24
	}
L19:
	;
	base.MemoryCopy(m, v45+v17, l8, v10)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v49 = v45 + v10
	goto L18
L22:
	;
	v211 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v49) {
		goto L46
	} else {
		goto L47
	}
L23:
	;
	m.G0 = v59 + int32(656)
	goto L22
L24:
	;
	if l0 == int32(0) {
		v203 = v63
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15986344)+v65)), 0, 1))))
	v74 = base.I32_div_u_s(v2, v73)
	if base.Ui32(int32(255)) < base.Ui32(v74+base.B2i32(v2 != v74*v73)) {
		v203 = v63
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v82 = int32(0)
	base.MemoryFill(m, v59+int32(16), v82, int32(552))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 560, 4))) = int32(0)
	v86, v86__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v59, int32(576), v86, v86__h)
	base.Simd_p_v128_store(m, v59, int32(592), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(608), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(624), v54, v54__h)
	if v2 == v82 {
		v176 = v82
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v181 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v59, int32(624), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(608), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(592), v54, v54__h)
	base.Simd_p_v128_store(m, v59, int32(576), v54, v54__h)
	v190 = base.AtomicFence(m)
	F_wc_HmacFree(m, v59+int32(16))
	mBase = m.M
	v203 = v176
	goto L23
L28:
	;
	v107 = int32(0)
	v113 = int32(1)
	goto L29
L29:
	;
	v117 = F_wc_HmacSetKey_ex(m, v59+int32(16), l10, l2, l3, int32(1))
	mBase = m.M
	if v117 != 0 {
		v176 = v117
		goto L27
	} else {
		goto L31
	}
L30:
	;
	v176 = v143
	goto L27
L31:
	;
	if v113&int32(255) != int32(1) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v127 = v73
	goto L34
L33:
	;
	v127 = int32(0)
	goto L34
L34:
	;
	v128 = F_wc_HmacUpdate(m, v59+int32(16), v59+int32(576), v127)
	mBase = m.M
	if v128 != 0 {
		v176 = v128
		goto L27
	} else {
		goto L35
	}
L35:
	;
	v131 = F_wc_HmacUpdate(m, v59+int32(16), v17, v49)
	mBase = m.M
	if v131 != 0 {
		v176 = v131
		goto L27
	} else {
		goto L36
	}
L36:
	;
	v137 = F_wc_HmacUpdate(m, v59+int32(16), v59+int32(15), int32(1))
	mBase = m.M
	if v137 != 0 {
		v176 = v137
		goto L27
	} else {
		goto L37
	}
L37:
	;
	v142 = F_wc_HmacFinal(m, v59+int32(16), v59+int32(576))
	mBase = m.M
	if v142 != 0 {
		v176 = v142
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v143 = int32(0)
	v146 = v2 - v107
	if base.Ui32(v73) <= base.Ui32(v146) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v148 = int32(-1)
	goto L41
L40:
	;
	v148 = v143
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 652, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 652, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 652, 4)))
	v156 = v150&v73 | v146&(v152^int32(-1))
	if v156 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	base.MemoryCopy(m, l0+v107, v59+int32(576), v156)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 15, 1))))
	v163 = v161 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 15, 1))) = uint8(v163)
	v165 = v107 + v156
	if base.Ui32(v165) < base.Ui32(v2) {
		v107 = v165
		v113 = v163
		goto L29
	} else {
		goto L45
	}
L45:
	;
	goto L30
L46:
	;
	v215 = v49 & int32(-4)
	if v215 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v221 = v49
	v222 = v17
	goto L48
L48:
	;
	if v221 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	base.MemoryFill(m, v17, int32(0), v215)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v221 = v49 & int32(3)
	v222 = v215 + v17
	goto L48
L52:
	;
	v229 = base.AtomicFence(m)
	v232 = v203
	goto L3
L53:
	;
	if v221 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	base.MemoryFill(m, v222, int32(0), v221)
	goto L52
}
func F_wc_oid_sum(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	v3 = int32(0)
	if l0 == v3 {
		v77 = v3
	} else {
		v11 = l1 - int32(1)
		if base.Ui32(int32(31)) < base.Ui32(v11) {
			v77 = v3
		} else {
			if v11 == int32(0) {
				v16 = int32(0)
				v54 = v16
				v55 = v3
				v56 = v16
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v54)), 0, 1))))
				v69 = (v61^int32(-1))<<(uint(v55)%32) ^ v56
			} else {
				v22 = int32(0)
				v25 = v22
				v26 = v3
				v27 = v22
				for {
					v31 = l0 + v25
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(1))), 0, 1))))
					v35 = int32(-1)
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
					v45 = (v34^v35)<<(uint(v26+int32(8))%32) ^ ((v40^v35)<<(uint(v26)%32) ^ v27)
					v47 = v26 ^ int32(16)
					v49 = v25 + int32(2)
					if l1&int32(62) != v49 {
						v25 = v49
						v26 = v47
						v27 = v45
						continue
					} else {
						break
					}
					break
				}
				if l1&int32(1) == int32(0) {
					v69 = v45
				} else {
					v54 = v49
					v55 = v47
					v56 = v45
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v54)), 0, 1))))
					v69 = (v61^int32(-1))<<(uint(v55)%32) ^ v56
				}
			}
			v77 = v69 & int32(2147483647)
		}
	}
	return v77
}
func F_wc_strdup_ex(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	v3 = int32(0)
	if l0 == v3 {
		v18 = v3
		return v18
	} else {
		v8 = F_strlen(m, l0)
		v10 = v8 + int32(1)
		v11 = F_wolfSSL_Malloc(m, v10)
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v11 == int32(0) {
				v18 = v3
			} else {
				if v10 != 0 {
					base.MemoryCopy(m, v11, l0, v10)
				} else {
				}
				v18 = v11
			}
			return v18
		}
	}
}
