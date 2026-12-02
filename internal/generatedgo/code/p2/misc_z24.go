package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z24all_any_subquery_creatorP3THDP4ItemPFP12Comp_creatorbEbP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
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
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int64
	_ = v335
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v364 int64
	_ = v364
	var v369 int64
	_ = v369
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v385 int64
	_ = v385
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v414 int64
	_ = v414
	var v419 int64
	_ = v419
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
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
	var v457 int64
	_ = v457
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v482 int64
	_ = v482
	var v487 int64
	_ = v487
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	v4 = l3
	v12 = m.G0
	if l2 != int32(10938) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v17 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if l2 != int32(10939) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	if v4 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	goto L5
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v17 = F_alloc_root(m, v15, int32(320))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L1
L9:
	;
	return int32(0)
L10:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L11:
	;
	if v33 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L12:
	;
	goto L20
L13:
	;
	if v4 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	goto L15
L15:
	;
	v33 = F_alloc_root(m, v27, int32(136))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L19
	}
L18:
	;
	goto L11
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v42 = F_alloc_root(m, v27, int32(328))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v42 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L9
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v50 = m.G0
	v51 = F__ZN4ItemC2EP3THD(m, v42, l0)
	mBase = m.M
	v52 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 144, 8))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 128, 8))) = v52
	v56 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 124, 2))) = uint16(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 120, 4))) = v56
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 118, 1))) = uint8(v56)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 116, 2))) = uint16(v56)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 100, 8))) = v52
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 98, 1))) = uint8(v56)
	v68 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 96, 2))) = uint16(v68)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 88, 8))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 4))) = v56
	v74, v74__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v51, int32(152), v74, v74__h)
	base.Simd_p_v128_store(m, v51, int32(168), v74, v74__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 200, 4))) = v56
	v82 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 192, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 196, 4))) = v51 + int32(192)
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 68, 2))))
	v89 = v87 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 68, 2))) = uint16(v89)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 208, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 184, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 216, 4))) = v56
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 74, 1))) = uint8(v68)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 224, 8))) = v52
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 232, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 236, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 260, 4))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 308, 8))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 252, 8))) = v52
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 296, 1))) = uint8(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 279, 1))) = uint8(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 276, 1))) = uint8(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 249, 1))) = uint8(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 240, 1))) = uint8(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 300, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 304, 4))) = v51 + int32(300)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 316, 1))) = uint8(v56)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 70, 2))))
	v130 = v128 | int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 70, 2))) = uint16(v130)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 324, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 320, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(16777332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 264, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 268, 4))) = l1
	goto L29
L26:
	;
	goto L27
L27:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v4 != 0 {
		goto L78
	} else {
		goto L79
	}
L28:
	;
	goto L27
L29:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 112, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v289 = int32(m.ExcTag)
	v290 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v50
	v293 = F__ZN14Item_subselectD2Ev(m, v51)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L9
	} else {
		goto L75
	}
L32:
	;
	if v140 == int32(17) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	goto L36
L34:
	;
	goto L35
L35:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 320, 4)))
	v191 = m.T0[v190].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L31
	} else {
		goto L49
	}
L36:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v146 = F_alloc_root(m, v144, int32(136))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v146 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v50
	F__ZSt9terminatev(m)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L31
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v154 = F__ZN4ItemC2EP3THD(m, v146, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(16254416)
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 68, 2))))
	v159 = v157 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 68, 2))) = uint16(v159)
	goto L44
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 268, 4))) = v146
	goto L35
L44:
	;
	v161 = int32(80)
	F__ZN9Item_argsC2EP3THDPKS_(m, v154+v161, l0, l1+v161)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v174 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 112, 1))) = uint8(v174)
	v176 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 104, 8))) = v176
	v178 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 128, 1))) = uint8(v178)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 120, 8))) = v176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 96, 4))) = int32(16771772)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = int32(16770908)
	goto L43
L46:
	;
	v167 = int32(m.ExcTag)
	v168 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v50
	v171 = F__ZN16Item_basic_valueD2Ev(m, v154)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L31
	} else {
		goto L48
	}
L47:
	;
	goto L45
L48:
	;
	{
		m.ExcTag = uint32(v167)
		m.ExcVals[0] = uint64(v168)
		m.ExcPending = 1
	}
	goto L31
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 260, 4))) = v191
	goto L50
L50:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v196 = F_alloc_root(m, v194, int32(32))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v196 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	m.ExcPending = 0
	m.G0 = v50
	F__ZSt9terminatev(m)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L31
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 28, 4))) = v51
	v205 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 24, 1))) = uint8(v205)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(16781016)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 860, 4)))
	m.T0[v213].(func(*base.Module, int32, int32, int32))(m, v51, l4, v196)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L31
	} else {
		goto L58
	}
L58:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 41, 1))))
	v217 = int32(1)
	v218 = v216 | v217
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 41, 1))) = uint8(v218)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 41, 1))))
	v223 = v221 | v217
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 41, 1))) = uint8(v223)
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 496, 1))))
	if v225&int32(8) != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 108, 4))) = int32(1)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 864, 4)))
	m.T0[v240].(func(*base.Module, int32))(m, v51)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L31
	} else {
		goto L63
	}
L60:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	if v228 == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 1408, 4)))
	if v231 != 0 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 41, 1))))
	v234 = v232 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 41, 1))) = uint8(v234)
	goto L59
L63:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 1432, 4)))
	if v244 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L28
L65:
	;
	v245 = F__ZN13st_select_lex10test_limitEv(m, v244)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L31
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v253 = v243 + int32(12)
	goto L70
L68:
	;
	if v245 != 0 {
		goto L64
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	if v260 == int32(0) {
		goto L64
	} else {
		goto L72
	}
L71:
	;
	goto L64
L72:
	;
	v263 = F__ZN13st_select_lex10test_limitEv(m, v260)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L31
	} else {
		goto L73
	}
L73:
	;
	if v263 == int32(0) {
		v253 = v260
		goto L70
	} else {
		goto L74
	}
L74:
	;
	goto L71
L75:
	;
	{
		m.ExcTag = uint32(v289)
		m.ExcVals[0] = uint64(v290)
		m.ExcPending = 1
	}
	goto L9
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 312, 4))) = v429
	return v429
L77:
	;
	if v309 == int32(0) {
		v429 = v309
		goto L76
	} else {
		goto L95
	}
L78:
	;
	goto L81
L79:
	;
	goto L80
L80:
	;
	goto L86
L81:
	;
	v309 = F_alloc_root(m, v307, int32(144))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L9
	} else {
		goto L85
	}
L84:
	;
	goto L77
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	v318 = F_alloc_root(m, v307, int32(144))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v318 == int32(0) {
		v429 = v318
		goto L76
	} else {
		goto L91
	}
L88:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L9
	} else {
		goto L90
	}
L89:
	;
	goto L87
L90:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L91:
	;
	v328 = F__ZN4ItemC2EP3THD(m, v318, l0)
	mBase = m.M
	v329 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 96, 4))) = v329
	v331 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 80, 4))) = v331
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 112, 1))) = uint8(v329)
	v335 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 104, 8))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 88, 4))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 120, 8))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 84, 4))) = v328 + int32(88)
	v345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 68, 2))))
	v347 = v345 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 68, 2))) = uint16(v347)
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 70, 2))) = uint16(v349)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 132, 8))) = v335
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 140, 1))) = uint8(v331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 128, 4))) = int32(16227376)
	v364 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = int32(16226476)
	v369 = v364 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v369)>>(uint(int64(32))%64))) != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v374 = int32(-1)
	goto L94
L93:
	;
	v374 = base.I32_wrap_i64(v369)
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4))) = v374
	v429 = v318
	goto L76
L95:
	;
	v378 = F__ZN4ItemC2EP3THD(m, v309, l0)
	mBase = m.M
	v379 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 96, 4))) = v379
	v381 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 80, 4))) = v381
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 112, 1))) = uint8(v379)
	v385 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 104, 8))) = v385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 88, 4))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 120, 8))) = v385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 84, 4))) = v378 + int32(88)
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 68, 2))))
	v397 = v395 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 68, 2))) = uint16(v397)
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 70, 2))) = uint16(v399)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 132, 8))) = v385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 128, 4))) = int32(16226424)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 140, 1))) = uint8(v381)
	v414 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = int32(16225524)
	v419 = v414 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v419)>>(uint(int64(32))%64))) != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v424 = int32(-1)
	goto L98
L97:
	;
	v424 = base.I32_wrap_i64(v419)
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4))) = v424
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 312, 4))) = v309
	return v309
L99:
	;
	return int32(0)
L100:
	;
	goto L101
L101:
	;
	goto L102
L102:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v440 = F_alloc_root(m, v438, int32(320))
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v440 != 0 {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L9
	} else {
		goto L106
	}
L105:
	;
	goto L103
L106:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L107:
	;
	v448 = F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m, v440, l0, l1, l4)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L9
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v450 = F__ZN4ItemC2EP3THD(m, v33, l0)
	mBase = m.M
	v451 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 96, 4))) = v451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 112, 1))) = uint8(v451)
	v457 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 104, 8))) = v457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 88, 4))) = v440
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 120, 8))) = v457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 84, 4))) = v450 + int32(88)
	v467 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 68, 2))))
	v469 = v467 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 68, 2))) = uint16(v469)
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 70, 2))) = uint16(v471)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 128, 4))) = int32(16225476)
	v482 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = int32(16224576)
	v487 = v482 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v487)>>(uint(int64(32))%64))) != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L109
L111:
	;
	v492 = int32(-1)
	goto L113
L112:
	;
	v492 = base.I32_wrap_i64(v487)
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4))) = v492
	return v450
L114:
	;
	return int32(0)
L115:
	;
	goto L116
L116:
	;
	v499 = F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m, v17, l0, l1, l4)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L9
	} else {
		goto L117
	}
L117:
	;
	return v499
}
func F__Z24buf_LRU_old_ratio_updatejb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v119 int32
	_ = v119
	v9 = l0 << (uint(int32(10)) % 32)
	if base.Ui32(int32(5100)) <= base.Ui32(v9) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = int32(1024)
	v14 = base.I32_div_u_s(v9, int32(100))
	if base.Ui32(v12) <= base.Ui32(v14) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v19 = int32(51)
	goto L3
L3:
	;
	if l1 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v17 = v12
	goto L6
L5:
	;
	v17 = v14
	goto L6
L6:
	;
	v19 = v17
	goto L3
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664667), int32(8701654), int32(451))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L27
	} else {
		goto L29
	}
L8:
	;
	return base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(v19*int32(100)), float64(0.0009765625)), float64(0.5)))
L9:
	;
	v20 = int32(18740096)
	v21 = F___pthread_mutex_lock(m, v20)
	mBase = m.M
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739964, 0, 4)))
	if v19 == v23 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739964, 0, 4))) = v19
	goto L8
L12:
	;
	v97 = F___pthread_mutex_unlock(m, v20)
	mBase = m.M
	goto L8
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739964, 0, 4))) = v19
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v28) < base.Ui32(int32(512)) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4)))
	if v32 == int32(0) {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v36 = v28 - int32(25)
	v39 = int32(base.Ui32(v28*v19) >> (uint(int32(10)) % 32))
	if base.Ui32(v36) < base.Ui32(v39) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v41 = v36
	goto L18
L17:
	;
	v41 = v39
	goto L18
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v46 = v45
	v47 = v32
	goto L19
L19:
	;
	if base.Ui32(v46+int32(20)) < base.Ui32(v41) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664676), int32(8701654), int32(480))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4)))
	if v83 != 0 {
		v46 = v80
		v47 = v83
		goto L19
	} else {
		goto L26
	}
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v56
	v58 = int32(18740696)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v62 = v60 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v62
	v66 = base.AtomicRmwOr32_16u(m, v56, int32(178), int32(32))
	v80 = v62
	goto L21
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v46) <= base.Ui32(v41+int32(20)) {
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740692, 0, 4))) = v69
	v71 = int32(18740696)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4)))
	v75 = v73 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740696, 0, 4))) = v75
	v79 = base.AtomicRmwAnd32_16u(m, v47, int32(178), int32(-33))
	v80 = v75
	goto L21
L26:
	;
	goto L20
L27:
	;
	return int32(0)
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	v10 = m.G0
	v11 = F__ZN17Virtual_tmp_tablenwEmP3THD(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v11 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	goto L5
L5:
	;
	base.MemoryFill(m, v11, int32(0), int32(716))
	v22 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 504, 1))) = uint8(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 468, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = int32(18519724)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v32 = F__ZN17Virtual_tmp_table4initEj(m, v11, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v158 != 0 {
		goto L27
	} else {
		goto L28
	}
L7:
	;
	if v32 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v34 = m.G0
	v36 = v34 - int32(16)
	m.G0 = v36
	v38 = int32(0)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v40 == v38 {
		v142 = v38
		goto L9
	} else {
		goto L10
	}
L9:
	;
	m.G0 = v36 + int32(16)
	if v142 != 0 {
		goto L6
	} else {
		goto L24
	}
L10:
	;
	v46 = v40
	v50 = v39
	goto L12
L11:
	;
	v142 = int32(1)
	goto L9
L12:
	;
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 1))) = uint8(v54)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v54
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v58 << (uint(int32(16)) % 32) >> (uint(int32(31)) % 32) & int32(8951523)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 68, 4)))
	v77 = F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj(m, v46+int32(8), v68, v70, v36+int32(4), v73, v46+int32(40), v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L1
	} else {
		goto L14
	}
L13:
	;
	v142 = int32(0)
	goto L9
L14:
	;
	if v77 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4))) = v11 + int32(168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4))) = v11
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v86<<(uint(int32(2))%32))), 0, 4))) = v77
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 152, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, v77)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 424, 4))) = v93 + v96
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 96, 4)))
	if v99&int32(1) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v109 = v99
	goto L19
L18:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 604, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 604, 4))) = v103 + int32(1)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 96, 4)))
	v109 = v107
	goto L19
L19:
	;
	if v109&int32(16) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 268, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 608, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v114<<(uint(int32(2))%32)-int32(4))), 0, 4))) = v120
	goto L22
L21:
	;
	goto L22
L22:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 588, 4))) = v124 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 2))) = uint16(v124)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v130 != 0 {
		v46 = v130
		v50 = v129
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L13
L24:
	;
	v146 = F__ZN17Virtual_tmp_table4openEv(m, v11)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if v146 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	return v11
L27:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 588, 4)))
	if v159 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 1))))
	if v217 == int32(1) {
		goto L45
	} else {
		goto L46
	}
L30:
	;
	v161 = int32(0)
	v169 = int32(0)
	goto L33
L31:
	;
	v198 = v158
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 588, 4))) = int32(0)
	goto L29
L33:
	;
	goto L35
L34:
	;
	v198 = v194
	goto L32
L35:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v161)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 372, 4)))
	m.T0[v174].(func(*base.Module, int32))(m, v172)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v161)), 0, 4)))
	if v185 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L1
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 4)))
	m.T0[v187].(func(*base.Module, int32))(m, v185)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v193 = v169 + int32(1)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 588, 4)))
	if base.Ui32(v193) < base.Ui32(v195) {
		v161 = v161 + int32(4)
		v169 = v193
		goto L33
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	goto L34
L45:
	;
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 184, 1))) = uint8(v220)
	goto L48
L46:
	;
	goto L47
L47:
	;
	return int32(0)
L48:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4)))
	F_my_free(m, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L1
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z24crypt_data_scheme_lockerP20st_encryption_schemei(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v4 = l0 + int32(100)
	if l1 != 0 {
		v5 = F___pthread_mutex_unlock(m, v4)
		return
	} else {
		v6 = F___pthread_mutex_lock(m, v4)
		return
	}
}
func F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v42 int64
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int64
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v5
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 4)))
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return
L2:
	;
	v72 = v19
	v73 = v5
	v75 = v18
	goto L21
L3:
	;
	if v19 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	if v19 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L2
L7:
	;
	v29 = v19
	v30 = v5
	v32 = v18
	goto L8
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(base.Ui32(v30)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(base.I64_extend_i32_u(v30))%64))&int64(1)) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L1
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v48 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v67 != 0 {
		v29 = v67
		v30 = v30 + int32(1)
		v32 = v66
		goto L8
	} else {
		goto L20
	}
L13:
	;
	v49 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 15, 1))) = uint8(v49)
	v54 = F__ZN6String6appendEPKcm(m, l2, v14+int32(15), int32(1))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4)))
	v57 = F__ZN11String_list10append_strEP11st_mem_rootPKc(m, l3, l0, v56)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L16
	} else {
		goto L18
	}
L16:
	;
	return
L17:
	;
	goto L15
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 4)))
	v62 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l2, v59, v60, int32(18483136))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	goto L9
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v85 = v73
	v88 = v79
	goto L23
L22:
	;
	goto L1
L23:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	if v91 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	if v141 != 0 {
		v72 = v141
		v73 = v85
		v75 = v140
		goto L21
	} else {
		goto L39
	}
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(base.Ui32(v85)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(base.I64_extend_i32_u(v85))%64))&int64(1)) != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v104 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v85 = v85 + int32(1)
	v88 = v139
	goto L23
L31:
	;
	v105 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))) = uint8(v105)
	v110 = F__ZN6String6appendEPKcm(m, l2, v14+int32(13), int32(1))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L16
	} else {
		goto L34
	}
L32:
	;
	v114 = int32(0)
	goto L33
L33:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 56, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 60, 4)))
	v118 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l2, v115, v116, int32(18483136))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L16
	} else {
		goto L35
	}
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v114 = v112
	goto L33
L35:
	;
	v120 = int32(95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 1))) = uint8(v120)
	v125 = F__ZN6String6appendEPKcm(m, l2, v14+int32(14), int32(1))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L16
	} else {
		goto L36
	}
L36:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 56, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 60, 4)))
	v130 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l2, v127, v128, int32(18483136))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L16
	} else {
		goto L37
	}
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v134 = F__ZN11String_list10append_strEP11st_mem_rootPKc(m, l3, l0, v132+v114)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L16
	} else {
		goto L38
	}
L38:
	;
	goto L30
L39:
	;
	goto L22
}
func F__Z24page_delete_rec_list_endPhP11buf_block_tP12dict_index_tmmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v462 int32
	_ = v462
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v689 int32
	_ = v689
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v727 int32
	_ = v727
	var v732 int32
	_ = v732
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v776 int32
	_ = v776
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v865 int32
	_ = v865
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v907 int32
	_ = v907
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v953 int32
	_ = v953
	var v960 int32
	_ = v960
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v988 int32
	_ = v988
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v1002 int32
	_ = v1002
	var v1005 int32
	_ = v1005
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1040 int32
	_ = v1040
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1063 int32
	_ = v1063
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1131 int32
	_ = v1131
	var v1153 int32
	_ = v1153
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1191 int32
	_ = v1191
	var v1198 int32
	_ = v1198
	var v1202 int32
	_ = v1202
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1220 int32
	_ = v1220
	var v1222 int32
	_ = v1222
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1245 int32
	_ = v1245
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1258 int64
	_ = v1258
	var v1261 int64
	_ = v1261
	var v1264 int32
	_ = v1264
	var v1266 int32
	_ = v1266
	var v1272 int32
	_ = v1272
	var v1277 int32
	_ = v1277
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1300 int32
	_ = v1300
	var v1304 int64
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1332 int32
	_ = v1332
	var v1335 int64
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1351 int32
	_ = v1351
	var v1358 int32
	_ = v1358
	var v1365 int32
	_ = v1365
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1392 int32
	_ = v1392
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1403 int32
	_ = v1403
	var v1421 int32
	_ = v1421
	v7 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(624)
	m.G0 = v24
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if l0&(v27-int32(1))&int32(65531) == int32(112) {
		v1421 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v24 + int32(624)
	return v1421
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v37 = v35 + int32(54)
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
	v39 = int32(8)
	if l3 == (v38<<(uint(v39)%32)|int32(base.Ui32(v38)>>(uint(v39)%32)))&int32(65535) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v120 = v118 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v120
	if v120 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t(m, l1, l2, l5)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	if v47 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v51 = v35 + int32(99)
	if l0 == v51 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if l0 == v35+int32(101) {
		goto L4
	} else {
		goto L14
	}
L9:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 97, 2))))
	if v53 == int32(0) {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v58 = int32(8)
	v66 = (v27 - int32(1)) & (v51 + (v53<<(uint(v58)%32)|int32(base.Ui32(v53)>>(uint(v58)%32)))&int32(65535))
	if base.Ui32(v66) < base.Ui32(int32(112)) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v72 = int32(8)
	if base.Ui32((v71<<(uint(v72)%32)|int32(base.Ui32(v71)>>(uint(v72)%32)))&int32(65535)) < base.Ui32(v66) {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	if v66+v35 == l0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L3
L14:
	;
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 99, 2))))
	v86 = int32(8)
	v92 = (v85<<(uint(v86)%32) | int32(base.Ui32(v85)>>(uint(v86)%32))) & int32(65535)
	if base.Ui32(v92) < base.Ui32(int32(116)) {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v98 = int32(8)
	if base.Ui32((v97<<(uint(v98)%32)|int32(base.Ui32(v97)>>(uint(v98)%32)))&int32(65535)) < base.Ui32(v92) {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v92+v35 != l0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	goto L4
L18:
	;
	return int32(0)
L19:
	;
	v1421 = v7
	goto L1
L20:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 2))))
	v126 = v124 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 2))) = uint16(v126)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 2))))
	if v128 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v136 = int32(base.Ui32(v131)>>(uint(int32(20))%32)) & int32(1023)
	goto L25
L24:
	;
	v136 = v7
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4))) = int32(0)
	v139 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 2))) = uint16(v139)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v141 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v144 = l0
	v150 = v24 + int32(16)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v250 = int32(37)
	v251 = int32(0)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v260 = F__Z24page_dir_find_owner_slotPKh(m, l0)
	mBase = m.M
	if v260 <= v251 {
		v397 = v251
		goto L51
	} else {
		goto L52
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = l2
	v171 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v144, l2, v150, v136, int32(-1), v24+int32(620))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L18
	} else {
		goto L31
	}
L30:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4)))
	if v220 == int32(0) {
		v1421 = v7
		goto L1
	} else {
		goto L44
	}
L31:
	;
	v173 = int32(0)
	v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144-int32(2))), 0, 2))))
	if v177 == v173 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, v24, v171, l5)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L18
	} else {
		goto L42
	}
L33:
	;
	v214 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v185 = int32(8)
	v193 = (v182 - int32(1)) & (v144 + (v177<<(uint(v185)%32)|int32(base.Ui32(v177)>>(uint(v185)%32)))&int32(65535))
	if base.Ui32(int32(112)) <= base.Ui32(v193) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v201 = int32(8)
	if base.Ui32(v193) <= base.Ui32((v200<<(uint(v201)%32)|int32(base.Ui32(v200)>>(uint(v201)%32)))&int32(65535)) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v211 = v173
	goto L38
L38:
	;
	v214 = v211
	goto L32
L39:
	;
	v209 = v35 + v193
	goto L41
L40:
	;
	v209 = int32(0)
	goto L41
L41:
	;
	v211 = v209
	goto L38
L42:
	;
	if v214-v35 != int32(112) {
		v144 = v214
		v150 = v171
		goto L29
	} else {
		goto L43
	}
L43:
	;
	goto L30
L44:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	if v223 == int32(0) {
		v1421 = v7
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v233 = v223
	goto L46
L46:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v220, v233)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L18
	} else {
		goto L48
	}
L47:
	;
	v1421 = v7
	goto L1
L48:
	;
	if v247 != 0 {
		v233 = v247
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	if v397 == int32(0) {
		v1421 = v250
		goto L1
	} else {
		goto L76
	}
L51:
	;
	goto L50
L52:
	;
	v264 = int32(0) - v259
	v265 = v264 & l0
	v270 = int32(8)
	v271 = v265 + v259 - v260<<(uint(int32(1))%32) - v270
	v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 2))))
	v277 = v272<<(uint(v270)%32) | int32(base.Ui32(v272)>>(uint(v270)%32))
	v279 = v277 & int32(65535)
	if base.Ui32(v279) < base.Ui32(int32(99)) {
		v397 = v251
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v282 = v264 & v271
	v285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(40))), 0, 2))))
	v286 = int32(8)
	if base.Ui32((v285<<(uint(v286)%32)|int32(base.Ui32(v285)>>(uint(v286)%32)))&int32(65535)) < base.Ui32(v279) {
		v397 = v251
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v296 = v282 + v277&int32(65535)
	v297 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 42, 1))))
	if v297 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L55:
	;
	v397 = v385
	goto L51
L56:
	;
	v353 = v296
	goto L71
L57:
	;
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 64, 2))))
	if v349 != 0 {
		v385 = v305
		goto L55
	} else {
		goto L70
	}
L58:
	;
	v346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 64, 2))))
	if v346 == int32(0) {
		v385 = v305
		goto L55
	} else {
		goto L69
	}
L59:
	;
	v305 = v296
	goto L62
L60:
	;
	goto L61
L61:
	;
	if l0 != v296 {
		goto L56
	} else {
		goto L68
	}
L62:
	;
	v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305-int32(2))), 0, 2))))
	if v314 == int32(0) {
		v397 = v251
		goto L51
	} else {
		goto L64
	}
L63:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305-int32(3))), 0, 1))))
	switch v341 & int32(7) {
	case 0, 4:
		goto L58
	case 1:
		goto L57
	case 2:
		v385 = v305
		goto L55
	default:
		v397 = v251
		goto L51
	}
L64:
	;
	v317 = int32(8)
	v325 = (v259 - int32(1)) & (v305 + (v314<<(uint(v317)%32)|int32(base.Ui32(v314)>>(uint(v317)%32)))&int32(65535))
	if base.Ui32(v325) < base.Ui32(int32(99)) {
		v397 = v251
		goto L51
	} else {
		goto L65
	}
L65:
	;
	v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(40))), 0, 2))))
	v329 = int32(8)
	if base.Ui32((v328<<(uint(v329)%32)|int32(base.Ui32(v328)>>(uint(v329)%32)))&int32(65535)) < base.Ui32(v325) {
		v397 = v251
		goto L51
	} else {
		goto L66
	}
L66:
	;
	v337 = v325 + v265
	if l0 != v337 {
		v305 = v337
		goto L62
	} else {
		goto L67
	}
L67:
	;
	goto L63
L68:
	;
	v385 = int32(0)
	goto L55
L69:
	;
	v397 = v251
	goto L51
L70:
	;
	v397 = v251
	goto L51
L71:
	;
	v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353-int32(2))), 0, 2))))
	v363 = int32(8)
	v369 = (v362<<(uint(v363)%32) | int32(base.Ui32(v362)>>(uint(v363)%32))) & int32(65535)
	if base.Ui32(v369) < base.Ui32(int32(101)) {
		v397 = v251
		goto L51
	} else {
		goto L73
	}
L72:
	;
	v385 = v353
	goto L55
L73:
	;
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(40))), 0, 2))))
	v373 = int32(8)
	if base.Ui32((v372<<(uint(v373)%32)|int32(base.Ui32(v372)>>(uint(v373)%32)))&int32(65535)) < base.Ui32(v369) {
		v397 = v251
		goto L51
	} else {
		goto L74
	}
L74:
	;
	v381 = v369 + v265
	if l0 != v381 {
		v353 = v381
		goto L71
	} else {
		goto L75
	}
L75:
	;
	goto L72
L76:
	;
	v403 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	if int32(0) <= v403 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v406 = int32(116)
	goto L79
L78:
	;
	v406 = int32(112)
	goto L79
L79:
	;
	v407 = v35 + v406
	v408 = int32(0)
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v417 = F__Z24page_dir_find_owner_slotPKh(m, v407)
	mBase = m.M
	if v417 <= v408 {
		v554 = v408
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v554 == int32(0) {
		v1421 = v250
		goto L1
	} else {
		goto L106
	}
L81:
	;
	goto L80
L82:
	;
	v421 = int32(0) - v416
	v422 = v421 & v407
	v427 = int32(8)
	v428 = v422 + v416 - v417<<(uint(int32(1))%32) - v427
	v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 2))))
	v434 = v429<<(uint(v427)%32) | int32(base.Ui32(v429)>>(uint(v427)%32))
	v436 = v434 & int32(65535)
	if base.Ui32(v436) < base.Ui32(int32(99)) {
		v554 = v408
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v439 = v421 & v428
	v442 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439+int32(40))), 0, 2))))
	v443 = int32(8)
	if base.Ui32((v442<<(uint(v443)%32)|int32(base.Ui32(v442)>>(uint(v443)%32)))&int32(65535)) < base.Ui32(v436) {
		v554 = v408
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v453 = v439 + v434&int32(65535)
	v454 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 42, 1))))
	if v454 < int32(0) {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	v554 = v542
	goto L81
L86:
	;
	v510 = v453
	goto L101
L87:
	;
	v506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 64, 2))))
	if v506 != 0 {
		v542 = v462
		goto L85
	} else {
		goto L100
	}
L88:
	;
	v503 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 64, 2))))
	if v503 == int32(0) {
		v542 = v462
		goto L85
	} else {
		goto L99
	}
L89:
	;
	v462 = v453
	goto L92
L90:
	;
	goto L91
L91:
	;
	if v407 != v453 {
		goto L86
	} else {
		goto L98
	}
L92:
	;
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462-int32(2))), 0, 2))))
	if v471 == int32(0) {
		v554 = v408
		goto L81
	} else {
		goto L94
	}
L93:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462-int32(3))), 0, 1))))
	switch v498 & int32(7) {
	case 0, 4:
		goto L88
	case 1:
		goto L87
	case 2:
		v542 = v462
		goto L85
	default:
		v554 = v408
		goto L81
	}
L94:
	;
	v474 = int32(8)
	v482 = (v416 - int32(1)) & (v462 + (v471<<(uint(v474)%32)|int32(base.Ui32(v471)>>(uint(v474)%32)))&int32(65535))
	if base.Ui32(v482) < base.Ui32(int32(99)) {
		v554 = v408
		goto L81
	} else {
		goto L95
	}
L95:
	;
	v485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+int32(40))), 0, 2))))
	v486 = int32(8)
	if base.Ui32((v485<<(uint(v486)%32)|int32(base.Ui32(v485)>>(uint(v486)%32)))&int32(65535)) < base.Ui32(v482) {
		v554 = v408
		goto L81
	} else {
		goto L96
	}
L96:
	;
	v494 = v482 + v422
	if v407 != v494 {
		v462 = v494
		goto L92
	} else {
		goto L97
	}
L97:
	;
	goto L93
L98:
	;
	v542 = int32(0)
	goto L85
L99:
	;
	v554 = v408
	goto L81
L100:
	;
	v554 = v408
	goto L81
L101:
	;
	v519 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510-int32(2))), 0, 2))))
	v520 = int32(8)
	v526 = (v519<<(uint(v520)%32) | int32(base.Ui32(v519)>>(uint(v520)%32))) & int32(65535)
	if base.Ui32(v526) < base.Ui32(int32(101)) {
		v554 = v408
		goto L81
	} else {
		goto L103
	}
L102:
	;
	v542 = v510
	goto L85
L103:
	;
	v529 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+int32(40))), 0, 2))))
	v530 = int32(8)
	if base.Ui32((v529<<(uint(v530)%32)|int32(base.Ui32(v529)>>(uint(v530)%32)))&int32(65535)) < base.Ui32(v526) {
		v554 = v408
		goto L81
	} else {
		goto L104
	}
L104:
	;
	v538 = v526 + v422
	if v407 != v538 {
		v510 = v538
		goto L101
	} else {
		goto L105
	}
L105:
	;
	goto L102
L106:
	;
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742801, 0, 1))))
	if l3 == int32(-1) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v727 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	if v727 < int32(0) {
		goto L134
	} else {
		goto L135
	}
L108:
	;
	v578 = int32(0)
	v581 = l0
	v583 = v24 + int32(16)
	v586 = int32(1)
	goto L112
L109:
	;
	if l4 == int32(-1) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	if v559&int32(255) == int32(0) {
		v709 = l3
		v710 = l4
		goto L107
	} else {
		goto L111
	}
L111:
	;
	goto L108
L112:
	;
	v598 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v581, l2, v583, v136, int32(-1), v24+int32(620))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L18
	} else {
		goto L114
	}
L113:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 620, 4)))
	if v676 == int32(0) {
		v709 = v586
		v710 = v621
		goto L107
	} else {
		goto L127
	}
L114:
	;
	v600 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 4, 2))))
	v605 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 2, 2))))
	v609 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598+int32(4)+v605<<(uint(int32(1))%32))), 0, 2))))
	v611 = v609 & int32(16383)
	if v559&int32(255) == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v621 = v578 + (v600&int32(8191) + v611)
	v624 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581-int32(2))), 0, 2))))
	v625 = int32(8)
	v631 = (v624<<(uint(v625)%32) | int32(base.Ui32(v624)>>(uint(v625)%32))) & int32(65535)
	v633 = int32(0)
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v637 = (v633 - v635) & v581
	v638 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 42, 1))))
	if v638 < v633 {
		goto L120
	} else {
		goto L121
	}
L116:
	;
	if v611 == int32(0) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m, l5, l1, v581-v35, v611, int32(0))
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L18
	} else {
		goto L118
	}
L118:
	;
	goto L115
L119:
	;
	goto L113
L120:
	;
	if v624 == int32(0) {
		goto L119
	} else {
		goto L123
	}
L121:
	;
	v648 = v631
	v649 = int32(116)
	goto L122
L122:
	;
	if base.Ui32(v648) < base.Ui32(v649) {
		goto L119
	} else {
		goto L124
	}
L123:
	;
	v648 = (v635 - int32(1)) & (v631 + v581)
	v649 = int32(112)
	goto L122
L124:
	;
	v653 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637+int32(40))), 0, 2))))
	v654 = int32(8)
	if base.Ui32((v653<<(uint(v654)%32)|int32(base.Ui32(v653)>>(uint(v654)%32)))&int32(65535)) < base.Ui32(v648) {
		goto L119
	} else {
		goto L125
	}
L125:
	;
	v662 = int32(1)
	v664 = v648 + v637
	if v664&(v635-v662)&int32(65531) != int32(112) {
		v578 = v621
		v581 = v664
		v583 = v598
		v586 = v586 + v662
		goto L112
	} else {
		goto L126
	}
L126:
	;
	goto L119
L127:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 8, 4)))
	if v679 == int32(0) {
		v709 = v586
		v710 = v621
		goto L107
	} else {
		goto L128
	}
L128:
	;
	v689 = v679
	goto L129
L129:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v676, v689)
	mBase = m.M
	v705 = m.ExcPending
	if v705 != 0 {
		goto L18
	} else {
		goto L131
	}
L130:
	;
	v709 = v586
	v710 = v621
	goto L107
L131:
	;
	if v703 != 0 {
		v689 = v703
		goto L129
	} else {
		goto L132
	}
L132:
	;
	goto L130
L133:
	;
	v865 = int32(0)
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v881 = (v865 - v879) & v850
	v882 = v881 + v879
	v886 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881+int32(38))), 0, 2))))
	v887 = int32(8)
	v893 = (v886<<(uint(v887)%32) | int32(base.Ui32(v886)>>(uint(v887)%32))) & int32(65535)
	v895 = v893 << (uint(int32(1)) % 32)
	v896 = int32(-8) - v895
	v897 = v882 + v896
	v898 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 42, 1))))
	if v898 < v865 {
		goto L151
	} else {
		goto L152
	}
L134:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v743 = l0
	v746 = int32(0)
	goto L137
L135:
	;
	goto L136
L136:
	;
	v800 = l0
	v803 = int32(0)
	goto L143
L137:
	;
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743-int32(5))), 0, 1))))
	v762 = v760 & int32(15)
	if v762 != 0 {
		v850 = v743
		v851 = v762
		v853 = v746
		goto L133
	} else {
		goto L139
	}
L138:
	;
	v1421 = v250
	goto L1
L139:
	;
	v765 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743-int32(2))), 0, 2))))
	if v765 == int32(0) {
		v1421 = v250
		goto L1
	} else {
		goto L140
	}
L140:
	;
	v768 = int32(8)
	v776 = (v732 - int32(1)) & (v743 + (v765<<(uint(v768)%32)|int32(base.Ui32(v765)>>(uint(v768)%32)))&int32(65535))
	if base.Ui32(v776) < base.Ui32(int32(112)) {
		v1421 = v250
		goto L1
	} else {
		goto L141
	}
L141:
	;
	v782 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v783 = int32(8)
	if base.Ui32(v776) <= base.Ui32((v782<<(uint(v783)%32)|int32(base.Ui32(v782)>>(uint(v783)%32)))&int32(65535)) {
		v743 = v776 + v35
		v746 = v746 + int32(1)
		goto L137
	} else {
		goto L142
	}
L142:
	;
	goto L138
L143:
	;
	v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800-int32(6))), 0, 1))))
	v819 = v817 & int32(15)
	if v819 != 0 {
		v850 = v800
		v851 = v819
		v853 = v803
		goto L133
	} else {
		goto L145
	}
L144:
	;
	v1421 = v250
	goto L1
L145:
	;
	v822 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800-int32(2))), 0, 2))))
	v823 = int32(8)
	v829 = (v822<<(uint(v823)%32) | int32(base.Ui32(v822)>>(uint(v823)%32))) & int32(65535)
	if base.Ui32(v829) < base.Ui32(int32(116)) {
		v1421 = v250
		goto L1
	} else {
		goto L146
	}
L146:
	;
	v835 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(40))), 0, 2))))
	v836 = int32(8)
	if base.Ui32(v829) <= base.Ui32((v835<<(uint(v836)%32)|int32(base.Ui32(v835)>>(uint(v836)%32)))&int32(65535)) {
		v800 = v829 + v35
		v803 = v803 + int32(1)
		goto L143
	} else {
		goto L147
	}
L147:
	;
	goto L144
L148:
	;
	v1161 = v1153 + int32(1)
	if base.Ui32(v1161) < base.Ui32(int32(2)) {
		v1421 = v250
		goto L1
	} else {
		goto L196
	}
L149:
	;
	goto L148
L150:
	;
	v1018 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 2))))
	v1019 = v1005 - v881
	v1020 = int32(8)
	v1026 = v1019<<(uint(v1020)%32) | int32(base.Ui32(v1019&int32(65280))>>(uint(v1020)%32))
	if v1018 == v1026&int32(65535) {
		v1131 = v896
		goto L173
	} else {
		goto L174
	}
L151:
	;
	v907 = v850
	goto L154
L152:
	;
	goto L153
L153:
	;
	v960 = v850
	goto L164
L154:
	;
	v922 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907-int32(5))), 0, 1))))
	if v922&int32(15) != 0 {
		v1005 = v907
		goto L150
	} else {
		goto L156
	}
L155:
	;
	v1153 = v925
	goto L149
L156:
	;
	v925 = int32(-1)
	v928 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907-int32(2))), 0, 2))))
	if v928 == int32(0) {
		v1153 = v925
		goto L149
	} else {
		goto L157
	}
L157:
	;
	v931 = int32(8)
	v939 = (v879 - int32(1)) & (v907 + (v928<<(uint(v931)%32)|int32(base.Ui32(v928)>>(uint(v931)%32)))&int32(65535))
	if base.Ui32(v939) < base.Ui32(int32(112)) {
		v1153 = v925
		goto L149
	} else {
		goto L158
	}
L158:
	;
	v944 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881+int32(40))), 0, 2))))
	v945 = int32(8)
	if base.Ui32(v939) <= base.Ui32((v944<<(uint(v945)%32)|int32(base.Ui32(v944)>>(uint(v945)%32)))&int32(65535)) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v953 = v939 + v881
	goto L161
L160:
	;
	v953 = int32(0)
	goto L161
L161:
	;
	if base.Ui32(v953) < base.Ui32(v881+int32(112)) {
		v1153 = v925
		goto L149
	} else {
		goto L162
	}
L162:
	;
	if base.Ui32(v953) < base.Ui32(v897) {
		v907 = v953
		goto L154
	} else {
		goto L163
	}
L163:
	;
	goto L155
L164:
	;
	v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960-int32(6))), 0, 1))))
	if v975&int32(15) != 0 {
		v1005 = v960
		goto L150
	} else {
		goto L166
	}
L165:
	;
	v1153 = v978
	goto L149
L166:
	;
	v978 = int32(-1)
	v981 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960-int32(2))), 0, 2))))
	v982 = int32(8)
	v988 = (v981<<(uint(v982)%32) | int32(base.Ui32(v981)>>(uint(v982)%32))) & int32(65535)
	if base.Ui32(v988) < base.Ui32(int32(116)) {
		v1153 = v978
		goto L149
	} else {
		goto L167
	}
L167:
	;
	v993 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881+int32(40))), 0, 2))))
	v994 = int32(8)
	if base.Ui32(v988) <= base.Ui32((v993<<(uint(v994)%32)|int32(base.Ui32(v993)>>(uint(v994)%32)))&int32(65535)) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v1002 = v988 + v881
	goto L170
L169:
	;
	v1002 = int32(0)
	goto L170
L170:
	;
	if base.Ui32(v1002) < base.Ui32(v881+int32(116)) {
		v1153 = v978
		goto L149
	} else {
		goto L171
	}
L171:
	;
	if base.Ui32(v1002) < base.Ui32(v897) {
		v960 = v1002
		goto L164
	} else {
		goto L172
	}
L172:
	;
	goto L165
L173:
	;
	v1153 = int32(base.Ui32(int32(-10)-v1131) >> (uint(int32(1)) % 32))
	goto L149
L174:
	;
	v1030 = int32(-1)
	if v886 == int32(256) {
		v1153 = v1030
		goto L149
	} else {
		goto L175
	}
L175:
	;
	v1034 = v895 - int32(4)
	v1035 = int32(1)
	v1040 = (int32(base.Ui32(v1034)>>(uint(v1035)%32)) + v1035) & int32(3)
	if v1040 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v1131 = v1050 - int32(6)
	goto L173
L177:
	;
	v1050 = int32(0) - v893<<(uint(int32(1))%32)
	v1052 = v1040
	goto L180
L178:
	;
	v1072 = v896
	goto L179
L179:
	;
	if base.Ui32(v1034) < base.Ui32(int32(6)) {
		v1153 = v1030
		goto L149
	} else {
		goto L184
	}
L180:
	;
	v1063 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050+(v882-int32(6)))), 0, 2))))
	if v1063 == v1026&int32(65535) {
		goto L176
	} else {
		goto L182
	}
L181:
	;
	v1072 = v1066 - int32(8)
	goto L179
L182:
	;
	v1066 = v1050 + int32(2)
	v1068 = v1052 - int32(1)
	if v1068 != 0 {
		v1050 = v1066
		v1052 = v1068
		goto L180
	} else {
		goto L183
	}
L183:
	;
	goto L181
L184:
	;
	v1089 = v1026 & int32(65535)
	v1091 = v1072 + int32(6)
	goto L187
L185:
	;
	v1131 = v1091 + int32(2)
	goto L173
L186:
	;
	v1131 = v1091 - int32(2)
	goto L173
L187:
	;
	v1103 = v1091 + v882
	v1106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103-int32(4))), 0, 2))))
	if v1089 != v1106 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	v1131 = v1091 - int32(4)
	goto L173
L189:
	;
	v1110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103-int32(2))), 0, 2))))
	if v1110 == v1089 {
		goto L186
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	goto L188
L192:
	;
	v1112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 2))))
	if v1112 == v1089 {
		v1131 = v1091
		goto L173
	} else {
		goto L193
	}
L193:
	;
	v1116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103+int32(2))), 0, 2))))
	if v1116 == v1089 {
		goto L185
	} else {
		goto L194
	}
L194:
	;
	v1119 = v1091 + int32(8)
	if v1119 != int32(-4) {
		v1091 = v1119
		goto L187
	} else {
		goto L195
	}
L195:
	;
	v1153 = v1030
	goto L149
L196:
	;
	v1166 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v35+int32(38), v1161)
	mBase = m.M
	v1167 = m.ExcPending
	if v1167 != 0 {
		goto L18
	} else {
		goto L197
	}
L197:
	;
	v1171 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v35+int32(48), int32(0))
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		goto L18
	} else {
		goto L198
	}
L198:
	;
	v1174 = v35 + int32(44)
	v1175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 2))))
	v1176 = l0 - v35
	v1177 = int32(8)
	v1179 = int32(65280)
	v1183 = v1176<<(uint(v1177)%32) | int32(base.Ui32(v1176&v1179)>>(uint(v1177)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v1183)
	v1185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 46, 2))))
	v1191 = v1185<<(uint(v1177)%32) | int32(base.Ui32(v1185)>>(uint(v1177)%32)) + v710
	v1198 = v1191<<(uint(v1177)%32) | int32(base.Ui32(v1191&v1179)>>(uint(v1177)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v1198)
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l5, l1, v1174, v24, int32(4))
	mBase = m.M
	v1202 = m.ExcPending
	if v1202 != 0 {
		goto L18
	} else {
		goto L199
	}
L199:
	;
	v1205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(54))), 0, 2))))
	v1206 = int32(8)
	v1214 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v37, (v1205<<(uint(v1206)%32)|int32(base.Ui32(v1205)>>(uint(v1206)%32)))&int32(65535)-v709)
	mBase = m.M
	v1215 = m.ExcPending
	if v1215 != 0 {
		goto L18
	} else {
		goto L200
	}
L200:
	;
	v1216 = int32(8)
	v1220 = v1175<<(uint(v1216)%32) | int32(base.Ui32(v1175)>>(uint(v1216)%32))
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1228 = v35 + v1222 - v1153<<(uint(int32(1))%32) - int32(10)
	v1229 = v851 - v853
	v1230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 42, 1))))
	if v1230 < int32(0) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	v1421 = int32(0)
	goto L1
L202:
	;
	v1234 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v1228, int32(112))
	mBase = m.M
	v1235 = m.ExcPending
	if v1235 != 0 {
		goto L18
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v1381 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v1228, int32(116))
	mBase = m.M
	v1382 = m.ExcPending
	if v1382 != 0 {
		goto L18
	} else {
		goto L237
	}
L205:
	;
	v1236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 107, 1))))
	v1239 = v1236&int32(-16) | v1229
	v1240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1240&int32(1) == int32(0) {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v1358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l5, l1, v397-int32(2), (v1358-v397+int32(112))&int32(65535))
	mBase = m.M
	v1365 = m.ExcPending
	if v1365 != 0 {
		goto L18
	} else {
		goto L231
	}
L207:
	;
	v1245 = int32(255)
	if v1236&v1245 == v1239&v1245 {
		goto L206
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	v1251 = v35 + int32(107)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 1))) = uint8(v1239)
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v1258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1258) {
		goto L212
	} else {
		goto L213
	}
L210:
	;
	goto L209
L211:
	;
	v1332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1332&int32(1) != 0 {
		goto L206
	} else {
		goto L229
	}
L212:
	;
	v1261 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v1261))
	goto L211
L213:
	;
	goto L214
L214:
	;
	v1264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v1266 = v1264 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1266)
	if v1264&int32(3) == int32(1) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	goto L211
L216:
	;
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v1272 == int32(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v1280 = v1277
	v1281 = v1272 << (uint(int32(3)) % 32)
	goto L218
L218:
	;
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 0, 4)))
	if v1284 != l1 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	goto L215
L220:
	;
	v1316 = int32(8)
	v1319 = v1281 - v1316
	if v1319 != 0 {
		v1280 = v1280 + v1316
		v1281 = v1319
		goto L218
	} else {
		goto L228
	}
L221:
	;
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280+int32(4))), 0, 4)))
	if v1288&int32(6) == int32(0) {
		goto L220
	} else {
		goto L222
	}
L222:
	;
	if v1288&int32(16) != 0 {
		goto L215
	} else {
		goto L223
	}
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280+int32(4))), 0, 4))) = v1288 | int32(16)
	v1300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v1300&int32(8) != 0 {
		goto L215
	} else {
		goto L224
	}
L224:
	;
	v1304 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v1305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v1304) < base.Ui64(int64(2)) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v1312 = int32(8)
	goto L227
L226:
	;
	v1312 = int32(0)
	goto L227
L227:
	;
	v1313 = v1305&int32(247) | v1312
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v1313)
	goto L211
L228:
	;
	goto L219
L229:
	;
	v1335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v1336 = int32(1)
	v1338 = v1251 - v1253
	v1341 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v1335, l1, v1336, v1336, v1338&int32(65535))
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L18
	} else {
		goto L230
	}
L230:
	;
	v1343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 1))) = uint8(v1343)
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 516, 4))) = v1341 - v1345 - int32(7)
	v1351 = v1338 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v1351)
	goto L206
L231:
	;
	v1367 = v554 - int32(2)
	if v1175 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v1371 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v1367, int32(0))
	mBase = m.M
	v1372 = m.ExcPending
	if v1372 != 0 {
		goto L18
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v1378 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v1367, (v1220+(v1373-v554))&int32(65535))
	mBase = m.M
	v1379 = m.ExcPending
	if v1379 != 0 {
		goto L18
	} else {
		goto L236
	}
L235:
	;
	goto L201
L236:
	;
	goto L201
L237:
	;
	v1385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 110, 1))))
	F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m, l5, l1, v35+int32(110), v1385&int32(240)|v1229&int32(255))
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L18
	} else {
		goto L238
	}
L238:
	;
	v1396 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l5, l1, v397-int32(2), int32(116))
	mBase = m.M
	v1397 = m.ExcPending
	if v1397 != 0 {
		goto L18
	} else {
		goto L239
	}
L239:
	;
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l5, l1, v554-int32(2), v1220&int32(65535))
	mBase = m.M
	v1403 = m.ExcPending
	if v1403 != 0 {
		goto L18
	} else {
		goto L240
	}
L240:
	;
	goto L201
}
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v233 int32
	_ = v233
	v6 = int32(0)
	v13 = m.G0
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27476068, 0, 1))))
	if v15 == v6 {
		v233 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13
	return v233
L2:
	;
	v19 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	if l2 == int32(-1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v222 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	v233 = v215
	goto L1
L4:
	;
	v142 = F___pthread_mutex_unlock(m, int32(27476036))
	mBase = m.M
	if v131 == int32(0) {
		v233 = v6
		goto L1
	} else {
		goto L34
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27476240, 0, 4)))
	v30 = v13 - (v23<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v30
	if v23 == int32(0) {
		v215 = v6
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v71 = l2 << (uint(int32(6)) % 32)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(27476284))), 0, 4)))
	v81 = v13 - (v74<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v81
	if v74 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27476236, 0, 4)))
	v39 = int32(0)
	v44 = v35
	v46 = v23
	goto L9
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4)))
	if v51&l3 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v131 = v67
	v137 = v30
	goto L4
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
	if v53 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v58 = int32(0)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v39<<(uint(int32(2))%32))), 0, 4))) = v58
	v67 = v39 + base.B2i32(v58 != int32(0))
	v69 = v46 - int32(1)
	if v69 != 0 {
		v39 = v67
		v44 = v44 + int32(4)
		v46 = v69
		goto L9
	} else {
		goto L17
	}
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4))) = v54 + int32(1)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v58 = v50
	goto L13
L17:
	;
	goto L10
L18:
	;
	v215 = v6
	goto L3
L19:
	;
	goto L20
L20:
	;
	v86 = v71 + int32(27476272)
	v90 = int32(0)
	v95 = v6
	goto L21
L21:
	;
	v100 = int32(0)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
	if base.Ui32(v95) < base.Ui32(v102) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v131 = v124
	v137 = v81
	goto L4
L23:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 4)))
	if v110&l3 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v95*int32(12))), 8, 4)))
	v109 = v108
	goto L26
L25:
	;
	v109 = v100
	goto L26
L26:
	;
	goto L23
L27:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	if v112 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v117 = v100
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v90<<(uint(int32(2))%32))), 0, 4))) = v117
	v124 = v90 + base.B2i32(v117 != int32(0))
	v126 = v95 + int32(1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
	if base.Ui32(v126) < base.Ui32(v127) {
		v90 = v124
		v95 = v126
		goto L21
	} else {
		goto L33
	}
L30:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4))) = v113 + int32(1)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v117 = v109
	goto L29
L33:
	;
	goto L22
L34:
	;
	v152 = v137
	v153 = v131 - int32(1)
	goto L35
L35:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v160 = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, v159, l4)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v173 = F___pthread_mutex_lock(m, int32(27476036))
	mBase = m.M
	v176 = v131
	v182 = v137
	goto L42
L37:
	;
	goto L36
L38:
	;
	return int32(0)
L39:
	;
	if v160 != 0 {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	if v153 != 0 {
		v152 = v152 + int32(4)
		v153 = v153 - int32(1)
		goto L35
	} else {
		goto L41
	}
L41:
	;
	goto L37
L42:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v186 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	F__ZL12reap_pluginsv(m)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L38
	} else {
		goto L50
	}
L44:
	;
	v206 = v176 - int32(1)
	if v206 != 0 {
		v176 = v206
		v182 = v182 + int32(4)
		goto L42
	} else {
		goto L49
	}
L45:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 4)))
	if v189 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 28, 4)))
	v194 = v192 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 28, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 24, 4)))
	if v196 != int32(2) {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	if v194 != 0 {
		goto L44
	} else {
		goto L48
	}
L48:
	;
	v200 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27477040, 0, 1))) = uint8(v200)
	goto L44
L49:
	;
	goto L43
L50:
	;
	v215 = base.B2i32(v160 != int32(0))
	goto L3
}
