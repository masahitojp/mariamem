package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CheckForAltNames(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v94 int32
	_ = v94
	v7 = int32(0)
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v11 = v9
	goto L3
L2:
	;
	v11 = int32(0)
	goto L3
L3:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = base.B2i32(v11 == int32(0))
	goto L6
L5:
	;
	goto L6
L6:
	;
	if v11 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	if l5 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	return v94
L11:
	;
	if l3 == int32(0) {
		v94 = int32(1)
		goto L10
	} else {
		goto L37
	}
L12:
	;
	v19 = v11
	v25 = v7
	goto L15
L13:
	;
	goto L14
L14:
	;
	v46 = v11
	v52 = v7
	goto L26
L15:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v27 != int32(7) {
		v43 = v25
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v94 = v43
	goto L10
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v45 != 0 {
		v19 = v45
		v25 = v43
		goto L15
	} else {
		goto L25
	}
L18:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v32 = F_MatchDomainName(m, v30, v31, l1, l2, l4)
	mBase = m.M
	if v32 != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	if v30 == int32(0) {
		v43 = v25
		goto L17
	} else {
		goto L20
	}
L20:
	;
	if v31 == int32(0) {
		v43 = v25
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v38 == int32(42) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v41 = int32(-1)
	goto L24
L23:
	;
	v41 = v25
	goto L24
L24:
	;
	v43 = v41
	goto L17
L25:
	;
	goto L16
L26:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v54 == int32(7) {
		v70 = v52
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v94 = v70
	goto L10
L28:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v72 != 0 {
		v46 = v72
		v52 = v70
		goto L26
	} else {
		goto L36
	}
L29:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	v59 = F_MatchDomainName(m, v57, v58, l1, l2, l4)
	mBase = m.M
	if v59 != 0 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	if v57 == int32(0) {
		v70 = v52
		goto L28
	} else {
		goto L31
	}
L31:
	;
	if v58 == int32(0) {
		v70 = v52
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v65 == int32(42) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v68 = int32(-1)
	goto L35
L34:
	;
	v68 = v52
	goto L35
L35:
	;
	v70 = v68
	goto L28
L36:
	;
	goto L27
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	return int32(1)
}
func F_CopyBaseEntry(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	v6 = l0
	v7 = l1
	goto L1
L1:
	;
	v13 = F_wolfSSL_Malloc(m, int32(16))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v51
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	if v13 == int32(0) {
		v51 = int32(-125)
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(0), v19, v19__h)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v25 = F_wolfSSL_Malloc(m, v22+int32(1))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v25
	if v25 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	F_wolfSSL_Free(m, v13)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v34 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	return int32(-125)
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	base.MemoryCopy(m, v25, v35, v34)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v37 = int32(0)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v39)), 0, 1))) = uint8(v37)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v43
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v45)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v13
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v48 != 0 {
		v6 = v13
		v7 = v48
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v51 = v37
	goto L3
}
func F_calc_days_in_month(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(18548351))), 0, 1))))
	if l1 != int32(2) {
		v22 = v6
	} else {
		if l0&int32(3) != 0 {
			v22 = v6
		} else {
			v12 = base.I32_rem_u_s(l0, int32(100))
			if v12 == int32(0) {
				v16 = base.I32_rem_u_s(l0, int32(400))
				if l0 == int32(0) {
					v22 = v6
				} else {
					if v16 != 0 {
						v22 = v6
					} else {
						v22 = int32(29)
					}
				}
			} else {
				v22 = int32(29)
			}
		}
	}
	return v22
}
func F_calc_record_size(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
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
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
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
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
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
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4))) = int32(0)
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(76), v18, v18__h)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 904, 4)))
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	base.MemoryFill(m, v24, int32(0), v23)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 864, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 860, 4)))
	if base.Ui32(v29) <= base.Ui32(v28) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v279 = v27
	v287 = v27
	goto L6
L5:
	;
	v32 = l2 + int32(76)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1132, 4)))
	v34 = int32(40)
	v43 = v33 + v28*v34
	v45 = v22
	v46 = v27
	v49 = v21
	goto L7
L6:
	;
	v288 = v279 - v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if base.Ui32(v288) < base.Ui32(int32(255)) {
		goto L65
	} else {
		goto L66
	}
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 18, 1))))
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 14, 2))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v56)), 0, 1))))
	if v55&v58 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	v279 = v259
	v287 = v272
	goto L6
L9:
	;
	v270 = v43 + int32(40)
	if base.Ui32(v270) < base.Ui32(v33+v29*v34) {
		v43 = v270
		v45 = v45 + int32(4)
		v46 = v259
		v49 = v262
		goto L7
	} else {
		goto L64
	}
L10:
	;
	if v54 != int32(4) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	switch v54 {
	case 0, 2, 7, 9:
		goto L20
	case 1:
		goto L18
	case 3:
		goto L19
	case 4:
		goto L16
	default:
		v259 = v46
		v262 = v49
		goto L9
	case 8:
		goto L17
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(0)
	v259 = v46
	v262 = v49
	goto L9
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(0)
	v259 = v46
	v262 = v49 + int32(4)
	goto L9
L16:
	;
	v215 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
	v217 = v215 - int32(8)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v219 = l1 + v218
	switch v217 - int32(1) {
	case 0:
		goto L57
	case 1:
		goto L56
	case 2:
		goto L55
	case 3:
		goto L54
	default:
		v233 = int32(0)
		goto L53
	}
L17:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v186 = l1 + v185
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v187)
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
	if base.Ui32(v189) <= base.Ui32(int32(256)) {
		goto L46
	} else {
		goto L47
	}
L18:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v122 = l1 + v121
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
	v124 = v122 + v123
	if v123 == int32(0) {
		v154 = v124
		goto L33
	} else {
		goto L34
	}
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
	v78 = int32(0)
	if v77 == v78 {
		v102 = v78
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v68 + v69
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v72
	v259 = v46
	v262 = v49
	goto L9
L21:
	;
	if v102 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L22:
	;
	goto L21
L23:
	;
	v83 = l1 + v74
	v84 = int32(27393856)
	v85 = v77
	goto L24
L24:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == v90 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v102 = v89 - v90
	goto L22
L26:
	;
	v92 = int32(1)
	v97 = v85 - v92
	if v97 != 0 {
		v83 = v83 + v92
		v84 = v84 + v92
		v85 = v97
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	v102 = v78
	goto L22
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 2))))
	v109 = v107 + v108
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 19, 1))))
	v112 = v110 | v111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(0)
	v259 = v46
	v262 = v49
	goto L9
L31:
	;
	goto L32
L32:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v116 + v77
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v119
	v259 = v46
	v262 = v49
	goto L9
L33:
	;
	if v154 == v122 {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	v134 = v124
	goto L35
L35:
	;
	v142 = v134 - int32(1)
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v143 != int32(32) {
		v154 = v134
		goto L33
	} else {
		goto L37
	}
L36:
	;
	v154 = v142
	goto L33
L37:
	;
	if base.Ui32(v122) < base.Ui32(v142) {
		v134 = v142
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 2))))
	v164 = v162 + v163
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 19, 1))))
	v167 = v165 | v166
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v167)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(0)
	v259 = v46
	v262 = v49
	goto L9
L40:
	;
	goto L41
L41:
	;
	v171 = v154 - v122
	if base.Ui32(v123) <= base.Ui32(int32(255)) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v181 + v171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v171
	v259 = v180
	v262 = v49
	goto L9
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v171)
	v180 = v46 + int32(1)
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))) = uint16(v171)
	v180 = v46 + int32(2)
	goto L42
L46:
	;
	v198 = v187
	v199 = int32(1)
	goto L48
L47:
	;
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 2))))
	v195 = int32(base.Ui32(v193) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))) = uint8(v195)
	v198 = v193
	v199 = int32(2)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v198
	if v198 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 2))))
	v205 = v203 + v204
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 19, 1))))
	v208 = v206 | v207
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))) = uint8(v208)
	v259 = v46
	v262 = v49
	goto L9
L50:
	;
	goto L51
L51:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4))) = v210 + v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v198
	v259 = v46 + v199
	v262 = v49
	goto L9
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v235
	v238 = v49 + int32(4)
	if v235 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v235 = v233
	goto L52
L54:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v233 = v232
	goto L53
L55:
	;
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(2))), 0, 1))))
	v235 = v225 | v228<<(uint(int32(16))%32)
	goto L52
L56:
	;
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	v235 = v224
	goto L52
L57:
	;
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v235 = v223
	goto L52
L58:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
	v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 2))))
	v243 = v241 + v242
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 19, 1))))
	v246 = v244 | v245
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v246)
	v259 = v46
	v262 = v238
	goto L9
L59:
	;
	goto L60
L60:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4))) = v248 + v235
	if v217 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	base.MemoryCopy(m, v46, v219, v217)
	goto L63
L62:
	;
	goto L63
L63:
	;
	v259 = v46 + v217
	v262 = v238
	goto L9
L64:
	;
	goto L8
L65:
	;
	v295 = int32(1)
	goto L67
L66:
	;
	v295 = int32(3)
	goto L67
L67:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 872, 4)))
	if v297 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v298 = v295
	goto L70
L69:
	;
	v298 = int32(0)
	goto L70
L70:
	;
	v299 = v290 + v298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4))) = v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 868, 4)))
	v309 = v301 + (v302 + (v303 + (v304 + v288 + v299)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v309
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	v312 = v309 + v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 852, 4)))
	if base.Ui32(v314) < base.Ui32(v312) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v316 = v312
	goto L73
L72:
	;
	v316 = v314
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4))) = v316
	return
}
func F_check_date(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	v5 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v8 == int32(2) {
		v70 = v5
	} else {
		if l1 != 0 {
			if l2&int64(8388608) != int64(0) {
				v15 = int32(2)
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v16 == int32(0) {
					v62 = v15
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
					v70 = int32(1)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v19 == int32(0) {
						v62 = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
						v70 = int32(1)
					} else {
						v23 = int32(2)
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
						if v24 != 0 {
							v62 = v23
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
							v70 = int32(1)
						} else {
							if l2&int64(33554432) != int64(0) {
								v70 = v5
							} else {
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v29 == int32(0) {
									v70 = v5
								} else {
									v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(18548351))), 0, 1))))
									if base.Ui32(v32) <= base.Ui32(v35) {
										v70 = v5
									} else {
										if v29 != int32(2) {
											v62 = v23
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
											v70 = int32(1)
										} else {
											v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v39&int32(3) != 0 {
												v62 = v23
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
												v70 = int32(1)
											} else {
												v43 = base.I32_rem_u_s(v39, int32(100))
												if v43 == int32(0) {
													v47 = base.I32_rem_u_s(v39, int32(400))
													if v32 != int32(29) {
														v62 = v23
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
														v70 = int32(1)
													} else {
														if v39 == int32(0) {
															v62 = v23
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
															v70 = int32(1)
														} else {
															if v47 != 0 {
																v62 = v23
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
																v70 = int32(1)
															} else {
																v70 = v5
															}
														}
													}
												} else {
													if v32 != int32(29) {
														v62 = v23
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
														v70 = int32(1)
													} else {
														v70 = v5
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v23 = int32(2)
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
				if v24 != 0 {
					v62 = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
					v70 = int32(1)
				} else {
					if l2&int64(33554432) != int64(0) {
						v70 = v5
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v29 == int32(0) {
							v70 = v5
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(18548351))), 0, 1))))
							if base.Ui32(v32) <= base.Ui32(v35) {
								v70 = v5
							} else {
								if v29 != int32(2) {
									v62 = v23
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
									v70 = int32(1)
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v39&int32(3) != 0 {
										v62 = v23
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
										v70 = int32(1)
									} else {
										v43 = base.I32_rem_u_s(v39, int32(100))
										if v43 == int32(0) {
											v47 = base.I32_rem_u_s(v39, int32(400))
											if v32 != int32(29) {
												v62 = v23
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
												v70 = int32(1)
											} else {
												if v39 == int32(0) {
													v62 = v23
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
													v70 = int32(1)
												} else {
													if v47 != 0 {
														v62 = v23
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
														v70 = int32(1)
													} else {
														v70 = v5
													}
												}
											}
										} else {
											if v32 != int32(29) {
												v62 = v23
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
												v70 = int32(1)
											} else {
												v70 = v5
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			if l2&int64(16777216) == int64(0) {
				v70 = v5
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v62 = v58 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v62
				v70 = int32(1)
			}
		}
	}
	return v70
}
func F_check_datetime_range(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v3 = int32(1)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(int32(9999)) < base.Ui32(v4) {
		v30 = v3
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if base.Ui32(int32(12)) < base.Ui32(v7) {
			v30 = v3
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if base.Ui32(int32(31)) < base.Ui32(v10) {
				v30 = v3
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if base.Ui32(int32(59)) < base.Ui32(v13) {
					v30 = v3
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(int32(59)) < base.Ui32(v16) {
						v30 = v3
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if base.Ui32(int32(999999)) < base.Ui32(v19) {
							v30 = v3
						} else {
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v25 == int32(2) {
								v28 = int32(838)
							} else {
								v28 = int32(23)
							}
							v30 = base.B2i32(base.Ui32(v28) < base.Ui32(v22))
						}
					}
				}
			}
		}
	}
	return v30
}
func F_compile_class_binary_tight(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v236 int32
	_ = v236
	v7 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v20 != int32(-2142765056) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v50
	v59 = F_compile_class_juxtaposition(m, l0, v49, v13+int32(-4), v13+int32(-8), l4, l5)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v49 = l1
	v50 = v17
	goto L1
L3:
	;
	goto L4
L4:
	;
	v30 = l1
	v31 = v17
	goto L5
L5:
	;
	v36 = v30 ^ int32(1)
	v38 = v31 + int32(4)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v39 == int32(-2142765056) {
		v30 = v36
		v31 = v38
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v49 = v36
	v50 = v38
	goto L1
L7:
	;
	goto L6
L8:
	;
	m.G0 = v15 - int32(-64)
	return v236
L9:
	;
	return int32(0)
L10:
	;
	if v59 == int32(0) {
		v236 = v7
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v66 != int32(-2143027200) {
		v219 = v65
		goto L12
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v219
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v223
	v236 = int32(1)
	goto L8
L13:
	;
	if l1 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v71 = int32(2)
	goto L16
L15:
	;
	v71 = int32(1)
	goto L16
L16:
	;
	if l5 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v81 = v65
	goto L20
L18:
	;
	goto L19
L19:
	;
	v147 = v65
	goto L32
L20:
	;
	v85 = v81 + int32(4)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	if v86 != int32(-2142765056) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v116
	v127 = F_compile_class_juxtaposition(m, l0, v115, v13+int32(-4), v13+int32(-8), v13+int32(-52), l5)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L9
	} else {
		goto L29
	}
L23:
	;
	v115 = l1
	v116 = v85
	goto L22
L24:
	;
	goto L25
L25:
	;
	v96 = l1
	v97 = v85
	goto L26
L26:
	;
	v102 = v96 ^ int32(1)
	v104 = v97 + int32(4)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v105 == int32(-2142765056) {
		v96 = v102
		v97 = v104
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v115 = v102
	v116 = v104
	goto L22
L28:
	;
	goto L27
L29:
	;
	if v127 == int32(0) {
		v236 = v7
		goto L8
	} else {
		goto L30
	}
L30:
	;
	F_fold_binary(m, v71, l4, v13+int32(-52), l5)
	mBase = m.M
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v135 == int32(-2143027200) {
		v81 = v134
		goto L20
	} else {
		goto L31
	}
L31:
	;
	v219 = v134
	goto L12
L32:
	;
	v151 = v147 + int32(4)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	if v152 == int32(-2142765056) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v219 = v206
	goto L12
L34:
	;
	v162 = l1
	v163 = v151
	goto L37
L35:
	;
	v181 = l1
	v182 = v151
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v182
	v194 = F_compile_class_juxtaposition(m, l0, v181, v13+int32(-4), v13+int32(-8), v13+int32(-52), int32(0))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L9
	} else {
		goto L40
	}
L37:
	;
	v168 = v162 ^ int32(1)
	v170 = v163 + int32(4)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v171 == int32(-2142765056) {
		v162 = v168
		v163 = v170
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v181 = v168
	v182 = v170
	goto L36
L39:
	;
	goto L38
L40:
	;
	if v194 == int32(0) {
		v236 = v7
		goto L8
	} else {
		goto L41
	}
L41:
	;
	F_fold_binary(m, v71, l4, v13+int32(-52), int32(0))
	mBase = m.M
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v202 + v203
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	if v207 == int32(-2143027200) {
		v147 = v206
		goto L32
	} else {
		goto L42
	}
L42:
	;
	goto L33
}
func F_compressBound(m *base.Module, l0 int32) int32 {
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v14 = l0 + int32(base.Ui32(l0)>>(uint(int32(12))%32)) + int32(base.Ui32(l0)>>(uint(int32(14))%32)) + int32(base.Ui32(l0)>>(uint(int32(25))%32)) + int32(13)
	if base.Ui32(v14) < base.Ui32(l0) {
		v16 = int32(-1)
	} else {
		v16 = v14
	}
	return v16
}
