package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK23Gis_geometry_collection11geom_lengthEPdPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v11 int32
	_ = v11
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
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 float64
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 float64
	_ = v75
	var v76 float64
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 float64
	_ = v86
	var v100 int32
	_ = v100
	v7 = float64(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = v16 + int32(4)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v19) < base.Ui32(v18) {
		v100 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v100
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v18
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v83
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v86
	v100 = int32(0)
	goto L1
L4:
	;
	v83 = v18
	v86 = v7
	goto L3
L5:
	;
	goto L6
L6:
	;
	v25 = m.G1
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
	goto L7
L7:
	;
	v30 = F__Z19check_stack_overrunP3THDlPh(m, v28, int32(16000))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v30 != 0 {
		v100 = v15
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v39 = v21
	v40 = v7
	goto L11
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v46 = v44 + int32(5)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v47) < base.Ui32(v46) {
		v100 = v15
		goto L1
	} else {
		goto L13
	}
L12:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v83 = v79
	v86 = v76
	goto L3
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v46
	if base.Ui32(v49-int32(8)) < base.Ui32(int32(-7)) {
		v100 = v15
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(2))%32))), 18559024, 4)))
	if v57 == int32(0) {
		v100 = v15
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v13)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if v61 == int32(0) {
		v100 = v15
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v67
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 56, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32) int32)(m, v61, l1, v13+int32(12))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	if v73 != 0 {
		v100 = v15
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v76 = base.F64_add(v40, v75)
	v78 = v39 - int32(1)
	if v78 != 0 {
		v39 = v78
		v40 = v76
		goto L11
	} else {
		goto L20
	}
L20:
	;
	goto L12
}
func F__ZNK23Gis_geometry_collection13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(-1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = v13 + int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v16) < base.Ui32(v15) {
		v79 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v79
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
	goto L3
L3:
	;
	v24 = F__Z19check_stack_overrunP3THDlPh(m, v22, int32(16000))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v24 != 0 {
		v79 = v12
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v29 = v15
	v33 = v18
	goto L10
L8:
	;
	v69 = v15
	goto L9
L9:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v79 = v69 - v75
	goto L1
L10:
	;
	v36 = v29 + int32(5)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v37) < base.Ui32(v36) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v69 = v65
	goto L9
L12:
	;
	v79 = v12
	goto L1
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 4)))
	if base.Ui32(v39-int32(8)) < base.Ui32(int32(-7)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v79 = v12
	goto L1
L16:
	;
	goto L17
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(2))%32))), 18559024, 4)))
	if v46 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v79 = v12
	goto L1
L19:
	;
	goto L20
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v10+int32(4))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	if v52 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v79 = v12
	goto L1
L23:
	;
	goto L24
L24:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v36
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v52)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v61 == int32(-1) {
		v79 = v12
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v65 = v61 + v36
	v67 = v33 - int32(1)
	if v67 != 0 {
		v29 = v65
		v33 = v67
		goto L10
	} else {
		goto L27
	}
L27:
	;
	goto L11
}
func F__ZNK23Gis_geometry_collection8simplifyEP6Stringd(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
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
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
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
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	v4 = int32(0)
	v12, v12__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v4
	v20 = int32(1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 84, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l0, v14+int32(-4))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 - int32(-64)
	return v296
L2:
	;
	return int32(0)
L3:
	;
	if v25 != 0 {
		v296 = v20
		goto L1
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v32 = l1 + int32(4)
	v34 = F__ZN13Binary_string11realloc_rawEm(m, v32, int32(14))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v34 != 0 {
		v296 = v20
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 13, 1))) = uint8(v37)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v40)), 0, 4))) = v37
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v44 + int32(5)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v50 = int32(4)
	v52 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v48+v50)), 0, 1))) = uint8(v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v55)), 0, 4))) = int32(7)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v61 = v59 + v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v61)), 0, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67 + v50
	v72 = v14 + int32(-60)
	v74 = v14 + int32(-36)
	v82 = v4
	v83 = v52
	goto L7
L7:
	;
	goto L10
L9:
	;
	v82 = v253
	v83 = v83 + int32(1)
	goto L7
L10:
	;
	goto L14
L11:
	;
	goto L9
L12:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L2
	} else {
		goto L89
	}
L13:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v272 == int32(0) {
		goto L9
	} else {
		goto L87
	}
L14:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	if base.Ui32(v83) <= base.Ui32(v89) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	goto L13
L16:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L12
	} else {
		goto L86
	}
L17:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v254 == int32(0) {
		goto L13
	} else {
		goto L84
	}
L18:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v240 != 0 {
		goto L73
	} else {
		goto L74
	}
L19:
	;
	v91, v91__h = 0x0, 0x0
	v92 = int32(0)
	base.Simd_p_v128_store(m, v74, v92, v91, v91__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 2))) = uint16(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(18519724)
	goto L22
L20:
	;
	goto L21
L21:
	;
	if v89 == v82 {
		v296 = int32(1)
		goto L1
	} else {
		goto L72
	}
L22:
	;
	v99 = F__ZN13Binary_string10real_allocEm(m, v74, int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v101 = int32(0)
	base.Simd_p_v128_store(m, v72, v101, v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 2))) = uint16(v101)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(18519724)
	goto L26
L24:
	;
	goto L16
L25:
	;
	goto L23
L26:
	;
	v108 = F__ZN13Binary_string10real_allocEm(m, v72, int32(0))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v212 = int32(m.ExcTag)
	v213 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v216 == int32(1) {
		goto L61
	} else {
		goto L62
	}
L29:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v111)), 0, 4))) = int32(0)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v115 + int32(4)
	goto L30
L30:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 112, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32) int32)(m, l0, v83, v14+int32(-40))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v190 = int32(m.ExcTag)
	v191 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v194 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L33:
	;
	if v123 != 0 {
		goto L18
	} else {
		goto L34
	}
L34:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if base.Ui32(v125) < base.Ui32(int32(9)) {
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 5, 4)))
	if base.Ui32(v129-int32(8)) < base.Ui32(int32(-7)) {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129<<(uint(int32(2))%32))), 18559024, 4)))
	if v136 == int32(0) {
		goto L18
	} else {
		goto L37
	}
L37:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32) int32)(m, v14+int32(-16))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	if v142 == int32(0) {
		goto L18
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))) = v128 + v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v128 + int32(9)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32) int32)(m, v142)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L32
	} else {
		goto L41
	}
L40:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 72, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32, int32, float64) int32)(m, v142, v16, l2)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L32
	} else {
		goto L48
	}
L41:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 16, 4)))
	if v155 != int32(1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32) int32)(m, v142)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L32
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v166 = int32(4)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v171 = F__ZN6String6appendEPKcm(m, l1, v165+v166, v168-v166)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L32
	} else {
		goto L47
	}
L45:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 16, 4)))
	if v162 != int32(4) {
		goto L40
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v253 = v82
	goto L17
L48:
	;
	if v175 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v253 = v82 + int32(1)
	goto L17
L50:
	;
	goto L51
L51:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v180 = int32(4)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v185 = F__ZN6String6appendEPKcm(m, l1, v179+v180, v182-v180)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L32
	} else {
		goto L52
	}
L52:
	;
	v253 = v82
	goto L17
L53:
	;
	v197 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v197)
	goto L56
L54:
	;
	goto L55
L55:
	;
	{
		m.ExcTag = uint32(v190)
		m.ExcVals[0] = uint64(v191)
		m.ExcPending = 1
	}
	goto L28
L56:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v199)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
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
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L28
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
	v219 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v219)
	goto L64
L62:
	;
	goto L63
L63:
	;
	goto L69
L64:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v221)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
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
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L16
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
	{
		m.ExcTag = uint32(v212)
		m.ExcVals[0] = uint64(v213)
		m.ExcPending = 1
	}
	goto L71
L71:
	;
	goto L16
L72:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 9, 4))) = v89 - v82
	v296 = int32(0)
	goto L1
L73:
	;
	v241 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v241)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v243)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L16
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
	if v246 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L75
L77:
	;
	v247 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v247)
	goto L80
L78:
	;
	goto L79
L79:
	;
	v296 = int32(1)
	goto L1
L80:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v249)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	goto L12
L83:
	;
	goto L81
L84:
	;
	v257 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v257)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v259)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L16
	} else {
		goto L85
	}
L85:
	;
	goto L15
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	v275 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v275)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	F_my_free(m, v277)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L12
	} else {
		goto L88
	}
L88:
	;
	goto L11
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
