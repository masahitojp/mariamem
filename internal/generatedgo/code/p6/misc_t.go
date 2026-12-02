package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___towupper_l(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	v2 = int32(1)
	if base.Ui32(int32(131071)) < base.Ui32(l0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v117
L2:
	;
	v117 = l0
	goto L1
L3:
	;
	v12 = int32(255)
	v13 = l0 & v12
	v14 = int32(3)
	v15 = base.I32_div_u_s(v13, v14)
	v21 = int32(2)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l0-v15*v14)&v12<<(uint(v21)%32))), 16487136, 4)))
	v24 = int32(8)
	v25 = int32(base.Ui32(l0) >> (uint(v24) % 32))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16488512, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26*int32(86)+v15)), 16488512, 1))))
	v35 = base.I32_rem_u_s(int32(base.Ui32(v23*v30)>>(uint(int32(11))%32)), int32(6))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16491184, 1))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v35+v36)<<(uint(v21)%32))), 16487152, 4)))
	v42 = v40 >> (uint(v24) % 32)
	v44 = v40 & v12
	if base.Ui32(v44) <= base.Ui32(int32(1)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v117 = v42&(int32(0)-(v2^v44)) + l0
	goto L1
L5:
	;
	goto L6
L6:
	;
	v53 = v42 & int32(255)
	if v53 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v60 = v53
	v61 = int32(base.Ui32(v42) >> (uint(int32(8)) % 32))
	goto L8
L8:
	;
	v67 = int32(1)
	v68 = int32(base.Ui32(v60) >> (uint(v67) % 32))
	v69 = v68 + v61
	v71 = v69 << (uint(v67) % 32)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16488112, 1))))
	if v72 == v13 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L2
L10:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(16488112))), 1, 1))))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76<<(uint(int32(2))%32))), 16487152, 4)))
	v81 = v79 & int32(255)
	if base.Ui32(v81) <= base.Ui32(int32(1)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v95 = base.B2i32(base.Ui32(v13) < base.Ui32(v72))
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v117 = (int32(0)-(v2^v81))&(v79>>(uint(int32(8))%32)) + l0
	goto L1
L14:
	;
	goto L15
L15:
	;
	goto L16
L16:
	;
	goto L18
L18:
	;
	v117 = int32(-1) + l0
	goto L1
L19:
	;
	v96 = v61
	goto L21
L20:
	;
	v96 = v69
	goto L21
L21:
	;
	if base.Ui32(v13) < base.Ui32(v72) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v98 = v68
	goto L24
L23:
	;
	v98 = v60 - v68
	goto L24
L24:
	;
	if v98 != 0 {
		v60 = v98
		v61 = v96
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L9
}
func F_transid_get_packed(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v75 int64
	_ = v75
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v91 int64
	_ = v91
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if base.Ui32(v8) <= base.Ui32(int32(242)) {
		v86 = base.I64_extend_i32_u(v8)
	} else {
		v12 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v14 = v8 - int32(250)
		if v14 == int32(0) {
			v86 = v12
		} else {
			v18 = l1 + int32(2)
			v20 = v14 & int32(3)
			if v20 != 0 {
				v22 = v18
				v23 = v12
				v24 = v14
				v26 = v20
				for {
					v28 = int32(1)
					v29 = v24 - v28
					v31 = v22 + v28
					v32 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
					v35 = v32 | v23<<(uint(int64(8))%64)
					v37 = v26 - v28
					if v37 != 0 {
						v22 = v31
						v23 = v35
						v24 = v29
						v26 = v37
						continue
					} else {
						break
					}
					break
				}
				v39 = v31
				v40 = v35
				v41 = v29
			} else {
				v39 = v18
				v40 = v12
				v41 = v14
			}
			if base.Ui32((v8+int32(5))&int32(255)) < base.Ui32(int32(3)) {
				v86 = v40
			} else {
				v52 = v39
				v53 = v40
				v54 = v41
				for {
					v60 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(3))), 0, 1))))
					v63 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(1))), 0, 1))))
					v64 = int64(16)
					v66 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
					v67 = int64(8)
					v75 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(2))), 0, 1))))
					v79 = v60 | ((v63|(v53<<(uint(v64)%64)|v66<<(uint(v67)%64)))<<(uint(v64)%64) | v75<<(uint(v67)%64))
					v80 = int32(4)
					v83 = v54 - v80
					if v83 != 0 {
						v52 = v52 + v80
						v53 = v79
						v54 = v83
						continue
					} else {
						break
					}
					break
				}
				v86 = v79
			}
		}
	}
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	return v91 + int64(base.Ui64(v86)>>(uint(int64(1))%64))
}
func F_trinkle(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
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
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	v8 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(496)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l0
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.B2i32(v23 == v8)&base.B2i32(v26 == int32(1)) != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	m.G0 = v20 + int32(496)
	return
L2:
	;
	F_sift(m, v307, l1, l2, v299, l6)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L8
	} else {
		goto L81
	}
L3:
	;
	v86 = l4 + v82
	v87 = int32(base.Ui32(v85) >> (uint(v83) % 32))
	v88 = int32(0)
	v94 = v85<<(uint(int32(32)-v83)%32) | int32(base.Ui32(v84)>>(uint(v83)%32))
	if base.B2i32(v87 == v88)&base.B2i32(v94 == int32(1)) == v88 {
		goto L26
	} else {
		goto L27
	}
L4:
	;
	v80 = int32(0)
	v82 = v80
	v83 = v80
	v84 = v26
	v85 = v23
	goto L3
L5:
	;
	v299 = l4
	v307 = l0
	goto L2
L6:
	;
	if l5 != 0 {
		goto L1
	} else {
		goto L24
	}
L7:
	;
	v32 = l6 + l4<<(uint(int32(2))%32)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = l0 - v33
	v35 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, v34, l0)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	if v35 <= int32(0) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v40 = int32(0) - l1
	if l5 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v34
	v61 = base.I32_ctz(v26 - int32(1))
	if v61 != 0 {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	if l4 < int32(2) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32-int32(8))), 0, 4)))
	v46 = l0 + v40
	v47 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, v46, v34)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	if int32(0) <= v47 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v52 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, v46-v45, v34)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if int32(0) <= v52 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	goto L11
L18:
	;
	v82 = v71
	v83 = v71 - int32(32)
	v84 = v23
	v85 = v8
	goto L3
L19:
	;
	if base.Ui32(int32(31)) < base.Ui32(v61) {
		v71 = int32(32)
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v65 = base.I32_ctz(v23)
	if v65 == int32(0) {
		goto L4
	} else {
		goto L23
	}
L22:
	;
	v82 = v61
	v83 = v61
	v84 = v26
	v85 = v23
	goto L3
L23:
	;
	v71 = v65 + int32(32)
	goto L18
L24:
	;
	goto L5
L25:
	;
	v213 = v20 + v205<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4))) = v20 + int32(240)
	if l1 == int32(0) {
		v299 = v198
		v307 = v206
		goto L2
	} else {
		goto L56
	}
L26:
	;
	v107 = v86
	v108 = v87
	v110 = v34
	v112 = v20 | int32(8)
	v113 = v94
	v114 = int32(2)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v198 = v86
	v205 = int32(2)
	v206 = v34
	goto L25
L29:
	;
	v122 = l6 + v107<<(uint(int32(2))%32)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = v110 - v123
	v125 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, v124, l0)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L8
	} else {
		goto L32
	}
L30:
	;
	if base.Ui32(v189) < base.Ui32(int32(2)) {
		v299 = v183
		v307 = v190
		goto L2
	} else {
		goto L55
	}
L31:
	;
	goto L30
L32:
	;
	if v125 <= int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v183 = v107
	v189 = v114
	v190 = v110
	goto L31
L34:
	;
	goto L35
L35:
	;
	if v107 < int32(2) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v124
	v149 = base.I32_ctz(v113 - int32(1))
	if v149 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122-int32(8))), 0, 4)))
	v134 = v110 + v40
	v135 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, v134, v124)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L8
	} else {
		goto L38
	}
L38:
	;
	if int32(0) <= v135 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v183 = v107
	v189 = v114
	v190 = v110
	goto L31
L40:
	;
	goto L41
L41:
	;
	v140 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, v134-v133, v124)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L8
	} else {
		goto L42
	}
L42:
	;
	if v140 < int32(0) {
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v183 = v107
	v189 = v114
	v190 = v110
	goto L31
L44:
	;
	v170 = int32(1)
	v171 = v114 + v170
	v173 = v112 + int32(4)
	v174 = v107 + v167
	v175 = int32(base.Ui32(v168) >> (uint(v165) % 32))
	v179 = int32(base.Ui32(v166)>>(uint(v165)%32)) | v168<<(uint(int32(32)-v165)%32)
	if v179 != v170 {
		v107 = v174
		v108 = v175
		v110 = v124
		v112 = v173
		v113 = v179
		v114 = v171
		goto L29
	} else {
		goto L53
	}
L45:
	;
	v165 = v161 - int32(32)
	v166 = v108
	v167 = v161
	v168 = int32(0)
	goto L44
L46:
	;
	v152 = base.I32_ctz(v108)
	if v152 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v157 = int32(32)
	if base.Ui32(v157) <= base.Ui32(v149) {
		v161 = v157
		goto L45
	} else {
		goto L52
	}
L49:
	;
	v161 = v152 + int32(32)
	goto L45
L50:
	;
	goto L51
L51:
	;
	v155 = int32(0)
	v165 = v155
	v166 = v113
	v167 = v155
	v168 = v108
	goto L44
L52:
	;
	v165 = v149
	v166 = v113
	v167 = v149
	v168 = v108
	goto L44
L53:
	;
	if v175 != 0 {
		v107 = v174
		v108 = v175
		v110 = v124
		v112 = v173
		v113 = v179
		v114 = v171
		goto L29
	} else {
		goto L54
	}
L54:
	;
	v183 = v174
	v189 = v171
	v190 = v124
	goto L31
L55:
	;
	v198 = v183
	v205 = v189
	v206 = v190
	goto L25
L56:
	;
	v234 = l1
	goto L57
L57:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v241 = int32(256)
	if base.Ui32(v241) <= base.Ui32(v234) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v299 = v198
	v307 = v206
	goto L2
L59:
	;
	v244 = v241
	goto L61
L60:
	;
	v244 = v234
	goto L61
L61:
	;
	v245 = int32(0)
	v246 = base.B2i32(v244 == v245)
	if v246 == v245 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	base.MemoryCopy(m, v249, v240, v244)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v254 = v20
	v258 = v240
	v259 = v205 & int32(-2)
	goto L65
L65:
	;
	v269 = v254 + int32(4)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	if v246 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v205&int32(1) != 0 {
		goto L74
	} else {
		goto L75
	}
L67:
	;
	base.MemoryCopy(m, v258, v270, v244)
	goto L69
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v244 + v258
	v277 = v254 + int32(8)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	if v246 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	base.MemoryCopy(m, v270, v278, v244)
	goto L72
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v244 + v270
	v285 = v259 - int32(2)
	if v285 != 0 {
		v254 = v277
		v258 = v278
		v259 = v285
		goto L65
	} else {
		goto L73
	}
L73:
	;
	goto L66
L74:
	;
	if v246 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	v294 = v234 - v244
	if v294 != 0 {
		v234 = v294
		goto L57
	} else {
		goto L80
	}
L77:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(12))), 0, 4)))
	base.MemoryCopy(m, v278, v290, v244)
	goto L79
L78:
	;
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4))) = v244 + v278
	goto L76
L80:
	;
	goto L58
L81:
	;
	goto L1
}
