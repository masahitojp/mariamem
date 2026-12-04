package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v207 int64
	_ = v207
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int64
	_ = v235
	var v237 int64
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int64
	_ = v267
	var v269 int64
	_ = v269
	var v273 int32
	_ = v273
	v6 = m.G0
	v8 = v6 - int32(176)
	m.G0 = v8
	v12 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(168))), 0, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(160))), 0, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(152))), 0, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(144))), 0, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(136))), 0, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 8))) = v12
	v37 = l0 + int32(88)
	v38 = int32(0)
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v38
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = F___strftime_l(m, v8+int32(16), int32(100), int32(8800447), v8+int32(128), v46)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v80 = l0 + int32(316)
	v81 = int32(0)
	goto L9
L3:
	;
	return
L4:
	;
	v53 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v37-int32(84), v8+int32(16))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v62 = F___strftime_l(m, v8+int32(16), int32(100), int32(8714127), v8+int32(128), v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v66 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v37, v8+int32(16))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v71 = v38 + int32(1)
	if v71 != int32(7) {
		v37 = v37 + int32(12)
		v38 = v71
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L2
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 4))) = v81
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v90 = F___strftime_l(m, v8+int32(16), int32(100), int32(8798264), v8+int32(128), v89)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L3
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = int32(1)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v126 = F___strftime_l(m, v8+int32(16), int32(100), int32(8541495), v8+int32(128), v125)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L3
	} else {
		goto L16
	}
L11:
	;
	v96 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v80-int32(144), v8+int32(16))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v105 = F___strftime_l(m, v8+int32(16), int32(100), int32(8708809), v8+int32(128), v104)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v109 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v80, v8+int32(16))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v111 = int32(12)
	v114 = v81 + int32(1)
	if v114 != v111 {
		v80 = v80 + v111
		v81 = v114
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	v132 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(460), v8+int32(16))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = int32(13)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v143 = F___strftime_l(m, v8+int32(16), int32(100), int32(8541495), v8+int32(128), v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v149 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(472), v8+int32(16))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L3
	} else {
		goto L19
	}
L19:
	;
	F__ZNSt3__218__time_get_storageIcE9__analyzeEcRKNS_5ctypeIcEE(m, v8+int32(4), l0, int32(99), l1)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v158 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	if v162 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L23
L23:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(484))), 0, 8))) = v175
	v180 = v8 + int32(12)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(492))), 0, 4))) = v181
	F__ZNSt3__218__time_get_storageIcE9__analyzeEcRKNS_5ctypeIcEE(m, v8+int32(4), l0, int32(114), l1)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L3
	} else {
		goto L28
	}
L24:
	;
	goto L23
L25:
	;
	F_dlfree(m, v162)
	mBase = m.M
	goto L24
L26:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v166 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v170 = F_malloc_usable_size(m, v162)
	mBase = m.M
	v173 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v170))
	goto L25
L28:
	;
	v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v190 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	if v194 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(496))), 0, 8))) = v207
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(504))), 0, 4))) = v211
	F__ZNSt3__218__time_get_storageIcE9__analyzeEcRKNS_5ctypeIcEE(m, v8+int32(4), l0, int32(120), l1)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L3
	} else {
		goto L36
	}
L32:
	;
	goto L31
L33:
	;
	F_dlfree(m, v194)
	mBase = m.M
	goto L32
L34:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v198 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v202 = F_malloc_usable_size(m, v194)
	mBase = m.M
	v205 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v202))
	goto L33
L36:
	;
	v220 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 519, 1))))
	if v220 < int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v224 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(508))), 0, 8))) = v237
	v242 = v8 + int32(12)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(516))), 0, 4))) = v243
	F__ZNSt3__218__time_get_storageIcE9__analyzeEcRKNS_5ctypeIcEE(m, v8+int32(4), l0, int32(88), l1)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L3
	} else {
		goto L44
	}
L40:
	;
	goto L39
L41:
	;
	F_dlfree(m, v224)
	mBase = m.M
	goto L40
L42:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v228 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v232 = F_malloc_usable_size(m, v224)
	mBase = m.M
	v235 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v232))
	goto L41
L44:
	;
	v252 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v252 < int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	if v256 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	goto L47
L47:
	;
	v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(520))), 0, 8))) = v269
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(528))), 0, 4))) = v273
	m.G0 = v8 + int32(176)
	return
L48:
	;
	goto L47
L49:
	;
	F_dlfree(m, v256)
	mBase = m.M
	goto L48
L50:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v260 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v264 = F_malloc_usable_size(m, v256)
	mBase = m.M
	v267 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v264))
	goto L49
}
func F__ZNSt3__218__time_get_storageIwEC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v230 int32
	_ = v230
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = F__ZNSt3__210__time_getC2EPKc(m, l0, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		base.MemoryFill(m, v10+int32(4), int32(0), int32(528))
		v22 = F__ZNSt3__212ctype_bynameIwEC2EPKcm(m, v8+int32(4), l1, int32(1))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			v36 = int32(m.ExcTag)
			v37 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 531, 1))))
			if v40 < int32(0) {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 528, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 520, 4)))
				if v44 == int32(0) {
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v48 == int32(0) {
					} else {
						v52 = F_malloc_usable_size(m, v44)
						mBase = m.M
						v55 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v52))
					}
				}
				F_dlfree(m, v44)
				mBase = m.M
			} else {
			}
			v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 519, 1))))
			if v57 < int32(0) {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 516, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 508, 4)))
				if v61 == int32(0) {
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v65 == int32(0) {
					} else {
						v69 = F_malloc_usable_size(m, v61)
						mBase = m.M
						v72 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v69))
					}
				}
				F_dlfree(m, v61)
				mBase = m.M
			} else {
			}
			v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 507, 1))))
			if v74 < int32(0) {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 504, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 4)))
				if v78 == int32(0) {
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v82 == int32(0) {
					} else {
						v86 = F_malloc_usable_size(m, v78)
						mBase = m.M
						v89 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v86))
					}
				}
				F_dlfree(m, v78)
				mBase = m.M
			} else {
			}
			v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 495, 1))))
			if v91 < int32(0) {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 492, 4)))
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 4)))
				if v95 == int32(0) {
				} else {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v99 == int32(0) {
					} else {
						v103 = F_malloc_usable_size(m, v95)
						mBase = m.M
						v106 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v103))
					}
				}
				F_dlfree(m, v95)
				mBase = m.M
			} else {
			}
			v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 483, 1))))
			if v108 < int32(0) {
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4)))
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4)))
				if v112 == int32(0) {
				} else {
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v116 == int32(0) {
					} else {
						v120 = F_malloc_usable_size(m, v112)
						mBase = m.M
						v123 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v120))
					}
				}
				F_dlfree(m, v112)
				mBase = m.M
			} else {
			}
			v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 471, 1))))
			if v125 < int32(0) {
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 468, 4)))
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 460, 4)))
				if v129 == int32(0) {
				} else {
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v133 == int32(0) {
					} else {
						v137 = F_malloc_usable_size(m, v129)
						mBase = m.M
						v140 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v137))
					}
				}
				F_dlfree(m, v129)
				mBase = m.M
			} else {
			}
			v144 = int32(288)
			for {
				v148 = l0 + v144
				v151 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(171))), 0, 1))))
				if v151 < int32(0) {
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(168))), 0, 4)))
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(160))), 0, 4)))
					if v159 == int32(0) {
					} else {
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v163 == int32(0) {
						} else {
							v167 = F_malloc_usable_size(m, v159)
							mBase = m.M
							v170 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v167))
						}
					}
					F_dlfree(m, v159)
					mBase = m.M
				} else {
				}
				v173 = v144 - int32(12)
				if v173 != 0 {
					v144 = v173
					continue
				} else {
					break
				}
				break
			}
			v176 = int32(0)
			for {
				v180 = l0 + v176
				v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(171))), 0, 1))))
				if v183 < int32(0) {
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(168))), 0, 4)))
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(160))), 0, 4)))
					if v191 == int32(0) {
					} else {
						v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v195 == int32(0) {
						} else {
							v199 = F_malloc_usable_size(m, v191)
							mBase = m.M
							v202 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v199))
						}
					}
					F_dlfree(m, v191)
					mBase = m.M
				} else {
				}
				v205 = v176 - int32(12)
				if v205 != int32(-168) {
					v176 = v205
					continue
				} else {
					break
				}
				break
			}
			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			if base.B2i32(v208 != int32(0))&base.B2i32(v208 != int32(8962632))&base.B2i32(v208 != int32(8962656))&base.B2i32(v208 != int32(27464304))&base.B2i32(v208 != int32(27464328)) != 0 {
				F_dlfree(m, v208)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v36)
				m.ExcVals[0] = uint64(v37)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16512908)
			F__ZNSt3__218__time_get_storageIwE4initERKNS_5ctypeIwEE(m, v10, v22)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				v28 = int32(m.ExcTag)
				v29 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v32 = F__ZNSt3__212ctype_bynameIwED1Ev(m, v22)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
				} else {
					{
						m.ExcTag = uint32(v28)
						m.ExcVals[0] = uint64(v29)
						m.ExcPending = 1
					}
				}
				v36 = int32(m.ExcTag)
				v37 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 531, 1))))
				if v40 < int32(0) {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 528, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 520, 4)))
					if v44 == int32(0) {
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v48 == int32(0) {
						} else {
							v52 = F_malloc_usable_size(m, v44)
							mBase = m.M
							v55 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v52))
						}
					}
					F_dlfree(m, v44)
					mBase = m.M
				} else {
				}
				v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 519, 1))))
				if v57 < int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 516, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 508, 4)))
					if v61 == int32(0) {
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v65 == int32(0) {
						} else {
							v69 = F_malloc_usable_size(m, v61)
							mBase = m.M
							v72 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v69))
						}
					}
					F_dlfree(m, v61)
					mBase = m.M
				} else {
				}
				v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 507, 1))))
				if v74 < int32(0) {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 504, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 4)))
					if v78 == int32(0) {
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v82 == int32(0) {
						} else {
							v86 = F_malloc_usable_size(m, v78)
							mBase = m.M
							v89 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v86))
						}
					}
					F_dlfree(m, v78)
					mBase = m.M
				} else {
				}
				v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 495, 1))))
				if v91 < int32(0) {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 492, 4)))
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 4)))
					if v95 == int32(0) {
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v99 == int32(0) {
						} else {
							v103 = F_malloc_usable_size(m, v95)
							mBase = m.M
							v106 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v103))
						}
					}
					F_dlfree(m, v95)
					mBase = m.M
				} else {
				}
				v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 483, 1))))
				if v108 < int32(0) {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 472, 4)))
					if v112 == int32(0) {
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v116 == int32(0) {
						} else {
							v120 = F_malloc_usable_size(m, v112)
							mBase = m.M
							v123 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v120))
						}
					}
					F_dlfree(m, v112)
					mBase = m.M
				} else {
				}
				v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 471, 1))))
				if v125 < int32(0) {
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 468, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 460, 4)))
					if v129 == int32(0) {
					} else {
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v133 == int32(0) {
						} else {
							v137 = F_malloc_usable_size(m, v129)
							mBase = m.M
							v140 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v137))
						}
					}
					F_dlfree(m, v129)
					mBase = m.M
				} else {
				}
				v144 = int32(288)
				for {
					v148 = l0 + v144
					v151 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(171))), 0, 1))))
					if v151 < int32(0) {
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(168))), 0, 4)))
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(160))), 0, 4)))
						if v159 == int32(0) {
						} else {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v163 == int32(0) {
							} else {
								v167 = F_malloc_usable_size(m, v159)
								mBase = m.M
								v170 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v167))
							}
						}
						F_dlfree(m, v159)
						mBase = m.M
					} else {
					}
					v173 = v144 - int32(12)
					if v173 != 0 {
						v144 = v173
						continue
					} else {
						break
					}
					break
				}
				v176 = int32(0)
				for {
					v180 = l0 + v176
					v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(171))), 0, 1))))
					if v183 < int32(0) {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(168))), 0, 4)))
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(160))), 0, 4)))
						if v191 == int32(0) {
						} else {
							v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v195 == int32(0) {
							} else {
								v199 = F_malloc_usable_size(m, v191)
								mBase = m.M
								v202 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v199))
							}
						}
						F_dlfree(m, v191)
						mBase = m.M
					} else {
					}
					v205 = v176 - int32(12)
					if v205 != int32(-168) {
						v176 = v205
						continue
					} else {
						break
					}
					break
				}
				v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				if base.B2i32(v208 != int32(0))&base.B2i32(v208 != int32(8962632))&base.B2i32(v208 != int32(8962656))&base.B2i32(v208 != int32(27464304))&base.B2i32(v208 != int32(27464328)) != 0 {
					F_dlfree(m, v208)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v36)
					m.ExcVals[0] = uint64(v37)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16503388)
				v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				if base.B2i32(v230 != int32(0))&base.B2i32(v230 != int32(8962632))&base.B2i32(v230 != int32(8962656))&base.B2i32(v230 != int32(27464304))&base.B2i32(v230 != int32(27464328)) != 0 {
					F_dlfree(m, v230)
					mBase = m.M
				} else {
				}
				m.G0 = v8 + int32(16)
				return v10
			}
		}
	}
}
