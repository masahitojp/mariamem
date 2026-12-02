package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___pthread_mutex_lock(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v618 int32
	_ = v618
	var v626 int32
	_ = v626
	v2 = int32(0)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v8&int32(15) == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v626
L2:
	;
	v13 = int32(0)
	v17 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v13, int32(10))
	if v17 == v13 {
		v626 = v13
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v20&int32(15) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L4
L6:
	;
	v626 = v618
	goto L1
L7:
	;
	v618 = v606
	goto L6
L8:
	;
	v25 = int32(0)
	v28 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v25, int32(10))
	if v28 == v25 {
		v606 = v2
		goto L7
	} else {
		goto L11
	}
L9:
	;
	v32 = v20
	goto L10
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v39&int32(15) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = v31
	goto L10
L12:
	;
	if v180 != int32(10) {
		v606 = v180
		goto L7
	} else {
		goto L59
	}
L13:
	;
	v45 = int32(10)
	v47 = base.AtomicRmwCmpxchg32(m, l0, int32(4), int32(0), v45)
	v180 = v47 & v45
	goto L12
L14:
	;
	goto L15
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v53 = v51 & int32(1073741823)
	v54 = m.G1
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(4))), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4)))
	if v53 != v58 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v180 = v173
	goto L12
L17:
	;
	v173 = v167
	goto L16
L18:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v143
	v146 = v57 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v146
	v149 = l0 + int32(16)
	if v143 != v146 {
		goto L55
	} else {
		goto L56
	}
L19:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v130 == int32(0) {
		v140 = v127
		goto L18
	} else {
		goto L51
	}
L20:
	;
	v83 = int32(56)
	if v53 == int32(1073741822) {
		v167 = v83
		goto L17
	} else {
		goto L27
	}
L21:
	;
	if v50&int32(8) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v50&int32(3) != int32(1) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if int32(0) <= v64 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v127 = v51 & int32(1073741824)
	goto L19
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v76) {
		v167 = int32(6)
		goto L17
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v76 + int32(1)
	v173 = int32(0)
	goto L16
L27:
	;
	if v53 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v50&int32(128) != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	if v51 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v173 = int32(10)
	goto L16
L32:
	;
	if v50&int32(4) != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 76, 4)))
	if v95 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v108 = v58
	goto L36
L36:
	;
	v113 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v51, v108|v51&int32(1073741824))
	if v51 != v113 {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 76, 4))) = int32(-12)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4))) = l0 + int32(16)
	if v100 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v106 = v58 | int32(-2147483648)
	goto L42
L41:
	;
	v106 = v58
	goto L42
L42:
	;
	v108 = v106
	goto L36
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4))) = int32(0)
	v117 = int32(12)
	if v50&v117 == v117 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if v50&int32(8) == int32(0) {
		v140 = v51
		goto L18
	} else {
		goto L50
	}
L46:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v121 != 0 {
		v167 = v83
		goto L17
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v173 = int32(10)
	goto L16
L49:
	;
	goto L48
L50:
	;
	v127 = v51
	goto L19
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4))) = int32(0)
	if v50&int32(4) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v139 = int32(56)
	goto L54
L53:
	;
	v139 = int32(10)
	goto L54
L54:
	;
	v173 = v139
	goto L16
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143-int32(4))), 0, 4))) = v149
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 72, 4))) = v149
	v155 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 80, 4))) = v155
	if v140 == v155 {
		v167 = v155
		goto L17
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v167 = int32(62)
	goto L17
L59:
	;
	v184 = l0 + int32(4)
	v187 = int32(-100)
	goto L60
L60:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	if v193 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v206 = m.G1
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v213&int32(15) == int32(0) {
		goto L69
	} else {
		goto L70
	}
L62:
	;
	goto L61
L63:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v196 != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v197 = base.AtomicFence(m)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	if v198 == int32(0) {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v201 != 0 {
		goto L62
	} else {
		goto L66
	}
L66:
	;
	v202 = base.AtomicFence(m)
	v204 = v187 + int32(2)
	if v204 != 0 {
		v187 = v204
		goto L60
	} else {
		goto L67
	}
L67:
	;
	goto L62
L68:
	;
	if v354 != int32(10) {
		v606 = v354
		goto L7
	} else {
		goto L115
	}
L69:
	;
	v219 = int32(10)
	v221 = base.AtomicRmwCmpxchg32(m, l0, int32(4), int32(0), v219)
	v354 = v221 & v219
	goto L68
L70:
	;
	goto L71
L71:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v227 = v225 & int32(1073741823)
	v228 = m.G1
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(4))), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4)))
	if v227 != v232 {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	v354 = v347
	goto L68
L73:
	;
	v347 = v341
	goto L72
L74:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v317
	v320 = v231 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v320
	v323 = l0 + int32(16)
	if v317 != v320 {
		goto L111
	} else {
		goto L112
	}
L75:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v304 == int32(0) {
		v314 = v301
		goto L74
	} else {
		goto L107
	}
L76:
	;
	v257 = int32(56)
	if v227 == int32(1073741822) {
		v341 = v257
		goto L73
	} else {
		goto L83
	}
L77:
	;
	if v224&int32(8) == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	if v224&int32(3) != int32(1) {
		goto L76
	} else {
		goto L81
	}
L79:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if int32(0) <= v238 {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v301 = v225 & int32(1073741824)
	goto L75
L81:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v250) {
		v341 = int32(6)
		goto L73
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v250 + int32(1)
	v347 = int32(0)
	goto L72
L83:
	;
	if v227 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v224&int32(128) != 0 {
		goto L90
	} else {
		goto L91
	}
L85:
	;
	if v225 == int32(0) {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v347 = int32(10)
	goto L72
L88:
	;
	if v224&int32(4) != 0 {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 76, 4)))
	if v269 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v282 = v232
	goto L92
L92:
	;
	v287 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v225, v282|v225&int32(1073741824))
	if v225 != v287 {
		goto L99
	} else {
		goto L100
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 76, 4))) = int32(-12)
	goto L95
L94:
	;
	goto L95
L95:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 80, 4))) = l0 + int32(16)
	if v274 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v280 = v232 | int32(-2147483648)
	goto L98
L97:
	;
	v280 = v232
	goto L98
L98:
	;
	v282 = v280
	goto L92
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 80, 4))) = int32(0)
	v291 = int32(12)
	if v224&v291 == v291 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L101
L101:
	;
	if v224&int32(8) == int32(0) {
		v314 = v225
		goto L74
	} else {
		goto L106
	}
L102:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v295 != 0 {
		v341 = v257
		goto L73
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v347 = int32(10)
	goto L72
L105:
	;
	goto L104
L106:
	;
	v301 = v225
	goto L75
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 80, 4))) = int32(0)
	if v224&int32(4) != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v313 = int32(56)
	goto L110
L109:
	;
	v313 = int32(10)
	goto L110
L110:
	;
	v347 = v313
	goto L72
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317-int32(4))), 0, 4))) = v323
	goto L113
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4))) = v323
	v329 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 80, 4))) = v329
	if v314 == v329 {
		v341 = v329
		goto L73
	} else {
		goto L114
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v341 = int32(62)
	goto L73
L115:
	;
	v357 = int32(4)
	goto L116
L116:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v376 = v374 & int32(1073741823)
	v377 = int32(0)
	if v376|base.B2i32(v374 != v377)&base.B2i32(v32&v357 == int32(0)) == v377 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v606 = v601
	goto L7
L118:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v460&int32(15) == int32(0) {
		goto L139
	} else {
		goto L140
	}
L119:
	;
	if v32&int32(3) != int32(2) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	goto L123
L121:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v357)), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 20, 4)))
	if v376 != v384 {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v618 = int32(16)
	goto L6
L123:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v398 = base.AtomicRmwCmpxchg32(m, l0, int32(8), v394, v394+int32(1))
	if v394 != v398 {
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v401 = v374 | int32(-2147483648)
	v402 = int32(0)
	v403 = base.AtomicRmwCmpxchg32(m, v184, v402, v374, v401)
	v405 = m.G0
	v407 = v405 - int32(32)
	m.G0 = v407
	F___pthread_setcancelstate(m, int32(1), v407+int32(12))
	mBase = m.M
	v415 = F___wasilibc_futex_wait_wasix(m, v184, v401, int64(-1))
	mBase = m.M
	v416 = v402 - v415
	if v415&int32(-17) == int32(-27) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	goto L124
L126:
	;
	goto L133
L127:
	;
	v422 = v416
	goto L129
L128:
	;
	v422 = v402
	goto L129
L129:
	;
	if v415 != int32(-73) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v425 = v422
	goto L132
L131:
	;
	v425 = v416
	goto L132
L132:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 12, 4)))
	F___pthread_setcancelstate(m, v426, int32(0))
	mBase = m.M
	m.G0 = v407 + int32(32)
	goto L126
L133:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v443 = base.AtomicRmwCmpxchg32(m, l0, int32(8), v439, v439-int32(1))
	if v439 != v443 {
		goto L133
	} else {
		goto L135
	}
L134:
	;
	if v425 == int32(27) {
		goto L118
	} else {
		goto L136
	}
L135:
	;
	goto L134
L136:
	;
	if v425 != 0 {
		v606 = v425
		goto L7
	} else {
		goto L137
	}
L137:
	;
	goto L118
L138:
	;
	if v601 == int32(10) {
		goto L116
	} else {
		goto L185
	}
L139:
	;
	v466 = int32(10)
	v468 = base.AtomicRmwCmpxchg32(m, l0, int32(4), int32(0), v466)
	v601 = v468 & v466
	goto L138
L140:
	;
	goto L141
L141:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v474 = v472 & int32(1073741823)
	v475 = m.G1
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(4))), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 20, 4)))
	if v474 != v479 {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	v601 = v594
	goto L138
L143:
	;
	v594 = v588
	goto L142
L144:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v564
	v567 = v478 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v567
	v570 = l0 + int32(16)
	if v564 != v567 {
		goto L181
	} else {
		goto L182
	}
L145:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v551 == int32(0) {
		v561 = v548
		goto L144
	} else {
		goto L177
	}
L146:
	;
	v504 = int32(56)
	if v474 == int32(1073741822) {
		v588 = v504
		goto L143
	} else {
		goto L153
	}
L147:
	;
	if v471&int32(8) == int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	if v471&int32(3) != int32(1) {
		goto L146
	} else {
		goto L151
	}
L149:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if int32(0) <= v485 {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v548 = v472 & int32(1073741824)
	goto L145
L151:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v497) {
		v588 = int32(6)
		goto L143
	} else {
		goto L152
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v497 + int32(1)
	v594 = int32(0)
	goto L142
L153:
	;
	if v474 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v471&int32(128) != 0 {
		goto L160
	} else {
		goto L161
	}
L155:
	;
	if v472 == int32(0) {
		goto L154
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v594 = int32(10)
	goto L142
L158:
	;
	if v471&int32(4) != 0 {
		goto L154
	} else {
		goto L159
	}
L159:
	;
	goto L157
L160:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 76, 4)))
	if v516 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v529 = v479
	goto L162
L162:
	;
	v534 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v472, v529|v472&int32(1073741824))
	if v472 != v534 {
		goto L169
	} else {
		goto L170
	}
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 76, 4))) = int32(-12)
	goto L165
L164:
	;
	goto L165
L165:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 80, 4))) = l0 + int32(16)
	if v521 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v527 = v479 | int32(-2147483648)
	goto L168
L167:
	;
	v527 = v479
	goto L168
L168:
	;
	v529 = v527
	goto L162
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 80, 4))) = int32(0)
	v538 = int32(12)
	if v471&v538 == v538 {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	goto L171
L171:
	;
	if v471&int32(8) == int32(0) {
		v561 = v472
		goto L144
	} else {
		goto L176
	}
L172:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v542 != 0 {
		v588 = v504
		goto L143
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v594 = int32(10)
	goto L142
L175:
	;
	goto L174
L176:
	;
	v548 = v472
	goto L145
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 80, 4))) = int32(0)
	if v471&int32(4) != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v560 = int32(56)
	goto L180
L179:
	;
	v560 = int32(10)
	goto L180
L180:
	;
	v594 = v560
	goto L142
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564-int32(4))), 0, 4))) = v570
	goto L183
L182:
	;
	goto L183
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 72, 4))) = v570
	v576 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 80, 4))) = v576
	if v561 == v576 {
		v588 = v576
		goto L143
	} else {
		goto L184
	}
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v588 = int32(62)
	goto L143
L185:
	;
	goto L117
}
func F___pthread_mutex_trylock(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v8&int32(15) == int32(0) {
		v14 = int32(10)
		v16 = base.AtomicRmwCmpxchg32(m, l0, int32(4), int32(0), v14)
		return v16 & v14
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23 = v21 & int32(1073741823)
		v24 = m.G1
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(4))), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
		if v23 != v28 {
			v53 = int32(56)
			if v23 == int32(1073741822) {
				v137 = v53
				v143 = v137
			} else {
				if v23 == int32(0) {
					if v21 == int32(0) {
						if v20&int32(128) != 0 {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
							if v65 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(-12)
							} else {
							}
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = l0 + int32(16)
							if v70 != 0 {
								v76 = v28 | int32(-2147483648)
							} else {
								v76 = v28
							}
							v78 = v76
						} else {
							v78 = v28
						}
						v83 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v21, v78|v21&int32(1073741824))
						if v21 != v83 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
							v87 = int32(12)
							if v20&v87 == v87 {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v91 != 0 {
									v137 = v53
									v143 = v137
								} else {
									v143 = int32(10)
								}
							} else {
								v143 = int32(10)
							}
						} else {
							if v20&int32(8) == int32(0) {
								v110 = v21
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
								v116 = v27 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
								v119 = l0 + int32(16)
								if v113 != v116 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
								v125 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
								if v110 == v125 {
									v137 = v125
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
									v137 = int32(62)
								}
								v143 = v137
							} else {
								v97 = v21
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v100 == int32(0) {
									v110 = v97
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
									v116 = v27 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
									v119 = l0 + int32(16)
									if v113 != v116 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
									v125 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
									if v110 == v125 {
										v137 = v125
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
										v137 = int32(62)
									}
									v143 = v137
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
									if v20&int32(4) != 0 {
										v109 = int32(56)
									} else {
										v109 = int32(10)
									}
									v143 = v109
								}
							}
						}
					} else {
						if v20&int32(4) != 0 {
							if v20&int32(128) != 0 {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
								if v65 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(-12)
								} else {
								}
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = l0 + int32(16)
								if v70 != 0 {
									v76 = v28 | int32(-2147483648)
								} else {
									v76 = v28
								}
								v78 = v76
							} else {
								v78 = v28
							}
							v83 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v21, v78|v21&int32(1073741824))
							if v21 != v83 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
								v87 = int32(12)
								if v20&v87 == v87 {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v91 != 0 {
										v137 = v53
										v143 = v137
									} else {
										v143 = int32(10)
									}
								} else {
									v143 = int32(10)
								}
							} else {
								if v20&int32(8) == int32(0) {
									v110 = v21
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
									v116 = v27 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
									v119 = l0 + int32(16)
									if v113 != v116 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
									v125 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
									if v110 == v125 {
										v137 = v125
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
										v137 = int32(62)
									}
									v143 = v137
								} else {
									v97 = v21
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v100 == int32(0) {
										v110 = v97
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
										v116 = v27 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
										v119 = l0 + int32(16)
										if v113 != v116 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
										v125 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
										if v110 == v125 {
											v137 = v125
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
											v137 = int32(62)
										}
										v143 = v137
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
										if v20&int32(4) != 0 {
											v109 = int32(56)
										} else {
											v109 = int32(10)
										}
										v143 = v109
									}
								}
							}
						} else {
							v143 = int32(10)
						}
					}
				} else {
					v143 = int32(10)
				}
			}
		} else {
			if v20&int32(8) == int32(0) {
				if v20&int32(3) != int32(1) {
					v53 = int32(56)
					if v23 == int32(1073741822) {
						v137 = v53
						v143 = v137
					} else {
						if v23 == int32(0) {
							if v21 == int32(0) {
								if v20&int32(128) != 0 {
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
									if v65 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(-12)
									} else {
									}
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = l0 + int32(16)
									if v70 != 0 {
										v76 = v28 | int32(-2147483648)
									} else {
										v76 = v28
									}
									v78 = v76
								} else {
									v78 = v28
								}
								v83 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v21, v78|v21&int32(1073741824))
								if v21 != v83 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
									v87 = int32(12)
									if v20&v87 == v87 {
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v91 != 0 {
											v137 = v53
											v143 = v137
										} else {
											v143 = int32(10)
										}
									} else {
										v143 = int32(10)
									}
								} else {
									if v20&int32(8) == int32(0) {
										v110 = v21
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
										v116 = v27 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
										v119 = l0 + int32(16)
										if v113 != v116 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
										v125 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
										if v110 == v125 {
											v137 = v125
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
											v137 = int32(62)
										}
										v143 = v137
									} else {
										v97 = v21
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v100 == int32(0) {
											v110 = v97
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
											v116 = v27 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
											v119 = l0 + int32(16)
											if v113 != v116 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
											v125 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
											if v110 == v125 {
												v137 = v125
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v137 = int32(62)
											}
											v143 = v137
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
											if v20&int32(4) != 0 {
												v109 = int32(56)
											} else {
												v109 = int32(10)
											}
											v143 = v109
										}
									}
								}
							} else {
								if v20&int32(4) != 0 {
									if v20&int32(128) != 0 {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
										if v65 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(-12)
										} else {
										}
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = l0 + int32(16)
										if v70 != 0 {
											v76 = v28 | int32(-2147483648)
										} else {
											v76 = v28
										}
										v78 = v76
									} else {
										v78 = v28
									}
									v83 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v21, v78|v21&int32(1073741824))
									if v21 != v83 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
										v87 = int32(12)
										if v20&v87 == v87 {
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v91 != 0 {
												v137 = v53
												v143 = v137
											} else {
												v143 = int32(10)
											}
										} else {
											v143 = int32(10)
										}
									} else {
										if v20&int32(8) == int32(0) {
											v110 = v21
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
											v116 = v27 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
											v119 = l0 + int32(16)
											if v113 != v116 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
											v125 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
											if v110 == v125 {
												v137 = v125
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v137 = int32(62)
											}
											v143 = v137
										} else {
											v97 = v21
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v100 == int32(0) {
												v110 = v97
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
												v116 = v27 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
												v119 = l0 + int32(16)
												if v113 != v116 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
												v125 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
												if v110 == v125 {
													v137 = v125
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
													v137 = int32(62)
												}
												v143 = v137
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
												if v20&int32(4) != 0 {
													v109 = int32(56)
												} else {
													v109 = int32(10)
												}
												v143 = v109
											}
										}
									}
								} else {
									v143 = int32(10)
								}
							}
						} else {
							v143 = int32(10)
						}
					}
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(int32(2147483646)) < base.Ui32(v46) {
						v137 = int32(6)
						v143 = v137
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v46 + int32(1)
						v143 = int32(0)
					}
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if int32(0) <= v34 {
					if v20&int32(3) != int32(1) {
						v53 = int32(56)
						if v23 == int32(1073741822) {
							v137 = v53
							v143 = v137
						} else {
							if v23 == int32(0) {
								if v21 == int32(0) {
									if v20&int32(128) != 0 {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
										if v65 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(-12)
										} else {
										}
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = l0 + int32(16)
										if v70 != 0 {
											v76 = v28 | int32(-2147483648)
										} else {
											v76 = v28
										}
										v78 = v76
									} else {
										v78 = v28
									}
									v83 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v21, v78|v21&int32(1073741824))
									if v21 != v83 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
										v87 = int32(12)
										if v20&v87 == v87 {
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v91 != 0 {
												v137 = v53
												v143 = v137
											} else {
												v143 = int32(10)
											}
										} else {
											v143 = int32(10)
										}
									} else {
										if v20&int32(8) == int32(0) {
											v110 = v21
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
											v116 = v27 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
											v119 = l0 + int32(16)
											if v113 != v116 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
											v125 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
											if v110 == v125 {
												v137 = v125
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v137 = int32(62)
											}
											v143 = v137
										} else {
											v97 = v21
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v100 == int32(0) {
												v110 = v97
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
												v116 = v27 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
												v119 = l0 + int32(16)
												if v113 != v116 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
												v125 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
												if v110 == v125 {
													v137 = v125
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
													v137 = int32(62)
												}
												v143 = v137
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
												if v20&int32(4) != 0 {
													v109 = int32(56)
												} else {
													v109 = int32(10)
												}
												v143 = v109
											}
										}
									}
								} else {
									if v20&int32(4) != 0 {
										if v20&int32(128) != 0 {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4)))
											if v65 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = int32(-12)
											} else {
											}
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = l0 + int32(16)
											if v70 != 0 {
												v76 = v28 | int32(-2147483648)
											} else {
												v76 = v28
											}
											v78 = v76
										} else {
											v78 = v28
										}
										v83 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v21, v78|v21&int32(1073741824))
										if v21 != v83 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
											v87 = int32(12)
											if v20&v87 == v87 {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v91 != 0 {
													v137 = v53
													v143 = v137
												} else {
													v143 = int32(10)
												}
											} else {
												v143 = int32(10)
											}
										} else {
											if v20&int32(8) == int32(0) {
												v110 = v21
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
												v116 = v27 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
												v119 = l0 + int32(16)
												if v113 != v116 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
												v125 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
												if v110 == v125 {
													v137 = v125
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
													v137 = int32(62)
												}
												v143 = v137
											} else {
												v97 = v21
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v100 == int32(0) {
													v110 = v97
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
													v116 = v27 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
													v119 = l0 + int32(16)
													if v113 != v116 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
													v125 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
													if v110 == v125 {
														v137 = v125
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
														v137 = int32(62)
													}
													v143 = v137
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
													if v20&int32(4) != 0 {
														v109 = int32(56)
													} else {
														v109 = int32(10)
													}
													v143 = v109
												}
											}
										}
									} else {
										v143 = int32(10)
									}
								}
							} else {
								v143 = int32(10)
							}
						}
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v46) {
							v137 = int32(6)
							v143 = v137
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v46 + int32(1)
							v143 = int32(0)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
					v97 = v21 & int32(1073741824)
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v100 == int32(0) {
						v110 = v97
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v113
						v116 = v27 + int32(72)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v116
						v119 = l0 + int32(16)
						if v113 != v116 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 4))) = v119
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v119
						v125 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v125
						if v110 == v125 {
							v137 = v125
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
							v137 = int32(62)
						}
						v143 = v137
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(0)
						if v20&int32(4) != 0 {
							v109 = int32(56)
						} else {
							v109 = int32(10)
						}
						v143 = v109
					}
				}
			}
		}
		return v143
	}
}
func F_pthread_cond_signal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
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
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = int32(1)
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v7
	v18 = int32(32)
	v19 = l0 + v18
	v23 = base.AtomicRmwCmpxchg32(m, l0, v18, v7, v6)
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v168 != 0 {
		goto L50
	} else {
		goto L51
	}
L4:
	;
	return int32(0)
L5:
	;
	v27 = base.AtomicRmwCmpxchg32(m, v19, int32(0), int32(1), int32(2))
	goto L8
L6:
	;
	goto L7
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	goto L12
L8:
	;
	v35 = int32(0)
	v36 = int32(2)
	F___wait(m, v19, v35, v36)
	mBase = m.M
	v41 = base.AtomicRmwCmpxchg32(m, v19, v35, v35, v36)
	if v41 != 0 {
		goto L8
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	goto L9
L11:
	;
	if v90 != 0 {
		goto L26
	} else {
		goto L27
	}
L12:
	;
	if v49 == int32(0) {
		v86 = v49
		v89 = v7
		v90 = base.B2i32(v49 != int32(0))
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v57 = v6
	v58 = v49
	v61 = v7
	goto L14
L14:
	;
	v66 = base.AtomicRmwCmpxchg32(m, v58, int32(8), int32(0), int32(1))
	if v66 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v86 = v79
	v89 = v78
	v90 = v81
	goto L11
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v80 = int32(0)
	v81 = base.B2i32(v79 != v80)
	if v77 == v80 {
		v86 = v79
		v89 = v78
		v90 = v81
		goto L11
	} else {
		goto L23
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))) = v14 + int32(12)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v70 + int32(1)
	v77 = v57
	v78 = v61
	goto L16
L18:
	;
	goto L19
L19:
	;
	if v61 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v74 = v61
	goto L22
L21:
	;
	v74 = v58
	goto L22
L22:
	;
	v77 = v57 - int32(1)
	v78 = v74
	goto L16
L23:
	;
	if v79 != 0 {
		v57 = v77
		v58 = v79
		v61 = v78
		goto L14
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v86
	goto L32
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	if v91 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L25
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = int32(0)
	goto L31
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = int32(0)
	goto L25
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v108 = int32(0)
	v110 = base.AtomicRmwCmpxchg32(m, v19, v108, v107, v108)
	if v107 != v110 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	if v107 == int32(2) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L33
L35:
	;
	F___wasilibc_futex_wake_wasix(m, v19, int32(1))
	mBase = m.M
	goto L37
L36:
	;
	goto L37
L37:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v116 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v120 = v116
	goto L41
L39:
	;
	goto L40
L40:
	;
	if v89 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	F___wait(m, v14+int32(12), int32(0), v120)
	mBase = m.M
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v128 != 0 {
		v120 = v128
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	goto L42
L44:
	;
	m.G0 = v14 + int32(16)
	goto L4
L45:
	;
	v139 = v89 + int32(12)
	goto L46
L46:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v148 = int32(0)
	v150 = base.AtomicRmwCmpxchg32(m, v139, v148, v147, v148)
	if v147 != v150 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v147 != int32(2) {
		goto L44
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v139, int32(1))
	mBase = m.M
	goto L44
L50:
	;
	v170 = l0 + int32(8)
	goto L53
L51:
	;
	goto L52
L52:
	;
	return int32(0)
L53:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v177 = base.AtomicRmwCmpxchg32(m, v170, int32(0), v173, v173+int32(1))
	if v173 != v177 {
		goto L53
	} else {
		goto L55
	}
L54:
	;
	F___wasilibc_futex_wake_wasix(m, v170, int32(1))
	mBase = m.M
	goto L52
L55:
	;
	goto L54
}
func F_pthread_mutex_destroy(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if int32(128) < v4 {
		v7 = int32(28)
	} else {
		v7 = int32(0)
	}
	return v7
}
func F_pthread_rwlock_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	v6 = m.G0
	v8 = v6 - int32(32)
	v9 = int32(8)
	v10 = v8 + v9
	v11 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v11
	v13 = int32(16)
	v14 = v8 + v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v11
	v17 = int32(24)
	v18 = v8 + v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v11
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v23
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v9)), 0, 8))) = v27
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v13)), 0, 8))) = v31
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v17)), 0, 8))) = v35
	return int32(0)
}
