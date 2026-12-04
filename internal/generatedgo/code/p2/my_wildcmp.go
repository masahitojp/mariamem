package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wildcmp_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_bin_impl(m, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_mb2_or_mb4_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_mb2_or_mb4_bin_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_mb2_or_mb4_bin_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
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
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v194 int32
	_ = v194
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v235 int32
	_ = v235
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968920, 0, 4)))
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v235
L2:
	;
	v22 = m.T0[v20].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l3 != l4 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	if v22 != 0 {
		v235 = int32(1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	if v31 == l4 {
		goto L29
	} else {
		goto L30
	}
L9:
	;
	v29 = l1
	v31 = l3
	goto L12
L10:
	;
	v91 = l1
	goto L11
L11:
	;
	v235 = base.B2i32(v91 != l2)
	goto L1
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v31, l4)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	v91 = v88
	goto L11
L14:
	;
	if v47 <= int32(0) {
		v235 = int32(1)
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v51 == l7 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v54 = v31 + v47
	v56 = base.B2i32(l5 != v51) | base.B2i32(base.Ui32(l4) <= base.Ui32(v54))
	if v56 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v54, l4)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L5
	} else {
		goto L20
	}
L18:
	;
	v69 = v54
	goto L19
L19:
	;
	v72 = int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(12), v29, l2)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L22
	}
L20:
	;
	if v64 <= int32(0) {
		v235 = int32(1)
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v69 = v54 + v64
	goto L19
L22:
	;
	if v77 <= int32(0) {
		v235 = v72
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v56&base.B2i32(v81 == l6) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v86 != v81 {
		v235 = v72
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v88 = v29 + v77
	if v69 != l4 {
		v29 = v88
		v31 = v69
		goto L12
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	goto L13
L29:
	;
	v235 = int32(0)
	goto L1
L30:
	;
	goto L31
L31:
	;
	v108 = v29
	v110 = v31
	goto L33
L32:
	;
	if v108 == l2 {
		goto L45
	} else {
		goto L46
	}
L33:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v110, l4)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L5
	} else {
		goto L35
	}
L34:
	;
	v235 = int32(0)
	goto L1
L35:
	;
	if v126 <= int32(0) {
		v235 = int32(1)
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if l7 == v130 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v132 = v110 + v126
	if v132 != l4 {
		v110 = v132
		goto L33
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if l6 != v130 {
		goto L32
	} else {
		goto L41
	}
L40:
	;
	v235 = int32(0)
	goto L1
L41:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 20, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(12), v108, l2)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L42
	}
L42:
	;
	if v141 <= int32(0) {
		v235 = int32(1)
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v146 = v110 + v126
	if v146 != l4 {
		v108 = v108 + v141
		v110 = v146
		goto L33
	} else {
		goto L44
	}
L44:
	;
	goto L34
L45:
	;
	v235 = int32(-1)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v151 = int32(1)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 20, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v110, l4)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L48
	}
L48:
	;
	if v156 <= int32(0) {
		v235 = v151
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v160 = v110 + v156
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v161 != l5 {
		v174 = v160
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v178 = v108
	goto L55
L51:
	;
	if base.Ui32(l4) <= base.Ui32(v160) {
		v174 = v160
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 20, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(8), v160, l4)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	if v168 <= int32(0) {
		v235 = v151
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v174 = v168 + v160
	goto L50
L55:
	;
	if v178 == l2 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v235 = v222
	goto L1
L57:
	;
	v235 = int32(-1)
	goto L1
L58:
	;
	goto L59
L59:
	;
	v194 = v178
	goto L61
L60:
	;
	v222 = F_my_wildcmp_mb2_or_mb4_bin_impl(m, l0, v216, l2, v174, l4, l5, l6, l7, l8+int32(1))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L5
	} else {
		goto L67
	}
L61:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 20, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v17+int32(12), v194, l2)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L63
	}
L62:
	;
	v235 = int32(-1)
	goto L1
L63:
	;
	if v212 <= int32(0) {
		v235 = int32(1)
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v216 = v194 + v212
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v217 == v218 {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	if v216 != l2 {
		v194 = v216
		goto L61
	} else {
		goto L66
	}
L66:
	;
	goto L62
L67:
	;
	if int32(0) < v222 {
		v178 = v216
		goto L55
	} else {
		goto L68
	}
L68:
	;
	goto L56
}
func F_my_wildcmp_mb_bin_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v397 int32
	_ = v397
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v469 int32
	_ = v469
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968920, 0, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v29 = l1
	v31 = l3
	v38 = int32(-1)
	goto L9
L2:
	;
	v19 = m.T0[v16].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v19 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(1)
L6:
	;
	return v469
L7:
	;
	v218 = v180
	v220 = v197
	goto L66
L8:
	;
	return base.B2i32(v202 != l2)
L9:
	;
	if v31 == l4 {
		v202 = v29
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v197 = v182 + int32(1)
	if v197 != l4 {
		goto L7
	} else {
		goto L64
	}
L11:
	;
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v44 = base.B2i32(l6 == v43)
	if l7 == v43 {
		v123 = v29
		v125 = v31
		v131 = v43
		v132 = v38
		v133 = v44
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v133 != 0 {
		goto L44
	} else {
		goto L45
	}
L13:
	;
	if l6 == v43 {
		v123 = v29
		v125 = v31
		v131 = v43
		v132 = v38
		v133 = v44
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v48 = v29
	v50 = v31
	v56 = v43
	goto L15
L15:
	;
	v62 = v50 + int32(1)
	if l4 != v62 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v123 = v116
	v125 = v113
	v131 = v118
	v132 = v114
	v133 = v119
	goto L12
L17:
	;
	if v113 == l4 {
		v202 = v116
		goto L8
	} else {
		goto L41
	}
L18:
	;
	v64 = v62
	goto L20
L19:
	;
	v64 = v50
	goto L20
L20:
	;
	if l5 == v56 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v66 = v64
	goto L23
L22:
	;
	v66 = v50
	goto L23
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 88, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32) int32)(m, l0, v66, l4)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	if int32(2) <= v69 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v73 = int32(1)
	v74 = v48 + v69
	if base.Ui32(l2) < base.Ui32(v74) {
		v469 = v73
		goto L6
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v104 = int32(1)
	if v48 == l2 {
		v469 = v104
		goto L6
	} else {
		goto L39
	}
L28:
	;
	v76 = int32(0)
	if v69 == v76 {
		v100 = v76
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v100 != 0 {
		v469 = v73
		goto L6
	} else {
		goto L38
	}
L30:
	;
	goto L29
L31:
	;
	v81 = v48
	v82 = v66
	v83 = v69
	goto L32
L32:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v87 == v88 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v100 = v87 - v88
	goto L30
L34:
	;
	v90 = int32(1)
	v95 = v83 - v90
	if v95 != 0 {
		v81 = v81 + v90
		v82 = v82 + v90
		v83 = v95
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v100 = v76
	goto L30
L38:
	;
	v113 = v66 + v69
	v114 = v73
	v116 = v74
	goto L17
L39:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v106 != v107 {
		v469 = v104
		goto L6
	} else {
		goto L40
	}
L40:
	;
	v109 = int32(1)
	v113 = v66 + v109
	v114 = v104
	v116 = v48 + v109
	goto L17
L41:
	;
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	v119 = base.B2i32(l6 == v118)
	if l7 == v118 {
		v123 = v116
		v125 = v113
		v131 = v118
		v132 = v114
		v133 = v119
		goto L12
	} else {
		goto L42
	}
L42:
	;
	if l6 != v118 {
		v48 = v116
		v50 = v113
		v56 = v118
		goto L15
	} else {
		goto L43
	}
L43:
	;
	goto L16
L44:
	;
	v139 = v123
	v147 = v125 + int32(1)
	goto L47
L45:
	;
	v180 = v123
	v182 = v125
	v193 = v131
	goto L46
L46:
	;
	if l7 != base.I32_extend8_s(v193) {
		v29 = v180
		v31 = v182
		v38 = v132
		goto L9
	} else {
		goto L63
	}
L47:
	;
	if v139 == l2 {
		v469 = v132
		goto L6
	} else {
		goto L49
	}
L48:
	;
	if v147 == l4 {
		v202 = v170
		goto L8
	} else {
		goto L62
	}
L49:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 88, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32, int32, int32) int32)(m, l0, v139, l2)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L3
	} else {
		goto L50
	}
L50:
	;
	if int32(2) <= v156 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 88, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32, int32, int32) int32)(m, l0, v139, l2)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L3
	} else {
		goto L54
	}
L52:
	;
	v169 = int32(1)
	goto L53
L53:
	;
	v170 = v169 + v139
	if base.Ui32(v147) < base.Ui32(l4) {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	if int32(1) < v162 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v167 = v162
	goto L57
L56:
	;
	v167 = int32(0)
	goto L57
L57:
	;
	v169 = v167
	goto L53
L58:
	;
	v174 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	if l6 == v174 {
		v139 = v170
		v147 = v147 + int32(1)
		goto L47
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L48
L61:
	;
	goto L60
L62:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v180 = v170
	v182 = v147
	v193 = v178
	goto L46
L63:
	;
	goto L10
L64:
	;
	return int32(0)
L65:
	;
	v469 = int32(-1)
	goto L6
L66:
	;
	v231 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	if v231 != l7 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	if v218 == l2 {
		goto L65
	} else {
		goto L83
	}
L68:
	;
	goto L67
L69:
	;
	if l6 != v231 {
		goto L68
	} else {
		goto L72
	}
L70:
	;
	v253 = v218
	goto L71
L71:
	;
	v257 = v220 + int32(1)
	if v257 != l4 {
		v218 = v253
		v220 = v257
		goto L66
	} else {
		goto L82
	}
L72:
	;
	if v218 == l2 {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 88, 4)))
	v238 = m.T0[v237].(func(*base.Module, int32, int32, int32) int32)(m, l0, v218, l2)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L3
	} else {
		goto L74
	}
L74:
	;
	if int32(2) <= v238 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 88, 4)))
	v244 = m.T0[v243].(func(*base.Module, int32, int32, int32) int32)(m, l0, v218, l2)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L3
	} else {
		goto L78
	}
L76:
	;
	v251 = int32(1)
	goto L77
L77:
	;
	v253 = v251 + v218
	goto L71
L78:
	;
	if int32(1) < v244 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v249 = v244
	goto L81
L80:
	;
	v249 = int32(0)
	goto L81
L81:
	;
	v251 = v249
	goto L77
L82:
	;
	v469 = int32(0)
	goto L6
L83:
	;
	if l5 != v231 {
		v265 = v220
		v266 = v231
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 88, 4)))
	v270 = m.T0[v269].(func(*base.Module, int32, int32, int32) int32)(m, l0, v265, l4)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L3
	} else {
		goto L87
	}
L85:
	;
	v262 = v220 + int32(1)
	if v262 == l4 {
		v265 = v220
		v266 = l5
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v264 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
	v265 = v262
	v266 = v264
	goto L84
L87:
	;
	v273 = base.B2i32(v270 < int32(2))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 88, 4)))
	v277 = m.T0[v276].(func(*base.Module, int32, int32, int32) int32)(m, l0, v265, l4)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L3
	} else {
		goto L88
	}
L88:
	;
	if int32(2) <= v277 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 88, 4)))
	v283 = m.T0[v282].(func(*base.Module, int32, int32, int32) int32)(m, l0, v265, l4)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L3
	} else {
		goto L92
	}
L90:
	;
	v289 = int32(1)
	goto L91
L91:
	;
	v291 = l8 + int32(1)
	v292 = v265 + v289
	if v273 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	if int32(1) < v283 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v288 = v283
	goto L95
L94:
	;
	v288 = int32(0)
	goto L95
L95:
	;
	v289 = v288
	goto L91
L96:
	;
	if v270 < int32(2) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	v382 = v218
	goto L133
L99:
	;
	v296 = int32(0)
	goto L101
L100:
	;
	v296 = v270
	goto L101
L101:
	;
	v298 = v218
	goto L102
L102:
	;
	if base.Ui32(l2) <= base.Ui32(v298) {
		goto L65
	} else {
		goto L104
	}
L103:
	;
	goto L65
L104:
	;
	v321 = v298
	goto L105
L105:
	;
	v326 = v321 + v296
	if base.Ui32(v326) <= base.Ui32(l2) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v376 = F_my_wildcmp_mb_bin_impl(m, l0, v326, l2, v292, l4, l5, l6, l7, v291)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L3
	} else {
		goto L130
	}
L107:
	;
	goto L106
L108:
	;
	v328 = int32(0)
	if v296 == v328 {
		v352 = v328
		goto L112
	} else {
		goto L113
	}
L109:
	;
	goto L110
L110:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 88, 4)))
	v360 = m.T0[v359].(func(*base.Module, int32, int32, int32) int32)(m, l0, v321, l2)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L3
	} else {
		goto L121
	}
L111:
	;
	if v352 == int32(0) {
		goto L107
	} else {
		goto L120
	}
L112:
	;
	goto L111
L113:
	;
	v333 = v321
	v334 = v265
	v335 = v296
	goto L114
L114:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
	if v339 == v340 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v352 = v339 - v340
	goto L112
L116:
	;
	v342 = int32(1)
	v347 = v335 - v342
	if v347 != 0 {
		v333 = v333 + v342
		v334 = v334 + v342
		v335 = v347
		goto L114
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	goto L115
L119:
	;
	v352 = v328
	goto L112
L120:
	;
	goto L110
L121:
	;
	if int32(2) <= v360 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 88, 4)))
	v366 = m.T0[v365].(func(*base.Module, int32, int32, int32) int32)(m, l0, v321, l2)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L3
	} else {
		goto L125
	}
L123:
	;
	v373 = int32(1)
	goto L124
L124:
	;
	v374 = v373 + v321
	if base.Ui32(v374) < base.Ui32(l2) {
		v321 = v374
		goto L105
	} else {
		goto L129
	}
L125:
	;
	if int32(1) < v366 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v371 = v366
	goto L128
L127:
	;
	v371 = int32(0)
	goto L128
L128:
	;
	v373 = v371
	goto L124
L129:
	;
	goto L65
L130:
	;
	if v376 <= int32(0) {
		v469 = v376
		goto L6
	} else {
		goto L131
	}
L131:
	;
	if v326 != l2 {
		v298 = v326
		goto L102
	} else {
		goto L132
	}
L132:
	;
	goto L103
L133:
	;
	if base.Ui32(l2) <= base.Ui32(v382) {
		goto L65
	} else {
		goto L135
	}
L134:
	;
	goto L65
L135:
	;
	v397 = v382
	goto L136
L136:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 88, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32, int32, int32) int32)(m, l0, v397, l2)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L3
	} else {
		goto L139
	}
L137:
	;
	goto L134
L138:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 88, 4)))
	v428 = m.T0[v427].(func(*base.Module, int32, int32, int32) int32)(m, l0, v397, l2)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L3
	} else {
		goto L145
	}
L139:
	;
	if int32(1) < v412 {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v416 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	if v266 != v416 {
		goto L138
	} else {
		goto L141
	}
L141:
	;
	v419 = v397 + int32(1)
	v420 = F_my_wildcmp_mb_bin_impl(m, l0, v419, l2, v292, l4, l5, l6, l7, v291)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L3
	} else {
		goto L142
	}
L142:
	;
	if v420 <= int32(0) {
		v469 = v420
		goto L6
	} else {
		goto L143
	}
L143:
	;
	if v419 != l2 {
		v382 = v419
		goto L133
	} else {
		goto L144
	}
L144:
	;
	goto L65
L145:
	;
	if int32(2) <= v428 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 88, 4)))
	v434 = m.T0[v433].(func(*base.Module, int32, int32, int32) int32)(m, l0, v397, l2)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L3
	} else {
		goto L149
	}
L147:
	;
	v441 = int32(1)
	goto L148
L148:
	;
	v442 = v441 + v397
	if base.Ui32(v442) < base.Ui32(l2) {
		v397 = v442
		goto L136
	} else {
		goto L153
	}
L149:
	;
	if int32(1) < v434 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v439 = v434
	goto L152
L151:
	;
	v439 = int32(0)
	goto L152
L152:
	;
	v441 = v439
	goto L148
L153:
	;
	goto L137
}
func F_my_wildcmp_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_utf8mb3_general_ci_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_utf8mb4_general_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_utf8mb4_general_as_ci_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
