package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z10copy_funcsPP4ItemPK3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v45
L2:
	;
	v8 = l0 + int32(4)
	v10 = v5
	goto L5
L3:
	;
	goto L4
L4:
	;
	v45 = int32(0)
	goto L1
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v34 != 0 {
		v8 = v8 + int32(4)
		v10 = v34
		goto L5
	} else {
		goto L16
	}
L8:
	;
	return int32(0)
L9:
	;
	if v14 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 1))))
	if v20&int32(2) != 0 {
		goto L7
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v23 = int32(1)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 372, 4)))
	m.T0[v26].(func(*base.Module, int32, int32))(m, v10, v23)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 556, 4)))
	if v30 == int32(5) {
		v45 = v23
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L7
L16:
	;
	goto L6
}
func F__Z10free_itemsP4Item(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v3 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 24, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	m.T0[v11].(func(*base.Module, int32))(m, v3)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if v5 != 0 {
		v3 = v5
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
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
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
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
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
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
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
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
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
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
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	v9 = int32(0)
	v11, v11__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(96)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = int32(18519724)
	base.Simd_p_v128_store(m, v14, int32(76), v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 2))) = uint16(v9)
	goto L3
L1:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 1))))
	if v388 == int32(1) {
		goto L132
	} else {
		goto L133
	}
L2:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v368 != int32(1) {
		goto L1
	} else {
		goto L126
	}
L3:
	;
	if l3 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v354 != int32(1) {
		goto L1
	} else {
		goto L120
	}
L5:
	;
	v335 = int32(m.ExcTag)
	v336 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 1))))
	if v339 == int32(1) {
		goto L111
	} else {
		goto L112
	}
L6:
	;
	v29 = F__ZN6String6appendEPKcm(m, v14+int32(72), int32(8714216), int32(3))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v34 = l2 * int32(12)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 27750176, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 27750180, 4)))
	v37 = F__ZN6String6appendEPKcm(m, v14+int32(72), v35, v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	v40 = v14 + int32(76)
	if l1 != int32(1912) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if l1 == int32(4220) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = int32(18519724)
	base.Simd_p_v128_store(m, v14, int32(52), v11, v11__h)
	v255 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 2))) = uint16(v255)
	goto L82
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = int32(18519724)
	base.Simd_p_v128_store(m, v14, int32(52), v11, v11__h)
	v49 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 2))) = uint16(v49)
	goto L17
L15:
	;
	goto L16
L16:
	;
	v122 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 1))) = uint8(v122)
	v129 = F__ZN6String6appendEPKcm(m, v14+int32(72), v14+int32(48), int32(1))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L5
	} else {
		goto L46
	}
L17:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v55 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v14+int32(48), v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v103 = int32(m.ExcTag)
	v104 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v107 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L20:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 880, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	if v61 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v78 != 0 {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v71)), 0, 1))) = uint8(v73)
	goto L21
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	if base.Ui32(v60) < base.Ui32(v62) {
		v71 = v61
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v68 = F__ZN13Binary_string11realloc_rawEm(m, v14+int32(52), v60+int32(1))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v68 != 0 {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v71 = v70
	goto L22
L29:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v77
	F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(4220), v59, v14+int32(16))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L19
	} else {
		goto L37
	}
L30:
	;
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v86)), 0, 1))) = uint8(v88)
	goto L29
L31:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4)))
	if base.Ui32(v76) < base.Ui32(v79) {
		v86 = v78
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v83 = F__ZN13Binary_string11realloc_rawEm(m, v40, v76+int32(1))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L19
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	if v83 != 0 {
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	v86 = v85
	goto L30
L37:
	;
	goto L2
L38:
	;
	v110 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))) = uint8(v110)
	goto L41
L39:
	;
	goto L40
L40:
	;
	{
		m.ExcTag = uint32(v103)
		m.ExcVals[0] = uint64(v104)
		m.ExcPending = 1
	}
	goto L5
L41:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	F_my_free(m, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L5
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	if l5 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v142 = int32(0)
	v143 = base.B2i32(l5 != v142)
	if l4 == v142 {
		v165 = v143
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v133 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v139 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v14+int32(72), v138, v133)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L5
	} else {
		goto L50
	}
L50:
	;
	goto L47
L51:
	;
	if l6 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L52:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v146 == int32(0) {
		v165 = v143
		goto L51
	} else {
		goto L53
	}
L53:
	;
	if l2 != int32(5) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v155 = F__ZN6String6appendEPKcm(m, v14+int32(72), int32(8799994), int32(1))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L5
	} else {
		goto L57
	}
L55:
	;
	v158 = v146
	goto L56
L56:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v163 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v14+int32(72), v162, v158)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L5
	} else {
		goto L58
	}
L57:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v158 = v157
	goto L56
L58:
	;
	v165 = int32(1)
	goto L51
L59:
	;
	if l7 != 0 {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	if v169 == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v172 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 1))) = uint8(v172)
	v179 = F__ZN6String6appendEPKcm(m, v14+int32(72), v14+int32(48), int32(1))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v185 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v14+int32(72), v183, v184)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	goto L59
L64:
	;
	v187 = int32(0)
	if base.B2i32(l6 == v187)&(v165^int32(1)) == v187 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	v209 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 1))) = uint8(v209)
	v216 = F__ZN6String6appendEPKcm(m, v14+int32(72), v14+int32(48), int32(1))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L5
	} else {
		goto L72
	}
L67:
	;
	v194 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 1))) = uint8(v194)
	v201 = F__ZN6String6appendEPKcm(m, v14+int32(72), v14+int32(48), int32(1))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	m.T0[v206].(func(*base.Module, int32, int32, int32))(m, l7, l0, v14+int32(72))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L5
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	goto L66
L72:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v219 = int32(1000)
	v222 = base.I32_div_u_s(l1-v219, v219)
	v223 = int32(2)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v222<<(uint(v223)%32))), 0, 4)))
	v228 = base.I32_rem_u_s(l1, v219)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v228<<(uint(v223)%32))), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v234 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v247
	F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, l1, v232, v14)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L5
	} else {
		goto L81
	}
L74:
	;
	v244 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v233)), 0, 1))) = uint8(v244)
	goto L73
L75:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4)))
	if base.Ui32(v233) < base.Ui32(v235) {
		v242 = v234
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v239 = F__ZN13Binary_string11realloc_rawEm(m, v40, v233+int32(1))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L5
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	if v239 != 0 {
		goto L73
	} else {
		goto L80
	}
L80:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	v242 = v241
	goto L74
L81:
	;
	goto L1
L82:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	m.T0[v260].(func(*base.Module, int32, int32, int32))(m, l7, l0, v14+int32(48))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L4
L84:
	;
	v309 = int32(m.ExcTag)
	v310 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v313 == int32(1) {
		goto L103
	} else {
		goto L104
	}
L85:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 3648, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	if v267 != 0 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if v284 != 0 {
		goto L96
	} else {
		goto L97
	}
L87:
	;
	v279 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v277)), 0, 1))) = uint8(v279)
	goto L86
L88:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	if base.Ui32(v266) < base.Ui32(v268) {
		v277 = v267
		goto L87
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v274 = F__ZN13Binary_string11realloc_rawEm(m, v14+int32(52), v266+int32(1))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L84
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	if v274 != 0 {
		goto L86
	} else {
		goto L93
	}
L93:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v277 = v276
	goto L87
L94:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v283
	F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1912), v265, v14+int32(32))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L84
	} else {
		goto L102
	}
L95:
	;
	v294 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+v292)), 0, 1))) = uint8(v294)
	goto L94
L96:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4)))
	if base.Ui32(v282) < base.Ui32(v285) {
		v292 = v284
		goto L95
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v289 = F__ZN13Binary_string11realloc_rawEm(m, v40, v282+int32(1))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L84
	} else {
		goto L100
	}
L99:
	;
	goto L98
L100:
	;
	if v289 != 0 {
		goto L94
	} else {
		goto L101
	}
L101:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	v292 = v291
	goto L95
L102:
	;
	goto L83
L103:
	;
	v316 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))) = uint8(v316)
	goto L106
L104:
	;
	goto L105
L105:
	;
	{
		m.ExcTag = uint32(v309)
		m.ExcVals[0] = uint64(v310)
		m.ExcPending = 1
	}
	goto L5
L106:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	F_my_free(m, v318)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L105
L108:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L5
	} else {
		goto L110
	}
L109:
	;
	goto L107
L110:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L111:
	;
	v342 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 1))) = uint8(v342)
	goto L114
L112:
	;
	goto L113
L113:
	;
	{
		m.ExcTag = uint32(v335)
		m.ExcVals[0] = uint64(v336)
		m.ExcPending = 1
	}
	goto L118
L114:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	F_my_free(m, v344)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L113
L116:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	goto L115
L118:
	;
	return
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L120:
	;
	v357 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))) = uint8(v357)
	goto L121
L121:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	F_my_free(m, v359)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L118
	} else {
		goto L125
	}
L124:
	;
	goto L1
L125:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L126:
	;
	v371 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))) = uint8(v371)
	goto L127
L127:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	F_my_free(m, v373)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L1
L129:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L118
	} else {
		goto L131
	}
L130:
	;
	goto L128
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	v391 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 1))) = uint8(v391)
	goto L135
L133:
	;
	goto L134
L134:
	;
	m.G0 = v14 + int32(96)
	return
L135:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	F_my_free(m, v393)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	goto L134
L137:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L118
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 8))) = int64(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4))) = l1 & int32(-497)
	if l1&int32(8) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v132 = int32(0)
	v134 = F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t(m, v132, v132, l3, l2)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L13
	} else {
		goto L36
	}
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v25 = v23 + int32(160)
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 4)))
	goto L6
L3:
	;
	goto L4
L4:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v80 = v78 + int32(160)
	v81 = m.G1
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(4))), 0, 4)))
	goto L24
L5:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	if base.Ui32(v56) <= base.Ui32(v55) {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	v31 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(292), 4)))))
	if v29 == v31 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 288, 4))) = v33 + int32(1)
	goto L5
L8:
	;
	goto L9
L9:
	;
	v37 = int32(0)
	v40 = base.AtomicRmwCmpxchg32(m, v25, v37, v37, int32(3))
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v25)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v47 = base.AtomicRmwOr32(m, v23, int32(284), int32(-2147483648))
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	return int32(0)
L14:
	;
	goto L12
L15:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v25, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(292), 4))), uint32(v29))
	goto L5
L18:
	;
	goto L17
L19:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l4+int32(20), l4+int32(32), int32(8))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L13
	} else {
		goto L22
	}
L20:
	;
	v66 = v55
	goto L21
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v70 = v67 + v66<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v25
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v74 + int32(1)
	v127 = l1
	goto L1
L22:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v66 = v65
	goto L21
L23:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	if base.Ui32(v103) <= base.Ui32(v102) {
		goto L32
	} else {
		goto L33
	}
L24:
	;
	v86 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v78, int32(292), 4)))))
	if v84 == v86 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 288, 4))) = v88 + int32(65536)
	goto L23
L26:
	;
	goto L27
L27:
	;
	v92 = int32(0)
	v95 = base.AtomicRmwCmpxchg32(m, v80, v92, v92, int32(3))
	if v95 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v80)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L13
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 288, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v78, int32(292), 4))), uint32(v84))
	goto L23
L31:
	;
	goto L30
L32:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l4+int32(20), l4+int32(32), int32(8))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L13
	} else {
		goto L35
	}
L33:
	;
	v113 = v102
	goto L34
L34:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v119 = v116 + v113<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4))) = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v80
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v123 + int32(1)
	v127 = l1 | int32(16)
	goto L1
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v113 = v112
	goto L34
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v134
	if l3 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v138 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 85, 1))) = uint8(v138)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 72, 4))) = l3
	v142 = l3
	goto L39
L38:
	;
	v142 = int32(0)
	goto L39
L39:
	;
	v145 = F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m, l2, v142, l0, v127, l4, int32(13), int32(0))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L13
	} else {
		goto L40
	}
L40:
	;
	if v145 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	return int32(1)
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = int32(3)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 36, 4)))
	v155 = int32(1)
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v154&v155-int32(6))), 0, 1))))
	v162 = v160 & int32(32)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	switch (v164-v155)&v151&int32(65535) - int32(99) {
	case 0, 2:
		goto L46
	default:
		goto L47
	}
L44:
	;
	return v216
L45:
	;
	if v127&int32(8) != 0 {
		goto L57
	} else {
		goto L58
	}
L46:
	;
	if v127&int32(256) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 2))))
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if v174 != v175 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	if v127&int32(384) == int32(0) {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	if v162 == int32(0) {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	v194 = int32(1)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l4, v194, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L13
	} else {
		goto L54
	}
L52:
	;
	if v162 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v190 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 88, 1))) = uint8(v190)
	v192 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 2))) = uint16(v192)
	goto L51
L54:
	;
	v202 = F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t(m, l0, int32(13), l2, int32(0), v127, int32(1), l4)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L13
	} else {
		goto L55
	}
L55:
	;
	if v202 == int32(0) {
		v216 = v194
		goto L44
	} else {
		goto L56
	}
L56:
	;
	goto L45
L57:
	;
	return int32(0)
L58:
	;
	goto L59
L59:
	;
	v211 = int32(0)
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l4, v211, int32(1))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L13
	} else {
		goto L60
	}
L60:
	;
	v216 = v211
	goto L44
}
func F__Z10view_checkP3THDP10TABLE_LISTP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v77 int64
	_ = v77
	var v82 int32
	_ = v82
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = int32(-1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v10 == int32(0) {
		v82 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(48)
	return v82
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	if v13 != int32(32) {
		v82 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	F__ZN10TABLE_LIST8calc_md5EPc(m, l1, v7)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 364, 4)))
	goto L8
L6:
	;
	if v62-v64 != 0 {
		v82 = int32(-8)
		goto L1
	} else {
		goto L21
	}
L8:
	;
	goto L9
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if v28 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	goto L6
L11:
	;
	v60 = v21
	v62 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v36 = v7 + int32(1)
	v37 = v21
	v38 = int32(31)
	v39 = v28
	goto L15
L14:
	;
	v60 = v56
	v62 = v58
	goto L10
L15:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v39 != v41 {
		v56 = v37
		v58 = v39
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v56 = v50
	v58 = int32(0)
	goto L14
L17:
	;
	if v41 == int32(0) {
		v56 = v37
		v58 = v39
		goto L14
	} else {
		goto L18
	}
L18:
	;
	if v38 == int32(0) {
		v56 = v37
		v58 = v39
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v47 = int32(1)
	v50 = v37 + v47
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	if v51 != 0 {
		v36 = v36 + v47
		v37 = v50
		v38 = v38 - v47
		v39 = v51
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v72&int32(2) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v82 = int32(0)
	goto L1
L23:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 432, 8)))
	if v77 != int64(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v82 = int32(-10)
	goto L1
}
