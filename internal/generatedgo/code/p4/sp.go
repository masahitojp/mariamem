package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__sp_submod_ct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v58 int32
	_ = v58
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int64
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int64
	_ = v167
	var v168 int64
	_ = v168
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	v11 = m.G0
	v13 = v11 - int32(16)
	v14 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v14
	if l3 != 0 {
		v25 = int32(8)
		v26 = int32(0)
		v27 = int64(0)
		for {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v29 + base.B2i32(v30 == v26)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v34 + base.B2i32(v35 == v26)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v25)), 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v51 = v27 + base.I64_extend_i32_u(v41&v42) - base.I64_extend_i32_u(v47&v48)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v25)), 0, 4))) = uint32(v51)
			v58 = v26 + int32(1)
			if l3 != v58 {
				v25 = v25 + int32(4)
				v26 = v58
				v27 = v51 >> (uint(int64(32)) % 64)
				continue
			} else {
				break
			}
			break
		}
		v74 = base.I32_wrap_i64(v51 >> (uint(int64(63)) % 64))
	} else {
		v74 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v74
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v76 == int32(0) {
		v79 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))) = uint8(v79)
		v81 = int32(65535)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))) = uint16(v81)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v79)
		return
	} else {
		v96 = int32(0)
		v97 = int32(-1)
		v98 = int64(0)
		for {
			v102 = l4 + v96 + int32(8)
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8)+v96)), 0, 4)))
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))))
			v110 = base.I64_extend_i32_u(v104&v105) + (v98 + v108)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = uint32(v110)
			v115 = v97 + int32(1)
			v117 = v96 + int32(4)
			v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			if base.Ui32(v97+int32(2)) < base.Ui32(v118) {
				v96 = v117
				v97 = v115
				v98 = int64(base.Ui64(v110) >> (uint(int64(32)) % 64))
				continue
			} else {
				break
			}
			break
		}
		v122 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))) = uint8(v122)
		v125 = v97 + int32(2)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v125)
		v127 = int32(65535)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))) = uint16(v127)
		if v115&int32(1) != 0 {
			v145 = v125
			v146 = v125
		} else {
			v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))))
			v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v117+int32(4))), 0, 4))))
			v141 = v131 & base.I32_wrap_i64(int64(base.Ui64(v135-int64(1))>>(uint(int64(32))%64)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))) = uint16(v141)
			v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))))
			v145 = v115
			v146 = v143 + v125
		}
		if v117 != int32(4) {
			v149 = int32(2)
			v155 = v146
			v160 = l4 + v145<<(uint(v149)%32)
			v161 = v145 + v149
			for {
				v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))))
				v167 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(4))), 0, 4))))
				v168 = int64(1)
				v170 = int64(32)
				v173 = v164 & base.I32_wrap_i64(int64(base.Ui64(v167-v168)>>(uint(v170)%64)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))) = uint16(v173)
				v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))))
				v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))))
				v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))))
				v183 = v176 & base.I32_wrap_i64(int64(base.Ui64(v177-v168)>>(uint(v170)%64)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))) = uint16(v183)
				v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))))
				v189 = v187 + (v175 + v155)
				v190 = int32(2)
				v191 = v161 - v190
				if v190 < v191 {
					v155 = v189
					v160 = v160 - int32(8)
					v161 = v191
					continue
				} else {
					break
				}
				break
			}
			v195 = v189
		} else {
			v195 = v146
		}
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v195)
		return
	}
}
func F_sp_2048_mul_d_36(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42 int64
	_ = v42
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v69 int64
	_ = v69
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int64
	_ = v76
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v87 int64
	_ = v87
	var v91 int64
	_ = v91
	var v95 int64
	_ = v95
	var v99 int64
	_ = v99
	var v103 int64
	_ = v103
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110 int64
	_ = v110
	var v114 int64
	_ = v114
	var v117 int64
	_ = v117
	var v121 int64
	_ = v121
	var v125 int64
	_ = v125
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	var v159 int64
	_ = v159
	var v163 int64
	_ = v163
	var v167 int64
	_ = v167
	var v171 int64
	_ = v171
	var v175, v175__h uint64
	_, _ = v175, v175__h
	var v178 int64
	_ = v178
	var v182 int64
	_ = v182
	var v185 int64
	_ = v185
	var v189 int64
	_ = v189
	var v193 int64
	_ = v193
	var v197 int64
	_ = v197
	var v201 int64
	_ = v201
	var v205 int64
	_ = v205
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v212 int64
	_ = v212
	var v216 int64
	_ = v216
	var v219 int64
	_ = v219
	var v223 int64
	_ = v223
	var v227 int64
	_ = v227
	var v231 int64
	_ = v231
	var v235 int64
	_ = v235
	var v239 int64
	_ = v239
	var v243, v243__h uint64
	_, _ = v243, v243__h
	var v246 int64
	_ = v246
	var v250 int64
	_ = v250
	var v253 int64
	_ = v253
	var v257 int64
	_ = v257
	var v261 int64
	_ = v261
	var v265 int64
	_ = v265
	var v269 int64
	_ = v269
	var v273 int64
	_ = v273
	var v277, v277__h uint64
	_, _ = v277, v277__h
	var v280 int64
	_ = v280
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v286 int64
	_ = v286
	var v290 int64
	_ = v290
	var v293 int64
	_ = v293
	var v296 int64
	_ = v296
	var v299 int64
	_ = v299
	var v317, v317__h uint64
	_, _ = v317, v317__h
	v9 = base.I64_extend_i32_s(l2)
	v10 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v11 = v9 * v10
	v14 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
	v16 = int64(29)
	v18 = v14*v9 + v11>>(uint(v16)%64)
	v20 = int32(1)
	v22 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v26 = v22*v9 + v18>>(uint(v16)%64)
	v28 = int32(2)
	v30 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v34 = v30*v9 + v26>>(uint(v16)%64)
	v36 = int32(3)
	v38, v38__h = 0x1fffffff1fffffff, 0x1fffffff1fffffff
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v11))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v20, base.I32_wrap_i64(v18))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v28, base.I32_wrap_i64(v26))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v36, base.I32_wrap_i64(v34))
	base.Simd_p_fx76(m, l0, __sv1, __sv1__h, v38, v38__h)
	v42 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v46 = v42*v9 + v34>>(uint(v16)%64)
	v49 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v53 = v49*v9 + v46>>(uint(v16)%64)
	v57 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v61 = v57*v9 + v53>>(uint(v16)%64)
	v65 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v69 = v65*v9 + v61>>(uint(v16)%64)
	__sv8, __sv8__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v46))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v20, base.I32_wrap_i64(v53))
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v28, base.I32_wrap_i64(v61))
	__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v36, base.I32_wrap_i64(v69))
	base.Simd_p_fx77(m, l0, __sv5, __sv5__h, v38, v38__h)
	v76 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v80 = v76*v9 + v69>>(uint(v16)%64)
	v83 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v87 = v83*v9 + v80>>(uint(v16)%64)
	v91 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v95 = v91*v9 + v87>>(uint(v16)%64)
	v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v103 = v99*v9 + v95>>(uint(v16)%64)
	__sv12, __sv12__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v80))
	__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v20, base.I32_wrap_i64(v87))
	__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v28, base.I32_wrap_i64(v95))
	__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v36, base.I32_wrap_i64(v103))
	base.Simd_p_fx78(m, l0, __sv9, __sv9__h, v38, v38__h)
	v110 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v114 = v110*v9 + v103>>(uint(v16)%64)
	v117 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v121 = v117*v9 + v114>>(uint(v16)%64)
	v125 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))))
	v129 = v125*v9 + v121>>(uint(v16)%64)
	v133 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
	v137 = v133*v9 + v129>>(uint(v16)%64)
	__sv16, __sv16__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v114))
	__sv15, __sv15__h = base.Simd_p_i32x4_replace_lane(__sv16, __sv16__h, v20, base.I32_wrap_i64(v121))
	__sv14, __sv14__h = base.Simd_p_i32x4_replace_lane(__sv15, __sv15__h, v28, base.I32_wrap_i64(v129))
	__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v36, base.I32_wrap_i64(v137))
	base.Simd_p_fx79(m, l0, __sv13, __sv13__h, v38, v38__h)
	v144 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))))
	v148 = v144*v9 + v137>>(uint(v16)%64)
	v151 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))))
	v155 = v151*v9 + v148>>(uint(v16)%64)
	v159 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))))
	v163 = v159*v9 + v155>>(uint(v16)%64)
	v167 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))))
	v171 = v167*v9 + v163>>(uint(v16)%64)
	__sv20, __sv20__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v148))
	__sv19, __sv19__h = base.Simd_p_i32x4_replace_lane(__sv20, __sv20__h, v20, base.I32_wrap_i64(v155))
	__sv18, __sv18__h = base.Simd_p_i32x4_replace_lane(__sv19, __sv19__h, v28, base.I32_wrap_i64(v163))
	__sv17, __sv17__h = base.Simd_p_i32x4_replace_lane(__sv18, __sv18__h, v36, base.I32_wrap_i64(v171))
	base.Simd_p_fx80(m, l0, __sv17, __sv17__h, v38, v38__h)
	v178 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))))
	v182 = v178*v9 + v171>>(uint(v16)%64)
	v185 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))))
	v189 = v185*v9 + v182>>(uint(v16)%64)
	v193 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))))
	v197 = v193*v9 + v189>>(uint(v16)%64)
	v201 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4))))
	v205 = v201*v9 + v197>>(uint(v16)%64)
	__sv24, __sv24__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v182))
	__sv23, __sv23__h = base.Simd_p_i32x4_replace_lane(__sv24, __sv24__h, v20, base.I32_wrap_i64(v189))
	__sv22, __sv22__h = base.Simd_p_i32x4_replace_lane(__sv23, __sv23__h, v28, base.I32_wrap_i64(v197))
	__sv21, __sv21__h = base.Simd_p_i32x4_replace_lane(__sv22, __sv22__h, v36, base.I32_wrap_i64(v205))
	base.Simd_p_fx81(m, l0, __sv21, __sv21__h, v38, v38__h)
	v212 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))))
	v216 = v212*v9 + v205>>(uint(v16)%64)
	v219 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))))
	v223 = v219*v9 + v216>>(uint(v16)%64)
	v227 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))))
	v231 = v227*v9 + v223>>(uint(v16)%64)
	v235 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))))
	v239 = v235*v9 + v231>>(uint(v16)%64)
	__sv28, __sv28__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v216))
	__sv27, __sv27__h = base.Simd_p_i32x4_replace_lane(__sv28, __sv28__h, v20, base.I32_wrap_i64(v223))
	__sv26, __sv26__h = base.Simd_p_i32x4_replace_lane(__sv27, __sv27__h, v28, base.I32_wrap_i64(v231))
	__sv25, __sv25__h = base.Simd_p_i32x4_replace_lane(__sv26, __sv26__h, v36, base.I32_wrap_i64(v239))
	base.Simd_p_fx83(m, l0, __sv25, __sv25__h, v38, v38__h)
	v246 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))))
	v250 = v246*v9 + v239>>(uint(v16)%64)
	v253 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))))
	v257 = v253*v9 + v250>>(uint(v16)%64)
	v261 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))))
	v265 = v261*v9 + v257>>(uint(v16)%64)
	v269 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4))))
	v273 = v269*v9 + v265>>(uint(v16)%64)
	__sv32, __sv32__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v250))
	__sv31, __sv31__h = base.Simd_p_i32x4_replace_lane(__sv32, __sv32__h, v20, base.I32_wrap_i64(v257))
	__sv30, __sv30__h = base.Simd_p_i32x4_replace_lane(__sv31, __sv31__h, v28, base.I32_wrap_i64(v265))
	__sv29, __sv29__h = base.Simd_p_i32x4_replace_lane(__sv30, __sv30__h, v36, base.I32_wrap_i64(v273))
	base.Simd_p_fx70(m, l0, __sv29, __sv29__h, v38, v38__h)
	v280 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))))
	v282 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4))))
	v284 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))))
	v286 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))))
	v290 = v286*v9 + v273>>(uint(v16)%64)
	v293 = v284*v9 + v290>>(uint(v16)%64)
	v296 = v282*v9 + v293>>(uint(v16)%64)
	v299 = v280*v9 + v296>>(uint(v16)%64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = base.I32_wrap_i64(int64(base.Ui64(v299)>>(uint(v16)%64))) & int32(536870911)
	__sv36, __sv36__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v290))
	__sv35, __sv35__h = base.Simd_p_i32x4_replace_lane(__sv36, __sv36__h, v20, base.I32_wrap_i64(v293))
	__sv34, __sv34__h = base.Simd_p_i32x4_replace_lane(__sv35, __sv35__h, v28, base.I32_wrap_i64(v296))
	__sv33, __sv33__h = base.Simd_p_i32x4_replace_lane(__sv34, __sv34__h, v36, base.I32_wrap_i64(v299))
	base.Simd_p_fx71(m, l0, __sv33, __sv33__h, v38, v38__h)
	return
}
func F_sp_3072_norm_224(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = l0
	v11 = v7
	v12 = int32(-8)
	for {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 4)))
		v19 = int32(28)
		v21 = v18 + v11>>(uint(v19)%32)
		v22 = int32(1)
		v24 = int32(8)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v24)), 0, 4)))
		v29 = v26 + v21>>(uint(v19)%32)
		v30 = int32(2)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4)))
		v37 = v34 + v29>>(uint(v19)%32)
		v38 = int32(3)
		v40, v40__h = 0xfffffff0fffffff, 0xfffffff0fffffff
		v42 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i32x4_splat(v11)
		__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v22, v21)
		__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v30, v29)
		__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v38, v37)
		base.Simd_p_fx76(m, v10, __sv1, __sv1__h, v40, v40__h)
		v45 = v10 + int32(16)
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
		v49 = v46 + v37>>(uint(v19)%32)
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(20))), 0, 4)))
		v56 = v53 + v49>>(uint(v19)%32)
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 4)))
		v64 = v61 + v56>>(uint(v19)%32)
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v19)), 0, 4)))
		v72 = v69 + v64>>(uint(v19)%32)
		__sv8, __sv8__h = base.Simd_p_i32x4_splat(v49)
		__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v22, v56)
		__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v30, v64)
		__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v38, v72)
		base.Simd_p_fx76(m, v45, __sv5, __sv5__h, v40, v40__h)
		v79 = v10 + int32(32)
		v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
		v83 = v80 + v72>>(uint(v19)%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v83
		v86 = v12 + v24
		if base.Ui32(v86) < base.Ui32(int32(208)) {
			v10 = v79
			v11 = v83
			v12 = v86
			continue
		} else {
			break
		}
		break
	}
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 868, 4)))
	v92 = int32(28)
	v94 = v91 + v89>>(uint(v92)%32)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 872, 4)))
	v100 = v97 + v94>>(uint(v92)%32)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 876, 4)))
	v106 = v103 + v100>>(uint(v92)%32)
	__sv12, __sv12__h = base.Simd_p_i32x4_splat(v89)
	__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, int32(1), v94)
	__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, int32(2), v100)
	__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, int32(3), v106)
	base.Simd_p_fx254(m, l0, __sv9, __sv9__h, v40, v40__h)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4)))
	v115 = v112 + v106>>(uint(v92)%32)
	v116 = int32(268435455)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4))) = v115 & v116
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	v122 = v119 + v115>>(uint(v92)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4))) = v122 & v116
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4)))
	v129 = v126 + v122>>(uint(v92)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = v129 & v116
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v133 + v129>>(uint(v92)%32)
	return
}
func F_sp_3072_sqr_14(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	mBase := m.M
	_ = mBase
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v67 int64
	_ = v67
	var v80 int64
	_ = v80
	var v172 int64
	_ = v172
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v180 int64
	_ = v180
	var v183 int64
	_ = v183
	var v186 int64
	_ = v186
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v198 int64
	_ = v198
	var v201 int64
	_ = v201
	var v204 int64
	_ = v204
	var v207 int64
	_ = v207
	var v210 int64
	_ = v210
	var v213 int64
	_ = v213
	var v231 int64
	_ = v231
	var v234 int64
	_ = v234
	var v236 int32
	_ = v236
	var v239 int64
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v244 int64
	_ = v244
	var v245 int64
	_ = v245
	var v246 int64
	_ = v246
	var v247 int64
	_ = v247
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v265 int64
	_ = v265
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v274 int64
	_ = v274
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v277 int64
	_ = v277
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v295 int64
	_ = v295
	var v300 int64
	_ = v300
	var v301 int64
	_ = v301
	var v302 int64
	_ = v302
	var v303 int64
	_ = v303
	var v304 int64
	_ = v304
	var v305 int64
	_ = v305
	var v306 int64
	_ = v306
	var v307 int64
	_ = v307
	var v308 int64
	_ = v308
	var v322 int64
	_ = v322
	var v327 int64
	_ = v327
	var v328 int64
	_ = v328
	var v329 int64
	_ = v329
	var v330 int64
	_ = v330
	var v331 int64
	_ = v331
	var v332 int64
	_ = v332
	var v333 int64
	_ = v333
	var v334 int64
	_ = v334
	var v348 int64
	_ = v348
	var v353 int64
	_ = v353
	var v354 int64
	_ = v354
	var v355 int64
	_ = v355
	var v356 int64
	_ = v356
	var v357 int64
	_ = v357
	var v358 int64
	_ = v358
	var v359 int64
	_ = v359
	var v371 int64
	_ = v371
	var v376 int64
	_ = v376
	var v377 int64
	_ = v377
	var v378 int64
	_ = v378
	var v379 int64
	_ = v379
	var v380 int64
	_ = v380
	var v381 int64
	_ = v381
	var v393 int64
	_ = v393
	var v398 int64
	_ = v398
	var v399 int64
	_ = v399
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v402 int64
	_ = v402
	var v412 int64
	_ = v412
	var v417 int64
	_ = v417
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v430 int64
	_ = v430
	var v435 int64
	_ = v435
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v445 int64
	_ = v445
	var v450 int64
	_ = v450
	var v451 int64
	_ = v451
	var v459 int64
	_ = v459
	var v464 int64
	_ = v464
	var v470 int64
	_ = v470
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v494, v494__h uint64
	_, _ = v494, v494__h
	var v495, v495__h uint64
	_, _ = v495, v495__h
	var v509, v509__h uint64
	_, _ = v509, v509__h
	var v523, v523__h uint64
	_, _ = v523, v523__h
	var v529 int64
	_ = v529
	var v531 int64
	_ = v531
	v42 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v44 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v45 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v47 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v48 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v51 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v52 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v55 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v56 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v59 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v60 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v63 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v64 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
	v67 = int64(1)
	v80 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v172 = v80 << (uint(v67) % 64)
	v177 = v80 * v80
	v178 = int64(28)
	v180 = v64*v172 + int64(base.Ui64(v177)>>(uint(v178)%64))
	v183 = v172*v60 + v64*v64 + int64(base.Ui64(v180)>>(uint(v178)%64))
	v186 = (v56*v80+v64*v60)<<(uint(v67)%64) + int64(base.Ui64(v183)>>(uint(v178)%64))
	v189 = v60*v60 + (v52*v80+v64*v56)<<(uint(v67)%64) + int64(base.Ui64(v186)>>(uint(v178)%64))
	v192 = (v64*v52+v60*v56+v45*v80)<<(uint(v67)%64) + int64(base.Ui64(v189)>>(uint(v178)%64))
	v195 = v56*v56 + (v64*v45+v60*v52+v48*v80)<<(uint(v67)%64) + int64(base.Ui64(v192)>>(uint(v178)%64))
	v198 = (v60*v45+v56*v52+v64*v48+v42*v80)<<(uint(v67)%64) + int64(base.Ui64(v195)>>(uint(v178)%64))
	v201 = v52*v52 + (v60*v48+v56*v45+v64*v42+v47*v80)<<(uint(v67)%64) + int64(base.Ui64(v198)>>(uint(v178)%64))
	v204 = (v56*v48+v52*v45+v60*v42+v64*v47+v80*v44)<<(uint(v67)%64) + int64(base.Ui64(v201)>>(uint(v178)%64))
	v207 = v45*v45 + (v56*v42+v52*v48+v60*v47+v64*v44+v80*v51)<<(uint(v67)%64) + int64(base.Ui64(v204)>>(uint(v178)%64))
	v210 = (v52*v42+v45*v48+v56*v47+v60*v44+v64*v51+v80*v55)<<(uint(v67)%64) + int64(base.Ui64(v207)>>(uint(v178)%64))
	v213 = v48*v48 + (v52*v47+v45*v42+v56*v44+v60*v51+v64*v55+v59*v80)<<(uint(v67)%64) + int64(base.Ui64(v210)>>(uint(v178)%64))
	v231 = int64(base.Ui64(v213)>>(uint(v178)%64)) + (v45*v47+v48*v42+v52*v44+v56*v51+v60*v55+v64*v59+v80*v63)<<(uint(v67)%64)
	v234 = v42*v42 + (v44*v45+v47*v48+v51*v52+v55*v56+v59*v60+v63*v64)<<(uint(v67)%64) + int64(base.Ui64(v231)>>(uint(v178)%64))
	v236 = int32(268435455)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = base.I32_wrap_i64(v234) & v236
	v239 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v241 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v242 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v243 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v244 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v245 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v246 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v247 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v248 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v249 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v265 = (v48*v44+v42*v47+v45*v51+v52*v55+v56*v59+v60*v63)<<(uint(v67)%64) + int64(base.Ui64(v234)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = base.I32_wrap_i64(v265) & v236
	v270 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v271 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v272 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v273 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v274 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v275 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v277 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v278 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v279 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v295 = v239*v239 + (v246*v247+v248*v249+v244*v245+v242*v243+v240*v241)<<(uint(v67)%64) + int64(base.Ui64(v265)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = base.I32_wrap_i64(v295) & v236
	v300 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v301 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v302 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v303 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v304 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v305 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v306 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v307 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v308 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v322 = (v276*v277+v278*v279+v274*v275+v272*v273+v270*v271)<<(uint(v67)%64) + int64(base.Ui64(v295)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = base.I32_wrap_i64(v322) & v236
	v327 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v328 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v329 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v330 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v331 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v332 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v333 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v334 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v348 = v308*v308 + int64(base.Ui64(v322)>>(uint(v178)%64)) + (v304*v305+v306*v307+v302*v303+v300*v301)<<(uint(v67)%64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = base.I32_wrap_i64(v348) & v236
	v353 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v354 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v355 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v356 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v357 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v358 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v359 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v371 = (v331*v332+v333*v334+v329*v330+v327*v328)<<(uint(v67)%64) + int64(base.Ui64(v348)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = base.I32_wrap_i64(v371) & v236
	v376 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v377 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v378 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v379 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v380 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v381 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v393 = v359*v359 + int64(base.Ui64(v371)>>(uint(v178)%64)) + (v355*v356+v357*v358+v353*v354)<<(uint(v67)%64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = base.I32_wrap_i64(v393) & v236
	v398 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v399 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v400 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v401 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
	v402 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v412 = (v378*v379+v380*v381+v376*v377)<<(uint(v67)%64) + int64(base.Ui64(v393)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = base.I32_wrap_i64(v412) & v236
	v417 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v418 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v419 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v420 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))))
	v430 = v402*v402 + int64(base.Ui64(v412)>>(uint(v178)%64)) + (v398*v399+v400*v401)<<(uint(v67)%64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = base.I32_wrap_i64(v430) & v236
	v435 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v436 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v437 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))))
	v445 = (v417*v418+v419*v420)<<(uint(v67)%64) + int64(base.Ui64(v430)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = base.I32_wrap_i64(v445) & v236
	v450 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v451 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))))
	v459 = v435*v435 + v436*v437<<(uint(v67)%64) + int64(base.Ui64(v445)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = base.I32_wrap_i64(v459) & v236
	v464 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))))
	v470 = v450*v451<<(uint(v67)%64) + int64(base.Ui64(v459)>>(uint(v178)%64))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = base.I32_wrap_i64(v470) & v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = base.I32_wrap_i64(v231) & v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = base.I32_wrap_i64(v213) & v236
	v486 = int32(1)
	v489 = int32(2)
	v492 = int32(3)
	v494, v494__h = 0xfffffff0fffffff, 0xfffffff0fffffff
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v201))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v486, base.I32_wrap_i64(v204))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v489, base.I32_wrap_i64(v207))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v492, base.I32_wrap_i64(v210))
	__sv8, __sv8__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v189))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v486, base.I32_wrap_i64(v192))
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v489, base.I32_wrap_i64(v195))
	__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v492, base.I32_wrap_i64(v198))
	__sv12, __sv12__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(v177))
	__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v486, base.I32_wrap_i64(v180))
	__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v489, base.I32_wrap_i64(v183))
	__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v492, base.I32_wrap_i64(v186))
	base.Simd_p_fx253(m, l0, __sv1, __sv1__h, v494, v494__h, __sv5, __sv5__h, __sv9, __sv9__h)
	v529 = v464*v464 + int64(base.Ui64(v470)>>(uint(v178)%64))
	v531 = int64(base.Ui64(v529) >> (uint(v178) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = uint32(v531)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = base.I32_wrap_i64(v529) & v236
	return
}
func F_sp_4096_add_81(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 + v5
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v8 + v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12 + v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v16 + v17
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v20 + v21
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v24 + v25
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v28 + v29
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v32 + v33
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v36 + v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v40 + v41
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v44 + v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v48 + v49
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v52 + v53
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v56 + v57
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v60 + v61
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v64 + v65
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v68 + v69
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v72 + v73
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v76 + v77
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v80 + v81
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v84 + v85
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v88 + v89
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v92 + v93
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v96 + v97
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v100 + v101
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v104 + v105
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v108 + v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v112 + v113
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v116 + v117
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v120 + v121
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v124 + v125
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 124, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v128 + v129
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v132 + v133
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v136 + v137
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v140 + v141
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v144 + v145
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v148 + v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v152 + v153
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 152, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v156 + v157
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 156, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v160 + v161
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 160, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v164 + v165
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 164, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v168 + v169
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v172 + v173
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v176 + v177
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 176, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v180 + v181
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v184 + v185
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v188 + v189
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 188, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v192 + v193
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v196 + v197
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 196, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v200 + v201
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v204 + v205
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 204, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v208 + v209
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 208, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v212 + v213
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 212, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v216 + v217
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 216, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v220 + v221
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 220, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v224 + v225
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 224, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v228 + v229
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 228, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v232 + v233
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 232, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v236 + v237
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 236, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = v240 + v241
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v244 + v245
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 244, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v248 + v249
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 248, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v252 + v253
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 252, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v256 + v257
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 256, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v260 + v261
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v264 + v265
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 264, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v268 + v269
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v272 + v273
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 272, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v276 + v277
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 276, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v280 + v281
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 280, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v284 + v285
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 284, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v288 + v289
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v292 + v293
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 292, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 292, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = v296 + v297
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 296, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v300 + v301
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 300, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v304 + v305
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 304, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4))) = v308 + v309
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 308, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v312 + v313
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 312, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v316 + v317
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 316, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 316, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v320 + v321
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 320, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v324 + v325
	return
}
func F_sp_4096_mont_sqr_162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	v13 = m.G0
	v15 = v13 - int32(656)
	m.G0 = v15
	v18 = l1 + int32(324)
	F_sp_4096_add_81(m, v15, l1, v18)
	mBase = m.M
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v24 = v21
	v27 = int32(0)
	v28 = int32(-8)
	for {
		v32 = v15 + v27
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(4))), 0, 4)))
		v37 = int32(26)
		v39 = v36 + v24>>(uint(v37)%32)
		v40 = int32(1)
		v42 = int32(8)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v42)), 0, 4)))
		v47 = v44 + v39>>(uint(v37)%32)
		v48 = int32(2)
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(12))), 0, 4)))
		v55 = v52 + v47>>(uint(v37)%32)
		v56 = int32(3)
		v58, v58__h = 0x3ffffff03ffffff, 0x3ffffff03ffffff
		v60 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i32x4_splat(v24)
		__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v40, v39)
		__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v48, v47)
		__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v56, v55)
		base.Simd_p_fx76(m, v32, __sv1, __sv1__h, v58, v58__h)
		v63 = v32 + int32(16)
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
		v67 = v64 + v55>>(uint(v37)%32)
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(20))), 0, 4)))
		v74 = v71 + v67>>(uint(v37)%32)
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(24))), 0, 4)))
		v82 = v79 + v74>>(uint(v37)%32)
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(28))), 0, 4)))
		v90 = v87 + v82>>(uint(v37)%32)
		__sv8, __sv8__h = base.Simd_p_i32x4_splat(v67)
		__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v40, v74)
		__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v48, v82)
		__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v56, v90)
		base.Simd_p_fx76(m, v63, __sv5, __sv5__h, v58, v58__h)
		v96 = int32(32)
		v97 = v32 + v96
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
		v101 = v98 + v90>>(uint(v37)%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = v101
		v106 = v28 + v42
		if base.Ui32(v106) < base.Ui32(int32(72)) {
			v24 = v101
			v27 = v27 + v96
			v28 = v106
			continue
		} else {
			break
		}
		break
	}
	v110 = l0 + int32(648)
	F_sp_4096_sqr_81(m, v110, v18)
	mBase = m.M
	F_sp_4096_sqr_81(m, l0, l1)
	mBase = m.M
	F_sp_4096_sqr_81(m, v15, v15)
	mBase = m.M
	F_sp_4096_sub_162(m, v15, v15, v110)
	mBase = m.M
	F_sp_4096_sub_162(m, v15, v15, l0)
	mBase = m.M
	v117 = l0 + int32(324)
	F_sp_4096_add_162(m, v117, v117, v15)
	mBase = m.M
	F_sp_4096_norm_324(m, l0)
	mBase = m.M
	m.G0 = v15 + int32(656)
	F_sp_4096_mont_reduce_162(m, l0, l2, l3)
	mBase = m.M
	return
}
func F_sp_4096_sqr_162(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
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
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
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
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379, v379__h uint64
	_, _ = v379, v379__h
	var v380, v380__h uint64
	_, _ = v380, v380__h
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v414, v414__h uint64
	_, _ = v414, v414__h
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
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
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790, v790__h uint64
	_, _ = v790, v790__h
	var v791, v791__h uint64
	_, _ = v791, v791__h
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v825, v825__h uint64
	_, _ = v825, v825__h
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	v11 = m.G0
	v13 = v11 - int32(656)
	m.G0 = v13
	v16 = l1 + int32(324)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v17 + v18
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v21 + v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v25 + v26
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v29 + v30
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v33 + v34
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v37 + v38
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v41 + v42
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v45 + v46
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v49 + v50
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v53 + v54
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v57 + v58
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = v61 + v62
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v65 + v66
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v69 + v70
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v73 + v74
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4))) = v77 + v78
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v81 + v82
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = v85 + v86
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = v89 + v90
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4))) = v93 + v94
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v97 + v98
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4))) = v101 + v102
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4))) = v105 + v106
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = v109 + v110
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v113 + v114
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 100, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4))) = v117 + v118
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4))) = v121 + v122
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4))) = v125 + v126
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v129 + v130
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4))) = v133 + v134
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v137 + v138
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 124, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4))) = v141 + v142
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4))) = v145 + v146
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v149 + v150
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 4))) = v153 + v154
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 140, 4))) = v157 + v158
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = v161 + v162
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4))) = v165 + v166
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v169 + v170
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4))) = v173 + v174
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = v177 + v178
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = v181 + v182
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4))) = v185 + v186
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = v189 + v190
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 176, 4))) = v193 + v194
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 180, 4))) = v197 + v198
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 184, 4))) = v201 + v202
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 188, 4))) = v205 + v206
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 192, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 192, 4))) = v209 + v210
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 196, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 196, 4))) = v213 + v214
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 200, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 200, 4))) = v217 + v218
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 204, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 204, 4))) = v221 + v222
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 208, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 208, 4))) = v225 + v226
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 212, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 212, 4))) = v229 + v230
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 216, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 216, 4))) = v233 + v234
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 220, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 220, 4))) = v237 + v238
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 224, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 224, 4))) = v241 + v242
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 228, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 228, 4))) = v245 + v246
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 232, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 232, 4))) = v249 + v250
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 236, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4))) = v253 + v254
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 240, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 4))) = v257 + v258
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 244, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 244, 4))) = v261 + v262
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 248, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 248, 4))) = v265 + v266
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 252, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 252, 4))) = v269 + v270
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 256, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 256, 4))) = v273 + v274
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 260, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 260, 4))) = v277 + v278
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 264, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 264, 4))) = v281 + v282
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 268, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 268, 4))) = v285 + v286
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 272, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 272, 4))) = v289 + v290
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 276, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 276, 4))) = v293 + v294
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 280, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 280, 4))) = v297 + v298
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 284, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4))) = v301 + v302
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 288, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 288, 4))) = v305 + v306
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 292, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 292, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 292, 4))) = v309 + v310
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 296, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 296, 4))) = v313 + v314
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 300, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 300, 4))) = v317 + v318
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 304, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 304, 4))) = v321 + v322
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 308, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 308, 4))) = v325 + v326
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 312, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 312, 4))) = v329 + v330
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 316, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 316, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 316, 4))) = v333 + v334
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 320, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 320, 4))) = v337 + v338
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v345 = v342
	v348 = int32(0)
	v349 = int32(-8)
	for {
		v353 = v13 + v348
		v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(4))), 0, 4)))
		v358 = int32(26)
		v360 = v357 + v345>>(uint(v358)%32)
		v361 = int32(1)
		v363 = int32(8)
		v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v363)), 0, 4)))
		v368 = v365 + v360>>(uint(v358)%32)
		v369 = int32(2)
		v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(12))), 0, 4)))
		v376 = v373 + v368>>(uint(v358)%32)
		v377 = int32(3)
		v379, v379__h = 0x3ffffff03ffffff, 0x3ffffff03ffffff
		v381 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i32x4_splat(v345)
		__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v361, v360)
		__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v369, v368)
		__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v377, v376)
		base.Simd_p_fx76(m, v353, __sv1, __sv1__h, v379, v379__h)
		v384 = v353 + int32(16)
		v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
		v388 = v385 + v376>>(uint(v358)%32)
		v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(20))), 0, 4)))
		v395 = v392 + v388>>(uint(v358)%32)
		v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(24))), 0, 4)))
		v403 = v400 + v395>>(uint(v358)%32)
		v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(28))), 0, 4)))
		v411 = v408 + v403>>(uint(v358)%32)
		__sv8, __sv8__h = base.Simd_p_i32x4_splat(v388)
		__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v361, v395)
		__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v369, v403)
		__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v377, v411)
		base.Simd_p_fx76(m, v384, __sv5, __sv5__h, v379, v379__h)
		v417 = int32(32)
		v418 = v353 + v417
		v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
		v422 = v419 + v411>>(uint(v358)%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4))) = v422
		v427 = v349 + v363
		if base.Ui32(v427) < base.Ui32(int32(72)) {
			v345 = v422
			v348 = v348 + v417
			v349 = v427
			continue
		} else {
			break
		}
		break
	}
	v431 = l0 + int32(648)
	F_sp_4096_sqr_81(m, v431, v16)
	mBase = m.M
	F_sp_4096_sqr_81(m, l0, l1)
	mBase = m.M
	F_sp_4096_sqr_81(m, v13, v13)
	mBase = m.M
	v447 = int32(0)
	v448 = int32(-8)
	for {
		v449 = v13 + v447
		v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
		v452 = v431 + v447
		v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4))) = v451 - v453
		v456 = int32(4)
		v457 = v449 + v456
		v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
		v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+v456)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4))) = v460 - v463
		v466 = int32(8)
		v467 = v449 + v466
		v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
		v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+v466)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4))) = v470 - v473
		v476 = int32(12)
		v477 = v449 + v476
		v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
		v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+v476)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v480 - v483
		v486 = int32(16)
		v487 = v449 + v486
		v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
		v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+v486)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4))) = v490 - v493
		v496 = int32(20)
		v497 = v449 + v496
		v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
		v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+v496)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v500 - v503
		v506 = int32(24)
		v507 = v449 + v506
		v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
		v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+v506)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4))) = v510 - v513
		v516 = int32(28)
		v517 = v449 + v516
		v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
		v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+v516)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v520 - v523
		v529 = v448 + v466
		if base.Ui32(v529) < base.Ui32(int32(152)) {
			v447 = v447 + int32(32)
			v448 = v529
			continue
		} else {
			break
		}
		break
	}
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 640, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 640, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 640, 4))) = v532 - v533
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 644, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 644, 4))) = v536 - v537
	v552 = int32(0)
	v553 = int32(-8)
	for {
		v554 = v13 + v552
		v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4)))
		v557 = l0 + v552
		v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4))) = v556 - v558
		v561 = int32(4)
		v562 = v554 + v561
		v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
		v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v561)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = v565 - v568
		v571 = int32(8)
		v572 = v554 + v571
		v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
		v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v571)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4))) = v575 - v578
		v581 = int32(12)
		v582 = v554 + v581
		v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 4)))
		v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v581)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 4))) = v585 - v588
		v591 = int32(16)
		v592 = v554 + v591
		v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
		v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v591)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4))) = v595 - v598
		v601 = int32(20)
		v602 = v554 + v601
		v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4)))
		v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v601)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4))) = v605 - v608
		v611 = int32(24)
		v612 = v554 + v611
		v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 4)))
		v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v611)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 4))) = v615 - v618
		v621 = int32(28)
		v622 = v554 + v621
		v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
		v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v621)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4))) = v625 - v628
		v634 = v553 + v571
		if base.Ui32(v634) < base.Ui32(int32(152)) {
			v552 = v552 + int32(32)
			v553 = v634
			continue
		} else {
			break
		}
		break
	}
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 640, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 640, 4))) = v637 - v638
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 644, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 644, 4))) = v641 - v642
	v646 = l0 + int32(324)
	v659 = int32(0)
	v660 = int32(-8)
	for {
		v661 = v646 + v659
		v662 = v13 + v659
		v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 4)))
		v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 4))) = v663 + v665
		v668 = int32(4)
		v669 = v661 + v668
		v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v668)), 0, 4)))
		v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4))) = v672 + v675
		v678 = int32(8)
		v679 = v661 + v678
		v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v678)), 0, 4)))
		v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4))) = v682 + v685
		v688 = int32(12)
		v689 = v661 + v688
		v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v688)), 0, 4)))
		v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4))) = v692 + v695
		v698 = int32(16)
		v699 = v661 + v698
		v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v698)), 0, 4)))
		v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4))) = v702 + v705
		v708 = int32(20)
		v709 = v661 + v708
		v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v708)), 0, 4)))
		v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4))) = v712 + v715
		v718 = int32(24)
		v719 = v661 + v718
		v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v718)), 0, 4)))
		v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v722 + v725
		v728 = int32(28)
		v729 = v661 + v728
		v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662+v728)), 0, 4)))
		v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4))) = v732 + v735
		v741 = v660 + v678
		if base.Ui32(v741) < base.Ui32(int32(152)) {
			v659 = v659 + int32(32)
			v660 = v741
			continue
		} else {
			break
		}
		break
	}
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 640, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 640, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 640, 4))) = v744 + v745
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 644, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 644, 4))) = v748 + v749
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v760 = v757
	v761 = l0
	v762 = int32(-8)
	for {
		v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+int32(4))), 0, 4)))
		v769 = int32(26)
		v771 = v768 + v760>>(uint(v769)%32)
		v772 = int32(1)
		v774 = int32(8)
		v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+v774)), 0, 4)))
		v779 = v776 + v771>>(uint(v769)%32)
		v780 = int32(2)
		v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+int32(12))), 0, 4)))
		v787 = v784 + v779>>(uint(v769)%32)
		v788 = int32(3)
		v790, v790__h = 0x3ffffff03ffffff, 0x3ffffff03ffffff
		v792 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i32x4_splat(v760)
		__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v772, v771)
		__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v780, v779)
		__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v788, v787)
		base.Simd_p_fx76(m, v761, __sv9, __sv9__h, v790, v790__h)
		v795 = v761 + int32(16)
		v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 4)))
		v799 = v796 + v787>>(uint(v769)%32)
		v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+int32(20))), 0, 4)))
		v806 = v803 + v799>>(uint(v769)%32)
		v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+int32(24))), 0, 4)))
		v814 = v811 + v806>>(uint(v769)%32)
		v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+int32(28))), 0, 4)))
		v822 = v819 + v814>>(uint(v769)%32)
		__sv16, __sv16__h = base.Simd_p_i32x4_splat(v799)
		__sv15, __sv15__h = base.Simd_p_i32x4_replace_lane(__sv16, __sv16__h, v772, v806)
		__sv14, __sv14__h = base.Simd_p_i32x4_replace_lane(__sv15, __sv15__h, v780, v814)
		__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v788, v822)
		base.Simd_p_fx76(m, v795, __sv13, __sv13__h, v790, v790__h)
		v829 = v761 + int32(32)
		v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 0, 4)))
		v833 = v830 + v822>>(uint(v769)%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 0, 4))) = v833
		v836 = v762 + v774
		if base.Ui32(v836) < base.Ui32(int32(312)) {
			v760 = v833
			v761 = v829
			v762 = v836
			continue
		} else {
			break
		}
		break
	}
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4)))
	v840 = int32(67108863)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4))) = v839 & v840
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v844 = int32(26)
	v846 = v843 + v839>>(uint(v844)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = v846 & v840
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4)))
	v853 = v850 + v846>>(uint(v844)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v853 & v840
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v857 + v853>>(uint(v844)%32)
	m.G0 = v13 + int32(656)
	return
}
func F_sp_ModExp_1536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v349 int32
	_ = v349
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v475 int32
	_ = v475
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v532 int32
	_ = v532
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v641 int32
	_ = v641
	var v648 int32
	_ = v648
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v680 int32
	_ = v680
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v714 int32
	_ = v714
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v812 int32
	_ = v812
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v834 int32
	_ = v834
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v855 int32
	_ = v855
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v925 int32
	_ = v925
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v966 int32
	_ = v966
	var v971 int32
	_ = v971
	v5 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(896)
	m.G0 = v21
	if l1 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v81 = int32(-111)
	if l0 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L2:
	;
	v80 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v29 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v80 = int32(0)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v42 = v29<<(uint(int32(2))%32) + l1 + int32(4)
	v44 = v29 << (uint(int32(5)) % 32)
	v45 = v29 + int32(1)
	goto L9
L8:
	;
	if base.Ui32(v46) <= base.Ui32(int32(65535)) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v46 != 0 {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v80 = int32(0)
	goto L1
L11:
	;
	v52 = v45 - int32(1)
	if int32(2) <= v52 {
		v42 = v42 - int32(4)
		v44 = v44 - int32(32)
		v45 = v52
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v80 = v44 - base.I32_clz(v46)
	goto L1
L14:
	;
	goto L15
L15:
	;
	if int32(0) <= v46 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v63 = v46
	v64 = v44
	goto L19
L17:
	;
	v74 = v44
	goto L18
L18:
	;
	v80 = v74
	goto L1
L19:
	;
	v66 = int32(1)
	v67 = v64 - v66
	v69 = v63 << (uint(v66) % 32)
	if int32(0) <= v69 {
		v63 = v69
		v64 = v67
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v74 = v67
	goto L18
L21:
	;
	goto L20
L22:
	;
	m.G0 = v21 + int32(896)
	return v971
L23:
	;
	if int32(1536) < v139 {
		v971 = v81
		goto L22
	} else {
		goto L44
	}
L24:
	;
	v139 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v88 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v139 = int32(0)
	goto L23
L28:
	;
	goto L29
L29:
	;
	v101 = v88<<(uint(int32(2))%32) + l0 + int32(4)
	v103 = v88 << (uint(int32(5)) % 32)
	v104 = v88 + int32(1)
	goto L31
L30:
	;
	if base.Ui32(v105) <= base.Ui32(int32(65535)) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v105 != 0 {
		goto L30
	} else {
		goto L33
	}
L32:
	;
	v139 = int32(0)
	goto L23
L33:
	;
	v111 = v104 - int32(1)
	if int32(2) <= v111 {
		v101 = v101 - int32(4)
		v103 = v103 - int32(32)
		v104 = v111
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v139 = v103 - base.I32_clz(v105)
	goto L23
L36:
	;
	goto L37
L37:
	;
	if int32(0) <= v105 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v122 = v105
	v123 = v103
	goto L41
L39:
	;
	v133 = v103
	goto L40
L40:
	;
	v139 = v133
	goto L23
L41:
	;
	v125 = int32(1)
	v126 = v123 - v125
	v128 = v122 << (uint(v125) % 32)
	if int32(0) <= v128 {
		v122 = v128
		v123 = v126
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v133 = v126
	goto L40
L43:
	;
	goto L42
L44:
	;
	if int32(1536) < v80 {
		v971 = v81
		goto L22
	} else {
		goto L45
	}
L45:
	;
	if l2 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v201 != int32(1536) {
		v971 = v81
		goto L22
	} else {
		goto L67
	}
L47:
	;
	v201 = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v150 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v201 = int32(0)
	goto L46
L51:
	;
	goto L52
L52:
	;
	v163 = v150<<(uint(int32(2))%32) + l2 + int32(4)
	v165 = v150 << (uint(int32(5)) % 32)
	v166 = v150 + int32(1)
	goto L54
L53:
	;
	if base.Ui32(v167) <= base.Ui32(int32(65535)) {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	if v167 != 0 {
		goto L53
	} else {
		goto L56
	}
L55:
	;
	v201 = int32(0)
	goto L46
L56:
	;
	v173 = v166 - int32(1)
	if int32(2) <= v173 {
		v163 = v163 - int32(4)
		v165 = v165 - int32(32)
		v166 = v173
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v201 = v165 - base.I32_clz(v167)
	goto L46
L59:
	;
	goto L60
L60:
	;
	if int32(0) <= v167 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v184 = v167
	v185 = v165
	goto L64
L62:
	;
	v195 = v165
	goto L63
L63:
	;
	v201 = v195
	goto L46
L64:
	;
	v187 = int32(1)
	v188 = v185 - v187
	v190 = v184 << (uint(v187) % 32)
	if int32(0) <= v190 {
		v184 = v190
		v185 = v188
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v195 = v188
	goto L63
L66:
	;
	goto L65
L67:
	;
	v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v204 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	if v772 == int32(0) {
		v971 = v925
		goto L22
	} else {
		goto L193
	}
L69:
	;
	if v779 != 0 {
		v925 = v779
		goto L68
	} else {
		goto L163
	}
L70:
	;
	v212 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v212
	v215 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v215 == v212 {
		v349 = v212
		goto L74
	} else {
		goto L75
	}
L71:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v207&int32(1) != 0 {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v766 = int32(224)
	v770 = v5
	v772 = v5
	v779 = int32(-98)
	goto L69
L73:
	;
	v393 = v21 + int32(448)
	v394 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 448, 4))) = v394
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v397 == v394 {
		v532 = v394
		goto L104
	} else {
		goto L105
	}
L74:
	;
	v365 = v349 << (uint(int32(2)) % 32)
	v366 = int32(220) - v365
	if v366 == int32(0) {
		goto L73
	} else {
		goto L102
	}
L75:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = (v218 | v219) & int32(268435455)
	v228 = int32(0)
	v232 = v212
	v233 = int32(1)
	v235 = v218
	v239 = l0 + int32(12)
	goto L76
L76:
	;
	v247 = v232 + int32(1)
	v250 = v21 + v247<<(uint(int32(2))%32)
	v252 = int32(28) - v228
	v253 = int32(base.Ui32(v235) >> (uint(v252) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v253
	v256 = int32(56) - v228
	if base.Ui32(int32(32)) < base.Ui32(v256) {
		goto L81
	} else {
		goto L82
	}
L77:
	;
	goto L73
L78:
	;
	v329 = v21 + v321<<(uint(int32(2))%32)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v333 = int32(32) - v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4))) = (v330 | v331<<(uint(v333)%32)) & int32(268435455)
	if v321 < int32(55) {
		v228 = v333
		v232 = v321
		v233 = v233 + int32(1)
		v235 = v331
		v239 = v239 + int32(4)
		goto L76
	} else {
		goto L101
	}
L79:
	;
	if base.Ui32(v215) <= base.Ui32(v233) {
		goto L73
	} else {
		goto L100
	}
L80:
	;
	if base.Ui32(v215) <= base.Ui32(v233) {
		goto L96
	} else {
		goto L97
	}
L81:
	;
	v301 = v247
	v303 = v252
	goto L80
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v253 & int32(268435455)
	if v247 == int32(55) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v314 = v256
	goto L79
L85:
	;
	goto L86
L86:
	;
	v265 = v232 + int32(2)
	if v228 == int32(24) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v291<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v301 = v291
	v303 = int32(32)
	goto L80
L88:
	;
	v291 = v265
	goto L87
L89:
	;
	goto L90
L90:
	;
	v270 = v21 + v265<<(uint(int32(2))%32)
	v271 = int32(base.Ui32(v235) >> (uint(v256) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v271
	if base.Ui32(int32(4)) < base.Ui32(v256) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v301 = v265
	v303 = v256
	goto L80
L92:
	;
	goto L93
L93:
	;
	v276 = int32(84) - v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v271 & int32(268435455)
	if v265 == int32(55) {
		v314 = v276
		goto L79
	} else {
		goto L94
	}
L94:
	;
	v283 = v232 + int32(3)
	if v228 == int32(52) {
		v291 = v283
		goto L87
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v283<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32(v235) >> (uint(v276) % 32))
	v301 = v283
	v303 = v276
	goto L80
L96:
	;
	if int32(54) < v301 {
		goto L73
	} else {
		goto L99
	}
L97:
	;
	if int32(55) < v301 {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v321 = v301
	v323 = v303
	goto L78
L99:
	;
	v349 = v301
	goto L74
L100:
	;
	v321 = int32(55)
	v323 = v314
	goto L78
L101:
	;
	goto L77
L102:
	;
	base.MemoryFill(m, v365+v21+int32(4), int32(0), v366)
	goto L73
L103:
	;
	v576 = v21 + int32(672)
	v577 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 672, 4))) = v577
	if v204 == v577 {
		v714 = v577
		goto L134
	} else {
		goto L135
	}
L104:
	;
	v548 = v532 << (uint(int32(2)) % 32)
	v549 = int32(220) - v548
	if v549 == int32(0) {
		goto L103
	} else {
		goto L132
	}
L105:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 448, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 448, 4))) = (v400 | v401) & int32(268435455)
	v411 = int32(0)
	v415 = v394
	v416 = int32(1)
	v419 = v400
	v421 = l1 + int32(12)
	goto L106
L106:
	;
	v430 = v415 + int32(1)
	v433 = v393 + v430<<(uint(int32(2))%32)
	v435 = int32(28) - v411
	v436 = int32(base.Ui32(v419) >> (uint(v435) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4))) = v436
	v439 = int32(56) - v411
	if base.Ui32(int32(32)) < base.Ui32(v439) {
		goto L111
	} else {
		goto L112
	}
L107:
	;
	goto L103
L108:
	;
	v512 = v393 + v505<<(uint(int32(2))%32)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	v516 = int32(32) - v506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = (v513 | v514<<(uint(v516)%32)) & int32(268435455)
	if v505 < int32(55) {
		v411 = v516
		v415 = v505
		v416 = v416 + int32(1)
		v419 = v514
		v421 = v421 + int32(4)
		goto L106
	} else {
		goto L131
	}
L109:
	;
	if base.Ui32(v397) <= base.Ui32(v416) {
		goto L103
	} else {
		goto L130
	}
L110:
	;
	if base.Ui32(v397) <= base.Ui32(v416) {
		goto L126
	} else {
		goto L127
	}
L111:
	;
	v485 = v430
	v486 = v435
	goto L110
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4))) = v436 & int32(268435455)
	if v430 == int32(55) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v497 = v439
	goto L109
L115:
	;
	goto L116
L116:
	;
	v448 = v415 + int32(2)
	if v411 == int32(24) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+v475<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v485 = v475
	v486 = int32(32)
	goto L110
L118:
	;
	v475 = v448
	goto L117
L119:
	;
	goto L120
L120:
	;
	v453 = v393 + v448<<(uint(int32(2))%32)
	v454 = int32(base.Ui32(v419) >> (uint(v439) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4))) = v454
	if base.Ui32(int32(4)) < base.Ui32(v439) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v485 = v448
	v486 = v439
	goto L110
L122:
	;
	goto L123
L123:
	;
	v459 = int32(84) - v411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4))) = v454 & int32(268435455)
	if v448 == int32(55) {
		v497 = v459
		goto L109
	} else {
		goto L124
	}
L124:
	;
	v466 = v415 + int32(3)
	if v411 == int32(52) {
		v475 = v466
		goto L117
	} else {
		goto L125
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+v466<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32(v419) >> (uint(v459) % 32))
	v485 = v466
	v486 = v459
	goto L110
L126:
	;
	if int32(54) < v485 {
		goto L103
	} else {
		goto L129
	}
L127:
	;
	if int32(55) < v485 {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v505 = v485
	v506 = v486
	goto L108
L129:
	;
	v532 = v485
	goto L104
L130:
	;
	v505 = int32(55)
	v506 = v497
	goto L108
L131:
	;
	goto L107
L132:
	;
	base.MemoryFill(m, v548+v393+int32(4), int32(0), v549)
	goto L103
L133:
	;
	v760 = F_sp_3072_mod_exp_56(m, v21, v21, v393, v80, v576, int32(0))
	mBase = m.M
	v766 = v21 + int32(224)
	v770 = v21
	v772 = v393
	v779 = v760
	goto L69
L134:
	;
	v730 = v714 << (uint(int32(2)) % 32)
	v731 = int32(220) - v730
	if v731 == int32(0) {
		goto L133
	} else {
		goto L162
	}
L135:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 672, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 672, 4))) = (v582 | v583) & int32(268435455)
	v593 = int32(0)
	v597 = v577
	v598 = int32(1)
	v602 = v582
	v603 = l2 + int32(12)
	goto L136
L136:
	;
	v612 = v597 + int32(1)
	v615 = v576 + v612<<(uint(int32(2))%32)
	v617 = int32(28) - v593
	v618 = int32(base.Ui32(v602) >> (uint(v617) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 0, 4))) = v618
	v621 = int32(56) - v593
	if base.Ui32(int32(32)) < base.Ui32(v621) {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	goto L133
L138:
	;
	v694 = v576 + v688<<(uint(int32(2))%32)
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4)))
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	v698 = int32(32) - v689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4))) = (v695 | v696<<(uint(v698)%32)) & int32(268435455)
	if v688 < int32(55) {
		v593 = v698
		v597 = v688
		v598 = v598 + int32(1)
		v602 = v696
		v603 = v603 + int32(4)
		goto L136
	} else {
		goto L161
	}
L139:
	;
	if base.Ui32(v204) <= base.Ui32(v598) {
		goto L133
	} else {
		goto L160
	}
L140:
	;
	if base.Ui32(v204) <= base.Ui32(v598) {
		goto L156
	} else {
		goto L157
	}
L141:
	;
	v668 = v612
	v669 = v617
	goto L140
L142:
	;
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 0, 4))) = v618 & int32(268435455)
	if v612 == int32(55) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v680 = v621
	goto L139
L145:
	;
	goto L146
L146:
	;
	v630 = v597 + int32(2)
	if v593 == int32(24) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576+v658<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v668 = v658
	v669 = int32(32)
	goto L140
L148:
	;
	v658 = v630
	goto L147
L149:
	;
	goto L150
L150:
	;
	v635 = v576 + v630<<(uint(int32(2))%32)
	v636 = int32(base.Ui32(v602) >> (uint(v621) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 4))) = v636
	if base.Ui32(int32(4)) < base.Ui32(v621) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v668 = v630
	v669 = v621
	goto L140
L152:
	;
	goto L153
L153:
	;
	v641 = int32(84) - v593
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 4))) = v636 & int32(268435455)
	if v630 == int32(55) {
		v680 = v641
		goto L139
	} else {
		goto L154
	}
L154:
	;
	v648 = v597 + int32(3)
	if v593 == int32(52) {
		v658 = v648
		goto L147
	} else {
		goto L155
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576+v648<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32(v602) >> (uint(v641) % 32))
	v668 = v648
	v669 = v641
	goto L140
L156:
	;
	if int32(54) < v668 {
		goto L133
	} else {
		goto L159
	}
L157:
	;
	if int32(55) < v668 {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v688 = v668
	v689 = v669
	goto L138
L159:
	;
	v714 = v668
	goto L134
L160:
	;
	v688 = int32(55)
	v689 = v680
	goto L138
L161:
	;
	goto L137
L162:
	;
	base.MemoryFill(m, v730+v576+int32(4), int32(0), v731)
	goto L133
L163:
	;
	v780 = int32(0)
	base.MemoryFill(m, v766, v780, int32(224))
	v784 = int32(96)
	if l3 == v780 {
		v812 = int32(-98)
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v817 != 0 {
		v925 = v817
		goto L68
	} else {
		goto L175
	}
L165:
	;
	v817 = v812
	goto L164
L166:
	;
	goto L167
L167:
	;
	v792 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	if base.Ui32(v792) < base.Ui32(v784) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v817 = int32(-97)
	goto L164
L169:
	;
	goto L170
L170:
	;
	v795 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v784) <= base.Ui32(v795) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v817 = int32(0)
	goto L164
L172:
	;
	goto L173
L173:
	;
	v798 = int32(0)
	v801 = (v784 - v795) << (uint(int32(2)) % 32)
	if v801 == v798 {
		v812 = v798
		goto L165
	} else {
		goto L174
	}
L174:
	;
	base.MemoryFill(m, l3+v795<<(uint(int32(2))%32)+int32(8), int32(0), v801)
	v812 = v798
	goto L165
L175:
	;
	v818 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v818
	v821 = l3 + int32(8)
	v824 = v780
	v828 = v818
	v834 = v818
	goto L176
L176:
	;
	v844 = v821 + v834<<(uint(int32(2))%32)
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824+v770)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 4))) = v845 | v847<<(uint(v828)%32)
	if int32(4) <= v828 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v874 = int32(92)
	v878 = l3 + int32(376)
	goto L186
L178:
	;
	v855 = v834 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821+v855<<(uint(int32(2))%32))), 0, 4))) = v847 >> (uint(int32(32)-v828) % 32)
	v864 = v855
	v865 = int32(-4)
	goto L180
L179:
	;
	v864 = v834
	v865 = int32(28)
	goto L180
L180:
	;
	v868 = v824 + int32(4)
	if v868 != int32(440) {
		v824 = v868
		v828 = v865 + v828
		v834 = v864
		goto L176
	} else {
		goto L181
	}
L181:
	;
	goto L177
L182:
	;
	v918 = v915 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v918)
	v925 = int32(0)
	goto L68
L183:
	;
	v915 = v874 + int32(3)
	goto L182
L184:
	;
	v915 = v874 + int32(2)
	goto L182
L185:
	;
	v915 = v874 + int32(1)
	goto L182
L186:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878+int32(12))), 0, 4)))
	if v894 != 0 {
		goto L183
	} else {
		goto L188
	}
L187:
	;
	v915 = int32(-1)
	goto L182
L188:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878+int32(8))), 0, 4)))
	if v897 != 0 {
		goto L184
	} else {
		goto L189
	}
L189:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878+int32(4))), 0, 4)))
	if v900 != 0 {
		goto L185
	} else {
		goto L190
	}
L190:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 0, 4)))
	if v901 != 0 {
		v915 = v874
		goto L182
	} else {
		goto L191
	}
L191:
	;
	v905 = v874 - int32(4)
	if v905 != int32(-4) {
		v874 = v905
		v878 = v878 - int32(16)
		goto L186
	} else {
		goto L192
	}
L192:
	;
	goto L187
L193:
	;
	v941 = base.AtomicFence(m)
	v943 = v772 & int32(3)
	if v943 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v966 = base.AtomicFence(m)
	v971 = v925
	goto L22
L195:
	;
	base.MemoryFill(m, v772, int32(0), int32(448))
	goto L194
L196:
	;
	goto L197
L197:
	;
	v950 = int32(4) - v943
	if v950 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	base.MemoryFill(m, v772, int32(0), v950)
	goto L200
L199:
	;
	goto L200
L200:
	;
	v953 = v950 + v772
	v954 = int32(0)
	base.MemoryFill(m, v953, v954, int32(444))
	if v943 == v954 {
		goto L194
	} else {
		goto L201
	}
L201:
	;
	if v943 == int32(0) {
		goto L194
	} else {
		goto L202
	}
L202:
	;
	base.MemoryFill(m, v953+int32(444), int32(0), v943)
	goto L194
}
func F_sp_RsaPublic_2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v244 int32
	_ = v244
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v298 int64
	_ = v298
	var v299 int32
	_ = v299
	var v302 int64
	_ = v302
	var v306 int64
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v400 int32
	_ = v400
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v421 int32
	_ = v421
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v460 int32
	_ = v460
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v517 int32
	_ = v517
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v539 int32
	_ = v539
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v595 int32
	_ = v595
	var v597, v597__h uint64
	_, _ = v597, v597__h
	var v600, v600__h uint64
	_, _ = v600, v600__h
	var v636 int32
	_ = v636
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v690 int32
	_ = v690
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v898 int64
	_ = v898
	var v903 int64
	_ = v903
	var v916 int64
	_ = v916
	var v944 int64
	_ = v944
	var v945 int64
	_ = v945
	var v975 int32
	_ = v975
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v999 int32
	_ = v999
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1274 int32
	_ = v1274
	var v1275 int32
	_ = v1275
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1486 int32
	_ = v1486
	var v1488 int32
	_ = v1488
	var v1494 int32
	_ = v1494
	var v1513 int32
	_ = v1513
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1524 int32
	_ = v1524
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1538 int32
	_ = v1538
	var v1542 int32
	_ = v1542
	var v1550 int32
	_ = v1550
	var v1558 int32
	_ = v1558
	var v1567 int32
	_ = v1567
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1580 int32
	_ = v1580
	var v1582 int32
	_ = v1582
	var v1587 int32
	_ = v1587
	var v1589 int32
	_ = v1589
	var v1592 int32
	_ = v1592
	var v1595 int32
	_ = v1595
	var v1600 int32
	_ = v1600
	var v1602 int32
	_ = v1602
	var v1606, v1606__h uint64
	_, _ = v1606, v1606__h
	var v1616 int32
	_ = v1616
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1622 int32
	_ = v1622
	var v1623, v1623__h uint64
	_, _ = v1623, v1623__h
	var v1637 int32
	_ = v1637
	var v1641 int32
	_ = v1641
	var v1645, v1645__h uint64
	_, _ = v1645, v1645__h
	var v1646, v1646__h uint64
	_, _ = v1646, v1646__h
	var v1647, v1647__h uint64
	_, _ = v1647, v1647__h
	var v1648, v1648__h uint64
	_, _ = v1648, v1648__h
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652, v1652__h uint64
	_, _ = v1652, v1652__h
	var v1653, v1653__h uint64
	_, _ = v1653, v1653__h
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1679, v1679__h uint64
	_, _ = v1679, v1679__h
	var v1682, v1682__h uint64
	_, _ = v1682, v1682__h
	var v1705, v1705__h uint64
	_, _ = v1705, v1705__h
	var v1727, v1727__h uint64
	_, _ = v1727, v1727__h
	var v1749, v1749__h uint64
	_, _ = v1749, v1749__h
	var v1752, v1752__h uint64
	_, _ = v1752, v1752__h
	var v1754 int32
	_ = v1754
	var v1760 int32
	_ = v1760
	var v1769 int32
	_ = v1769
	var v1773 int32
	_ = v1773
	var v1789 int32
	_ = v1789
	var v1795 int32
	_ = v1795
	var v1815 int32
	_ = v1815
	var v1818 int32
	_ = v1818
	var v1820 int32
	_ = v1820
	var v1825 int32
	_ = v1825
	var v1836 int32
	_ = v1836
	var v1852 int32
	_ = v1852
	var v1861 int32
	_ = v1861
	var v1867 int32
	_ = v1867
	var v1871 int32
	_ = v1871
	var v1887 int32
	_ = v1887
	var v1890 int32
	_ = v1890
	var v1896 int32
	_ = v1896
	var v1900 int32
	_ = v1900
	var v1921 int32
	_ = v1921
	var v1960 int32
	_ = v1960
	v27 = m.G0
	v29 = v27 - int32(1440)
	m.G0 = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if base.Ui32(v31) < base.Ui32(int32(256)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v29 + int32(1440)
	return v1960
L2:
	;
	v1960 = int32(-113)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v35 = int32(-111)
	if l2 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if base.Ui32(int32(256)) < base.Ui32(l1) {
		v1960 = v35
		goto L1
	} else {
		goto L26
	}
L6:
	;
	v93 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v42 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v93 = int32(0)
	goto L5
L10:
	;
	goto L11
L11:
	;
	v55 = v42<<(uint(int32(2))%32) + l2 + int32(4)
	v57 = v42 << (uint(int32(5)) % 32)
	v58 = v42 + int32(1)
	goto L13
L12:
	;
	if base.Ui32(v59) <= base.Ui32(int32(65535)) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v59 != 0 {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v93 = int32(0)
	goto L5
L15:
	;
	v65 = v58 - int32(1)
	if int32(2) <= v65 {
		v55 = v55 - int32(4)
		v57 = v57 - int32(32)
		v58 = v65
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v93 = v57 - base.I32_clz(v59)
	goto L5
L18:
	;
	goto L19
L19:
	;
	if int32(0) <= v59 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v76 = v59
	v77 = v57
	goto L23
L21:
	;
	v87 = v57
	goto L22
L22:
	;
	v93 = v87
	goto L5
L23:
	;
	v79 = int32(1)
	v80 = v77 - v79
	v82 = v76 << (uint(v79) % 32)
	if int32(0) <= v82 {
		v76 = v82
		v77 = v80
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v87 = v80
	goto L22
L25:
	;
	goto L24
L26:
	;
	if int32(64) < v93 {
		v1960 = v35
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if l3 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v155 != int32(2048) {
		v1960 = v35
		goto L1
	} else {
		goto L49
	}
L29:
	;
	v155 = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v104 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v155 = int32(0)
	goto L28
L33:
	;
	goto L34
L34:
	;
	v117 = v104<<(uint(int32(2))%32) + l3 + int32(4)
	v119 = v104 << (uint(int32(5)) % 32)
	v120 = v104 + int32(1)
	goto L36
L35:
	;
	if base.Ui32(v121) <= base.Ui32(int32(65535)) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v121 != 0 {
		goto L35
	} else {
		goto L38
	}
L37:
	;
	v155 = int32(0)
	goto L28
L38:
	;
	v127 = v120 - int32(1)
	if int32(2) <= v127 {
		v117 = v117 - int32(4)
		v119 = v119 - int32(32)
		v120 = v127
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v155 = v119 - base.I32_clz(v121)
	goto L28
L41:
	;
	goto L42
L42:
	;
	if int32(0) <= v121 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v138 = v121
	v139 = v119
	goto L46
L44:
	;
	v149 = v119
	goto L45
L45:
	;
	v155 = v149
	goto L28
L46:
	;
	v141 = int32(1)
	v142 = v139 - v141
	v144 = v138 << (uint(v141) % 32)
	if int32(0) <= v144 {
		v138 = v144
		v139 = v142
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v149 = v142
	goto L45
L48:
	;
	goto L47
L49:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if v158 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v165 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v165
	if l1 != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
	if v161&int32(1) != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v1960 = int32(-98)
	goto L1
L53:
	;
	v298 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))))
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(int32(2)) <= base.Ui32(v299) {
		goto L66
	} else {
		goto L67
	}
L54:
	;
	v172 = l1 + int32(1)
	v178 = int32(0)
	v180 = v165
	goto L57
L55:
	;
	v244 = v165
	goto L56
L56:
	;
	v263 = v244 << (uint(int32(2)) % 32)
	v264 = int32(284) - v263
	if v264 == int32(0) {
		goto L53
	} else {
		goto L65
	}
L57:
	;
	v197 = int32(2)
	v199 = v29 + v180<<(uint(v197)%32)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v172-v197)), 0, 1))))
	v206 = v200 | v204<<(uint(v178)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = v206
	if base.Ui32(int32(21)) <= base.Ui32(v178) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if int32(70) < v226 {
		goto L53
	} else {
		goto L64
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = v206 & int32(536870911)
	if int32(70) < v180 {
		goto L53
	} else {
		goto L62
	}
L60:
	;
	v226 = v180
	v227 = int32(8)
	goto L61
L61:
	;
	v229 = int32(1)
	v230 = v172 - v229
	if base.Ui32(v229) < base.Ui32(v230) {
		v172 = v230
		v178 = v227 + v178
		v180 = v226
		goto L57
	} else {
		goto L63
	}
L62:
	;
	v217 = v180 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v217<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32(v204) >> (uint(int32(29)-v178) % 32))
	v226 = v217
	v227 = int32(-21)
	goto L61
L63:
	;
	goto L58
L64:
	;
	v244 = v226
	goto L56
L65:
	;
	base.MemoryFill(m, v263+v29+int32(4), int32(0), v264)
	goto L53
L66:
	;
	v302 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))))
	v306 = v302<<(uint(int64(32))%64) | v298
	goto L68
L67:
	;
	v306 = v298
	goto L68
L68:
	;
	if v306 == int64(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v1960 = int32(-112)
	goto L1
L70:
	;
	goto L71
L71:
	;
	v311 = v29 + int32(1152)
	v312 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1152, 4))) = v312
	if v158 == v312 {
		v460 = v312
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v517 = v29 + int32(576)
	if v306 == int64(3) {
		goto L103
	} else {
		goto L104
	}
L73:
	;
	v481 = v460 << (uint(int32(2)) % 32)
	v482 = int32(284) - v481
	if v482 == int32(0) {
		goto L72
	} else {
		goto L101
	}
L74:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1152, 4))) = (v317 | v318) & int32(536870911)
	v335 = v312
	v337 = int32(0)
	v339 = l3 + int32(12)
	v340 = int32(1)
	v345 = v317
	goto L75
L75:
	;
	v355 = v335 + int32(1)
	v358 = v311 + v355<<(uint(int32(2))%32)
	v360 = int32(29) - v337
	v361 = int32(base.Ui32(v345) >> (uint(v360) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4))) = v361
	v364 = int32(58) - v337
	if base.Ui32(int32(32)) < base.Ui32(v364) {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	goto L72
L77:
	;
	v437 = v311 + v430<<(uint(int32(2))%32)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v441 = int32(32) - v429
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4))) = (v438 | v439<<(uint(v441)%32)) & int32(536870911)
	if v430 < int32(71) {
		v335 = v430
		v337 = v441
		v339 = v339 + int32(4)
		v340 = v340 + int32(1)
		v345 = v439
		goto L75
	} else {
		goto L100
	}
L78:
	;
	if base.Ui32(v158) <= base.Ui32(v340) {
		goto L72
	} else {
		goto L99
	}
L79:
	;
	if base.Ui32(v158) <= base.Ui32(v340) {
		goto L95
	} else {
		goto L96
	}
L80:
	;
	v409 = v360
	v410 = v355
	goto L79
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4))) = v361 & int32(536870911)
	if v355 == int32(71) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v421 = v364
	goto L78
L84:
	;
	goto L85
L85:
	;
	v373 = v335 + int32(2)
	if v337 == int32(26) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+v400<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v409 = int32(32)
	v410 = v400
	goto L79
L87:
	;
	v400 = v373
	goto L86
L88:
	;
	goto L89
L89:
	;
	v378 = v311 + v373<<(uint(int32(2))%32)
	v379 = int32(base.Ui32(v345) >> (uint(v364) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v379
	if base.Ui32(int32(3)) < base.Ui32(v364) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v409 = v364
	v410 = v373
	goto L79
L91:
	;
	goto L92
L92:
	;
	v384 = int32(87) - v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v379 & int32(536870911)
	if v373 == int32(71) {
		v421 = v384
		goto L78
	} else {
		goto L93
	}
L93:
	;
	v391 = v335 + int32(3)
	if v337 == int32(55) {
		v400 = v391
		goto L86
	} else {
		goto L94
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+v391<<(uint(int32(2))%32))), 0, 4))) = int32(base.Ui32(v345) >> (uint(v384) % 32))
	v409 = v384
	v410 = v391
	goto L79
L95:
	;
	if int32(70) < v410 {
		goto L72
	} else {
		goto L98
	}
L96:
	;
	if int32(71) < v410 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v429 = v409
	v430 = v410
	goto L77
L98:
	;
	v460 = v410
	goto L73
L99:
	;
	v429 = v421
	v430 = int32(71)
	goto L77
L100:
	;
	goto L76
L101:
	;
	base.MemoryFill(m, v311+v481+int32(4), int32(0), v482)
	goto L72
L102:
	;
	v1486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 576, 4)))
	v1488 = v1486
	v1494 = int32(0)
	goto L312
L103:
	;
	v523 = m.G0
	v524 = int32(288)
	v525 = v523 - v524
	m.G0 = v525
	v528 = v29 + int32(144)
	F_sp_2048_add_36(m, v525, v29, v528)
	mBase = m.M
	F_sp_2048_norm_36(m, v525)
	mBase = m.M
	v532 = v29 + int32(864)
	F_sp_2048_sqr_36(m, v532, v528)
	mBase = m.M
	F_sp_2048_sqr_36(m, v517, v29)
	mBase = m.M
	F_sp_2048_sqr_36(m, v525, v525)
	mBase = m.M
	F_sp_2048_sub_72(m, v525, v525, v532)
	mBase = m.M
	F_sp_2048_sub_72(m, v525, v525, v517)
	mBase = m.M
	v539 = v29 + int32(720)
	F_sp_2048_add_72(m, v539, v539, v525)
	mBase = m.M
	F_sp_2048_norm_144(m, v517)
	mBase = m.M
	m.G0 = v525 + v524
	goto L106
L104:
	;
	goto L105
L105:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1152, 4)))
	v597, v597__h = 0x1fffffff1fffffff, 0x3ffff
	base.Simd_p_v128_store(m, v517, int32(272), v597, v597__h)
	v600, v600__h = 0x1fffffff1fffffff, 0x1fffffff1fffffff
	base.Simd_p_v128_store(m, v517, int32(256), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(240), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(224), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(208), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(192), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(176), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(160), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(144), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(128), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(112), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(96), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(80), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(64), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(48), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(32), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(16), v600, v600__h)
	base.Simd_p_v128_store(m, v517, int32(0), v600, v600__h)
	F_sp_2048_sub_72(m, v517, v517, v311)
	mBase = m.M
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v636 + int32(1)
	goto L108
L106:
	;
	F_sp_2048_mod_72(m, v517, v517, v311)
	mBase = m.M
	v550 = m.G0
	v551 = int32(432)
	v552 = v550 - v551
	m.G0 = v552
	v554 = int32(144)
	v555 = v552 + v554
	v557 = v29 + v554
	F_sp_2048_add_36(m, v555, v29, v557)
	mBase = m.M
	F_sp_2048_norm_36(m, v555)
	mBase = m.M
	v563 = v29 + int32(720)
	F_sp_2048_add_36(m, v552, v517, v563)
	mBase = m.M
	F_sp_2048_norm_36(m, v552)
	mBase = m.M
	v567 = v29 + int32(864)
	F_sp_2048_mul_36(m, v567, v557, v563)
	mBase = m.M
	F_sp_2048_mul_36(m, v517, v29, v517)
	mBase = m.M
	F_sp_2048_mul_36(m, v555, v555, v552)
	mBase = m.M
	F_sp_2048_sub_72(m, v555, v555, v567)
	mBase = m.M
	F_sp_2048_sub_72(m, v555, v555, v517)
	mBase = m.M
	F_sp_2048_add_72(m, v563, v563, v555)
	mBase = m.M
	F_sp_2048_norm_144(m, v517)
	mBase = m.M
	m.G0 = v552 + v551
	goto L107
L107:
	;
	F_sp_2048_mod_72(m, v517, v517, v311)
	mBase = m.M
	goto L102
L108:
	;
	v644 = m.G0
	v645 = int32(432)
	v646 = v644 - v645
	m.G0 = v646
	v648 = int32(144)
	v649 = v646 + v648
	v651 = v29 + v648
	F_sp_2048_add_36(m, v649, v29, v651)
	mBase = m.M
	F_sp_2048_norm_36(m, v649)
	mBase = m.M
	v657 = v29 + int32(720)
	F_sp_2048_add_36(m, v646, v517, v657)
	mBase = m.M
	F_sp_2048_norm_36(m, v646)
	mBase = m.M
	v661 = v29 + int32(288)
	F_sp_2048_mul_36(m, v661, v651, v657)
	mBase = m.M
	F_sp_2048_mul_36(m, v29, v29, v517)
	mBase = m.M
	F_sp_2048_mul_36(m, v649, v649, v646)
	mBase = m.M
	F_sp_2048_sub_72(m, v649, v649, v661)
	mBase = m.M
	F_sp_2048_sub_72(m, v649, v649, v29)
	mBase = m.M
	F_sp_2048_add_72(m, v651, v651, v649)
	mBase = m.M
	F_sp_2048_norm_144(m, v29)
	mBase = m.M
	m.G0 = v646 + v645
	goto L109
L109:
	;
	F_sp_2048_mod_72(m, v29, v29, v311)
	mBase = m.M
	v690 = int32(2)
	v699 = v595 + (v595<<(uint(int32(1))%32)+int32(4))&int32(8)
	v702 = (v690 - v595*v699) * v699
	v705 = (v690 - v595*v702) * v702
	v711 = int32(536870912) - (v690-v595*v705)*v705&int32(536870911)
	if v306 < int64(0) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	F_sp_2048_mont_reduce_72(m, v517, v311, v711)
	mBase = m.M
	v975 = int32(0)
	v981 = v975
	v984 = v975
	goto L308
L111:
	;
	base.MemoryCopy(m, v517, v29, int32(576))
	v916 = v903 + int64(1)
	goto L299
L112:
	;
	v903 = int64(63)
	goto L111
L113:
	;
	goto L114
L114:
	;
	if base.Ui64(int64(4611686018427387903)) < base.Ui64(v306) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v903 = int64(62)
	goto L111
L116:
	;
	goto L117
L117:
	;
	if base.Ui64(int64(2305843009213693951)) < base.Ui64(v306) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v903 = int64(61)
	goto L111
L119:
	;
	goto L120
L120:
	;
	if base.Ui64(int64(1152921504606846975)) < base.Ui64(v306) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v903 = int64(60)
	goto L111
L122:
	;
	goto L123
L123:
	;
	if base.Ui64(int64(576460752303423487)) < base.Ui64(v306) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v903 = int64(59)
	goto L111
L125:
	;
	goto L126
L126:
	;
	if base.Ui64(int64(288230376151711743)) < base.Ui64(v306) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v903 = int64(58)
	goto L111
L128:
	;
	goto L129
L129:
	;
	if base.Ui64(int64(144115188075855871)) < base.Ui64(v306) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v903 = int64(57)
	goto L111
L131:
	;
	goto L132
L132:
	;
	if base.Ui64(int64(72057594037927935)) < base.Ui64(v306) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v903 = int64(56)
	goto L111
L134:
	;
	goto L135
L135:
	;
	if base.Ui64(int64(36028797018963967)) < base.Ui64(v306) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v903 = int64(55)
	goto L111
L137:
	;
	goto L138
L138:
	;
	if base.Ui64(int64(18014398509481983)) < base.Ui64(v306) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v903 = int64(54)
	goto L111
L140:
	;
	goto L141
L141:
	;
	if base.Ui64(int64(9007199254740991)) < base.Ui64(v306) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v903 = int64(53)
	goto L111
L143:
	;
	goto L144
L144:
	;
	if base.Ui64(int64(4503599627370495)) < base.Ui64(v306) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v903 = int64(52)
	goto L111
L146:
	;
	goto L147
L147:
	;
	if base.Ui64(int64(2251799813685247)) < base.Ui64(v306) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v903 = int64(51)
	goto L111
L149:
	;
	goto L150
L150:
	;
	if base.Ui64(int64(1125899906842623)) < base.Ui64(v306) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v903 = int64(50)
	goto L111
L152:
	;
	goto L153
L153:
	;
	if base.Ui64(int64(562949953421311)) < base.Ui64(v306) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v903 = int64(49)
	goto L111
L155:
	;
	goto L156
L156:
	;
	if base.Ui64(int64(281474976710655)) < base.Ui64(v306) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v903 = int64(48)
	goto L111
L158:
	;
	goto L159
L159:
	;
	if base.Ui64(int64(140737488355327)) < base.Ui64(v306) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v903 = int64(47)
	goto L111
L161:
	;
	goto L162
L162:
	;
	if base.Ui64(int64(70368744177663)) < base.Ui64(v306) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v903 = int64(46)
	goto L111
L164:
	;
	goto L165
L165:
	;
	if base.Ui64(int64(35184372088831)) < base.Ui64(v306) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v903 = int64(45)
	goto L111
L167:
	;
	goto L168
L168:
	;
	if base.Ui64(int64(17592186044415)) < base.Ui64(v306) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v903 = int64(44)
	goto L111
L170:
	;
	goto L171
L171:
	;
	if base.Ui64(int64(8796093022207)) < base.Ui64(v306) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v903 = int64(43)
	goto L111
L173:
	;
	goto L174
L174:
	;
	if base.Ui64(int64(4398046511103)) < base.Ui64(v306) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v903 = int64(42)
	goto L111
L176:
	;
	goto L177
L177:
	;
	if base.Ui64(int64(2199023255551)) < base.Ui64(v306) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v903 = int64(41)
	goto L111
L179:
	;
	goto L180
L180:
	;
	if base.Ui64(int64(1099511627775)) < base.Ui64(v306) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v903 = int64(40)
	goto L111
L182:
	;
	goto L183
L183:
	;
	if base.Ui64(int64(549755813887)) < base.Ui64(v306) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v903 = int64(39)
	goto L111
L185:
	;
	goto L186
L186:
	;
	if base.Ui64(int64(274877906943)) < base.Ui64(v306) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v903 = int64(38)
	goto L111
L188:
	;
	goto L189
L189:
	;
	if base.Ui64(int64(137438953471)) < base.Ui64(v306) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v903 = int64(37)
	goto L111
L191:
	;
	goto L192
L192:
	;
	if base.Ui64(int64(68719476735)) < base.Ui64(v306) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v903 = int64(36)
	goto L111
L194:
	;
	goto L195
L195:
	;
	if base.Ui64(int64(34359738367)) < base.Ui64(v306) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v903 = int64(35)
	goto L111
L197:
	;
	goto L198
L198:
	;
	if base.Ui64(int64(17179869183)) < base.Ui64(v306) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v903 = int64(34)
	goto L111
L200:
	;
	goto L201
L201:
	;
	if base.Ui64(int64(8589934591)) < base.Ui64(v306) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v903 = int64(33)
	goto L111
L203:
	;
	goto L204
L204:
	;
	if base.Ui64(int64(4294967295)) < base.Ui64(v306) {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v903 = int64(32)
	goto L111
L206:
	;
	goto L207
L207:
	;
	if base.Ui64(int64(2147483647)) < base.Ui64(v306) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v903 = int64(31)
	goto L111
L209:
	;
	goto L210
L210:
	;
	if base.Ui64(int64(1073741823)) < base.Ui64(v306) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v903 = int64(30)
	goto L111
L212:
	;
	goto L213
L213:
	;
	if base.Ui64(int64(536870911)) < base.Ui64(v306) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v903 = int64(29)
	goto L111
L215:
	;
	goto L216
L216:
	;
	if base.Ui64(int64(268435455)) < base.Ui64(v306) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v903 = int64(28)
	goto L111
L218:
	;
	goto L219
L219:
	;
	if base.Ui64(int64(134217727)) < base.Ui64(v306) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v903 = int64(27)
	goto L111
L221:
	;
	goto L222
L222:
	;
	if base.Ui64(int64(67108863)) < base.Ui64(v306) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v903 = int64(26)
	goto L111
L224:
	;
	goto L225
L225:
	;
	if base.Ui64(int64(33554431)) < base.Ui64(v306) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v903 = int64(25)
	goto L111
L227:
	;
	goto L228
L228:
	;
	if base.Ui64(int64(16777215)) < base.Ui64(v306) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v903 = int64(24)
	goto L111
L230:
	;
	goto L231
L231:
	;
	if base.Ui64(int64(8388607)) < base.Ui64(v306) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v903 = int64(23)
	goto L111
L233:
	;
	goto L234
L234:
	;
	if base.Ui64(int64(4194303)) < base.Ui64(v306) {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v903 = int64(22)
	goto L111
L236:
	;
	goto L237
L237:
	;
	if base.Ui64(int64(2097151)) < base.Ui64(v306) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v903 = int64(21)
	goto L111
L239:
	;
	goto L240
L240:
	;
	if base.Ui64(int64(1048575)) < base.Ui64(v306) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v903 = int64(20)
	goto L111
L242:
	;
	goto L243
L243:
	;
	if base.Ui64(int64(524287)) < base.Ui64(v306) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v903 = int64(19)
	goto L111
L245:
	;
	goto L246
L246:
	;
	if base.Ui64(int64(262143)) < base.Ui64(v306) {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v903 = int64(18)
	goto L111
L248:
	;
	goto L249
L249:
	;
	if base.Ui64(int64(131071)) < base.Ui64(v306) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v903 = int64(17)
	goto L111
L251:
	;
	goto L252
L252:
	;
	if base.Ui64(int64(65535)) < base.Ui64(v306) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v903 = int64(16)
	goto L111
L254:
	;
	goto L255
L255:
	;
	if base.Ui64(int64(32767)) < base.Ui64(v306) {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v903 = int64(15)
	goto L111
L257:
	;
	goto L258
L258:
	;
	if base.Ui64(int64(16383)) < base.Ui64(v306) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v903 = int64(14)
	goto L111
L260:
	;
	goto L261
L261:
	;
	if base.Ui64(int64(8191)) < base.Ui64(v306) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v903 = int64(13)
	goto L111
L263:
	;
	goto L264
L264:
	;
	if base.Ui64(int64(4095)) < base.Ui64(v306) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v903 = int64(12)
	goto L111
L266:
	;
	goto L267
L267:
	;
	if base.Ui64(int64(2047)) < base.Ui64(v306) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v903 = int64(11)
	goto L111
L269:
	;
	goto L270
L270:
	;
	if base.Ui64(int64(1023)) < base.Ui64(v306) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v903 = int64(10)
	goto L111
L272:
	;
	goto L273
L273:
	;
	if base.Ui64(int64(511)) < base.Ui64(v306) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v903 = int64(9)
	goto L111
L275:
	;
	goto L276
L276:
	;
	if base.Ui64(int64(255)) < base.Ui64(v306) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v903 = int64(8)
	goto L111
L278:
	;
	goto L279
L279:
	;
	if base.Ui64(int64(127)) < base.Ui64(v306) {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v903 = int64(7)
	goto L111
L281:
	;
	goto L282
L282:
	;
	if base.Ui64(int64(63)) < base.Ui64(v306) {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v903 = int64(6)
	goto L111
L284:
	;
	goto L285
L285:
	;
	if base.Ui64(int64(31)) < base.Ui64(v306) {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v903 = int64(5)
	goto L111
L287:
	;
	goto L288
L288:
	;
	if base.Ui64(int64(15)) < base.Ui64(v306) {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v903 = int64(4)
	goto L111
L290:
	;
	goto L291
L291:
	;
	if base.Ui64(int64(7)) < base.Ui64(v306) {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v903 = int64(3)
	goto L111
L293:
	;
	goto L294
L294:
	;
	if base.Ui64(int64(3)) < base.Ui64(v306) {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v903 = int64(2)
	goto L111
L296:
	;
	goto L297
L297:
	;
	v898 = int64(1)
	if v306 != v898 {
		v903 = v898
		goto L111
	} else {
		goto L298
	}
L298:
	;
	base.MemoryCopy(m, v517, v29, int32(576))
	goto L110
L299:
	;
	F_sp_2048_sqr_72(m, v517, v517)
	mBase = m.M
	F_sp_2048_mont_reduce_72(m, v517, v311, v711)
	mBase = m.M
	goto L301
L300:
	;
	goto L110
L301:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v306)>>(uint(v916-int64(2))%64))&int64(1)) != 0 {
		goto L302
	} else {
		goto L303
	}
L302:
	;
	F_sp_2048_mul_72(m, v517, v517, v29)
	mBase = m.M
	F_sp_2048_mont_reduce_72(m, v517, v311, v711)
	mBase = m.M
	goto L305
L303:
	;
	goto L304
L304:
	;
	v944 = int64(1)
	v945 = v916 - v944
	if base.Ui64(v944) < base.Ui64(v945) {
		v916 = v945
		goto L299
	} else {
		goto L306
	}
L305:
	;
	goto L304
L306:
	;
	goto L300
L307:
	;
	v1098 = (v1090 ^ int32(-1)) >> (uint(int32(31)) % 32)
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4))) = v1099 - v1100&v1098
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 4, 4)))
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 4, 4))) = v1104 - v1105&v1098
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 4)))
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 4))) = v1109 - v1110&v1098
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 12, 4)))
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 12, 4))) = v1114 - v1115&v1098
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 16, 4)))
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 16, 4))) = v1119 - v1120&v1098
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 20, 4)))
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 20, 4))) = v1124 - v1125&v1098
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 24, 4)))
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 24, 4))) = v1129 - v1130&v1098
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 28, 4)))
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 28, 4))) = v1134 - v1135&v1098
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 32, 4)))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 32, 4))) = v1139 - v1140&v1098
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 36, 4)))
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 36, 4))) = v1144 - v1145&v1098
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 40, 4)))
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 40, 4))) = v1149 - v1150&v1098
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 44, 4)))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 44, 4))) = v1154 - v1155&v1098
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 48, 4)))
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 48, 4))) = v1159 - v1160&v1098
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 52, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 52, 4))) = v1164 - v1165&v1098
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 56, 4)))
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 56, 4))) = v1169 - v1170&v1098
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 60, 4)))
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 60, 4))) = v1174 - v1175&v1098
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 64, 4)))
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 64, 4))) = v1179 - v1180&v1098
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 68, 4)))
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 68, 4))) = v1184 - v1185&v1098
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 72, 4)))
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 72, 4))) = v1189 - v1190&v1098
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 76, 4)))
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 76, 4))) = v1194 - v1195&v1098
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 80, 4)))
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 80, 4))) = v1199 - v1200&v1098
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 84, 4)))
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 84, 4))) = v1204 - v1205&v1098
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 88, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 88, 4))) = v1209 - v1210&v1098
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 92, 4)))
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 92, 4))) = v1214 - v1215&v1098
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 96, 4)))
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 96, 4))) = v1219 - v1220&v1098
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 100, 4)))
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 100, 4))) = v1224 - v1225&v1098
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 104, 4)))
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 104, 4))) = v1229 - v1230&v1098
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 108, 4)))
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 108, 4))) = v1234 - v1235&v1098
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 112, 4)))
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 112, 4))) = v1239 - v1240&v1098
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 116, 4)))
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 116, 4))) = v1244 - v1245&v1098
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 120, 4)))
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 120, 4))) = v1249 - v1250&v1098
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 124, 4)))
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 124, 4))) = v1254 - v1255&v1098
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 128, 4)))
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 128, 4))) = v1259 - v1260&v1098
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 132, 4)))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 132, 4))) = v1264 - v1265&v1098
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 136, 4)))
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 136, 4))) = v1269 - v1270&v1098
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 140, 4)))
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 140, 4))) = v1274 - v1275&v1098
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 144, 4)))
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 144, 4))) = v1279 - v1280&v1098
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 148, 4)))
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 148, 4))) = v1284 - v1285&v1098
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 152, 4)))
	v1290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 152, 4))) = v1289 - v1290&v1098
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 156, 4)))
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 156, 4))) = v1294 - v1295&v1098
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 160, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 160, 4))) = v1299 - v1300&v1098
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 164, 4)))
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 164, 4))) = v1304 - v1305&v1098
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 168, 4)))
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 168, 4))) = v1309 - v1310&v1098
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 172, 4)))
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 172, 4))) = v1314 - v1315&v1098
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 176, 4)))
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 176, 4))) = v1319 - v1320&v1098
	v1324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 180, 4)))
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 180, 4))) = v1324 - v1325&v1098
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 184, 4)))
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 184, 4))) = v1329 - v1330&v1098
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 188, 4)))
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 188, 4))) = v1334 - v1335&v1098
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 192, 4)))
	v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 192, 4))) = v1339 - v1340&v1098
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 196, 4)))
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 196, 4))) = v1344 - v1345&v1098
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 200, 4)))
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 200, 4))) = v1349 - v1350&v1098
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 204, 4)))
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 204, 4))) = v1354 - v1355&v1098
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 208, 4)))
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 208, 4))) = v1359 - v1360&v1098
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 212, 4)))
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 212, 4))) = v1364 - v1365&v1098
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 216, 4)))
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 216, 4))) = v1369 - v1370&v1098
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 220, 4)))
	v1375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 220, 4))) = v1374 - v1375&v1098
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 224, 4)))
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 224, 4))) = v1379 - v1380&v1098
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 228, 4)))
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 228, 4))) = v1384 - v1385&v1098
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 232, 4)))
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 232, 4))) = v1389 - v1390&v1098
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 236, 4)))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 236, 4))) = v1394 - v1395&v1098
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 240, 4)))
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 240, 4))) = v1399 - v1400&v1098
	v1404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 244, 4)))
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 244, 4))) = v1404 - v1405&v1098
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 248, 4)))
	v1410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 248, 4))) = v1409 - v1410&v1098
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 252, 4)))
	v1415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 252, 4))) = v1414 - v1415&v1098
	v1419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 256, 4)))
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 256, 4))) = v1419 - v1420&v1098
	v1424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 260, 4)))
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 260, 4))) = v1424 - v1425&v1098
	v1429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 264, 4)))
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 264, 4))) = v1429 - v1430&v1098
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 268, 4)))
	v1435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 268, 4))) = v1434 - v1435&v1098
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 272, 4)))
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 272, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 272, 4))) = v1439 - v1440&v1098
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 276, 4)))
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 276, 4))) = v1444 - v1445&v1098
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 280, 4)))
	v1450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 280, 4))) = v1449 - v1450&v1098
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 284, 4)))
	v1455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 284, 4))) = v1454 - v1455&v1098
	goto L311
L308:
	;
	v985 = v517 + v984
	v986 = int32(284)
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v986)), 0, 4)))
	v989 = v311 + v984
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v986)), 0, 4)))
	v994 = int32(1)
	v996 = int32(28)
	v999 = (v988-v992)&((v981-v994)>>(uint(v996)%32)) | v981
	v1004 = int32(280)
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v1004)), 0, 4)))
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v1004)), 0, 4)))
	v1012 = (v999-v994)>>(uint(v996)%32)&(v1006-v1009) | v999
	v1017 = int32(276)
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v1017)), 0, 4)))
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v1017)), 0, 4)))
	v1025 = (v1012-v994)>>(uint(v996)%32)&(v1019-v1022) | v1012
	v1030 = int32(272)
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v1030)), 0, 4)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v1030)), 0, 4)))
	v1038 = (v1025-v994)>>(uint(v996)%32)&(v1032-v1035) | v1025
	v1043 = int32(268)
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v1043)), 0, 4)))
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v1043)), 0, 4)))
	v1051 = (v1038-v994)>>(uint(v996)%32)&(v1045-v1048) | v1038
	v1056 = int32(264)
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v1056)), 0, 4)))
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v1056)), 0, 4)))
	v1064 = (v1051-v994)>>(uint(v996)%32)&(v1058-v1061) | v1051
	v1069 = int32(260)
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v1069)), 0, 4)))
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v1069)), 0, 4)))
	v1077 = (v1064-v994)>>(uint(v996)%32)&(v1071-v1074) | v1064
	v1082 = int32(256)
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985+v1082)), 0, 4)))
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989+v1082)), 0, 4)))
	v1090 = (v1077-v994)>>(uint(v996)%32)&(v1084-v1087) | v1077
	v1092 = v984 - int32(32)
	if v1092 != int32(-288) {
		v981 = v1090
		v984 = v1092
		goto L308
	} else {
		goto L310
	}
L309:
	;
	goto L307
L310:
	;
	goto L309
L311:
	;
	goto L102
L312:
	;
	v1513 = v1494 + v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513+int32(576))), 0, 4))) = v1488 & int32(536870911)
	v1520 = v1513 + int32(580)
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4)))
	v1524 = v1521 + v1488>>(uint(int32(29))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4))) = v1524
	if base.B2i32(v1494 == int32(280)) == int32(0) {
		goto L314
	} else {
		goto L315
	}
L313:
	;
	v1542 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 255, 1))) = uint8(v1542)
	v1550 = v1542
	v1558 = int32(255)
	v1567 = v1542
	goto L317
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4))) = v1524 & int32(536870911)
	v1534 = v1513 + int32(584)
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 0, 4)))
	v1538 = v1535 + v1524>>(uint(int32(29))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 0, 4))) = v1538
	v1488 = v1538
	v1494 = v1494 + int32(8)
	goto L312
L315:
	;
	goto L316
L316:
	;
	goto L313
L317:
	;
	v1575 = l4 + v1558
	v1576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 0, 1))))
	v1580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517+v1567<<(uint(int32(2))%32))), 0, 4)))
	v1582 = v1576 | v1580<<(uint(v1550)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575)), 0, 1))) = uint8(v1582)
	if v1558 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(256)
	v1960 = int32(0)
	goto L1
L319:
	;
	goto L318
L320:
	;
	v1587 = int32(8) - v1550
	v1589 = v1558 - int32(1)
	if int32(-20) <= v1550 {
		goto L323
	} else {
		goto L324
	}
L321:
	;
	if base.Ui32(int32(69)) < base.Ui32(v1567) {
		goto L319
	} else {
		goto L347
	}
L322:
	;
	v1887 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v1867)), 0, 1))) = uint8(v1887)
	v1890 = v1861
	v1896 = v1867
	v1900 = v1871
	goto L321
L323:
	;
	v1592 = int32(21)
	if v1587 <= v1592 {
		goto L327
	} else {
		goto L328
	}
L324:
	;
	goto L325
L325:
	;
	v1861 = v1550 + int32(29)
	v1867 = v1589
	v1871 = v1587
	goto L322
L326:
	;
	v1852 = int32(37) - v1836
	if int32(0) < v1825+int32(1) {
		goto L344
	} else {
		goto L345
	}
L327:
	;
	v1595 = v1592
	goto L329
L328:
	;
	v1595 = v1587
	goto L329
L329:
	;
	v1600 = int32(base.Ui32(v1550+v1595-int32(1)) >> (uint(int32(3)) % 32))
	if base.Ui32(v1600) < base.Ui32(v1589) {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	v1602 = v1600
	goto L332
L331:
	;
	v1602 = v1589
	goto L332
L332:
	;
	if base.Ui32(int32(15)) <= base.Ui32(v1602) {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	v1616 = v1602 + int32(1)
	v1618 = v1616 & int32(1073741808)
	v1619 = v1589 - v1618
	v1622 = v1587 + v1618<<(uint(int32(3))%32)
	v1637 = v1618
	v1641 = v1558 + (l4 - int32(16))
	v1606, v1606__h, v1623, v1623__h, v1645, v1645__h, v1646, v1646__h = base.Simd_p_fx86(m, v1587, v1580, 0x6800000060, 0x7800000070, 0x4800000040, 0x5800000050)
	v1647, v1647__h = base.Simd_p_i32x4_add(v1606, v1606__h, 0x2800000020, 0x3800000030)
	v1648, v1648__h = base.Simd_p_i32x4_add(v1606, v1606__h, 0x800000000, 0x1800000010)
	goto L336
L334:
	;
	v1769 = v1589
	v1773 = v1587
	goto L335
L335:
	;
	v1789 = v1773
	v1795 = v1769
	goto L340
L336:
	;
	v1650 = int32(0)
	v1651 = base.Simd_p_i32x4_extract_lane(v1623, v1623__h, v1650)
	v1652, v1652__h = 0xb0a09080f0e0d0c, 0x302010007060504
	v1653, v1653__h = base.Simd_p_i8x16_shuffle(v1645, v1645__h, v1623, v1623__h, v1652, v1652__h)
	v1658 = int32(1)
	v1659 = base.Simd_p_i32x4_extract_lane(v1623, v1623__h, v1658)
	v1665 = int32(2)
	v1666 = base.Simd_p_i32x4_extract_lane(v1623, v1623__h, v1665)
	v1672 = int32(3)
	v1673 = base.Simd_p_i32x4_extract_lane(v1623, v1623__h, v1672)
	v1679, v1679__h = 0xff000000ff, 0xff000000ff
	v1682, v1682__h = base.Simd_p_i8x16_shuffle(v1646, v1646__h, v1623, v1623__h, v1652, v1652__h)
	v1705, v1705__h = base.Simd_p_i8x16_shuffle(v1647, v1647__h, v1623, v1623__h, v1652, v1652__h)
	v1727, v1727__h = base.Simd_p_i8x16_shuffle(v1648, v1648__h, v1623, v1623__h, v1652, v1652__h)
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(v1651 >> (uint(base.Simd_p_i32x4_extract_lane(v1653, v1653__h, v1650)) % 32))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v1658, v1659>>(uint(base.Simd_p_i32x4_extract_lane(v1653, v1653__h, v1658))%32))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v1665, v1666>>(uint(base.Simd_p_i32x4_extract_lane(v1653, v1653__h, v1665))%32))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v1672, v1673>>(uint(base.Simd_p_i32x4_extract_lane(v1653, v1653__h, v1672))%32))
	__sv8, __sv8__h = base.Simd_p_i32x4_splat(v1651 >> (uint(base.Simd_p_i32x4_extract_lane(v1682, v1682__h, v1650)) % 32))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v1658, v1659>>(uint(base.Simd_p_i32x4_extract_lane(v1682, v1682__h, v1658))%32))
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v1665, v1666>>(uint(base.Simd_p_i32x4_extract_lane(v1682, v1682__h, v1665))%32))
	__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v1672, v1673>>(uint(base.Simd_p_i32x4_extract_lane(v1682, v1682__h, v1672))%32))
	__sv12, __sv12__h = base.Simd_p_i32x4_splat(v1651 >> (uint(base.Simd_p_i32x4_extract_lane(v1705, v1705__h, v1650)) % 32))
	__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v1658, v1659>>(uint(base.Simd_p_i32x4_extract_lane(v1705, v1705__h, v1658))%32))
	__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v1665, v1666>>(uint(base.Simd_p_i32x4_extract_lane(v1705, v1705__h, v1665))%32))
	__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v1672, v1673>>(uint(base.Simd_p_i32x4_extract_lane(v1705, v1705__h, v1672))%32))
	__sv16, __sv16__h = base.Simd_p_i32x4_splat(v1651 >> (uint(base.Simd_p_i32x4_extract_lane(v1727, v1727__h, v1650)) % 32))
	__sv15, __sv15__h = base.Simd_p_i32x4_replace_lane(__sv16, __sv16__h, v1658, v1659>>(uint(base.Simd_p_i32x4_extract_lane(v1727, v1727__h, v1658))%32))
	__sv14, __sv14__h = base.Simd_p_i32x4_replace_lane(__sv15, __sv15__h, v1665, v1666>>(uint(base.Simd_p_i32x4_extract_lane(v1727, v1727__h, v1665))%32))
	__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v1672, v1673>>(uint(base.Simd_p_i32x4_extract_lane(v1727, v1727__h, v1672))%32))
	base.Simd_p_fx87(m, v1641, __sv1, __sv1__h, v1679, v1679__h, __sv5, __sv5__h, __sv9, __sv9__h, __sv13, __sv13__h)
	v1752, v1752__h = 0x8000000080, 0x8000000080
	v1754 = int32(16)
	v1760 = v1637 - v1754
	if v1760 != 0 {
		v1637 = v1760
		v1641 = v1641 - v1754
		v1645, v1645__h = base.Simd_p_i32x4_add(v1645, v1645__h, v1752, v1752__h)
		v1646, v1646__h = base.Simd_p_i32x4_add(v1646, v1646__h, v1752, v1752__h)
		v1647, v1647__h = base.Simd_p_i32x4_add(v1647, v1647__h, v1752, v1752__h)
		v1648, v1648__h = base.Simd_p_i32x4_add(v1648, v1648__h, v1752, v1752__h)
		goto L336
	} else {
		goto L338
	}
L337:
	;
	if v1618 == v1616 {
		v1825 = v1619
		v1836 = v1622
		goto L326
	} else {
		goto L339
	}
L338:
	;
	goto L337
L339:
	;
	v1769 = v1619
	v1773 = v1622
	goto L335
L340:
	;
	v1815 = v1580 >> (uint(v1789) % 32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v1795)), 0, 1))) = uint8(v1815)
	v1818 = v1789 + int32(8)
	v1820 = v1795 - int32(1)
	if v1795 == int32(0) {
		v1825 = v1820
		v1836 = v1818
		goto L326
	} else {
		goto L342
	}
L341:
	;
	v1825 = v1820
	v1836 = v1818
	goto L326
L342:
	;
	if v1789 < int32(21) {
		v1789 = v1818
		v1795 = v1820
		goto L340
	} else {
		goto L343
	}
L343:
	;
	goto L341
L344:
	;
	v1861 = v1852
	v1867 = v1825
	v1871 = v1836
	goto L322
L345:
	;
	goto L346
L346:
	;
	v1890 = v1852
	v1896 = int32(-1)
	v1900 = v1836
	goto L321
L347:
	;
	v1921 = v1896 + base.B2i32(v1900 != int32(37))
	if int32(0) <= v1921 {
		v1550 = v1890
		v1558 = v1921
		v1567 = v1567 + int32(1)
		goto L317
	} else {
		goto L348
	}
L348:
	;
	goto L319
}
func F_sp_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	if l0 == l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v11 = int32(-1)
	if l0 == int32(0) {
		v81 = v11
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v81
L5:
	;
	if l1 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(1)
L7:
	;
	goto L8
L8:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if base.Ui32(v19) < base.Ui32(v18) {
		v81 = v11
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v21 = int32(1)
	if base.Ui32(v18) < base.Ui32(v19) {
		v81 = v21
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(v24) < base.Ui32(v23) {
		v69 = v21
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v18 == int32(1) {
		goto L23
	} else {
		goto L24
	}
L12:
	;
	if base.Ui32(v23) < base.Ui32(v24) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v69 = int32(-1)
	goto L11
L14:
	;
	v27 = int32(0)
	if v23 == v27 {
		v69 = v27
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v35 = v23<<(uint(int32(2))%32) + int32(4)
	v38 = l0 + v35
	v39 = l1 + v35
	v44 = v23 + int32(1)
	goto L16
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if base.Ui32(v46) < base.Ui32(v45) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v69 = v27
	goto L11
L18:
	;
	v69 = int32(1)
	goto L11
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v45) < base.Ui32(v46) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v50 = int32(4)
	v55 = v44 - int32(1)
	if int32(2) <= v55 {
		v38 = v38 - v50
		v39 = v39 - v50
		v44 = v55
		goto L16
	} else {
		goto L22
	}
L22:
	;
	goto L17
L23:
	;
	v77 = int32(0) - v69
	goto L25
L24:
	;
	v77 = v69
	goto L25
L25:
	;
	v81 = v77
	goto L4
}
func F_sp_copy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v3 = int32(0)
	v12 = base.B2i32(l0 == v3) | base.B2i32(l1 == v3)
	if v12 != 0 {
		v13 = int32(-98)
	} else {
		v13 = v3
	}
	v15 = base.B2i32(l0 == l1)
	if l0 == l1 {
		v16 = v13
	} else {
		v16 = int32(-98)
	}
	if l0 == l1 {
		v40 = v16
	} else {
		if v12 != 0 {
			v40 = v16
		} else {
			v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
			if base.Ui32(v19) < base.Ui32(v18) {
				v40 = int32(-98)
			} else {
				if v18 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
				} else {
					v26 = v18 << (uint(int32(2)) % 32)
					if v26 == int32(0) {
					} else {
						v29 = int32(8)
						base.MemoryCopy(m, l1+v29, l0+v29, v26)
					}
				}
				v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v35)
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v37)
				v40 = int32(0)
			}
		}
	}
	return v40
}
func F_sp_init_copy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	if l0 == int32(0) {
		return int32(-98)
	} else {
		v9 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v9)
		v15 = int32(513)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v15)
		v19 = base.B2i32(l0 == l1)
		if l0 == l1 {
			v20 = v9
		} else {
			v20 = int32(-98)
		}
		if l0 == l1 {
			v50 = v20
			return v50
		} else {
			if l1 == int32(0) {
				v50 = v20
				return v50
			} else {
				v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
				if base.Ui32(int32(513)) < base.Ui32(v23) {
					return int32(-98)
				} else {
					v29 = l0 + int32(8)
					if v23 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(0)
					} else {
						v37 = v23 << (uint(int32(2)) % 32) & int32(65532)
						if v37 == int32(0) {
						} else {
							base.MemoryCopy(m, v29, l1+int32(8), v37)
						}
					}
					v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v44)
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v46)
					v50 = int32(0)
					return v50
				}
			}
		}
	}
}
func F_sp_leading_bit(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v25 int32
	_ = v25
	v2 = int32(0)
	if l0 == v2 {
		v25 = v2
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
		if v6 == int32(0) {
			v25 = v2
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v6<<(uint(int32(2))%32)+int32(4))), 0, 4)))
			v15 = v14
			for {
				if base.Ui32(int32(255)) < base.Ui32(v15) {
					v15 = int32(base.Ui32(v15) >> (uint(int32(8)) % 32))
					continue
				} else {
					break
				}
				break
			}
			v25 = int32(base.Ui32(v15) >> (uint(int32(7)) % 32))
		}
	}
	return v25
}
func F_sp_mod(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v6 = int32(-98)
	if l0 == int32(0) {
		v100 = v6
		return v100
	} else {
		if l1 == int32(0) {
			v100 = v6
			return v100
		} else {
			if l2 == int32(0) {
				v100 = v6
				return v100
			} else {
				v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
				if l1 == l2 {
					if base.Ui32(int32(512)) < base.Ui32(v13) {
						v100 = v6
					} else {
						v36 = m.G0
						v37 = int32(-98)
						if l0 == int32(0) {
							v92 = v37
							m.G0 = v36
							v99 = v92
						} else {
							v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
							if v40 == int32(0) {
								v44 = v36 - int32(16)
								m.G0 = v44
								v56 = v44
								v57 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(v57)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v57
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v57)
								v64 = v40 + int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 2))) = uint16(v64)
								v67 = F_sp_div_2(m, l0, l1, v57, v56)
								mBase = m.M
								if v67 != 0 {
									v92 = v67
									m.G0 = v36
									v99 = v92
								} else {
									v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
									if v68 != 0 {
										v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
										v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
										if v69 == v70 {
											v77 = v68 << (uint(int32(2)) % 32)
											if v77 == int32(0) {
											} else {
												v80 = int32(8)
												base.MemoryCopy(m, l2+v80, v56+v80, v77)
											}
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
											v92 = int32(0)
											m.G0 = v36
											v99 = v92
										} else {
											v72 = F_sp_add(m, v56, l1, l2)
											mBase = m.M
											m.G0 = v36
											v99 = v72
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
										v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
										v92 = int32(0)
										m.G0 = v36
										v99 = v92
									}
								}
							} else {
								v52 = v36 - (v40<<(uint(int32(2))%32)+int32(27))&int32(524272)
								m.G0 = v52
								if base.Ui32(int32(512)) < base.Ui32(v40) {
									v92 = v37
									m.G0 = v36
									v99 = v92
								} else {
									v56 = v52
									v57 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(v57)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v57
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v57)
									v64 = v40 + int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 2))) = uint16(v64)
									v67 = F_sp_div_2(m, l0, l1, v57, v56)
									mBase = m.M
									if v67 != 0 {
										v92 = v67
										m.G0 = v36
										v99 = v92
									} else {
										v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
										if v68 != 0 {
											v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
											v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
											if v69 == v70 {
												v77 = v68 << (uint(int32(2)) % 32)
												if v77 == int32(0) {
												} else {
													v80 = int32(8)
													base.MemoryCopy(m, l2+v80, v56+v80, v77)
												}
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
												v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
												v92 = int32(0)
												m.G0 = v36
												v99 = v92
											} else {
												v72 = F_sp_add(m, v56, l1, l2)
												mBase = m.M
												m.G0 = v36
												v99 = v72
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
											v92 = int32(0)
											m.G0 = v36
											v99 = v92
										}
									}
								}
							}
						}
						v100 = v99
					}
					return v100
				} else {
					if base.Ui32(int32(512)) < base.Ui32(v13) {
						if base.Ui32(int32(512)) < base.Ui32(v13) {
							v100 = v6
						} else {
							v36 = m.G0
							v37 = int32(-98)
							if l0 == int32(0) {
								v92 = v37
								m.G0 = v36
								v99 = v92
							} else {
								v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
								if v40 == int32(0) {
									v44 = v36 - int32(16)
									m.G0 = v44
									v56 = v44
									v57 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(v57)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v57
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v57)
									v64 = v40 + int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 2))) = uint16(v64)
									v67 = F_sp_div_2(m, l0, l1, v57, v56)
									mBase = m.M
									if v67 != 0 {
										v92 = v67
										m.G0 = v36
										v99 = v92
									} else {
										v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
										if v68 != 0 {
											v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
											v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
											if v69 == v70 {
												v77 = v68 << (uint(int32(2)) % 32)
												if v77 == int32(0) {
												} else {
													v80 = int32(8)
													base.MemoryCopy(m, l2+v80, v56+v80, v77)
												}
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
												v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
												v92 = int32(0)
												m.G0 = v36
												v99 = v92
											} else {
												v72 = F_sp_add(m, v56, l1, l2)
												mBase = m.M
												m.G0 = v36
												v99 = v72
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
											v92 = int32(0)
											m.G0 = v36
											v99 = v92
										}
									}
								} else {
									v52 = v36 - (v40<<(uint(int32(2))%32)+int32(27))&int32(524272)
									m.G0 = v52
									if base.Ui32(int32(512)) < base.Ui32(v40) {
										v92 = v37
										m.G0 = v36
										v99 = v92
									} else {
										v56 = v52
										v57 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(v57)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v57
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v57)
										v64 = v40 + int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 2))) = uint16(v64)
										v67 = F_sp_div_2(m, l0, l1, v57, v56)
										mBase = m.M
										if v67 != 0 {
											v92 = v67
											m.G0 = v36
											v99 = v92
										} else {
											v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
											if v68 != 0 {
												v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
												v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
												if v69 == v70 {
													v77 = v68 << (uint(int32(2)) % 32)
													if v77 == int32(0) {
													} else {
														v80 = int32(8)
														base.MemoryCopy(m, l2+v80, v56+v80, v77)
													}
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
													v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
													v92 = int32(0)
													m.G0 = v36
													v99 = v92
												} else {
													v72 = F_sp_add(m, v56, l1, l2)
													mBase = m.M
													m.G0 = v36
													v99 = v72
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v68)
												v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v87)
												v92 = int32(0)
												m.G0 = v36
												v99 = v92
											}
										}
									}
								}
							}
							v100 = v99
						}
						return v100
					} else {
						v18 = F_sp_div_2(m, l0, l1, int32(0), l2)
						mBase = m.M
						if v18 != 0 {
							v100 = v18
							return v100
						} else {
							v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
							if v19 == int32(0) {
								return int32(0)
							} else {
								v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
								v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
								if v25 == v26 {
									v100 = int32(0)
									return v100
								} else {
									v28 = F_sp_add(m, l2, l1, l2)
									mBase = m.M
									return v28
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_sp_set_bit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	v8 = int32(-98)
	if l0 == int32(0) {
		v60 = v8
		return v60
	} else {
		if l1 < int32(0) {
			v60 = v8
			return v60
		} else {
			v14 = int32(base.Ui32(l1) >> (uint(int32(5)) % 32))
			v16 = v14 & int32(65535)
			v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
			if base.Ui32(v17) <= base.Ui32(v16) {
				v60 = v8
				return v60
			} else {
				v20 = l1 & int32(31)
				v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
				if base.Ui32(v16) < base.Ui32(v21) {
					v25 = l0 + v16<<(uint(int32(2))%32)
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v26 | int32(1)<<(uint(v20)%32)
					return int32(0)
				} else {
					v38 = (v16-v21)<<(uint(int32(2))%32) + int32(4)
					if v38 != 0 {
						base.MemoryFill(m, l0+v21<<(uint(int32(2))%32)+int32(8), int32(0), v38)
					} else {
					}
					v46 = int32(1)
					v47 = v14 + v46
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v47)
					v51 = l0 + v16<<(uint(int32(2))%32)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v52 | v46<<(uint(v20)%32)
					v60 = int32(0)
					return v60
				}
			}
		}
	}
}
func F_sp_unsigned_bin_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	v2 = int32(0)
	if l0 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v9 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return (v53 + int32(7)) >> (uint(int32(3)) % 32)
L5:
	;
	v53 = v2
	goto L4
L6:
	;
	goto L7
L7:
	;
	v21 = v9<<(uint(int32(2))%32) + l0 + int32(4)
	v23 = v9 << (uint(int32(5)) % 32)
	v24 = v9 + int32(1)
	goto L9
L8:
	;
	if base.Ui32(v25) <= base.Ui32(int32(65535)) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v25 != 0 {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v53 = int32(0)
	goto L4
L11:
	;
	v31 = v24 - int32(1)
	if int32(2) <= v31 {
		v21 = v21 - int32(4)
		v23 = v23 - int32(32)
		v24 = v31
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v53 = v23 - base.I32_clz(v25)
	goto L4
L14:
	;
	goto L15
L15:
	;
	if v25 < int32(0) {
		v53 = v23
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v42 = v25
	v43 = v23
	goto L17
L17:
	;
	v45 = int32(1)
	v46 = v43 - v45
	v48 = v42 << (uint(v45) % 32)
	if int32(0) <= v48 {
		v42 = v48
		v43 = v46
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v53 = v46
	goto L4
L19:
	;
	goto L18
}
