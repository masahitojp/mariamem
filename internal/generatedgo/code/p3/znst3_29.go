package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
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
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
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
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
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
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v321 int32
	_ = v321
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v356 int64
	_ = v356
	var v368 int32
	_ = v368
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v394 int64
	_ = v394
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v21 = int32(27462536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v21
	v25 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v21, int32(0), 4)))))
	if v25 != int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v18 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v18 + int32(12)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v18+int32(28), int32(6967))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	goto L7
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	if l1 == l2 {
		goto L83
	} else {
		goto L84
	}
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
	v43 = v41 - int32(1)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if base.Ui32((v44-v45)>>(uint(int32(2))%32)) <= base.Ui32(v43) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v337 = int32(m.ExcTag)
	v338 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v341 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v341 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L10:
	;
	goto L72
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v43<<(uint(int32(2))%32))), 0, 4)))
	if v53 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v57 = int32(27462592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v57
	v61 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v57, int32(0), 4)))))
	if v61 != int32(-1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v18 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v18 + int32(12)
	goto L16
L14:
	;
	goto L15
L15:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
	v79 = v77 - int32(1)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	if base.Ui32((v80-v81)>>(uint(int32(2))%32)) <= base.Ui32(v79) {
		goto L10
	} else {
		goto L20
	}
L16:
	;
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462592), v18+int32(28), int32(6967))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	goto L9
L19:
	;
	goto L17
L20:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v79<<(uint(int32(2))%32))), 0, 4)))
	if v89 == int32(0) {
		goto L10
	} else {
		goto L21
	}
L21:
	;
	goto L22
L22:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 20, 4)))
	m.T0[v95].(func(*base.Module, int32, int32))(m, v18+int32(12), v89)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v99 < int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L9
L25:
	;
	goto L23
L26:
	;
	v102 = v98
	goto L28
L27:
	;
	v102 = v99
	goto L28
L28:
	;
	if v102 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32, int32, int32) int32)(m, v53, l0, l2, l3)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L9
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	switch v113 - int32(43) {
	case 0, 2:
		goto L34
	default:
		v130 = l0
		goto L33
	}
L32:
	;
	v110 = l3 + (l2 - l0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v110
	v368 = v110
	goto L6
L33:
	;
	if l2-v130 < int32(2) {
		v166 = v130
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32) int32)(m, v53, base.I32_extend8_s(v113))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L9
	} else {
		goto L35
	}
L35:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v122 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v121 + v122
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v119)
	v130 = l0 + v122
	goto L33
L36:
	;
	if l2 == v166 {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v134 != int32(48) {
		v166 = v130
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 1, 1))))
	if v137|int32(32) != int32(120) {
		v166 = v130
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 28, 4)))
	v145 = m.T0[v144].(func(*base.Module, int32, int32) int32)(m, v53, int32(48))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L9
	} else {
		goto L40
	}
L40:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v147 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v145)
	v152 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 1, 1))))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32) int32)(m, v53, v152)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L9
	} else {
		goto L41
	}
L41:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v157 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v155)
	v166 = v130 + int32(2)
	goto L36
L42:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 16, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L9
	} else {
		goto L48
	}
L43:
	;
	v169 = l2 - int32(1)
	if base.Ui32(v169) <= base.Ui32(v166) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v177 = v166
	v178 = v169
	goto L45
L45:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v186)
	v190 = int32(1)
	v191 = v177 + v190
	v193 = v178 - v190
	if base.Ui32(v191) < base.Ui32(v193) {
		v177 = v191
		v178 = v193
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L42
L47:
	;
	goto L46
L48:
	;
	v214 = int32(0)
	v222 = v214
	v223 = v166
	v225 = v214
	goto L49
L49:
	;
	if base.Ui32(l2) <= base.Ui32(v223) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v233 = l3 + (v166 - l0)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v233 == v234 {
		v368 = v234
		goto L6
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v267 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v267 < int32(0) {
		goto L60
	} else {
		goto L61
	}
L54:
	;
	v237 = v234 - int32(1)
	if base.Ui32(v237) <= base.Ui32(v233) {
		v368 = v234
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v245 = v237
	v246 = v233
	goto L56
L56:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v254)
	v258 = int32(1)
	v259 = v246 + v258
	v261 = v245 - v258
	if base.Ui32(v259) < base.Ui32(v261) {
		v245 = v261
		v246 = v259
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v368 = v263
	goto L6
L58:
	;
	goto L57
L59:
	;
	v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 28, 4)))
	v305 = m.T0[v304].(func(*base.Module, int32, int32) int32)(m, v53, v302)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L9
	} else {
		goto L71
	}
L60:
	;
	v270 = v264
	goto L62
L61:
	;
	v270 = v18 + int32(12)
	goto L62
L62:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v225)), 0, 1))))
	if v272 == int32(0) {
		v299 = v222
		v300 = v225
		goto L59
	} else {
		goto L63
	}
L63:
	;
	v277 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v277 < int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v280 = v264
	goto L66
L65:
	;
	v280 = v18 + int32(12)
	goto L66
L66:
	;
	v282 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v225)), 0, 1))))
	if v222 != v282 {
		v299 = v222
		v300 = v225
		goto L59
	} else {
		goto L67
	}
L67:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v284 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))) = uint8(v212)
	v289 = int32(0)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v291 < v289 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v294 = v290
	goto L70
L69:
	;
	v294 = v291
	goto L70
L70:
	;
	v299 = v289
	v300 = v225 + base.B2i32(base.Ui32(v225) < base.Ui32(v294-int32(1)))
	goto L59
L71:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v308 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v307 + v308
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v305)
	v222 = v299 + v308
	v223 = v223 + v308
	v225 = v300
	goto L49
L72:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	goto L9
L75:
	;
	goto L73
L76:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v345 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	{
		m.ExcTag = uint32(v337)
		m.ExcVals[0] = uint64(v338)
		m.ExcPending = 1
	}
	goto L4
L79:
	;
	goto L78
L80:
	;
	F_dlfree(m, v345)
	mBase = m.M
	goto L79
L81:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v349 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v353 = F_malloc_usable_size(m, v345)
	mBase = m.M
	v356 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v353))
	goto L80
L83:
	;
	v377 = v368
	goto L85
L84:
	;
	v377 = l3 + (l1 - l0)
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v377
	v379 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v379 < int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v383 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	goto L88
L88:
	;
	m.G0 = v18 + int32(32)
	return
L89:
	;
	goto L88
L90:
	;
	F_dlfree(m, v383)
	mBase = m.M
	goto L89
L91:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v387 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v391 = F_malloc_usable_size(m, v383)
	mBase = m.M
	v394 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v391))
	goto L90
}
