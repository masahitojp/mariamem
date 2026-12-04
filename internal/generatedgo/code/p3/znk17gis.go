package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Gis_multi_polygon13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	v9 = int32(-1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + int32(4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v86 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v86
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v15 == int32(0) {
		v74 = v12
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if base.Ui32(v13) < base.Ui32(v74) {
		v86 = v9
		goto L1
	} else {
		goto L23
	}
L4:
	;
	v19 = v12
	v23 = v15
	goto L5
L5:
	;
	v27 = v19 + int32(9)
	if base.Ui32(v13) < base.Ui32(v27) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(-1)
L7:
	;
	return int32(-1)
L8:
	;
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 5, 4)))
	if v31 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L6
L11:
	;
	v68 = v23 - int32(1)
	if v68 == int32(0) {
		v74 = v60
		goto L3
	} else {
		goto L22
	}
L12:
	;
	v60 = v27
	goto L11
L13:
	;
	goto L14
L14:
	;
	v35 = v27
	v40 = v31
	goto L15
L15:
	;
	v43 = v35 + int32(4)
	if base.Ui32(v13) < base.Ui32(v43) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v60 = v56
	goto L11
L17:
	;
	return int32(-1)
L18:
	;
	goto L19
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v13-v43)>>(uint(int32(4))%32))) < base.Ui32(v47) {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v52 = int32(4)
	v56 = v35 + v47<<(uint(v52)%32) + v52
	v58 = v40 - int32(1)
	if v58 != 0 {
		v35 = v56
		v40 = v58
		goto L15
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	v19 = v60
	v23 = v68
	goto L5
L23:
	;
	v86 = v74 - v10
	goto L1
}
func F__ZNK17Gis_multi_polygon14get_class_infoEv(m *base.Module, l0 int32) int32 {
	return int32(18561352)
}
func F__ZNK17Gis_multi_polygon14make_clockwiseEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v15 int32
	_ = v15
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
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
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int64
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	v13, v13__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 + int32(-64)
	m.G0 = v17
	v19 = int32(1)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, l0, v15+int32(-16))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 - int32(-64)
	return v289
L2:
	;
	return int32(0)
L3:
	;
	if v24 != 0 {
		v289 = v19
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v29 = l1 + int32(4)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v33 = F__ZN13Binary_string11realloc_rawEm(m, v29, v30+int32(10))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v33 != 0 {
		v289 = v19
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v30+int32(9))), 0, 1))) = uint8(v39)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v42 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v41 + v42
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v45)), 0, 1))) = uint8(v42)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v50)), 0, 4))) = int32(6)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v55 = int32(4)
	v56 = v54 + v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v56)), 0, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v62 + v55
	v67 = v15 + int32(-60)
	v69 = v15 + int32(-36)
	v78 = v42
	v84 = int32(0)
	goto L7
L7:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	if base.Ui32(v85) < base.Ui32(v78) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v289 = v251
	goto L1
L9:
	;
	v289 = int32(0)
	goto L1
L10:
	;
	goto L11
L11:
	;
	v88, v88__h = 0x0, 0x0
	v89 = int32(0)
	base.Simd_p_v128_store(m, v69, v89, v88, v88__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 2))) = uint16(v89)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = int32(18521900)
	v96 = F__ZN13Binary_string10real_allocEm(m, v69, v89)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v98 = int32(0)
	base.Simd_p_v128_store(m, v67, v98, v13, v13__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 2))) = uint16(v98)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(18521900)
	goto L14
L13:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	if v256 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L14:
	;
	v105 = F__ZN13Binary_string10real_allocEm(m, v67, int32(0))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v251 = v84
	v254 = v177
	goto L13
L16:
	;
	v232 = int32(m.ExcTag)
	v233 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))))
	if v236 == int32(1) {
		goto L45
	} else {
		goto L46
	}
L17:
	;
	goto L18
L18:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	v110 = F__ZN13Binary_string11realloc_rawEm(m, v69, v107+int32(11))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L15
L20:
	;
	v208 = int32(m.ExcTag)
	v209 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	if v212 == int32(1) {
		goto L37
	} else {
		goto L38
	}
L21:
	;
	v112 = int32(0)
	if v110 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v251 = int32(0)
	v254 = v112
	goto L13
L23:
	;
	goto L24
L24:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v107+int32(10))), 0, 1))) = uint8(v118)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v121)), 0, 4))) = v118
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v125 + int32(4)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 112, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32, int32) int32)(m, l0, v78, v15+int32(-40))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v135 = int32(1)
	if v133 != 0 {
		v251 = v135
		v254 = v112
		goto L13
	} else {
		goto L26
	}
L26:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	if base.Ui32(v136) < base.Ui32(int32(9)) {
		v251 = v135
		v254 = v112
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 5, 4)))
	if base.Ui32(v140-int32(8)) < base.Ui32(int32(-7)) {
		v251 = v135
		v254 = v112
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140<<(uint(int32(2))%32))), 18561200, 4)))
	if v147 == int32(0) {
		v251 = v135
		v254 = v112
		goto L13
	} else {
		goto L29
	}
L29:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32) int32)(m, v15+int32(-12))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L20
	} else {
		goto L30
	}
L30:
	;
	if v153 == int32(0) {
		v251 = v135
		v254 = v112
		goto L13
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4))) = v136 + v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4))) = v139 + int32(9)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 124, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32) int32)(m, v153, v17)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L20
	} else {
		goto L32
	}
L32:
	;
	if v164 != 0 {
		v251 = v135
		v254 = v112
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v169 = F__ZN13Binary_string11realloc_rawEm(m, v29, v166+int32(6))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L20
	} else {
		goto L34
	}
L34:
	;
	if v169 != 0 {
		v251 = v135
		v254 = v112
		goto L13
	} else {
		goto L35
	}
L35:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v173 = int32(5)
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v166+v173)), 0, 1))) = uint8(v175)
	v177 = int32(1)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v178 + v177
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v182)), 0, 1))) = uint8(v177)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v187)), 0, 4))) = int32(3)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v191 + int32(4)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v201 = F__ZN6String6appendEPKcm(m, l1, v195+v173, v198-v173)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L20
	} else {
		goto L36
	}
L36:
	;
	goto L19
L37:
	;
	v215 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))) = uint8(v215)
	goto L40
L38:
	;
	goto L39
L39:
	;
	{
		m.ExcTag = uint32(v208)
		m.ExcVals[0] = uint64(v209)
		m.ExcPending = 1
	}
	goto L16
L40:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	F_my_free(m, v217)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L16
	} else {
		goto L44
	}
L43:
	;
	goto L41
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v239 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))) = uint8(v239)
	goto L48
L46:
	;
	goto L47
L47:
	;
	{
		m.ExcTag = uint32(v232)
		m.ExcVals[0] = uint64(v233)
		m.ExcPending = 1
	}
	goto L2
L48:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	F_my_free(m, v241)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L2
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	v259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))) = uint8(v259)
	goto L56
L54:
	;
	goto L55
L55:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))))
	if v270 == int32(1) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	F_my_free(m, v261)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L2
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	v273 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))) = uint8(v273)
	goto L64
L62:
	;
	goto L63
L63:
	;
	if v254 != 0 {
		v78 = v78 + int32(1)
		v84 = v251
		goto L7
	} else {
		goto L69
	}
L64:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	F_my_free(m, v275)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L63
L66:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L2
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	goto L8
}
func F__ZNK17Gis_multi_polygon15get_data_as_wktEP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 float64
	_ = v113
	var v114 float64
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v219 int32
	_ = v219
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = v13 + int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v16) < base.Ui32(v15) {
		v219 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v219
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v18 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v202
	v219 = int32(0)
	goto L1
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v201 = v21 - int32(1)
	v202 = v15
	goto L3
L5:
	;
	goto L6
L6:
	;
	v25 = l1 + int32(4)
	v30 = v15
	v35 = v18
	goto L7
L7:
	;
	v38 = v30 + int32(9)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v39) < base.Ui32(v38) {
		v219 = v12
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v201 = v192
	v202 = v174
	goto L3
L9:
	;
	v43 = F__ZN13Binary_string7reserveEmm(m, v25, int32(1), int32(512))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v43 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(1)
L13:
	;
	goto L14
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 5, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v50 + int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v56 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v54)), 0, 1))) = uint8(v56)
	if v49 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v183 = int32(1)
	v185 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v173-v183)), 0, 1))) = uint8(v185)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v190 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v188)), 0, 1))) = uint8(v190)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v192 + v183
	v197 = v35 - v183
	if v197 != 0 {
		v30 = v174
		v35 = v197
		goto L7
	} else {
		goto L40
	}
L16:
	;
	v62 = v38
	v66 = v49
	goto L19
L17:
	;
	goto L18
L18:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v173 = v169
	v174 = v38
	goto L15
L19:
	;
	v70 = v62 + int32(4)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v71) < base.Ui32(v70) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v173 = v165
	v174 = v144
	goto L15
L21:
	;
	return int32(1)
L22:
	;
	goto L23
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v71-v70)>>(uint(int32(4))%32))) < base.Ui32(v75) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return int32(1)
L25:
	;
	goto L26
L26:
	;
	v87 = F__ZN13Binary_string7reserveEmm(m, v25, v75*int32(71)+int32(2), int32(512))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	if v87 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(1)
L29:
	;
	goto L30
L30:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v94 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v92)), 0, 1))) = uint8(v94)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v98 = v96 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v98
	if v75 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v103 = v70
	v104 = v75
	goto L34
L32:
	;
	v144 = v70
	v146 = v98
	goto L33
L33:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v154 = int32(1)
	v156 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v146-v154)), 0, 1))) = uint8(v156)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v161 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v159)), 0, 1))) = uint8(v161)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v165 = v163 + v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v165
	v168 = v66 - v154
	if v168 != 0 {
		v62 = v144
		v66 = v168
		goto L19
	} else {
		goto L39
	}
L34:
	;
	v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(8))), 0, 8)))
	v114 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
	F__ZN13Binary_string9qs_appendEd(m, v25, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L10
	} else {
		goto L36
	}
L35:
	;
	v144 = v138
	v146 = v135
	goto L33
L36:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v120 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v118)), 0, 1))) = uint8(v120)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v122 + int32(1)
	F__ZN13Binary_string9qs_appendEd(m, v25, v113)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v131 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v129)), 0, 1))) = uint8(v131)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v134 = int32(1)
	v135 = v133 + v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v135
	v138 = v103 + int32(16)
	v140 = v104 - v134
	if v140 != 0 {
		v103 = v138
		v104 = v140
		goto L34
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	goto L20
L40:
	;
	goto L8
}
