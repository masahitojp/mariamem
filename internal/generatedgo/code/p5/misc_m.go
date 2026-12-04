package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__myisam_log_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	v1 = l0
	v5 = l4
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999620, 0, 4)))
	if v14 == int32(1) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999616, 0, 4)))
		v30 = v18
	} else {
		v20 = m.G1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(368))), 0, 4)))
		if v23 == int32(0) {
			v28 = int64(0)
		} else {
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 8)))
			v28 = v27
		}
		v30 = base.I32_wrap_i64(v28)
	}
	v31 = m.G1
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(368))), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 1))) = uint8(v1)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 292, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 9, 1))) = uint8(v37)
	v39 = int32(8)
	v40 = int32(base.Ui32(v37) >> (uint(v39) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 1))) = uint8(v40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))) = uint8(v30)
	v44 = int32(base.Ui32(v30) >> (uint(v39) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v44)
	v47 = int32(base.Ui32(v30) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))) = uint8(v47)
	v50 = int32(base.Ui32(v30) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10, 1))) = uint8(v50)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))) = uint8(v5)
	v54 = int32(base.Ui32(v5) >> (uint(v39) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 1))) = uint8(v54)
	v57 = F___pthread_mutex_lock(m, int32(18968660))
	mBase = m.M
	v58 = int32(18544300)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
	v66 = F_my_write(m, v61, v11+int32(7), int32(9), int32(0))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		return
	} else {
		if l2 != 0 {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			v71 = F_my_write(m, v69, l2, l3, int32(0))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
				v76 = F___pthread_mutex_unlock(m, int32(18968660))
				mBase = m.M
				v77 = m.G1
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v35
				m.G0 = v11 + int32(16)
				return
			}
		} else {
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544300, 0, 4)))
			v76 = F___pthread_mutex_unlock(m, int32(18968660))
			mBase = m.M
			v77 = m.G1
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v35
			m.G0 = v11 + int32(16)
			return
		}
	}
}
func F_make_quick_table_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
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
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v127 int32
	_ = v127
	var v139 int32
	_ = v139
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v322 int32
	_ = v322
	var v334 int32
	_ = v334
	if l4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v241 = int32(2) << (uint(v40) % 32)
	if v241 <= int32(0) {
		goto L37
	} else {
		goto L38
	}
L2:
	;
	v23 = l1
	v25 = l3
	v26 = l4
	goto L5
L3:
	;
	v170 = l1
	v172 = l3
	goto L4
L4:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v172<<(uint(int32(1))%32))), 0, 2))) = uint16(v189)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v196 = v191
	v197 = v170
	goto L28
L5:
	;
	v40 = v26 - int32(1)
	v41 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
	if int32(0) <= v41 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v170 = v168
	v172 = v160
	goto L4
L7:
	;
	v160 = int32(1)<<(uint(v40)%32) | v25
	v161 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 2))))
	if v161 < int32(0) {
		goto L1
	} else {
		goto L25
	}
L8:
	;
	F_make_quick_table_2(m, l0, v23+v41<<(uint(int32(1))%32), l2, v25, v40, l5)
	mBase = m.M
	goto L7
L9:
	;
	goto L10
L10:
	;
	v49 = int32(2) << (uint(v40) % 32)
	if v49 <= int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v55 = v41 | (l5-v40)<<(uint(int32(8))%32)
	v57 = v25 << (uint(int32(1)) % 32)
	v58 = l0 + v57
	v60 = l0 + v49 + v57
	v61 = v57 + (l0 + int32(2))
	if base.Ui32(v61) < base.Ui32(v60) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v63 = v60
	goto L14
L13:
	;
	v63 = v61
	goto L14
L14:
	;
	v65 = v63 + (l0 ^ int32(-1)) - v57
	if base.Ui32(int32(14)) <= base.Ui32(v65) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v68 = int32(1)
	v71 = int32(base.Ui32(v65)>>(uint(v68)%32)) + v68
	v73 = v71 & int32(-8)
	v77, v77__h = base.Simd_p_i16x8_splat(v55)
	v84 = v58
	v86 = v73
	goto L18
L16:
	;
	v109 = v58
	goto L17
L17:
	;
	v127 = v109
	goto L22
L18:
	;
	base.Simd_p_v128_store(m, v84, int32(0), v77, v77__h)
	v100 = v86 - int32(8)
	if v100 != 0 {
		v84 = v84 + int32(16)
		v86 = v100
		goto L18
	} else {
		goto L20
	}
L19:
	;
	if v73 == v71 {
		goto L7
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v109 = v58 + v73<<(uint(v68)%32)
	goto L17
L22:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))) = uint16(v55)
	v139 = v127 + int32(2)
	if base.Ui32(v139) < base.Ui32(v58+v49) {
		v127 = v139
		goto L22
	} else {
		goto L24
	}
L23:
	;
	goto L7
L24:
	;
	goto L23
L25:
	;
	v168 = v23 + int32(2) + v161<<(uint(int32(1))%32)
	if v40 != 0 {
		v23 = v168
		v25 = v160
		v26 = v40
		goto L5
	} else {
		goto L26
	}
L26:
	;
	goto L6
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v217
	return
L28:
	;
	v202 = v196 + int32(2)
	v205 = l0 + v196<<(uint(int32(1))%32)
	v206 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	if int32(0) <= v206 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v196<<(uint(int32(1))%32)+int32(2))), 0, 2))) = uint16(v218)
	goto L27
L30:
	;
	v218 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2, 2))))
	if int32(0) <= v218 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v209 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 2))) = uint16(v209)
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	v215 = F_copy_decode_table_2(m, l0, v202, v197+v211<<(uint(int32(1))%32))
	mBase = m.M
	v217 = v215
	goto L30
L32:
	;
	goto L33
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 2))) = uint16(v206)
	v217 = v202
	goto L30
L34:
	;
	v221 = int32(2)
	v225 = v217 + (v196 ^ int32(-1))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v221)), 0, 2))) = uint16(v225)
	v228 = v197 + v221
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 2))))
	v196 = v217
	v197 = v228 + v229<<(uint(int32(1))%32)
	goto L28
L35:
	;
	goto L36
L36:
	;
	goto L29
L37:
	;
	return
L38:
	;
	v247 = v161 | (l5-v40)<<(uint(int32(8))%32)
	v249 = v160 << (uint(int32(1)) % 32)
	v250 = l0 + v249
	v254 = v250 + v241
	v256 = v250 + int32(2)
	if base.Ui32(v256) < base.Ui32(v254) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v258 = v254
	goto L41
L40:
	;
	v258 = v256
	goto L41
L41:
	;
	v260 = l0 ^ int32(-1) + v258 - v249
	if base.Ui32(int32(14)) <= base.Ui32(v260) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v263 = int32(1)
	v266 = int32(base.Ui32(v260)>>(uint(v263)%32)) + v263
	v268 = v266 & int32(-8)
	v272, v272__h = base.Simd_p_i16x8_splat(v247)
	v279 = v250
	v281 = v268
	goto L45
L43:
	;
	v304 = v250
	goto L44
L44:
	;
	v322 = v304
	goto L49
L45:
	;
	base.Simd_p_v128_store(m, v279, int32(0), v272, v272__h)
	v295 = v281 - int32(8)
	if v295 != 0 {
		v279 = v279 + int32(16)
		v281 = v295
		goto L45
	} else {
		goto L47
	}
L46:
	;
	if v266 == v268 {
		goto L37
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	v304 = v250 + v268<<(uint(v263)%32)
	goto L44
L49:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 2))) = uint16(v247)
	v334 = v322 + int32(2)
	if base.Ui32(v334) < base.Ui32(v241+v250) {
		v322 = v334
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L37
L51:
	;
	goto L50
}
func F_mdl_request_ptr_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = int32(28)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 20, 2))))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 2))))
	if base.Ui32(v9) < base.Ui32(v10) {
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
	v12 = v10
	goto L3
L3:
	;
	v13 = int32(0)
	if v12 == v13 {
		v37 = v13
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v37
L5:
	;
	goto L4
L6:
	;
	v18 = v3 + v4
	v19 = v6 + v4
	v20 = v12
	goto L7
L7:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v24 == v25 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v37 = v24 - v25
	goto L5
L9:
	;
	v27 = int32(1)
	v32 = v20 - v27
	if v32 != 0 {
		v18 = v18 + v27
		v19 = v19 + v27
		v20 = v32
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v37 = v13
	goto L5
}
func F_merge_many_buff_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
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
	var v75 int32
	_ = v75
	var __phi75 int32
	_ = __phi75
	var v77 int32
	_ = v77
	var __phi77 int32
	_ = __phi77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	v16 = m.G0
	v18 = v16 - int32(160)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v20) < base.Ui32(int32(31)) {
		v193 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(160)
	return v193
L2:
	;
	v23 = int32(1)
	v25 = F_my_b_flush_io_cache(m, l5, v23)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v25 != 0 {
		v193 = v23
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	if v33 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 84, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 100852, 4)))
	v64 = F_open_cached_file(m, v18, v58, int32(8724628), int32(524288), v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L13
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v58 = v37
	goto L6
L8:
	;
	goto L9
L9:
	;
	v39 = v29 + int32(40)
	v40 = F___pthread_mutex_lock(m, v39)
	mBase = m.M
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42<<(uint(int32(2))%32))), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	if v42 != v50 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v52 = v42 + int32(1)
	goto L12
L11:
	;
	v52 = int32(0)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v52
	v54 = F___pthread_mutex_unlock(m, v39)
	mBase = m.M
	v58 = v46
	goto L6
L13:
	;
	if v64 != 0 {
		v193 = v23
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v66) < base.Ui32(int32(31)) {
		v171 = v18
		goto L15
	} else {
		goto L16
	}
L15:
	;
	F_close_cached_file(m, v171)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L3
	} else {
		goto L40
	}
L16:
	;
	__phi75 = v18
	__phi77 = l5
	v75 = __phi75
	v77 = __phi77
	goto L17
L17:
	;
	v84 = int32(0)
	v88 = F_reinit_io_cache(m, v77, int32(1), int64(0), v84)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	v171 = v77
	goto L15
L19:
	;
	v93 = F_reinit_io_cache(m, v75, int32(2), int64(0), int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(int32(22)) <= base.Ui32(v95) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v105 = l3
	v108 = int32(22)
	v109 = l3
	goto L24
L22:
	;
	v137 = v84
	v138 = l3
	v140 = v95
	goto L23
L23:
	;
	v143 = int32(40)
	v149 = F_merge_buffers_1(m, l0, l1, v77, v75, l2, v138, l3+v137*v143, l3+v140*v143)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L3
	} else {
		goto L31
	}
L24:
	;
	v116 = F_merge_buffers_1(m, l0, l1, v77, v75, l2, v109, v105, v105+int32(560))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	v137 = v123 - int32(22)
	v138 = v121
	v140 = v124
	goto L23
L26:
	;
	if v116 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v171 = v75
	goto L15
L28:
	;
	goto L29
L29:
	;
	v121 = v109 + int32(40)
	v123 = v108 + int32(15)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v123) <= base.Ui32(v124) {
		v105 = v105 + int32(600)
		v108 = v123
		v109 = v121
		goto L24
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	if v149 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v171 = v75
	goto L15
L33:
	;
	goto L34
L34:
	;
	v152 = F_my_b_flush_io_cache(m, v75, int32(1))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L3
	} else {
		goto L35
	}
L35:
	;
	if v152 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v171 = v75
	goto L15
L37:
	;
	goto L38
L38:
	;
	v154 = int32(40)
	v158 = base.I32_div_s(v138+v154-l3, v154)
	v160 = v158 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v160
	if base.Ui32(int32(30)) < base.Ui32(v160) {
		__phi75 = v77
		__phi77 = v75
		v75 = __phi75
		v77 = __phi77
		goto L17
	} else {
		goto L39
	}
L39:
	;
	goto L18
L40:
	;
	if l5 == v171 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	base.MemoryCopy(m, l5, v18, int32(160))
	goto L43
L42:
	;
	goto L43
L43:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v193 = base.B2i32(base.Ui32(int32(30)) < base.Ui32(v184))
	goto L1
}
func F_myisamchk_init(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	v2 = int32(0)
	base.MemoryFill(m, l0, v2, int32(101632))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2864, 8))) = int64(1121501860592640)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 8))) = int64(1044480)
	v9 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v9
	v13 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100863, 1))) = uint8(v13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4))) = int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100844, 4))) = int32(335593472)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2872, 4))) = int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2840, 8))) = int64(134216704)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101624, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100832, 4))) = int32(1024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(9223372036854775807)
	return
}
func F_mysqld_get_one_option(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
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
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v461 int64
	_ = v461
	var v463 int32
	_ = v463
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v649 int32
	_ = v649
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v696 int32
	_ = v696
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v804 int32
	_ = v804
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v827 float64
	_ = v827
	var v830 float64
	_ = v830
	var v838 int32
	_ = v838
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v940 int32
	_ = v940
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v964 int64
	_ = v964
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1014 int32
	_ = v1014
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1084 int32
	_ = v1084
	var v1090 int32
	_ = v1090
	var v1095 int32
	_ = v1095
	var v1107 int32
	_ = v1107
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541968, 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(112)
	return v1107
L2:
	;
	v1107 = int32(0)
	goto L1
L3:
	;
	if l1 != v13 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	goto L5
L5:
	;
	if l1 == v13 {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = v22
	goto L5
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 4))) = l2
	v22 = int32(0)
	goto L6
L8:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v16 != 0 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = int32(2)
	goto L2
L11:
	;
	v22 = int32(1)
	goto L6
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	F_my_getopt_init_one_value(m, l0, v25, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v31 = int32(0)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v32 - int32(35) {
	case 0:
		goto L48
	default:
		v1107 = v31
		goto L1
	case 32:
		goto L42
	case 41:
		goto L39
	case 49:
		goto L35
	case 51:
		goto L37
	case 52:
		goto L36
	case 62:
		goto L44
	case 63:
		goto L43
	case 69:
		goto L41
	case 82:
		goto L40
	case 223:
		goto L38
	case 225:
		goto L32
	case 226:
		goto L25
	case 239:
		goto L30
	case 240:
		goto L29
	case 242:
		goto L26
	case 244:
		goto L47
	case 245:
		goto L19
	case 246:
		goto L33
	case 253:
		goto L31
	case 254:
		goto L21
	case 255:
		goto L20
	case 256:
		goto L22
	case 257:
		goto L18
	case 258:
		goto L17
	case 267:
		goto L28
	case 268:
		goto L24
	case 270:
		goto L27
	case 280:
		goto L46
	case 282:
		goto L34
	case 283:
		goto L45
	case 284:
		goto L23
	}
L15:
	;
	return int32(0)
L16:
	;
	goto L14
L17:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622148, 0, 4)))
	goto L364
L18:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18622148, 0, 4)))
	F__Z9free_listP6I_ListI8i_stringE(m, v1067)
	mBase = m.M
	v1069 = m.ExcPending
	if v1069 != 0 {
		goto L15
	} else {
		goto L362
	}
L19:
	;
	v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v972 == int32(0) {
		goto L338
	} else {
		goto L339
	}
L20:
	;
	if l1 != 0 {
		goto L333
	} else {
		goto L334
	}
L21:
	;
	if l1 != 0 {
		v1107 = v31
		goto L1
	} else {
		goto L332
	}
L22:
	;
	v957 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27414672, 0, 1))) = uint8(v957)
	v1107 = v31
	goto L1
L23:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541960, 0, 4)))
	if l1 != v947 {
		v1107 = v31
		goto L1
	} else {
		goto L330
	}
L24:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398008, 0, 4))) = v944
	v1107 = v31
	goto L1
L25:
	;
	v934 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397884, 0, 1))) = uint8(v934)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))) = uint8(v934)
	v940 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18547172, 0, 1))) = uint8(v940)
	v1107 = v31
	goto L1
L26:
	;
	v927 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407932, 0, 1))))
	if v927 == int32(0) {
		v1107 = v31
		goto L1
	} else {
		goto L329
	}
L27:
	;
	v920 = int32(27414668)
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414668, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414668, 0, 4))) = v922 | int32(512)
	v1107 = v31
	goto L1
L28:
	;
	v843 = int32(27414668)
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414668, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414668, 0, 4))) = v845 | int32(2050)
	v849 = int32(27397968)
	v850 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397968, 0, 4))) = v850
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v858 != 0 {
		goto L310
	} else {
		goto L311
	}
L29:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398392, 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27398384, 0, 8))) = base.F64_div(base.F64_convert_i32_u(v838), float64(86400))
	v1107 = v31
	goto L1
L30:
	;
	v827 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27398384, 0, 8)))
	v830 = float64(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398392, 0, 4))) = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(v827, float64(24)), v830), v830))
	v1107 = v31
	goto L1
L31:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400528, 0, 4)))
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 1))))
	if v512 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L32:
	;
	v480 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397791, 0, 1))) = uint8(v480)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541960, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397790, 0, 1))) = uint8(base.B2i32(l1 != v484))
	if l1 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L33:
	;
	v477 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27414665, 0, 1))) = uint8(v477)
	v1107 = v31
	goto L1
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(8589370)
	F__Z17sql_print_warningPKcz(m, int32(8626735), v10+int32(80))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L15
	} else {
		goto L181
	}
L35:
	;
	if l1 != 0 {
		goto L160
	} else {
		goto L161
	}
L36:
	;
	if l1 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L37:
	;
	if l1 == int32(0) {
		v1107 = v31
		goto L1
	} else {
		goto L116
	}
L38:
	;
	v259 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27414664, 0, 1))) = uint8(v259)
	v1107 = v31
	goto L1
L39:
	;
	goto L109
L40:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414660, 0, 4)))
	if v192 != 0 {
		goto L94
	} else {
		goto L95
	}
L41:
	;
	goto L86
L42:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407928, 0, 4)))
	if v155 != int32(18549328) {
		v1107 = v31
		goto L1
	} else {
		goto L83
	}
L43:
	;
	goto L76
L44:
	;
	v65 = int32(27402936)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27402936, 0, 8))) = int64(262144)
	v70 = int32(0)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v74 != 0 {
		goto L55
	} else {
		goto L56
	}
L45:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v58
	F__Z17sql_print_warningPKcz(m, int32(8834288), v10+int32(48))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L15
	} else {
		goto L53
	}
L46:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v51
	F__Z17sql_print_warningPKcz(m, int32(8860613), v10+int32(32))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L52
	}
L47:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v40
	F__Z17sql_print_warningPKcz(m, int32(8835997), v10+int32(16))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L15
	} else {
		goto L50
	}
L48:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v35
	F__Z17sql_print_warningPKcz(m, int32(8664918), v10)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L15
	} else {
		goto L49
	}
L49:
	;
	v1107 = v31
	goto L1
L50:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	F_my_getopt_init_one_value(m, l0, v47, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L15
	} else {
		goto L51
	}
L51:
	;
	v1107 = v31
	goto L1
L52:
	;
	v1107 = v31
	goto L1
L53:
	;
	v1107 = v31
	goto L1
L54:
	;
	v96 = int32(27403396)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403396, 0, 4))) = int32(3)
	v101 = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v105 != 0 {
		goto L65
	} else {
		goto L66
	}
L55:
	;
	v78 = v70
	goto L58
L56:
	;
	goto L57
L57:
	;
	goto L54
L58:
	;
	v81 = F_my_hash_element(m, int32(27473164), v78)
	mBase = m.M
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 36, 4)))
	if v65 == v82 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 100, 4))) = v70
	goto L62
L61:
	;
	goto L62
L62:
	;
	v87 = v78 + int32(1)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v87) < base.Ui32(v89) {
		v78 = v87
		goto L58
	} else {
		goto L63
	}
L63:
	;
	goto L59
L64:
	;
	v1107 = v31
	goto L1
L65:
	;
	v109 = v101
	goto L68
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v112 = F_my_hash_element(m, int32(27473164), v109)
	mBase = m.M
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4)))
	if v96 == v113 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 100, 4))) = v101
	goto L72
L71:
	;
	goto L72
L72:
	;
	v118 = v109 + int32(1)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v118) < base.Ui32(v120) {
		v109 = v118
		goto L68
	} else {
		goto L73
	}
L73:
	;
	goto L69
L74:
	;
	v1107 = v31
	goto L1
L75:
	;
	goto L74
L76:
	;
	v130 = int32(27398432)
	v131 = l1
	v132 = int32(511)
	goto L79
L78:
	;
	v148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v148)
	goto L75
L79:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v134)
	if v134 == int32(0) {
		goto L75
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	v138 = int32(1)
	v139 = v130 + v138
	v143 = v132 - v138
	if v143 != 0 {
		v130 = v139
		v131 = v131 + v138
		v132 = v143
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407928, 0, 4))) = int32(0)
	v1107 = v31
	goto L1
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547128, 0, 4))) = int32(27400544)
	v1107 = v31
	goto L1
L85:
	;
	goto L84
L86:
	;
	v164 = int32(27400544)
	v165 = l1
	v166 = int32(511)
	goto L89
L88:
	;
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))) = uint8(v182)
	goto L85
L89:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v168)
	if v168 == int32(0) {
		goto L85
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	v172 = int32(1)
	v173 = v164 + v172
	v177 = v166 - v172
	if v177 != 0 {
		v164 = v173
		v165 = v165 + v172
		v166 = v177
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = l1
	F__Z17sql_print_warningPKcz(m, int32(8937691), v10-int32(-64))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L15
	} else {
		goto L106
	}
L94:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	if v196 == int32(0) {
		v219 = v195
		v220 = v196
		goto L98
	} else {
		goto L99
	}
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414660, 0, 4))) = l1
	v1107 = v31
	goto L1
L97:
	;
	if v220-v219 != 0 {
		goto L93
	} else {
		goto L105
	}
L98:
	;
	goto L97
L99:
	;
	if v195 != v196 {
		v219 = v195
		v220 = v196
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v200 = int32(1)
	v204 = v192 + v200
	v205 = l1 + v200
	goto L101
L101:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	if v209 == int32(0) {
		v219 = v208
		v220 = v209
		goto L98
	} else {
		goto L103
	}
L102:
	;
	v219 = v208
	v220 = v209
	goto L98
L103:
	;
	v212 = int32(1)
	if v208 == v209 {
		v204 = v204 + v212
		v205 = v205 + v212
		goto L101
	} else {
		goto L104
	}
L104:
	;
	goto L102
L105:
	;
	goto L96
L106:
	;
	goto L2
L107:
	;
	v1107 = v31
	goto L1
L108:
	;
	goto L107
L109:
	;
	v234 = int32(27401056)
	v235 = l1
	v236 = int32(511)
	goto L112
L111:
	;
	v252 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v252)
	goto L108
L112:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))) = uint8(v238)
	if v238 == int32(0) {
		goto L108
	} else {
		goto L114
	}
L113:
	;
	goto L111
L114:
	;
	v242 = int32(1)
	v243 = v234 + v242
	v247 = v236 - v242
	if v247 != 0 {
		v234 = v243
		v235 = v235 + v242
		v236 = v247
		goto L112
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	goto L119
L117:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v292 = int32(0)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v297 != 0 {
		goto L127
	} else {
		goto L128
	}
L118:
	;
	goto L117
L119:
	;
	v266 = int32(27402688)
	v267 = l1
	v268 = int32(59)
	goto L122
L121:
	;
	v284 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))) = uint8(v284)
	goto L118
L122:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v270)
	if v270 == int32(0) {
		goto L118
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	v274 = int32(1)
	v275 = v266 + v274
	v279 = v268 - v274
	if v279 != 0 {
		v266 = v275
		v267 = v267 + v274
		v268 = v279
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v1107 = v31
	goto L1
L127:
	;
	v301 = v292
	goto L130
L128:
	;
	goto L129
L129:
	;
	goto L126
L130:
	;
	v304 = F_my_hash_element(m, int32(27473164), v301)
	mBase = m.M
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 36, 4)))
	if int32(27402748) == v305 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L129
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 96, 4))) = base.B2i32(v291 == v292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 100, 4))) = l2
	goto L134
L133:
	;
	goto L134
L134:
	;
	v310 = v301 + int32(1)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v310) < base.Ui32(v312) {
		v301 = v310
		goto L130
	} else {
		goto L135
	}
L135:
	;
	goto L131
L136:
	;
	v321 = int32(27403360)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4))) = v323 + int32(1)
	v1107 = v31
	goto L1
L137:
	;
	goto L138
L138:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541960, 0, 4)))
	if v328 == l1 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4))) = int32(0)
	v1107 = v31
	goto L1
L140:
	;
	goto L141
L141:
	;
	v338 = l1
	goto L143
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4))) = v394
	v1107 = v31
	goto L1
L143:
	;
	v343 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v347 = v338 + int32(1)
	v349 = v343 & int32(255)
	if v349 == int32(32) {
		v338 = v347
		goto L143
	} else {
		goto L145
	}
L144:
	;
	v354 = int32(1)
	switch v349 - int32(43) {
	case 0:
		v360 = v354
		goto L148
	default:
		goto L150
	case 2:
		goto L149
	}
L145:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v343-int32(14)) {
		v338 = v347
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	v365 = int32(0)
	v367 = v363 - int32(48)
	if base.Ui32(v367) <= base.Ui32(int32(9)) {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	v361 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	v362 = v347
	v363 = v361
	v364 = v360
	goto L147
L149:
	;
	v360 = int32(0)
	goto L148
L150:
	;
	v362 = v347 - int32(1)
	v363 = v343
	v364 = v354
	goto L147
L151:
	;
	v372 = v362 + int32(1)
	v373 = v367
	v374 = v365
	goto L154
L152:
	;
	v389 = v365
	goto L153
L153:
	;
	if v364 != 0 {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	v377 = int32(10)
	v379 = v374*v377 - v373
	v380 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v384 = v380 - int32(48)
	if base.Ui32(v384) < base.Ui32(v377) {
		v372 = v372 + int32(1)
		v373 = v384
		v374 = v379
		goto L154
	} else {
		goto L156
	}
L155:
	;
	v389 = v379
	goto L153
L156:
	;
	goto L155
L157:
	;
	v394 = int32(0) - v389
	goto L159
L158:
	;
	v394 = v389
	goto L159
L159:
	;
	goto L142
L160:
	;
	v400 = l1
	goto L164
L161:
	;
	v461 = int64(0)
	goto L162
L162:
	;
	v463 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397837, 0, 1))) = uint8(v463)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27398120, 0, 8))) = v461
	v1107 = v31
	goto L1
L163:
	;
	v461 = base.I64_extend_i32_u(v456 & int32(-9))
	goto L162
L164:
	;
	v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	v409 = v400 + int32(1)
	v411 = v405 & int32(255)
	if v411 == int32(32) {
		v400 = v409
		goto L164
	} else {
		goto L166
	}
L165:
	;
	v416 = int32(1)
	switch v411 - int32(43) {
	case 0:
		v422 = v416
		goto L169
	default:
		goto L171
	case 2:
		goto L170
	}
L166:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v405-int32(14)) {
		v400 = v409
		goto L164
	} else {
		goto L167
	}
L167:
	;
	goto L165
L168:
	;
	v427 = int32(0)
	v429 = v425 - int32(48)
	if base.Ui32(v429) <= base.Ui32(int32(9)) {
		goto L172
	} else {
		goto L173
	}
L169:
	;
	v423 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
	v424 = v409
	v425 = v423
	v426 = v422
	goto L168
L170:
	;
	v422 = int32(0)
	goto L169
L171:
	;
	v424 = v409 - int32(1)
	v425 = v405
	v426 = v416
	goto L168
L172:
	;
	v434 = v424 + int32(1)
	v435 = v429
	v436 = v427
	goto L175
L173:
	;
	v451 = v427
	goto L174
L174:
	;
	if v426 != 0 {
		goto L178
	} else {
		goto L179
	}
L175:
	;
	v439 = int32(10)
	v441 = v436*v439 - v435
	v442 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
	v446 = v442 - int32(48)
	if base.Ui32(v446) < base.Ui32(v439) {
		v434 = v434 + int32(1)
		v435 = v446
		v436 = v441
		goto L175
	} else {
		goto L177
	}
L176:
	;
	v451 = v441
	goto L174
L177:
	;
	goto L176
L178:
	;
	v456 = int32(0) - v451
	goto L180
L179:
	;
	v456 = v451
	goto L180
L180:
	;
	goto L163
L181:
	;
	v1107 = v31
	goto L1
L182:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27414667, 0, 1))) = uint8(v506)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27414666, 0, 1))) = uint8(v505)
	v1107 = v31
	goto L1
L183:
	;
	v490 = int32(0)
	v505 = v490
	v506 = v490
	goto L182
L184:
	;
	goto L185
L185:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v493 = int32(0)
	v495 = int32(47)
	v496 = F___strchrnul(m, l1, v495)
	mBase = m.M
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))))
	if v498 == v495 {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v505 = base.B2i32(v492 != v493)
	v506 = base.B2i32(v502 != int32(0))
	goto L182
L187:
	;
	v502 = v496
	goto L189
L188:
	;
	v502 = v493
	goto L189
L189:
	;
	goto L186
L190:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402124, 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541960, 0, 4)))
	if v562 != v564 {
		goto L216
	} else {
		goto L217
	}
L191:
	;
	F__Z15sql_print_errorPKcz(m, int32(8849168), int32(0))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L15
	} else {
		goto L215
	}
L192:
	;
	v515 = int32(46)
	v516 = F___strchrnul(m, v511, v515)
	mBase = m.M
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
	if v518 == v515 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	if v522 != 0 {
		goto L191
	} else {
		goto L197
	}
L194:
	;
	v522 = v516
	goto L196
L195:
	;
	v522 = int32(0)
	goto L196
L196:
	;
	goto L193
L197:
	;
	v525 = int32(8863664)
	if v511 == int32(0) {
		v553 = v525
		goto L199
	} else {
		goto L200
	}
L198:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 1))))
	if v555 != 0 {
		goto L190
	} else {
		goto L214
	}
L199:
	;
	goto L198
L200:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 1))))
	if v528 == int32(0) {
		v553 = v525
		goto L199
	} else {
		goto L201
	}
L201:
	;
	if v528 == int32(47) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	v553 = v549
	goto L199
L203:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 1, 1))))
	if v533 == int32(0) {
		v549 = v511
		goto L202
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	v538 = v511
	v539 = v511 + int32(1)
	v540 = v528
	goto L207
L206:
	;
	goto L205
L207:
	;
	if v540 == int32(47) {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 1))))
	v538 = v545
	v539 = v539 + int32(1)
	v540 = v546
	goto L207
L210:
	;
	v545 = v539
	goto L209
L211:
	;
	if v540 == int32(92) {
		goto L210
	} else {
		goto L212
	}
L212:
	;
	if v540 != 0 {
		v545 = v538
		goto L209
	} else {
		goto L213
	}
L213:
	;
	v549 = v538
	goto L202
L214:
	;
	goto L191
L215:
	;
	v1107 = int32(1)
	goto L1
L216:
	;
	v566 = int32(27402124)
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400528, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402124, 0, 4))) = v568
	v572 = int32(0)
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v576 != 0 {
		goto L220
	} else {
		goto L221
	}
L217:
	;
	goto L218
L218:
	;
	F__Z21make_default_log_namePPcPKcb(m, int32(27407256), int32(8596553), int32(0))
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L15
	} else {
		goto L229
	}
L219:
	;
	goto L218
L220:
	;
	v580 = v572
	goto L223
L221:
	;
	goto L222
L222:
	;
	goto L219
L223:
	;
	v583 = F_my_hash_element(m, int32(27473164), v580)
	mBase = m.M
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 36, 4)))
	if v566 == v584 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	goto L222
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 100, 4))) = v572
	goto L227
L226:
	;
	goto L227
L227:
	;
	v589 = v580 + int32(1)
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v589) < base.Ui32(v591) {
		v580 = v589
		goto L223
	} else {
		goto L228
	}
L228:
	;
	goto L224
L229:
	;
	F__Z21make_default_log_namePPcPKcb(m, int32(27407260), int32(8596518), int32(0))
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L15
	} else {
		goto L230
	}
L230:
	;
	v608 = int32(1)
	F__Z21make_default_log_namePPcPKcb(m, int32(27407264), int32(8565185), v608)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L15
	} else {
		goto L231
	}
L231:
	;
	F__Z21make_default_log_namePPcPKcb(m, int32(27407268), int32(8419791), int32(1))
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L15
	} else {
		goto L232
	}
L232:
	;
	v621 = int32(0)
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v625 != 0 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	v649 = int32(0)
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v653 != 0 {
		goto L244
	} else {
		goto L245
	}
L234:
	;
	v629 = v621
	goto L237
L235:
	;
	goto L236
L236:
	;
	goto L233
L237:
	;
	v632 = F_my_hash_element(m, int32(27473164), v629)
	mBase = m.M
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 36, 4)))
	if int32(27407256) == v633 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	goto L236
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 100, 4))) = v621
	goto L241
L240:
	;
	goto L241
L241:
	;
	v638 = v629 + int32(1)
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v638) < base.Ui32(v640) {
		v629 = v638
		goto L237
	} else {
		goto L242
	}
L242:
	;
	goto L238
L243:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407256, 0, 4)))
	if v676 == int32(0) {
		v1107 = v608
		goto L1
	} else {
		goto L253
	}
L244:
	;
	v657 = v649
	goto L247
L245:
	;
	goto L246
L246:
	;
	goto L243
L247:
	;
	v660 = F_my_hash_element(m, int32(27473164), v657)
	mBase = m.M
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 36, 4)))
	if int32(27407260) == v661 {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	goto L246
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 100, 4))) = v649
	goto L251
L250:
	;
	goto L251
L251:
	;
	v666 = v657 + int32(1)
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v666) < base.Ui32(v668) {
		v657 = v666
		goto L247
	} else {
		goto L252
	}
L252:
	;
	goto L248
L253:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407260, 0, 4)))
	if v680 == int32(0) {
		v1107 = v608
		goto L1
	} else {
		goto L254
	}
L254:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407264, 0, 4)))
	if v684 == int32(0) {
		v1107 = v608
		goto L1
	} else {
		goto L255
	}
L255:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407268, 0, 4)))
	if v688 == int32(0) {
		v1107 = v608
		goto L1
	} else {
		goto L256
	}
L256:
	;
	v691 = int32(0)
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v696 == v691 {
		v714 = v691
		goto L259
	} else {
		goto L260
	}
L257:
	;
	v718 = int32(27407280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407280, 0, 4))) = int32(27398944)
	v723 = int32(0)
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v727 != 0 {
		goto L268
	} else {
		goto L269
	}
L258:
	;
	switch v714 - int32(2) {
	case 0, 2:
		goto L257
	default:
		v1107 = v691
		goto L1
	}
L259:
	;
	goto L258
L260:
	;
	v701 = v691
	goto L261
L261:
	;
	v703 = F_my_hash_element(m, int32(27473164), v701)
	mBase = m.M
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 36, 4)))
	if int32(27407280) != v704 {
		goto L263
	} else {
		goto L264
	}
L262:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 96, 4)))
	v714 = v712
	goto L259
L263:
	;
	v708 = v701 + int32(1)
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v708) < base.Ui32(v710) {
		v701 = v708
		goto L261
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	goto L262
L266:
	;
	v714 = int32(0)
	goto L259
L267:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400528, 0, 4)))
	v754 = int32(8863664)
	if v751 == int32(0) {
		v782 = v754
		goto L278
	} else {
		goto L279
	}
L268:
	;
	v731 = v723
	goto L271
L269:
	;
	goto L270
L270:
	;
	goto L267
L271:
	;
	v734 = F_my_hash_element(m, int32(27473164), v731)
	mBase = m.M
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 36, 4)))
	if v718 == v735 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	goto L270
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 100, 4))) = v723
	goto L275
L274:
	;
	goto L275
L275:
	;
	v740 = v731 + int32(1)
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v740) < base.Ui32(v742) {
		v731 = v740
		goto L271
	} else {
		goto L276
	}
L276:
	;
	goto L272
L277:
	;
	goto L295
L278:
	;
	goto L277
L279:
	;
	v757 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 1))))
	if v757 == int32(0) {
		v782 = v754
		goto L278
	} else {
		goto L280
	}
L280:
	;
	if v757 == int32(47) {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	v782 = v778
	goto L278
L282:
	;
	v762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 1, 1))))
	if v762 == int32(0) {
		v778 = v751
		goto L281
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	v767 = v751
	v768 = v751 + int32(1)
	v769 = v757
	goto L286
L285:
	;
	goto L284
L286:
	;
	if v769 == int32(47) {
		goto L289
	} else {
		goto L290
	}
L288:
	;
	v775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 0, 1))))
	v767 = v774
	v768 = v768 + int32(1)
	v769 = v775
	goto L286
L289:
	;
	v774 = v768
	goto L288
L290:
	;
	if v769 == int32(92) {
		goto L289
	} else {
		goto L291
	}
L291:
	;
	if v769 != 0 {
		v774 = v767
		goto L288
	} else {
		goto L292
	}
L292:
	;
	v778 = v767
	goto L281
L293:
	;
	v810 = int32(27398944)
	v813 = F_strrchr(m, v810, int32(47))
	mBase = m.M
	if v813 != 0 {
		goto L303
	} else {
		goto L304
	}
L294:
	;
	goto L293
L295:
	;
	v786 = int32(27398944)
	v787 = v782
	v788 = int32(507)
	goto L298
L297:
	;
	v804 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 1))) = uint8(v804)
	goto L294
L298:
	;
	v790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 1))) = uint8(v790)
	if v790 == int32(0) {
		goto L294
	} else {
		goto L300
	}
L299:
	;
	goto L297
L300:
	;
	v794 = int32(1)
	v795 = v786 + v794
	v799 = v788 - v794
	if v799 != 0 {
		v786 = v795
		v787 = v787 + v794
		v788 = v799
		goto L298
	} else {
		goto L301
	}
L301:
	;
	goto L299
L302:
	;
	v820 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8665990, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 4, 1))) = uint8(v820)
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8665986, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 4))) = v823
	v1107 = v691
	goto L1
L303:
	;
	v814 = v813
	goto L305
L304:
	;
	v814 = v810
	goto L305
L305:
	;
	v816 = F_strchr(m, v814, int32(46))
	mBase = m.M
	if v816 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v818 = v816
	goto L308
L307:
	;
	v817 = F_strend(m, v814)
	mBase = m.M
	v818 = v817
	goto L308
L308:
	;
	goto L302
L309:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999872, 0, 8))) = int64(1)
	v883 = int32(27398128)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27398128, 0, 8))) = int64(0)
	v886 = int32(27397956)
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397956, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397956, 0, 4))) = v888 & int32(-9)
	v894 = int32(0)
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if v898 != 0 {
		goto L320
	} else {
		goto L321
	}
L310:
	;
	v862 = v850
	goto L313
L311:
	;
	goto L312
L312:
	;
	goto L309
L313:
	;
	v865 = F_my_hash_element(m, int32(27473164), v862)
	mBase = m.M
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 36, 4)))
	if v849 == v866 {
		goto L315
	} else {
		goto L316
	}
L314:
	;
	goto L312
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 100, 4))) = v850
	goto L317
L316:
	;
	goto L317
L317:
	;
	v871 = v862 + int32(1)
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v871) < base.Ui32(v873) {
		v862 = v871
		goto L313
	} else {
		goto L318
	}
L318:
	;
	goto L314
L319:
	;
	v1107 = v31
	goto L1
L320:
	;
	v902 = v894
	goto L323
L321:
	;
	goto L322
L322:
	;
	goto L319
L323:
	;
	v905 = F_my_hash_element(m, int32(27473164), v902)
	mBase = m.M
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 36, 4)))
	if v883 == v906 {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	goto L322
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 100, 4))) = v894
	goto L327
L326:
	;
	goto L327
L327:
	;
	v911 = v902 + int32(1)
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473176, 0, 4)))
	if base.Ui32(v911) < base.Ui32(v913) {
		v902 = v911
		goto L323
	} else {
		goto L328
	}
L328:
	;
	goto L324
L329:
	;
	v931 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397833, 0, 1))) = uint8(v931)
	v1107 = v31
	goto L1
L330:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397920, 0, 4)))
	F_my_free(m, v950)
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L15
	} else {
		goto L331
	}
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397920, 0, 4))) = int32(0)
	v1107 = v31
	goto L1
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402124, 0, 4))) = int32(8953159)
	v1107 = v31
	goto L1
L333:
	;
	v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v962 != 0 {
		v1107 = v31
		goto L1
	} else {
		goto L336
	}
L334:
	;
	goto L335
L335:
	;
	v964 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27402976, 0, 8))) = v964 | int64(64)
	F__Z17sql_print_warningPKcz(m, int32(8761900), int32(0))
	mBase = m.M
	v971 = m.ExcPending
	if v971 != 0 {
		goto L15
	} else {
		goto L337
	}
L336:
	;
	goto L335
L337:
	;
	v1107 = v31
	goto L1
L338:
	;
	goto L341
L339:
	;
	goto L340
L340:
	;
	v1002 = m.G0
	v1004 = v1002 - int32(32)
	m.G0 = v1004
	v1006 = int32(1)
	v1007 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(v1007-int32(512)) < base.Ui32(int32(-511)) {
		v1051 = v1006
		goto L352
	} else {
		goto L353
	}
L341:
	;
	v982 = int32(27479428)
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479428, 4, 4)))
	if v984 == int32(0) {
		goto L344
	} else {
		goto L345
	}
L342:
	;
	v1107 = v31
	goto L1
L343:
	;
	if v996 != 0 {
		goto L347
	} else {
		goto L348
	}
L344:
	;
	v996 = int32(0)
	goto L343
L345:
	;
	goto L346
L346:
	;
	v989 = v984 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479428, 4, 4))) = v989
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479428, 0, 4)))
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27479428, 16, 4)))
	v996 = v991 + v992*v989
	goto L343
L347:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 0, 4)))
	if v997 == int32(0) {
		goto L341
	} else {
		goto L350
	}
L348:
	;
	goto L349
L349:
	;
	goto L342
L350:
	;
	F_my_free(m, v997)
	mBase = m.M
	v1001 = m.ExcPending
	if v1001 != 0 {
		goto L15
	} else {
		goto L351
	}
L351:
	;
	goto L341
L352:
	;
	m.G0 = v1004 + int32(32)
	if v1051 == int32(0) {
		v1107 = v31
		goto L1
	} else {
		goto L360
	}
L353:
	;
	v1014 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004+int32(16))), 0, 4))) = v1014
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 4, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 12, 4))) = v1007 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 4))) = v1004 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 8, 4))) = v1004 + int32(24)
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414836, 0, 4)))
	v1030 = F_my_multi_malloc(m, v1014, v1004)
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L15
	} else {
		goto L354
	}
L354:
	;
	if v1030 == int32(0) {
		v1051 = v1006
		goto L352
	} else {
		goto L355
	}
L355:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 28, 4)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 0, 4))) = v1035
	if v1007 != 0 {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	base.MemoryCopy(m, v1035, l1, v1007)
	goto L358
L357:
	;
	goto L358
L358:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 24, 4)))
	v1040 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038+v1007)), 0, 1))) = uint8(v1040)
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 4, 4))) = v1007
	v1047 = F_insert_dynamic(m, int32(27479428), v1004+int32(28))
	mBase = m.M
	v1048 = m.ExcPending
	if v1048 != 0 {
		goto L15
	} else {
		goto L359
	}
L359:
	;
	v1051 = base.B2i32(v1047 != int32(0))
	goto L352
L360:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(512)
	F__Z15sql_print_errorPKcz(m, int32(8505080), v10+int32(96))
	mBase = m.M
	v1064 = m.ExcPending
	if v1064 != 0 {
		goto L15
	} else {
		goto L361
	}
L361:
	;
	v1107 = int32(1)
	goto L1
L362:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541960, 0, 4)))
	if l1 == v1071 {
		v1107 = v31
		goto L1
	} else {
		goto L363
	}
L363:
	;
	goto L17
L364:
	;
	v1077 = F_my_malloc(m, int32(16), int32(4120))
	mBase = m.M
	v1078 = m.ExcPending
	if v1078 != 0 {
		goto L366
	} else {
		goto L367
	}
L365:
	;
	if v1077 != 0 {
		goto L369
	} else {
		goto L370
	}
L366:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v1084 = m.ExcPending
	if v1084 != 0 {
		goto L15
	} else {
		goto L368
	}
L367:
	;
	goto L365
L368:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L369:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 0, 4))) = int32(16010288)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 4, 8))) = int64(0)
	goto L371
L370:
	;
	goto L371
L371:
	;
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 4))) = v1077
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 8, 4))) = v1074 + int32(4)
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 4, 4))) = v1095
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 8, 4))) = v1077 + int32(8)
	goto L2
}
