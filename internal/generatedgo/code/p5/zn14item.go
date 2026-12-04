package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Item_bool_func11get_mm_leafEP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v7 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v8 != 0 {
		v22 = v7
		return v22
	} else {
		v10 = l4 - int32(2)
		if base.Ui32(v10) <= base.Ui32(int32(5)) {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16764916, 1))))
			v14 = v13
		} else {
			v14 = v7
		}
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 560, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, l1, l3, l0, v14, l5)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v22 = v17
			return v22
		}
	}
}
func F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v199 int32
	_ = v199
	var v215 int32
	_ = v215
	var v227 int64
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v267 int64
	_ = v267
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v385 int64
	_ = v385
	var v387 int64
	_ = v387
	var v396 int32
	_ = v396
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v418 int64
	_ = v418
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	v6 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v22 != v23 {
		v427 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v427
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if l4 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v26 == v25 {
		v427 = v6
		goto L1
	} else {
		goto L10
	}
L4:
	;
	v43 = int64(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 236, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int64)(m, l4)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if v31&(v35|v36^int64(-1)) != int64(0) {
		v427 = v6
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v43 = v31
	goto L3
L10:
	;
	v50 = v6
	v54 = v26
	v57 = v6
	v60 = v6
	goto L11
L11:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 144, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, l2, v62)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	if v396 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L13:
	;
	v409 = v54 + int32(20)
	if v409 != v25 {
		v50 = v396
		v54 = v409
		v57 = v403
		v60 = v406
		goto L11
	} else {
		goto L93
	}
L14:
	;
	if v65 == int32(0) {
		v396 = v50
		v403 = v57
		v406 = v60
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v50 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L19
L17:
	;
	v215 = v50
	goto L18
L18:
	;
	if l4 != 0 {
		goto L47
	} else {
		goto L48
	}
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
	v74 = F_alloc_root(m, v72, int32(80))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v74 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L7
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v427 = int32(0)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(3)
	v89 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v89
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v89
	if v85 == v89 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v199 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 56, 4))) = v199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 40, 4))) = v199
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 36, 4))) = v74 + int32(32)
	v215 = v74
	goto L18
L28:
	;
	v100 = F_alloc_root(m, v86, v85<<(uint(int32(2))%32))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	if v100 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	if v104 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L39
L32:
	;
	v105 = int32(0)
	v113 = v105
	v115 = v105
	goto L35
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v100
	goto L31
L35:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v113)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v100)), 0, 4))) = v127
	v132 = v115 + int32(1)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	if base.Ui32(v132) < base.Ui32(v133) {
		v113 = v113 + int32(4)
		v115 = v132
		goto L35
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v100
	if v85 == v133 {
		goto L27
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	goto L31
L39:
	;
	v178 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v74+int32(4), v20+int32(8))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L7
	} else {
		goto L41
	}
L40:
	;
	goto L27
L41:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	if v85 != v180 {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 3, 1))) = uint8(v298)
	v303 = v298&int32(255) + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 6, 2))) = uint16(v303)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
	v306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+v306<<(uint(int32(2))%32))), 0, 4)))
	if v310 != 0 {
		goto L73
	} else {
		goto L74
	}
L44:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 20, 4))) = v233
	if v284 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L45:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 884, 4)))
	v281 = m.T0[v280].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v278, v54, l3, l4)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L7
	} else {
		goto L68
	}
L46:
	;
	goto L59
L47:
	;
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if v43&(v227^int64(-1)) != int64(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 20, 4))) = v235
	if v57 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L49
L51:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	v247 = F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m, l0, l1, v246, v54, l3, l4)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L7
	} else {
		goto L58
	}
L52:
	;
	v239 = int32(0)
	v241 = F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi(m, l0, v239, v239)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L7
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	if v60 == int32(0) {
		goto L45
	} else {
		goto L57
	}
L55:
	;
	if v241 != 0 {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L45
L57:
	;
	goto L51
L58:
	;
	v283 = int32(1)
	v284 = v247
	goto L44
L59:
	;
	v249 = m.G1
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(372))), 0, 4)))
	goto L62
L60:
	;
	if v254 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L7
	} else {
		goto L64
	}
L62:
	;
	v254 = F_thd_alloc(m, v252, int32(64))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	goto L60
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	v427 = int32(0)
	goto L1
L66:
	;
	goto L67
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 56, 8))) = int64(4294967298)
	v267 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 48, 8))) = v267
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 28, 8))) = v267
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 8))) = int64(4294967297)
	v273 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 6, 2))) = uint16(v273)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v273)
	v294 = v254
	v296 = v57
	v297 = v60
	goto L43
L68:
	;
	v283 = int32(0)
	v284 = v281
	goto L44
L69:
	;
	v396 = v215
	v403 = int32(1)
	v406 = v283
	goto L13
L70:
	;
	goto L71
L71:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 56, 4)))
	if v291 != 0 {
		v294 = v284
		v296 = int32(1)
		v297 = v283
		goto L43
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = int32(0)
	v427 = v215
	goto L1
L73:
	;
	v319 = v294
	v320 = v20 + int32(12)
	v321 = v310
	goto L76
L74:
	;
	v370 = v294
	v371 = v305
	v375 = v306
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+v375<<(uint(int32(2))%32))), 0, 4))) = v370
	v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 24, 8)))
	v387 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 24, 8))) = v385 | int64(1)<<(uint(v387)%64)
	v396 = v215
	v403 = v296
	v406 = v297
	goto L13
L76:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 3, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 3, 1))))
	if base.Ui32(v330) < base.Ui32(v331) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	if v343 != 0 {
		goto L86
	} else {
		goto L87
	}
L78:
	;
	if v341 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v321
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 48, 4)))
	v341 = v319
	v342 = v321 + int32(48)
	v343 = v336
	goto L78
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v319
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 48, 4)))
	v341 = v340
	v342 = v319 + int32(48)
	v343 = v321
	goto L78
L82:
	;
	v345 = v343
	goto L84
L83:
	;
	v345 = int32(0)
	goto L84
L84:
	;
	if v345 != 0 {
		v319 = v341
		v320 = v342
		v321 = v343
		goto L76
	} else {
		goto L85
	}
L85:
	;
	goto L77
L86:
	;
	v346 = v343
	goto L88
L87:
	;
	v346 = v341
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v346
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 48, 4)))
	if v350 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4)))
	v370 = v348
	v371 = v363
	v375 = v362
	goto L75
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 60, 4))) = int32(1)
	goto L89
L91:
	;
	goto L92
L92:
	;
	v356 = F__ZL28update_weight_for_single_argP7SEL_ARG(m, v350)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 60, 4))) = v356 + int32(1)
	goto L89
L93:
	;
	goto L12
L94:
	;
	v427 = int32(0)
	goto L1
L95:
	;
	goto L96
L96:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 32, 4)))
	if v414 != int32(18586424) {
		v427 = v396
		goto L1
	} else {
		goto L97
	}
L97:
	;
	v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 24, 8)))
	if v418 == int64(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v421 = int32(0)
	goto L100
L99:
	;
	v421 = v396
	goto L100
L100:
	;
	v427 = v421
	goto L1
}
func F__ZN14Item_cache_row4addrEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	return v3 + l1<<(uint(int32(2))%32)
}
func F__ZN14Item_cache_row7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(1)
	F_my_error(m, int32(1241), int32(0), v5)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		m.G0 = v5 + int32(16)
		return int32(0)
	}
}
func F__ZN14Item_composite8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v8 int32
	_ = v8
	F__ZN14Item_composite19illegal_method_callEPKc(m)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return int32(1)
	}
}
func F__ZN14Item_field_row13element_indexEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+l1<<(uint(int32(2))%32))), 0, 4)))
	return v7
}
func F__ZN14Item_func_asin8val_realEv(m *base.Module, l0 int32) float64 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 float64
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 float64
	_ = v21
	var v24 float64
	_ = v24
	var v26 int32
	_ = v26
	var v29 float64
	_ = v29
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v62 float64
	_ = v62
	var v96 float64
	_ = v96
	var v100 float64
	_ = v100
	var v131 float64
	_ = v131
	var v132 float64
	_ = v132
	var v137 float64
	_ = v137
	var v142 float64
	_ = v142
	var v146 float64
	_ = v146
	var v155 float64
	_ = v155
	var v164 float64
	_ = v164
	var v168 float64
	_ = v168
	var v169 float64
	_ = v169
	var v177 float64
	_ = v177
	var v178 int32
	_ = v178
	var v182 float64
	_ = v182
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) float64)(m, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return float64(0)
	} else {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v13
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))))
		if v20 != 0 {
			v178 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v178)
			v182 = float64(0)
		} else {
			v21 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
			if base.F64_lt(v21, float64(-1)) != 0 {
				v178 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v178)
				v182 = float64(0)
			} else {
				v24 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
				v26 = base.F64_gt(v24, float64(1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
				if v26 != 0 {
					v182 = float64(0)
				} else {
					v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
					v35 = base.I64_reinterpret_f64(v29)
					v40 = base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(int64(32))%64))) & int32(2147483647)
					if base.Ui32(int32(1072693248)) <= base.Ui32(v40) {
						if base.I32_wrap_i64(v35)|(v40-int32(1072693248)) == int32(0) {
							v177 = base.F64_add(base.F64_mul(v29, float64(1.5707963267948966)), float64(7.52316384526264e-37))
						} else {
							v177 = base.F64_div(float64(0), base.F64_sub(v29, v29))
						}
					} else {
						if base.Ui32(v40) <= base.Ui32(int32(1071644671)) {
							if base.Ui32(v40+int32(-1048576)) < base.Ui32(int32(1044381696)) {
								v169 = v29
								v177 = v169
							} else {
								v62 = base.F64_mul(v29, v29)
								v177 = base.F64_add(base.F64_mul(v29, base.F64_div(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, base.F64_add(base.F64_mul(v62, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), v29)
							}
						} else {
							v96 = float64(1)
							v100 = base.F64_mul(base.F64_sub(v96, base.F64_abs(v29)), float64(0.5))
							v131 = base.F64_div(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, base.F64_add(base.F64_mul(v100, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), v96))
							v132 = base.F64_sqrt(v100)
							if base.Ui32(int32(1072640819)) <= base.Ui32(v40) {
								v137 = base.F64_add(base.F64_mul(v132, v131), v132)
								v164 = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(v137, v137), float64(-6.123233995736766e-17)))
							} else {
								v142 = float64(0.7853981633974483)
								v146 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v132) & int64(-4294967296))
								v155 = base.F64_div(base.F64_sub(v100, base.F64_mul(v146, v146)), base.F64_add(v132, v146))
								v164 = base.F64_add(base.F64_sub(base.F64_sub(v142, base.F64_add(v146, v146)), base.F64_sub(base.F64_mul(base.F64_add(v132, v132), v131), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(v155, v155)))), v142)
							}
							if v35 < int64(0) {
								v168 = base.F64_neg(v164)
							} else {
								v168 = v164
							}
							v169 = v168
							v177 = v169
						}
					}
					v182 = v177
				}
			}
		}
		m.G0 = v7 + int32(16)
		return v182
	}
}
func F__ZN14Item_func_atan8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 float64
	_ = v2
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 float64
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 float64
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v57 int64
	_ = v57
	var v62 int32
	_ = v62
	var v73 float64
	_ = v73
	var v104 float64
	_ = v104
	var v105 int32
	_ = v105
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v121 float64
	_ = v121
	var v138 float64
	_ = v138
	var v145 int32
	_ = v145
	var v146 float64
	_ = v146
	var v149 float64
	_ = v149
	var v152 float64
	_ = v152
	var v156 float64
	_ = v156
	var v157 float64
	_ = v157
	var v169 float64
	_ = v169
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v205 float64
	_ = v205
	var v221 float64
	_ = v221
	var v228 int64
	_ = v228
	var v233 int32
	_ = v233
	var v244 float64
	_ = v244
	var v275 float64
	_ = v275
	var v276 int32
	_ = v276
	var v277 float64
	_ = v277
	var v278 float64
	_ = v278
	var v292 float64
	_ = v292
	var v309 float64
	_ = v309
	var v316 int32
	_ = v316
	var v317 float64
	_ = v317
	var v320 float64
	_ = v320
	var v323 float64
	_ = v323
	var v327 float64
	_ = v327
	var v328 float64
	_ = v328
	var v340 float64
	_ = v340
	var v341 float64
	_ = v341
	var v355 float64
	_ = v355
	var v356 float64
	_ = v356
	var v365 float64
	_ = v365
	var v373 int32
	_ = v373
	var v382 int64
	_ = v382
	var v387 int32
	_ = v387
	var v398 float64
	_ = v398
	var v429 float64
	_ = v429
	var v430 int32
	_ = v430
	var v431 float64
	_ = v431
	var v432 float64
	_ = v432
	var v446 float64
	_ = v446
	var v463 float64
	_ = v463
	var v470 int32
	_ = v470
	var v471 float64
	_ = v471
	var v474 float64
	_ = v474
	var v477 float64
	_ = v477
	var v481 float64
	_ = v481
	var v482 float64
	_ = v482
	var v494 float64
	_ = v494
	var v501 float64
	_ = v501
	v2 = float64(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) float64)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return float64(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v21)
		if v21 != 0 {
			v501 = v2
			return v501
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if v23 == int32(2) {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32) float64)(m, v26)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return float64(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
					if v33 != 0 {
						v501 = v2
						return v501
					} else {
						if base.F64_eq(v29, v29)&base.F64_eq(v15, v15) == int32(0) {
							v365 = base.F64_add(v15, v29)
						} else {
							v41 = base.I64_reinterpret_f64(v29)
							v44 = base.I32_wrap_i64(int64(base.Ui64(v41) >> (uint(int64(32)) % 64)))
							v47 = base.I32_wrap_i64(v41)
							if v44-int32(1072693248)|v47 == int32(0) {
								v57 = base.I64_reinterpret_f64(v15)
								v62 = base.I32_wrap_i64(int64(base.Ui64(v57)>>(uint(int64(32))%64))) & int32(2147483647)
								if base.Ui32(int32(1141899264)) <= base.Ui32(v62) {
									if base.F64_ne(v15, v15) != 0 {
										v157 = v15
										v169 = v157
									} else {
										v169 = base.F64_copysign(float64(1.5707963267948966), v15)
									}
								} else {
									if base.Ui32(v62) <= base.Ui32(int32(1071382527)) {
										if base.Ui32(int32(1044381696)) <= base.Ui32(v62) {
											v104 = v15
											v105 = int32(-1)
											v106 = base.F64_mul(v104, v104)
											v107 = base.F64_mul(v106, v106)
											v121 = base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
											v138 = base.F64_mul(v106, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
											if base.Ui32(v62) <= base.Ui32(int32(1071382527)) {
												v169 = base.F64_sub(v104, base.F64_mul(v104, base.F64_add(v121, v138)))
											} else {
												v145 = v105 << (uint(int32(3)) % 32)
												v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16356096, 8)))
												v149 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16356128, 8)))
												v152 = base.F64_sub(v146, base.F64_sub(base.F64_sub(base.F64_mul(v104, base.F64_add(v121, v138)), v149), v104))
												if v57 < int64(0) {
													v156 = base.F64_neg(v152)
												} else {
													v156 = v152
												}
												v157 = v156
												v169 = v157
											}
										} else {
											v157 = v15
											v169 = v157
										}
									} else {
										v73 = base.F64_abs(v15)
										if base.Ui32(v62) <= base.Ui32(int32(1072889855)) {
											if base.Ui32(v62) <= base.Ui32(int32(1072037887)) {
												v104 = base.F64_div(base.F64_add(base.F64_add(v73, v73), float64(-1)), base.F64_add(v73, float64(2)))
												v105 = int32(0)
											} else {
												v104 = base.F64_div(base.F64_add(v73, float64(-1)), base.F64_add(v73, float64(1)))
												v105 = int32(1)
											}
										} else {
											if base.Ui32(v62) <= base.Ui32(int32(1073971199)) {
												v104 = base.F64_div(base.F64_add(v73, float64(-1.5)), base.F64_add(base.F64_mul(v73, float64(1.5)), float64(1)))
												v105 = int32(2)
											} else {
												v104 = base.F64_div(float64(-1), v73)
												v105 = int32(3)
											}
										}
										v106 = base.F64_mul(v104, v104)
										v107 = base.F64_mul(v106, v106)
										v121 = base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
										v138 = base.F64_mul(v106, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, base.F64_add(base.F64_mul(v107, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
										if base.Ui32(v62) <= base.Ui32(int32(1071382527)) {
											v169 = base.F64_sub(v104, base.F64_mul(v104, base.F64_add(v121, v138)))
										} else {
											v145 = v105 << (uint(int32(3)) % 32)
											v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16356096, 8)))
											v149 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16356128, 8)))
											v152 = base.F64_sub(v146, base.F64_sub(base.F64_sub(base.F64_mul(v104, base.F64_add(v121, v138)), v149), v104))
											if v57 < int64(0) {
												v156 = base.F64_neg(v152)
											} else {
												v156 = v152
											}
											v157 = v156
											v169 = v157
										}
									}
								}
								v365 = v169
							} else {
								v173 = int32(base.Ui32(v44)>>(uint(int32(30))%32)) & int32(2)
								v174 = base.I64_reinterpret_f64(v15)
								v178 = v173 | base.I32_wrap_i64(int64(base.Ui64(v174)>>(uint(int64(63))%64)))
								v183 = base.I32_wrap_i64(int64(base.Ui64(v174)>>(uint(int64(32))%64))) & int32(2147483647)
								if v183|base.I32_wrap_i64(v174) == int32(0) {
									switch v178 - int32(2) {
									case 0:
										v365 = float64(3.141592653589793)
									case 1:
										v365 = float64(-3.141592653589793)
									default:
										v356 = v15
										v365 = v356
									}
								} else {
									v195 = v44 & int32(2147483647)
									if v195|v47 == int32(0) {
										v365 = base.F64_copysign(float64(1.5707963267948966), v15)
									} else {
										if v195 == int32(2146435072) {
											if v183 != int32(2146435072) {
												v355 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178<<(uint(int32(3))%32))), 16356192, 8)))
												v356 = v355
												v365 = v356
											} else {
												v205 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178<<(uint(int32(3))%32))), 16356160, 8)))
												v365 = v205
											}
										} else {
											if base.B2i32(v183 != int32(2146435072))&base.B2i32(base.Ui32(v183) <= base.Ui32(v195+int32(67108864))) == int32(0) {
												v365 = base.F64_copysign(float64(1.5707963267948966), v15)
											} else {
												if v173 != 0 {
													if base.Ui32(v183+int32(67108864)) < base.Ui32(v195) {
														v341 = float64(0)
													} else {
														v221 = base.F64_abs(base.F64_div(v15, v29))
														v228 = base.I64_reinterpret_f64(v221)
														v233 = base.I32_wrap_i64(int64(base.Ui64(v228)>>(uint(int64(32))%64))) & int32(2147483647)
														if base.Ui32(int32(1141899264)) <= base.Ui32(v233) {
															if base.F64_ne(v221, v221) != 0 {
																v328 = v221
																v340 = v328
															} else {
																v340 = base.F64_copysign(float64(1.5707963267948966), v221)
															}
														} else {
															if base.Ui32(v233) <= base.Ui32(int32(1071382527)) {
																if base.Ui32(int32(1044381696)) <= base.Ui32(v233) {
																	v275 = v221
																	v276 = int32(-1)
																	v277 = base.F64_mul(v275, v275)
																	v278 = base.F64_mul(v277, v277)
																	v292 = base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
																	v309 = base.F64_mul(v277, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
																	if base.Ui32(v233) <= base.Ui32(int32(1071382527)) {
																		v340 = base.F64_sub(v275, base.F64_mul(v275, base.F64_add(v292, v309)))
																	} else {
																		v316 = v276 << (uint(int32(3)) % 32)
																		v317 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356096, 8)))
																		v320 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356128, 8)))
																		v323 = base.F64_sub(v317, base.F64_sub(base.F64_sub(base.F64_mul(v275, base.F64_add(v292, v309)), v320), v275))
																		if v228 < int64(0) {
																			v327 = base.F64_neg(v323)
																		} else {
																			v327 = v323
																		}
																		v328 = v327
																		v340 = v328
																	}
																} else {
																	v328 = v221
																	v340 = v328
																}
															} else {
																v244 = base.F64_abs(v221)
																if base.Ui32(v233) <= base.Ui32(int32(1072889855)) {
																	if base.Ui32(v233) <= base.Ui32(int32(1072037887)) {
																		v275 = base.F64_div(base.F64_add(base.F64_add(v244, v244), float64(-1)), base.F64_add(v244, float64(2)))
																		v276 = int32(0)
																	} else {
																		v275 = base.F64_div(base.F64_add(v244, float64(-1)), base.F64_add(v244, float64(1)))
																		v276 = int32(1)
																	}
																} else {
																	if base.Ui32(v233) <= base.Ui32(int32(1073971199)) {
																		v275 = base.F64_div(base.F64_add(v244, float64(-1.5)), base.F64_add(base.F64_mul(v244, float64(1.5)), float64(1)))
																		v276 = int32(2)
																	} else {
																		v275 = base.F64_div(float64(-1), v244)
																		v276 = int32(3)
																	}
																}
																v277 = base.F64_mul(v275, v275)
																v278 = base.F64_mul(v277, v277)
																v292 = base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
																v309 = base.F64_mul(v277, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
																if base.Ui32(v233) <= base.Ui32(int32(1071382527)) {
																	v340 = base.F64_sub(v275, base.F64_mul(v275, base.F64_add(v292, v309)))
																} else {
																	v316 = v276 << (uint(int32(3)) % 32)
																	v317 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356096, 8)))
																	v320 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356128, 8)))
																	v323 = base.F64_sub(v317, base.F64_sub(base.F64_sub(base.F64_mul(v275, base.F64_add(v292, v309)), v320), v275))
																	if v228 < int64(0) {
																		v327 = base.F64_neg(v323)
																	} else {
																		v327 = v323
																	}
																	v328 = v327
																	v340 = v328
																}
															}
														}
														v341 = v340
													}
												} else {
													v221 = base.F64_abs(base.F64_div(v15, v29))
													v228 = base.I64_reinterpret_f64(v221)
													v233 = base.I32_wrap_i64(int64(base.Ui64(v228)>>(uint(int64(32))%64))) & int32(2147483647)
													if base.Ui32(int32(1141899264)) <= base.Ui32(v233) {
														if base.F64_ne(v221, v221) != 0 {
															v328 = v221
															v340 = v328
														} else {
															v340 = base.F64_copysign(float64(1.5707963267948966), v221)
														}
													} else {
														if base.Ui32(v233) <= base.Ui32(int32(1071382527)) {
															if base.Ui32(int32(1044381696)) <= base.Ui32(v233) {
																v275 = v221
																v276 = int32(-1)
																v277 = base.F64_mul(v275, v275)
																v278 = base.F64_mul(v277, v277)
																v292 = base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
																v309 = base.F64_mul(v277, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
																if base.Ui32(v233) <= base.Ui32(int32(1071382527)) {
																	v340 = base.F64_sub(v275, base.F64_mul(v275, base.F64_add(v292, v309)))
																} else {
																	v316 = v276 << (uint(int32(3)) % 32)
																	v317 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356096, 8)))
																	v320 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356128, 8)))
																	v323 = base.F64_sub(v317, base.F64_sub(base.F64_sub(base.F64_mul(v275, base.F64_add(v292, v309)), v320), v275))
																	if v228 < int64(0) {
																		v327 = base.F64_neg(v323)
																	} else {
																		v327 = v323
																	}
																	v328 = v327
																	v340 = v328
																}
															} else {
																v328 = v221
																v340 = v328
															}
														} else {
															v244 = base.F64_abs(v221)
															if base.Ui32(v233) <= base.Ui32(int32(1072889855)) {
																if base.Ui32(v233) <= base.Ui32(int32(1072037887)) {
																	v275 = base.F64_div(base.F64_add(base.F64_add(v244, v244), float64(-1)), base.F64_add(v244, float64(2)))
																	v276 = int32(0)
																} else {
																	v275 = base.F64_div(base.F64_add(v244, float64(-1)), base.F64_add(v244, float64(1)))
																	v276 = int32(1)
																}
															} else {
																if base.Ui32(v233) <= base.Ui32(int32(1073971199)) {
																	v275 = base.F64_div(base.F64_add(v244, float64(-1.5)), base.F64_add(base.F64_mul(v244, float64(1.5)), float64(1)))
																	v276 = int32(2)
																} else {
																	v275 = base.F64_div(float64(-1), v244)
																	v276 = int32(3)
																}
															}
															v277 = base.F64_mul(v275, v275)
															v278 = base.F64_mul(v277, v277)
															v292 = base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
															v309 = base.F64_mul(v277, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, base.F64_add(base.F64_mul(v278, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
															if base.Ui32(v233) <= base.Ui32(int32(1071382527)) {
																v340 = base.F64_sub(v275, base.F64_mul(v275, base.F64_add(v292, v309)))
															} else {
																v316 = v276 << (uint(int32(3)) % 32)
																v317 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356096, 8)))
																v320 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16356128, 8)))
																v323 = base.F64_sub(v317, base.F64_sub(base.F64_sub(base.F64_mul(v275, base.F64_add(v292, v309)), v320), v275))
																if v228 < int64(0) {
																	v327 = base.F64_neg(v323)
																} else {
																	v327 = v323
																}
																v328 = v327
																v340 = v328
															}
														}
													}
													v341 = v340
												}
												switch v178 - int32(1) {
												case 0:
													v365 = base.F64_neg(v341)
												case 1:
													v365 = base.F64_sub(float64(3.141592653589793), base.F64_add(v341, float64(-1.2246467991473532e-16)))
												case 2:
													v365 = base.F64_add(base.F64_add(v341, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
												default:
													v356 = v341
													v365 = v356
												}
											}
										}
									}
								}
							}
						}
						if base.Ui64(base.I64_reinterpret_f64(v365)<<(uint(int64(1))%64)) < base.Ui64(int64(-9007199254740992)) {
							v501 = v365
							return v501
						} else {
							F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8780385))
							mBase = m.M
							v373 = m.ExcPending
							if v373 != 0 {
								return float64(0)
							} else {
								return float64(0)
							}
						}
					}
				}
			} else {
				v382 = base.I64_reinterpret_f64(v15)
				v387 = base.I32_wrap_i64(int64(base.Ui64(v382)>>(uint(int64(32))%64))) & int32(2147483647)
				if base.Ui32(int32(1141899264)) <= base.Ui32(v387) {
					if base.F64_ne(v15, v15) != 0 {
						v482 = v15
						v494 = v482
					} else {
						v494 = base.F64_copysign(float64(1.5707963267948966), v15)
					}
				} else {
					if base.Ui32(v387) <= base.Ui32(int32(1071382527)) {
						if base.Ui32(int32(1044381696)) <= base.Ui32(v387) {
							v429 = v15
							v430 = int32(-1)
							v431 = base.F64_mul(v429, v429)
							v432 = base.F64_mul(v431, v431)
							v446 = base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
							v463 = base.F64_mul(v431, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
							if base.Ui32(v387) <= base.Ui32(int32(1071382527)) {
								v494 = base.F64_sub(v429, base.F64_mul(v429, base.F64_add(v446, v463)))
							} else {
								v470 = v430 << (uint(int32(3)) % 32)
								v471 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 16356096, 8)))
								v474 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 16356128, 8)))
								v477 = base.F64_sub(v471, base.F64_sub(base.F64_sub(base.F64_mul(v429, base.F64_add(v446, v463)), v474), v429))
								if v382 < int64(0) {
									v481 = base.F64_neg(v477)
								} else {
									v481 = v477
								}
								v482 = v481
								v494 = v482
							}
						} else {
							v482 = v15
							v494 = v482
						}
					} else {
						v398 = base.F64_abs(v15)
						if base.Ui32(v387) <= base.Ui32(int32(1072889855)) {
							if base.Ui32(v387) <= base.Ui32(int32(1072037887)) {
								v429 = base.F64_div(base.F64_add(base.F64_add(v398, v398), float64(-1)), base.F64_add(v398, float64(2)))
								v430 = int32(0)
							} else {
								v429 = base.F64_div(base.F64_add(v398, float64(-1)), base.F64_add(v398, float64(1)))
								v430 = int32(1)
							}
						} else {
							if base.Ui32(v387) <= base.Ui32(int32(1073971199)) {
								v429 = base.F64_div(base.F64_add(v398, float64(-1.5)), base.F64_add(base.F64_mul(v398, float64(1.5)), float64(1)))
								v430 = int32(2)
							} else {
								v429 = base.F64_div(float64(-1), v398)
								v430 = int32(3)
							}
						}
						v431 = base.F64_mul(v429, v429)
						v432 = base.F64_mul(v431, v431)
						v446 = base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
						v463 = base.F64_mul(v431, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, base.F64_add(base.F64_mul(v432, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
						if base.Ui32(v387) <= base.Ui32(int32(1071382527)) {
							v494 = base.F64_sub(v429, base.F64_mul(v429, base.F64_add(v446, v463)))
						} else {
							v470 = v430 << (uint(int32(3)) % 32)
							v471 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 16356096, 8)))
							v474 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 16356128, 8)))
							v477 = base.F64_sub(v471, base.F64_sub(base.F64_sub(base.F64_mul(v429, base.F64_add(v446, v463)), v474), v429))
							if v382 < int64(0) {
								v481 = base.F64_neg(v477)
							} else {
								v481 = v477
							}
							v482 = v481
							v494 = v482
						}
					}
				}
				v501 = v494
				return v501
			}
		}
	}
}
func F__ZN14Item_func_case7real_opEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 float64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 916, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return float64(0)
	} else {
		if v6 == int32(0) {
			v12 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
			return float64(0)
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32) float64)(m, v6)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return float64(0)
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v20)
				return v18
			}
		}
	}
}
func F__ZN14Item_func_left7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, v9, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
			if v24 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				if v28 != 0 {
					v81 = int32(0)
					return v81
				} else {
					if int64(0) < v20 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
						if base.Ui64(base.I64_extend_i32_u(v39)) <= base.Ui64(v20) {
							return v12
						} else {
							v43 = base.I32_wrap_i64(v20)
							if int32(0) < v43 {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 104, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
								v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, v46, v47, v39+v47, v43)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v53 = v51
									if base.Ui32(v39) <= base.Ui32(v53) {
										return v12
									} else {
										v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
										if v58 == int32(1) {
											v61 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v61)
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
											F_my_free(m, v63)
											mBase = m.M
											v65 = m.ExcPending
											if v65 != 0 {
												return int32(0)
											} else {
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
												v81 = l0 + int32(128)
												return v81
											}
										} else {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
											v81 = l0 + int32(128)
											return v81
										}
									}
								}
							} else {
								v53 = v43
								if base.Ui32(v39) <= base.Ui32(v53) {
									return v12
								} else {
									v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
									if v58 == int32(1) {
										v61 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v61)
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
										F_my_free(m, v63)
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											return int32(0)
										} else {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
											v81 = l0 + int32(128)
											return v81
										}
									} else {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
										v81 = l0 + int32(128)
										return v81
									}
								}
							}
						}
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 1))))
						if v33 != 0 {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							if base.Ui64(base.I64_extend_i32_u(v39)) <= base.Ui64(v20) {
								return v12
							} else {
								v43 = base.I32_wrap_i64(v20)
								if int32(0) < v43 {
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 104, 4)))
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
									v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, v46, v47, v39+v47, v43)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										v53 = v51
										if base.Ui32(v39) <= base.Ui32(v53) {
											return v12
										} else {
											v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
											if v58 == int32(1) {
												v61 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v61)
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
												F_my_free(m, v63)
												mBase = m.M
												v65 = m.ExcPending
												if v65 != 0 {
													return int32(0)
												} else {
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
													v81 = l0 + int32(128)
													return v81
												}
											} else {
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
												v81 = l0 + int32(128)
												return v81
											}
										}
									}
								} else {
									v53 = v43
									if base.Ui32(v39) <= base.Ui32(v53) {
										return v12
									} else {
										v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
										if v58 == int32(1) {
											v61 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v61)
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
											F_my_free(m, v63)
											mBase = m.M
											v65 = m.ExcPending
											if v65 != 0 {
												return int32(0)
											} else {
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
												v81 = l0 + int32(128)
												return v81
											}
										} else {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v53
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v66
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v71
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
											v81 = l0 + int32(128)
											return v81
										}
									}
								}
							}
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 880, 4)))
							v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, l0, l1)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								return v36
							}
						}
					}
				}
			} else {
				v83 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v83)
				return int32(0)
			}
		}
	}
}
func F__ZN14Item_func_like4walkEM4ItemFbPvES1_h(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return v94
L2:
	;
	v25 = v5
	v29 = v5
	goto L5
L3:
	;
	goto L4
L4:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v17
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 408, 4)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v68
	v73 = m.T0[v67].(func(*base.Module, int32, int32, int32, int32) int32)(m, v63, v14+int32(8), l2, l3)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L11
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v25)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v17
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 408, 4)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v38
	v42 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32) int32)(m, v33, v14+int32(16), l2, l3)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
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
	if v42 != 0 {
		v94 = int32(1)
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v49 = v29 + int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v49) < base.Ui32(v50) {
		v25 = v25 + int32(4)
		v29 = v49
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	if v73 != 0 {
		v94 = int32(1)
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v75 = int32(1)
	v77 = l0 + v16>>(uint(v75)%32)
	if v16&v75 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v17)), 0, 4)))
	v83 = v82
	goto L15
L14:
	;
	v83 = v17
	goto L15
L15:
	;
	v84 = m.T0[v83].(func(*base.Module, int32, int32) int32)(m, v77, l2)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v94 = v84
	goto L1
}
func F__ZN14Item_func_plusC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(0)
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	v14 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v31 = v29 | v30
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(128))), 0, 4))) = int32(18769848)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18522012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16370940)
	return v7
}
func F__ZN14Item_sum_count6removeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v4, int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if v8 != 0 {
		} else {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			if v10 <= int64(0) {
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v10 - int64(1)
			}
		}
		return
	}
}
