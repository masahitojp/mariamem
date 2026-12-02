package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Gis_line_string8is_validEPi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 float64
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 float64
	_ = v49
	var v50 float64
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v142 float64
	_ = v142
	var v143 float64
	_ = v143
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 float64
	_ = v169
	var v170 float64
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v214 int32
	_ = v214
	v11 = float64(0)
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v22 = int32(1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v23) < base.Ui32(v24+int32(4)) {
		v214 = v22
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(48)
	return v214
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v23-v24)>>(uint(int32(4))%32))) < base.Ui32(v28) {
		v214 = v22
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = v18 + int32(16)
	v41 = int32(1)
	v44 = v22
	v49 = v11
	v50 = v11
	goto L7
L5:
	;
	goto L6
L6:
	;
	v214 = int32(0)
	goto L1
L7:
	;
	v51, v51__h = 0x0, 0x0
	v52 = int32(0)
	base.Simd_p_v128_store(m, v34, v52, v51, v51__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 2))) = uint16(v52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519724)
	v59 = F__ZN13Binary_string10real_allocEm(m, v34, v52)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	goto L14
L11:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))))
	if v171 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L12:
	;
	v167 = v163
	v168 = v160
	v169 = v50
	v170 = v49
	goto L11
L13:
	;
	v160 = int32(0)
	v163 = int32(1)
	goto L12
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v66 = F__ZN13Binary_string11realloc_rawEm(m, v34, v63+int32(11))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v107 == int32(0) {
		goto L13
	} else {
		goto L32
	}
L16:
	;
	v113 = int32(m.ExcTag)
	v114 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))))
	if v117 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	if v66 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v63+int32(10))), 0, 1))) = uint8(v73)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v76)), 0, 4))) = v73
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v80 + int32(4)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int32, int32) int32)(m, l0, v41, v18+int32(12))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if base.Ui32(v90) < base.Ui32(int32(9)) {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 5, 4)))
	if base.Ui32(v94-int32(8)) < base.Ui32(int32(-7)) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(int32(2))%32))), 18559024, 4)))
	if v101 == int32(0) {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v18+int32(36))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L16
	} else {
		goto L23
	}
L23:
	;
	goto L15
L24:
	;
	v120 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))) = uint8(v120)
	goto L27
L25:
	;
	goto L26
L26:
	;
	{
		m.ExcTag = uint32(v113)
		m.ExcVals[0] = uint64(v114)
		m.ExcPending = 1
	}
	goto L9
L27:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	F_my_free(m, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L9
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = v93 + v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4))) = v93 + int32(9)
	if base.Ui32(v90) < base.Ui32(int32(25)) {
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v141 = int32(1)
	v142 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 17, 8)))
	v143 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 9, 8)))
	if v41 == v141 {
		v167 = v44
		v168 = v141
		v169 = v142
		v170 = v143
		goto L11
	} else {
		goto L34
	}
L34:
	;
	if base.F64_eq(v143, v49)&base.F64_eq(v142, v50) != 0 {
		v167 = v44
		v168 = v141
		v169 = v142
		v170 = v143
		goto L11
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	v151 = int32(0)
	v160 = v151
	v163 = v151
	goto L12
L36:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))) = uint8(v174)
	goto L39
L37:
	;
	goto L38
L38:
	;
	if v168 == int32(0) {
		v214 = v167
		goto L1
	} else {
		goto L44
	}
L39:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	F_my_free(m, v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L9
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	v188 = v41 + int32(1)
	if base.Ui32(v188) <= base.Ui32(v28) {
		v41 = v188
		v44 = v167
		v49 = v170
		v50 = v169
		goto L7
	} else {
		goto L45
	}
L45:
	;
	goto L8
}
func F__ZNK15Gis_line_string8simplifyEP6Stringd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v116 float64
	_ = v116
	var v117 float64
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v158 int64
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v189 int32
	_ = v189
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int64
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v319 int64
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v393 int32
	_ = v393
	var v395 float64
	_ = v395
	var v396 int32
	_ = v396
	var v398 float64
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v460 int64
	_ = v460
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v485 int64
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v517 int32
	_ = v517
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v541 int64
	_ = v541
	var v555 int32
	_ = v555
	v4 = int32(0)
	v16 = m.G0
	v18 = v16 + int32(-64)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v4
	goto L4
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v18 - int32(-64)
	return v555
L3:
	;
	v555 = int32(1)
	goto L2
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, l0, v16+int32(-28))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		v517 = v4
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v526 = int32(m.ExcTag)
	v527 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	if v517 != 0 {
		goto L137
	} else {
		goto L138
	}
L7:
	;
	if v30 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v33 = v16 + int32(-48)
	v39 = v4
	v41 = v4
	v42 = int32(1)
	v45 = v4
	goto L9
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	if base.Ui32(v42) <= base.Ui32(v50) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v487
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))))
	if v495 == int32(1) {
		goto L129
	} else {
		goto L130
	}
L12:
	;
	v462 = v123 + v147
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 8))) = v116
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 8))) = v117
	v467 = v462 - v125<<(uint(int32(4))%32)
	if v123 != 0 {
		goto L119
	} else {
		goto L120
	}
L13:
	;
	if v438 == int32(0) {
		v555 = v440
		goto L2
	} else {
		goto L114
	}
L14:
	;
	v417 = int32(1)
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))))
	if v418 != v417 {
		v438 = v41
		v440 = v417
		goto L13
	} else {
		goto L108
	}
L15:
	;
	v52, v52__h = 0x0, 0x0
	v53 = int32(0)
	base.Simd_p_v128_store(m, v33, v53, v52, v52__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 2))) = uint16(v53)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519724)
	v60 = F__ZN13Binary_string10real_allocEm(m, v33, v53)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		v517 = v41
		goto L6
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v176 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v176
	goto L58
L18:
	;
	goto L19
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v65 = F__ZN13Binary_string11realloc_rawEm(m, v33, v62+int32(26))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v157 = int32(m.ExcTag)
	v158 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))))
	if v161 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L22:
	;
	if v65 != 0 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v71 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v62+int32(25))), 0, 1))) = uint8(v71)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v74)), 0, 4))) = v71
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v78 + int32(4)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 104, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32) int32)(m, l0, v42, v16+int32(-52))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if base.Ui32(v88) < base.Ui32(int32(9)) {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 5, 4)))
	if base.Ui32(v92-int32(8)) < base.Ui32(int32(-7)) {
		goto L14
	} else {
		goto L26
	}
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(int32(2))%32))), 18559024, 4)))
	if v99 == int32(0) {
		goto L14
	} else {
		goto L27
	}
L27:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v16+int32(-12))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	if v105 == int32(0) {
		goto L14
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4))) = v91 + v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v91 + int32(9)
	if base.Ui32(v88) < base.Ui32(int32(25)) {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	v116 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 17, 8)))
	v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 9, 8)))
	if base.Ui32(v39) < base.Ui32(v45) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8))) = v116
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v117
	v487 = v39 + int32(16)
	v489 = v41
	v491 = v45
	goto L11
L32:
	;
	goto L33
L33:
	;
	v123 = v39 - v41
	v125 = v123 >> (uint(int32(4)) % 32)
	v127 = v125 + int32(1)
	if base.Ui32(int32(268435456)) <= base.Ui32(v127) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L21
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v133 = v45 - v41
	v135 = v133 >> (uint(int32(3)) % 32)
	if base.Ui32(v127) < base.Ui32(v135) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L1
L38:
	;
	v137 = v135
	goto L40
L39:
	;
	v137 = v127
	goto L40
L40:
	;
	if base.Ui32(int32(2147483632)) <= base.Ui32(v133) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v140 = int32(268435455)
	goto L43
L42:
	;
	v140 = v137
	goto L43
L43:
	;
	if base.Ui32(int32(268435456)) <= base.Ui32(v140) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L21
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v146 = v140 << (uint(int32(4)) % 32)
	v147 = F__Znwm(m, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L21
	} else {
		goto L48
	}
L47:
	;
	goto L1
L48:
	;
	goto L12
L49:
	;
	v164 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))) = uint8(v164)
	goto L52
L50:
	;
	goto L51
L51:
	;
	{
		m.ExcTag = uint32(v157)
		m.ExcVals[0] = uint64(v158)
		m.ExcPending = 1
	}
	v517 = v41
	goto L6
L52:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	F_my_free(m, v166)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		v517 = v41
		goto L6
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v300
	if v41 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L58:
	;
	v181 = F__Znwm(m, int32(16))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v270 = v216 + v240
	v271 = int32(0)
	base.Simd_p_fx0(m, v205, v270)
	v277 = v270 - v218<<(uint(int32(4))%32)
	if v216 != 0 {
		goto L88
	} else {
		goto L89
	}
L60:
	;
	v250 = int32(m.ExcTag)
	v251 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v254 != 0 {
		goto L81
	} else {
		goto L82
	}
L61:
	;
	v183 = int32(0)
	base.Simd_p_fx0(m, v41, v181)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v181
	v189 = v181 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v189
	F__ZL13recursive_RDPRKNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEEEdRS4_jj(m, v16+int32(-24), l2, v16+int32(-52), v183, (v39-v41)>>(uint(int32(4))%32)-int32(1))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v205 = v39 - int32(16)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if base.Ui32(v206) < base.Ui32(v207) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v209 = int32(0)
	base.Simd_p_fx0(m, v205, v206)
	v300 = v206 + int32(16)
	goto L57
L64:
	;
	goto L65
L65:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v216 = v206 - v215
	v218 = v216 >> (uint(int32(4)) % 32)
	v220 = v218 + int32(1)
	if base.Ui32(int32(268435456)) <= base.Ui32(v220) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L60
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v226 = v207 - v215
	v228 = v226 >> (uint(int32(3)) % 32)
	if base.Ui32(v220) < base.Ui32(v228) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L1
L70:
	;
	v230 = v228
	goto L72
L71:
	;
	v230 = v220
	goto L72
L72:
	;
	if base.Ui32(int32(2147483632)) <= base.Ui32(v226) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v233 = int32(268435455)
	goto L75
L74:
	;
	v233 = v230
	goto L75
L75:
	;
	if base.Ui32(int32(268435456)) <= base.Ui32(v233) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L60
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v239 = v233 << (uint(int32(4)) % 32)
	v240 = F__Znwm(m, v239)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L60
	} else {
		goto L80
	}
L79:
	;
	goto L1
L80:
	;
	goto L59
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if v254 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	goto L83
L83:
	;
	{
		m.ExcTag = uint32(v250)
		m.ExcVals[0] = uint64(v251)
		m.ExcPending = 1
	}
	v517 = v41
	goto L6
L84:
	;
	goto L83
L85:
	;
	F_dlfree(m, v254)
	mBase = m.M
	goto L84
L86:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v260 == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v264 = F_malloc_usable_size(m, v254)
	mBase = m.M
	v267 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v264))
	goto L85
L88:
	;
	base.MemoryCopy(m, v277, v215, v216)
	goto L90
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v240 + v239
	v282 = v270 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v277
	if v215 == int32(0) {
		v300 = v282
		goto L57
	} else {
		goto L91
	}
L91:
	;
	if v215 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v300 = v282
	goto L57
L93:
	;
	F_dlfree(m, v215)
	mBase = m.M
	goto L92
L94:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v290 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v294 = F_malloc_usable_size(m, v215)
	mBase = m.M
	v297 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v294))
	goto L93
L96:
	;
	v321 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v321
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v323
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v325
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v321
	v331 = l1 + int32(4)
	v332 = v327 - v323
	v335 = F__ZN13Binary_string11realloc_rawEm(m, v331, v332+int32(10))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		v517 = v323
		goto L6
	} else {
		goto L100
	}
L97:
	;
	F_dlfree(m, v41)
	mBase = m.M
	goto L96
L98:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v312 == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v316 = F_malloc_usable_size(m, v41)
	mBase = m.M
	v319 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v316))
	goto L97
L100:
	;
	if v335 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v343 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+v332)), 9, 1))) = uint8(v343)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v345 = int32(0)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+v347)), 0, 4))) = v345
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v351 + int32(5)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v357 = int32(4)
	v359 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+v355+v357)), 0, 1))) = uint8(v359)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361+v362)), 0, 4))) = int32(2)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v368 = v366 + v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v368
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+v368)), 0, 4))) = v332 >> (uint(int32(4)) % 32)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v375 = v373 + v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v375
	if v323 == v327 {
		v438 = v323
		v440 = v345
		goto L13
	} else {
		goto L104
	}
L104:
	;
	v382 = v323
	v383 = v375
	goto L105
L105:
	;
	v393 = int32(8)
	v395 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+v393)), 0, 8)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v398 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+v383)), 0, 8))) = v398
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v402 = v400 + v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v402
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404+v402)), 0, 8))) = v395
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v409 = v407 + v393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v409
	v412 = v382 + int32(16)
	if v412 != v327 {
		v382 = v412
		v383 = v409
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v438 = v323
	v440 = v345
	goto L13
L107:
	;
	goto L106
L108:
	;
	v421 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))) = uint8(v421)
	goto L109
L109:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	F_my_free(m, v423)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v438 = v41
	v440 = v417
	goto L13
L111:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		v517 = v41
		goto L6
	} else {
		goto L113
	}
L112:
	;
	goto L110
L113:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v438
	if v438 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v555 = v440
	goto L2
L116:
	;
	F_dlfree(m, v438)
	mBase = m.M
	goto L115
L117:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v453 == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v457 = F_malloc_usable_size(m, v438)
	mBase = m.M
	v460 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v457))
	goto L116
L119:
	;
	base.MemoryCopy(m, v467, v41, v123)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v469 = v146 + v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v469
	v472 = v462 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v467
	if v41 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	if v41 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L124
L124:
	;
	v487 = v472
	v489 = v467
	v491 = v469
	goto L11
L125:
	;
	goto L124
L126:
	;
	F_dlfree(m, v41)
	mBase = m.M
	goto L125
L127:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v478 == int32(0) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v482 = F_malloc_usable_size(m, v41)
	mBase = m.M
	v485 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v482))
	goto L126
L129:
	;
	v498 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 1))) = uint8(v498)
	goto L132
L130:
	;
	goto L131
L131:
	;
	v39 = v487
	v41 = v489
	v42 = v42 + int32(1)
	v45 = v491
	goto L9
L132:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	F_my_free(m, v500)
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L131
L134:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		v517 = v489
		goto L6
	} else {
		goto L136
	}
L135:
	;
	goto L133
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v517
	if v517 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	goto L139
L139:
	;
	{
		m.ExcTag = uint32(v526)
		m.ExcVals[0] = uint64(v527)
		m.ExcPending = 1
	}
	goto L144
L140:
	;
	goto L139
L141:
	;
	F_dlfree(m, v517)
	mBase = m.M
	goto L140
L142:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v534 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v538 = F_malloc_usable_size(m, v517)
	mBase = m.M
	v541 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v538))
	goto L141
L144:
	;
	return int32(0)
}
