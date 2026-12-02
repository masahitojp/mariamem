package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Gis_polygon14get_class_infoEv(m *base.Module, l0 int32) int32 {
	return int32(18559104)
}
func F__ZNK11Gis_polygon17num_interior_ringEPj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v6+int32(4)) <= base.Ui32(v5) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10 - int32(1)
		v15 = int32(0)
	} else {
		v15 = int32(1)
	}
	return v15
}
func F__ZNK11Gis_polygon8centroidEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv2, __sv2__h, __sv3, __sv3__h, __sv5, __sv5__h, __sv6, __sv6__h uint64
	_, _, _, _, _, _, _, _ = __sv2, __sv2__h, __sv3, __sv3__h, __sv5, __sv5__h, __sv6, __sv6__h
	var __sa1 [2]uint64
	_ = __sa1
	var __sa4 [2]uint64
	_ = __sa4
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 float64
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 float64
	_ = v87
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v100 int32
	_ = v100
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v105 int32
	_ = v105
	var v113 float64
	_ = v113
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v116 float64
	_ = v116
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v131 float64
	_ = v131
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v144 float64
	_ = v144
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v164 float64
	_ = v164
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v187 int32
	_ = v187
	var v195 float64
	_ = v195
	var v196 float64
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = v31 + int32(4)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v34) < base.Ui32(v33) {
		v187 = v11
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v244
L2:
	;
	if v187 != 0 {
		v244 = v11
		goto L1
	} else {
		goto L26
	}
L3:
	;
	goto L2
L4:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v36 == int32(0) {
		v187 = v11
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v43 = v33
	v53, v53__h = 0x0, 0x0
	v55 = v36
	v56 = int32(1)
	v58 = float64(0)
	goto L6
L6:
	;
	v60 = v43 + int32(4)
	if base.Ui32(v34) < base.Ui32(v60) {
		v187 = v11
		goto L3
	} else {
		goto L8
	}
L7:
	;
	v169 = int32(0)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 8))) = base.Simd_p_f64x2_extract_lane(v165, v165__h, v169)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = base.Simd_p_f64x2_extract_lane(v165, v165__h, int32(1))
	v187 = v169
	goto L3
L8:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v62 == int32(0) {
		v187 = v11
		goto L3
	} else {
		goto L9
	}
L9:
	;
	if base.Ui32(int32(base.Ui32(v34-v60)>>(uint(int32(4))%32))) < base.Ui32(v62) {
		v187 = v11
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v70 = v43 + int32(20)
	v72 = v62 - int32(1)
	if v72 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v144 = base.F64_abs(v131)
	if base.F64_gt(v144, float64(1e-10)) != 0 {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v76, v76__h = 0x0, 0x0
	v128 = v70
	v131 = float64(0)
	v133, v133__h = v76, v76__h
	v134, v134__h = v76, v76__h
	goto L11
L13:
	;
	goto L14
L14:
	;
	v78, v78__h = base.Simd_p_v128_load(m, v60, int32(0))
	v80, v80__h = 0x0, 0x0
	v81 = v72
	v84 = v70
	v87 = float64(0)
	v89, v89__h = v80, v80__h
	v90, v90__h = v80, v80__h
	v91, v91__h = v78, v78__h
	goto L15
L15:
	;
	v100 = int32(0)
	v101, v101__h = base.Simd_p_v128_load(m, v84, v100)
	v105 = int32(1)
	v113 = base.F64_sub(base.F64_mul(base.Simd_p_f64x2_extract_lane(v91, v91__h, v100), base.Simd_p_f64x2_extract_lane(v101, v101__h, v105)), base.F64_mul(base.Simd_p_f64x2_extract_lane(v101, v101__h, v100), base.Simd_p_f64x2_extract_lane(v91, v91__h, v105)))
	__sa1 = base.Simd_f64x2_relaxed_madd(base.Simd_p_pack(base.Simd_p_f64x2_add(v91, v91__h, v101, v101__h)), base.Simd_p_pack(base.Simd_p_f64x2_splat(v113)), [2]uint64{v89, v89__h})
	v115, v115__h = __sa1[0], __sa1[1]
	v116 = base.F64_add(v87, v113)
	v119, v119__h = base.Simd_p_f64x2_add(v90, v90__h, v101, v101__h)
	v121 = v81 - v105
	if v121 != 0 {
		v81 = v121
		v84 = v84 + int32(16)
		v87 = v116
		v89, v89__h = v115, v115__h
		v90, v90__h = v119, v119__h
		v91, v91__h = v101, v101__h
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v128 = v60 + v62<<(uint(int32(4))%32)
	v131 = v116
	v133, v133__h = v115, v115__h
	v134, v134__h = v119, v119__h
	goto L11
L17:
	;
	goto L16
L18:
	;
	__sv2, __sv2__h = base.Simd_p_f64x2_splat(v131)
	v154, v154__h = base.Simd_p_fx138(m, v133, v133__h, __sv2, __sv2__h, 0x4008000000000000, 0x4008000000000000)
	goto L20
L19:
	;
	__sv3, __sv3__h = base.Simd_p_f64x2_splat(base.F64_convert_i32_u(v72))
	v154, v154__h = base.Simd_p_f64x2_div(v134, v134__h, __sv3, __sv3__h)
	goto L20
L20:
	;
	if v56 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v168 = v55 - int32(1)
	if v168 != 0 {
		v43 = v128
		v53, v53__h = v165, v165__h
		v55 = v168
		v56 = int32(0)
		v58 = v164
		goto L6
	} else {
		goto L25
	}
L22:
	;
	v164 = v144
	v165, v165__h = v154, v154__h
	goto L21
L23:
	;
	goto L24
L24:
	;
	v164 = v58
	__sv5, __sv5__h = base.Simd_p_f64x2_splat(v144)
	__sa4 = base.Simd_f64x2_relaxed_madd(base.Simd_p_pack(base.Simd_p_f64x2_splat(v58)), [2]uint64{v53, v53__h}, base.Simd_p_pack(base.Simd_p_fx139(m, __sv5, __sv5__h, v154, v154__h)))
	__sv6, __sv6__h = base.Simd_p_f64x2_splat(base.F64_abs(base.F64_sub(v58, v144)))
	v165, v165__h = base.Simd_p_f64x2_div(__sa4[0], __sa4[1], __sv6, __sv6__h)
	goto L21
L25:
	;
	goto L7
L26:
	;
	v195 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	v196 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v202 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v199+int32(22))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	return int32(0)
L28:
	;
	if v202 != 0 {
		v244 = v202
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v210 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v199+int32(21))), 0, 1))) = uint8(v210)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v213 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v212 + v213
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v216)), 0, 1))) = uint8(v213)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v221)), 0, 4))) = v213
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v227 = v225 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v227)), 0, 8))) = v196
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v233 = int32(8)
	v234 = v232 + v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v234
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v234)), 0, 8))) = v195
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v239 + v233
	v244 = v202
	goto L1
}
func F__ZNK11Gis_polygon8simplifyEP6Stringd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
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
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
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
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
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
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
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
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v337 int32
	_ = v337
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	v4 = int32(0)
	v11, v11__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(18519724)
	v22 = int32(40)
	base.Simd_p_v128_store(m, v15, v22, v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 2))) = uint16(v4)
	v29 = F__ZN13Binary_string10real_allocEm(m, v15+v22, v4)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 0, 4))) = int32(0)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v38 + int32(4)
	goto L4
L3:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 1))))
	if v383 == int32(1) {
		goto L94
	} else {
		goto L95
	}
L4:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 76, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, l0, v15+int32(76))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v352 = int32(m.ExcTag)
	v353 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 1))))
	if v356 == int32(1) {
		goto L86
	} else {
		goto L87
	}
L7:
	;
	v48 = int32(1)
	if v46 != 0 {
		v376 = v48
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 96, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, l0, v15+int32(36))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v53 != 0 {
		v376 = v48
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	if base.Ui32(v55) < base.Ui32(int32(9)) {
		v376 = v48
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 5, 4)))
	if base.Ui32(v59-int32(8)) < base.Ui32(int32(-7)) {
		v376 = v48
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(int32(2))%32))), 18559024, 4)))
	if v66 == int32(0) {
		v376 = v48
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 20, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, v15+int32(60))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L6
	} else {
		goto L14
	}
L14:
	;
	if v72 == int32(0) {
		v376 = v48
		goto L3
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v55 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4))) = v58 + int32(9)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 72, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, float64) int32)(m, v72, v15+int32(36), l2)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	if v85 != 0 {
		v376 = v48
		goto L3
	} else {
		goto L17
	}
L17:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	if base.Ui32(v87) < base.Ui32(int32(9)) {
		v376 = v48
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 5, 4)))
	if base.Ui32(v91-int32(8)) < base.Ui32(int32(-7)) {
		v376 = v48
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(int32(2))%32))), 18559024, 4)))
	if v98 == int32(0) {
		v376 = v48
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 20, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, v15+int32(60))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	if v104 == int32(0) {
		v376 = v48
		goto L3
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4))) = v87 + v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v90 + int32(9)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 80, 4)))
	v117 = m.T0[v116].(func(*base.Module, int32, int32) int32)(m, v104, v15+int32(72))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	if v117 != 0 {
		v376 = v48
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4)))
	if base.Ui32(v119) < base.Ui32(int32(4)) {
		v376 = v48
		goto L3
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v125 = l1 + int32(4)
	v127 = F__ZN13Binary_string11realloc_rawEm(m, v125, int32(14))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	if v127 != 0 {
		v376 = v48
		goto L3
	} else {
		goto L27
	}
L27:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v130 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 13, 1))) = uint8(v130)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v133)), 0, 4))) = v130
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v137 + int32(5)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v143 = int32(4)
	v145 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v141+v143)), 0, 1))) = uint8(v145)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v148)), 0, 4))) = int32(3)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v154 = v152 + v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v154
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v154)), 0, 4))) = v158 + v145
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v162 + v143
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v167 = int32(9)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v172 = F__ZN6String6appendEPKcm(m, l1, v166+v167, v169-v167)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v175 = v15 + int32(16)
	v182 = int32(0)
	v183 = int32(1)
	goto L29
L29:
	;
	goto L32
L31:
	;
	v182 = v316
	v183 = v183 + int32(1)
	goto L29
L32:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	if base.Ui32(v183) <= base.Ui32(v190) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	goto L31
L34:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L6
	} else {
		goto L85
	}
L35:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
	if v320 == int32(0) {
		goto L31
	} else {
		goto L83
	}
L36:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
	if v309 != 0 {
		goto L79
	} else {
		goto L80
	}
L37:
	;
	v192 = int32(0)
	base.Simd_p_v128_store(m, v175, v192, v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 2))) = uint16(v192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(18519724)
	goto L40
L38:
	;
	goto L39
L39:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 9, 4))) = v190 - v182 + int32(1)
	v376 = int32(0)
	goto L3
L40:
	;
	v199 = F__ZN13Binary_string10real_allocEm(m, v175, int32(0))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v202)), 0, 4))) = int32(0)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v206 + int32(4)
	goto L44
L42:
	;
	goto L6
L43:
	;
	goto L41
L44:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 108, 4)))
	v214 = m.T0[v213].(func(*base.Module, int32, int32, int32) int32)(m, l0, v183, v15+int32(12))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L46
	} else {
		goto L49
	}
L46:
	;
	v283 = int32(m.ExcTag)
	v284 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
	if v287 == int32(1) {
		goto L68
	} else {
		goto L69
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))) = v216 + v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))) = v219 + int32(9)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 72, 4)))
	v249 = m.T0[v248].(func(*base.Module, int32, int32, float64) int32)(m, v233, v15+int32(12), l2)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L46
	} else {
		goto L56
	}
L48:
	;
	v316 = v182 + int32(1)
	goto L35
L49:
	;
	if v214 != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	if base.Ui32(v216) < base.Ui32(int32(9)) {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 5, 4)))
	if base.Ui32(v220-int32(8)) < base.Ui32(int32(-7)) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220<<(uint(int32(2))%32))), 18559024, 4)))
	if v227 == int32(0) {
		goto L48
	} else {
		goto L53
	}
L53:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 20, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32) int32)(m, v15+int32(60))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	if v233 != 0 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	goto L48
L56:
	;
	if v249 != 0 {
		goto L36
	} else {
		goto L57
	}
L57:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v255 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v15+int32(60), v253, v254)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L46
	} else {
		goto L58
	}
L58:
	;
	if v255 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v316 = v182 + int32(1)
	goto L35
L60:
	;
	goto L61
L61:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 80, 4)))
	v265 = m.T0[v264].(func(*base.Module, int32, int32) int32)(m, v255, v15+int32(72))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L46
	} else {
		goto L62
	}
L62:
	;
	if v265 != 0 {
		goto L36
	} else {
		goto L63
	}
L63:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4)))
	if base.Ui32(v267) <= base.Ui32(int32(3)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v316 = v182 + int32(1)
	goto L35
L65:
	;
	goto L66
L66:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v273 = int32(9)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v278 = F__ZN6String6appendEPKcm(m, l1, v272+v273, v275-v273)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L46
	} else {
		goto L67
	}
L67:
	;
	v316 = v182
	goto L35
L68:
	;
	v290 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))) = uint8(v290)
	goto L71
L69:
	;
	goto L70
L70:
	;
	goto L76
L71:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	F_my_free(m, v292)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L70
L73:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L34
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	{
		m.ExcTag = uint32(v283)
		m.ExcVals[0] = uint64(v284)
		m.ExcPending = 1
	}
	goto L78
L78:
	;
	goto L6
L79:
	;
	v310 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))) = uint8(v310)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	F_my_free(m, v312)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L34
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v376 = int32(1)
	goto L3
L82:
	;
	goto L81
L83:
	;
	v323 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))) = uint8(v323)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	F_my_free(m, v325)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L34
	} else {
		goto L84
	}
L84:
	;
	goto L33
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	v359 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 1))) = uint8(v359)
	goto L89
L87:
	;
	goto L88
L88:
	;
	{
		m.ExcTag = uint32(v352)
		m.ExcVals[0] = uint64(v353)
		m.ExcPending = 1
	}
	goto L1
L89:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	F_my_free(m, v361)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L1
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	v386 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 1))) = uint8(v386)
	goto L97
L95:
	;
	goto L96
L96:
	;
	m.G0 = v15 + int32(80)
	return v376
L97:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	F_my_free(m, v388)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L1
	} else {
		goto L101
	}
L100:
	;
	goto L98
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
