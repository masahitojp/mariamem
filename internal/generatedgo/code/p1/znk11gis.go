package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Gis_polygon10get_pointsERNSt3__26vectorINS0_4pairIddEENS0_9allocatorIS3_EEEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v69 float64
	_ = v69
	var v70 float64
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = v14 + int32(4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v17) < base.Ui32(v16) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v30 = v16
	v31 = v21 - int32(1)
	goto L7
L7:
	;
	v41 = int32(0)
	v43 = v30 + int32(4)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v44) < base.Ui32(v43) {
		v144 = v41
		goto L13
	} else {
		goto L14
	}
L8:
	;
	return v172
L9:
	;
	goto L8
L10:
	;
	v172 = base.B2i32(v170 == int32(0))
	if v170 == int32(0) {
		goto L9
	} else {
		goto L44
	}
L11:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L31
	} else {
		goto L43
	}
L12:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L31
	} else {
		goto L42
	}
L13:
	;
	v170 = v144
	goto L10
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v44-v43)>>(uint(int32(4))%32))) < base.Ui32(v46) {
		v144 = v41
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v46 == int32(0) {
		v170 = v43
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v56 = v53
	v58 = v43
	v63 = v46
	goto L17
L17:
	;
	v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(8))), 0, 8)))
	v70 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v56) < base.Ui32(v71) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v144 = v137
	goto L13
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v129
	v137 = v58 + int32(16)
	v139 = v63 - int32(1)
	if v139 != 0 {
		v56 = v129
		v58 = v137
		v63 = v139
		goto L17
	} else {
		goto L41
	}
L20:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 8))) = v69
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v70
	v129 = v56 + int32(16)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v78 = v56 - v77
	v80 = v78 >> (uint(int32(4)) % 32)
	v82 = v80 + int32(1)
	if base.Ui32(int32(268435456)) <= base.Ui32(v82) {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	v86 = v71 - v77
	v88 = v86 >> (uint(int32(3)) % 32)
	if base.Ui32(v82) < base.Ui32(v88) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v90 = v88
	goto L26
L25:
	;
	v90 = v82
	goto L26
L26:
	;
	if base.Ui32(int32(2147483632)) <= base.Ui32(v86) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v93 = int32(268435455)
	goto L29
L28:
	;
	v93 = v90
	goto L29
L29:
	;
	if base.Ui32(int32(268435456)) <= base.Ui32(v93) {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v97 = v93 << (uint(int32(4)) % 32)
	v98 = F__Znwm(m, v97)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return int32(0)
L32:
	;
	v102 = v98 + v78
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 8))) = v69
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v70
	v107 = v102 - v80<<(uint(int32(4))%32)
	if v78 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	base.MemoryCopy(m, v107, v77, v78)
	goto L35
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v98 + v97
	v112 = v102 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107
	if v77 == int32(0) {
		v129 = v112
		goto L19
	} else {
		goto L36
	}
L36:
	;
	if v77 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v129 = v112
	goto L19
L38:
	;
	F_dlfree(m, v77)
	mBase = m.M
	goto L37
L39:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v120 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v124 = F_malloc_usable_size(m, v77)
	mBase = m.M
	v127 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v124))
	goto L38
L41:
	;
	goto L18
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	if v31 != 0 {
		v30 = v170
		v31 = v31 - int32(1)
		goto L7
	} else {
		goto L45
	}
L45:
	;
	goto L9
}
func F__ZNK11Gis_polygon13exterior_ringEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	v7 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = v8 + int32(8)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v11) < base.Ui32(v10) {
		v71 = v7
		return v71
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		if base.Ui32(int32(base.Ui32(v11-v10)>>(uint(int32(4))%32))) < base.Ui32(v13) {
			v71 = v7
			return v71
		} else {
			v18 = int32(4)
			v21 = v13 << (uint(v18) % 32)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v23 = v21 + v22
			v26 = F__ZN13Binary_string11realloc_rawEm(m, l1+v18, v23+int32(10))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				if v26 != 0 {
					v71 = v7
				} else {
					v30 = int32(0)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+(v23+int32(9)))), 0, 1))) = uint8(v30)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v38 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v37 + v38
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v41)), 0, 1))) = uint8(v38)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v46)), 0, 4))) = int32(2)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v51 = int32(4)
					v52 = v50 + v51
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v52
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v52)), 0, 4))) = v13
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v59 = v57 + v51
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v59
					if v21 != 0 {
						if v21 != 0 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							base.MemoryCopy(m, v61+v59, v10, v21)
						} else {
						}
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v65 = v64
					} else {
						v65 = v59
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v65 + v21
					v71 = v30
				}
				return v71
			}
		}
	}
}
func F__ZNK11Gis_polygon14make_clockwiseEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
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
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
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
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	v3 = int32(0)
	v8, v8__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(80)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = int32(18519724)
	v18 = int32(60)
	base.Simd_p_v128_store(m, v13, v18, v8, v8__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 2))) = uint16(v3)
	v23 = v13 + v18
	v25 = F__ZN13Binary_string10real_allocEm(m, v23, v3)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L4
L3:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 1))))
	if v314 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
	v32 = F__ZN13Binary_string11realloc_rawEm(m, v23, v29+int32(10))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v285 = int32(m.ExcTag)
	v286 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 1))))
	if v289 == int32(1) {
		goto L62
	} else {
		goto L63
	}
L7:
	;
	v34 = int32(1)
	if v32 != 0 {
		v307 = v34
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v29+int32(9))), 0, 1))) = uint8(v39)
	v42 = l1 + int32(4)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v46 = F__ZN13Binary_string11realloc_rawEm(m, v42, v43+int32(10))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v46 != 0 {
		v307 = v34
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v43+int32(9))), 0, 1))) = uint8(v52)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 76, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, l0, v13+int32(52))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v58 != 0 {
		v307 = v34
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 96, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32) int32)(m, l0, v13+int32(56))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v64 != 0 {
		v307 = v34
		goto L3
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v68 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))) = uint8(v68)
	v73 = F__ZN6String6appendEPKcm(m, l1, v13+int32(8), v68)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v76)), 0, 4))) = int32(3)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v81 = int32(4)
	v82 = v80 + v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v82)), 0, 4))) = v86 + int32(1)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v90 + v81
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v95 = int32(5)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
	v100 = F__ZN6String6appendEPKcm(m, l1, v94+v95, v97-v95)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	v103 = v13 + int32(12)
	v111 = int32(1)
	goto L17
L17:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
	if base.Ui32(v115) < base.Ui32(v111) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v111 = v111 + int32(1)
	goto L17
L20:
	;
	v307 = base.B2i32(base.Ui32(v111) <= base.Ui32(v115))
	goto L3
L21:
	;
	v117 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v117
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v122 + int32(4)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 108, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int32, int32) int32)(m, l0, v111, v13+int32(56))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	if v130 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
	if base.Ui32(v132) < base.Ui32(int32(9)) {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 5, 4)))
	if base.Ui32(v136-int32(8)) < base.Ui32(int32(-7)) {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136<<(uint(int32(2))%32))), 18559024, 4)))
	if v143 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 20, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, v13+int32(40))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	if v149 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4))) = v135 + v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4))) = v135 + int32(9)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 120, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32, int32) int32)(m, v149, v13+int32(36))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	if v162 != 0 {
		goto L20
	} else {
		goto L30
	}
L30:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	if v164 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	v166 = int32(9)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
	v171 = F__ZN6String6appendEPKcm(m, l1, v165+v166, v168-v166)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L6
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 80, 4)))
	v177 = m.T0[v176].(func(*base.Module, int32, int32) int32)(m, v149, v13+int32(32))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L6
	} else {
		goto L35
	}
L34:
	;
	goto L19
L35:
	;
	if v177 != 0 {
		goto L20
	} else {
		goto L36
	}
L36:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v180)), 0, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v184 + int32(4)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	v192 = v188
	goto L37
L37:
	;
	if v192 == int32(0) {
		goto L19
	} else {
		goto L39
	}
L39:
	;
	v201 = int32(0)
	base.Simd_p_v128_store(m, v103, v201, v8, v8__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 2))) = uint16(v201)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(18519724)
	v208 = F__ZN13Binary_string10real_allocEm(m, v103, v201)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	goto L41
L41:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 104, 4)))
	v214 = m.T0[v213].(func(*base.Module, int32, int32, int32) int32)(m, v149, v192, v13+int32(8))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v243 == int32(1) {
		goto L54
	} else {
		goto L55
	}
L43:
	;
	v224 = int32(m.ExcTag)
	v225 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v228 == int32(1) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v217 = int32(5)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v222 = F__ZN6String6appendEPKcm(m, l1, v216+v217, v219-v217)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	goto L42
L46:
	;
	v231 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v231)
	goto L49
L47:
	;
	goto L48
L48:
	;
	{
		m.ExcTag = uint32(v224)
		m.ExcVals[0] = uint64(v225)
		m.ExcPending = 1
	}
	goto L6
L49:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v233)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L48
L51:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L6
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v246 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v246)
	goto L57
L55:
	;
	goto L56
L56:
	;
	v192 = v192 - int32(1)
	goto L37
L57:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v248)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L56
L59:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L6
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	v292 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 1))) = uint8(v292)
	goto L65
L63:
	;
	goto L64
L64:
	;
	{
		m.ExcTag = uint32(v285)
		m.ExcVals[0] = uint64(v286)
		m.ExcPending = 1
	}
	goto L1
L65:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	F_my_free(m, v294)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L64
L67:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L1
	} else {
		goto L69
	}
L68:
	;
	goto L66
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	v317 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 1))) = uint8(v317)
	goto L73
L71:
	;
	goto L72
L72:
	;
	m.G0 = v13 + int32(80)
	return v307
L73:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	F_my_free(m, v319)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L72
L75:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L1
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK11Gis_polygon15get_data_as_wktEP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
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
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 float64
	_ = v81
	var v82 float64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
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
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v155 int32
	_ = v155
	v11 = int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = v12 + int32(4)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v15) < base.Ui32(v14) {
		v155 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v155
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v17 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v140
	v155 = int32(0)
	goto L1
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v139 = v20 - int32(1)
	v140 = v14
	goto L3
L5:
	;
	goto L6
L6:
	;
	v24 = l1 + int32(4)
	v29 = v14
	v33 = v17
	goto L7
L7:
	;
	v36 = v29 + int32(4)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v37) < base.Ui32(v36) {
		v155 = v11
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v139 = v130
	v140 = v112
	goto L3
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v37-v36)>>(uint(int32(4))%32))) < base.Ui32(v39) {
		v155 = v11
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v47 = v44 + v39*int32(71)
	v50 = F__ZN13Binary_string11realloc_rawEm(m, v24, v47+int32(3))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v50 != 0 {
		v155 = v11
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+(v47+int32(2)))), 0, 1))) = uint8(v58)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v63 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61)), 0, 1))) = uint8(v63)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v67 = v65 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67
	if v39 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v72 = v36
	v73 = v39
	goto L17
L15:
	;
	v112 = v36
	v114 = v67
	goto L16
L16:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v121 = int32(1)
	v123 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v114-v121)), 0, 1))) = uint8(v123)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v128 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v126)), 0, 1))) = uint8(v128)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v130 + v121
	v135 = v33 - v121
	if v135 != 0 {
		v29 = v112
		v33 = v135
		goto L7
	} else {
		goto L22
	}
L17:
	;
	v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(8))), 0, 8)))
	v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	F__ZN13Binary_string9qs_appendEd(m, v24, v82)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L11
	} else {
		goto L19
	}
L18:
	;
	v112 = v106
	v114 = v103
	goto L16
L19:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v88 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v86)), 0, 1))) = uint8(v88)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v90 + int32(1)
	F__ZN13Binary_string9qs_appendEd(m, v24, v81)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v99 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v97)), 0, 1))) = uint8(v99)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v102 = int32(1)
	v103 = v101 + v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v103
	v106 = v72 + int32(16)
	v108 = v73 - v102
	if v108 != 0 {
		v72 = v106
		v73 = v108
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	goto L8
}
