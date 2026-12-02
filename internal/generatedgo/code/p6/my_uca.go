package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_charcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v181 int32
	_ = v181
	var v203 int32
	_ = v203
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v203
L2:
	;
	v19 = base.B2i32(l1 != l2)
	v20 = int32(255)
	v24 = int32(8)
	v25 = int32(base.Ui32(l1) >> (uint(v24) % 32))
	v29 = int32(base.Ui32(l2) >> (uint(v24) % 32))
	v33 = int32(4)
	v41 = v18
	goto L5
L3:
	;
	goto L4
L4:
	;
	v203 = int32(0)
	goto L1
L5:
	;
	if v41&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v52 = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(56))), 0, 4)))
	v54 = v53 + v33
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54-int32(4))), 0, 4)))
	if base.Ui32(v57) < base.Ui32(l1) {
		v76 = v52
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v181 = int32(base.Ui32(v41) >> (uint(int32(1)) % 32))
	if v181 != 0 {
		v33 = v33 + int32(40)
		v41 = v181
		goto L5
	} else {
		goto L45
	}
L10:
	;
	if base.Ui32(v57) < base.Ui32(l2) {
		v166 = v19
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(4))), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v25<<(uint(int32(2))%32))), 0, 4)))
	if v65 == int32(0) {
		v76 = v52
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v25)), 0, 1))))
	v76 = v65 + l1&v20*v70<<(uint(int32(1))%32)
	goto L10
L13:
	;
	if v166 != 0 {
		v203 = v166
		goto L1
	} else {
		goto L44
	}
L14:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(4))), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v29<<(uint(int32(2))%32))), 0, 4)))
	if v82 == int32(0) {
		v166 = v19
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v76 == int32(0) {
		v166 = v19
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v87 = int32(1)
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v29)), 0, 1))))
	v95 = v82 + l2&v20*v91<<(uint(v87)%32)
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
	if v88 != v96 {
		v203 = v87
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v25)), 0, 1))))
	if base.Ui32(v91) < base.Ui32(v99) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v102 = v91 << (uint(int32(1)) % 32)
	v103 = int32(0)
	if v102 == v103 {
		v127 = v103
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L20
L20:
	;
	v135 = v99 << (uint(int32(1)) % 32)
	v136 = int32(0)
	if v135 == v136 {
		v160 = v136
		goto L32
	} else {
		goto L33
	}
L21:
	;
	if v127 != 0 {
		v203 = v87
		goto L1
	} else {
		goto L30
	}
L22:
	;
	goto L21
L23:
	;
	v108 = v76
	v109 = v95
	v110 = v102
	goto L24
L24:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v114 == v115 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v127 = v114 - v115
	goto L22
L26:
	;
	v117 = int32(1)
	v122 = v110 - v117
	if v122 != 0 {
		v108 = v108 + v117
		v109 = v109 + v117
		v110 = v122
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
	v127 = v103
	goto L22
L30:
	;
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v91<<(uint(int32(1))%32))), 0, 2))))
	v166 = v133
	goto L13
L31:
	;
	if base.Ui32(v91) <= base.Ui32(v99) {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	goto L31
L33:
	;
	v141 = v76
	v142 = v95
	v143 = v135
	goto L34
L34:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v147 == v148 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v160 = v147 - v148
	goto L32
L36:
	;
	v150 = int32(1)
	v155 = v143 - v150
	if v155 != 0 {
		v141 = v141 + v150
		v142 = v142 + v150
		v143 = v155
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	v160 = v136
	goto L32
L40:
	;
	v166 = v160
	goto L13
L41:
	;
	goto L42
L42:
	;
	if v160 != 0 {
		v203 = v87
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v135)), 0, 2))))
	v166 = v165
	goto L13
L44:
	;
	goto L9
L45:
	;
	goto L6
}
func F_my_uca_coll_init_utf8mb4(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	v4 = F_my_coll_init_uca(m, l0, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v4 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(1)
L4:
	;
	goto L5
L5:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v10 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return v54
L7:
	;
	v54 = int32(0)
	goto L6
L8:
	;
	v13 = v10
	v14 = int32(12)
	goto L11
L9:
	;
	goto L10
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18429604, 0, 4)))
	if v28 == v30 {
		v46 = int32(18429620)
		goto L18
	} else {
		goto L19
	}
L11:
	;
	if v13&int32(1) != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v14)), 0, 4)))
	if v19 != 0 {
		goto L7
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v23 = int32(base.Ui32(v13) >> (uint(int32(1)) % 32))
	if v23 != 0 {
		v13 = v23
		v14 = v14 + int32(40)
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	goto L12
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v47
	goto L7
L19:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18429608, 0, 4)))
	if v34 == v28 {
		v46 = int32(18429624)
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18429612, 0, 4)))
	if v39 == v28 {
		v46 = int32(18429628)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18429616, 0, 4)))
	if v28 != v42 {
		v54 = int32(0)
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v46 = int32(18429632)
	goto L18
}
func F_my_uca_hash_sort_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v15
	v17 = int32(8)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v24<<(uint(int32(6))%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2 + l3
	v36 = F_my_uca_scanner_next_utf8mb4(m, v12+v17, v12)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return
L2:
	;
	return
L3:
	;
	if v36 <= int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v41 = v28 & int32(255)
	v43 = int32(base.Ui32(v28) >> (uint(int32(8)) % 32))
	v45 = v36
	goto L5
L5:
	;
	if v45 == v28 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v57 = int32(0)
	goto L10
L8:
	;
	v129 = v45
	goto L9
L9:
	;
	v138 = int32(base.Ui32(v129) >> (uint(int32(8)) % 32))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v139 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L10:
	;
	v66 = F_my_uca_scanner_next_utf8mb4(m, v12+int32(8), v12)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L12
	}
L11:
	;
	v77 = v57 ^ int32(-1)
	goto L15
L12:
	;
	if v66 <= int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v66 == v28 {
		v57 = v57 + int32(1)
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v84 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v129 = v66
	goto L9
L17:
	;
	v127 = v77 + int32(1)
	if v127 != 0 {
		v77 = v127
		goto L15
	} else {
		goto L25
	}
L18:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 + int32(3)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v110+v114&int32(63))*v41 + v114<<(uint(int32(8))%32) ^ v114
	goto L17
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v87 + int32(3)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v87+v91&int32(63))*v43 + v91<<(uint(int32(8))%32) ^ v91
	goto L18
L20:
	;
	goto L21
L21:
	;
	m.T0[v84].(func(*base.Module, int32, int32))(m, l0, v43)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v103 == int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	m.T0[v103].(func(*base.Module, int32, int32))(m, l0, v41)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	goto L16
L26:
	;
	v189 = F_my_uca_scanner_next_utf8mb4(m, v12+int32(8), v12)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L2
	} else {
		goto L34
	}
L27:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v168 + int32(3)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v168+v172&int32(63))*(v129&int32(255)) + v172<<(uint(int32(8))%32) ^ v172
	goto L26
L28:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v142 + int32(3)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v142+v146&int32(63))*v138 + v146<<(uint(int32(8))%32) ^ v146
	goto L27
L29:
	;
	goto L30
L30:
	;
	m.T0[v139].(func(*base.Module, int32, int32))(m, l0, v138)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v158 == int32(0) {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	m.T0[v158].(func(*base.Module, int32, int32))(m, l0, v129&int32(255))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	if int32(0) < v189 {
		v45 = v189
		goto L5
	} else {
		goto L35
	}
L35:
	;
	goto L6
}
func F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v56
	return
L2:
	;
	v60 = int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v61) < base.Ui32(v62) {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v15 + int32(2)
	v56 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	if v56 != int64(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	if v16&int32(65535) != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v16&int32(65535) == int32(0) {
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v21 = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 14, 1))))
	if v23&int32(2) == v21 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(8))), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
	v41 = v40
	goto L10
L9:
	;
	v41 = v21
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v45 + int32(1)
	return
L11:
	;
	goto L3
L12:
	;
	goto L2
L13:
	;
	return
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v389) | base.I64_extend_i32_u(v72)<<(uint(int64(32))%64)
	if base.Ui32(v72) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L90
	}
L15:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 84, 4)))
	v384 = v71 + v383
	if base.Ui32(v62) < base.Ui32(v384) {
		goto L87
	} else {
		goto L88
	}
L16:
	;
	v71 = v61
	v72 = v60
	goto L19
L17:
	;
	v341 = v60
	goto L18
L18:
	;
	if l4&int32(1) != 0 {
		goto L80
	} else {
		goto L81
	}
L19:
	;
	v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	v80 = v78 & int32(255)
	if int32(0) <= v78 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v341 = v331
	goto L18
L21:
	;
	v331 = v72 + int32(1)
	if base.Ui32(v326) < base.Ui32(v62) {
		v71 = v326
		v72 = v331
		goto L19
	} else {
		goto L79
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v80
	v84 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v84
	v86 = int32(1)
	v87 = v71 + v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v97 = v91 + v93*v80<<(uint(v86)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v97 + int32(2)
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 2))))
	if v101 == v84 {
		v326 = v87
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v78) < base.Ui32(int32(-62)) {
		goto L15
	} else {
		goto L26
	}
L25:
	;
	v389 = v101
	goto L14
L26:
	;
	if base.Ui32(v78) <= base.Ui32(int32(-33)) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v157 = v156 + v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if base.Ui32(v160) < base.Ui32(v153) {
		goto L38
	} else {
		goto L39
	}
L28:
	;
	if base.Ui32(v62) < base.Ui32(v71+int32(2)) {
		goto L15
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v78) {
		goto L15
	} else {
		goto L33
	}
L31:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
	v115 = (v111 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v115) {
		goto L15
	} else {
		goto L32
	}
L32:
	;
	v153 = v80<<(uint(int32(6))%32)&int32(1984) | v115
	v156 = int32(2)
	goto L27
L33:
	;
	if base.Ui32(v62) < base.Ui32(v71+int32(3)) {
		goto L15
	} else {
		goto L34
	}
L34:
	;
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
	if int32(-65) < v129 {
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2, 1))))
	if int32(-65) < v132 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	if base.B2i32(v78 == int32(-32))&base.B2i32(base.Ui32(v129) < base.Ui32(int32(-96))) != 0 {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	v140 = int32(63)
	v153 = v132&v140 | (v80<<(uint(int32(12))%32)&int32(61440) | v129&v140<<(uint(int32(6))%32))
	v156 = int32(3)
	goto L27
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v389 = int32(65533)
	goto L14
L39:
	;
	goto L40
L40:
	;
	v166 = v153 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v166
	v169 = int32(base.Ui32(v153) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v169
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v169<<(uint(int32(2))%32))), 0, 4)))
	if v176 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 4)))
	switch v181 {
	case 0:
		goto L50
	case 1:
		goto L49
	case 2:
		goto L48
	default:
		goto L47
	}
L42:
	;
	goto L43
L43:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314+v169)), 0, 1))))
	v320 = v176 + v166*v316<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v320 + int32(2)
	v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 2))))
	if v324 != 0 {
		v389 = v324
		goto L14
	} else {
		goto L78
	}
L44:
	;
	v389 = v313
	goto L14
L45:
	;
	v301 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v301)
	v304 = v299 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v313 = v300 & int32(65535)
	goto L44
L46:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) | int32(64320)
	goto L45
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v313 = int32(0)
	goto L44
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v313 = int32(2)
	goto L44
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v313 = int32(32)
	goto L44
L50:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v186 = v182 + v183<<(uint(int32(8))%32)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(56))), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v195) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203<<(uint(int32(1))%32))), 13652008, 2))))
	v299 = v283
	v300 = int32(64321)
	goto L45
L52:
	;
	if base.Ui32(v186-int32(19968)) < base.Ui32(int32(20992)) {
		goto L46
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	if base.Ui32(v186-int32(19968)) < base.Ui32(int32(20902)) {
		goto L72
	} else {
		goto L73
	}
L55:
	;
	v203 = v186 - int32(64014)
	if base.B2i32(base.Ui32(v203) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v203)%32))&int32(1)) != 0 {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v186, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if base.B2i32(v186&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v186-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L58:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) + int32(64384)
	goto L45
L59:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v186-int32(183970)) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v186-int32(191457)) {
		goto L58
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(v186-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	goto L58
L63:
	;
	v299 = v186 + int32(4096)
	v300 = int32(64256)
	goto L45
L64:
	;
	goto L65
L65:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v186-int32(111360)) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v299 = v186 + int32(20112)
	v300 = int32(64257)
	goto L45
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v186-int32(101632)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v299 = v186 + int32(29952)
	v300 = int32(64258)
	goto L45
L70:
	;
	goto L71
L71:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) + int32(64448)
	goto L45
L72:
	;
	v274 = int32(64320)
	goto L74
L73:
	;
	v274 = int32(64448)
	goto L74
L74:
	;
	if base.Ui32(v186-int32(13312)) < base.Ui32(int32(6582)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v279 = int32(64384)
	goto L77
L76:
	;
	v279 = v274
	goto L77
L77:
	;
	v299 = v186
	v300 = int32(base.Ui32(v186)>>(uint(int32(15))%32)) + v279
	goto L45
L78:
	;
	v326 = v157
	goto L21
L79:
	;
	goto L20
L80:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(8))), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(4))), 0, 4)))
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
	v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+v358<<(uint(int32(6))%32))), 0, 2))))
	v364 = v362
	goto L82
L81:
	;
	v364 = int32(0)
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v364
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v341
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v367 + int32(1)
	if base.Ui32(v341) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L83
	}
L83:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 14, 1))))
	if v373&int32(2) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L86
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	return
L87:
	;
	v386 = v62
	goto L89
L88:
	;
	v386 = v384
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v386
	v389 = int32(65535)
	goto L14
L90:
	;
	v401 = int32(0)
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 14, 1))))
	if v403&int32(2) == v401 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(8))), 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(4))), 0, 4)))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412+v416<<(uint(int32(6))%32))), 0, 2))))
	v421 = v420
	goto L93
L92:
	;
	v421 = v401
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v421
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v424 + int32(1)
	goto L13
}
func F_my_uca_scanner_next_pad_trim_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v54
	return
L2:
	;
	v58 = int32(1)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v59) < base.Ui32(v60+int32(2)) {
		v302 = v60
		v303 = v59
		v305 = v58
		goto L16
	} else {
		goto L17
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13 + int32(2)
	v54 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if v54 != int64(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	if v14&int32(65535) != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v14&int32(65535) == int32(0) {
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v19 = int32(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 14, 1))))
	if v21&int32(2) == v19 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(8))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v34<<(uint(int32(6))%32))), 0, 2))))
	v39 = v38
	goto L10
L9:
	;
	v39 = v19
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v39
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v43 + int32(1)
	return
L11:
	;
	goto L3
L12:
	;
	goto L2
L13:
	;
	return
L14:
	;
	if l4&int32(1) != 0 {
		goto L86
	} else {
		goto L87
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v322) | base.I64_extend_i32_u(v325)<<(uint(int64(32))%64)
	if base.Ui32(v325) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L82
	}
L16:
	;
	if base.Ui32(v303) <= base.Ui32(v302) {
		goto L14
	} else {
		goto L78
	}
L17:
	;
	v70 = v60
	v73 = v58
	goto L19
L18:
	;
	v322 = v109
	v325 = v292 + v73 - int32(1)
	goto L15
L19:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 1, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v70 + int32(2)
	v83 = v76 | v77<<(uint(int32(8))%32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if base.Ui32(v85) < base.Ui32(v83) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4)))
	if v290 != 0 {
		goto L75
	} else {
		goto L76
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v322 = int32(65533)
	v325 = v73
	goto L15
L22:
	;
	goto L23
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	if v90 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L20
L25:
	;
	v282 = v73 + int32(1)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v284+int32(2)) <= base.Ui32(v283) {
		v70 = v284
		v73 = v282
		goto L19
	} else {
		goto L74
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v77
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v77<<(uint(int32(2))%32))), 0, 4)))
	if v130 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 20, 4)))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v83&int32(4095))), 0, 1))))
	if v97&int32(129) == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v102 = F_my_uca_context_weight_find(m, l1, l2, v83, l3)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return
L30:
	;
	if v102 == int32(0) {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v102 + int32(26)
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 24, 2))))
	if v109 == int32(0) {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	if v113 == int32(0) {
		v292 = int32(2)
		goto L18
	} else {
		goto L33
	}
L33:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4)))
	if v117 == int32(0) {
		v292 = int32(3)
		goto L18
	} else {
		goto L34
	}
L34:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4)))
	if v120 != 0 {
		goto L24
	} else {
		goto L35
	}
L35:
	;
	v292 = int32(4)
	goto L18
L36:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 24, 4)))
	switch v135 {
	case 0:
		goto L45
	case 1:
		goto L44
	case 2:
		goto L43
	default:
		goto L42
	}
L37:
	;
	goto L38
L38:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v77)), 0, 1))))
	v274 = v130 + v270*v76<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v274 + int32(2)
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 2))))
	if v278 != 0 {
		v322 = v278
		v325 = v73
		goto L15
	} else {
		goto L73
	}
L39:
	;
	v322 = v267
	v325 = v73
	goto L15
L40:
	;
	v255 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v255)
	v258 = v253 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v258)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v267 = v254 & int32(65535)
	goto L39
L41:
	;
	v253 = v140
	v254 = int32(base.Ui32(v140)>>(uint(int32(15))%32)) | int32(64320)
	goto L40
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v267 = int32(0)
	goto L39
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v267 = int32(2)
	goto L39
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v267 = int32(32)
	goto L39
L45:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v140 = v136 + v137<<(uint(int32(8))%32)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(56))), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v149) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157<<(uint(int32(1))%32))), 13652008, 2))))
	v253 = v237
	v254 = int32(64321)
	goto L40
L47:
	;
	if base.Ui32(v140-int32(19968)) < base.Ui32(int32(20992)) {
		goto L41
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(v140-int32(19968)) < base.Ui32(int32(20902)) {
		goto L67
	} else {
		goto L68
	}
L50:
	;
	v157 = v140 - int32(64014)
	if base.B2i32(base.Ui32(v157) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v157)%32))&int32(1)) != 0 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v140, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if base.B2i32(v140&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v140-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v253 = v140
	v254 = int32(base.Ui32(v140)>>(uint(int32(15))%32)) + int32(64384)
	goto L40
L54:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v140-int32(183970)) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v140-int32(191457)) {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	if base.Ui32(v140-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L53
L58:
	;
	v253 = v140 + int32(4096)
	v254 = int32(64256)
	goto L40
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v140-int32(111360)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v253 = v140 + int32(20112)
	v254 = int32(64257)
	goto L40
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v140-int32(101632)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v253 = v140 + int32(29952)
	v254 = int32(64258)
	goto L40
L65:
	;
	goto L66
L66:
	;
	v253 = v140
	v254 = int32(base.Ui32(v140)>>(uint(int32(15))%32)) + int32(64448)
	goto L40
L67:
	;
	v228 = int32(64320)
	goto L69
L68:
	;
	v228 = int32(64448)
	goto L69
L69:
	;
	if base.Ui32(v140-int32(13312)) < base.Ui32(int32(6582)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v233 = int32(64384)
	goto L72
L71:
	;
	v233 = v228
	goto L72
L72:
	;
	v253 = v140
	v254 = int32(base.Ui32(v140)>>(uint(int32(15))%32)) + v233
	goto L40
L73:
	;
	goto L25
L74:
	;
	v302 = v284
	v303 = v283
	v305 = v282
	goto L16
L75:
	;
	v291 = int32(6)
	goto L77
L76:
	;
	v291 = int32(5)
	goto L77
L77:
	;
	v292 = v291
	goto L18
L78:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 84, 4)))
	v311 = v302 + v310
	if base.Ui32(v303) < base.Ui32(v311) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v313 = v303
	goto L81
L80:
	;
	v313 = v311
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v313
	v322 = int32(65535)
	v325 = v305
	goto L15
L82:
	;
	v335 = int32(0)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 14, 1))))
	if v337&int32(2) == v335 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(8))), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(4))), 0, 4)))
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+v350<<(uint(int32(6))%32))), 0, 2))))
	v355 = v354
	goto L85
L84:
	;
	v355 = v335
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v355
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v358 + int32(1)
	return
L86:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(8))), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(4))), 0, 4)))
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+v373<<(uint(int32(6))%32))), 0, 2))))
	v379 = v377
	goto L88
L87:
	;
	v379 = int32(0)
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v305
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v382 + int32(1)
	if base.Ui32(v305) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L89
	}
L89:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 14, 1))))
	if v388&int32(2) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L92
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	goto L13
}
func F_my_uca_scanner_next_utf16(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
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
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v284
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(2)
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
	if v12 != 0 {
		v284 = v12
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = v14 + int32(2)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v17) < base.Ui32(v16) {
		v266 = v14
		v267 = v17
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	if base.Ui32(v267) <= base.Ui32(v266) {
		v284 = int32(-1)
		goto L1
	} else {
		goto L65
	}
L7:
	;
	v21 = v14
	v22 = v17
	v24 = v16
	goto L8
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	switch v25&int32(252) - int32(216) {
	case 0:
		goto L12
	default:
		goto L11
	case 4:
		v266 = v21
		v267 = v22
		goto L6
	}
L9:
	;
	v266 = v259
	v267 = v262
	goto L6
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61 + v21
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if base.Ui32(v65) < base.Ui32(v59) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v59 = v54 | v25<<(uint(int32(8))%32)
	v61 = int32(2)
	goto L10
L12:
	;
	if base.Ui32(v22) < base.Ui32(v21+int32(4)) {
		v266 = v21
		v267 = v22
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v33&int32(252) != int32(220) {
		v266 = v21
		v267 = v22
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v59 = v38 | (v25<<(uint(int32(18))%32)|v33<<(uint(int32(8))%32))&int32(787200) | v47<<(uint(int32(10))%32) + int32(65536)
	v61 = int32(4)
	goto L10
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	return int32(65533)
L16:
	;
	goto L17
L17:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	if v71 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v261 = v259 + int32(2)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v261) <= base.Ui32(v262) {
		v21 = v259
		v22 = v262
		v24 = v261
		goto L8
	} else {
		goto L64
	}
L19:
	;
	v96 = v59 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v96
	v99 = int32(base.Ui32(v59) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v99<<(uint(int32(2))%32))), 0, 4)))
	if v106 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v59&int32(4095))), 0, 1))))
	if v78&int32(129) == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v84 = F_my_uca_context_weight_find(m, l0, l1, v59, int32(6))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	if v84 == int32(0) {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v84 + int32(26)
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 24, 2))))
	if v93 != 0 {
		v284 = v93
		goto L1
	} else {
		goto L25
	}
L25:
	;
	goto L18
L26:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4)))
	switch v111 {
	case 0:
		goto L35
	case 1:
		goto L34
	case 2:
		goto L33
	default:
		goto L32
	}
L27:
	;
	goto L28
L28:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v99)), 0, 1))))
	v250 = v106 + v96*v246<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v250 + int32(2)
	v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 2))))
	if v254 != 0 {
		v284 = v254
		goto L1
	} else {
		goto L63
	}
L29:
	;
	v284 = v243
	goto L1
L30:
	;
	v231 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v231)
	v234 = v229 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v234)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v243 = v230 & int32(65535)
	goto L29
L31:
	;
	v229 = v116
	v230 = int32(base.Ui32(v116)>>(uint(int32(15))%32)) | int32(64320)
	goto L30
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v243 = int32(0)
	goto L29
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v243 = int32(2)
	goto L29
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
	v243 = int32(32)
	goto L29
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v116 = v112 + v113<<(uint(int32(8))%32)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(56))), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v125) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133<<(uint(int32(1))%32))), 13652008, 2))))
	v229 = v213
	v230 = int32(64321)
	goto L30
L37:
	;
	if base.Ui32(v116-int32(19968)) < base.Ui32(int32(20992)) {
		goto L31
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v116-int32(19968)) < base.Ui32(int32(20902)) {
		goto L57
	} else {
		goto L58
	}
L40:
	;
	v133 = v116 - int32(64014)
	if base.B2i32(base.Ui32(v133) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v133)%32))&int32(1)) != 0 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v116, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if base.B2i32(v116&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v116-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v229 = v116
	v230 = int32(base.Ui32(v116)>>(uint(int32(15))%32)) + int32(64384)
	goto L30
L44:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v116-int32(183970)) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v116-int32(191457)) {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	if base.Ui32(v116-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L42
	} else {
		goto L47
	}
L47:
	;
	goto L43
L48:
	;
	v229 = v116 + int32(4096)
	v230 = int32(64256)
	goto L30
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v116-int32(111360)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v229 = v116 + int32(20112)
	v230 = int32(64257)
	goto L30
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v116-int32(101632)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v229 = v116 + int32(29952)
	v230 = int32(64258)
	goto L30
L55:
	;
	goto L56
L56:
	;
	v229 = v116
	v230 = int32(base.Ui32(v116)>>(uint(int32(15))%32)) + int32(64448)
	goto L30
L57:
	;
	v204 = int32(64320)
	goto L59
L58:
	;
	v204 = int32(64448)
	goto L59
L59:
	;
	if base.Ui32(v116-int32(13312)) < base.Ui32(int32(6582)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v209 = int32(64384)
	goto L62
L61:
	;
	v209 = v204
	goto L62
L62:
	;
	v229 = v116
	v230 = int32(base.Ui32(v116)>>(uint(int32(15))%32)) + v209
	goto L30
L63:
	;
	goto L18
L64:
	;
	goto L9
L65:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 84, 4)))
	v274 = v266 + v273
	if base.Ui32(v267) < base.Ui32(v274) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v276 = v267
	goto L68
L67:
	;
	v276 = v274
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v276
	return int32(65535)
}
func F_my_uca_strnncoll_multilevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v207 int32
	_ = v207
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v485 int32
	_ = v485
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v546 int32
	_ = v546
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v587 int32
	_ = v587
	v7 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if l5 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v587
L2:
	;
	v587 = int32(0)
	goto L1
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L57
	}
L6:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v19)
	goto L8
L7:
	;
	goto L8
L8:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v32 = v17
	v33 = v7
	goto L10
L10:
	;
	if v32&int32(1) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L2
L12:
	;
	v295 = int32(1)
	v298 = int32(base.Ui32(v32) >> (uint(v295) % 32))
	if v298 != 0 {
		v32 = v298
		v33 = v33 + v295
		goto L10
	} else {
		goto L56
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v44 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v44
	v51 = v13 + int32(-24)
	v53 = v13 + int32(-48)
	v56 = v41 + v33*int32(40)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 36, 4)))
	v58 = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v70 = v68 - v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v73 = v71 - v72
	if base.Ui32(v70) < base.Ui32(v73) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if v225 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L15:
	;
	v225 = v207
	goto L14
L16:
	;
	v75 = v70
	goto L18
L17:
	;
	v75 = v73
	goto L18
L18:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v75) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v79 = v57 + int32(655360)
	v83 = v72
	v85 = v75
	goto L22
L20:
	;
	v154 = v72
	v156 = v75
	goto L21
L21:
	;
	if v156 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L34
	}
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1, 1))))
	v99 = int32(2)
	v101 = v79 + v94<<(uint(int32(10))%32) + v98<<(uint(v99)%32)
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
	v104 = v102 << (uint(int32(16)) % 32)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99)), 0, 2))))
	v108 = v104 | v107
	if v108 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L24
	}
L23:
	;
	v154 = v145
	v156 = v148
	goto L21
L24:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))))
	v116 = int32(2)
	v118 = v79 + v111<<(uint(int32(10))%32) + v115<<(uint(v116)%32)
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
	v121 = v119 << (uint(int32(16)) % 32)
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116)), 0, 2))))
	v125 = v121 | v124
	if v125 != v108 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v125 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v140 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v93 + v140
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v145 = v143 + v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v145
	v148 = v85 - v140
	if base.Ui32(int32(1)) < base.Ui32(v148) {
		v83 = v145
		v85 = v148
		goto L22
	} else {
		goto L33
	}
L28:
	;
	v130 = int32(0)
	if base.B2i32(v104 == v121)&base.B2i32(base.B2i32(v107 == v130) != base.B2i32(v124 == v130)) != 0 {
		v207 = v58
		goto L15
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32(v108) < base.Ui32(v125) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v139 = int32(-1)
	goto L32
L31:
	;
	v139 = int32(1)
	goto L32
L32:
	;
	v225 = v139
	goto L14
L33:
	;
	goto L23
L34:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v166-v167 != int32(1) {
		v207 = v58
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v171-v154 != int32(1) {
		v207 = v58
		goto L15
	} else {
		goto L36
	}
L36:
	;
	v176 = v57 + int32(917504)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+v177<<(uint(int32(1))%32))), 0, 2))))
	if v181 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L37
	}
L37:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+v184<<(uint(int32(1))%32))), 0, 2))))
	if v188 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L38
	}
L38:
	;
	v191 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v167 + v191
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v194 + v191
	v207 = v181 - v188
	goto L15
L39:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	if base.Ui32(v229) <= base.Ui32(v228) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v275 = v225
	goto L41
L41:
	;
	if v275 != 0 {
		v587 = v275
		goto L1
	} else {
		goto L55
	}
L42:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	if base.Ui32(v232) <= base.Ui32(v231) {
		goto L12
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
	goto L46
L45:
	;
	goto L44
L46:
	;
	v252 = F_my_uca_scanner_next_utf8mb4(m, v13+int32(-24), v13+int32(-56))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v268 = base.B2i32(v260 != v252) & base.B2i32(v260 < int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v268)
	if v268 != 0 {
		goto L12
	} else {
		goto L54
	}
L48:
	;
	goto L47
L49:
	;
	return int32(0)
L50:
	;
	v260 = F_my_uca_scanner_next_utf8mb4(m, v13+int32(-48), v13+int32(-56))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	if v252 <= int32(0) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	if v260 == v252 {
		goto L46
	} else {
		goto L53
	}
L53:
	;
	goto L48
L54:
	;
	v275 = v252 - v260
	goto L41
L55:
	;
	goto L12
L56:
	;
	goto L11
L57:
	;
	v310 = v17
	v311 = v7
	goto L58
L58:
	;
	if v310&int32(1) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L2
L60:
	;
	v566 = int32(1)
	v569 = int32(base.Ui32(v310) >> (uint(v566) % 32))
	if v569 != 0 {
		v310 = v569
		v311 = v311 + v566
		goto L58
	} else {
		goto L102
	}
L61:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v322 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v322
	v329 = v13 + int32(-24)
	v331 = v13 + int32(-48)
	v334 = v319 + v311*int32(40)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 36, 4)))
	v336 = int32(0)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 8, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	v348 = v346 - v347
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4)))
	v351 = v349 - v350
	if base.Ui32(v348) < base.Ui32(v351) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	if v503 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L63:
	;
	v503 = v485
	goto L62
L64:
	;
	v353 = v348
	goto L66
L65:
	;
	v353 = v351
	goto L66
L66:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v353) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v357 = v335 + int32(655360)
	v361 = v350
	v363 = v353
	goto L70
L68:
	;
	v432 = v350
	v434 = v353
	goto L69
L69:
	;
	if v434 == int32(0) {
		v485 = v336
		goto L63
	} else {
		goto L82
	}
L70:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 1, 1))))
	v377 = int32(2)
	v379 = v357 + v372<<(uint(int32(10))%32) + v376<<(uint(v377)%32)
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 2))))
	v382 = v380 << (uint(int32(16)) % 32)
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v377)), 0, 2))))
	v386 = v382 | v385
	if v386 == int32(0) {
		v485 = v336
		goto L63
	} else {
		goto L72
	}
L71:
	;
	v432 = v423
	v434 = v426
	goto L69
L72:
	;
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))))
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 1, 1))))
	v394 = int32(2)
	v396 = v357 + v389<<(uint(int32(10))%32) + v393<<(uint(v394)%32)
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 2))))
	v399 = v397 << (uint(int32(16)) % 32)
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+v394)), 0, 2))))
	v403 = v399 | v402
	if v403 != v386 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	if v403 == int32(0) {
		v485 = v336
		goto L63
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v418 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4))) = v371 + v418
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4)))
	v423 = v421 + v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4))) = v423
	v426 = v363 - v418
	if base.Ui32(int32(1)) < base.Ui32(v426) {
		v361 = v423
		v363 = v426
		goto L70
	} else {
		goto L81
	}
L76:
	;
	v408 = int32(0)
	if base.B2i32(v382 == v399)&base.B2i32(base.B2i32(v385 == v408) != base.B2i32(v402 == v408)) != 0 {
		v485 = v336
		goto L63
	} else {
		goto L77
	}
L77:
	;
	if base.Ui32(v386) < base.Ui32(v403) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v417 = int32(-1)
	goto L80
L79:
	;
	v417 = int32(1)
	goto L80
L80:
	;
	v503 = v417
	goto L62
L81:
	;
	goto L71
L82:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 8, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	if v444-v445 != int32(1) {
		v485 = v336
		goto L63
	} else {
		goto L83
	}
L83:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4)))
	if v449-v432 != int32(1) {
		v485 = v336
		goto L63
	} else {
		goto L84
	}
L84:
	;
	v454 = v335 + int32(917504)
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	v459 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v455<<(uint(int32(1))%32))), 0, 2))))
	if v459 == int32(0) {
		v485 = v336
		goto L63
	} else {
		goto L85
	}
L85:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))))
	v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v462<<(uint(int32(1))%32))), 0, 2))))
	if v466 == int32(0) {
		v485 = v336
		goto L63
	} else {
		goto L86
	}
L86:
	;
	v469 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4))) = v445 + v469
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4))) = v472 + v469
	v485 = v459 - v466
	goto L63
L87:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	if base.Ui32(v507) <= base.Ui32(v506) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v546 = v503
	goto L89
L89:
	;
	if v546 != 0 {
		v587 = v546
		goto L1
	} else {
		goto L101
	}
L90:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	if base.Ui32(v510) <= base.Ui32(v509) {
		goto L60
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v334
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
	goto L94
L93:
	;
	goto L92
L94:
	;
	v530 = F_my_uca_scanner_next_utf8mb4(m, v13+int32(-24), v13+int32(-56))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L49
	} else {
		goto L97
	}
L95:
	;
	v546 = v530 - v536
	goto L89
L96:
	;
	goto L95
L97:
	;
	v536 = F_my_uca_scanner_next_utf8mb4(m, v13+int32(-48), v13+int32(-56))
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L49
	} else {
		goto L98
	}
L98:
	;
	if v530 <= int32(0) {
		goto L96
	} else {
		goto L99
	}
L99:
	;
	if v536 == v530 {
		goto L94
	} else {
		goto L100
	}
L100:
	;
	goto L96
L101:
	;
	goto L60
L102:
	;
	goto L59
}
func F_my_uca_strnncollsp_multilevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v47 int32
	_ = v47
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v47
L2:
	;
	v15 = v9
	v16 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v47 = int32(0)
	goto L1
L5:
	;
	if v15&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v22 = F_my_uca_strnncollsp_onelevel_utf8mb3(m, l0, v20+v16, l1, l2, l3, l4)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v30 = int32(base.Ui32(v15) >> (uint(int32(1)) % 32))
	if v30 != 0 {
		v15 = v30
		v16 = v16 + int32(40)
		goto L5
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v22 != 0 {
		v47 = v22
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_multilevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v55 int32
	_ = v55
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v55
L2:
	;
	v19 = v11
	v20 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v55 = int32(0)
	goto L1
L5:
	;
	if v19&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v26 = F_my_uca_strnncollsp_nchars_onelevel_utf8mb3(m, l0, v24+v20, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v34 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
	if v34 != 0 {
		v19 = v34
		v20 = v20 + int32(40)
		goto L5
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v26 != 0 {
		v55 = v26
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = l4 + l5
	v28 = l6
	v32 = l6
	goto L2
L1:
	;
	m.G0 = v12 + int32(80)
	return v83
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	F_my_uca_scanner_next_pad_trim_ucs2(m, v12+int32(12), v12+int32(56), v12+int32(24), v28, l7, v12+int32(20))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v83 = int32(0)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_ucs2(m, v12+int32(12), v12+int32(32), v12+int32(24), v32, l7, v12+int32(20))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v62 = v50 - v61
	if v62 != 0 {
		v83 = v62
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v63 == int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L3
L9:
	;
	if l7&int32(1) == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v28 = v28 - v49
	v32 = v32 - v79
	goto L2
L12:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v70&int32(131072) == int32(0) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(v28) < base.Ui32(v32) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v83 = int32(-1)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v28) <= base.Ui32(v32) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v83 = int32(1)
	goto L1
}
func F_my_uca_strnncollsp_nchars_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = l4 + l5
	v28 = l6
	v32 = l6
	goto L2
L1:
	;
	m.G0 = v12 + int32(80)
	return v83
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	F_my_uca_scanner_next_pad_trim_utf32(m, v12+int32(12), v12+int32(56), v12+int32(24), v28, l7, v12+int32(20))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v83 = int32(0)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_utf32(m, v12+int32(12), v12+int32(32), v12+int32(24), v32, l7, v12+int32(20))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v62 = v50 - v61
	if v62 != 0 {
		v83 = v62
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if v63 == int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L3
L9:
	;
	if l7&int32(1) == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v28 = v28 - v49
	v32 = v32 - v79
	goto L2
L12:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v70&int32(131072) == int32(0) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(v28) < base.Ui32(v32) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v83 = int32(-1)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v28) <= base.Ui32(v32) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v83 = int32(1)
	goto L1
}
func F_my_uca_strnncollsp_nchars_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v9 = F_my_uca_strnncollsp_nchars_onelevel_ucs2(m, l0, v8, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_my_uca_strnncollsp_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l4 + l5
	goto L1
L1:
	;
	v35 = F_my_uca_scanner_next_ucs2(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if v35 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	v43 = F_my_uca_scanner_next_ucs2(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v35 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v35 == v43 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	m.G0 = v10 - int32(-64)
	return v118
L10:
	;
	if int32(0) <= v35 {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	if int32(0) <= v43 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59<<(uint(int32(6))%32))), 0, 2))))
	v66 = v35
	goto L13
L13:
	;
	if v66 != v63 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v118 = int32(0)
	goto L9
L15:
	;
	v118 = v66 - v63
	goto L9
L16:
	;
	goto L17
L17:
	;
	v78 = F_my_uca_scanner_next_ucs2(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if int32(0) < v78 {
		v66 = v78
		goto L13
	} else {
		goto L19
	}
L19:
	;
	goto L14
L20:
	;
	v118 = v35 - v43
	goto L9
L21:
	;
	if v43 <= int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v93<<(uint(int32(6))%32))), 0, 2))))
	v102 = v43
	goto L23
L23:
	;
	if v97 != v102 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v118 = int32(0)
	goto L9
L25:
	;
	v118 = v97 - v102
	goto L9
L26:
	;
	goto L27
L27:
	;
	v112 = F_my_uca_scanner_next_ucs2(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L28
	}
L28:
	;
	if int32(0) < v112 {
		v102 = v112
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L24
}
func F_my_uca_strnxfrm_multilevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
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
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	v9 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v26 = l2 + l3
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	if v27 == v9 {
		v105 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l7&int32(128) == int32(0) {
		v123 = v105
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v35 = v27
	v40 = l2
	v42 = v26
	v45 = v9
	v46 = v9
	goto L3
L3:
	;
	if v35&int32(1) == int32(0) {
		v87 = v40
		v88 = v42
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v105 = v87
	goto L1
L5:
	;
	v93 = int32(1)
	v96 = int32(base.Ui32(v35) >> (uint(v93) % 32))
	if v96 != 0 {
		v35 = v96
		v40 = v87
		v42 = v88
		v45 = v45 + int32(40)
		v46 = v46 + v93
		goto L3
	} else {
		goto L25
	}
L6:
	;
	if int32(base.Ui32(l7)>>(uint(v46)%32))&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v57 = int32(0)
	goto L9
L8:
	;
	v57 = l7 & int32(63)
	goto L9
L9:
	;
	if v57 != 0 {
		v87 = v40
		v88 = v42
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v59 = v58 + v45
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	if v60&int32(2) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71 + v72
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v75 | v76
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v80 = v40 + v79
	v84 = int32(base.Ui32(v75&int32(2)) >> (uint(int32(1)) % 32))
	if v84 != 0 {
		v105 = v80
		goto L1
	} else {
		goto L18
	}
L12:
	;
	F_my_uca_strnxfrm_nopad_onelevel_utf8mb4(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	F_my_uca_strnxfrm_onelevel_utf8mb4(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L17
	}
L15:
	;
	return
L16:
	;
	goto L11
L17:
	;
	goto L11
L18:
	;
	if v84 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v85 = v42
	goto L21
L20:
	;
	v85 = v80
	goto L21
L21:
	;
	if v75 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v86 = v85
	goto L24
L23:
	;
	v86 = v42
	goto L24
L24:
	;
	v87 = v80
	v88 = v86
	goto L5
L25:
	;
	goto L4
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v123 - l2
	m.G0 = v20 + int32(16)
	return
L27:
	;
	if base.Ui32(v26) <= base.Ui32(v105) {
		v123 = v105
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v119 = v26 - v105
	if v119 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryFill(m, v105, int32(0), v119)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v123 = v26
	goto L26
}
func F_my_uca_strnxfrm_nopad_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v161 int32
	_ = v161
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310, v310__h uint64
	_, _ = v310, v310__h
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v318, v318__h uint64
	_, _ = v318, v318__h
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = l4
	v25 = l2 + l3
	F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m, l0, l1, v23, l2, v25, v21+int32(12), l5, l6)
	mBase = m.M
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l7&int32(64) == int32(0) {
		v174 = v29
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
		if v34 == int32(0) {
			v174 = v29
		} else {
			v39 = int32(base.Ui32(l3-v29) >> (uint(int32(1)) % 32))
			v40 = base.B2i32(base.Ui32(v39) < base.Ui32(v34))
			if base.Ui32(v39) < base.Ui32(v34) {
				v41 = v39
			} else {
				v41 = v34
			}
			if v39 == int32(0) {
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(24))), 0, 4)))
				if v50 == int32(1) {
					v53 = int32(32)
				} else {
					v53 = int32(2)
				}
				if v50 != 0 {
					v55 = v53
				} else {
					v55 = int32(512)
				}
				v57 = int32(base.Ui32(v55) >> (uint(int32(8)) % 32))
				v58 = l2 + v29
				if base.Ui32(v41) < base.Ui32(int32(16)) {
					v100 = v58
					v103 = v41
					v118 = v100
					v121 = v103
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v57)
						v136 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v136)), 0, 1))) = uint8(v55)
						v142 = v121 - v136
						if v142 != 0 {
							v118 = v118 + int32(2)
							v121 = v142
							continue
						} else {
							break
						}
						break
					}
				} else {
					v66, v66__h = base.Simd_p_fx208(m, v57, v55)
					v68 = v41 & int32(2147483632)
					v78 = v68
					v80 = v58
					for {
						base.Simd_p_v128_store(m, v80, int32(0), v66, v66__h)
						v92 = int32(16)
						base.Simd_p_v128_store(m, v80, v92, v66, v66__h)
						v97 = v78 - v92
						if v97 != 0 {
							v78 = v97
							v80 = v80 + int32(32)
							continue
						} else {
							break
						}
						break
					}
					if v41 == v68 {
					} else {
						v100 = v58 + v68<<(uint(int32(1))%32)
						v103 = v41 & int32(15)
						v118 = v100
						v121 = v103
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v57)
							v136 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v136)), 0, 1))) = uint8(v55)
							v142 = v121 - v136
							if v142 != 0 {
								v118 = v118 + int32(2)
								v121 = v142
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
			v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v161 | v40
			v174 = v29 + v41<<(uint(int32(1))%32)
		}
	}
	v183 = l2 + v174
	v190 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		if v190 != 0 {
			v194 = v183 - int32(1)
			if base.Ui32(v194) < base.Ui32(l2) {
			} else {
				v196 = l2
				v200 = v194
				for {
					v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
					v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
					v206 = int32(-1)
					v207 = v205 ^ v206
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))) = uint8(v207)
					v210 = v204 ^ v206
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))) = uint8(v210)
					v212 = int32(1)
					v213 = v196 + v212
					v215 = v200 - v212
					if base.Ui32(v213) <= base.Ui32(v215) {
						v196 = v213
						v200 = v215
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(v183) <= base.Ui32(l2) {
			} else {
				v218 = v183 - l2
				if base.Ui32(v218) < base.Ui32(int32(16)) {
					v246 = l2
					v254 = v246
					for {
						v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
						v260 = v258 ^ int32(-1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v260)
						v263 = v254 + int32(1)
						if v263 != v183 {
							v254 = v263
							continue
						} else {
							break
						}
						break
					}
				} else {
					v222 = v218 & int32(-16)
					v224 = l2
					v226 = v222
					for {
						v232 = int32(0)
						base.Simd_p_fx3(m, v224)
						v237 = int32(16)
						v240 = v226 - v237
						if v240 != 0 {
							v224 = v224 + v237
							v226 = v240
							continue
						} else {
							break
						}
						break
					}
					if v218 == v222 {
					} else {
						v246 = l2 + v222
						v254 = v246
						for {
							v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
							v260 = v258 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v260)
							v263 = v254 + int32(1)
							if v263 != v183 {
								v254 = v263
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		}
	} else {
		if v190 == int32(0) {
		} else {
			v268 = v183 - int32(1)
			if base.Ui32(v268) <= base.Ui32(l2) {
			} else {
				v273 = v183 - int32(2)
				v275 = l2 + int32(1)
				if base.Ui32(v275) < base.Ui32(v273) {
					v277 = v273
				} else {
					v277 = v275
				}
				v278 = l2 ^ int32(-1) + v277
				v280 = base.B2i32(v278 != int32(0))
				v282 = int32(1)
				v284 = int32(base.Ui32(v278-v280)>>(uint(v282)%32)) + v280
				v286 = v284 + v282
				if base.Ui32(v286) < base.Ui32(int32(32)) {
					v329 = l2
					v332 = v268
					v337 = v329
					v340 = v332
					for {
						v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
						v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
						v348 = int32(1)
						v349 = v337 + v348
						v351 = v340 - v348
						if base.Ui32(v349) < base.Ui32(v351) {
							v337 = v349
							v340 = v351
							continue
						} else {
							break
						}
						break
					}
				} else {
					if base.Ui32(v183) <= base.Ui32(l2) {
						v298 = v286 & int32(-16)
						v301 = l2
						v303 = v183 - int32(16)
						v304 = v298
						for {
							v309 = int32(0)
							v313, v313__h = 0x8090a0b0c0d0e0f, 0x1020304050607
							v310, v310__h, v312, v312__h, v314, v314__h, v318, v318__h = base.Simd_p_fx6(m, v303, v309, v301, v313, v313__h)
							v321 = int32(16)
							v326 = v304 - v321
							if v326 != 0 {
								v301 = v301 + v321
								v303 = v303 - v321
								v304 = v326
								continue
							} else {
								break
							}
							break
						}
						if v286 == v298 {
						} else {
							v329 = l2 + v298
							v332 = v268 - v298
							v337 = v329
							v340 = v332
							for {
								v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
								v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
								v348 = int32(1)
								v349 = v337 + v348
								v351 = v340 - v348
								if base.Ui32(v349) < base.Ui32(v351) {
									v337 = v349
									v340 = v351
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(v275+v284) <= base.Ui32(v183+(v284^int32(-1))) {
							v298 = v286 & int32(-16)
							v301 = l2
							v303 = v183 - int32(16)
							v304 = v298
							for {
								v309 = int32(0)
								v313, v313__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v310, v310__h, v312, v312__h, v314, v314__h, v318, v318__h = base.Simd_p_fx6(m, v303, v309, v301, v313, v313__h)
								v321 = int32(16)
								v326 = v304 - v321
								if v326 != 0 {
									v301 = v301 + v321
									v303 = v303 - v321
									v304 = v326
									continue
								} else {
									break
								}
								break
							}
							if v286 == v298 {
							} else {
								v329 = l2 + v298
								v332 = v268 - v298
								v337 = v329
								v340 = v332
								for {
									v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
									v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
									v348 = int32(1)
									v349 = v337 + v348
									v351 = v340 - v348
									if base.Ui32(v349) < base.Ui32(v351) {
										v337 = v349
										v340 = v351
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v329 = l2
							v332 = v268
							v337 = v329
							v340 = v332
							for {
								v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
								v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v345)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v344)
								v348 = int32(1)
								v349 = v337 + v348
								v351 = v340 - v348
								if base.Ui32(v349) < base.Ui32(v351) {
									v337 = v349
									v340 = v351
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			}
		}
	}
	if l7&int32(128) == int32(0) {
		v372 = v183
	} else {
		if base.Ui32(l3) <= base.Ui32(v174) {
			v372 = v183
		} else {
			v366 = l3 - v174
			if v366 == int32(0) {
				v372 = v25
			} else {
				base.MemoryFill(m, v183, int32(0), v366)
				v372 = v25
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v372 - l2
	m.G0 = v21 + int32(16)
	return
}
func F_my_uca_strnxfrm_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v290 int32
	_ = v290
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v444, v444__h uint64
	_, _ = v444, v444__h
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_utf32(m, v20+int32(8), v20)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v149
	if l8&int32(64) == int32(0) {
		v302 = v149
		goto L25
	} else {
		goto L26
	}
L2:
	;
	if base.Ui32(v38) < base.Ui32(l4) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	return
L4:
	;
	if v31 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v104 = l5
	v116 = l3
	goto L7
L6:
	;
	if l5 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v118 = v117 - l6
	v119 = v116 - l3
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v121 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v104 = v42 - int32(1)
	v116 = v38 + int32(2)
	goto L7
L9:
	;
	v38 = l3
	v42 = l5
	v44 = v31
	goto L12
L10:
	;
	v74 = l3
	goto L11
L11:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = int32(0)
	v146 = v90 - l6
	v149 = v74 - l3
	v156 = int32(2)
	goto L1
L12:
	;
	if base.Ui32(l4-int32(1)) <= base.Ui32(v38) {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v74 = v70
	goto L11
L14:
	;
	v55 = int32(8)
	v61 = v44<<(uint(v55)%32) | int32(base.Ui32(v44&int32(65280))>>(uint(v55)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v61)
	v65 = F_my_uca_scanner_next_utf32(m, v20+v55, v20)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if v65 <= int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v70 = v38 + int32(2)
	v72 = v42 - int32(1)
	if v72 != 0 {
		v38 = v70
		v42 = v72
		v44 = v65
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v122 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v120 + v122
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v126 != 0 {
		v144 = v104
		v146 = v118
		v149 = v119
		v156 = v122
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v144 = v104
	v146 = v118
	v149 = v119
	v156 = int32(0)
	goto L1
L21:
	;
	goto L20
L22:
	;
	v130 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v130)
	v134 = v38 + int32(1)
	goto L24
L23:
	;
	v134 = v38
	goto L24
L24:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = v42
	v146 = v135 - l6
	v149 = v134 - l3
	v156 = int32(2)
	goto L1
L25:
	;
	v309 = l3 + v302
	v316 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L46
	} else {
		goto L47
	}
L26:
	;
	if v144 == int32(0) {
		v302 = v149
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v166 = l3 + v149
	v169 = int32(base.Ui32(l4-v166) >> (uint(int32(1)) % 32))
	v170 = base.B2i32(base.Ui32(v169) < base.Ui32(v144))
	if base.Ui32(v169) < base.Ui32(v144) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v171 = v169
	goto L30
L29:
	;
	v171 = v144
	goto L30
L30:
	;
	if v169 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156 | v170
	v290 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v290
	v302 = v290
	goto L25
L32:
	;
	v176 = int32(8)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v176)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v183<<(uint(int32(6))%32))), 0, 2))))
	v189 = int32(base.Ui32(v187) >> (uint(v176) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v247 = v230
	v251 = v234
	goto L41
L34:
	;
	v230 = v166
	v234 = v171
	goto L33
L35:
	;
	goto L36
L36:
	;
	v197, v197__h = base.Simd_p_fx208(m, v189, v187)
	v199 = v171 & int32(2147483632)
	v210 = v166
	v214 = v199
	goto L37
L37:
	;
	base.Simd_p_v128_store(m, v210, int32(0), v197, v197__h)
	v222 = int32(16)
	base.Simd_p_v128_store(m, v210, v222, v197, v197__h)
	v227 = v214 - v222
	if v227 != 0 {
		v210 = v210 + int32(32)
		v214 = v227
		goto L37
	} else {
		goto L39
	}
L38:
	;
	if v171 == v199 {
		goto L31
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v230 = v166 + v199<<(uint(int32(1))%32)
	v234 = v171 & int32(15)
	goto L33
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v189)
	v264 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v264)), 0, 1))) = uint8(v187)
	v270 = v251 - v264
	if v270 != 0 {
		v247 = v247 + int32(2)
		v251 = v270
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L31
L43:
	;
	goto L42
L44:
	;
	m.G0 = v20 + int32(32)
	return
L45:
	;
	goto L44
L46:
	;
	if v316 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	if v316 == int32(0) {
		goto L45
	} else {
		goto L68
	}
L49:
	;
	v320 = v309 - int32(1)
	if base.Ui32(v320) < base.Ui32(l3) {
		goto L45
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L56
	}
L52:
	;
	v322 = l3
	v326 = v320
	goto L53
L53:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v332 = int32(-1)
	v333 = v331 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v333)
	v336 = v330 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))) = uint8(v336)
	v338 = int32(1)
	v339 = v322 + v338
	v341 = v326 - v338
	if base.Ui32(v339) <= base.Ui32(v341) {
		v322 = v339
		v326 = v341
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L45
L55:
	;
	goto L54
L56:
	;
	v344 = v309 - l3
	if base.Ui32(v344) < base.Ui32(int32(16)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v380 = v372
	goto L65
L58:
	;
	v372 = l3
	goto L57
L59:
	;
	goto L60
L60:
	;
	v348 = v344 & int32(-16)
	v350 = l3
	v352 = v348
	goto L61
L61:
	;
	v358 = int32(0)
	base.Simd_p_fx3(m, v350)
	v363 = int32(16)
	v366 = v352 - v363
	if v366 != 0 {
		v350 = v350 + v363
		v352 = v366
		goto L61
	} else {
		goto L63
	}
L62:
	;
	if v344 == v348 {
		goto L45
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v372 = l3 + v348
	goto L57
L65:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	v386 = v384 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))) = uint8(v386)
	v389 = v380 + int32(1)
	if v389 != v309 {
		v380 = v389
		goto L65
	} else {
		goto L67
	}
L66:
	;
	goto L45
L67:
	;
	goto L66
L68:
	;
	v394 = v309 - int32(1)
	if base.Ui32(v394) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L69
	}
L69:
	;
	v399 = v309 - int32(2)
	v401 = l3 + int32(1)
	if base.Ui32(v401) < base.Ui32(v399) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v463 = v455
	v466 = v458
	goto L84
L71:
	;
	v403 = v399
	goto L73
L72:
	;
	v403 = v401
	goto L73
L73:
	;
	v404 = l3 ^ int32(-1) + v403
	v406 = base.B2i32(v404 != int32(0))
	v408 = int32(1)
	v410 = int32(base.Ui32(v404-v406)>>(uint(v408)%32)) + v406
	v412 = v410 + v408
	if base.Ui32(v412) < base.Ui32(int32(32)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v455 = l3
	v458 = v394
	goto L70
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v424 = v412 & int32(-16)
	v427 = l3
	v429 = v309 - int32(16)
	v430 = v424
	goto L80
L78:
	;
	if base.Ui32(v401+v410) <= base.Ui32(v309+(v410^int32(-1))) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v455 = l3
	v458 = v394
	goto L70
L80:
	;
	v435 = int32(0)
	v439, v439__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v429, v427, v439, v439__h)
	v447 = int32(16)
	v452 = v430 - v447
	if v452 != 0 {
		v427 = v427 + v447
		v429 = v429 - v447
		v430 = v452
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v412 == v424 {
		goto L45
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v455 = l3 + v424
	v458 = v394 - v424
	goto L70
L84:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))) = uint8(v471)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))) = uint8(v470)
	v474 = int32(1)
	v475 = v463 + v474
	v477 = v466 - v474
	if base.Ui32(v475) < base.Ui32(v477) {
		v463 = v475
		v466 = v477
		goto L84
	} else {
		goto L86
	}
L85:
	;
	goto L45
L86:
	;
	goto L85
}
