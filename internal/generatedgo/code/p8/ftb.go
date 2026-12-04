package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ftb_climb_the_tree_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v41 float32
	_ = v41
	var v47 int32
	_ = v47
	var v50 float32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 float32
	_ = v82
	var v85 float32
	_ = v85
	var v88 float32
	_ = v88
	var v89 float32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v414 float32
	_ = v414
	var v417 float32
	_ = v417
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 float32
	_ = v431
	var v439 float32
	_ = v439
	var v440 int32
	_ = v440
	var v447 int32
	_ = v447
	var v471 int32
	_ = v471
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v19 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = int32(18544272)
	goto L3
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1120, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v19*int32(116))), 80, 4)))
	v30 = v29
	goto L3
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v31 == int32(0) {
		v471 = v4
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v17 + int32(48)
	return v471
L5:
	;
	v37 = base.B2i32(l2 != int32(0)) << (uint(int32(3)) % 32)
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v37)), 8, 8)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v41 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v47 = v31
	v50 = v41
	v51 = v40
	goto L6
L6:
	;
	v58 = int32(0)
	if l2 == v58 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v471 = v4
	goto L4
L8:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 60, 4)))
	v62 = v61
	goto L10
L9:
	;
	v62 = v58
	goto L10
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4)))
	v64 = v47 + v37
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 8)))
	if v39 != v65 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L7
L12:
	;
	v75 = v63 - v62
	if v51&int32(2) != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(8))), 0, 8))) = v39
	goto L12
L14:
	;
	goto L15
L15:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 4)))
	if v74 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v447 != 0 {
		v47 = v447
		v50 = v439
		v51 = v440
		goto L6
	} else {
		goto L122
	}
L18:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4)))
	v80 = v78 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4))) = v80
	v82 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 4)))
	v85 = base.F32_add(v82, base.F32_div(v50, base.F32_convert_i32_u(v63)))
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 4))) = v85
	if v75 != v80 {
		v471 = v4
		goto L4
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v51&int32(4) != 0 {
		goto L112
	} else {
		goto L113
	}
L21:
	;
	v88 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
	v89 = base.F32_mul(v85, v88)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if l2 == int32(0) {
		v439 = v89
		v440 = v90
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 40, 4)))
	if v93 == int32(0) {
		v439 = v89
		v440 = v90
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v96
	v98 = int32(0)
	base.Simd_p_fx0(m, l2, v17)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v105 == v98 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v179 == int32(0) {
		v471 = v4
		goto L4
	} else {
		goto L44
	}
L25:
	;
	v179 = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v105 - int32(1)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v112 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v112 - int32(24)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(3))), 0, 1))))
	if v119 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v179 = int32(1)
	goto L24
L31:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(20))), 0, 4)))
	v136 = v116 + v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v136
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(10))), 0, 2))))
	if v140&int32(8) != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(16))), 0, 4)))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v124)), 0, 1))))
	if v126&v119 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(0)
	v179 = int32(1)
	goto L24
L34:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(2))), 0, 1))))
	if v145 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	if v140&int32(32) != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v145 + v136
	v179 = int32(1)
	goto L24
L38:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v150 = v148
	goto L37
L39:
	;
	goto L40
L40:
	;
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))))
	v150 = v149
	goto L37
L41:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(2))), 0, 1))))
	v160 = F__mi_calc_blob_length(m, v159, v136)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 22, 1))))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v164)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v166
	v179 = int32(1)
	goto L24
L42:
	;
	goto L43
L43:
	;
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(8))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v171
	goto L30
L44:
	;
	goto L45
L45:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if v196 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v327 == int32(0) {
		v439 = v89
		v440 = v90
		goto L17
	} else {
		goto L111
	}
L47:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v202 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v278 = int32(1)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	v282 = F_maria_ftparser_call_initializer(m, v279, v280, v278)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L71
	} else {
		goto L72
	}
L50:
	;
	if v276 != 0 {
		goto L45
	} else {
		goto L70
	}
L51:
	;
	v276 = int32(0)
	goto L50
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v202 - int32(1)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v209 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v209 - int32(24)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(3))), 0, 1))))
	if v216 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	v276 = int32(1)
	goto L50
L57:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(20))), 0, 4)))
	v233 = v213 + v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v233
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(10))), 0, 2))))
	if v237&int32(8) != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(16))), 0, 4)))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v221)), 0, 1))))
	if v223&v216 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(0)
	v276 = int32(1)
	goto L50
L60:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(2))), 0, 1))))
	if v242 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	goto L62
L62:
	;
	if v237&int32(32) != 0 {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v242 + v233
	v276 = int32(1)
	goto L50
L64:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	v247 = v245
	goto L63
L65:
	;
	goto L66
L66:
	;
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 2))))
	v247 = v246
	goto L63
L67:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(2))), 0, 1))))
	v257 = F__mi_calc_blob_length(m, v256, v233)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v257
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 22, 1))))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+v261)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v263
	v276 = int32(1)
	goto L50
L68:
	;
	goto L69
L69:
	;
	v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(8))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v268
	goto L56
L70:
	;
	v471 = v4
	goto L4
L71:
	;
	return int32(0)
L72:
	;
	if v282 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v286
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v290
	v292 = int32(0)
	if v286 == v292 {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v327 = v278
	goto L75
L75:
	;
	v328 = int32(0)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v332 == v328 {
		goto L88
	} else {
		goto L89
	}
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4))) = int32(1412)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = int32(1413)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 12, 4))) = v17 + int32(24)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 28, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 24, 4))) = v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 20, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4))) = v314
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v321 = m.T0[v320].(func(*base.Module, int32) int32)(m, v282)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L71
	} else {
		goto L83
	}
L77:
	;
	v303 = int32(0)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v296 = v286
	v297 = v292
	goto L80
L80:
	;
	v299 = v297 + int32(1)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
	if v300 != 0 {
		v296 = v300
		v297 = v299
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v303 = v299
	goto L76
L82:
	;
	goto L81
L83:
	;
	if v321 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v471 = int32(1)
	goto L4
L85:
	;
	goto L86
L86:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
	v327 = base.B2i32(v324 == int32(0))
	goto L75
L87:
	;
	if v406 != 0 {
		goto L107
	} else {
		goto L108
	}
L88:
	;
	v406 = int32(0)
	goto L87
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v332 - int32(1)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v339 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v339 - int32(24)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(3))), 0, 1))))
	if v346 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L93
L93:
	;
	v406 = int32(1)
	goto L87
L94:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(20))), 0, 4)))
	v363 = v343 + v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v363
	v367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(10))), 0, 2))))
	if v367&int32(8) != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(16))), 0, 4)))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v351)), 0, 1))))
	if v353&v346 == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(0)
	v406 = int32(1)
	goto L87
L97:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(2))), 0, 1))))
	if v372 == int32(1) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	goto L99
L99:
	;
	if v367&int32(32) != 0 {
		goto L104
	} else {
		goto L105
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v372 + v363
	v406 = int32(1)
	goto L87
L101:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v377 = v375
	goto L100
L102:
	;
	goto L103
L103:
	;
	v376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 2))))
	v377 = v376
	goto L100
L104:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(2))), 0, 1))))
	v387 = F__mi_calc_blob_length(m, v386, v363)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v387
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 22, 1))))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v391)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v393
	v406 = int32(1)
	goto L87
L105:
	;
	goto L106
L106:
	;
	v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339-int32(8))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v398
	goto L93
L107:
	;
	v407 = v327
	goto L109
L108:
	;
	v407 = v328
	goto L109
L109:
	;
	if v407 != 0 {
		goto L45
	} else {
		goto L110
	}
L110:
	;
	goto L46
L111:
	;
	v471 = v4
	goto L4
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 4))) = int32(1)
	goto L11
L113:
	;
	goto L114
L114:
	;
	v414 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 4)))
	if v63 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v417 = base.F32_div(v50, float32(3))
	goto L117
L116:
	;
	v417 = v50
	goto L117
L117:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 4))) = base.F32_add(v414, v417)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4)))
	if v420 < v75 {
		goto L11
	} else {
		goto L118
	}
L118:
	;
	if v51&int32(8) != 0 {
		v430 = v51
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v431 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
	v439 = base.F32_mul(v417, v431)
	v440 = v430
	goto L17
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4))) = v420 + int32(1)
	if v420 != v75 {
		v430 = int32(8)
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v430 = v429
	goto L119
L122:
	;
	goto L11
}
