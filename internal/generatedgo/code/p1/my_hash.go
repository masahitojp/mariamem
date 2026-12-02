package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hash_init2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = l8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = int32(498)
	v29 = F_init_dynamic_array2(m, l0, l1+int32(20), int32(12), int32(0), l4, l2, l9<<(uint(int32(15))%32)&int32(65536))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		return v29
	}
}
func F_my_hash_sort_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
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
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	v9 = l2 + l3
	if base.Ui32(l3) < base.Ui32(int32(17)) {
		v91 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if base.Ui32(v91) <= base.Ui32(l2) {
		v117 = v91
		goto L29
	} else {
		goto L30
	}
L2:
	;
	if base.Ui32(l3) < base.Ui32(int32(21)) {
		v68 = v9
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if base.Ui32(v68) <= base.Ui32(l2) {
		v91 = v68
		goto L1
	} else {
		goto L24
	}
L4:
	;
	v15 = v9 & int32(-4)
	if base.Ui32(v15) <= base.Ui32(l2) {
		v68 = v9
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if base.Ui32(v9) <= base.Ui32(v15) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v43 = (l2 + int32(3)) & int32(-4)
	if base.Ui32(v15) <= base.Ui32(v43) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v35 = v9
	goto L6
L8:
	;
	goto L9
L9:
	;
	v22 = v9
	goto L10
L10:
	;
	v27 = v22 - int32(1)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v28 != int32(32) {
		v68 = v22
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v35 = v27
	goto L6
L12:
	;
	if base.Ui32(v15) < base.Ui32(v27) {
		v22 = v27
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v68 = v35
	goto L3
L15:
	;
	goto L16
L16:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(1))), 0, 1))))
	if v47 != int32(32) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v68 = v35
	goto L3
L18:
	;
	goto L19
L19:
	;
	v53 = v35
	goto L20
L20:
	;
	if base.Ui32(v53) <= base.Ui32(v43) {
		v68 = v53
		goto L3
	} else {
		goto L22
	}
L21:
	;
	v68 = v53
	goto L3
L22:
	;
	v60 = v53 - int32(4)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v61 == int32(538976288) {
		v53 = v60
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v77 = v68
	goto L25
L25:
	;
	v82 = v77 - int32(1)
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v83 != int32(32) {
		v91 = v77
		goto L1
	} else {
		goto L27
	}
L26:
	;
	v91 = v82
	goto L1
L27:
	;
	if base.Ui32(l2) < base.Ui32(v82) {
		v77 = v82
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	if l2 == v117 {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 32, 1))))
	v102 = v91
	goto L31
L31:
	;
	v107 = v102 - int32(1)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v108)), 0, 1))))
	if v110 != v97 {
		v117 = v102
		goto L29
	} else {
		goto L33
	}
L32:
	;
	v117 = v107
	goto L29
L33:
	;
	if base.Ui32(l2) < base.Ui32(v107) {
		v102 = v107
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	return
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v122 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v129 = l2
	v130 = v126
	v132 = v125
	goto L40
L38:
	;
	goto L39
L39:
	;
	v155 = l2
	v156 = v122
	goto L43
L40:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v135)), 0, 1))))
	v139 = v132 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v139
	v148 = v137*(v132+v130&int32(63)) + v130<<(uint(int32(8))%32) ^ v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v148
	v151 = v129 + int32(1)
	if base.Ui32(v151) < base.Ui32(v117) {
		v129 = v151
		v130 = v148
		v132 = v139
		goto L40
	} else {
		goto L42
	}
L41:
	;
	goto L35
L42:
	;
	goto L41
L43:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v161)), 0, 1))))
	if v156 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v183 = v155 + int32(1)
	if base.Ui32(v117) <= base.Ui32(v183) {
		goto L35
	} else {
		goto L51
	}
L46:
	;
	m.T0[v156].(func(*base.Module, int32, int32))(m, l0, v163)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v166 + int32(3)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v166+v170&int32(63))*v163 + v170<<(uint(int32(8))%32) ^ v170
	goto L45
L49:
	;
	return
L50:
	;
	goto L45
L51:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v155 = v183
	v156 = v185
	goto L43
}
func F_my_hash_sort_utf32_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	if base.Ui32(l3) < base.Ui32(int32(4)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v15 = l2
	goto L3
L3:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1))), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v29 = v23<<(uint(int32(16))%32) | v26<<(uint(int32(24))%32)
	if base.Ui32(int32(1114111)) < base.Ui32(v29) {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	goto L1
L5:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(3))), 0, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(2))), 0, 1))))
	v42 = v35 | v38<<(uint(int32(8))%32) | v29
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if base.Ui32(v43) < base.Ui32(v42) {
		v59 = int32(65533)
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v61 = int32(base.Ui32(v59) >> (uint(int32(24)) % 32))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v62 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(base.Ui32(v42)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v51 == int32(0) {
		v59 = v42
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v35<<(uint(int32(1))%32))), 0, 2))))
	v59 = v57
	goto L6
L9:
	;
	if base.Ui32(v15+int32(8)) <= base.Ui32(l2+l3) {
		v15 = v15 + int32(4)
		goto L3
	} else {
		goto L26
	}
L10:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v147 + int32(3)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v147+v151&int32(63))*(v59&int32(255)) + v151<<(uint(int32(8))%32) ^ v151
	goto L9
L11:
	;
	m.T0[v113].(func(*base.Module, int32, int32))(m, l0, v112&int32(255))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L18
	} else {
		goto L23
	}
L12:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v117 + int32(3)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v117+v121&int32(63))*(v115&int32(255)) + v121<<(uint(int32(8))%32) ^ v121
	goto L10
L13:
	;
	m.T0[v85].(func(*base.Module, int32, int32))(m, l0, v84&int32(255))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L18
	} else {
		goto L21
	}
L14:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v89 + int32(3)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v100 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v89+v93&int32(63))*(v86&int32(255)) + v93<<(uint(v100)%32) ^ v93
	v115 = int32(base.Ui32(v59) >> (uint(v100) % 32))
	goto L12
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v65 + int32(3)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v65+v69&int32(63))*v61 + v69<<(uint(int32(8))%32) ^ v69
	v86 = int32(base.Ui32(v59) >> (uint(int32(16)) % 32))
	goto L14
L16:
	;
	goto L17
L17:
	;
	m.T0[v62].(func(*base.Module, int32, int32))(m, l0, v61)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return
L19:
	;
	v84 = int32(base.Ui32(v59) >> (uint(int32(16)) % 32))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v85 != 0 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v86 = v84
	goto L14
L21:
	;
	v112 = int32(base.Ui32(v59) >> (uint(int32(8)) % 32))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v113 != 0 {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v115 = v112
	goto L12
L23:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v137 == int32(0) {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	m.T0[v137].(func(*base.Module, int32, int32))(m, l0, v59&int32(255))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	goto L9
L26:
	;
	goto L4
}
func F_my_hash_sort_utf8mb4_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v351 int32
	_ = v351
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v18 = l2 + l3
	if base.Ui32(v18) <= base.Ui32(l2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if int32(0) < v142 {
		goto L34
	} else {
		goto L35
	}
L2:
	;
	v142 = int32(-101)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v27 = v25 & int32(255)
	if int32(0) <= v25 {
		v127 = v27
		v129 = int32(1)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v142 = v134
	goto L1
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(12))), 0, 4))) = v127
	v134 = v129
	goto L5
L7:
	;
	if base.Ui32(v25) < base.Ui32(int32(-62)) {
		v134 = v5
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v25) <= base.Ui32(int32(-33)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	if base.Ui32(v18) < base.Ui32(l2+int32(2)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if base.Ui32(v25) <= base.Ui32(int32(-17)) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v142 = int32(-102)
	goto L1
L13:
	;
	goto L14
L14:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v43 = (v39 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v43) {
		v134 = v5
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v127 = v27<<(uint(int32(6))%32)&int32(1984) | v43
	v129 = int32(2)
	goto L6
L16:
	;
	if base.Ui32(v18) < base.Ui32(l2+int32(3)) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v25) {
		v134 = v5
		goto L5
	} else {
		goto L25
	}
L19:
	;
	v142 = int32(-103)
	goto L1
L20:
	;
	goto L21
L21:
	;
	v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if int32(-65) < v58 {
		v134 = v5
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if int32(-65) < v61 {
		v134 = v5
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if base.B2i32(v25 == int32(-32))&base.B2i32(base.Ui32(v58) < base.Ui32(int32(-96))) != 0 {
		v134 = v5
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v69 = int32(63)
	v127 = v61&v69 | (v27<<(uint(int32(12))%32)&int32(61440) | v58&v69<<(uint(int32(6))%32))
	v129 = int32(3)
	goto L6
L25:
	;
	if base.Ui32(v18) < base.Ui32(l2+int32(4)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v142 = int32(-104)
	goto L1
L27:
	;
	goto L28
L28:
	;
	v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if int32(-65) < v88 {
		v134 = v5
		goto L5
	} else {
		goto L29
	}
L29:
	;
	v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if int32(-65) < v91 {
		v134 = v5
		goto L5
	} else {
		goto L30
	}
L30:
	;
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if int32(-65) < v94 {
		v134 = v5
		goto L5
	} else {
		goto L31
	}
L31:
	;
	if base.B2i32(v25 == int32(-16))&base.B2i32(base.Ui32(v88) < base.Ui32(int32(-112))) != 0 {
		v134 = v5
		goto L5
	} else {
		goto L32
	}
L32:
	;
	if base.B2i32(v25 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v88)) != 0 {
		v134 = v5
		goto L5
	} else {
		goto L33
	}
L33:
	;
	v107 = int32(63)
	v127 = v94&v107 | (v27<<(uint(int32(18))%32)&int32(1835008) | v88&v107<<(uint(int32(12))%32) | v91&v107<<(uint(int32(6))%32))
	v129 = int32(4)
	goto L6
L34:
	;
	v146 = v142
	v147 = l2
	goto L37
L35:
	;
	goto L36
L36:
	;
	m.G0 = v13 + int32(16)
	return
L37:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if base.Ui32(v156) <= base.Ui32(v157) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L36
L39:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v177 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L40:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(base.Ui32(v156)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v165 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v174 = int32(65533)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v174
	v176 = v174
	goto L39
L43:
	;
	v176 = v156
	goto L39
L44:
	;
	goto L45
L45:
	;
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v156&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v174 = v173
	goto L42
L46:
	;
	if base.Ui32(v176) < base.Ui32(int32(65536)) {
		goto L55
	} else {
		goto L56
	}
L47:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v213 + int32(3)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v213+v217&int32(63))*(v211&int32(255)) + v217<<(uint(int32(8))%32) ^ v217
	goto L46
L48:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v180 + int32(3)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v191 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v180+v184&int32(63))*(v176&int32(255)) + v184<<(uint(v191)%32) ^ v184
	v211 = int32(base.Ui32(v176) >> (uint(v191) % 32))
	goto L47
L49:
	;
	goto L50
L50:
	;
	m.T0[v177].(func(*base.Module, int32, int32))(m, l0, v176&int32(255))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return
L52:
	;
	v203 = int32(base.Ui32(v176) >> (uint(int32(8)) % 32))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v204 == int32(0) {
		v211 = v203
		goto L47
	} else {
		goto L53
	}
L53:
	;
	m.T0[v204].(func(*base.Module, int32, int32))(m, l0, v203&int32(255))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L46
L55:
	;
	v262 = v146 + v147
	v263 = int32(0)
	if base.Ui32(v18) <= base.Ui32(v262) {
		goto L62
	} else {
		goto L63
	}
L56:
	;
	v235 = int32(base.Ui32(v176) >> (uint(int32(16)) % 32))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v236 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	m.T0[v236].(func(*base.Module, int32, int32))(m, l0, v235&int32(255))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L51
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v241 + int32(3)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v241+v245&int32(63))*(v235&int32(255)) + v245<<(uint(int32(8))%32) ^ v245
	goto L55
L60:
	;
	goto L55
L61:
	;
	if int32(0) < v386 {
		v146 = v386
		v147 = v262
		goto L37
	} else {
		goto L94
	}
L62:
	;
	v386 = int32(-101)
	goto L61
L63:
	;
	goto L64
L64:
	;
	v269 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
	v271 = v269 & int32(255)
	if int32(0) <= v269 {
		v371 = v271
		v373 = int32(1)
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v386 = v378
	goto L61
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(12))), 0, 4))) = v371
	v378 = v373
	goto L65
L67:
	;
	if base.Ui32(v269) < base.Ui32(int32(-62)) {
		v378 = v263
		goto L65
	} else {
		goto L68
	}
L68:
	;
	if base.Ui32(v269) <= base.Ui32(int32(-33)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	if base.Ui32(v18) < base.Ui32(v262+int32(2)) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(v269) <= base.Ui32(int32(-17)) {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	v386 = int32(-102)
	goto L61
L73:
	;
	goto L74
L74:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 1, 1))))
	v287 = (v283 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v287) {
		v378 = v263
		goto L65
	} else {
		goto L75
	}
L75:
	;
	v371 = v271<<(uint(int32(6))%32)&int32(1984) | v287
	v373 = int32(2)
	goto L66
L76:
	;
	if base.Ui32(v18) < base.Ui32(v262+int32(3)) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v269) {
		v378 = v263
		goto L65
	} else {
		goto L85
	}
L79:
	;
	v386 = int32(-103)
	goto L61
L80:
	;
	goto L81
L81:
	;
	v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 1, 1))))
	if int32(-65) < v302 {
		v378 = v263
		goto L65
	} else {
		goto L82
	}
L82:
	;
	v305 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 2, 1))))
	if int32(-65) < v305 {
		v378 = v263
		goto L65
	} else {
		goto L83
	}
L83:
	;
	if base.B2i32(v269 == int32(-32))&base.B2i32(base.Ui32(v302) < base.Ui32(int32(-96))) != 0 {
		v378 = v263
		goto L65
	} else {
		goto L84
	}
L84:
	;
	v313 = int32(63)
	v371 = v305&v313 | (v271<<(uint(int32(12))%32)&int32(61440) | v302&v313<<(uint(int32(6))%32))
	v373 = int32(3)
	goto L66
L85:
	;
	if base.Ui32(v18) < base.Ui32(v262+int32(4)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v386 = int32(-104)
	goto L61
L87:
	;
	goto L88
L88:
	;
	v332 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 1, 1))))
	if int32(-65) < v332 {
		v378 = v263
		goto L65
	} else {
		goto L89
	}
L89:
	;
	v335 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 2, 1))))
	if int32(-65) < v335 {
		v378 = v263
		goto L65
	} else {
		goto L90
	}
L90:
	;
	v338 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 3, 1))))
	if int32(-65) < v338 {
		v378 = v263
		goto L65
	} else {
		goto L91
	}
L91:
	;
	if base.B2i32(v269 == int32(-16))&base.B2i32(base.Ui32(v332) < base.Ui32(int32(-112))) != 0 {
		v378 = v263
		goto L65
	} else {
		goto L92
	}
L92:
	;
	if base.B2i32(v269 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v332)) != 0 {
		v378 = v263
		goto L65
	} else {
		goto L93
	}
L93:
	;
	v351 = int32(63)
	v371 = v338&v351 | (v271<<(uint(int32(18))%32)&int32(1835008) | v332&v351<<(uint(int32(12))%32) | v335&v351<<(uint(int32(6))%32))
	v373 = int32(4)
	goto L66
L94:
	;
	goto L38
}
