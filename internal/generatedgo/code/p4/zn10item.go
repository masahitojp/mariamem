package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10Item_equal12update_constEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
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
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v13 = l0 + int32(132)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = v11
	goto L3
L2:
	;
	v15 = v13
	goto L3
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v18 = m.G0
	v23 = v16
	v24 = v17
	v25 = v15
	goto L7
L5:
	;
	goto L6
L6:
	;
	return
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 284, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	if v121 != 0 {
		v23 = v120
		v24 = v121
		v25 = v117
		goto L7
	} else {
		goto L53
	}
L10:
	;
	return
L11:
	;
	if v33 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v117 = v23
	goto L9
L13:
	;
	goto L14
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 800, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	if v39 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v117 = v23
	goto L9
L17:
	;
	goto L18
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 804, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	if v43 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v117 = v23
	goto L9
L21:
	;
	goto L22
L22:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	if v46 == v24 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))) = uint8(v48)
	v117 = v23
	goto L9
L24:
	;
	goto L25
L25:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v54 = v52 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v54
	if v54 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v51
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v63 != 0 {
		v117 = v25
		goto L9
	} else {
		goto L31
	}
L27:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v56 != v57 {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	v59 = v13
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v59
	goto L26
L30:
	;
	v59 = v25
	goto L29
L31:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v64 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v71 == int32(0) {
		v117 = v25
		goto L9
	} else {
		goto L49
	}
L33:
	;
	v67 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))) = uint8(v67)
	goto L36
L34:
	;
	goto L35
L35:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 560, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v79, l1, l0+int32(128), v24, v81)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L10
	} else {
		goto L41
	}
L36:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v71 = F_alloc_root(m, v69, int32(8))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L10
	} else {
		goto L40
	}
L39:
	;
	goto L32
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v86 = int32(1)
	v87 = v84 ^ v86
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))) = uint8(v87)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v89 != v86 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	if v84 != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v92 != int32(1) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v95 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 153, 1))) = uint8(v95)
	goto L42
L45:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 153, 1))))
	if v97 != int32(1) {
		v117 = v25
		goto L9
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v100 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v100)
	v117 = v25
	goto L9
L48:
	;
	goto L47
L49:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v104
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v13 == v107 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v71
	goto L52
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v71
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111 + int32(1)
	v117 = v25
	goto L9
L53:
	;
	goto L8
}
func F__ZN10Item_equal16merge_with_checkEP3THDPS_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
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
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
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
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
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
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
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
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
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
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v372 int32
	_ = v372
	v5 = int32(0)
	v17 = l2 + int32(132)
	v18 = m.G0
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 1))))
	if v19 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v23 = v22
	goto L3
L2:
	;
	v23 = v17
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v25 == int32(0) {
		v372 = v5
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v372
L5:
	;
	v29 = l0 + int32(132)
	if l3 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v177 == int32(0) {
		v372 = v5
		goto L4
	} else {
		goto L45
	}
L7:
	;
	v36 = v25
	v38 = v24
	v40 = v23
	v44 = v5
	goto L10
L8:
	;
	goto L9
L9:
	;
	v112 = v25
	v114 = v24
	v120 = v5
	goto L31
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 396, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v177 = v106
	goto L6
L12:
	;
	return int32(0)
L13:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v54 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v55 = v53
	goto L16
L15:
	;
	v55 = v29
	goto L16
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 152, 4)))
	v62 = v55
	goto L19
L17:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v107 != 0 {
		v36 = v107
		v38 = v104
		v40 = v105
		v44 = v106
		goto L10
	} else {
		goto L30
	}
L18:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v104 = v101
	v105 = v38
	v106 = v44
	goto L17
L19:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	if v73 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v91 = v89 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v91
	if v91 != 0 {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 396, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v73)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 152, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 144, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32) int32)(m, v56, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	if v83 == int32(0) {
		v62 = v72
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v88
	v104 = v88
	v105 = v40
	v106 = int32(1)
	goto L17
L26:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v93 != v94 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	v96 = v17
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4))) = v96
	goto L25
L29:
	;
	v96 = v40
	goto L28
L30:
	;
	goto L11
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 396, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v112)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L12
	} else {
		goto L33
	}
L32:
	;
	v177 = v162
	goto L6
L33:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v128 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v129 = v127
	goto L36
L35:
	;
	v129 = v29
	goto L36
L36:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 152, 4)))
	v136 = v129
	goto L38
L37:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	if v164 != 0 {
		v112 = v164
		v114 = v163
		v120 = v162
		goto L31
	} else {
		goto L44
	}
L38:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	if v147 == int32(0) {
		v162 = v120
		goto L37
	} else {
		goto L40
	}
L39:
	;
	v162 = int32(1)
	goto L37
L40:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 396, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v147)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L12
	} else {
		goto L41
	}
L41:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 152, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 144, 4)))
	v157 = m.T0[v156].(func(*base.Module, int32, int32) int32)(m, v130, v154)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L12
	} else {
		goto L42
	}
L42:
	;
	if v157 == int32(0) {
		v136 = v146
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	goto L32
L45:
	;
	if l3 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v372 = int32(1)
	goto L4
L47:
	;
	F__ZN10Item_equal5mergeEP3THDPS_(m, l0, l1, l2)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L12
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v186 = int32(1)
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 1))))
	if v187 != v186 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L46
L51:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v253 != 0 {
		v372 = v186
		goto L4
	} else {
		goto L76
	}
L52:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	if v191 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v194 != 0 {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v195 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v202 == int32(0) {
		goto L51
	} else {
		goto L72
	}
L56:
	;
	v198 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))) = uint8(v198)
	goto L59
L57:
	;
	goto L58
L58:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 560, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v210, l1, l0+int32(128), v191, v214)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L12
	} else {
		goto L64
	}
L59:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v202 = F_alloc_root(m, v200, int32(8))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L12
	} else {
		goto L63
	}
L62:
	;
	goto L55
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v219 = int32(1)
	v220 = v217 ^ v219
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))) = uint8(v220)
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v222 != v219 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	if v217 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v225 != int32(1) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v228 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 153, 1))) = uint8(v228)
	goto L65
L68:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 153, 1))))
	if v230 != int32(1) {
		goto L51
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v233 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v233)
	goto L51
L71:
	;
	goto L70
L72:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v237
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v240 == l0+int32(132) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v202
	goto L75
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v202
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v246 + int32(1)
	goto L51
L76:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 1))))
	if v254 == int32(1) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v258 = v257
	goto L79
L78:
	;
	v258 = v17
	goto L79
L79:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	if v260 == int32(0) {
		v372 = v186
		goto L4
	} else {
		goto L80
	}
L80:
	;
	v271 = v260
	v273 = v259
	goto L81
L81:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 396, 4)))
	v282 = m.T0[v281].(func(*base.Module, int32) int32)(m, v271)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L12
	} else {
		goto L83
	}
L82:
	;
	goto L46
L83:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v285 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v286 = v284
	goto L86
L85:
	;
	v286 = l0 + int32(132)
	goto L86
L86:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 152, 4)))
	v293 = v286
	goto L88
L87:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	if v345 != 0 {
		v271 = v345
		v273 = v344
		goto L81
	} else {
		goto L104
	}
L88:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	if v304 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L96
L90:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 396, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32) int32)(m, v304)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L12
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	goto L89
L93:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 152, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 144, 4)))
	v312 = m.T0[v311].(func(*base.Module, int32, int32) int32)(m, v287, v309)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L12
	} else {
		goto L94
	}
L94:
	;
	if v312 == int32(0) {
		v293 = v303
		goto L88
	} else {
		goto L95
	}
L95:
	;
	goto L87
L96:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v318 = F_alloc_root(m, v316, int32(8))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v318 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L12
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L101:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = int32(0)
	goto L87
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = int32(18584248)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = v318
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v337
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v339 + int32(1)
	goto L87
L104:
	;
	goto L82
}
func F__ZN10Item_equal27excl_dep_on_grouping_fieldsEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = v5
	goto L3
L2:
	;
	v9 = l0 + int32(132)
	goto L3
L3:
	;
	v13 = v9
	goto L5
L4:
	;
	return base.B2i32(v15 != int32(0))
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v15 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 248, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L11
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 584, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, v15, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v20 == int32(0) {
		v13 = v14
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	if v28 != 0 {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))))
	v34 = v30&int32(64575) | int32(128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v34)
	goto L4
}
func F__ZN10Item_equal5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v10 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return
L2:
	;
	v13 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))) = uint8(v13)
	v18 = F__ZN6String6appendEPKcm(m, l1, v8+int32(11), int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 860, 4)))
	m.T0[v21].(func(*base.Module, int32, int32))(m, v8, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return
L6:
	;
	goto L1
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v26 = F__ZN6String6appendEPKcm(m, l1, v24, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v28 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v28)
	v33 = F__ZN6String6appendEPKcm(m, l1, v8+int32(12), int32(1))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 296, 4)))
	m.T0[v38].(func(*base.Module, int32, int32, int32))(m, v36, l1, l2)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v42 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v43 = v42
	v47 = v41
	goto L14
L12:
	;
	goto L13
L13:
	;
	v73 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v73)
	v78 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L20
	}
L14:
	;
	v48 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v48)
	v53 = F__ZN6String6appendEPKcm(m, l1, v8+int32(13), int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	v55 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v55)
	v60 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 296, 4)))
	m.T0[v63].(func(*base.Module, int32, int32, int32))(m, v43, l1, l2)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v67 != 0 {
		v43 = v67
		v47 = v66
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	goto L1
}
func F__ZN10Item_field14set_item_equalEP10Item_equal(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = l1
	return
}
func F__ZN10Item_field15fix_outer_fieldEP3THDPP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var __phi52 int32
	_ = __phi52
	var v53 int32
	_ = v53
	var __phi53 int32
	_ = __phi53
	var v57 int32
	_ = v57
	var __phi57 int32
	_ = __phi57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int64
	_ = v270
	var v271 int32
	_ = v271
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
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
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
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
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int64
	_ = v393
	var v394 int32
	_ = v394
	var v395 int64
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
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
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v702 int32
	_ = v702
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v796 int32
	_ = v796
	var v803, v803__h uint64
	_, _ = v803, v803__h
	var v810 int32
	_ = v810
	var v816 int32
	_ = v816
	var v819 int64
	_ = v819
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v846 int64
	_ = v846
	var v848 int64
	_ = v848
	var v850 int64
	_ = v850
	var v853 int64
	_ = v853
	var v855 int64
	_ = v855
	var v857 int64
	_ = v857
	var v863 int64
	_ = v863
	var v864 int32
	_ = v864
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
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
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1072 int32
	_ = v1072
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1084 int32
	_ = v1084
	var v1092 int32
	_ = v1092
	v17 = m.G0
	v19 = v17 - int32(160)
	m.G0 = v19
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559788, 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v24 != 0 {
		v32 = v24
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v39 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	if v23 == v22 {
		v32 = v24
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559792, 0, 4)))
	if v23 == v28 {
		v32 = int32(0)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 4)))
	v32 = v31
	goto L1
L5:
	;
	m.G0 = v19 + int32(160)
	return v1092
L6:
	;
	v550 = int32(-1)
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v551 == int32(0) {
		v1092 = v550
		goto L5
	} else {
		goto L154
	}
L7:
	;
	v532 = int32(0)
	v540 = v36
	v542 = v532
	v543 = v532
	v544 = v34
	v545 = int32(1)
	v546 = int32(0)
	goto L6
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v43 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v23 == v22 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v540 = v518
	v542 = v522
	v543 = v523
	v544 = v524
	v545 = v525
	v546 = v530
	goto L6
L11:
	;
	v518 = v502
	v522 = v506
	v523 = v507
	v524 = v508
	v525 = v509
	v530 = v502
	goto L10
L12:
	;
	if v208 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L13:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 68, 1))))
	if v154&int32(4) != 0 {
		goto L49
	} else {
		goto L50
	}
L14:
	;
	v151 = int32(0)
	v518 = v139
	v522 = v143
	v523 = v144
	v524 = v145
	v525 = v151
	v530 = v151
	goto L10
L15:
	;
	__phi52 = v43
	__phi53 = v36
	__phi57 = v34
	v52 = __phi52
	v53 = __phi53
	v57 = __phi57
	goto L18
L16:
	;
	goto L17
L17:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 240, 4)))
	v113 = v43
	v116 = v106
	goto L40
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1408, 4)))
	if v66 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 4)))
	v68 = v67
	goto L22
L21:
	;
	v68 = int32(0)
	goto L22
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4)))
	v74 = int32(1)
	v76 = F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb(m, l1, l0, v70, v71, v72, l3, int32(4), v74, v74)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v76
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559788, 0, 4)))
	if v82 != v76 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v206 = v52
	v207 = v66
	v208 = v76
	v210 = v69
	v211 = v68
	v212 = v57
	v213 = base.B2i32(v66 == int32(0))
	goto L12
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v68-int32(5)) <= base.Ui32(int32(-3)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v90 = F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex(m, l1, l0, v69)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L23
	} else {
		goto L31
	}
L29:
	;
	v98 = v57
	goto L30
L30:
	;
	if v66 != 0 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	if v90 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v1092 = int32(-1)
	goto L5
L33:
	;
	goto L34
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	if v90 != v96 {
		goto L13
	} else {
		goto L35
	}
L35:
	;
	v98 = v90
	goto L30
L36:
	;
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 96, 1))) = uint8(v99)
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 88, 8))) = v101 | int64(4611686018427387904)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v105 != 0 {
		__phi52 = v105
		__phi53 = v52
		__phi57 = v98
		v52 = __phi52
		v53 = __phi53
		v57 = __phi57
		goto L18
	} else {
		goto L39
	}
L39:
	;
	v139 = v52
	v143 = v69
	v144 = v68
	v145 = v98
	goto L14
L40:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1408, 4)))
	if v125 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v139 = v113
	v143 = v129
	v144 = v128
	v145 = v34
	goto L14
L42:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 112, 4)))
	v128 = v126
	goto L44
L43:
	;
	v128 = int32(0)
	goto L44
L44:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 20, 4)))
	if v107 == v129 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v206 = v113
	v207 = v125
	v208 = v133
	v210 = v129
	v211 = v128
	v212 = v34
	v213 = base.B2i32(v125 == int32(0))
	goto L12
L46:
	;
	goto L47
L47:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	if v134 != 0 {
		v113 = v134
		v116 = v129
		goto L40
	} else {
		goto L48
	}
L48:
	;
	goto L41
L49:
	;
	v179 = int32(0)
	if v66 == v179 {
		v502 = v52
		v506 = v69
		v507 = v68
		v508 = v90
		v509 = v179
		goto L11
	} else {
		goto L56
	}
L50:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 112, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32) int32)(m, v153)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L23
	} else {
		goto L51
	}
L51:
	;
	if v159 != int32(12) {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 152, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 68, 1))))
	if v166&int32(4) == int32(0) {
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 68, 1))))
	if v171&int32(4) != 0 {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 44, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32) int32)(m, v163, l1, l3)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L23
	} else {
		goto L55
	}
L55:
	;
	goto L49
L56:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 68, 1))))
	if v183&int32(4) == int32(0) {
		v502 = v52
		v506 = v69
		v507 = v68
		v508 = v90
		v509 = v179
		goto L11
	} else {
		goto L57
	}
L57:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 236, 4)))
	v190 = m.T0[v189].(func(*base.Module, int32) int64)(m, v182)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L23
	} else {
		goto L58
	}
L58:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 88, 8))) = v190 | v192
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 284, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32) int32)(m, v182)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L23
	} else {
		goto L59
	}
L59:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 96, 1))))
	v200 = v197 & v199
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 96, 1))) = uint8(v200)
	v518 = v52
	v522 = v69
	v523 = v68
	v524 = v90
	v525 = v179
	v530 = v52
	goto L10
L60:
	;
	v518 = v206
	v522 = v210
	v523 = v211
	v524 = v212
	v525 = int32(0)
	v530 = v206
	goto L10
L61:
	;
	goto L62
L62:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 1))))
	if v221&int32(32) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559792, 0, 4)))
	if v265 != v267 {
		goto L76
	} else {
		goto L77
	}
L64:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 612, 4)))
	if v226 == int32(-1) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 144, 4)))
	if v229 == int32(0) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v226)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 3112, 4)))
	if v234 != 0 {
		goto L63
	} else {
		goto L67
	}
L67:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 144, 4)))
	goto L68
L68:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v238 = F_alloc_root(m, v236, int32(8))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v238 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L23
	} else {
		goto L72
	}
L71:
	;
	goto L69
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = int32(0)
	goto L63
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = int32(18584248)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v238
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4))) = v257
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4))) = v259 + int32(1)
	goto L63
L76:
	;
	if v213 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 112, 4)))
	v386 = m.T0[v385].(func(*base.Module, int32) int32)(m, v383)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L23
	} else {
		goto L117
	}
L79:
	;
	v278 = v265
	goto L81
L80:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 440, 8)))
	v271 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 96, 1))) = uint8(v271)
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 88, 8))) = v270 | v273
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v278 = v276
	goto L81
L81:
	;
	F__ZN10Item_field9set_fieldEP5Field(m, l0, v278)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L23
	} else {
		goto L82
	}
L82:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 20, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281+int32(496))), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v286 = F__ZL16inner_refs_checkP3THDP23Name_resolution_contextS2_P13st_select_lex18enum_parsing_placePP4Item(m, l1, v284, v285, v210, v211, l3)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L23
	} else {
		goto L83
	}
L83:
	;
	if v286 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v1092 = int32(-1)
	goto L5
L85:
	;
	goto L86
L86:
	;
	v289 = int32(0)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 3112, 4)))
	if v291 == v289 {
		v502 = v206
		v506 = v210
		v507 = v211
		v508 = v212
		v509 = v289
		goto L11
	} else {
		goto L87
	}
L87:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 20, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 96, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 20, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 96, 4)))
	if v295 != v298 {
		v502 = v206
		v506 = v210
		v507 = v211
		v508 = v212
		v509 = v289
		goto L11
	} else {
		goto L88
	}
L88:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 608, 4)))
	v301 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 140, 1))))
	if v301 < v300 {
		v502 = v206
		v506 = v210
		v507 = v211
		v508 = v212
		v509 = v289
		goto L11
	} else {
		goto L89
	}
L89:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 112, 4)))
	v306 = m.T0[v305].(func(*base.Module, int32) int32)(m, v303)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L23
	} else {
		goto L90
	}
L90:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 608, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 3112, 4)))
	v311 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 142, 1))))
	if v311 < v308 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 142, 1))) = uint8(v308)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__ZN10Item_field9set_fieldEP5Field(m, l0, v314)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L23
	} else {
		goto L94
	}
L94:
	;
	v317 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v319 = v317 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v319)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 20, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 20, 4)))
	v324 = int32(0)
	switch v306 {
	case 0, 12:
		goto L96
	default:
		v333 = v324
		goto L95
	}
L95:
	;
	v335 = F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m, v322, l1, v323, v333)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L23
	} else {
		goto L101
	}
L96:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v326 == int32(0) {
		v333 = v324
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 146, 1))))
	if v329 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 140, 4))) = v323
	goto L100
L99:
	;
	goto L100
L100:
	;
	v333 = v326
	goto L95
L101:
	;
	if v335 != 0 {
		v1092 = v324
		goto L5
	} else {
		goto L102
	}
L102:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4160, 1))))
	if v338&int32(2) == int32(0) {
		v1092 = v324
		goto L5
	} else {
		goto L103
	}
L103:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v343 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v345 = v343
	goto L106
L105:
	;
	v345 = int32(8951523)
	goto L106
L106:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v347 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v349 = v347
	goto L109
L108:
	;
	v349 = int32(8951523)
	goto L109
L109:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 1104, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 588, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(136))), 0, 4))) = v358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(132))), 0, 4))) = v355
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(128))), 0, 4))) = v354
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4))) = v345
	if v350 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v370 = int32(8861934)
	goto L112
L111:
	;
	v370 = int32(8951523)
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 124, 4))) = v370
	if v346 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v374 = int32(8861934)
	goto L115
L114:
	;
	v374 = int32(8951523)
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 116, 4))) = v374
	v376 = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v376, int32(1276), v353, v19+int32(112))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L23
	} else {
		goto L116
	}
L116:
	;
	v1092 = v376
	goto L5
L117:
	;
	if v213 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 236, 4)))
	v393 = m.T0[v392].(func(*base.Module, int32) int64)(m, v390)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L23
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 20, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 20, 4)))
	v409 = int32(0)
	switch v386 {
	case 0, 12:
		goto L124
	default:
		v417 = v409
		goto L123
	}
L121:
	;
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 88, 8))) = v393 | v395
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 284, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32) int32)(m, v390)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L23
	} else {
		goto L122
	}
L122:
	;
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 96, 1))))
	v403 = v400 & v402
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 96, 1))) = uint8(v403)
	goto L120
L123:
	;
	v419 = F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m, v408, l1, v406, v417)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L23
	} else {
		goto L130
	}
L124:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v410 == int32(0) {
		v417 = v409
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 146, 1))))
	if v413 == int32(1) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 140, 4))) = v406
	goto L128
L127:
	;
	goto L128
L128:
	;
	v417 = v410
	goto L123
L129:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 20, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473+int32(496))), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v478 = F__ZL16inner_refs_checkP3THDP23Name_resolution_contextS2_P13st_select_lex18enum_parsing_placePP4Item(m, l1, v476, v477, v210, v211, l3)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L23
	} else {
		goto L146
	}
L130:
	;
	if v419 != 0 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4160, 1))))
	if v422&int32(2) == int32(0) {
		goto L129
	} else {
		goto L132
	}
L132:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v427 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v429 = v427
	goto L135
L134:
	;
	v429 = int32(8951523)
	goto L135
L135:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v431 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v433 = v431
	goto L138
L137:
	;
	v433 = int32(8951523)
	goto L138
L138:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 1104, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 588, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(104))), 0, 4))) = v442
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(100))), 0, 4))) = v439
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(96))), 0, 4))) = v438
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4))) = v433
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 4))) = v429
	if v434 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v454 = int32(8861934)
	goto L141
L140:
	;
	v454 = int32(8951523)
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = v454
	if v430 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v458 = int32(8861934)
	goto L144
L143:
	;
	v458 = int32(8951523)
	goto L144
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4))) = v458
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1276), v437, v19+int32(80))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L23
	} else {
		goto L145
	}
L145:
	;
	goto L129
L146:
	;
	if v478 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v1092 = int32(-1)
	goto L5
L148:
	;
	goto L149
L149:
	;
	v481 = int32(0)
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 3112, 4)))
	if v483 == v481 {
		v1092 = v481
		goto L5
	} else {
		goto L150
	}
L150:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 20, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 96, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 20, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 96, 4)))
	if v487 != v490 {
		v1092 = v481
		goto L5
	} else {
		goto L151
	}
L151:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 608, 4)))
	v493 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 140, 1))))
	if v493 < v492 {
		v1092 = v481
		goto L5
	} else {
		goto L152
	}
L152:
	;
	v495 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 142, 1))))
	if v492 <= v495 {
		v1092 = v481
		goto L5
	} else {
		goto L153
	}
L153:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 142, 1))) = uint8(v492)
	v1092 = v481
	goto L5
L154:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559796, 0, 4)))
	if v544 != v555 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	if v544 != v555 {
		goto L191
	} else {
		goto L192
	}
L156:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559788, 0, 4)))
	if v551 != v558 {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	if v545 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 204, 4)))
	m.T0[v565].(func(*base.Module, int32, int32))(m, v19+int32(152), l0)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L23
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 8, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 12, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 36, 4)))
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 1))))
	v612 = int32(1)
	v615 = F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb(m, l1, l0, v605, v606, v607, l3, int32(0), (v609^int32(-1))&v612, v612)
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L23
	} else {
		goto L186
	}
L161:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
	switch v571 - int32(1) {
	case 0, 1:
		v595 = int32(8718414)
		goto L163
	case 2:
		goto L184
	case 3, 4:
		goto L182
	case 5:
		goto L181
	case 6:
		goto L183
	case 7:
		goto L180
	case 8:
		goto L179
	case 9:
		goto L178
	case 10:
		goto L177
	case 11:
		goto L174
	case 12:
		goto L175
	case 13:
		goto L176
	case 14:
		goto L173
	case 15:
		goto L172
	case 16:
		goto L171
	case 17:
		goto L170
	case 18:
		goto L169
	case 19:
		goto L168
	case 20:
		goto L167
	case 21:
		goto L166
	case 22:
		goto L165
	default:
		goto L164
	}
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v597
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v568
	F_my_error(m, int32(1054), int32(0), v19)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L23
	} else {
		goto L185
	}
L163:
	;
	v597 = v595
	goto L162
L164:
	;
	v595 = int32(8749509)
	goto L163
L165:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7176, 4)))
	v597 = v593
	goto L162
L166:
	;
	v597 = int32(8794751)
	goto L162
L167:
	;
	v597 = int32(8749295)
	goto L162
L168:
	;
	v597 = int32(8750676)
	goto L162
L169:
	;
	v597 = int32(8775327)
	goto L162
L170:
	;
	v597 = int32(8719622)
	goto L162
L171:
	;
	v597 = int32(8767042)
	goto L162
L172:
	;
	v597 = int32(8719562)
	goto L162
L173:
	;
	v597 = int32(8777234)
	goto L162
L174:
	;
	v597 = int32(8736482)
	goto L162
L175:
	;
	v597 = int32(8774241)
	goto L162
L176:
	;
	v597 = int32(8767672)
	goto L162
L177:
	;
	v597 = int32(8747878)
	goto L162
L178:
	;
	v597 = int32(8729411)
	goto L162
L179:
	;
	v597 = int32(8775650)
	goto L162
L180:
	;
	v597 = int32(8754702)
	goto L162
L181:
	;
	v597 = int32(8757505)
	goto L162
L182:
	;
	v597 = int32(8719631)
	goto L162
L183:
	;
	v597 = int32(8730367)
	goto L162
L184:
	;
	v597 = int32(8780549)
	goto L162
L185:
	;
	v1092 = v550
	goto L5
L186:
	;
	v1092 = v550
	goto L5
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = v618
	v1092 = v550
	goto L5
L188:
	;
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 12, 4)))
	if v997 != int32(3) {
		goto L295
	} else {
		goto L296
	}
L189:
	;
	if v625 == int32(0) {
		goto L187
	} else {
		goto L293
	}
L190:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 332, 4)))
	if v897 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L191:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = int32(0)
	if v543 != int32(1) {
		goto L190
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 3112, 4)))
	if v634 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L194:
	;
	goto L195
L195:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v625 = F_alloc_root(m, v623, int32(160))
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L23
	} else {
		goto L199
	}
L198:
	;
	goto L189
L199:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L200:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 20, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 20, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v649 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L201:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 608, 4)))
	v638 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 140, 1))))
	if v638 < v637 {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v641 = v637 - int32(1)
	v642 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 143, 1))))
	if v641 <= v642 {
		goto L200
	} else {
		goto L203
	}
L203:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 143, 1))) = uint8(v641)
	goto L200
L204:
	;
	v656 = F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m, v648, l1, v646, v649)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L23
	} else {
		goto L208
	}
L205:
	;
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 146, 1))))
	if v652 != int32(1) {
		goto L204
	} else {
		goto L206
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 140, 4))) = v646
	goto L204
L207:
	;
	v710 = int32(1)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 20, 4)))
	v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 497, 1))))
	if v712&v710 == int32(0) {
		v1092 = v710
		goto L5
	} else {
		goto L224
	}
L208:
	;
	if v656 != 0 {
		goto L207
	} else {
		goto L209
	}
L209:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 4160, 1))))
	if v659&int32(2) == int32(0) {
		goto L207
	} else {
		goto L210
	}
L210:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v664 != 0 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v666 = v664
	goto L213
L212:
	;
	v666 = int32(8951523)
	goto L213
L213:
	;
	v667 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v668 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v670 = v668
	goto L216
L215:
	;
	v670 = int32(8951523)
	goto L216
L216:
	;
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 1))))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1104, 4)))
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 588, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(40))), 0, 4))) = v679
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(36))), 0, 4))) = v676
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(32))), 0, 4))) = v675
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v670
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v666
	if v671 != 0 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v691 = int32(8861934)
	goto L219
L218:
	;
	v691 = int32(8951523)
	goto L219
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v691
	if v667 != 0 {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v695 = int32(8861934)
	goto L222
L221:
	;
	v695 = int32(8951523)
	goto L222
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v695
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1276), v674, v19+int32(16))
	mBase = m.M
	v702 = m.ExcPending
	if v702 != 0 {
		goto L23
	} else {
		goto L223
	}
L223:
	;
	goto L207
L224:
	;
	goto L225
L225:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v719 = F_alloc_root(m, v717, int32(160))
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	if v719 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L227:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L23
	} else {
		goto L229
	}
L228:
	;
	goto L226
L229:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L230:
	;
	v1092 = int32(-1)
	goto L5
L231:
	;
	goto L232
L232:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 12, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 4)))
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 168, 4)))
	if v734 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 156, 4))) = v778
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4))) = v775
	v782 = v19 + int32(152)
	v784 = l0 + int32(128)
	v786 = int32(0)
	v787 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 12, 4))) = v787
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 10, 1))) = uint8(v786)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 8, 2))) = uint16(v786)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4))) = v786
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 28, 4))) = v787
	v803, v803__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v719, int32(32), v803, v803__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 48, 2))) = uint16(v786)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 68, 8))) = int64(-72057594037927932)
	v810 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 76, 1))) = uint8(v810)
	if v796&int32(4096) != 0 {
		goto L251
	} else {
		goto L252
	}
L234:
	;
	v773 = F_strlen(m, v769)
	mBase = m.M
	v774 = v772
	v775 = v769
	v778 = v773
	goto L233
L235:
	;
	v769 = v764
	v772 = v733 + int32(344)
	goto L234
L236:
	;
	v764 = int32(8951523)
	goto L235
L237:
	;
	goto L238
L238:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 172, 4)))
	v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 184, 1))))
	if v739 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v743 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734+v738)), 0, 1))))
	if v743 == int32(0) {
		v764 = v734
		goto L235
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	v747 = v732 + int32(168)
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 176, 4)))
	if base.Ui32(v748) <= base.Ui32(v738) {
		goto L244
	} else {
		goto L245
	}
L242:
	;
	goto L241
L243:
	;
	v760 = v733 + int32(344)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 0, 4)))
	if v761 != 0 {
		v769 = v761
		v772 = v760
		goto L234
	} else {
		goto L249
	}
L244:
	;
	v752 = F__ZN13Binary_string11realloc_rawEm(m, v747, v738+int32(1))
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L23
	} else {
		goto L247
	}
L245:
	;
	v755 = v734
	goto L246
L246:
	;
	v757 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+v738)), 0, 1))) = uint8(v757)
	goto L243
L247:
	;
	if v752 != 0 {
		goto L243
	} else {
		goto L248
	}
L248:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 0, 4)))
	v755 = v754
	goto L246
L249:
	;
	v762 = int32(0)
	v774 = v760
	v775 = v762
	v778 = v762
	goto L233
L250:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 12, 4)))
	if v874 != int32(3) {
		goto L257
	} else {
		goto L258
	}
L251:
	;
	v816 = int32(223)
	goto L253
L252:
	;
	v816 = int32(255)
	goto L253
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 20, 4))) = v816
	v819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 60, 8))) = v819
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 52, 8))) = v819
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 24, 4))) = v822
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v719
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 2320, 4)))
	if v826 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v838 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 80, 4))) = v838
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = int32(16259232)
	v842 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 68, 2))))
	v844 = v842 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 68, 2))) = uint16(v844)
	v846 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 84, 8))) = v846
	v848 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 92, 8))) = v848
	v850 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 108, 4))) = v730
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 100, 8))) = v850
	v853 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 112, 8))) = v853
	v855 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 120, 8))) = v855
	v857 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 128, 8))) = v857
	v863 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 8)))
	v864 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 156, 1))) = uint8(v864)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 152, 4))) = v838
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 148, 1))) = uint8(v838)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = int32(16270336)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 52, 8))) = v863
	goto L250
L255:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 560, 4)))
	v830 = int32(1)
	if base.Ui32(v830) < base.Ui32(v829-v830) {
		goto L254
	} else {
		goto L256
	}
L256:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 512, 4))) = v834 + int32(1)
	goto L254
L257:
	;
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l3, v879, v880)
	mBase = m.M
	v882 = m.ExcPending
	if v882 != 0 {
		goto L23
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v719
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 44, 4)))
	v887 = m.T0[v886].(func(*base.Module, int32, int32, int32) int32)(m, v719, l1, l3)
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L23
	} else {
		goto L261
	}
L260:
	;
	goto L259
L261:
	;
	if v887 != 0 {
		v1092 = int32(-1)
		goto L5
	} else {
		goto L262
	}
L262:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 696, 4)))
	v893 = m.T0[v892].(func(*base.Module, int32, int32) int32)(m, v719, int32(1))
	mBase = m.M
	v894 = m.ExcPending
	if v894 != 0 {
		goto L23
	} else {
		goto L263
	}
L263:
	;
	v1092 = int32(0) - v893
	goto L5
L264:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = v618
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 332, 4)))
	if v948 == int32(0) {
		v994 = v946
		goto L188
	} else {
		goto L283
	}
L265:
	;
	if v901 == int32(0) {
		goto L187
	} else {
		goto L281
	}
L266:
	;
	goto L269
L267:
	;
	goto L268
L268:
	;
	goto L274
L269:
	;
	v901 = F_alloc_root(m, v896, int32(160))
	mBase = m.M
	v902 = m.ExcPending
	if v902 != 0 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v908 = m.ExcPending
	if v908 != 0 {
		goto L23
	} else {
		goto L273
	}
L272:
	;
	goto L265
L273:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L274:
	;
	v910 = F_alloc_root(m, v896, int32(172))
	mBase = m.M
	v911 = m.ExcPending
	if v911 != 0 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	if v910 == int32(0) {
		goto L187
	} else {
		goto L279
	}
L276:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v917 = m.ExcPending
	if v917 != 0 {
		goto L23
	} else {
		goto L278
	}
L277:
	;
	goto L275
L278:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L279:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v925 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 147, 1))))
	v926 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v910, l1, v920, v544, l0+int32(120), l0+int32(128), v925)
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L23
	} else {
		goto L280
	}
L280:
	;
	v928 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 168, 2))) = uint16(v928)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 160, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 0, 4))) = int32(16290648)
	v946 = v926
	goto L264
L281:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 147, 1))))
	v942 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v901, l1, v936, v544, l0+int32(120), l0+int32(128), v941)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L23
	} else {
		goto L282
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 4))) = int32(16288844)
	v946 = v942
	goto L264
L283:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 20, 4)))
	goto L284
L284:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v954 = F_alloc_root(m, v952, int32(8))
	mBase = m.M
	v955 = m.ExcPending
	if v955 != 0 {
		goto L286
	} else {
		goto L287
	}
L285:
	;
	if v954 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L286:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		goto L23
	} else {
		goto L288
	}
L287:
	;
	goto L285
L288:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L289:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 3112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 164, 4))) = v980
	v994 = v946
	goto L188
L290:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 0, 4))) = int32(0)
	goto L289
L291:
	;
	goto L292
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 4, 4))) = v946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 4))) = int32(18584248)
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 4))) = v954
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 176, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 176, 4))) = v973
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 180, 4))) = v975 + int32(1)
	goto L289
L293:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v989 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 147, 1))))
	v990 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v625, l1, v984, v544, l0+int32(120), l0+int32(128), v989)
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L23
	} else {
		goto L294
	}
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4))) = v618
	v994 = v990
	goto L188
L295:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), l3, v1002, v1003)
	mBase = m.M
	v1005 = m.ExcPending
	if v1005 != 0 {
		goto L23
	} else {
		goto L298
	}
L296:
	;
	goto L297
L297:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v994
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 4)))
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 44, 4)))
	v1009 = m.T0[v1008].(func(*base.Module, int32, int32, int32) int32)(m, v994, l1, l3)
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L23
	} else {
		goto L299
	}
L298:
	;
	goto L297
L299:
	;
	if v1009 != 0 {
		v1092 = v550
		goto L5
	} else {
		goto L300
	}
L300:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 696, 4)))
	v1014 = m.T0[v1013].(func(*base.Module, int32, int32) int32)(m, v994, int32(1))
	mBase = m.M
	v1015 = m.ExcPending
	if v1015 != 0 {
		goto L23
	} else {
		goto L301
	}
L301:
	;
	if v1014 != 0 {
		v1092 = v550
		goto L5
	} else {
		goto L302
	}
L302:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 3112, 4)))
	if v1017 == int32(0) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 20, 4)))
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 20, 4)))
	v1032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 146, 1))))
	if v1032 == int32(1) {
		goto L307
	} else {
		goto L308
	}
L304:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 608, 4)))
	v1021 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 140, 1))))
	if v1021 < v1020 {
		goto L303
	} else {
		goto L305
	}
L305:
	;
	v1024 = v1020 - int32(1)
	v1025 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 143, 1))))
	if v1024 <= v1025 {
		goto L303
	} else {
		goto L306
	}
L306:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 143, 1))) = uint8(v1024)
	goto L303
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 140, 4))) = v1029
	goto L309
L308:
	;
	goto L309
L309:
	;
	v1036 = int32(0)
	v1037 = F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m, v1031, l1, v1029, v994)
	mBase = m.M
	v1038 = m.ExcPending
	if v1038 != 0 {
		goto L23
	} else {
		goto L310
	}
L310:
	;
	if v1037 != 0 {
		v1092 = v1036
		goto L5
	} else {
		goto L311
	}
L311:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v1040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 4160, 1))))
	if v1040&int32(2) == int32(0) {
		v1092 = v1036
		goto L5
	} else {
		goto L312
	}
L312:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 112, 4)))
	if v1045 != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v1047 = v1045
	goto L315
L314:
	;
	v1047 = int32(8951523)
	goto L315
L315:
	;
	v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))))
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 120, 4)))
	if v1049 != 0 {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1051 = v1049
	goto L318
L317:
	;
	v1051 = int32(8951523)
	goto L318
L318:
	;
	v1052 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1051)), 0, 1))))
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 0, 4)))
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 1104, 4)))
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 128, 4)))
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 588, 4)))
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(72))), 0, 4))) = v1060
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(68))), 0, 4))) = v1057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19-int32(-64))), 0, 4))) = v1056
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = v1051
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v1047
	if v1052 != 0 {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1072 = int32(8861934)
	goto L321
L320:
	;
	v1072 = int32(8951523)
	goto L321
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4))) = v1072
	if v1048 != 0 {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1076 = int32(8861934)
	goto L324
L323:
	;
	v1076 = int32(8951523)
	goto L324
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = v1076
	v1078 = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v1078, int32(1276), v1055, v19+int32(48))
	mBase = m.M
	v1084 = m.ExcPending
	if v1084 != 0 {
		goto L23
	} else {
		goto L325
	}
L325:
	;
	v1092 = v1078
	goto L5
}
func F__ZN10Item_field15val_time_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	if v6 != 0 {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 102, 1))))
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v12 = v7 & v8
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 506, 1))))
		v12 = v11
	}
	v14 = v12 & int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v14 != int32(0)))
	if v14 != 0 {
		v24 = int64(0)
		return v24
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 436, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int32) int64)(m, v5, l1)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int64(0)
		} else {
			v24 = v20
			return v24
		}
	}
}
func F__ZN10Item_field34cleanup_excluding_fields_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v4 != 0 {
		v11 = int32(0)
		return v11
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 436, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			v11 = v7
			return v11
		}
	}
}
func F__ZN10Item_field35derived_field_transformer_for_whereEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 808, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1412, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 440, 8)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 236, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v17 == v20 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 396, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	v27 = int32(0)
	goto L6
L6:
	;
	if v10 == int32(0) {
		v61 = v27
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v27 = v25
	goto L6
L8:
	;
	return v136
L9:
	;
	if v61 == int32(0) {
		v136 = l0
		goto L8
	} else {
		goto L21
	}
L10:
	;
	if v27 != 0 {
		v61 = v27
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v31 = v10 + int32(132)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 1))))
	if v32 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v36 = v35
	goto L14
L13:
	;
	v36 = v31
	goto L14
L14:
	;
	v41 = v36
	goto L15
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v45 == int32(0) {
		v136 = l0
		goto L8
	} else {
		goto L17
	}
L16:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 396, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v45)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L20
	}
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 236, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int64)(m, v45)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if v50 != v17 {
		v41 = v44
		goto L15
	} else {
		goto L19
	}
L19:
	;
	goto L16
L20:
	;
	v61 = v55
	goto L9
L21:
	;
	v67 = l2 + int32(360)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 152, 4)))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 100, 2))))
	v71 = v69 + int32(1)
	v72 = int32(7)
	v73 = v71 & v72
	if base.Ui32(v72) <= base.Ui32(v69) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if v121 == int32(0) {
		v136 = l0
		goto L8
	} else {
		goto L33
	}
L23:
	;
	v80 = v71 & int32(131064)
	v81 = v67
	goto L26
L24:
	;
	v100 = v67
	goto L25
L25:
	;
	v107 = v100
	v108 = v73
	goto L30
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v94 = v80 - int32(8)
	if v94 != 0 {
		v80 = v94
		v81 = v92
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if v73 == int32(0) {
		v117 = v92
		goto L22
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	v100 = v92
	goto L25
L30:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v113 = v108 - int32(1)
	if v113 != 0 {
		v107 = v111
		v108 = v113
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v117 = v111
	goto L22
L32:
	;
	goto L31
L33:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 852, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32, int32) int32)(m, v121, l1)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if v126 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return int32(0)
L36:
	;
	goto L37
L37:
	;
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 72, 2))))
	v134 = v132 | int32(1024)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 72, 2))) = uint16(v134)
	v136 = v126
	goto L8
}
func F__ZN10Item_field35post_fix_fields_part_expr_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 124, 4)))
	if v5 != 0 {
		v6 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 1))) = uint8(v6)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v9 = v8
	} else {
		v9 = v4
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 352, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v12
	return int32(0)
}
func F__ZN10Item_field5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l2&int32(516) != 0 {
		F__ZN10Item_ident5printEP6String15enum_query_type(m, l0, l1, l2)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			return
		}
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
		if v7 == int32(2) {
			F__ZN10Item_ident5printEP6String15enum_query_type(m, l0, l1, l2)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				return
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v10 == int32(0) {
				F__ZN10Item_ident5printEP6String15enum_query_type(m, l0, l1, l2)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return
				} else {
					return
				}
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 514, 1))))
				if v14 != int32(1) {
					F__ZN10Item_ident5printEP6String15enum_query_type(m, l0, l1, l2)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return
					} else {
						return
					}
				} else {
					F__ZN4Item11print_valueEP6String(m, l0, l1)
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN10Item_field7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	if v6 != 0 {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 102, 1))))
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v12 = v7 & v8
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 506, 1))))
		v12 = v11
	}
	v13 = int32(0)
	v15 = v12 & int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v15 != v13))
	if v15 != 0 {
		v31 = v13
		return v31
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4)))
		v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v21, l1, l0+int32(28))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v31 = v26
			return v31
		}
	}
}
func F__ZN10Item_float13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 == int32(1) {
			v14 = F__Z17set_field_to_nullP5Field(m, l1)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				return v14
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v17 != 0 {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
				v22 = v18 & (v19 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v22)
			} else {
			}
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32, float64) int32)(m, l1, v7)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				return v26
			}
		}
	}
}
func F__ZN10Item_param10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 472, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32, int32) int32)(m, v5, l1, l0, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN10Item_param14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(30)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v24 - int32(2) {
	case 0, 1:
		v29 = F__ZNK10Item_param19value_query_val_strEP3THDP6String(m, l0, l1, v10+int32(8))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			v60 = int32(m.ExcTag)
			v61 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v64 == int32(1) {
				v67 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v67)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v69)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v60)
						m.ExcVals[0] = uint64(v61)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v60)
					m.ExcVals[0] = uint64(v61)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v32 = v29
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
			if v33 == int32(0) {
				v97 = v4
				v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v100 == int32(1) {
					v103 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v105)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(112)
						return v97
					}
				} else {
					m.G0 = v10 + int32(112)
					return v97
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v38 = v37 + v33
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				if base.Ui32(v38) < base.Ui32(v39) {
					v84 = int32(0)
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v38)), 0, 1))) = uint8(v84)
					if v33 != 0 {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						base.MemoryCopy(m, v89+v90, v36, v33)
					} else {
					}
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v93 + v33
					v97 = v84
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v100 == int32(1) {
						v103 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v105)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(112)
							return v97
						}
					} else {
						m.G0 = v10 + int32(112)
						return v97
					}
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					if base.Ui32(v43) <= base.Ui32(int32(4095)) {
						v49 = v43<<(uint(int32(1))%32) + int32(128)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v49
						v51 = v49
					} else {
						v51 = v43
					}
					v53 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v51+v38)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v64 == int32(1) {
							v67 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v67)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v69)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v53 != 0 {
							v97 = int32(1)
						} else {
							v84 = int32(0)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v38)), 0, 1))) = uint8(v84)
							if v33 != 0 {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								base.MemoryCopy(m, v89+v90, v36, v33)
							} else {
							}
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v93 + v33
							v97 = v84
						}
						v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v100 == int32(1) {
							v103 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v105)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(112)
								return v97
							}
						} else {
							m.G0 = v10 + int32(112)
							return v97
						}
					}
				}
			}
		}
	case 2, 3:
		v32 = int32(27459020)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
		if v33 == int32(0) {
			v97 = v4
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v100 == int32(1) {
				v103 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v105)
				mBase = m.M
				v107 = m.ExcPending
				if v107 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(112)
					return v97
				}
			} else {
				m.G0 = v10 + int32(112)
				return v97
			}
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v38 = v37 + v33
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v38) < base.Ui32(v39) {
				v84 = int32(0)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v38)), 0, 1))) = uint8(v84)
				if v33 != 0 {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					base.MemoryCopy(m, v89+v90, v36, v33)
				} else {
				}
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v93 + v33
				v97 = v84
				v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v100 == int32(1) {
					v103 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v105)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(112)
						return v97
					}
				} else {
					m.G0 = v10 + int32(112)
					return v97
				}
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				if base.Ui32(v43) <= base.Ui32(int32(4095)) {
					v49 = v43<<(uint(int32(1))%32) + int32(128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v49
					v51 = v49
				} else {
					v51 = v43
				}
				v53 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v51+v38)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v60 = int32(m.ExcTag)
					v61 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v64 == int32(1) {
						v67 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v67)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v69)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v53 != 0 {
						v97 = int32(1)
					} else {
						v84 = int32(0)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v38)), 0, 1))) = uint8(v84)
						if v33 != 0 {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							base.MemoryCopy(m, v89+v90, v36, v33)
						} else {
						}
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v93 + v33
						v97 = v84
					}
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v100 == int32(1) {
						v103 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v105)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(112)
							return v97
						}
					} else {
						m.G0 = v10 + int32(112)
						return v97
					}
				}
			}
		}
	default:
		v32 = int32(27458996)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
		if v33 == int32(0) {
			v97 = v4
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v100 == int32(1) {
				v103 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v105)
				mBase = m.M
				v107 = m.ExcPending
				if v107 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(112)
					return v97
				}
			} else {
				m.G0 = v10 + int32(112)
				return v97
			}
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v38 = v37 + v33
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(v38) < base.Ui32(v39) {
				v84 = int32(0)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v38)), 0, 1))) = uint8(v84)
				if v33 != 0 {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					base.MemoryCopy(m, v89+v90, v36, v33)
				} else {
				}
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v93 + v33
				v97 = v84
				v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v100 == int32(1) {
					v103 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v105)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(112)
						return v97
					}
				} else {
					m.G0 = v10 + int32(112)
					return v97
				}
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				if base.Ui32(v43) <= base.Ui32(int32(4095)) {
					v49 = v43<<(uint(int32(1))%32) + int32(128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v49
					v51 = v49
				} else {
					v51 = v43
				}
				v53 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v51+v38)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v60 = int32(m.ExcTag)
					v61 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v64 == int32(1) {
						v67 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v67)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v69)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v53 != 0 {
						v97 = int32(1)
					} else {
						v84 = int32(0)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v38)), 0, 1))) = uint8(v84)
						if v33 != 0 {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							base.MemoryCopy(m, v89+v90, v36, v33)
						} else {
						}
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v93 + v33
						v97 = v84
					}
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v100 == int32(1) {
						v103 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v103)
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v105)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(112)
							return v97
						}
					} else {
						m.G0 = v10 + int32(112)
						return v97
					}
				}
			}
		}
	}
}
func F__ZN10Item_param17convert_str_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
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
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int64
	_ = v122
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v15&int32(-2) != int32(2) {
		v137 = v3
		m.G0 = v13 + int32(16)
		return v137
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 4)))
		v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v137 = v3
				m.G0 = v13 + int32(16)
				return v137
			} else {
				v28 = l0 + int32(224)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				if v29 != v30 {
					v32 = m.G0
					v34 = v32 - int32(16)
					m.G0 = v34
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
					v43 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1+int32(1752), v39, v40, v30, v29, v34+int32(12))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						if v43 != 0 {
							v81 = int32(1)
							m.G0 = v34 + int32(16)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							v89 = v85
							v90 = v81
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
							if v94 == int32(1) {
								v97 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(v97)
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
								F_my_free(m, v99)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
									v105 = v104
									v106 = v102
									v107 = v103
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
									F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
										v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
										v123 = int32(39)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
										v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
										v127 = v122 * v126
										if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
											v132 = int32(-1)
										} else {
											v132 = base.I32_wrap_i64(v127)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
										v137 = v90
										m.G0 = v13 + int32(16)
										return v137
									}
								}
							} else {
								v105 = v89
								v106 = v92
								v107 = v93
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
								F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
									v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
									v123 = int32(39)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
									v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
									v127 = v122 * v126
									if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
										v132 = int32(-1)
									} else {
										v132 = base.I32_wrap_i64(v127)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
									v137 = v90
									m.G0 = v13 + int32(16)
									return v137
								}
							}
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1764, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1760, 4)))
							if base.Ui32(v45) < base.Ui32(v46<<(uint(int32(1))%32)) {
								v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 1))))
								if v50 != 0 {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1752, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v60
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1752, 4))) = v59
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1756, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1756, 4))) = v63
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1760, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v68
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1760, 4))) = v67
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1764, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1764, 4))) = v71
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 1))))
									v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 1))) = uint8(v76)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1772, 1))) = uint8(v75)
									v81 = int32(0)
									m.G0 = v34 + int32(16)
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
									v89 = v85
									v90 = v81
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
									v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
									if v94 == int32(1) {
										v97 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(v97)
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
										F_my_free(m, v99)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
											v105 = v104
											v106 = v102
											v107 = v103
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
											F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
												v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
												v123 = int32(39)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
												v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
												v127 = v122 * v126
												if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
													v132 = int32(-1)
												} else {
													v132 = base.I32_wrap_i64(v127)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
												v137 = v90
												m.G0 = v13 + int32(16)
												return v137
											}
										}
									} else {
										v105 = v89
										v106 = v92
										v107 = v93
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
										F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
											v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
											v123 = int32(39)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
											v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
											v127 = v122 * v126
											if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
												v132 = int32(-1)
											} else {
												v132 = base.I32_wrap_i64(v127)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
											v137 = v90
											m.G0 = v13 + int32(16)
											return v137
										}
									}
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1752, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v51
									v57 = F__ZN13Binary_string4copyERKS_(m, l0+int32(228), l1+int32(1756))
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return int32(0)
									} else {
										v81 = v57
										m.G0 = v34 + int32(16)
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
										v89 = v85
										v90 = v81
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
										v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
										if v94 == int32(1) {
											v97 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(v97)
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
											F_my_free(m, v99)
											mBase = m.M
											v101 = m.ExcPending
											if v101 != 0 {
												return int32(0)
											} else {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
												v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
												v105 = v104
												v106 = v102
												v107 = v103
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
												F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
													v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
													v123 = int32(39)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
													v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
													v127 = v122 * v126
													if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
														v132 = int32(-1)
													} else {
														v132 = base.I32_wrap_i64(v127)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
													v137 = v90
													m.G0 = v13 + int32(16)
													return v137
												}
											}
										} else {
											v105 = v89
											v106 = v92
											v107 = v93
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
											F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
												v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
												v123 = int32(39)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
												v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
												v127 = v122 * v126
												if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
													v132 = int32(-1)
												} else {
													v132 = base.I32_wrap_i64(v127)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
												v137 = v90
												m.G0 = v13 + int32(16)
												return v137
											}
										}
									}
								}
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1752, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v51
								v57 = F__ZN13Binary_string4copyERKS_(m, l0+int32(228), l1+int32(1756))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v81 = v57
									m.G0 = v34 + int32(16)
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
									v89 = v85
									v90 = v81
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
									v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
									if v94 == int32(1) {
										v97 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(v97)
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
										F_my_free(m, v99)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
											v105 = v104
											v106 = v102
											v107 = v103
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
											F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
												v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
												v123 = int32(39)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
												v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
												v127 = v122 * v126
												if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
													v132 = int32(-1)
												} else {
													v132 = base.I32_wrap_i64(v127)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
												v137 = v90
												m.G0 = v13 + int32(16)
												return v137
											}
										}
									} else {
										v105 = v89
										v106 = v92
										v107 = v93
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
										F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
											v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
											v123 = int32(39)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
											v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
											v127 = v122 * v126
											if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
												v132 = int32(-1)
											} else {
												v132 = base.I32_wrap_i64(v127)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
											v137 = v90
											m.G0 = v13 + int32(16)
											return v137
										}
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v29
					v89 = v29
					v90 = int32(0)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
					v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
					if v94 == int32(1) {
						v97 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(v97)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
						F_my_free(m, v99)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int32(0)
						} else {
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
							v105 = v104
							v106 = v102
							v107 = v103
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
							F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
								v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
								v123 = int32(39)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
								v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
								v127 = v122 * v126
								if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
									v132 = int32(-1)
								} else {
									v132 = base.I32_wrap_i64(v127)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
								v137 = v90
								m.G0 = v13 + int32(16)
								return v137
							}
						}
					} else {
						v105 = v89
						v106 = v92
						v107 = v93
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v93
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v89
						F_my_string_metadata_get(m, v13+int32(8), v105, v107, v106)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v105
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
							v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 88, 4))))
							v123 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v123)
							v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))))
							v127 = v122 * v126
							if base.I32_wrap_i64(int64(base.Ui64(v127)>>(uint(int64(32))%64))) != 0 {
								v132 = int32(-1)
							} else {
								v132 = base.I32_wrap_i64(v127)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132
							v137 = v90
							m.G0 = v13 + int32(16)
							return v137
						}
					}
				}
			}
		}
	}
}
func F__ZN10Item_param7val_refEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 476, 4)))
	m.T0[v6].(func(*base.Module, int32, int32, int32, int32))(m, l0, v4, l2, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZN10Item_param7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	switch v4 - int32(2) {
	case 0, 1:
		v26 = F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes(m, l0+int32(120), l1, l0+int32(4))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = v26
			return v28
		}
	case 2, 3:
		v8 = m.G1
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2516, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
		F_my_message(m, int32(4032), v14, int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	default:
		v28 = int32(0)
		return v28
	}
}
