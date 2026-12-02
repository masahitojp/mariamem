package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DecodeECC_DSA_Sig_Bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v34 int32
	_ = v34
	v7 = int32(0)
	v8 = m.G0
	v9 = int32(112)
	v10 = v8 - v9
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v7
	v15 = v10 + int32(16)
	base.MemoryFill(m, v15, v7, int32(84))
	v19 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 1))) = uint8(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 1))) = uint8(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = l4
	v34 = F_GetASN_Items(m, int32(15940024), v15, int32(3), int32(1), l0, v10+int32(12), l1)
	mBase = m.M
	m.G0 = v10 + v9
	return v34
}
func F_DeriveTlsKeys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v40 int32
	_ = v40
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	v11 = m.G0
	v13 = v11 - int32(288)
	m.G0 = v13
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	base.MemoryFill(m, v13, int32(0), int32(224))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v22 == int32(3) {
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
		if base.Ui32(int32(2)) < base.Ui32(v26) {
			v30 = int32(1)
		} else {
			v30 = int32(0)
		}
	} else {
		v30 = int32(0)
	}
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v40 = int32(224)
	base.Simd_p_fx28(m, v21, v13)
	v53 = (v15 + (v16 + v17)) << (uint(int32(1)) % 32)
	v55 = v21 + int32(165)
	v56 = int32(48)
	v57 = int32(15919568)
	v58 = int32(13)
	v60 = v13 + v40
	v61 = int32(64)
	v63 = m.G0
	v65 = v63 - int32(128)
	m.G0 = v65
	if v30 != 0 {
		base.MemoryCopy(m, v65, v57, v58)
		base.MemoryCopy(m, v58+v65, v60, v61)
		v73 = int32(4)
		if v33 <= v73 {
			v77 = v73
		} else {
			v77 = v33
		}
		if v33 == int32(8) {
			v80 = v73
		} else {
			v80 = v77
		}
		v81 = F_wc_PRF(m, v13, v53, v55, v56, v65, int32(77), v80, v32, v31)
		mBase = m.M
		v85 = v81
	} else {
		v82 = F_wc_PRF_TLSv1(m, v13, v53, v55, v56, v57, v58, v60, v61, v32, v31)
		mBase = m.M
		v85 = v82
	}
	m.G0 = v65 + int32(128)
	if v85 == int32(0) {
		v97 = l0 + int32(516)
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
		if v98 == int32(0) {
			v108 = v97
		} else {
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
			if v101 != int32(1) {
				v108 = v97
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = int32(2)
				v108 = v98 + int32(56)
			}
		}
		v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
		if v109 == int32(2) {
			v132 = int32(1)
			v133 = int32(0)
		} else {
			v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
			if v115 != 0 {
				base.MemoryCopy(m, v108, v13, v115)
			} else {
			}
			if v115 != 0 {
				base.MemoryCopy(m, v108-int32(-64), v13+v115, v115)
			} else {
			}
			v132 = int32(1)
			v133 = v115 + v115
		}
		v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
		if v132 != 0 {
			if v134 != 0 {
				base.MemoryCopy(m, v108+int32(128), v13+v133, v134)
			} else {
			}
			v140 = v133 + v134
		} else {
			v140 = v133
		}
		if v134 != 0 {
			base.MemoryCopy(m, v108+int32(160), v13+v140, v134)
		} else {
		}
		v147 = v140 + v134
		v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
		if v132 != 0 {
			if v149 != 0 {
				base.MemoryCopy(m, v108+int32(192), v13+v147, v149)
			} else {
			}
			v155 = v147 + v149
		} else {
			v155 = v147
		}
		if v149 == int32(0) {
		} else {
			base.MemoryCopy(m, v108+int32(208), v13+v155, v149)
		}
		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
		if v164 == int32(2) {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 224, 8))) = int64(0)
		} else {
		}
		v170 = int32(0)
	} else {
		v170 = v85
	}
	v171 = base.AtomicFence(m)
	base.MemoryFill(m, v13, int32(0), int32(224))
	v175 = base.AtomicFence(m)
	m.G0 = v13 + int32(288)
	return v170
}
func F_DesSetKey(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v113 int32
	_ = v113
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v274 int64
	_ = v274
	var v275 int64
	_ = v275
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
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
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(128)
	v22 = v4
	for {
		v33 = int32(15941360)
		v36 = int32(0)
		v41, v41__h, v43, v43__h = base.Simd_p_fx46(m, v22, 0xffffffffffffffff, 0xffffffffffffffff, 0x700000007, 0x700000007)
		v44 = int32(3)
		v46 = int32(2)
		v54 = int32(1)
		v74, v74__h, v76, v76__h = base.Simd_p_fx47(m, v33+base.Simd_p_i32x4_extract_lane(v43, v43__h, v36)<<(uint(v46)%32), v33+base.Simd_p_i32x4_extract_lane(v43, v43__h, v54)<<(uint(v46)%32), v33+base.Simd_p_i32x4_extract_lane(v43, v43__h, v46)<<(uint(v46)%32), v33+base.Simd_p_i32x4_extract_lane(v43, v43__h, v44)<<(uint(v46)%32), v41, v41__h)
		v90, v90__h = base.Simd_p_v128_load8_splat(m, l0+base.Simd_p_i32x4_extract_lane(v76, v76__h, v36), v36)
		v93, v93__h = base.Simd_p_v128_load8_lane(m, l0+base.Simd_p_i32x4_extract_lane(v76, v76__h, v54), v36, v54, v90, v90__h)
		v96, v96__h = base.Simd_p_v128_load8_lane(m, l0+base.Simd_p_i32x4_extract_lane(v76, v76__h, v46), v36, v46, v93, v93__h)
		v99, v99__h = base.Simd_p_v128_load8_lane(m, l0+base.Simd_p_i32x4_extract_lane(v76, v76__h, v44), v36, v44, v96, v96__h)
		__sv1, __sv1__h = base.Simd_p_fx48(m, v74, v74__h, v99, v99__h, 0x0, 0x0, v76, v76__h, 0x101010101010101, 0x101010101010101)
		base.Simd_p_v128_store32_lane(m, v17+v22, v36, v36, __sv1, __sv1__h)
		v113 = v22 + int32(4)
		if v113 != int32(56) {
			v22 = v113
			continue
		} else {
			break
		}
		break
	}
	v128 = v4
	for {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 8))) = int64(0)
		v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(15941392))), 0, 1))))
		v140 = int32(0)
		for {
			v154 = v140 + v17
			v155 = int32(56)
			v157 = v140 + v138
			v158 = int32(28)
			if base.Ui32(v140) < base.Ui32(v158) {
				v164 = v158
			} else {
				v164 = v155
			}
			if base.Ui32(v157) < base.Ui32(v164) {
				v166 = v157
			} else {
				v166 = v157 - v158
			}
			v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v166)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v155)), 0, 1))) = uint8(v168)
			v173 = v157 + int32(1)
			if base.Ui32(v173) < base.Ui32(v164) {
				v177 = v173
			} else {
				v177 = v157 - int32(27)
			}
			v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v177)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(57))), 0, 1))) = uint8(v179)
			v182 = v140 + int32(2)
			if v182 != int32(56) {
				v140 = v182
				continue
			} else {
				break
			}
			break
		}
		v186 = int32(0)
		for {
			v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(15941408))), 0, 1))))
			v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(56)+v202-int32(1))), 0, 1))))
			if v206 != 0 {
				v207 = int32(255)
				v209 = int32(6)
				v210 = base.I32_div_u_s(v186&v207, v209)
				v211 = v17 + int32(112) + v210
				v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
				v218 = int32(2)
				v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v186-v210*v209)&v207<<(uint(v218)%32)+int32(15941360))), 0, 4)))
				v225 = v212 | int32(base.Ui32(v222)>>(uint(v218)%32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v225)
			} else {
			}
			v230 = v186 + int32(1)
			if v230 != int32(48) {
				v186 = v230
				continue
			} else {
				break
			}
			break
		}
		v235 = l2 + v128<<(uint(int32(3))%32)
		v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 118, 1))))
		v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 114, 1))))
		v238 = int32(16)
		v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))))
		v241 = int32(24)
		v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 116, 1))))
		v245 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v236 | (v237<<(uint(v238)%32) | v240<<(uint(v241)%32) | v244<<(uint(v245)%32))
		v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 119, 1))))
		v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 115, 1))))
		v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 113, 1))))
		v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 117, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = v250 | (v251<<(uint(v238)%32) | v254<<(uint(v241)%32) | v258<<(uint(v245)%32))
		v265 = v128 + int32(1)
		if v265 != v238 {
			v128 = v265
			continue
		} else {
			break
		}
		break
	}
	if l1 == int32(1) {
		v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v271
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 8))) = v270
		v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
		v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v275
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 8))) = v274
		v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v279
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8))) = v278
		v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
		v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4))) = v283
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v282
		v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4)))
		v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v287
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v286
		v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
		v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4))) = v291
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v290
		v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
		v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4))) = v295
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4))) = v294
		v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
		v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v299
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v298
		v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
		v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4))) = v303
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4))) = v302
		v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
		v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4))) = v307
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4))) = v306
		v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
		v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4))) = v311
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v310
		v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
		v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v315
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4))) = v314
		v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
		v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v319
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))) = v318
	} else {
	}
	return
}
func F_data_store(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v59 int64
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int64
	_ = v72
	var v75 float64
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int64
	_ = v106
	var v109 int64
	_ = v109
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int64
	_ = v123
	var v126 int64
	_ = v126
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int64
	_ = v140
	var v143 int64
	_ = v143
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int64
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v238 int64
	_ = v238
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v251 int64
	_ = v251
	var v254 int64
	_ = v254
	var v257 int64
	_ = v257
	var v258 int64
	_ = v258
	var v271 int64
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v281 int64
	_ = v281
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int64
	_ = v294
	var v297 int64
	_ = v297
	var v300 int64
	_ = v300
	var v301 int64
	_ = v301
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v706 int32
	_ = v706
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769, v769__h uint64
	_, _ = v769, v769__h
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v800 int32
	_ = v800
	var v801, v801__h uint64
	_, _ = v801, v801__h
	var v802, v802__h uint64
	_, _ = v802, v802__h
	var v805 int32
	_ = v805
	var v810, v810__h uint64
	_, _ = v810, v810__h
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v842, v842__h uint64
	_, _ = v842, v842__h
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v922 int32
	_ = v922
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v1002 int32
	_ = v1002
	var v1007 int32
	_ = v1007
	var v1015 int32
	_ = v1015
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1070 int32
	_ = v1070
	var v1085 int32
	_ = v1085
	var v1114 int32
	_ = v1114
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1130 int32
	_ = v1130
	var v1143 int32
	_ = v1143
	var v1147, v1147__h uint64
	_, _ = v1147, v1147__h
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1178 int32
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1202 int32
	_ = v1202
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1328 int32
	_ = v1328
	var v1330 int32
	_ = v1330
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1340 int32
	_ = v1340
	var v1342 int32
	_ = v1342
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1367 int32
	_ = v1367
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1375 int32
	_ = v1375
	var v1380 int32
	_ = v1380
	var v1382 int32
	_ = v1382
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1410 int32
	_ = v1410
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1417 int32
	_ = v1417
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	switch v10 - int32(1) {
	case 0:
		goto L10
	case 1:
		goto L9
	case 2:
		goto L8
	case 3:
		goto L7
	case 4:
		goto L6
	case 5:
		goto L5
	case 6:
		goto L4
	case 7:
		goto L3
	case 8:
		goto L2
	default:
		v1417 = v4
		goto L1
	}
L1:
	;
	return v1417
L2:
	;
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(12))), 0, 4)))
	v1411 = F_dynstr_append_mem(m, l0, v1407, v1410)
	mBase = m.M
	v1412 = m.ExcPending
	if v1412 != 0 {
		goto L11
	} else {
		goto L226
	}
L3:
	;
	v1402 = F_dynamic_column_time_store(m, l0, l1+int32(8), l2)
	mBase = m.M
	v1403 = m.ExcPending
	if v1403 != 0 {
		goto L11
	} else {
		goto L225
	}
L4:
	;
	v1350 = F_dynstr_realloc(m, l0, int32(3))
	mBase = m.M
	v1351 = m.ExcPending
	if v1351 != 0 {
		goto L11
	} else {
		goto L214
	}
L5:
	;
	v1296 = F_dynstr_realloc(m, l0, int32(3))
	mBase = m.M
	v1297 = m.ExcPending
	if v1297 != 0 {
		goto L11
	} else {
		goto L202
	}
L6:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v186 = v184 + v185
	if v186 == int32(0) {
		v1417 = v4
		goto L1
	} else {
		goto L57
	}
L7:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))))
	v94 = F_dynstr_realloc(m, l0, int32(10))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L11
	} else {
		goto L32
	}
L8:
	;
	v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v77 = F_dynstr_realloc(m, l0, int32(8))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L11
	} else {
		goto L28
	}
L9:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v49 = F_dynstr_realloc(m, l0, int32(8))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L11
	} else {
		goto L20
	}
L10:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v15 = F_dynstr_realloc(m, l0, int32(8))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v15 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(-3)
L14:
	;
	goto L15
L15:
	;
	v22 = v13 << (uint(int64(1)) % 64)
	v24 = v13 >> (uint(int64(63)) % 64)
	if v22 == v24 {
		v1417 = v4
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v31 = v24 ^ v22
	goto L17
L17:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v36 + int32(1)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v40)), 0, 1))) = uint8(v31)
	v44 = int64(base.Ui64(v31) >> (uint(int64(8)) % 64))
	if v44 != int64(0) {
		v31 = v44
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v1417 = v4
	goto L1
L19:
	;
	goto L18
L20:
	;
	if v49 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return int32(-3)
L22:
	;
	goto L23
L23:
	;
	if v47 == int64(0) {
		v1417 = v4
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v59 = v47
	goto L25
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v64 + int32(1)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v68)), 0, 1))) = uint8(v59)
	v72 = int64(base.Ui64(v59) >> (uint(int64(8)) % 64))
	if v72 != int64(0) {
		v59 = v72
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v1417 = v4
	goto L1
L27:
	;
	goto L26
L28:
	;
	if v77 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return int32(-3)
L30:
	;
	goto L31
L31:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v82)), 0, 8))) = v75
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v85 + int32(8)
	return int32(0)
L32:
	;
	if v94 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	return int32(-3)
L34:
	;
	goto L35
L35:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v98 + int32(1)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v106 = int64(0)
	v109 = int64(base.Ui64(v92) >> (uint(int64(7)) % 64))
	v111 = base.B2i32(v109 == v106)
	if v109 == v106 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v112 = v106
	goto L38
L37:
	;
	v112 = int64(128)
	goto L38
L38:
	;
	v113 = v92&int64(127) | v112
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v102)), 0, 1))) = uint8(v113)
	if v109 == v106 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v180 = F_dynstr_append_mem(m, l0, v178, v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L11
	} else {
		goto L53
	}
L40:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v115 + int32(1)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v123 = int64(0)
	v126 = int64(base.Ui64(v92) >> (uint(int64(14)) % 64))
	v128 = base.B2i32(v126 == v123)
	if v126 == v123 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v129 = v123
	goto L43
L42:
	;
	v129 = int64(128)
	goto L43
L43:
	;
	v130 = v109&int64(127) | v129
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v119)), 0, 1))) = uint8(v130)
	if v126 == v123 {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132 + int32(1)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v140 = int64(0)
	v143 = int64(base.Ui64(v92) >> (uint(int64(21)) % 64))
	v145 = base.B2i32(v143 == v140)
	if v143 == v140 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v146 = v140
	goto L47
L46:
	;
	v146 = int64(128)
	goto L47
L47:
	;
	v147 = v126&int64(127) | v146
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v136)), 0, 1))) = uint8(v147)
	if v143 == v140 {
		goto L39
	} else {
		goto L48
	}
L48:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v149 + int32(1)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v157 = int64(0)
	v160 = int64(base.Ui64(v92) >> (uint(int64(28)) % 64))
	v162 = base.B2i32(v160 == v157)
	if v160 == v157 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v163 = v157
	goto L51
L50:
	;
	v163 = int64(128)
	goto L51
L51:
	;
	v164 = v143&int64(127) | v163
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v153)), 0, 1))) = uint8(v164)
	if v160 == v157 {
		goto L39
	} else {
		goto L52
	}
L52:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v166 + int32(1)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v170)), 0, 1))) = uint8(v160)
	goto L39
L53:
	;
	if v180 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v182 = int32(-3)
	goto L56
L55:
	;
	v182 = int32(0)
	goto L56
L56:
	;
	return v182
L57:
	;
	v189 = int32(65535)
	v192 = v184 & v189
	v194 = v186&v189 - v192
	v195 = int32(9)
	v196 = base.I32_div_s(v194, v195)
	v197 = int32(-36)
	v199 = int32(2)
	v202 = int32(16035104)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196*v197+v194<<(uint(v199)%32)+v202)), 0, 4)))
	v206 = base.I32_div_u_s(v192, v195)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206*v197+v192<<(uint(v199)%32)+v202)), 0, 4)))
	v219 = v204 + (v196+v206)<<(uint(v199)%32) + v218
	goto L58
L58:
	;
	v222 = F_dynstr_realloc(m, l0, v219+int32(20))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L11
	} else {
		goto L59
	}
L59:
	;
	if v222 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(-3)
L61:
	;
	goto L62
L62:
	;
	v227 = l1 + int32(44)
	v228 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))))
	v230 = F_dynstr_realloc(m, l0, int32(10))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L11
	} else {
		goto L63
	}
L63:
	;
	if v230 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v238 = v228
	goto L67
L65:
	;
	goto L66
L66:
	;
	v271 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v273 = F_dynstr_realloc(m, l0, int32(10))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L11
	} else {
		goto L73
	}
L67:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v243 + int32(1)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v251 = int64(0)
	v254 = int64(base.Ui64(v238) >> (uint(int64(7)) % 64))
	if v254 == v251 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L66
L69:
	;
	v257 = v251
	goto L71
L70:
	;
	v257 = int64(128)
	goto L71
L71:
	;
	v258 = v238&int64(127) | v257
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+v247)), 0, 1))) = uint8(v258)
	if v254 != int64(0) {
		v238 = v254
		goto L67
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	if v273 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v281 = v271
	goto L77
L75:
	;
	goto L76
L76:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v316 = v314 + v315
	v319 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))))
	v346 = m.G0
	v348 = v346 - int32(16)
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 12, 1))))
	if v351 != 0 {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v286 + int32(1)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v294 = int64(0)
	v297 = int64(base.Ui64(v281) >> (uint(int64(7)) % 64))
	if v297 == v294 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	v300 = v294
	goto L81
L80:
	;
	v300 = int64(128)
	goto L81
L81:
	;
	v301 = v281&int64(127) | v300
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+v290)), 0, 1))) = uint8(v301)
	if v297 != int64(0) {
		v281 = v297
		goto L77
	} else {
		goto L82
	}
L82:
	;
	goto L78
L83:
	;
	v1290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1290 + v219
	return int32(0)
L84:
	;
	v352 = int32(-1)
	goto L86
L85:
	;
	v352 = int32(0)
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 12, 4))) = v352
	v354 = int32(9)
	v355 = base.I32_div_u_s(v319, v354)
	v356 = int32(-9)
	v358 = v355*v356 + v319
	v359 = int32(2)
	v361 = int32(16035104)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358<<(uint(v359)%32)+v361)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	v366 = base.I32_div_s(v364, v354)
	v369 = v366*v356 + v364
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(v359)%32)+v361)), 0, 4)))
	v376 = v366 << (uint(v359) % 32)
	v377 = v374 + v376
	v378 = v186&int32(65535) - v319
	v380 = base.I32_div_s(v378, v354)
	v383 = v380*v356 + v378
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383<<(uint(v359)%32)+v361)), 0, 4)))
	v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 2))))
	v393 = base.I32_rem_s(v389-int32(1), v354)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(60))), 0, 4)))
	if v389 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v598 = v569 & int32(65535)
	if int32(0)-v598 == v377 {
		goto L112
	} else {
		goto L113
	}
L88:
	;
	v568 = v396
	v569 = int32(0)
	goto L87
L89:
	;
	goto L90
L90:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	if v400 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v491 = base.I32_rem_u_s((v459-int32(1))&int32(65535), int32(9))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491<<(uint(int32(2))%32))), 16035024, 4)))
	if v460 < v494 {
		goto L106
	} else {
		goto L107
	}
L92:
	;
	v459 = v389
	v460 = v400
	v461 = v396
	goto L91
L93:
	;
	goto L94
L94:
	;
	v402 = v396 + int32(4)
	v405 = v389 + (v393 ^ int32(-1))
	v407 = v405 & int32(65535)
	if v407 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v568 = v402
	v569 = int32(0)
	goto L87
L96:
	;
	goto L97
L97:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	if v411 != 0 {
		v459 = v405
		v460 = v411
		v461 = v402
		goto L91
	} else {
		goto L98
	}
L98:
	;
	v414 = v407
	v416 = v396 + int32(8)
	goto L100
L99:
	;
	v459 = v445
	v460 = v448
	v461 = v450 - int32(4)
	goto L91
L100:
	;
	v445 = v414 - int32(9)
	v447 = v445 & int32(65535)
	if v447 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v568 = v416
	v569 = int32(0)
	goto L87
L102:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	v450 = v416 + int32(4)
	if v448 == int32(0) {
		v414 = v447
		v416 = v450
		goto L100
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	goto L101
L105:
	;
	goto L99
L106:
	;
	v496 = v491
	v499 = v459
	goto L109
L107:
	;
	v539 = v459
	goto L108
L108:
	;
	v568 = v461
	v569 = v539
	goto L87
L109:
	;
	v526 = int32(1)
	v527 = v499 - v526
	v529 = v496 - v526
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	if v460 < v534 {
		v496 = v529
		v499 = v527
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v539 = v527
	goto L108
L111:
	;
	goto L110
L112:
	;
	v601 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 12, 4))) = v601
	v607 = v348 + int32(12)
	v608 = int32(1)
	v609 = v601
	goto L114
L113:
	;
	v607 = v568
	v608 = v378
	v609 = v352
	goto L114
L114:
	;
	v610 = int32(2)
	v611 = v355 << (uint(v610) % 32)
	v612 = v611 + v363
	v614 = v380 << (uint(v610) % 32)
	v615 = v614 + v388
	v618 = base.I32_div_u_s(v598, int32(9))
	v621 = v618*int32(-9) + v598
	if v608 < v598 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v377 <= v612 {
		goto L129
	} else {
		goto L130
	}
L116:
	;
	v628 = int32(0)
	if v628 < v621 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	goto L118
L118:
	;
	v640 = int32(2)
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621<<(uint(v640)%32)+int32(16035104))), 0, 4)))
	v647 = v644 + v618<<(uint(v640)%32)
	if v615 <= v647 {
		v653 = v607
		v654 = v621
		v655 = v618
		v657 = v316
		goto L115
	} else {
		goto L125
	}
L119:
	;
	v631 = int32(4)
	goto L121
L120:
	;
	v631 = v628
	goto L121
L121:
	;
	v634 = int32(0)
	if v634 < v383 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v637 = int32(-4)
	goto L124
L123:
	;
	v637 = v634
	goto L124
L124:
	;
	v653 = v607 + (v618-v380)<<(uint(int32(2))%32) + v631 + v637
	v654 = v383
	v655 = v380
	v657 = v316
	goto L115
L125:
	;
	v649 = v615 - v647
	if v649 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	base.MemoryFill(m, v316, v609, v649)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v653 = v607
	v654 = v621
	v655 = v618
	v657 = v649 + v316
	goto L115
L129:
	;
	if v369 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	v670 = v358
	v671 = v355
	v672 = v612
	goto L131
L131:
	;
	if v654 != 0 {
		goto L137
	} else {
		goto L138
	}
L132:
	;
	v670 = v667
	v671 = v668
	v672 = v669
	goto L131
L133:
	;
	v667 = v369
	v668 = v366
	v669 = v612
	goto L132
L134:
	;
	if v612 <= v377 {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	if v366 == v355 {
		v667 = v358
		v668 = v355
		v669 = v377
		goto L132
	} else {
		goto L136
	}
L136:
	;
	v667 = int32(0)
	v668 = v366 + int32(1)
	v669 = v612
	goto L132
L137:
	;
	v675 = int32(8)
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	v678 = v654 << (uint(int32(2)) % 32)
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(16035024))), 0, 4)))
	v682 = base.I32_rem_s(v676, v681)
	v683 = v609 ^ v682
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(16035104))), 0, 4)))
	switch v686 - int32(1) {
	case 0:
		v706 = v683
		goto L141
	case 1:
		v699 = v675
		v700 = v683
		goto L142
	case 2:
		v694 = v675
		v695 = int32(16)
		v696 = v683
		goto L143
	case 3:
		goto L144
	default:
		goto L140
	}
L138:
	;
	v720 = v653
	v722 = v657
	goto L139
L139:
	;
	v727 = v655 + v671
	if v727 <= int32(0) {
		goto L146
	} else {
		goto L147
	}
L140:
	;
	v720 = v653 + int32(4)
	v722 = v657 + v686
	goto L139
L141:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 1))) = uint8(v706)
	goto L140
L142:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 1, 1))) = uint8(v700)
	v706 = int32(base.Ui32(v683) >> (uint(v699) % 32))
	goto L141
L143:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 2, 1))) = uint8(v696)
	v699 = v695
	v700 = int32(base.Ui32(v683) >> (uint(v694) % 32))
	goto L142
L144:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 3, 1))) = uint8(v683)
	v694 = int32(16)
	v695 = int32(24)
	v696 = int32(base.Ui32(v683) >> (uint(int32(8)) % 32))
	goto L143
L145:
	;
	if v670 != 0 {
		goto L164
	} else {
		goto L165
	}
L146:
	;
	v933 = v720
	v936 = v722
	goto L145
L147:
	;
	goto L148
L148:
	;
	v734 = v720 + v727<<(uint(int32(2))%32)
	v736 = v720 + int32(4)
	if base.Ui32(v736) < base.Ui32(v734) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	v884 = v854
	v887 = v857
	goto L161
L150:
	;
	v854 = v720
	v857 = v722
	goto L149
L151:
	;
	v738 = v734
	goto L153
L152:
	;
	v738 = v736
	goto L153
L153:
	;
	v739 = v720 ^ int32(-1) + v738
	if base.Ui32(v739) < base.Ui32(int32(60)) {
		goto L150
	} else {
		goto L154
	}
L154:
	;
	v748 = v739&int32(-4) + int32(4)
	v749 = v722 + v748
	if base.B2i32(base.Ui32(v722) < base.Ui32(v348+int32(16)))&base.B2i32(base.Ui32(v348+int32(12)) < base.Ui32(v749)) != 0 {
		goto L150
	} else {
		goto L155
	}
L155:
	;
	if base.B2i32(base.Ui32(v720) < base.Ui32(v749))&base.B2i32(base.Ui32(v722) < base.Ui32(v748+v720)) != 0 {
		goto L150
	} else {
		goto L156
	}
L156:
	;
	v758 = int32(2)
	v761 = int32(base.Ui32(v739)>>(uint(v758)%32)) + int32(1)
	v763 = v761 & int32(2147483644)
	v765 = v763 << (uint(v758) % 32)
	v766 = v720 + v765
	v767 = v765 + v722
	v769, v769__h = base.Simd_p_v128_load32_splat(m, v348, int32(12))
	v772 = v720
	v774 = v722
	v777 = v763
	goto L157
L157:
	;
	v800 = int32(0)
	v805 = int32(16)
	v802, v802__h, v810, v810__h = base.Simd_p_fx110(m, v772, v769, v769__h)
	v813 = int32(2)
	v817 = int32(3)
	v819 = int32(1)
	__sv8, __sv8__h = base.Simd_p_fx111(m, v802, v802__h)
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v813, base.Simd_p_i32x4_extract_lane(v810, v810__h, v800))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v817, base.Simd_p_i32x4_extract_lane(v802, v802__h, v800))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(6), base.Simd_p_i32x4_extract_lane(v810, v810__h, v819))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(7), base.Simd_p_i32x4_extract_lane(v802, v802__h, v819))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(10), base.Simd_p_i32x4_extract_lane(v810, v810__h, v813))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(11), base.Simd_p_i32x4_extract_lane(v802, v802__h, v813))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(14), base.Simd_p_i32x4_extract_lane(v810, v810__h, v817))
	v842, v842__h = base.Simd_p_i8x16_replace_lane(__sv1, __sv1__h, int32(15), base.Simd_p_i32x4_extract_lane(v802, v802__h, v817))
	base.Simd_p_v128_store(m, v774, v800, v842, v842__h)
	v850 = v777 - int32(4)
	if v850 != 0 {
		v772 = v772 + v805
		v774 = v774 + v805
		v777 = v850
		goto L157
	} else {
		goto L159
	}
L158:
	;
	if v763 == v761 {
		v933 = v766
		v936 = v767
		goto L145
	} else {
		goto L160
	}
L159:
	;
	goto L158
L160:
	;
	v854 = v766
	v857 = v767
	goto L149
L161:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 12, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 4)))
	v916 = v914 ^ v915
	v922 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4))) = int32(base.Ui32((v916^base.I32_rotr(v916, int32(16)))&int32(-16711936))>>(uint(v922)%32)) ^ base.I32_rotr(v916, v922)
	v928 = int32(4)
	v929 = v887 + v928
	v931 = v884 + v928
	if base.Ui32(v931) < base.Ui32(v734) {
		v884 = v931
		v887 = v929
		goto L161
	} else {
		goto L163
	}
L162:
	;
	v933 = v931
	v936 = v929
	goto L145
L163:
	;
	goto L162
L164:
	;
	v966 = v670<<(uint(int32(2))%32) + int32(16035104)
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	if v671 < v355 {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	v1085 = v936
	goto L166
L166:
	;
	if v672 <= v377 {
		goto L181
	} else {
		goto L182
	}
L167:
	;
	v1040 = int32(8)
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 12, 4)))
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 0, 4)))
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v1015)<<(uint(int32(2))%32)+int32(16035060))), 0, 4)))
	v1050 = base.I32_div_s(v1042, v1049)
	v1051 = v1041 ^ v1050
	switch v967 - int32(1) {
	case 0:
		v1070 = v1051
		goto L177
	case 1:
		v1064 = v1040
		v1065 = v1051
		goto L178
	case 2:
		v1059 = v1040
		v1060 = v1051
		v1061 = int32(16)
		goto L179
	case 3:
		goto L180
	default:
		goto L176
	}
L168:
	;
	v970 = int32(9)
	goto L170
L169:
	;
	v970 = v358
	goto L170
L170:
	;
	if v970 <= v670 {
		v1015 = v670
		goto L167
	} else {
		goto L171
	}
L171:
	;
	v974 = v966
	v978 = v670
	goto L172
L172:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 0, 4)))
	if v1002 != v967 {
		v1015 = v978
		goto L167
	} else {
		goto L174
	}
L173:
	;
	v1015 = v970
	goto L167
L174:
	;
	v1007 = v978 + int32(1)
	if v970 != v1007 {
		v974 = v974 + int32(4)
		v978 = v1007
		goto L172
	} else {
		goto L175
	}
L175:
	;
	goto L173
L176:
	;
	v1085 = v936 + v967
	goto L166
L177:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 0, 1))) = uint8(v1070)
	goto L176
L178:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 1, 1))) = uint8(v1065)
	v1070 = int32(base.Ui32(v1051) >> (uint(v1064) % 32))
	goto L177
L179:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 2, 1))) = uint8(v1060)
	v1064 = v1061
	v1065 = int32(base.Ui32(v1051) >> (uint(v1059) % 32))
	goto L178
L180:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 3, 1))) = uint8(v1051)
	v1059 = int32(16)
	v1060 = int32(base.Ui32(v1051) >> (uint(int32(8)) % 32))
	v1061 = int32(24)
	goto L179
L181:
	;
	v1286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	v1288 = v1286 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))) = uint8(v1288)
	goto L83
L182:
	;
	v1114 = v316 + v612 + v615
	if base.Ui32(v1114) <= base.Ui32(v1085) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v1120 = int32(-1)
	v1122 = v363 + v388 + v316 + v614 + v611 + (v1085 ^ v1120)
	v1126 = v672 + (v374 ^ v1120) - v376
	if base.Ui32(v1122) < base.Ui32(v1126) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v1218 = v1186
	v1221 = v1202 - int32(1)
	goto L198
L185:
	;
	v1128 = v1122
	goto L187
L186:
	;
	v1128 = v1126
	goto L187
L187:
	;
	v1130 = v1128 + int32(1)
	if base.Ui32(v1130) < base.Ui32(int32(20)) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v1186 = v1085
	v1202 = v672
	goto L184
L189:
	;
	goto L190
L190:
	;
	if base.Ui32(v348+int32(16)) <= base.Ui32(v1085) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v1143 = v1130 & int32(-4)
	v1147, v1147__h = base.Simd_p_v128_load8_splat(m, v348, int32(12))
	v1151 = v1085
	v1152 = v1143
	goto L194
L192:
	;
	if base.Ui32(v1128+v1085+int32(1)) <= base.Ui32(v348+int32(12)) {
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v1186 = v1085
	v1202 = v672
	goto L184
L194:
	;
	v1178 = int32(0)
	base.Simd_p_v128_store32_lane(m, v1151, v1178, v1178, v1147, v1147__h)
	v1181 = int32(4)
	v1184 = v1152 - v1181
	if v1184 != 0 {
		v1151 = v1151 + v1181
		v1152 = v1184
		goto L194
	} else {
		goto L196
	}
L195:
	;
	if v1130 == v1143 {
		goto L181
	} else {
		goto L197
	}
L196:
	;
	goto L195
L197:
	;
	v1186 = v1085 + v1143
	v1202 = v672 - v1143
	goto L184
L198:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 1))) = uint8(v1248)
	if v1221 <= v377 {
		goto L181
	} else {
		goto L200
	}
L199:
	;
	goto L181
L200:
	;
	v1251 = int32(1)
	v1254 = v1218 + v1251
	if base.Ui32(v1254) < base.Ui32(v1114) {
		v1218 = v1254
		v1221 = v1221 - v1251
		goto L198
	} else {
		goto L201
	}
L201:
	;
	goto L199
L202:
	;
	if v1296 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	return int32(-3)
L204:
	;
	goto L205
L205:
	;
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1304 = v1302 + v1303
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v1307 = v1305 + int32(2)
	if int32(1)<<(uint(v1307)%32)&int32(19) != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 0, 1))) = uint8(v1328)
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1334 = int32(3)
	v1336 = v1330<<(uint(int32(1))%32) | int32(base.Ui32(v1333)>>(uint(v1334)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 1, 1))) = uint8(v1336)
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1340 = int32(base.Ui32(v1338) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 2, 1))) = uint8(v1340)
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1342 + v1334
	v1346 = F_dynamic_column_time_store(m, l0, l1+int32(8), l2)
	mBase = m.M
	v1347 = m.ExcPending
	if v1347 != 0 {
		goto L11
	} else {
		goto L213
	}
L207:
	;
	v1315 = base.B2i32(base.Ui32(v1307) <= base.Ui32(int32(4)))
	goto L209
L208:
	;
	v1315 = int32(0)
	goto L209
L209:
	;
	if v1315 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1328 = v1318 | v1319<<(uint(int32(5))%32)
	goto L206
L211:
	;
	goto L212
L212:
	;
	v1323 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v1323
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(0)
	v1328 = v1323
	goto L206
L213:
	;
	return v1346
L214:
	;
	if v1350 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	return int32(-3)
L216:
	;
	goto L217
L217:
	;
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1356 = v1354 + v1355
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v1359 = v1357 + int32(2)
	if int32(1)<<(uint(v1359)%32)&int32(19) != 0 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 0, 1))) = uint8(v1380)
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1386 = int32(3)
	v1388 = v1382<<(uint(int32(1))%32) | int32(base.Ui32(v1385)>>(uint(v1386)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 1, 1))) = uint8(v1388)
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1392 = int32(base.Ui32(v1390) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 2, 1))) = uint8(v1392)
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1394 + v1386
	return int32(0)
L219:
	;
	v1367 = base.B2i32(base.Ui32(v1359) <= base.Ui32(int32(4)))
	goto L221
L220:
	;
	v1367 = int32(0)
	goto L221
L221:
	;
	if v1367 == int32(0) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1380 = v1370 | v1371<<(uint(int32(5))%32)
	goto L218
L223:
	;
	goto L224
L224:
	;
	v1375 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v1375
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(0)
	v1380 = v1375
	goto L218
L225:
	;
	return v1402
L226:
	;
	if v1411 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1413 = int32(-3)
	goto L229
L228:
	;
	v1413 = int32(0)
	goto L229
L229:
	;
	v1417 = v1413
	goto L1
}
func F_do_read_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v9
	goto L3
L2:
	;
	v12 = int32(8960424)
	goto L3
L3:
	;
	v13 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v14 == v13 {
		v44 = v13
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v12 + v44<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v44 + v49
	if l2 == int32(0) {
		v67 = v4
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v20 = v13
	v21 = v12
	goto L6
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v25 == int32(0) {
		v44 = v20
		goto L4
	} else {
		goto L8
	}
L7:
	;
	v44 = v38
	goto L4
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if int32(128) <= v25 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = int32(64)
	goto L11
L10:
	;
	v33 = v25
	goto L11
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v20)), 0, 1))) = uint8(v33)
	v38 = v20 + int32(1)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v38) < base.Ui32(v39) {
		v20 = v38
		v21 = v21 + int32(4)
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	return v67
L14:
	;
	if v44 == int32(0) {
		v67 = v4
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v61 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49 + v61
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v65)
	v67 = v61
	goto L13
}
func F_dump_leaf_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int32
	_ = v19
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
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v127 int32
	_ = v127
	var v142 int32
	_ = v142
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
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v296 int32
	_ = v296
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	v4 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(48)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 560, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2136, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2404, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v28
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 2))) = uint16(v4)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 576, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 600, 1))))
	if v43 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))))
	if v341 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L2:
	;
	goto L10
L3:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 616, 8)))
	if v46 == int64(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = int32(0)
	goto L2
L6:
	;
	v49 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 588, 1))) = uint8(v49)
	v324 = v49
	goto L1
L7:
	;
	goto L8
L8:
	;
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v52
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 608, 8)))
	if v55 == int64(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 608, 8))) = v55 - int64(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 580, 4))) = v61 + int32(1)
	v324 = v52
	goto L1
L10:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 588, 1))))
	if v69 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v317 = int32(1)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 596, 4)))
	if v318 == int32(0) {
		v324 = v317
		goto L1
	} else {
		goto L84
	}
L12:
	;
	v296 = int32(m.ExcTag)
	v297 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))))
	if v300 == int32(1) {
		goto L75
	} else {
		goto L76
	}
L13:
	;
	if base.Ui32(v26) < base.Ui32(v25) {
		goto L29
	} else {
		goto L30
	}
L14:
	;
	v72 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 588, 1))) = uint8(v72)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	if v75 == int32(0) {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v79 = v75 + v42
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 188, 4)))
	if base.Ui32(v80) <= base.Ui32(v79) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	if base.Ui32(v84) <= base.Ui32(int32(4095)) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	v100 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v79)), 0, 1))) = uint8(v100)
	if v75 != 0 {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v90 = v84<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4))) = v90
	v92 = v90
	goto L23
L22:
	;
	v92 = v84
	goto L23
L23:
	;
	v94 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(180), v79+v92)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L12
	} else {
		goto L24
	}
L24:
	;
	if v94 != 0 {
		goto L13
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	base.MemoryCopy(m, v102+v103, v78, v75)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4))) = v106 + v75
	goto L13
L29:
	;
	v115 = v26
	goto L31
L30:
	;
	v115 = v25
	goto L31
L31:
	;
	v127 = v41
	goto L32
L32:
	;
	if base.Ui32(v127) < base.Ui32(v41+v40<<(uint(int32(2))%32)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 600, 1))))
	if v237 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L34:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 284, 4)))
	v145 = m.T0[v144].(func(*base.Module, int32) int32)(m, v142)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L12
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
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v145 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v127 = v127 + int32(4)
	goto L32
L39:
	;
	if v196 == int32(0) {
		goto L38
	} else {
		goto L54
	}
L40:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 940, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32, int32, int32) int32)(m, l2, v147, v21+int32(16))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L12
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 196, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32) int32)(m, v147)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L12
	} else {
		goto L44
	}
L43:
	;
	v196 = v152
	goto L39
L44:
	;
	if v156 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 576, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 36, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 936, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L12
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 940, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32, int32, int32) int32)(m, l2, v182, v21+int32(16))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L12
	} else {
		goto L53
	}
L48:
	;
	if v166 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v174 = int32(0)
	goto L51
L50:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 560, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 576, 4)))
	v174 = v173
	goto L51
L51:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 944, 4)))
	v180 = m.T0[v179].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, v158, v156, v21+int32(16), l0, v174+(v159-(v161+v163)))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L12
	} else {
		goto L52
	}
L52:
	;
	v196 = v180
	goto L39
L53:
	;
	v196 = v187
	goto L39
L54:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4)))
	if v199 == int32(0) {
		goto L38
	} else {
		goto L55
	}
L55:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v204 = v203 + v199
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 188, 4)))
	if base.Ui32(v205) <= base.Ui32(v204) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	if base.Ui32(v207) <= base.Ui32(int32(4095)) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	v222 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v204)), 0, 1))) = uint8(v222)
	if v199 != 0 {
		goto L64
	} else {
		goto L65
	}
L59:
	;
	v213 = v207<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4))) = v213
	v215 = v213
	goto L61
L60:
	;
	v215 = v207
	goto L61
L61:
	;
	v217 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(180), v204+v215)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L12
	} else {
		goto L62
	}
L62:
	;
	if v217 != 0 {
		goto L38
	} else {
		goto L63
	}
L63:
	;
	goto L58
L64:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	base.MemoryCopy(m, v224+v225, v202, v199)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4))) = v228 + v199
	goto L38
L67:
	;
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 616, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 616, 8))) = v240 - int64(1)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 580, 4))) = v244 + int32(1)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	if base.Ui32(v249) <= base.Ui32(v115) {
		v324 = int32(0)
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v251 = m.G1
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+int32(372))), 0, 4)))
	goto L71
L71:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 948, 4)))
	m.T0[v256].(func(*base.Module, int32, int32, int32, int32))(m, l2, l2+int32(176), v42, v115)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L12
	} else {
		goto L72
	}
L72:
	;
	v259 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 585, 1))) = uint8(v259)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 580, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 860, 4)))
	m.T0[v265].(func(*base.Module, int32, int32))(m, v21+int32(40), l2)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L12
	} else {
		goto L73
	}
L73:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 2516, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1040, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v261
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v254, int32(1), int32(1260), v270, v21)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L12
	} else {
		goto L74
	}
L74:
	;
	goto L11
L75:
	;
	v303 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))) = uint8(v303)
	goto L78
L76:
	;
	goto L77
L77:
	;
	{
		m.ExcTag = uint32(v296)
		m.ExcVals[0] = uint64(v297)
		m.ExcPending = 1
	}
	goto L82
L78:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	F_my_free(m, v305)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L77
L80:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	return int32(0)
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	v321 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 36, 1))) = uint8(v321)
	v324 = v317
	goto L1
L85:
	;
	v344 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 1))) = uint8(v344)
	goto L88
L86:
	;
	goto L87
L87:
	;
	m.G0 = v21 + int32(48)
	return v324
L88:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	F_my_free(m, v346)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L82
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
