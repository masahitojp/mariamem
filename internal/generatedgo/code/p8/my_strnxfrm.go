package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_filename(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v295 int32
	_ = v295
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v355, v355__h uint64
	_, _ = v355, v355__h
	var v356, v356__h uint64
	_, _ = v356, v356__h
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v432, v432__h uint64
	_, _ = v432, v432__h
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v435, v435__h uint64
	_, _ = v435, v435__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v491 int32
	_ = v491
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	v9 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = l5 + l6
	v20 = l2 + l3
	if l3 == v9 {
		v204 = l4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v213 - l5
	if base.Ui32(v213) < base.Ui32(v19) {
		goto L55
	} else {
		goto L56
	}
L2:
	;
	v208 = l2
	v209 = v204
	v213 = l5
	v214 = v9
	goto L1
L3:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v204 = int32(0)
	goto L2
L5:
	;
	goto L6
L6:
	;
	v27 = l2
	v30 = l4
	v34 = l5
	v35 = v9
	goto L8
L7:
	;
	v208 = v197
	v209 = v30 - int32(1)
	v213 = v182
	v214 = v189
	goto L1
L8:
	;
	v42 = int32(0)
	if base.Ui32(v19) <= base.Ui32(v34) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v208 = v197
	v209 = int32(0)
	v213 = v182
	v214 = v189
	goto L1
L10:
	;
	if v156 <= int32(0) {
		goto L41
	} else {
		goto L42
	}
L11:
	;
	v156 = int32(-101)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v49 < int32(0) {
		v143 = v42
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v156 = v143
	goto L10
L15:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 13661712, 1))))
	if v53 != 0 {
		v130 = v49
		v138 = int32(1)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(12))), 0, 4))) = v130
	v143 = v138
	goto L14
L17:
	;
	if v49 != int32(64) {
		v143 = v42
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v57 = v34 + int32(3)
	if base.Ui32(v19) < base.Ui32(v57) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v156 = int32(-103)
	goto L10
L20:
	;
	goto L21
L21:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))))
	if v60 == int32(0) {
		v143 = v42
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 1))))
	v64 = base.I32_extend8_s(v60)
	if v64 < int32(48) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if base.Ui32(v19) < base.Ui32(v34+int32(5)) {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	v67 = base.I32_extend8_s(v63)
	if v67 < int32(48) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v74 = v60*int32(80) + v63 - int32(3840)
	if base.Ui32(int32(6041)) < base.Ui32(v74) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if v64 != int32(64) {
		goto L23
	} else {
		goto L29
	}
L27:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(1))%32)+int32(13661744))), 0, 2))))
	if v81 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v130 = v81
	v138 = int32(3)
	goto L16
L29:
	;
	if v67 != int32(64) {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	v130 = int32(0)
	v138 = int32(3)
	goto L16
L31:
	;
	v156 = int32(-105)
	goto L10
L32:
	;
	goto L33
L33:
	;
	v98 = int32(0)
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 13673840, 1))))
	if v99 < v98 {
		v143 = v98
		goto L14
	} else {
		goto L34
	}
L34:
	;
	v102 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 13673840, 1))))
	if v102 < int32(0) {
		v143 = v98
		goto L14
	} else {
		goto L35
	}
L35:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 13673840, 1))))
	if v105 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
	v110 = v109
	goto L38
L37:
	;
	v110 = int32(0)
	goto L38
L38:
	;
	if base.I32_extend8_s(v106) < int32(0) {
		v143 = v98
		goto L14
	} else {
		goto L39
	}
L39:
	;
	v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 13673840, 1))))
	if v113 < int32(0) {
		v143 = v98
		goto L14
	} else {
		goto L40
	}
L40:
	;
	v116 = int32(255)
	v130 = v102&v116<<(uint(int32(8))%32) + v99&v116<<(uint(int32(12))%32) + v106<<(uint(int32(4))%32) + v113
	v138 = int32(5)
	goto L16
L41:
	;
	v208 = v27
	v209 = v30
	v213 = v34
	v214 = v35
	goto L1
L42:
	;
	goto L43
L43:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(int32(65535)) < base.Ui32(v160) {
		v177 = int32(65533)
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v177
	v180 = int32(base.Ui32(v177) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v180)
	v182 = v34 + v156
	v183 = int32(2)
	if v20-v27 < v183 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v160)>>(uint(int32(6))%32))&int32(67108860))), 18127264, 4)))
	if v167 == int32(0) {
		v177 = v160
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v160&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v177 = v175
	goto L44
L47:
	;
	v188 = v183
	goto L49
L48:
	;
	v188 = int32(0)
	goto L49
L49:
	;
	v189 = v188 | v35
	v191 = v27 + int32(1)
	if base.Ui32(v191) < base.Ui32(v20) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 1))) = uint8(v193)
	v197 = v27 + int32(2)
	goto L52
L51:
	;
	v197 = v191
	goto L52
L52:
	;
	if base.Ui32(v20) <= base.Ui32(v197) {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	v200 = v30 - int32(1)
	if v200 != 0 {
		v27 = v197
		v30 = v200
		v34 = v182
		v35 = v189
		goto L8
	} else {
		goto L54
	}
L54:
	;
	goto L9
L55:
	;
	v224 = int32(2)
	goto L57
L56:
	;
	v224 = int32(0)
	goto L57
L57:
	;
	v225 = v224 | v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v225
	if l7&int32(64) == int32(0) {
		v295 = v208
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v312 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L75
	} else {
		goto L76
	}
L59:
	;
	if v209 == int32(0) {
		v295 = v208
		goto L58
	} else {
		goto L60
	}
L60:
	;
	if base.Ui32(v208) < base.Ui32(v20) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v237 = v208
	v245 = v209 - int32(1)
	goto L64
L62:
	;
	v277 = v208
	v283 = v225
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v283 | base.B2i32(base.Ui32(v20-v208) < base.Ui32(v209<<(uint(int32(1))%32)))
	v295 = v208 + (v277 - v208)
	goto L58
L64:
	;
	v250 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v250)
	v253 = v237 + int32(1)
	if base.Ui32(v253) < base.Ui32(v20) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v277 = v259
	v283 = v268
	goto L63
L66:
	;
	v255 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))) = uint8(v255)
	v259 = v237 + int32(2)
	goto L68
L67:
	;
	v259 = v253
	goto L68
L68:
	;
	if base.Ui32(v259) < base.Ui32(v20) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	if v245 != int32(0) {
		v237 = v259
		v245 = v245 - int32(1)
		goto L64
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	goto L65
L72:
	;
	goto L71
L73:
	;
	if l7&int32(128) == int32(0) {
		goto L117
	} else {
		goto L118
	}
L74:
	;
	goto L73
L75:
	;
	if v312 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	if v312 == int32(0) {
		goto L74
	} else {
		goto L97
	}
L78:
	;
	v316 = v295 - int32(1)
	if base.Ui32(v316) < base.Ui32(l2) {
		goto L74
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	if base.Ui32(v295) <= base.Ui32(l2) {
		goto L74
	} else {
		goto L85
	}
L81:
	;
	v318 = l2
	v322 = v316
	goto L82
L82:
	;
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	v328 = int32(-1)
	v329 = v327 ^ v328
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))) = uint8(v329)
	v332 = v326 ^ v328
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v332)
	v334 = int32(1)
	v335 = v318 + v334
	v337 = v322 - v334
	if base.Ui32(v335) <= base.Ui32(v337) {
		v318 = v335
		v322 = v337
		goto L82
	} else {
		goto L84
	}
L83:
	;
	goto L74
L84:
	;
	goto L83
L85:
	;
	v340 = v295 - l2
	if base.Ui32(v340) < base.Ui32(int32(16)) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v376 = v368
	goto L94
L87:
	;
	v368 = l2
	goto L86
L88:
	;
	goto L89
L89:
	;
	v344 = v340 & int32(-16)
	v346 = l2
	v348 = v344
	goto L90
L90:
	;
	v354 = int32(0)
	base.Simd_p_fx3(m, v346)
	v359 = int32(16)
	v362 = v348 - v359
	if v362 != 0 {
		v346 = v346 + v359
		v348 = v362
		goto L90
	} else {
		goto L92
	}
L91:
	;
	if v340 == v344 {
		goto L74
	} else {
		goto L93
	}
L92:
	;
	goto L91
L93:
	;
	v368 = l2 + v344
	goto L86
L94:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))))
	v382 = v380 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))) = uint8(v382)
	v385 = v376 + int32(1)
	if v385 != v295 {
		v376 = v385
		goto L94
	} else {
		goto L96
	}
L95:
	;
	goto L74
L96:
	;
	goto L95
L97:
	;
	v390 = v295 - int32(1)
	if base.Ui32(v390) <= base.Ui32(l2) {
		goto L74
	} else {
		goto L98
	}
L98:
	;
	v395 = v295 - int32(2)
	v397 = l2 + int32(1)
	if base.Ui32(v397) < base.Ui32(v395) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v459 = v451
	v462 = v454
	goto L113
L100:
	;
	v399 = v395
	goto L102
L101:
	;
	v399 = v397
	goto L102
L102:
	;
	v400 = l2 ^ int32(-1) + v399
	v402 = base.B2i32(v400 != int32(0))
	v404 = int32(1)
	v406 = int32(base.Ui32(v400-v402)>>(uint(v404)%32)) + v402
	v408 = v406 + v404
	if base.Ui32(v408) < base.Ui32(int32(32)) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v451 = l2
	v454 = v390
	goto L99
L104:
	;
	goto L105
L105:
	;
	if base.Ui32(v295) <= base.Ui32(l2) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v420 = v408 & int32(-16)
	v423 = l2
	v425 = v295 - int32(16)
	v426 = v420
	goto L109
L107:
	;
	if base.Ui32(v397+v406) <= base.Ui32(v295+(v406^int32(-1))) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v451 = l2
	v454 = v390
	goto L99
L109:
	;
	v431 = int32(0)
	v435, v435__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v425, v423, v435, v435__h)
	v443 = int32(16)
	v448 = v426 - v443
	if v448 != 0 {
		v423 = v423 + v443
		v425 = v425 - v443
		v426 = v448
		goto L109
	} else {
		goto L111
	}
L110:
	;
	if v408 == v420 {
		goto L74
	} else {
		goto L112
	}
L111:
	;
	goto L110
L112:
	;
	v451 = l2 + v420
	v454 = v390 - v420
	goto L99
L113:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 1))))
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 1))) = uint8(v467)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))) = uint8(v466)
	v470 = int32(1)
	v471 = v459 + v470
	v473 = v462 - v470
	if base.Ui32(v471) < base.Ui32(v473) {
		v459 = v471
		v462 = v473
		goto L113
	} else {
		goto L115
	}
L114:
	;
	goto L74
L115:
	;
	goto L114
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v514 - l2
	m.G0 = v17 + int32(16)
	return
L117:
	;
	v514 = v295
	goto L116
L118:
	;
	goto L119
L119:
	;
	if base.Ui32(v20) <= base.Ui32(v295) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v514 = v295
	goto L116
L121:
	;
	goto L122
L122:
	;
	v491 = v295
	goto L123
L123:
	;
	v502 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 1))) = uint8(v502)
	v505 = v491 + int32(1)
	if base.Ui32(v505) < base.Ui32(v20) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	v514 = v511
	goto L116
L125:
	;
	v507 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 1, 1))) = uint8(v507)
	v511 = v491 + int32(2)
	goto L127
L126:
	;
	v511 = v505
	goto L127
L127:
	;
	if base.Ui32(v511) < base.Ui32(v20) {
		v491 = v511
		goto L123
	} else {
		goto L128
	}
L128:
	;
	goto L124
}
func F_my_strnxfrm_mb_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l4
	v17 = l2 + l3
	F_my_strnxfrm_mb_internal(m, v12+int32(16), l1, l2, v17, v12+int32(28), l5, l6)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		v23 = v12 + int32(4)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
		v25 = l2 + v24
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
		v27 = int32(0)
		if v26 == v27 {
			v50 = v25
			v53 = v27
		} else {
			if l7&int32(64) == int32(0) {
				v50 = v25
				v53 = v27
			} else {
				v40 = v17 - v25
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v42 = v41 * v26
				v43 = base.B2i32(base.Ui32(v40) < base.Ui32(v42))
				if base.Ui32(v40) < base.Ui32(v42) {
					v44 = v40
				} else {
					v44 = v42
				}
				if v44 == int32(0) {
					v50 = v25
					v53 = v43
				} else {
					if v44 != 0 {
						base.MemoryFill(m, v25, int32(0), v44)
					} else {
					}
					v50 = v25 + v44
					v53 = v43
				}
			}
		}
		v55 = l7 & int32(65536)
		if l7&int32(256) != 0 {
			if v55 != 0 {
				v59 = v50 - int32(1)
				if base.Ui32(v59) < base.Ui32(l2) {
				} else {
					v66 = l2
					v68 = v59
					for {
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
						v77 = int32(-1)
						v78 = v76 ^ v77
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v78)
						v81 = v75 ^ v77
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v81)
						v83 = int32(1)
						v84 = v66 + v83
						v86 = v68 - v83
						if base.Ui32(v84) <= base.Ui32(v86) {
							v66 = v84
							v68 = v86
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				if base.Ui32(v50) <= base.Ui32(l2) {
				} else {
					v89 = v50 - l2
					if base.Ui32(int32(16)) <= base.Ui32(v89) {
						v93 = v89 & int32(-16)
						v96 = v93
						v100 = l2
						for {
							v109 = int32(0)
							base.Simd_p_fx3(m, v100)
							v114 = int32(16)
							v117 = v96 - v114
							if v117 != 0 {
								v96 = v117
								v100 = v100 + v114
								continue
							} else {
								break
							}
							break
						}
						if v89 == v93 {
						} else {
							v126 = l2 + v93
							v140 = v126
							for {
								v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
								v149 = v147 ^ int32(-1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v149)
								v152 = v140 + int32(1)
								if v152 != v50 {
									v140 = v152
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						v126 = l2
						v140 = v126
						for {
							v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
							v149 = v147 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v149)
							v152 = v140 + int32(1)
							if v152 != v50 {
								v140 = v152
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		} else {
			if v55 == int32(0) {
			} else {
				v157 = v50 - int32(1)
				if base.Ui32(v157) <= base.Ui32(l2) {
				} else {
					v162 = v50 - int32(2)
					v164 = l2 + int32(1)
					if base.Ui32(v164) < base.Ui32(v162) {
						v166 = v162
					} else {
						v166 = v164
					}
					v167 = l2 ^ int32(-1) + v166
					v169 = base.B2i32(v167 != int32(0))
					v171 = int32(1)
					v173 = int32(base.Ui32(v167-v169)>>(uint(v171)%32)) + v169
					v175 = v173 + v171
					if base.Ui32(v175) < base.Ui32(int32(32)) {
						v228 = l2
						v230 = v157
						v242 = v228
						v244 = v230
						for {
							v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
							v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v252)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v251)
							v255 = int32(1)
							v256 = v242 + v255
							v258 = v244 - v255
							if base.Ui32(v256) < base.Ui32(v258) {
								v242 = v256
								v244 = v258
								continue
							} else {
								break
							}
							break
						}
					} else {
						if base.Ui32(v50) <= base.Ui32(l2) {
							v187 = v175 & int32(-16)
							v191 = v50 - int32(16)
							v198 = l2
							v199 = v187
							for {
								v204 = int32(0)
								v208, v208__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v205, v205__h, v207, v207__h, v209, v209__h, v213, v213__h = base.Simd_p_fx6(m, v191, v204, v198, v208, v208__h)
								v216 = int32(16)
								v221 = v199 - v216
								if v221 != 0 {
									v191 = v191 - v216
									v198 = v198 + v216
									v199 = v221
									continue
								} else {
									break
								}
								break
							}
							if v187 == v175 {
							} else {
								v228 = l2 + v187
								v230 = v157 - v187
								v242 = v228
								v244 = v230
								for {
									v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
									v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v251)
									v255 = int32(1)
									v256 = v242 + v255
									v258 = v244 - v255
									if base.Ui32(v256) < base.Ui32(v258) {
										v242 = v256
										v244 = v258
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							if base.Ui32(v173+v164) <= base.Ui32(v50+(v173^int32(-1))) {
								v187 = v175 & int32(-16)
								v191 = v50 - int32(16)
								v198 = l2
								v199 = v187
								for {
									v204 = int32(0)
									v208, v208__h = 0x8090a0b0c0d0e0f, 0x1020304050607
									v205, v205__h, v207, v207__h, v209, v209__h, v213, v213__h = base.Simd_p_fx6(m, v191, v204, v198, v208, v208__h)
									v216 = int32(16)
									v221 = v199 - v216
									if v221 != 0 {
										v191 = v191 - v216
										v198 = v198 + v216
										v199 = v221
										continue
									} else {
										break
									}
									break
								}
								if v187 == v175 {
								} else {
									v228 = l2 + v187
									v230 = v157 - v187
									v242 = v228
									v244 = v230
									for {
										v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
										v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v251)
										v255 = int32(1)
										v256 = v242 + v255
										v258 = v244 - v255
										if base.Ui32(v256) < base.Ui32(v258) {
											v242 = v256
											v244 = v258
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v228 = l2
								v230 = v157
								v242 = v228
								v244 = v230
								for {
									v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
									v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v251)
									v255 = int32(1)
									v256 = v242 + v255
									v258 = v244 - v255
									if base.Ui32(v256) < base.Ui32(v258) {
										v242 = v256
										v244 = v258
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
		if l7&int32(128) == int32(0) {
			v282 = v50
		} else {
			if base.Ui32(v17) <= base.Ui32(v50) {
				v282 = v50
			} else {
				v279 = v17 - v50
				if v279 != 0 {
					base.MemoryFill(m, v50, int32(0), v279)
				} else {
				}
				v282 = v17
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v53
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v282 - l2
		v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v289
		v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v291
		v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v293 | v294
		m.G0 = v12 + int32(32)
		return
	}
}
func F_my_strnxfrm_nopad_ucs2_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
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
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v155, v155__h uint64
	_, _ = v155, v155__h
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231, v231__h uint64
	_, _ = v231, v231__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v235, v235__h uint64
	_, _ = v235, v235__h
	var v239, v239__h uint64
	_, _ = v239, v239__h
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	v9 = int32(0)
	v15 = l5 + l6
	v16 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v70 - l5
	if v70 != v15 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v62 = l2
	v65 = l4
	v70 = l5
	v72 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = l4
	v25 = l2
	v27 = l5
	v30 = v9
	goto L5
L5:
	;
	if v23 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v62 = v25
	v65 = v23
	v70 = v27
	v72 = v30
	goto L1
L7:
	;
	goto L6
L8:
	;
	v36 = v27 + int32(2)
	if base.Ui32(v15) < base.Ui32(v36) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(1))), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v41)
	v43 = int32(2)
	if v16-v25 < v43 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v48 = v43
	goto L12
L11:
	;
	v48 = int32(0)
	goto L12
L12:
	;
	v49 = v48 | v30
	v50 = int32(1)
	v51 = v23 - v50
	v53 = v25 + v50
	if base.Ui32(v53) < base.Ui32(v16) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))) = uint8(v40)
	v58 = v25 + int32(2)
	goto L15
L14:
	;
	v58 = v53
	goto L15
L15:
	;
	if base.Ui32(v58) < base.Ui32(v16) {
		v23 = v51
		v25 = v58
		v27 = v36
		v30 = v49
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v62 = v58
	v65 = v51
	v70 = v36
	v72 = v49
	goto L1
L17:
	;
	v80 = int32(2)
	goto L19
L18:
	;
	v80 = int32(0)
	goto L19
L19:
	;
	v81 = v80 | v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81
	if l7&int32(64) == int32(0) {
		v102 = v62
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v111 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L34
	} else {
		goto L35
	}
L21:
	;
	if v65 == int32(0) {
		v102 = v62
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v90 = l3 - (v62 - l2)
	v92 = v65 << (uint(int32(1)) % 32)
	if base.Ui32(v90) < base.Ui32(v92) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81 | int32(1)
	goto L25
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v90) < base.Ui32(v92) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v98 = v90
	goto L28
L27:
	;
	v98 = v92
	goto L28
L28:
	;
	if v98 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryFill(m, v62, int32(0), v98)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v102 = v62 + v98
	goto L20
L32:
	;
	if l7&int32(128) == int32(0) {
		v290 = v102
		goto L75
	} else {
		goto L76
	}
L33:
	;
	goto L32
L34:
	;
	if v111 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	if v111 == int32(0) {
		goto L33
	} else {
		goto L56
	}
L37:
	;
	v115 = v102 - int32(1)
	if base.Ui32(v115) < base.Ui32(l2) {
		goto L33
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v102) <= base.Ui32(l2) {
		goto L33
	} else {
		goto L44
	}
L40:
	;
	v117 = l2
	v121 = v115
	goto L41
L41:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	v127 = int32(-1)
	v128 = v126 ^ v127
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v128)
	v131 = v125 ^ v127
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v131)
	v133 = int32(1)
	v134 = v117 + v133
	v136 = v121 - v133
	if base.Ui32(v134) <= base.Ui32(v136) {
		v117 = v134
		v121 = v136
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L33
L43:
	;
	goto L42
L44:
	;
	v139 = v102 - l2
	if base.Ui32(v139) < base.Ui32(int32(16)) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v175 = v167
	goto L53
L46:
	;
	v167 = l2
	goto L45
L47:
	;
	goto L48
L48:
	;
	v143 = v139 & int32(-16)
	v145 = l2
	v147 = v143
	goto L49
L49:
	;
	v153 = int32(0)
	base.Simd_p_fx3(m, v145)
	v158 = int32(16)
	v161 = v147 - v158
	if v161 != 0 {
		v145 = v145 + v158
		v147 = v161
		goto L49
	} else {
		goto L51
	}
L50:
	;
	if v139 == v143 {
		goto L33
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	v167 = l2 + v143
	goto L45
L53:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v181 = v179 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))) = uint8(v181)
	v184 = v175 + int32(1)
	if v184 != v102 {
		v175 = v184
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L33
L55:
	;
	goto L54
L56:
	;
	v189 = v102 - int32(1)
	if base.Ui32(v189) <= base.Ui32(l2) {
		goto L33
	} else {
		goto L57
	}
L57:
	;
	v194 = v102 - int32(2)
	v196 = l2 + int32(1)
	if base.Ui32(v196) < base.Ui32(v194) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v258 = v250
	v261 = v253
	goto L72
L59:
	;
	v198 = v194
	goto L61
L60:
	;
	v198 = v196
	goto L61
L61:
	;
	v199 = l2 ^ int32(-1) + v198
	v201 = base.B2i32(v199 != int32(0))
	v203 = int32(1)
	v205 = int32(base.Ui32(v199-v201)>>(uint(v203)%32)) + v201
	v207 = v205 + v203
	if base.Ui32(v207) < base.Ui32(int32(32)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v250 = l2
	v253 = v189
	goto L58
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(v102) <= base.Ui32(l2) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v219 = v207 & int32(-16)
	v222 = l2
	v224 = v102 - int32(16)
	v225 = v219
	goto L68
L66:
	;
	if base.Ui32(v196+v205) <= base.Ui32(v102+(v205^int32(-1))) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v250 = l2
	v253 = v189
	goto L58
L68:
	;
	v230 = int32(0)
	v234, v234__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v224, v222, v234, v234__h)
	v242 = int32(16)
	v247 = v225 - v242
	if v247 != 0 {
		v222 = v222 + v242
		v224 = v224 - v242
		v225 = v247
		goto L68
	} else {
		goto L70
	}
L69:
	;
	if v207 == v219 {
		goto L33
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	v250 = l2 + v219
	v253 = v189 - v219
	goto L58
L72:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))) = uint8(v266)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))) = uint8(v265)
	v269 = int32(1)
	v270 = v258 + v269
	v272 = v261 - v269
	if base.Ui32(v270) < base.Ui32(v272) {
		v258 = v270
		v261 = v272
		goto L72
	} else {
		goto L74
	}
L73:
	;
	goto L33
L74:
	;
	goto L73
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v290 - l2
	return
L76:
	;
	if base.Ui32(v16) <= base.Ui32(v102) {
		v290 = v102
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v287 = v16 - v102
	if v287 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	base.MemoryFill(m, v102, int32(0), v287)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v290 = v16
	goto L75
}
func F_my_strnxfrm_nopad_utf32_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191, v191__h uint64
	_, _ = v191, v191__h
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v268, v268__h uint64
	_, _ = v268, v268__h
	var v270, v270__h uint64
	_, _ = v270, v270__h
	var v271, v271__h uint64
	_, _ = v271, v271__h
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v276, v276__h uint64
	_, _ = v276, v276__h
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	v9 = int32(0)
	v16 = l5 + l6
	v17 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108 - l5
	if base.Ui32(v108) < base.Ui32(v16) {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v98 = l2
	v101 = l4
	v108 = l5
	v109 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = l4
	v26 = l2
	v28 = l5
	v32 = v9
	goto L5
L5:
	;
	if v24 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v98 = v26
	v101 = v24
	v108 = v28
	v109 = v32
	goto L1
L7:
	;
	goto L6
L8:
	;
	v38 = v28 + int32(4)
	if base.Ui32(v16) < base.Ui32(v38) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(1))), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v48 = v42<<(uint(int32(16))%32) | v45<<(uint(int32(24))%32)
	if base.Ui32(int32(1114111)) < base.Ui32(v48) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v48 != 0 {
		v74 = int32(65533)
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v76 = int32(base.Ui32(v74) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v76)
	v78 = int32(2)
	if v17-v26 < v78 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(3))), 0, 1))))
	v55 = int32(2)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v55)), 0, 1))))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(v55)%32))), 18127264, 4)))
	if v60 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v74 = v57<<(uint(int32(8))%32) | v54 | v48
	goto L11
L14:
	;
	goto L15
L15:
	;
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v54<<(uint(int32(1))%32))), 0, 2))))
	v74 = v70
	goto L11
L16:
	;
	v83 = v78
	goto L18
L17:
	;
	v83 = int32(0)
	goto L18
L18:
	;
	v84 = v83 | v32
	v85 = int32(1)
	v86 = v24 - v85
	v88 = v26 + v85
	if base.Ui32(v88) < base.Ui32(v17) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v74)
	v93 = v26 + int32(2)
	goto L21
L20:
	;
	v93 = v88
	goto L21
L21:
	;
	if base.Ui32(v93) < base.Ui32(v17) {
		v24 = v86
		v26 = v93
		v28 = v38
		v32 = v84
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v98 = v93
	v101 = v86
	v108 = v38
	v109 = v84
	goto L1
L23:
	;
	v117 = int32(2)
	goto L25
L24:
	;
	v117 = int32(0)
	goto L25
L25:
	;
	v118 = v117 | v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v118
	if l7&int32(64) == int32(0) {
		v139 = v98
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v148 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L40
	} else {
		goto L41
	}
L27:
	;
	if v101 == int32(0) {
		v139 = v98
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v127 = l3 - (v98 - l2)
	v129 = v101 << (uint(int32(1)) % 32)
	if base.Ui32(v127) < base.Ui32(v129) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v118 | int32(1)
	goto L31
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v127) < base.Ui32(v129) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v135 = v127
	goto L34
L33:
	;
	v135 = v129
	goto L34
L34:
	;
	if v135 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	base.MemoryFill(m, v98, int32(0), v135)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v139 = v98 + v135
	goto L26
L38:
	;
	if l7&int32(128) == int32(0) {
		v327 = v139
		goto L81
	} else {
		goto L82
	}
L39:
	;
	goto L38
L40:
	;
	if v148 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if v148 == int32(0) {
		goto L39
	} else {
		goto L62
	}
L43:
	;
	v152 = v139 - int32(1)
	if base.Ui32(v152) < base.Ui32(l2) {
		goto L39
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(v139) <= base.Ui32(l2) {
		goto L39
	} else {
		goto L50
	}
L46:
	;
	v154 = l2
	v158 = v152
	goto L47
L47:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v164 = int32(-1)
	v165 = v163 ^ v164
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))) = uint8(v165)
	v168 = v162 ^ v164
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))) = uint8(v168)
	v170 = int32(1)
	v171 = v154 + v170
	v173 = v158 - v170
	if base.Ui32(v171) <= base.Ui32(v173) {
		v154 = v171
		v158 = v173
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L39
L49:
	;
	goto L48
L50:
	;
	v176 = v139 - l2
	if base.Ui32(v176) < base.Ui32(int32(16)) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v212 = v204
	goto L59
L52:
	;
	v204 = l2
	goto L51
L53:
	;
	goto L54
L54:
	;
	v180 = v176 & int32(-16)
	v182 = l2
	v184 = v180
	goto L55
L55:
	;
	v190 = int32(0)
	base.Simd_p_fx3(m, v182)
	v195 = int32(16)
	v198 = v184 - v195
	if v198 != 0 {
		v182 = v182 + v195
		v184 = v198
		goto L55
	} else {
		goto L57
	}
L56:
	;
	if v176 == v180 {
		goto L39
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	v204 = l2 + v180
	goto L51
L59:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	v218 = v216 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v218)
	v221 = v212 + int32(1)
	if v221 != v139 {
		v212 = v221
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L39
L61:
	;
	goto L60
L62:
	;
	v226 = v139 - int32(1)
	if base.Ui32(v226) <= base.Ui32(l2) {
		goto L39
	} else {
		goto L63
	}
L63:
	;
	v231 = v139 - int32(2)
	v233 = l2 + int32(1)
	if base.Ui32(v233) < base.Ui32(v231) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v295 = v287
	v298 = v290
	goto L78
L65:
	;
	v235 = v231
	goto L67
L66:
	;
	v235 = v233
	goto L67
L67:
	;
	v236 = l2 ^ int32(-1) + v235
	v238 = base.B2i32(v236 != int32(0))
	v240 = int32(1)
	v242 = int32(base.Ui32(v236-v238)>>(uint(v240)%32)) + v238
	v244 = v242 + v240
	if base.Ui32(v244) < base.Ui32(int32(32)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v287 = l2
	v290 = v226
	goto L64
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v139) <= base.Ui32(l2) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v256 = v244 & int32(-16)
	v259 = l2
	v261 = v139 - int32(16)
	v262 = v256
	goto L74
L72:
	;
	if base.Ui32(v233+v242) <= base.Ui32(v139+(v242^int32(-1))) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v287 = l2
	v290 = v226
	goto L64
L74:
	;
	v267 = int32(0)
	v271, v271__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v261, v259, v271, v271__h)
	v279 = int32(16)
	v284 = v262 - v279
	if v284 != 0 {
		v259 = v259 + v279
		v261 = v261 - v279
		v262 = v284
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v244 == v256 {
		goto L39
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v287 = l2 + v256
	v290 = v226 - v256
	goto L64
L78:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))))
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v303)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))) = uint8(v302)
	v306 = int32(1)
	v307 = v295 + v306
	v309 = v298 - v306
	if base.Ui32(v307) < base.Ui32(v309) {
		v295 = v307
		v298 = v309
		goto L78
	} else {
		goto L80
	}
L79:
	;
	goto L39
L80:
	;
	goto L79
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v327 - l2
	return
L82:
	;
	if base.Ui32(v17) <= base.Ui32(v139) {
		v327 = v139
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v324 = v17 - v139
	if v324 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	base.MemoryFill(m, v139, int32(0), v324)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v327 = v17
	goto L81
}
func F_my_strnxfrm_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	if base.Ui32(l3) < base.Ui32(l4) {
		v20 = l3
	} else {
		v20 = l4
	}
	v21 = base.B2i32(base.Ui32(v20) < base.Ui32(l6))
	if base.Ui32(v20) < base.Ui32(l6) {
		v22 = v20
	} else {
		v22 = l6
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if l2 != l5 {
		if v22 != 0 {
			v32 = l5
			v34 = l2
			for {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v40)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v42)
				v44 = int32(1)
				v45 = v34 + v44
				v47 = v32 + v44
				if base.Ui32(v47) < base.Ui32(l5+v22) {
					v32 = v47
					v34 = v45
					continue
				} else {
					break
				}
				break
			}
			v55 = v47
			v57 = v45
		} else {
			v55 = l5
			v57 = l2
		}
		v110 = v57 - l2
		v116 = v55 - l5
	} else {
		if v22 != 0 {
			v72 = l2
			for {
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v80)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v82)
				v85 = v72 + int32(1)
				if base.Ui32(v85) < base.Ui32(l2+v22) {
					v72 = v85
					continue
				} else {
					break
				}
				break
			}
			v93 = v85
		} else {
			v93 = l2
		}
		v101 = v93 - l2
		v110 = v101
		v116 = v101
	}
	F_my_strxfrm_pad_desc_and_reverse(m, v17+int32(4), l1, l2, l2+v110, l2+l3, l4-v22, l7)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v116
		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v125
		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
		if base.Ui32(v20) < base.Ui32(l6) {
			v130 = int32(2)
		} else {
			v130 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v127 | v130
		m.G0 = v17 + int32(16)
		return
	}
}
func F_my_strnxfrm_ucs2_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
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
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v276, v276__h uint64
	_, _ = v276, v276__h
	var v277, v277__h uint64
	_, _ = v277, v277__h
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v282, v282__h uint64
	_, _ = v282, v282__h
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	v9 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = l5 + l6
	v20 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v74 - l5
	if v74 != v19 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v69 = l4
	v71 = l2
	v74 = l5
	v76 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = l5
	v26 = l2
	v27 = l4
	v34 = v9
	goto L5
L5:
	;
	if v27 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v69 = v27
	v71 = v26
	v74 = v24
	v76 = v34
	goto L1
L7:
	;
	goto L6
L8:
	;
	v40 = v24 + int32(2)
	if base.Ui32(v19) < base.Ui32(v40) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(1))), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v45)
	v47 = int32(2)
	if v20-v26 < v47 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v52 = v47
	goto L12
L11:
	;
	v52 = int32(0)
	goto L12
L12:
	;
	v53 = v52 | v34
	v54 = int32(1)
	v55 = v27 - v54
	v57 = v26 + v54
	if base.Ui32(v57) < base.Ui32(v20) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v44)
	v62 = v26 + int32(2)
	goto L15
L14:
	;
	v62 = v57
	goto L15
L15:
	;
	if base.Ui32(v62) < base.Ui32(v20) {
		v24 = v40
		v26 = v62
		v27 = v55
		v34 = v53
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v69 = v55
	v71 = v62
	v74 = v40
	v76 = v53
	goto L1
L17:
	;
	v84 = int32(2)
	goto L19
L18:
	;
	v84 = int32(0)
	goto L19
L19:
	;
	v85 = v84 | v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v85
	if l7&int32(64) == int32(0) {
		v147 = v71
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v154 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L36
	} else {
		goto L37
	}
L21:
	;
	if v69 == int32(0) {
		v147 = v71
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v94 = v17 + int32(8)
	if base.Ui32(v20) <= base.Ui32(v71) {
		v131 = v71
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v142 | v85
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v147 = v71 + v145
	goto L20
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v131 - v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4))) = base.B2i32(base.Ui32(v20-v71) < base.Ui32(v69<<(uint(int32(1))%32)))
	goto L23
L25:
	;
	if v69 == int32(0) {
		v131 = v71
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v109 = v71
	v110 = v69 - int32(1)
	goto L27
L27:
	;
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v112)
	v115 = v109 + int32(1)
	if base.Ui32(v115) < base.Ui32(v20) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v131 = v121
	goto L24
L29:
	;
	v117 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 1))) = uint8(v117)
	v121 = v109 + int32(2)
	goto L31
L30:
	;
	v121 = v115
	goto L31
L31:
	;
	if base.Ui32(v20) <= base.Ui32(v121) {
		v131 = v121
		goto L24
	} else {
		goto L32
	}
L32:
	;
	if v110 != int32(0) {
		v109 = v121
		v110 = v110 - int32(1)
		goto L27
	} else {
		goto L33
	}
L33:
	;
	goto L28
L34:
	;
	if l7&int32(128) == int32(0) {
		v354 = v147
		goto L77
	} else {
		goto L78
	}
L35:
	;
	goto L34
L36:
	;
	if v154 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	if v154 == int32(0) {
		goto L35
	} else {
		goto L58
	}
L39:
	;
	v158 = v147 - int32(1)
	if base.Ui32(v158) < base.Ui32(l2) {
		goto L35
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	if base.Ui32(v147) <= base.Ui32(l2) {
		goto L35
	} else {
		goto L46
	}
L42:
	;
	v160 = l2
	v164 = v158
	goto L43
L43:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	v170 = int32(-1)
	v171 = v169 ^ v170
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v171)
	v174 = v168 ^ v170
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v174)
	v176 = int32(1)
	v177 = v160 + v176
	v179 = v164 - v176
	if base.Ui32(v177) <= base.Ui32(v179) {
		v160 = v177
		v164 = v179
		goto L43
	} else {
		goto L45
	}
L44:
	;
	goto L35
L45:
	;
	goto L44
L46:
	;
	v182 = v147 - l2
	if base.Ui32(v182) < base.Ui32(int32(16)) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v218 = v210
	goto L55
L48:
	;
	v210 = l2
	goto L47
L49:
	;
	goto L50
L50:
	;
	v186 = v182 & int32(-16)
	v188 = l2
	v190 = v186
	goto L51
L51:
	;
	v196 = int32(0)
	base.Simd_p_fx3(m, v188)
	v201 = int32(16)
	v204 = v190 - v201
	if v204 != 0 {
		v188 = v188 + v201
		v190 = v204
		goto L51
	} else {
		goto L53
	}
L52:
	;
	if v182 == v186 {
		goto L35
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	v210 = l2 + v186
	goto L47
L55:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	v224 = v222 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))) = uint8(v224)
	v227 = v218 + int32(1)
	if v227 != v147 {
		v218 = v227
		goto L55
	} else {
		goto L57
	}
L56:
	;
	goto L35
L57:
	;
	goto L56
L58:
	;
	v232 = v147 - int32(1)
	if base.Ui32(v232) <= base.Ui32(l2) {
		goto L35
	} else {
		goto L59
	}
L59:
	;
	v237 = v147 - int32(2)
	v239 = l2 + int32(1)
	if base.Ui32(v239) < base.Ui32(v237) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v301 = v293
	v304 = v296
	goto L74
L61:
	;
	v241 = v237
	goto L63
L62:
	;
	v241 = v239
	goto L63
L63:
	;
	v242 = l2 ^ int32(-1) + v241
	v244 = base.B2i32(v242 != int32(0))
	v246 = int32(1)
	v248 = int32(base.Ui32(v242-v244)>>(uint(v246)%32)) + v244
	v250 = v248 + v246
	if base.Ui32(v250) < base.Ui32(int32(32)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v293 = l2
	v296 = v232
	goto L60
L65:
	;
	goto L66
L66:
	;
	if base.Ui32(v147) <= base.Ui32(l2) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v262 = v250 & int32(-16)
	v265 = l2
	v267 = v147 - int32(16)
	v268 = v262
	goto L70
L68:
	;
	if base.Ui32(v239+v248) <= base.Ui32(v147+(v248^int32(-1))) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v293 = l2
	v296 = v232
	goto L60
L70:
	;
	v273 = int32(0)
	v277, v277__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v267, v265, v277, v277__h)
	v285 = int32(16)
	v290 = v268 - v285
	if v290 != 0 {
		v265 = v265 + v285
		v267 = v267 - v285
		v268 = v290
		goto L70
	} else {
		goto L72
	}
L71:
	;
	if v250 == v262 {
		goto L35
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v293 = l2 + v262
	v296 = v232 - v262
	goto L60
L74:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v309)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))) = uint8(v308)
	v312 = int32(1)
	v313 = v301 + v312
	v315 = v304 - v312
	if base.Ui32(v313) < base.Ui32(v315) {
		v301 = v313
		v304 = v315
		goto L74
	} else {
		goto L76
	}
L75:
	;
	goto L35
L76:
	;
	goto L75
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v354 - l2
	m.G0 = v17 + int32(16)
	return
L78:
	;
	if base.Ui32(v20) <= base.Ui32(v147) {
		v354 = v147
		goto L77
	} else {
		goto L79
	}
L79:
	;
	if base.Ui32(v147) < base.Ui32(v20) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v354 = v351 - v147 + v147
	goto L77
L81:
	;
	v335 = v147
	goto L84
L82:
	;
	v351 = v147
	goto L83
L83:
	;
	goto L80
L84:
	;
	v337 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))) = uint8(v337)
	v340 = v335 + int32(1)
	if base.Ui32(v340) < base.Ui32(v20) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v351 = v346
	goto L83
L86:
	;
	v342 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 1, 1))) = uint8(v342)
	v346 = v335 + int32(2)
	goto L88
L87:
	;
	v346 = v340
	goto L88
L88:
	;
	if base.Ui32(v346) < base.Ui32(v20) {
		v335 = v346
		goto L84
	} else {
		goto L89
	}
L89:
	;
	goto L85
}
func F_my_strnxfrm_utf16le_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306, v306__h uint64
	_, _ = v306, v306__h
	var v308, v308__h uint64
	_, _ = v308, v308__h
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v310, v310__h uint64
	_, _ = v310, v310__h
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	v9 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = l5 + l6
	v21 = l2 + l3
	if l3 == v9 {
		v95 = l4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v106 - l5
	if base.Ui32(v106) < base.Ui32(v20) {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v100 = v95
	v102 = l2
	v106 = l5
	v107 = v9
	goto L1
L3:
	;
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v95 = int32(0)
	goto L2
L5:
	;
	goto L6
L6:
	;
	v30 = l2
	v31 = l4
	v37 = l5
	v38 = v9
	goto L8
L7:
	;
	v100 = v31 - int32(1)
	v102 = v88
	v106 = v73
	v107 = v80
	goto L1
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v18+int32(12), v37, v20)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v100 = int32(0)
	v102 = v88
	v106 = v73
	v107 = v80
	goto L1
L10:
	;
	return
L11:
	;
	if v46 <= int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v100 = v31
	v102 = v30
	v106 = v37
	v107 = v38
	goto L1
L13:
	;
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if base.Ui32(int32(65535)) < base.Ui32(v51) {
		v68 = int32(65533)
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v68
	v71 = int32(base.Ui32(v68) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v71)
	v73 = v37 + v46
	v74 = int32(2)
	if v21-v30 < v74 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v51)>>(uint(int32(6))%32))&int32(67108860))), 18127264, 4)))
	if v58 == int32(0) {
		v68 = v51
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v51&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v68 = v66
	goto L15
L18:
	;
	v79 = v74
	goto L20
L19:
	;
	v79 = int32(0)
	goto L20
L20:
	;
	v80 = v79 | v38
	v82 = v30 + int32(1)
	if base.Ui32(v82) < base.Ui32(v21) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))) = uint8(v84)
	v88 = v30 + int32(2)
	goto L23
L22:
	;
	v88 = v82
	goto L23
L23:
	;
	if base.Ui32(v21) <= base.Ui32(v88) {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v91 = v31 - int32(1)
	if v91 != 0 {
		v30 = v88
		v31 = v91
		v37 = v73
		v38 = v80
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L9
L26:
	;
	v116 = int32(2)
	goto L28
L27:
	;
	v116 = int32(0)
	goto L28
L28:
	;
	v117 = v116 | v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v117
	if l7&int32(64) == int32(0) {
		v179 = v102
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v186 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L45
	} else {
		goto L46
	}
L30:
	;
	if v100 == int32(0) {
		v179 = v102
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v126 = v18 + int32(4)
	if base.Ui32(v21) <= base.Ui32(v102) {
		v163 = v102
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v174 | v117
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v179 = v102 + v177
	goto L29
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v163 - v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = base.B2i32(base.Ui32(v21-v102) < base.Ui32(v100<<(uint(int32(1))%32)))
	goto L32
L34:
	;
	if v100 == int32(0) {
		v163 = v102
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v141 = v102
	v142 = v100 - int32(1)
	goto L36
L36:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v144)
	v147 = v141 + int32(1)
	if base.Ui32(v147) < base.Ui32(v21) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v163 = v153
	goto L33
L38:
	;
	v149 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 1, 1))) = uint8(v149)
	v153 = v141 + int32(2)
	goto L40
L39:
	;
	v153 = v147
	goto L40
L40:
	;
	if base.Ui32(v21) <= base.Ui32(v153) {
		v163 = v153
		goto L33
	} else {
		goto L41
	}
L41:
	;
	if v142 != int32(0) {
		v141 = v153
		v142 = v142 - int32(1)
		goto L36
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	if l7&int32(128) == int32(0) {
		v386 = v179
		goto L86
	} else {
		goto L87
	}
L44:
	;
	goto L43
L45:
	;
	if v186 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	if v186 == int32(0) {
		goto L44
	} else {
		goto L67
	}
L48:
	;
	v190 = v179 - int32(1)
	if base.Ui32(v190) < base.Ui32(l2) {
		goto L44
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v179) <= base.Ui32(l2) {
		goto L44
	} else {
		goto L55
	}
L51:
	;
	v192 = l2
	v196 = v190
	goto L52
L52:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	v202 = int32(-1)
	v203 = v201 ^ v202
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))) = uint8(v203)
	v206 = v200 ^ v202
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v206)
	v208 = int32(1)
	v209 = v192 + v208
	v211 = v196 - v208
	if base.Ui32(v209) <= base.Ui32(v211) {
		v192 = v209
		v196 = v211
		goto L52
	} else {
		goto L54
	}
L53:
	;
	goto L44
L54:
	;
	goto L53
L55:
	;
	v214 = v179 - l2
	if base.Ui32(v214) < base.Ui32(int32(16)) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v250 = v242
	goto L64
L57:
	;
	v242 = l2
	goto L56
L58:
	;
	goto L59
L59:
	;
	v218 = v214 & int32(-16)
	v220 = l2
	v222 = v218
	goto L60
L60:
	;
	v228 = int32(0)
	base.Simd_p_fx3(m, v220)
	v233 = int32(16)
	v236 = v222 - v233
	if v236 != 0 {
		v220 = v220 + v233
		v222 = v236
		goto L60
	} else {
		goto L62
	}
L61:
	;
	if v214 == v218 {
		goto L44
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	v242 = l2 + v218
	goto L56
L64:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	v256 = v254 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v256)
	v259 = v250 + int32(1)
	if v259 != v179 {
		v250 = v259
		goto L64
	} else {
		goto L66
	}
L65:
	;
	goto L44
L66:
	;
	goto L65
L67:
	;
	v264 = v179 - int32(1)
	if base.Ui32(v264) <= base.Ui32(l2) {
		goto L44
	} else {
		goto L68
	}
L68:
	;
	v269 = v179 - int32(2)
	v271 = l2 + int32(1)
	if base.Ui32(v271) < base.Ui32(v269) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v333 = v325
	v336 = v328
	goto L83
L70:
	;
	v273 = v269
	goto L72
L71:
	;
	v273 = v271
	goto L72
L72:
	;
	v274 = l2 ^ int32(-1) + v273
	v276 = base.B2i32(v274 != int32(0))
	v278 = int32(1)
	v280 = int32(base.Ui32(v274-v276)>>(uint(v278)%32)) + v276
	v282 = v280 + v278
	if base.Ui32(v282) < base.Ui32(int32(32)) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v325 = l2
	v328 = v264
	goto L69
L74:
	;
	goto L75
L75:
	;
	if base.Ui32(v179) <= base.Ui32(l2) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v294 = v282 & int32(-16)
	v297 = l2
	v299 = v179 - int32(16)
	v300 = v294
	goto L79
L77:
	;
	if base.Ui32(v271+v280) <= base.Ui32(v179+(v280^int32(-1))) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v325 = l2
	v328 = v264
	goto L69
L79:
	;
	v305 = int32(0)
	v309, v309__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v299, v297, v309, v309__h)
	v317 = int32(16)
	v322 = v300 - v317
	if v322 != 0 {
		v297 = v297 + v317
		v299 = v299 - v317
		v300 = v322
		goto L79
	} else {
		goto L81
	}
L80:
	;
	if v282 == v294 {
		goto L44
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	v325 = l2 + v294
	v328 = v264 - v294
	goto L69
L83:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))) = uint8(v341)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))) = uint8(v340)
	v344 = int32(1)
	v345 = v333 + v344
	v347 = v336 - v344
	if base.Ui32(v345) < base.Ui32(v347) {
		v333 = v345
		v336 = v347
		goto L83
	} else {
		goto L85
	}
L84:
	;
	goto L44
L85:
	;
	goto L84
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v386 - l2
	m.G0 = v18 + int32(16)
	return
L87:
	;
	if base.Ui32(v21) <= base.Ui32(v179) {
		v386 = v179
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if base.Ui32(v179) < base.Ui32(v21) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v386 = v383 - v179 + v179
	goto L86
L90:
	;
	v367 = v179
	goto L93
L91:
	;
	v383 = v179
	goto L92
L92:
	;
	goto L89
L93:
	;
	v369 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))) = uint8(v369)
	v372 = v367 + int32(1)
	if base.Ui32(v372) < base.Ui32(v21) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v383 = v378
	goto L92
L95:
	;
	v374 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 1, 1))) = uint8(v374)
	v378 = v367 + int32(2)
	goto L97
L96:
	;
	v378 = v372
	goto L97
L97:
	;
	if base.Ui32(v378) < base.Ui32(v21) {
		v367 = v378
		goto L93
	} else {
		goto L98
	}
L98:
	;
	goto L94
}
