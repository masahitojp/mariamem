package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL12compare_uintPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	return base.B2i32(base.Ui32(v4) < base.Ui32(v3)) - base.B2i32(base.Ui32(v3) < base.Ui32(v4))
}
func F__ZL12maria_commitP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int64
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v8<<(uint(int32(5))%32))), 7552, 4)))
	goto L2
L1:
	;
	return v67
L2:
	;
	if v12 == int32(0) {
		v67 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	switch v15 - int32(1) {
	case 0, 2:
		v67 = v3
		goto L1
	default:
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if v20&int64(1572864) != int64(0) {
		v67 = v3
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	v26 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v26
	v30 = F_ma_commit(m, v12)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	return int32(0)
L10:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	F_thd_set_ha_data(m, l0, v35, int32(0))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v41 = int32(197)
	goto L14
L13:
	;
	v41 = int32(0)
	goto L14
L14:
	;
	if v25 == int32(0) {
		v67 = v41
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v45 = v25
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = int32(0)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 8))) = int64(0)
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 672, 8)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 680, 8)))
	if v54 != v55 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v67 = v41
	goto L1
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 680, 8))) = v54
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1164, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1328, 4)))
	m.T0[v60].(func(*base.Module, int32))(m, v59)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v51 != 0 {
		v45 = v51
		goto L16
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	goto L17
}
func F__ZL12my_real_readP6st_netPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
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
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = int32(7)
	goto L3
L2:
	;
	v19 = int32(4)
	goto L3
L3:
	;
	v20 = int32(0)
	if l2 == v20 {
		v34 = v20
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35
	v37 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v37)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v45 = v35
	v47 = v19
	v49 = v39 + v40
	goto L15
L5:
	;
	v23 = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v24 == v23 {
		v34 = v23
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	m.T0[v28].(func(*base.Module, int32, int32, int32))(m, l0, v27, v19)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v34 = v24
	goto L4
L9:
	;
	v384 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v384)
	if v381 != 0 {
		goto L108
	} else {
		goto L109
	}
L10:
	;
	v376 = int32(-1)
	v381 = v369
	goto L9
L11:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 164, 4)))
	v263 = m.T0[v262].(func(*base.Module, int32) int32)(m, v261)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L7
	} else {
		goto L87
	}
L12:
	;
	v215 = v178 + v179
	v216 = v45
	v218 = v121
	goto L73
L13:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v206) {
		goto L69
	} else {
		goto L70
	}
L14:
	;
	v187 = int32(1927)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v187
	v189 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v189)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v195) {
		goto L65
	} else {
		goto L66
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, v54, v49, v47)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L17
	}
L16:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v83 = v81 + v82
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(3))), 0, 1))))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v86 != v87&int32(255) {
		goto L33
	} else {
		goto L34
	}
L17:
	;
	if v56 <= int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v60 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v74 != 0 {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 10404, 4)))
	v63 = v61
	goto L23
L22:
	;
	v63 = int32(0)
	goto L23
L23:
	;
	if v63 != 0 {
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 204, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	if v66 == int32(0) {
		v254 = v47
		v255 = v56
		v258 = v34
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v45) < base.Ui32(v70) {
		v45 = v45 + int32(1)
		goto L15
	} else {
		goto L27
	}
L27:
	;
	v254 = v47
	v255 = v56
	v258 = v34
	goto L11
L28:
	;
	v80 = v47 - v56
	if v80 != 0 {
		v47 = v80
		v49 = v56 + v49
		goto L15
	} else {
		goto L32
	}
L29:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 3784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 3784, 8))) = v75 + base.I64_extend_i32_u(v56)
	goto L31
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	goto L16
L33:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v91 == int32(0) {
		goto L13
	} else {
		goto L36
	}
L34:
	;
	v94 = v87
	goto L35
L35:
	;
	v96 = v94 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v96
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v99 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v94 = v86
	goto L35
L37:
	;
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(4))), 0, 2))))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(6))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v102 | v105<<(uint(int32(16))%32)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v112 = v111
	v113 = v110
	goto L39
L38:
	;
	v112 = v82
	v113 = v81
	goto L39
L39:
	;
	v114 = v112 + v113
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(2))), 0, 1))))
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	v121 = v117<<(uint(int32(16))%32) | v120
	if v121 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v376 = int32(0)
	v381 = v34
	goto L9
L41:
	;
	goto L42
L42:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v125) < base.Ui32(v121) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v127 = v121
	goto L45
L44:
	;
	v127 = v125
	goto L45
L45:
	;
	v128 = v127 + v112
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.B2i32(base.Ui32(v128) < base.Ui32(v129))&base.B2i32(base.Ui32(v128) < base.Ui32(v131)) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v131) <= base.Ui32(v128) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v178 = v112
	v179 = v113
	goto L48
L48:
	;
	if v34 == int32(0) {
		goto L12
	} else {
		goto L63
	}
L49:
	;
	v137 = int32(1153)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v137
	v139 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v139)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v145) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473144, 0, 4)))
	v157 = (v128 + int32(4095)) & int32(-4096)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 79, 1))))
	if v162 != 0 {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v148 = int32(64)
	goto L54
L53:
	;
	v148 = int32(0)
	goto L54
L54:
	;
	F_my_error(m, v137, v148, int32(0))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	v369 = v34
	goto L10
L56:
	;
	v163 = int32(65552)
	goto L58
L57:
	;
	v163 = int32(16)
	goto L58
L58:
	;
	v164 = F_my_realloc(m, v113, v157|int32(8), v163)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	if v164 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(1041)
	v170 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v170)
	v369 = v34
	goto L10
L61:
	;
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v157 + v164
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v178 = v177
	v179 = v164
	goto L48
L63:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	m.T0[v184].(func(*base.Module, int32, int32, int32, int32))(m, l0, v182, v19, int32(0))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L7
	} else {
		goto L64
	}
L64:
	;
	goto L12
L65:
	;
	v198 = int32(64)
	goto L67
L66:
	;
	v198 = v189
	goto L67
L67:
	;
	F_my_error(m, v187, v198, int32(0))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L7
	} else {
		goto L68
	}
L68:
	;
	v369 = v34
	goto L10
L69:
	;
	v209 = int32(64)
	goto L71
L70:
	;
	v209 = int32(0)
	goto L71
L71:
	;
	F_my_error(m, int32(1156), v209, int32(0))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L7
	} else {
		goto L72
	}
L72:
	;
	v369 = v34
	goto L10
L73:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 168, 4)))
	v227 = m.T0[v226].(func(*base.Module, int32, int32, int32) int32)(m, v225, v215, v218)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L7
	} else {
		goto L75
	}
L74:
	;
	v254 = v218
	v255 = v227
	v258 = v239
	goto L11
L75:
	;
	if int32(0) < v227 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v231 != 0 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	v239 = int32(0)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 204, 4)))
	v242 = m.T0[v241].(func(*base.Module, int32) int32)(m, v240)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L7
	} else {
		goto L84
	}
L79:
	;
	v238 = v218 - v227
	if v238 != 0 {
		v215 = v215 + v227
		v218 = v238
		goto L73
	} else {
		goto L83
	}
L80:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 3784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 3784, 8))) = v232 + base.I64_extend_i32_u(v227)
	goto L82
L81:
	;
	goto L82
L82:
	;
	goto L79
L83:
	;
	v376 = v121
	v381 = int32(0)
	goto L9
L84:
	;
	if v242 == int32(0) {
		v254 = v218
		v255 = v227
		v258 = v239
		goto L11
	} else {
		goto L85
	}
L85:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v216) < base.Ui32(v246) {
		v216 = v216 + int32(1)
		goto L73
	} else {
		goto L86
	}
L86:
	;
	goto L74
L87:
	;
	v265 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v265)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 208, 4)))
	v271 = m.T0[v270].(func(*base.Module, int32) int32)(m, v269)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L7
	} else {
		goto L88
	}
L88:
	;
	if v271 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v273 = int32(1159)
	goto L91
L90:
	;
	v273 = int32(1158)
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v273
	v277 = m.G1
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(372))), 0, 4)))
	goto L92
L92:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 2516, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v283 = int32(1000)
	v286 = base.I32_div_u_s(v282-v283, v283)
	v287 = int32(2)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281+v286<<(uint(v287)%32))), 0, 4)))
	v292 = base.I32_rem_u_s(v282, v283)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v292<<(uint(v287)%32))), 0, 4)))
	goto L95
L93:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v324) {
		goto L102
	} else {
		goto L103
	}
L94:
	;
	goto L93
L95:
	;
	v299 = l0 + int32(95)
	v300 = v296
	v301 = int32(511)
	goto L98
L97:
	;
	v317 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))) = uint8(v317)
	goto L94
L98:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))) = uint8(v303)
	if v303 == int32(0) {
		goto L94
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	v307 = int32(1)
	v308 = v299 + v307
	v312 = v301 - v307
	if v312 != 0 {
		v299 = v308
		v300 = v300 + v307
		v301 = v312
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 132, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 164, 4)))
	v332 = m.T0[v331].(func(*base.Module, int32) int32)(m, v329)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L7
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v357 = int32(0)
	F_my_error(m, v356, v357, v357)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L7
	} else {
		goto L107
	}
L105:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 8))) = base.I64_extend_i32_u(v255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4))) = v334
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(16))), 0, 4))) = v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v330
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = base.I64_extend_i32_s(v328)
	F__Z17sql_print_warningPKcz(m, int32(8664795), v14)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L7
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	v369 = v258
	goto L10
L108:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 8, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 4, 4)))
	m.T0[v388].(func(*base.Module, int32, int32, int32, int32))(m, l0, v386, v19, int32(1))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L7
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	m.G0 = v14 + int32(32)
	return v376
L111:
	;
	goto L110
}
func F__ZL12register_varPKcS0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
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
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v226 int32
	_ = v226
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = F_strlen(m, l0)
	mBase = m.M
	v20 = F_strlen(m, l1)
	mBase = m.M
	v21 = v19 + v20
	v23 = v21 + int32(3)
	v25 = l2 & int32(127)
	v27 = v25 - int32(1)
	if base.Ui32(v27) <= base.Ui32(int32(7)) {
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16828584, 1))))
		v31 = v30
	} else {
		v31 = int32(0)
	}
	v36 = v17 - (v21+int32(18))&int32(-16)
	m.G0 = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8714431)
	v44 = v36 + int32(1)
	v47 = m.G0
	v49 = v47 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v17
	if l0 != 0 {
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
		v52 = v44
		v53 = l0
		v54 = v51
		for {
			v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v57)
			if v57 != 0 {
				v59 = int32(1)
				v52 = v52 + v59
				v53 = v53 + v59
				continue
			} else {
			}
			v64 = v54 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v64
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
			if v66 != 0 {
				v53 = v66
				v54 = v64
				continue
			} else {
				break
			}
			break
		}
		v67 = v52
	} else {
		v67 = v44
	}
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v72)
	v75 = v44
	for {
		v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
		if v88 != int32(45) {
		} else {
			v226 = int32(95)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v226)
			v75 = v75 + int32(1)
			continue
		}
		if v88 != 0 {
			v75 = v75 + int32(1)
			continue
		} else {
			break
		}
		break
	}
	v92 = F__ZL13find_bookmarkPKcS0_i(m, int32(0), v44, l2)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		return int32(0)
	} else {
		if v92 != 0 {
			v212 = v92
			m.G0 = v17 + int32(16)
			return v212
		} else {
			v99 = F_alloc_root(m, int32(27478284), v21+int32(18))
			mBase = m.M
			v100 = m.ExcPending
			if v100 != 0 {
				return int32(0)
			} else {
				v105 = int32(base.Ui32(l2)>>(uint(int32(8))%32))&int32(128) | v25
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v105)
				if v23 != 0 {
					base.MemoryCopy(m, v99+int32(13), v36, v23)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = int32(-1)
				v112 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v21 + v112
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402868, 0, 4)))
				v122 = (v31 + v116 - v112) & (int32(0) - v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v122
				v124 = v122 + v31
				v128 = (v124 + int32(63)) & int32(-64)
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479220, 0, 4)))
				if base.Ui32(v130) < base.Ui32(v128) {
					v132 = int32(27402860)
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414816, 0, 4)))
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
					v138 = F_my_realloc(m, v136, v128, int32(88))
					mBase = m.M
					v139 = m.ExcPending
					if v139 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4))) = v138
						v141 = int32(27403844)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414816, 0, 4)))
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403844, 0, 4)))
						v147 = F_my_realloc(m, v145, v128, int32(88))
						mBase = m.M
						v148 = m.ExcPending
						if v148 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403844, 0, 4))) = v147
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479220, 0, 4)))
							v152 = v128 - v151
							v153 = int32(0)
							v154 = base.B2i32(v152 == v153)
							if v154 == v153 {
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
								base.MemoryFill(m, v158+v151, int32(0), v152)
							} else {
							}
							if v154 == int32(0) {
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403844, 0, 4)))
								base.MemoryFill(m, v165+v151, int32(0), v152)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479220, 0, 4))) = v128
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403848, 0, 4))) = v122
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402864, 0, 4))) = v122
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402868, 0, 4))) = v124
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403852, 0, 4))) = v124
							v186 = int32(27402856)
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402856, 0, 4)))
							v189 = int32(1)
							v190 = v188 + v189
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402856, 0, 4))) = v190
							v192 = int32(27403840)
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403840, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403840, 0, 4))) = v194 + v189
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4))) = v190
							v200 = F_my_hash_insert(m, int32(27478320), v99)
							mBase = m.M
							v201 = m.ExcPending
							if v201 != 0 {
								return int32(0)
							} else {
								if v200 == int32(0) {
									v212 = v99
									m.G0 = v17 + int32(16)
									return v212
								} else {
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
									v209 = F_fwrite(m, int32(8592176), int32(33), int32(1), v208)
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return int32(0)
									} else {
										v212 = v99
										m.G0 = v17 + int32(16)
										return v212
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403848, 0, 4))) = v122
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402864, 0, 4))) = v122
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402868, 0, 4))) = v124
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403852, 0, 4))) = v124
					v186 = int32(27402856)
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402856, 0, 4)))
					v189 = int32(1)
					v190 = v188 + v189
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402856, 0, 4))) = v190
					v192 = int32(27403840)
					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403840, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403840, 0, 4))) = v194 + v189
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4))) = v190
					v200 = F_my_hash_insert(m, int32(27478320), v99)
					mBase = m.M
					v201 = m.ExcPending
					if v201 != 0 {
						return int32(0)
					} else {
						if v200 == int32(0) {
							v212 = v99
							m.G0 = v17 + int32(16)
							return v212
						} else {
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
							v209 = F_fwrite(m, int32(8592176), int32(33), int32(1), v208)
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								return int32(0)
							} else {
								v212 = v99
								m.G0 = v17 + int32(16)
								return v212
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL12update_phasejh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v2 = l1
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))) = uint8(v2)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
	v21 = F_my_pwrite(m, v10, v6+int32(15), int32(1), base.I64_extend_i32_u(v15*l0+int32(2)), int32(20))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return
	} else {
		if v21 == int32(0) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
			v28 = F_my_sync(m, v26, int32(16))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				m.G0 = v6 + int32(16)
				return
			}
		} else {
			m.G0 = v6 + int32(16)
			return
		}
	}
}
func F__ZL12write_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	v8 = m.G0
	v10 = v8 - int32(1312)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(1312)
	return v199
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2364, 4)))
	v18 = F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc(m, l0, v12, int32(1024), int32(4160), v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v47 != int32(38) {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	return int32(0)
L6:
	;
	if v18 != 0 {
		v199 = int32(1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = int32(1024)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if base.Ui32(v26) <= base.Ui32(v27) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v30 = v26
	goto L10
L9:
	;
	v30 = v27
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v23, v25, v25+v30, v30, v10+int32(32))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v25
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v40 - v25
	goto L4
L12:
	;
	v69 = int32(1)
	v70 = F__ZL9put_dboptPKcP23Schema_specification_st(m, l1, l2)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L27
	}
L13:
	;
	if v65 != 0 {
		goto L12
	} else {
		goto L26
	}
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v65 = v50
	goto L13
L15:
	;
	goto L16
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v51 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v52 != 0 {
		goto L12
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v55 = F__Z11load_db_optP3THDPKcP23Schema_specification_st(m, l0, l1, v10+int32(32))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L5
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v57 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v60
	goto L24
L23:
	;
	goto L24
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v62 != 0 {
		v65 = v62
		goto L13
	} else {
		goto L25
	}
L25:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v63
	v65 = v63
	goto L13
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v66
	goto L12
L27:
	;
	if v70 != 0 {
		v199 = v69
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v75 = F_my_create(m, l1, int32(0), int32(335577088), int32(16))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L5
	} else {
		goto L29
	}
L29:
	;
	if v75 < int32(0) {
		v199 = v69
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 24, 4)))
	v82 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v82)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(8953108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8801869)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v80
	v97 = m.G0
	v99 = v97 - v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4))) = v10
	goto L33
L31:
	;
	v137 = v10 + int32(32)
	v138 = v129 - v137
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v141 != 0 {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	v134 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))) = uint8(v134)
	goto L31
L33:
	;
	v103 = v10 + int32(1311)
	v104 = v10 + int32(32)
	v106 = int32(8801660)
	goto L34
L34:
	;
	if v104 == v103 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v129 = v110
	goto L32
L36:
	;
	v129 = v103
	goto L32
L37:
	;
	goto L38
L38:
	;
	v110 = v104
	v112 = v106
	goto L40
L39:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4))) = v124 + int32(4)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v128 != 0 {
		v104 = v110
		v106 = v128
		goto L34
	} else {
		goto L44
	}
L40:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v115)
	if v115 == int32(0) {
		goto L39
	} else {
		goto L42
	}
L41:
	;
	v129 = v103
	goto L32
L42:
	;
	v119 = int32(1)
	v122 = v110 + v119
	if v122 != v103 {
		v110 = v122
		v112 = v112 + v119
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	goto L35
L45:
	;
	v144 = v10 + int32(32) + v138
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8801659, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 1))) = uint8(v146)
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8801651, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8))) = v149
	v152 = v144 + int32(8)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v154 != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	v187 = v138
	goto L47
L47:
	;
	v189 = F_my_write(m, v75, v137, v187, int32(20))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L5
	} else {
		goto L57
	}
L48:
	;
	v180 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v180)
	v187 = v176 - v10 - int32(31)
	goto L47
L49:
	;
	goto L48
L50:
	;
	v156 = v152
	v157 = v153
	v158 = v154
	goto L53
L51:
	;
	v170 = v152
	goto L52
L52:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v174)
	v176 = v170
	goto L49
L53:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v160)
	if v160 == int32(0) {
		v176 = v156
		goto L49
	} else {
		goto L55
	}
L54:
	;
	v170 = v165
	goto L52
L55:
	;
	v164 = int32(1)
	v165 = v156 + v164
	v169 = v158 - v164
	if v169 != 0 {
		v156 = v165
		v157 = v157 + v164
		v158 = v169
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v192 = F_my_close(m, v75, int32(0))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	v199 = base.B2i32(v189 != int32(0))
	goto L1
}
