package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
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
	var v316 int32
	_ = v316
	var v325 int32
	_ = v325
	var v341 int32
	_ = v341
	var v342 int64
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v360 int64
	_ = v360
	var v372 int32
	_ = v372
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v400 int64
	_ = v400
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v21 = int32(27464704)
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
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v18+int32(28), int32(6967))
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
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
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
	v341 = int32(m.ExcTag)
	v342 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v345 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v345 < int32(0) {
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
	v57 = int32(27464776)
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
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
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
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464776), v18+int32(28), int32(6967))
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
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 48, 4)))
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
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	switch v115 - int32(43) {
	case 0, 2:
		goto L34
	default:
		v132 = l0
		goto L33
	}
L32:
	;
	v112 = l3 + (l2-l0)<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v112
	v372 = v112
	goto L6
L33:
	;
	if l2-v132 < int32(2) {
		v168 = v132
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 44, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32) int32)(m, v53, base.I32_extend8_s(v115))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L9
	} else {
		goto L35
	}
L35:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v123 + int32(4)
	v132 = l0 + int32(1)
	goto L33
L36:
	;
	if l2 == v168 {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if v136 != int32(48) {
		v168 = v132
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 1, 1))))
	if v139|int32(32) != int32(120) {
		v168 = v132
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 44, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32, int32) int32)(m, v53, int32(48))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L9
	} else {
		goto L40
	}
L40:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v149 + int32(4)
	v154 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 1, 1))))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 44, 4)))
	v157 = m.T0[v156].(func(*base.Module, int32, int32) int32)(m, v53, v154)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L9
	} else {
		goto L41
	}
L41:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v159 + int32(4)
	v168 = v132 + int32(2)
	goto L36
L42:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4)))
	v214 = m.T0[v213].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L9
	} else {
		goto L48
	}
L43:
	;
	v171 = l2 - int32(1)
	if base.Ui32(v171) <= base.Ui32(v168) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v179 = v168
	v180 = v171
	goto L45
L45:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v189)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))) = uint8(v188)
	v192 = int32(1)
	v193 = v179 + v192
	v195 = v180 - v192
	if base.Ui32(v193) < base.Ui32(v195) {
		v179 = v193
		v180 = v195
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
	v216 = int32(0)
	v224 = v216
	v225 = v168
	v227 = v216
	goto L49
L49:
	;
	if base.Ui32(l2) <= base.Ui32(v225) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v237 = l3 + (v168-l0)<<(uint(int32(2))%32)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v237 == v238 {
		v372 = v238
		goto L6
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v271 < int32(0) {
		goto L60
	} else {
		goto L61
	}
L54:
	;
	v241 = v238 - int32(4)
	if base.Ui32(v241) <= base.Ui32(v237) {
		v372 = v238
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v249 = v241
	v250 = v237
	goto L56
L56:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v258
	v262 = int32(4)
	v263 = v250 + v262
	v265 = v249 - v262
	if base.Ui32(v263) < base.Ui32(v265) {
		v249 = v265
		v250 = v263
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v372 = v267
	goto L6
L58:
	;
	goto L57
L59:
	;
	v306 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 44, 4)))
	v309 = m.T0[v308].(func(*base.Module, int32, int32) int32)(m, v53, v306)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L9
	} else {
		goto L71
	}
L60:
	;
	v274 = v268
	goto L62
L61:
	;
	v274 = v18 + int32(12)
	goto L62
L62:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v227)), 0, 1))))
	if v276 == int32(0) {
		v303 = v224
		v304 = v227
		goto L59
	} else {
		goto L63
	}
L63:
	;
	v281 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v281 < int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v284 = v268
	goto L66
L65:
	;
	v284 = v18 + int32(12)
	goto L66
L66:
	;
	v286 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+v227)), 0, 1))))
	if v224 != v286 {
		v303 = v224
		v304 = v227
		goto L59
	} else {
		goto L67
	}
L67:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v288 + int32(4)
	v293 = int32(0)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v295 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v295 < v293 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v298 = v294
	goto L70
L69:
	;
	v298 = v295
	goto L70
L70:
	;
	v303 = v293
	v304 = v227 + base.B2i32(base.Ui32(v227) < base.Ui32(v298-int32(1)))
	goto L59
L71:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v311 + int32(4)
	v316 = int32(1)
	v224 = v303 + v316
	v225 = v225 + v316
	v227 = v304
	goto L49
L72:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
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
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v349 == int32(0) {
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
		m.ExcTag = uint32(v341)
		m.ExcVals[0] = uint64(v342)
		m.ExcPending = 1
	}
	goto L4
L79:
	;
	goto L78
L80:
	;
	F_dlfree(m, v349)
	mBase = m.M
	goto L79
L81:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v353 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v357 = F_malloc_usable_size(m, v349)
	mBase = m.M
	v360 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v357))
	goto L80
L83:
	;
	v383 = v372
	goto L85
L84:
	;
	v383 = l3 + (l1-l0)<<(uint(int32(2))%32)
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v383
	v385 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 23, 1))))
	if v385 < int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v389 == int32(0) {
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
	F_dlfree(m, v389)
	mBase = m.M
	goto L89
L91:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v393 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v397 = F_malloc_usable_size(m, v389)
	mBase = m.M
	v400 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v397))
	goto L90
}
