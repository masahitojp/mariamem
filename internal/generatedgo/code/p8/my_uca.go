package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_can_be_contraction_tail(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+l1&int32(4095))), 0, 1))))
	return v7 & int32(2)
}
func F_my_uca_hash_sort_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v187 int32
	_ = v187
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2 + l3
	v36 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v12+v17, v12)
	mBase = m.M
	if v36 <= int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return
L2:
	;
	v40 = v28 & int32(255)
	v42 = int32(base.Ui32(v28) >> (uint(int32(8)) % 32))
	v44 = v36
	goto L3
L3:
	;
	if v44 == v28 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	v56 = int32(0)
	goto L8
L6:
	;
	v127 = v44
	goto L7
L7:
	;
	v136 = int32(base.Ui32(v127) >> (uint(int32(8)) % 32))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v137 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L8:
	;
	v65 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v12+int32(8), v12)
	mBase = m.M
	if v65 <= int32(0) {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v75 = v56 ^ int32(-1)
	goto L12
L10:
	;
	if v65 == v28 {
		v56 = v56 + int32(1)
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v82 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v127 = v65
	goto L7
L14:
	;
	v125 = v75 + int32(1)
	if v125 != 0 {
		v75 = v125
		goto L12
	} else {
		goto L23
	}
L15:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108 + int32(3)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v108+v112&int32(63))*v40 + v112<<(uint(int32(8))%32) ^ v112
	goto L14
L16:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v85 + int32(3)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v85+v89&int32(63))*v42 + v89<<(uint(int32(8))%32) ^ v89
	goto L15
L17:
	;
	goto L18
L18:
	;
	m.T0[v82].(func(*base.Module, int32, int32))(m, l0, v42)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v101 == int32(0) {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	m.T0[v101].(func(*base.Module, int32, int32))(m, l0, v40)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	goto L13
L24:
	;
	v187 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v12+int32(8), v12)
	mBase = m.M
	if int32(0) < v187 {
		v44 = v187
		goto L3
	} else {
		goto L32
	}
L25:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v166 + int32(3)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v166+v170&int32(63))*(v127&int32(255)) + v170<<(uint(int32(8))%32) ^ v170
	goto L24
L26:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v140 + int32(3)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v140+v144&int32(63))*v136 + v144<<(uint(int32(8))%32) ^ v144
	goto L25
L27:
	;
	goto L28
L28:
	;
	m.T0[v137].(func(*base.Module, int32, int32))(m, l0, v136)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L19
	} else {
		goto L29
	}
L29:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v156 == int32(0) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	m.T0[v156].(func(*base.Module, int32, int32))(m, l0, v127&int32(255))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	goto L24
L32:
	;
	goto L4
}
func F_my_uca_hash_sort_nopad_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v17
	v21 = F_my_uca_scanner_next_utf16(m, v9+int32(8), v9)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if int32(0) < v21 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v21
	goto L6
L4:
	;
	goto L5
L5:
	;
	m.G0 = v9 + int32(32)
	return
L6:
	;
	v32 = int32(base.Ui32(v27) >> (uint(int32(8)) % 32))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v33 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L5
L8:
	;
	v83 = F_my_uca_scanner_next_utf16(m, v9+int32(8), v9)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L16
	}
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v62 + int32(3)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v62+v66&int32(63))*(v27&int32(255)) + v66<<(uint(int32(8))%32) ^ v66
	goto L8
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v36 + int32(3)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v36+v40&int32(63))*v32 + v40<<(uint(int32(8))%32) ^ v40
	goto L9
L11:
	;
	goto L12
L12:
	;
	m.T0[v33].(func(*base.Module, int32, int32))(m, l0, v32)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v52 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	m.T0[v52].(func(*base.Module, int32, int32))(m, l0, v27&int32(255))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	if int32(0) < v83 {
		v27 = v83
		goto L6
	} else {
		goto L17
	}
L17:
	;
	goto L7
}
func F_my_uca_hash_sort_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2 + l3
	v36 = F_my_uca_scanner_next_utf32(m, v12+v17, v12)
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
	v66 = F_my_uca_scanner_next_utf32(m, v12+int32(8), v12)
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
	v189 = F_my_uca_scanner_next_utf32(m, v12+int32(8), v12)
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
func F_my_uca_level_booster_simple_prefix_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	v4 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = v14 - v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v19 = v17 - v18
	if base.Ui32(v16) < base.Ui32(v19) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v154
L2:
	;
	v21 = v16
	goto L4
L3:
	;
	v21 = v19
	goto L4
L4:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v21) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v25 = l2 + int32(655360)
	v29 = v18
	v31 = v21
	goto L8
L6:
	;
	v101 = v18
	v103 = v21
	goto L7
L7:
	;
	if v103 == int32(0) {
		v154 = v4
		goto L1
	} else {
		goto L20
	}
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	v45 = int32(2)
	v47 = v25 + v40<<(uint(int32(10))%32) + v44<<(uint(v45)%32)
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))))
	v50 = v48 << (uint(int32(16)) % 32)
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45)), 0, 2))))
	v54 = v50 | v53
	if v54 == int32(0) {
		v154 = v4
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v101 = v92
	v103 = v95
	goto L7
L10:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1, 1))))
	v62 = int32(2)
	v64 = v25 + v57<<(uint(int32(10))%32) + v61<<(uint(v62)%32)
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
	v67 = v65 << (uint(int32(16)) % 32)
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v62)), 0, 2))))
	v71 = v67 | v70
	if v71 != v54 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v71 == int32(0) {
		v154 = v4
		goto L1
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v87 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v39 + v87
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v92 = v90 + v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v92
	v95 = v31 - v87
	if base.Ui32(int32(1)) < base.Ui32(v95) {
		v29 = v92
		v31 = v95
		goto L8
	} else {
		goto L19
	}
L14:
	;
	v76 = int32(0)
	if base.B2i32(v50 == v67)&base.B2i32(base.B2i32(v53 == v76) != base.B2i32(v70 == v76)) != 0 {
		v154 = v4
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(v54) < base.Ui32(v71) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v85 = int32(-1)
	goto L18
L17:
	;
	v85 = int32(1)
	goto L18
L18:
	;
	return v85
L19:
	;
	goto L9
L20:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v113-v114 != int32(1) {
		v154 = v4
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v118-v101 != int32(1) {
		v154 = v4
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v123 = l2 + int32(917504)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v124<<(uint(int32(1))%32))), 0, 2))))
	if v128 == int32(0) {
		v154 = v4
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v131<<(uint(int32(1))%32))), 0, 2))))
	if v135 == int32(0) {
		v154 = v4
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v138 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v114 + v138
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v141 + v138
	v154 = v128 - v135
	goto L1
}
func F_my_uca_strnncoll_multilevel_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v462 int32
	_ = v462
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v693 int32
	_ = v693
	v7 = int32(0)
	v15 = m.G0
	v17 = v15 + int32(-64)
	m.G0 = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if l5 == v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v25)
	goto L1
L4:
	;
	m.G0 = v17 - int32(-64)
	return v693
L5:
	;
	v38 = v19
	v39 = v7
	goto L8
L6:
	;
	goto L7
L7:
	;
	v693 = int32(0)
	goto L4
L8:
	;
	if v38&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v670 = int32(1)
	v673 = int32(base.Ui32(v38) >> (uint(v670) % 32))
	if v673 != 0 {
		v38 = v673
		v39 = v39 + v670
		goto L8
	} else {
		goto L151
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = l1
	v50 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = l0
	v59 = v47 + v39*int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v59
	goto L12
L12:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	if v76 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if l5 != 0 {
		goto L146
	} else {
		goto L147
	}
L14:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v361 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 2))))
	if v361 != 0 {
		goto L81
	} else {
		goto L82
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v75 + int32(2)
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	if v80 != 0 {
		v353 = v80
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = int32(0)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 20, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v15+int32(-4), v86, v87)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	return int32(0)
L20:
	;
	if int32(0) < v90 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v98 = v90
	goto L24
L22:
	;
	goto L23
L23:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
	if base.Ui32(v338) <= base.Ui32(v337) {
		v353 = int32(-1)
		goto L14
	} else {
		goto L76
	}
L24:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v110 + v98
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if base.Ui32(v114) < base.Ui32(v113) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = int32(13654112)
	v353 = int32(65533)
	goto L14
L27:
	;
	goto L28
L28:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	if v119 == int32(0) {
		v139 = v113
		goto L32
	} else {
		goto L33
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = int32(0)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 20, 4)))
	v318 = m.T0[v317].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v15+int32(-4), v314, v315)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L19
	} else {
		goto L74
	}
L30:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v144)), 0, 1))))
	v302 = v150 + v141*v298<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v302 + int32(2)
	v306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 2))))
	if v306 != 0 {
		v353 = v306
		goto L14
	} else {
		goto L73
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v136 + int32(26)
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 2))))
	if v293 == int32(0) {
		goto L29
	} else {
		goto L72
	}
L32:
	;
	v141 = v139 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v141
	v144 = int32(base.Ui32(v139) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v144<<(uint(int32(2))%32))), 0, 4)))
	if v150 != 0 {
		goto L30
	} else {
		goto L37
	}
L33:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v113&int32(4095))), 0, 1))))
	if v126&int32(129) == int32(0) {
		v139 = v113
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v136 = F_my_uca_context_weight_find(m, v15+int32(-28), v15+int32(-60), v113, int32(6))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L19
	} else {
		goto L35
	}
L35:
	;
	if v136 != 0 {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v139 = v138
	goto L32
L37:
	;
	v152 = v15 + int32(-28)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-60))), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 24, 4)))
	switch v157 {
	case 0:
		goto L44
	case 1:
		goto L43
	case 2:
		goto L42
	default:
		goto L41
	}
L38:
	;
	v353 = v289
	goto L14
L39:
	;
	v277 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 14, 2))) = uint16(v277)
	v280 = v275 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 2))) = uint16(v280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v15 + int32(-16)
	v289 = v276 & int32(65535)
	goto L38
L40:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) | int32(64320)
	goto L39
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(13654112)
	v289 = int32(0)
	goto L38
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(13654112)
	v289 = int32(2)
	goto L38
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(13654112)
	v289 = int32(32)
	goto L38
L44:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 20, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4)))
	v162 = v158 + v159<<(uint(int32(8))%32)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-56))), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(56))), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v171) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179<<(uint(int32(1))%32))), 13654136, 2))))
	v275 = v259
	v276 = int32(64321)
	goto L39
L46:
	;
	if base.Ui32(v162-int32(19968)) < base.Ui32(int32(20992)) {
		goto L40
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if base.Ui32(v162-int32(19968)) < base.Ui32(int32(20902)) {
		goto L66
	} else {
		goto L67
	}
L49:
	;
	v179 = v162 - int32(64014)
	if base.B2i32(base.Ui32(v179) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v179)%32))&int32(1)) != 0 {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v162, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if base.B2i32(v162&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v162-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) + int32(64384)
	goto L39
L53:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v162-int32(183970)) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v162-int32(191457)) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	if base.Ui32(v162-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L52
L57:
	;
	v275 = v162 + int32(4096)
	v276 = int32(64256)
	goto L39
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v162-int32(111360)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v275 = v162 + int32(20112)
	v276 = int32(64257)
	goto L39
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v162-int32(101632)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v275 = v162 + int32(29952)
	v276 = int32(64258)
	goto L39
L64:
	;
	goto L65
L65:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) + int32(64448)
	goto L39
L66:
	;
	v250 = int32(64320)
	goto L68
L67:
	;
	v250 = int32(64448)
	goto L68
L68:
	;
	if base.Ui32(v162-int32(13312)) < base.Ui32(int32(6582)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v255 = int32(64384)
	goto L71
L70:
	;
	v255 = v250
	goto L71
L71:
	;
	v275 = v162
	v276 = int32(base.Ui32(v162)>>(uint(int32(15))%32)) + v255
	goto L39
L72:
	;
	v353 = v293
	goto L14
L73:
	;
	goto L29
L74:
	;
	if int32(0) < v318 {
		v98 = v318
		goto L24
	} else {
		goto L75
	}
L75:
	;
	goto L25
L76:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v341 = v337 + v340
	if base.Ui32(v338) < base.Ui32(v341) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v343 = v338
	goto L79
L78:
	;
	v343 = v341
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v343
	v353 = int32(65535)
	goto L14
L80:
	;
	if base.B2i32(v631 == v353)&base.B2i32(int32(0) < v353) != 0 {
		goto L12
	} else {
		goto L145
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v360 + int32(2)
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 2))))
	if v365 != 0 {
		v631 = v365
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = int32(0)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 20, 4)))
	v375 = m.T0[v374].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v15+int32(-4), v371, v372)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L19
	} else {
		goto L85
	}
L84:
	;
	goto L83
L85:
	;
	if int32(0) < v375 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v381 = v375
	goto L89
L87:
	;
	goto L88
L88:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if base.Ui32(v621) <= base.Ui32(v620) {
		v631 = int32(-1)
		goto L80
	} else {
		goto L141
	}
L89:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v393 + v381
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if base.Ui32(v397) < base.Ui32(v396) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(13654112)
	v631 = int32(65533)
	goto L80
L92:
	;
	goto L93
L93:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	if v402 == int32(0) {
		v422 = v396
		goto L97
	} else {
		goto L98
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = int32(0)
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 20, 4)))
	v601 = m.T0[v600].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v15+int32(-4), v597, v598)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L19
	} else {
		goto L139
	}
L95:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579+v427)), 0, 1))))
	v585 = v433 + v424*v581<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v585 + int32(2)
	v589 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 2))))
	if v589 != 0 {
		v631 = v589
		goto L80
	} else {
		goto L138
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v419 + int32(26)
	v576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 24, 2))))
	if v576 == int32(0) {
		goto L94
	} else {
		goto L137
	}
L97:
	;
	v424 = v422 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v424
	v427 = int32(base.Ui32(v422) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v427
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429+v427<<(uint(int32(2))%32))), 0, 4)))
	if v433 != 0 {
		goto L95
	} else {
		goto L102
	}
L98:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v396&int32(4095))), 0, 1))))
	if v409&int32(129) == int32(0) {
		v422 = v396
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v419 = F_my_uca_context_weight_find(m, v15+int32(-52), v15+int32(-60), v396, int32(6))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L19
	} else {
		goto L100
	}
L100:
	;
	if v419 != 0 {
		goto L96
	} else {
		goto L101
	}
L101:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v422 = v421
	goto L97
L102:
	;
	v435 = v15 + int32(-52)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-60))), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 24, 4)))
	switch v440 {
	case 0:
		goto L109
	case 1:
		goto L108
	case 2:
		goto L107
	default:
		goto L106
	}
L103:
	;
	v631 = v572
	goto L80
L104:
	;
	v560 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 14, 2))) = uint16(v560)
	v563 = v558 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 12, 2))) = uint16(v563)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v15 + int32(-40)
	v572 = v559 & int32(65535)
	goto L103
L105:
	;
	v558 = v445
	v559 = int32(base.Ui32(v445)>>(uint(int32(15))%32)) | int32(64320)
	goto L104
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = int32(13654112)
	v572 = int32(0)
	goto L103
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = int32(13654112)
	v572 = int32(2)
	goto L103
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = int32(13654112)
	v572 = int32(32)
	goto L103
L109:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 20, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 16, 4)))
	v445 = v441 + v442<<(uint(int32(8))%32)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(-56))), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(56))), 0, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v454) {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462<<(uint(int32(1))%32))), 13654136, 2))))
	v558 = v542
	v559 = int32(64321)
	goto L104
L111:
	;
	if base.Ui32(v445-int32(19968)) < base.Ui32(int32(20992)) {
		goto L105
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	if base.Ui32(v445-int32(19968)) < base.Ui32(int32(20902)) {
		goto L131
	} else {
		goto L132
	}
L114:
	;
	v462 = v445 - int32(64014)
	if base.B2i32(base.Ui32(v462) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v462)%32))&int32(1)) != 0 {
		goto L110
	} else {
		goto L115
	}
L115:
	;
	__sv2, __sv2__h = base.Simd_p_fx2(m, v445, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if base.B2i32(v445&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v445-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L122
	} else {
		goto L123
	}
L117:
	;
	v558 = v445
	v559 = int32(base.Ui32(v445)>>(uint(int32(15))%32)) + int32(64384)
	goto L104
L118:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v445-int32(183970)) {
		goto L117
	} else {
		goto L119
	}
L119:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v445-int32(191457)) {
		goto L117
	} else {
		goto L120
	}
L120:
	;
	if base.Ui32(v445-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L116
	} else {
		goto L121
	}
L121:
	;
	goto L117
L122:
	;
	v558 = v445 + int32(4096)
	v559 = int32(64256)
	goto L104
L123:
	;
	goto L124
L124:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v445-int32(111360)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v558 = v445 + int32(20112)
	v559 = int32(64257)
	goto L104
L126:
	;
	goto L127
L127:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v445-int32(101632)) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v558 = v445 + int32(29952)
	v559 = int32(64258)
	goto L104
L129:
	;
	goto L130
L130:
	;
	v558 = v445
	v559 = int32(base.Ui32(v445)>>(uint(int32(15))%32)) + int32(64448)
	goto L104
L131:
	;
	v533 = int32(64320)
	goto L133
L132:
	;
	v533 = int32(64448)
	goto L133
L133:
	;
	if base.Ui32(v445-int32(13312)) < base.Ui32(int32(6582)) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v538 = int32(64384)
	goto L136
L135:
	;
	v538 = v533
	goto L136
L136:
	;
	v558 = v445
	v559 = int32(base.Ui32(v445)>>(uint(int32(15))%32)) + v538
	goto L104
L137:
	;
	v631 = v576
	goto L80
L138:
	;
	goto L94
L139:
	;
	if int32(0) < v601 {
		v381 = v601
		goto L89
	} else {
		goto L140
	}
L140:
	;
	goto L90
L141:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v624 = v620 + v623
	if base.Ui32(v621) < base.Ui32(v624) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v626 = v621
	goto L144
L143:
	;
	v626 = v624
	goto L144
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v626
	v631 = int32(65535)
	goto L80
L145:
	;
	goto L13
L146:
	;
	v650 = base.B2i32(v631 != v353) & base.B2i32(v631 < int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v650)
	if v650 == int32(1) {
		goto L10
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v655 = v353 - v631
	if v655 != 0 {
		v693 = v655
		goto L4
	} else {
		goto L150
	}
L149:
	;
	goto L148
L150:
	;
	goto L10
L151:
	;
	goto L9
}
func F_my_uca_strnncoll_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v178 int32
	_ = v178
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v14 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = l3 + l4
	v25 = v9 + int32(-24)
	v27 = v9 + int32(-48)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v41 = v39 - v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v44 = v42 - v43
	if base.Ui32(v41) < base.Ui32(v44) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v11 - int32(-64)
	return v239
L2:
	;
	if v196 != 0 {
		v239 = v196
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v196 = v178
	goto L2
L4:
	;
	v46 = v41
	goto L6
L5:
	;
	v46 = v44
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v46) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v50 = v28 + int32(655360)
	v54 = v43
	v56 = v46
	goto L10
L8:
	;
	v125 = v43
	v127 = v46
	goto L9
L9:
	;
	if v127 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1, 1))))
	v70 = int32(2)
	v72 = v50 + v65<<(uint(int32(10))%32) + v69<<(uint(v70)%32)
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))))
	v75 = v73 << (uint(int32(16)) % 32)
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v70)), 0, 2))))
	v79 = v75 | v78
	if v79 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v125 = v116
	v127 = v119
	goto L9
L12:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
	v87 = int32(2)
	v89 = v50 + v82<<(uint(int32(10))%32) + v86<<(uint(v87)%32)
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))))
	v92 = v90 << (uint(int32(16)) % 32)
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v87)), 0, 2))))
	v96 = v92 | v95
	if v96 != v79 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v96 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v111 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v64 + v111
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v116 = v114 + v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v116
	v119 = v56 - v111
	if base.Ui32(int32(1)) < base.Ui32(v119) {
		v54 = v116
		v56 = v119
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v101 = int32(0)
	if base.B2i32(v75 == v92)&base.B2i32(base.B2i32(v78 == v101) != base.B2i32(v95 == v101)) != 0 {
		v178 = v7
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v79) < base.Ui32(v96) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v110 = int32(-1)
	goto L20
L19:
	;
	v110 = int32(1)
	goto L20
L20:
	;
	v196 = v110
	goto L2
L21:
	;
	goto L11
L22:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v137-v138 != int32(1) {
		v178 = v7
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v142-v125 != int32(1) {
		v178 = v7
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v147 = v28 + int32(917504)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v148<<(uint(int32(1))%32))), 0, 2))))
	if v152 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v155<<(uint(int32(1))%32))), 0, 2))))
	if v159 == int32(0) {
		v178 = v7
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v162 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v138 + v162
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v165 + v162
	v178 = v152 - v159
	goto L3
L27:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	if base.Ui32(v198) <= base.Ui32(v197) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	if base.Ui32(v202) <= base.Ui32(v201) {
		v239 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v218 = v9 + int32(-56)
	v219 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v9+int32(-24), v218)
	mBase = m.M
	v224 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v9+int32(-48), v218)
	mBase = m.M
	if v219 <= int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if l5 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L33
L35:
	;
	if v219 == v224 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v228 = int32(0)
	v232 = base.B2i32(v219 != v224) & base.B2i32(v224 < v228)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v232)
	if v232 != 0 {
		v239 = v228
		goto L1
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v239 = v219 - v224
	goto L1
L40:
	;
	goto L39
}
func F_my_uca_strnncollsp_nchars_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v9 = F_my_uca_strnncollsp_nchars_onelevel_utf16(m, l0, v8, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_my_uca_strnncollsp_nchars_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v9 = F_my_uca_strnncollsp_nchars_onelevel_utf32(m, l0, v8, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F_my_uca_strnncollsp_nopad_multilevel_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v387 int32
	_ = v387
	var v398 int32
	_ = v398
	var v417 int32
	_ = v417
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = l1
	v18 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v18
	v26 = v10 + int32(-24)
	v28 = v10 + int32(-48)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v42 = v40 - v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v45 = v43 - v44
	if base.Ui32(v42) < base.Ui32(v45) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v12 - int32(-64)
	return v417
L2:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v251 = int32(base.Ui32(v249) >> (uint(int32(1)) % 32))
	if v251 != 0 {
		goto L41
	} else {
		goto L42
	}
L3:
	;
	if v197 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v197 = v179
	goto L3
L5:
	;
	v47 = v42
	goto L7
L6:
	;
	v47 = v45
	goto L7
L7:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v47) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v51 = v29 + int32(655360)
	v55 = v44
	v57 = v47
	goto L11
L9:
	;
	v126 = v44
	v128 = v47
	goto L10
L10:
	;
	if v128 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L23
	}
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	v71 = int32(2)
	v73 = v51 + v66<<(uint(int32(10))%32) + v70<<(uint(v71)%32)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 2))))
	v76 = v74 << (uint(int32(16)) % 32)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v71)), 0, 2))))
	v80 = v76 | v79
	if v80 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L13
	}
L12:
	;
	v126 = v117
	v128 = v120
	goto L10
L13:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))))
	v88 = int32(2)
	v90 = v51 + v83<<(uint(int32(10))%32) + v87<<(uint(v88)%32)
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	v93 = v91 << (uint(int32(16)) % 32)
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v88)), 0, 2))))
	v97 = v93 | v96
	if v97 != v80 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v97 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v112 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v65 + v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v117 = v115 + v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v117
	v120 = v57 - v112
	if base.Ui32(int32(1)) < base.Ui32(v120) {
		v55 = v117
		v57 = v120
		goto L11
	} else {
		goto L22
	}
L17:
	;
	v102 = int32(0)
	if base.B2i32(v76 == v93)&base.B2i32(base.B2i32(v79 == v102) != base.B2i32(v96 == v102)) != 0 {
		v179 = v6
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v80) < base.Ui32(v97) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v111 = int32(-1)
	goto L21
L20:
	;
	v111 = int32(1)
	goto L21
L21:
	;
	v197 = v111
	goto L3
L22:
	;
	goto L12
L23:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v138-v139 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v143-v126 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v148 = v29 + int32(917504)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v149<<(uint(int32(1))%32))), 0, 2))))
	if v153 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v156<<(uint(int32(1))%32))), 0, 2))))
	if v160 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v163 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v139 + v163
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v166 + v163
	v179 = v153 - v160
	goto L4
L28:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	if base.Ui32(v201) <= base.Ui32(v200) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v239 = v197
	goto L30
L30:
	;
	if v239 != 0 {
		v417 = v239
		goto L1
	} else {
		goto L40
	}
L31:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	if base.Ui32(v204) <= base.Ui32(v203) {
		goto L2
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l0
	goto L35
L34:
	;
	goto L33
L35:
	;
	v220 = v10 + int32(-56)
	v221 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v10+int32(-24), v220)
	mBase = m.M
	v226 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v10+int32(-48), v220)
	mBase = m.M
	if v221 <= int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v239 = v221 - v226
	goto L30
L37:
	;
	goto L36
L38:
	;
	if v221 == v226 {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	goto L2
L41:
	;
	v259 = v251
	v260 = int32(40)
	goto L44
L42:
	;
	goto L43
L43:
	;
	v417 = int32(0)
	goto L1
L44:
	;
	if v259&int32(1) != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v265 = v264 + v260
	v267 = m.G0
	v269 = v267 + int32(-64)
	m.G0 = v269
	v271 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 40, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 16, 4))) = v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 24, 4))) = l3 + l4
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 36, 4)))
	v286 = F_my_uca_level_booster_simple_prefix_cmp(m, v267+int32(-24), v267+int32(-48), v285)
	mBase = m.M
	if v286 != 0 {
		v387 = v286
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v398 = int32(base.Ui32(v259) >> (uint(int32(1)) % 32))
	if v398 != 0 {
		v259 = v398
		v260 = v260 + int32(40)
		goto L44
	} else {
		goto L80
	}
L49:
	;
	if v387 != 0 {
		v417 = v387
		goto L1
	} else {
		goto L79
	}
L50:
	;
	m.G0 = v269 - int32(-64)
	goto L49
L51:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 44, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 48, 4)))
	if base.Ui32(v288) <= base.Ui32(v287) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 20, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 24, 4)))
	if base.Ui32(v292) <= base.Ui32(v291) {
		v387 = int32(0)
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 12, 4))) = l0
	goto L56
L55:
	;
	goto L54
L56:
	;
	v307 = v267 + int32(-56)
	v308 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v267+int32(-24), v307)
	mBase = m.M
	v313 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v267+int32(-48), v307)
	mBase = m.M
	if v308 <= int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v308 <= int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	goto L57
L59:
	;
	if v308 == v313 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	if int32(0) <= v308 {
		goto L70
	} else {
		goto L71
	}
L62:
	;
	if int32(0) <= v313 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(8))), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(4))), 0, 4)))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))))
	v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v328<<(uint(int32(6))%32))), 0, 2))))
	v335 = v308
	goto L64
L64:
	;
	if v335 != v332 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v387 = v342
	goto L50
L66:
	;
	v387 = v335 - v332
	goto L50
L67:
	;
	goto L68
L68:
	;
	v342 = int32(0)
	v347 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v267+int32(-24), v267+int32(-56))
	mBase = m.M
	if v342 < v347 {
		v335 = v347
		goto L64
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	v387 = v308 - v313
	goto L50
L71:
	;
	if v313 <= int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(8))), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(4))), 0, 4)))
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v361<<(uint(int32(6))%32))), 0, 2))))
	v370 = v313
	goto L73
L73:
	;
	if v365 != v370 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v387 = v375
	goto L50
L75:
	;
	v387 = v365 - v370
	goto L50
L76:
	;
	goto L77
L77:
	;
	v375 = int32(0)
	v380 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v267+int32(-48), v267+int32(-56))
	mBase = m.M
	if v375 < v380 {
		v370 = v380
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L74
L79:
	;
	goto L48
L80:
	;
	goto L45
}
func F_my_uca_strnncollsp_nopad_multilevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v243 int32
	_ = v243
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v295 int32
	_ = v295
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = l1
	v18 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v18
	v26 = v10 + int32(-24)
	v28 = v10 + int32(-48)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v42 = v40 - v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v45 = v43 - v44
	if base.Ui32(v42) < base.Ui32(v45) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v12 - int32(-64)
	return v295
L2:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v255 = int32(base.Ui32(v253) >> (uint(int32(1)) % 32))
	if v255 != 0 {
		goto L44
	} else {
		goto L45
	}
L3:
	;
	if v197 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v197 = v179
	goto L3
L5:
	;
	v47 = v42
	goto L7
L6:
	;
	v47 = v45
	goto L7
L7:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v47) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v51 = v29 + int32(655360)
	v55 = v44
	v57 = v47
	goto L11
L9:
	;
	v126 = v44
	v128 = v47
	goto L10
L10:
	;
	if v128 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L23
	}
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	v71 = int32(2)
	v73 = v51 + v66<<(uint(int32(10))%32) + v70<<(uint(v71)%32)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 2))))
	v76 = v74 << (uint(int32(16)) % 32)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v71)), 0, 2))))
	v80 = v76 | v79
	if v80 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L13
	}
L12:
	;
	v126 = v117
	v128 = v120
	goto L10
L13:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))))
	v88 = int32(2)
	v90 = v51 + v83<<(uint(int32(10))%32) + v87<<(uint(v88)%32)
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	v93 = v91 << (uint(int32(16)) % 32)
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v88)), 0, 2))))
	v97 = v93 | v96
	if v97 != v80 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v97 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v112 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v65 + v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v117 = v115 + v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v117
	v120 = v57 - v112
	if base.Ui32(int32(1)) < base.Ui32(v120) {
		v55 = v117
		v57 = v120
		goto L11
	} else {
		goto L22
	}
L17:
	;
	v102 = int32(0)
	if base.B2i32(v76 == v93)&base.B2i32(base.B2i32(v79 == v102) != base.B2i32(v96 == v102)) != 0 {
		v179 = v6
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v80) < base.Ui32(v97) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v111 = int32(-1)
	goto L21
L20:
	;
	v111 = int32(1)
	goto L21
L21:
	;
	v197 = v111
	goto L3
L22:
	;
	goto L12
L23:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v138-v139 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v143-v126 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v148 = v29 + int32(917504)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v149<<(uint(int32(1))%32))), 0, 2))))
	if v153 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v156<<(uint(int32(1))%32))), 0, 2))))
	if v160 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v163 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v139 + v163
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v166 + v163
	v179 = v153 - v160
	goto L4
L28:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	if base.Ui32(v201) <= base.Ui32(v200) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v243 = v197
	goto L30
L30:
	;
	if v243 != 0 {
		v295 = v243
		goto L1
	} else {
		goto L43
	}
L31:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	if base.Ui32(v204) <= base.Ui32(v203) {
		goto L2
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l0
	goto L35
L34:
	;
	goto L33
L35:
	;
	v221 = F_my_uca_scanner_next_utf8mb4(m, v10+int32(-24), v10+int32(-56))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v243 = v221 - v229
	goto L30
L37:
	;
	goto L36
L38:
	;
	return int32(0)
L39:
	;
	v229 = F_my_uca_scanner_next_utf8mb4(m, v10+int32(-48), v10+int32(-56))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	if v221 <= int32(0) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	if v221 == v229 {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	goto L2
L44:
	;
	v263 = v255
	v264 = int32(40)
	goto L47
L45:
	;
	goto L46
L46:
	;
	v295 = int32(0)
	goto L1
L47:
	;
	if v263&int32(1) != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v270 = F_my_uca_strnncollsp_onelevel_utf8mb4(m, l0, v268+v264, l1, l2, l3, l4)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L38
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v276 = int32(base.Ui32(v263) >> (uint(int32(1)) % 32))
	if v276 != 0 {
		v263 = v276
		v264 = v264 + int32(40)
		goto L47
	} else {
		goto L54
	}
L52:
	;
	if v270 != 0 {
		v295 = v270
		goto L1
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	goto L48
}
func F_my_uca_strnncollsp_nopad_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v13 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l3 + l4
	goto L1
L1:
	;
	v36 = F_my_uca_scanner_next_utf32(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	m.G0 = v10 - int32(-64)
	return v36 - v44
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	v44 = F_my_uca_scanner_next_utf32(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v36 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v36 == v44 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
}
func F_my_uca_strnncollsp_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v12 = int32(13654112)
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
	v35 = F_my_uca_scanner_next_utf16(m, v8+int32(-24), v8+int32(-56))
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
	v43 = F_my_uca_scanner_next_utf16(m, v8+int32(-48), v8+int32(-56))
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
	v78 = F_my_uca_scanner_next_utf16(m, v8+int32(-24), v8+int32(-56))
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
	v112 = F_my_uca_scanner_next_utf16(m, v8+int32(-48), v8+int32(-56))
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
func F_my_uca_strnxfrm_multilevel_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v189 int32
	_ = v189
	var v209 int32
	_ = v209
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v320, v320__h uint64
	_, _ = v320, v320__h
	var v322 int32
	_ = v322
	var v335 int32
	_ = v335
	var v344 int32
	_ = v344
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v465 int32
	_ = v465
	var v482 int32
	_ = v482
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v547, v547__h uint64
	_, _ = v547, v547__h
	var v548, v548__h uint64
	_, _ = v548, v548__h
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v624, v624__h uint64
	_, _ = v624, v624__h
	var v626, v626__h uint64
	_, _ = v626, v626__h
	var v627, v627__h uint64
	_, _ = v627, v627__h
	var v628, v628__h uint64
	_, _ = v628, v628__h
	var v632, v632__h uint64
	_, _ = v632, v632__h
	var v635 int32
	_ = v635
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v756 int32
	_ = v756
	var v778 int32
	_ = v778
	var v798 int32
	_ = v798
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v870 int32
	_ = v870
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v911, v911__h uint64
	_, _ = v911, v911__h
	var v913 int32
	_ = v913
	var v926 int32
	_ = v926
	var v935 int32
	_ = v935
	var v949 int32
	_ = v949
	var v954 int32
	_ = v954
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1056 int32
	_ = v1056
	var v1073 int32
	_ = v1073
	var v1088 int32
	_ = v1088
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1101 int32
	_ = v1101
	var v1105 int32
	_ = v1105
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1137 int32
	_ = v1137
	var v1138, v1138__h uint64
	_, _ = v1138, v1138__h
	var v1139, v1139__h uint64
	_, _ = v1139, v1139__h
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1151 int32
	_ = v1151
	var v1159 int32
	_ = v1159
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1173 int32
	_ = v1173
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1203 int32
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1214 int32
	_ = v1214
	var v1215, v1215__h uint64
	_, _ = v1215, v1215__h
	var v1217, v1217__h uint64
	_, _ = v1217, v1217__h
	var v1218, v1218__h uint64
	_, _ = v1218, v1218__h
	var v1219, v1219__h uint64
	_, _ = v1219, v1219__h
	var v1223, v1223__h uint64
	_, _ = v1223, v1223__h
	var v1226 int32
	_ = v1226
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1327 int32
	_ = v1327
	var v1335 int32
	_ = v1335
	var v1347 int32
	_ = v1347
	var v1350 int32
	_ = v1350
	var v1363 int32
	_ = v1363
	var v1386 int32
	_ = v1386
	var v1390 int32
	_ = v1390
	v9 = int32(0)
	v31 = m.G0
	v33 = v31 - int32(16)
	m.G0 = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v39 = l2 + l3
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	if v40 == v9 {
		v1363 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l7&int32(128) == int32(0) {
		v1390 = v1363
		goto L200
	} else {
		goto L201
	}
L2:
	;
	v48 = v40
	v57 = l2
	v65 = v39
	v72 = v9
	v73 = v9
	goto L3
L3:
	;
	if v48&int32(1) == int32(0) {
		v1327 = v57
		v1335 = v65
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v1363 = v1327
	goto L1
L5:
	;
	v1347 = int32(1)
	v1350 = int32(base.Ui32(v48) >> (uint(v1347) % 32))
	if v1350 != 0 {
		v48 = v1350
		v57 = v1327
		v65 = v1335
		v72 = v72 + v1347
		v73 = v73 + int32(40)
		goto L3
	} else {
		goto L199
	}
L6:
	;
	if int32(base.Ui32(l7)>>(uint(v72)%32))&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v83 = int32(0)
	goto L9
L8:
	;
	v83 = l7 & int32(63)
	goto L9
L9:
	;
	if v83 != 0 {
		v1327 = v57
		v1335 = v65
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v85 = v84 + v73
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	if v86&int32(2) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1299 + v1300
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1303 | v1304
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v1308 = v57 + v1307
	v1312 = int32(base.Ui32(v1303&int32(2)) >> (uint(int32(1)) % 32))
	if v1312 != 0 {
		v1363 = v1308
		goto L1
	} else {
		goto L192
	}
L12:
	;
	v89 = m.G0
	v91 = v89 - int32(32)
	m.G0 = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4))) = l6 + l5
	v101 = v33 + int32(4)
	v104 = F_my_uca_scanner_next_generic(m, v91+int32(8), v91)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	goto L14
L14:
	;
	v678 = m.G0
	v680 = v678 - int32(32)
	m.G0 = v680
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 12, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 16, 4))) = l6 + l5
	v690 = v33 + int32(4)
	v693 = F_my_uca_scanner_next_generic(m, v680+int32(8), v680)
	mBase = m.M
	v694 = m.ExcPending
	if v694 != 0 {
		goto L17
	} else {
		goto L109
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v266
	if l7&int32(64) == int32(0) {
		v482 = v266
		goto L39
	} else {
		goto L40
	}
L16:
	;
	if base.Ui32(v118) < base.Ui32(v65) {
		goto L36
	} else {
		goto L37
	}
L17:
	;
	return
L18:
	;
	if v104 <= int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v209 = l4
	v228 = v57
	goto L21
L20:
	;
	if l4 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	v230 = v229 - l5
	v231 = v228 - v57
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	if v233 != 0 {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	v209 = v121 - int32(1)
	v228 = v118 + int32(2)
	goto L21
L23:
	;
	v118 = v57
	v119 = v104
	v121 = l4
	goto L26
L24:
	;
	v167 = v57
	goto L25
L25:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	v260 = v189 - l5
	v262 = int32(0)
	v266 = v167 - v57
	v281 = int32(2)
	goto L15
L26:
	;
	if base.Ui32(v65-int32(1)) <= base.Ui32(v118) {
		goto L16
	} else {
		goto L28
	}
L27:
	;
	v167 = v156
	goto L25
L28:
	;
	v141 = int32(8)
	v147 = v119<<(uint(v141)%32) | int32(base.Ui32(v119&int32(65280))>>(uint(v141)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))) = uint16(v147)
	v151 = F_my_uca_scanner_next_generic(m, v91+v141, v91)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L17
	} else {
		goto L29
	}
L29:
	;
	if v151 <= int32(0) {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v156 = v118 + int32(2)
	v158 = v121 - int32(1)
	if v158 != 0 {
		v118 = v156
		v119 = v151
		v121 = v158
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v234 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4))) = v232 + v234
	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	if v238 != 0 {
		v260 = v230
		v262 = v209
		v266 = v231
		v281 = v234
		goto L15
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v260 = v230
	v262 = v209
	v266 = v231
	v281 = int32(0)
	goto L15
L35:
	;
	goto L34
L36:
	;
	v242 = int32(base.Ui32(v119) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v242)
	v246 = v118 + int32(1)
	goto L38
L37:
	;
	v246 = v118
	goto L38
L38:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	v260 = v247 - l5
	v262 = v121
	v266 = v246 - v57
	v281 = int32(2)
	goto L15
L39:
	;
	v497 = v57 + v482
	v504 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L66
	} else {
		goto L67
	}
L40:
	;
	if v262 == int32(0) {
		v482 = v266
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v291 = v57 + v266
	v294 = int32(base.Ui32(v65-v291) >> (uint(int32(1)) % 32))
	v295 = base.B2i32(base.Ui32(v294) < base.Ui32(v262))
	if base.Ui32(v294) < base.Ui32(v262) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v296 = v294
	goto L44
L43:
	;
	v296 = v262
	goto L44
L44:
	;
	if v294 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = v281 | v295
	v465 = v266 + v296<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v465
	v482 = v465
	goto L39
L46:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(24))), 0, 4)))
	if v305 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v308 = int32(32)
	goto L49
L48:
	;
	v308 = int32(2)
	goto L49
L49:
	;
	if v305 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v310 = v308
	goto L52
L51:
	;
	v310 = int32(512)
	goto L52
L52:
	;
	v312 = int32(base.Ui32(v310) >> (uint(int32(8)) % 32))
	if base.Ui32(v296) < base.Ui32(int32(16)) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v403 = v373
	v406 = v376
	goto L61
L54:
	;
	v373 = v291
	v376 = v296
	goto L53
L55:
	;
	goto L56
L56:
	;
	v320, v320__h = base.Simd_p_fx208(m, v312, v310)
	v322 = v296 & int32(2147483632)
	v335 = v291
	v344 = v322
	goto L57
L57:
	;
	base.Simd_p_v128_store(m, v335, int32(0), v320, v320__h)
	v358 = int32(16)
	base.Simd_p_v128_store(m, v335, v358, v320, v320__h)
	v363 = v344 - v358
	if v363 != 0 {
		v335 = v335 + int32(32)
		v344 = v363
		goto L57
	} else {
		goto L59
	}
L58:
	;
	if v296 == v322 {
		goto L45
	} else {
		goto L60
	}
L59:
	;
	goto L58
L60:
	;
	v373 = v291 + v322<<(uint(int32(1))%32)
	v376 = v296 & int32(15)
	goto L53
L61:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))) = uint8(v312)
	v426 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+v426)), 0, 1))) = uint8(v310)
	v432 = v406 - v426
	if v432 != 0 {
		v403 = v403 + int32(2)
		v406 = v432
		goto L61
	} else {
		goto L63
	}
L62:
	;
	goto L45
L63:
	;
	goto L62
L64:
	;
	m.G0 = v91 + int32(32)
	goto L11
L65:
	;
	goto L64
L66:
	;
	if v504 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	if v504 == int32(0) {
		goto L65
	} else {
		goto L88
	}
L69:
	;
	v508 = v497 - int32(1)
	if base.Ui32(v508) < base.Ui32(v57) {
		goto L65
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(v497) <= base.Ui32(v57) {
		goto L65
	} else {
		goto L76
	}
L72:
	;
	v510 = v57
	v514 = v508
	goto L73
L73:
	;
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 1))))
	v520 = int32(-1)
	v521 = v519 ^ v520
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v521)
	v524 = v518 ^ v520
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 1))) = uint8(v524)
	v526 = int32(1)
	v527 = v510 + v526
	v529 = v514 - v526
	if base.Ui32(v527) <= base.Ui32(v529) {
		v510 = v527
		v514 = v529
		goto L73
	} else {
		goto L75
	}
L74:
	;
	goto L65
L75:
	;
	goto L74
L76:
	;
	v532 = v497 - v57
	if base.Ui32(v532) < base.Ui32(int32(16)) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v568 = v560
	goto L85
L78:
	;
	v560 = v57
	goto L77
L79:
	;
	goto L80
L80:
	;
	v536 = v532 & int32(-16)
	v538 = v57
	v540 = v536
	goto L81
L81:
	;
	v546 = int32(0)
	base.Simd_p_fx3(m, v538)
	v551 = int32(16)
	v554 = v540 - v551
	if v554 != 0 {
		v538 = v538 + v551
		v540 = v554
		goto L81
	} else {
		goto L83
	}
L82:
	;
	if v532 == v536 {
		goto L65
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	v560 = v57 + v536
	goto L77
L85:
	;
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))))
	v574 = v572 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))) = uint8(v574)
	v577 = v568 + int32(1)
	if v577 != v497 {
		v568 = v577
		goto L85
	} else {
		goto L87
	}
L86:
	;
	goto L65
L87:
	;
	goto L86
L88:
	;
	v582 = v497 - int32(1)
	if base.Ui32(v582) <= base.Ui32(v57) {
		goto L65
	} else {
		goto L89
	}
L89:
	;
	v587 = v497 - int32(2)
	v589 = v57 + int32(1)
	if base.Ui32(v589) < base.Ui32(v587) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v651 = v643
	v654 = v646
	goto L104
L91:
	;
	v591 = v587
	goto L93
L92:
	;
	v591 = v589
	goto L93
L93:
	;
	v592 = v57 ^ int32(-1) + v591
	v594 = base.B2i32(v592 != int32(0))
	v596 = int32(1)
	v598 = int32(base.Ui32(v592-v594)>>(uint(v596)%32)) + v594
	v600 = v598 + v596
	if base.Ui32(v600) < base.Ui32(int32(32)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v643 = v57
	v646 = v582
	goto L90
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(v497) <= base.Ui32(v57) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v612 = v600 & int32(-16)
	v615 = v57
	v617 = v497 - int32(16)
	v618 = v612
	goto L100
L98:
	;
	if base.Ui32(v589+v598) <= base.Ui32(v497+(v598^int32(-1))) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v643 = v57
	v646 = v582
	goto L90
L100:
	;
	v623 = int32(0)
	v627, v627__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v617, v615, v627, v627__h)
	v635 = int32(16)
	v640 = v618 - v635
	if v640 != 0 {
		v615 = v615 + v635
		v617 = v617 - v635
		v618 = v640
		goto L100
	} else {
		goto L102
	}
L101:
	;
	if v600 == v612 {
		goto L65
	} else {
		goto L103
	}
L102:
	;
	goto L101
L103:
	;
	v643 = v57 + v612
	v646 = v582 - v612
	goto L90
L104:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 1))))
	v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 1))) = uint8(v659)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 1))) = uint8(v658)
	v662 = int32(1)
	v663 = v651 + v662
	v665 = v654 - v662
	if base.Ui32(v663) < base.Ui32(v665) {
		v651 = v663
		v654 = v665
		goto L104
	} else {
		goto L106
	}
L105:
	;
	goto L65
L106:
	;
	goto L105
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 8, 4))) = v870
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 4, 4))) = v849
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = v855
	if l7&int32(64) == int32(0) {
		v1073 = v855
		goto L130
	} else {
		goto L131
	}
L108:
	;
	if base.Ui32(v707) < base.Ui32(v65) {
		goto L127
	} else {
		goto L128
	}
L109:
	;
	if v693 <= int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v798 = l4
	v817 = v57
	goto L112
L111:
	;
	if l4 != 0 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 12, 4)))
	v819 = v818 - l5
	v820 = v817 - v57
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4)))
	v822 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 2))))
	if v822 != 0 {
		goto L123
	} else {
		goto L124
	}
L113:
	;
	v798 = v710 - int32(1)
	v817 = v707 + int32(2)
	goto L112
L114:
	;
	v707 = v57
	v708 = v693
	v710 = l4
	goto L117
L115:
	;
	v756 = v57
	goto L116
L116:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 12, 4)))
	v849 = v778 - l5
	v851 = int32(0)
	v855 = v756 - v57
	v870 = int32(2)
	goto L107
L117:
	;
	if base.Ui32(v65-int32(1)) <= base.Ui32(v707) {
		goto L108
	} else {
		goto L119
	}
L118:
	;
	v756 = v745
	goto L116
L119:
	;
	v730 = int32(8)
	v736 = v708<<(uint(v730)%32) | int32(base.Ui32(v708&int32(65280))>>(uint(v730)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 2))) = uint16(v736)
	v740 = F_my_uca_scanner_next_generic(m, v680+v730, v680)
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L17
	} else {
		goto L120
	}
L120:
	;
	if v740 <= int32(0) {
		goto L113
	} else {
		goto L121
	}
L121:
	;
	v745 = v707 + int32(2)
	v747 = v710 - int32(1)
	if v747 != 0 {
		v707 = v745
		v708 = v740
		v710 = v747
		goto L117
	} else {
		goto L122
	}
L122:
	;
	goto L118
L123:
	;
	v823 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))) = v821 + v823
	v827 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 2))))
	if v827 != 0 {
		v849 = v819
		v851 = v798
		v855 = v820
		v870 = v823
		goto L107
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v849 = v819
	v851 = v798
	v855 = v820
	v870 = int32(0)
	goto L107
L126:
	;
	goto L125
L127:
	;
	v831 = int32(base.Ui32(v708) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 1))) = uint8(v831)
	v835 = v707 + int32(1)
	goto L129
L128:
	;
	v835 = v707
	goto L129
L129:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 12, 4)))
	v849 = v836 - l5
	v851 = v710
	v855 = v835 - v57
	v870 = int32(2)
	goto L107
L130:
	;
	v1088 = v57 + v1073
	v1095 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L151
	} else {
		goto L152
	}
L131:
	;
	if v851 == int32(0) {
		v1073 = v855
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v880 = v57 + v855
	v883 = int32(base.Ui32(v65-v880) >> (uint(int32(1)) % 32))
	v884 = base.B2i32(base.Ui32(v883) < base.Ui32(v851))
	if base.Ui32(v883) < base.Ui32(v851) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v885 = v883
	goto L135
L134:
	;
	v885 = v851
	goto L135
L135:
	;
	if v883 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 8, 4))) = v870 | v884
	v1056 = v855 + v885<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = v1056
	v1073 = v1056
	goto L130
L137:
	;
	v890 = int32(8)
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v890)), 0, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 4)))
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(4))), 0, 4)))
	v897 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 1))))
	v901 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893+v897<<(uint(int32(6))%32))), 0, 2))))
	v903 = int32(base.Ui32(v901) >> (uint(v890) % 32))
	if base.Ui32(v885) < base.Ui32(int32(16)) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v994 = v964
	v997 = v967
	goto L146
L139:
	;
	v964 = v880
	v967 = v885
	goto L138
L140:
	;
	goto L141
L141:
	;
	v911, v911__h = base.Simd_p_fx208(m, v903, v901)
	v913 = v885 & int32(2147483632)
	v926 = v880
	v935 = v913
	goto L142
L142:
	;
	base.Simd_p_v128_store(m, v926, int32(0), v911, v911__h)
	v949 = int32(16)
	base.Simd_p_v128_store(m, v926, v949, v911, v911__h)
	v954 = v935 - v949
	if v954 != 0 {
		v926 = v926 + int32(32)
		v935 = v954
		goto L142
	} else {
		goto L144
	}
L143:
	;
	if v885 == v913 {
		goto L136
	} else {
		goto L145
	}
L144:
	;
	goto L143
L145:
	;
	v964 = v880 + v913<<(uint(int32(1))%32)
	v967 = v885 & int32(15)
	goto L138
L146:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 1))) = uint8(v903)
	v1017 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994+v1017)), 0, 1))) = uint8(v901)
	v1023 = v997 - v1017
	if v1023 != 0 {
		v994 = v994 + int32(2)
		v997 = v1023
		goto L146
	} else {
		goto L148
	}
L147:
	;
	goto L136
L148:
	;
	goto L147
L149:
	;
	m.G0 = v680 + int32(32)
	goto L11
L150:
	;
	goto L149
L151:
	;
	if v1095 != 0 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L153
L153:
	;
	if v1095 == int32(0) {
		goto L150
	} else {
		goto L173
	}
L154:
	;
	v1099 = v1088 - int32(1)
	if base.Ui32(v1099) < base.Ui32(v57) {
		goto L150
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	if base.Ui32(v1088) <= base.Ui32(v57) {
		goto L150
	} else {
		goto L161
	}
L157:
	;
	v1101 = v57
	v1105 = v1099
	goto L158
L158:
	;
	v1109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 0, 1))))
	v1110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 0, 1))))
	v1111 = int32(-1)
	v1112 = v1110 ^ v1111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 0, 1))) = uint8(v1112)
	v1115 = v1109 ^ v1111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1105)), 0, 1))) = uint8(v1115)
	v1117 = int32(1)
	v1118 = v1101 + v1117
	v1120 = v1105 - v1117
	if base.Ui32(v1118) <= base.Ui32(v1120) {
		v1101 = v1118
		v1105 = v1120
		goto L158
	} else {
		goto L160
	}
L159:
	;
	goto L150
L160:
	;
	goto L159
L161:
	;
	v1123 = v1088 - v57
	if base.Ui32(v1123) < base.Ui32(int32(16)) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v1159 = v1151
	goto L170
L163:
	;
	v1151 = v57
	goto L162
L164:
	;
	goto L165
L165:
	;
	v1127 = v1123 & int32(-16)
	v1129 = v57
	v1131 = v1127
	goto L166
L166:
	;
	v1137 = int32(0)
	base.Simd_p_fx3(m, v1129)
	v1142 = int32(16)
	v1145 = v1131 - v1142
	if v1145 != 0 {
		v1129 = v1129 + v1142
		v1131 = v1145
		goto L166
	} else {
		goto L168
	}
L167:
	;
	if v1123 == v1127 {
		goto L150
	} else {
		goto L169
	}
L168:
	;
	goto L167
L169:
	;
	v1151 = v57 + v1127
	goto L162
L170:
	;
	v1163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 0, 1))))
	v1165 = v1163 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 0, 1))) = uint8(v1165)
	v1168 = v1159 + int32(1)
	if v1168 != v1088 {
		v1159 = v1168
		goto L170
	} else {
		goto L172
	}
L171:
	;
	goto L150
L172:
	;
	goto L171
L173:
	;
	v1173 = v1088 - int32(1)
	if base.Ui32(v1173) <= base.Ui32(v57) {
		goto L150
	} else {
		goto L174
	}
L174:
	;
	v1178 = v1088 - int32(2)
	v1180 = v57 + int32(1)
	if base.Ui32(v1180) < base.Ui32(v1178) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v1242 = v1234
	v1245 = v1237
	goto L189
L176:
	;
	v1182 = v1178
	goto L178
L177:
	;
	v1182 = v1180
	goto L178
L178:
	;
	v1183 = v57 ^ int32(-1) + v1182
	v1185 = base.B2i32(v1183 != int32(0))
	v1187 = int32(1)
	v1189 = int32(base.Ui32(v1183-v1185)>>(uint(v1187)%32)) + v1185
	v1191 = v1189 + v1187
	if base.Ui32(v1191) < base.Ui32(int32(32)) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v1234 = v57
	v1237 = v1173
	goto L175
L180:
	;
	goto L181
L181:
	;
	if base.Ui32(v1088) <= base.Ui32(v57) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v1203 = v1191 & int32(-16)
	v1206 = v57
	v1208 = v1088 - int32(16)
	v1209 = v1203
	goto L185
L183:
	;
	if base.Ui32(v1180+v1189) <= base.Ui32(v1088+(v1189^int32(-1))) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	v1234 = v57
	v1237 = v1173
	goto L175
L185:
	;
	v1214 = int32(0)
	v1218, v1218__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v1208, v1206, v1218, v1218__h)
	v1226 = int32(16)
	v1231 = v1209 - v1226
	if v1231 != 0 {
		v1206 = v1206 + v1226
		v1208 = v1208 - v1226
		v1209 = v1231
		goto L185
	} else {
		goto L187
	}
L186:
	;
	if v1191 == v1203 {
		goto L150
	} else {
		goto L188
	}
L187:
	;
	goto L186
L188:
	;
	v1234 = v57 + v1203
	v1237 = v1173 - v1203
	goto L175
L189:
	;
	v1249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 0, 1))))
	v1250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 0, 1))) = uint8(v1250)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 0, 1))) = uint8(v1249)
	v1253 = int32(1)
	v1254 = v1242 + v1253
	v1256 = v1245 - v1253
	if base.Ui32(v1254) < base.Ui32(v1256) {
		v1242 = v1254
		v1245 = v1256
		goto L189
	} else {
		goto L191
	}
L190:
	;
	goto L150
L191:
	;
	goto L190
L192:
	;
	if v1312 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v1313 = v65
	goto L195
L194:
	;
	v1313 = v1308
	goto L195
L195:
	;
	if v1303 != 0 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v1314 = v1313
	goto L198
L197:
	;
	v1314 = v65
	goto L198
L198:
	;
	v1327 = v1308
	v1335 = v1314
	goto L5
L199:
	;
	goto L4
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1390 - l2
	m.G0 = v33 + int32(16)
	return
L201:
	;
	if base.Ui32(v39) <= base.Ui32(v1363) {
		v1390 = v1363
		goto L200
	} else {
		goto L202
	}
L202:
	;
	v1386 = v39 - v1363
	if v1386 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	base.MemoryFill(m, v1363, int32(0), v1386)
	goto L205
L204:
	;
	goto L205
L205:
	;
	v1390 = v39
	goto L200
}
func F_my_uca_strnxfrm_multilevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	F_my_uca_strnxfrm_nopad_onelevel_utf8mb3(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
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
	F_my_uca_strnxfrm_onelevel_utf8mb3(m, v20+int32(4), l1, v59, v40, v42, l4, l5, l6, l7)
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
func F_my_uca_strnxfrm_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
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
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v327, v327__h uint64
	_, _ = v327, v327__h
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v375 int32
	_ = v375
	var v377 int64
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v437 int32
	_ = v437
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v25 = l7 & int32(64)
	if v25 != 0 {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l1, l5, l6)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			v30 = v28
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = l4
			v33 = l2 + l3
			F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m, v22, l1, v31, l2, v33, v22+int32(12), l5, v30)
			mBase = m.M
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			if v25 == int32(0) {
				v188 = v37
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
				if v40 == int32(0) {
					v188 = v37
				} else {
					v45 = int32(base.Ui32(l3-v37) >> (uint(int32(1)) % 32))
					v46 = base.B2i32(base.Ui32(v45) < base.Ui32(v40))
					if base.Ui32(v45) < base.Ui32(v40) {
						v47 = v45
					} else {
						v47 = v40
					}
					if v45 == int32(0) {
					} else {
						v52 = int32(8)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v52)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
						v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59<<(uint(int32(6))%32))), 0, 2))))
						v65 = int32(base.Ui32(v63) >> (uint(v52) % 32))
						v66 = l2 + v37
						if base.Ui32(v47) < base.Ui32(int32(16)) {
							v113 = v47
							v114 = v66
							v132 = v113
							v133 = v114
							for {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
								v147 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
								v153 = v132 - v147
								if v153 != 0 {
									v132 = v153
									v133 = v133 + int32(2)
									continue
								} else {
									break
								}
								break
							}
						} else {
							v74, v74__h = base.Simd_p_fx208(m, v65, v63)
							v76 = v47 & int32(2147483632)
							v84 = v76
							v88 = v66
							for {
								base.Simd_p_v128_store(m, v88, int32(0), v74, v74__h)
								v101 = int32(16)
								base.Simd_p_v128_store(m, v88, v101, v74, v74__h)
								v106 = v84 - v101
								if v106 != 0 {
									v84 = v106
									v88 = v88 + int32(32)
									continue
								} else {
									break
								}
								break
							}
							if v47 == v76 {
							} else {
								v113 = v47 & int32(15)
								v114 = v66 + v76<<(uint(int32(1))%32)
								v132 = v113
								v133 = v114
								for {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
									v147 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
									v153 = v132 - v147
									if v153 != 0 {
										v132 = v153
										v133 = v133 + int32(2)
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
					v173 = v37 + v47<<(uint(int32(1))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v173
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v175 | v46
					v188 = v173
				}
			}
			v197 = l2 + v188
			v204 = l7 & int32(65536)
			if l7&int32(256) != 0 {
				if v204 != 0 {
					v208 = v197 - int32(1)
					if base.Ui32(v208) < base.Ui32(l2) {
					} else {
						v210 = l2
						v214 = v208
						for {
							v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
							v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
							v220 = int32(-1)
							v221 = v219 ^ v220
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v221)
							v224 = v218 ^ v220
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v224)
							v226 = int32(1)
							v227 = v210 + v226
							v229 = v214 - v226
							if base.Ui32(v227) <= base.Ui32(v229) {
								v210 = v227
								v214 = v229
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					if base.Ui32(v197) <= base.Ui32(l2) {
					} else {
						v232 = v197 - l2
						if base.Ui32(v232) < base.Ui32(int32(16)) {
							v260 = l2
							v268 = v260
							for {
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
								v274 = v272 ^ int32(-1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
								v277 = v268 + int32(1)
								if v277 != v197 {
									v268 = v277
									continue
								} else {
									break
								}
								break
							}
						} else {
							v236 = v232 & int32(-16)
							v238 = l2
							v240 = v236
							for {
								v246 = int32(0)
								v247, v247__h, v248, v248__h = base.Simd_p_fx207(m, v238, v246)
								v251 = int32(16)
								v254 = v240 - v251
								if v254 != 0 {
									v238 = v238 + v251
									v240 = v254
									continue
								} else {
									break
								}
								break
							}
							if v232 == v236 {
							} else {
								v260 = l2 + v236
								v268 = v260
								for {
									v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
									v274 = v272 ^ int32(-1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
									v277 = v268 + int32(1)
									if v277 != v197 {
										v268 = v277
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
				if v204 == int32(0) {
				} else {
					v282 = v197 - int32(1)
					if base.Ui32(v282) <= base.Ui32(l2) {
					} else {
						v287 = v197 - int32(2)
						v289 = l2 + int32(1)
						if base.Ui32(v289) < base.Ui32(v287) {
							v291 = v287
						} else {
							v291 = v289
						}
						v292 = l2 ^ int32(-1) + v291
						v294 = base.B2i32(v292 != int32(0))
						v296 = int32(1)
						v298 = int32(base.Ui32(v292-v294)>>(uint(v296)%32)) + v294
						v300 = v298 + v296
						if base.Ui32(v300) < base.Ui32(int32(32)) {
							v343 = l2
							v346 = v282
							v351 = v343
							v354 = v346
							for {
								v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
								v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
								v362 = int32(1)
								v363 = v351 + v362
								v365 = v354 - v362
								if base.Ui32(v363) < base.Ui32(v365) {
									v351 = v363
									v354 = v365
									continue
								} else {
									break
								}
								break
							}
						} else {
							if base.Ui32(v197) <= base.Ui32(l2) {
								v312 = v300 & int32(-16)
								v315 = l2
								v317 = v197 - int32(16)
								v318 = v312
								for {
									v323 = int32(0)
									v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
									v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
									v335 = int32(16)
									v340 = v318 - v335
									if v340 != 0 {
										v315 = v315 + v335
										v317 = v317 - v335
										v318 = v340
										continue
									} else {
										break
									}
									break
								}
								if v300 == v312 {
								} else {
									v343 = l2 + v312
									v346 = v282 - v312
									v351 = v343
									v354 = v346
									for {
										v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
										v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
										v362 = int32(1)
										v363 = v351 + v362
										v365 = v354 - v362
										if base.Ui32(v363) < base.Ui32(v365) {
											v351 = v363
											v354 = v365
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if base.Ui32(v289+v298) <= base.Ui32(v197+(v298^int32(-1))) {
									v312 = v300 & int32(-16)
									v315 = l2
									v317 = v197 - int32(16)
									v318 = v312
									for {
										v323 = int32(0)
										v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
										v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
										v335 = int32(16)
										v340 = v318 - v335
										if v340 != 0 {
											v315 = v315 + v335
											v317 = v317 - v335
											v318 = v340
											continue
										} else {
											break
										}
										break
									}
									if v300 == v312 {
									} else {
										v343 = l2 + v312
										v346 = v282 - v312
										v351 = v343
										v354 = v346
										for {
											v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
											v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
											v362 = int32(1)
											v363 = v351 + v362
											v365 = v354 - v362
											if base.Ui32(v363) < base.Ui32(v365) {
												v351 = v363
												v354 = v365
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v343 = l2
									v346 = v282
									v351 = v343
									v354 = v346
									for {
										v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
										v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
										v362 = int32(1)
										v363 = v351 + v362
										v365 = v354 - v362
										if base.Ui32(v363) < base.Ui32(v365) {
											v351 = v363
											v354 = v365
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
			v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v375
			v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v377
			v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v380 = l2 + v379
			if l7&int32(128) == int32(0) {
				v437 = v380
			} else {
				if base.Ui32(l3) <= base.Ui32(v379) {
					v437 = v380
				} else {
					v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					v387 = int32(8)
					v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+v387)), 0, 4)))
					v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
					v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+int32(4))), 0, 4)))
					v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
					v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+v394<<(uint(int32(6))%32))), 0, 2))))
					v400 = int32(base.Ui32(v398) >> (uint(v387) % 32))
					v407 = v380
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v400)
						v422 = v407 + int32(1)
						if base.Ui32(v422) < base.Ui32(v33) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 1, 1))) = uint8(v398)
							v427 = v407 + int32(2)
						} else {
							v427 = v422
						}
						if base.Ui32(v427) < base.Ui32(v33) {
							v407 = v427
							continue
						} else {
							break
						}
						break
					}
					v437 = v427
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v437 - l2
			m.G0 = v22 + int32(16)
			return
		}
	} else {
		v30 = l6
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = l4
		v33 = l2 + l3
		F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m, v22, l1, v31, l2, v33, v22+int32(12), l5, v30)
		mBase = m.M
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		if v25 == int32(0) {
			v188 = v37
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
			if v40 == int32(0) {
				v188 = v37
			} else {
				v45 = int32(base.Ui32(l3-v37) >> (uint(int32(1)) % 32))
				v46 = base.B2i32(base.Ui32(v45) < base.Ui32(v40))
				if base.Ui32(v45) < base.Ui32(v40) {
					v47 = v45
				} else {
					v47 = v40
				}
				if v45 == int32(0) {
				} else {
					v52 = int32(8)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v52)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
					v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59<<(uint(int32(6))%32))), 0, 2))))
					v65 = int32(base.Ui32(v63) >> (uint(v52) % 32))
					v66 = l2 + v37
					if base.Ui32(v47) < base.Ui32(int32(16)) {
						v113 = v47
						v114 = v66
						v132 = v113
						v133 = v114
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
							v147 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
							v153 = v132 - v147
							if v153 != 0 {
								v132 = v153
								v133 = v133 + int32(2)
								continue
							} else {
								break
							}
							break
						}
					} else {
						v74, v74__h = base.Simd_p_fx208(m, v65, v63)
						v76 = v47 & int32(2147483632)
						v84 = v76
						v88 = v66
						for {
							base.Simd_p_v128_store(m, v88, int32(0), v74, v74__h)
							v101 = int32(16)
							base.Simd_p_v128_store(m, v88, v101, v74, v74__h)
							v106 = v84 - v101
							if v106 != 0 {
								v84 = v106
								v88 = v88 + int32(32)
								continue
							} else {
								break
							}
							break
						}
						if v47 == v76 {
						} else {
							v113 = v47 & int32(15)
							v114 = v66 + v76<<(uint(int32(1))%32)
							v132 = v113
							v133 = v114
							for {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
								v147 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
								v153 = v132 - v147
								if v153 != 0 {
									v132 = v153
									v133 = v133 + int32(2)
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				v173 = v37 + v47<<(uint(int32(1))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v173
				v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v175 | v46
				v188 = v173
			}
		}
		v197 = l2 + v188
		v204 = l7 & int32(65536)
		if l7&int32(256) != 0 {
			if v204 != 0 {
				v208 = v197 - int32(1)
				if base.Ui32(v208) < base.Ui32(l2) {
				} else {
					v210 = l2
					v214 = v208
					for {
						v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
						v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
						v220 = int32(-1)
						v221 = v219 ^ v220
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v221)
						v224 = v218 ^ v220
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v224)
						v226 = int32(1)
						v227 = v210 + v226
						v229 = v214 - v226
						if base.Ui32(v227) <= base.Ui32(v229) {
							v210 = v227
							v214 = v229
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				if base.Ui32(v197) <= base.Ui32(l2) {
				} else {
					v232 = v197 - l2
					if base.Ui32(v232) < base.Ui32(int32(16)) {
						v260 = l2
						v268 = v260
						for {
							v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
							v274 = v272 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
							v277 = v268 + int32(1)
							if v277 != v197 {
								v268 = v277
								continue
							} else {
								break
							}
							break
						}
					} else {
						v236 = v232 & int32(-16)
						v238 = l2
						v240 = v236
						for {
							v246 = int32(0)
							v247, v247__h, v248, v248__h = base.Simd_p_fx207(m, v238, v246)
							v251 = int32(16)
							v254 = v240 - v251
							if v254 != 0 {
								v238 = v238 + v251
								v240 = v254
								continue
							} else {
								break
							}
							break
						}
						if v232 == v236 {
						} else {
							v260 = l2 + v236
							v268 = v260
							for {
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
								v274 = v272 ^ int32(-1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
								v277 = v268 + int32(1)
								if v277 != v197 {
									v268 = v277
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
			if v204 == int32(0) {
			} else {
				v282 = v197 - int32(1)
				if base.Ui32(v282) <= base.Ui32(l2) {
				} else {
					v287 = v197 - int32(2)
					v289 = l2 + int32(1)
					if base.Ui32(v289) < base.Ui32(v287) {
						v291 = v287
					} else {
						v291 = v289
					}
					v292 = l2 ^ int32(-1) + v291
					v294 = base.B2i32(v292 != int32(0))
					v296 = int32(1)
					v298 = int32(base.Ui32(v292-v294)>>(uint(v296)%32)) + v294
					v300 = v298 + v296
					if base.Ui32(v300) < base.Ui32(int32(32)) {
						v343 = l2
						v346 = v282
						v351 = v343
						v354 = v346
						for {
							v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
							v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
							v362 = int32(1)
							v363 = v351 + v362
							v365 = v354 - v362
							if base.Ui32(v363) < base.Ui32(v365) {
								v351 = v363
								v354 = v365
								continue
							} else {
								break
							}
							break
						}
					} else {
						if base.Ui32(v197) <= base.Ui32(l2) {
							v312 = v300 & int32(-16)
							v315 = l2
							v317 = v197 - int32(16)
							v318 = v312
							for {
								v323 = int32(0)
								v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
								v335 = int32(16)
								v340 = v318 - v335
								if v340 != 0 {
									v315 = v315 + v335
									v317 = v317 - v335
									v318 = v340
									continue
								} else {
									break
								}
								break
							}
							if v300 == v312 {
							} else {
								v343 = l2 + v312
								v346 = v282 - v312
								v351 = v343
								v354 = v346
								for {
									v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
									v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
									v362 = int32(1)
									v363 = v351 + v362
									v365 = v354 - v362
									if base.Ui32(v363) < base.Ui32(v365) {
										v351 = v363
										v354 = v365
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							if base.Ui32(v289+v298) <= base.Ui32(v197+(v298^int32(-1))) {
								v312 = v300 & int32(-16)
								v315 = l2
								v317 = v197 - int32(16)
								v318 = v312
								for {
									v323 = int32(0)
									v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
									v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
									v335 = int32(16)
									v340 = v318 - v335
									if v340 != 0 {
										v315 = v315 + v335
										v317 = v317 - v335
										v318 = v340
										continue
									} else {
										break
									}
									break
								}
								if v300 == v312 {
								} else {
									v343 = l2 + v312
									v346 = v282 - v312
									v351 = v343
									v354 = v346
									for {
										v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
										v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
										v362 = int32(1)
										v363 = v351 + v362
										v365 = v354 - v362
										if base.Ui32(v363) < base.Ui32(v365) {
											v351 = v363
											v354 = v365
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v343 = l2
								v346 = v282
								v351 = v343
								v354 = v346
								for {
									v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
									v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
									v362 = int32(1)
									v363 = v351 + v362
									v365 = v354 - v362
									if base.Ui32(v363) < base.Ui32(v365) {
										v351 = v363
										v354 = v365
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
		v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v375
		v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v377
		v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v380 = l2 + v379
		if l7&int32(128) == int32(0) {
			v437 = v380
		} else {
			if base.Ui32(l3) <= base.Ui32(v379) {
				v437 = v380
			} else {
				v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
				v387 = int32(8)
				v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+v387)), 0, 4)))
				v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
				v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+int32(4))), 0, 4)))
				v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
				v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+v394<<(uint(int32(6))%32))), 0, 2))))
				v400 = int32(base.Ui32(v398) >> (uint(v387) % 32))
				v407 = v380
				for {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v400)
					v422 = v407 + int32(1)
					if base.Ui32(v422) < base.Ui32(v33) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 1, 1))) = uint8(v398)
						v427 = v407 + int32(2)
					} else {
						v427 = v422
					}
					if base.Ui32(v427) < base.Ui32(v33) {
						v407 = v427
						continue
					} else {
						break
					}
					break
				}
				v437 = v427
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v437 - l2
		m.G0 = v22 + int32(16)
		return
	}
}
func F_my_uca_strnxfrm_nopad_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v197 int32
	_ = v197
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v358, v358__h uint64
	_, _ = v358, v358__h
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_ucs2(m, v20+int32(8), v20)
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
		v300 = v149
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
	v65 = F_my_uca_scanner_next_ucs2(m, v20+v55, v20)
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
	v307 = l3 + v300
	v314 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L52
	} else {
		goto L53
	}
L26:
	;
	if v144 == int32(0) {
		v300 = v149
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
	v288 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v288
	v300 = v288
	goto L25
L32:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 4)))
	if v180 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v183 = int32(32)
	goto L35
L34:
	;
	v183 = int32(2)
	goto L35
L35:
	;
	if v180 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v185 = v183
	goto L38
L37:
	;
	v185 = int32(512)
	goto L38
L38:
	;
	v187 = int32(base.Ui32(v185) >> (uint(int32(8)) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v245 = v228
	v249 = v232
	goto L47
L40:
	;
	v228 = v166
	v232 = v171
	goto L39
L41:
	;
	goto L42
L42:
	;
	v195, v195__h = base.Simd_p_fx208(m, v187, v185)
	v197 = v171 & int32(2147483632)
	v208 = v166
	v212 = v197
	goto L43
L43:
	;
	base.Simd_p_v128_store(m, v208, int32(0), v195, v195__h)
	v220 = int32(16)
	base.Simd_p_v128_store(m, v208, v220, v195, v195__h)
	v225 = v212 - v220
	if v225 != 0 {
		v208 = v208 + int32(32)
		v212 = v225
		goto L43
	} else {
		goto L45
	}
L44:
	;
	if v171 == v197 {
		goto L31
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v228 = v166 + v197<<(uint(int32(1))%32)
	v232 = v171 & int32(15)
	goto L39
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v187)
	v262 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v262)), 0, 1))) = uint8(v185)
	v268 = v249 - v262
	if v268 != 0 {
		v245 = v245 + int32(2)
		v249 = v268
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L31
L49:
	;
	goto L48
L50:
	;
	m.G0 = v20 + int32(32)
	return
L51:
	;
	goto L50
L52:
	;
	if v314 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	if v314 == int32(0) {
		goto L51
	} else {
		goto L74
	}
L55:
	;
	v318 = v307 - int32(1)
	if base.Ui32(v318) < base.Ui32(l3) {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L62
	}
L58:
	;
	v320 = l3
	v324 = v318
	goto L59
L59:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	v330 = int32(-1)
	v331 = v329 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v331)
	v334 = v328 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))) = uint8(v334)
	v336 = int32(1)
	v337 = v320 + v336
	v339 = v324 - v336
	if base.Ui32(v337) <= base.Ui32(v339) {
		v320 = v337
		v324 = v339
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L51
L61:
	;
	goto L60
L62:
	;
	v342 = v307 - l3
	if base.Ui32(v342) < base.Ui32(int32(16)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v378 = v370
	goto L71
L64:
	;
	v370 = l3
	goto L63
L65:
	;
	goto L66
L66:
	;
	v346 = v342 & int32(-16)
	v348 = l3
	v350 = v346
	goto L67
L67:
	;
	v356 = int32(0)
	base.Simd_p_fx3(m, v348)
	v361 = int32(16)
	v364 = v350 - v361
	if v364 != 0 {
		v348 = v348 + v361
		v350 = v364
		goto L67
	} else {
		goto L69
	}
L68:
	;
	if v342 == v346 {
		goto L51
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	v370 = l3 + v346
	goto L63
L71:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	v384 = v382 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))) = uint8(v384)
	v387 = v378 + int32(1)
	if v387 != v307 {
		v378 = v387
		goto L71
	} else {
		goto L73
	}
L72:
	;
	goto L51
L73:
	;
	goto L72
L74:
	;
	v392 = v307 - int32(1)
	if base.Ui32(v392) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L75
	}
L75:
	;
	v397 = v307 - int32(2)
	v399 = l3 + int32(1)
	if base.Ui32(v399) < base.Ui32(v397) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v461 = v453
	v464 = v456
	goto L90
L77:
	;
	v401 = v397
	goto L79
L78:
	;
	v401 = v399
	goto L79
L79:
	;
	v402 = l3 ^ int32(-1) + v401
	v404 = base.B2i32(v402 != int32(0))
	v406 = int32(1)
	v408 = int32(base.Ui32(v402-v404)>>(uint(v406)%32)) + v404
	v410 = v408 + v406
	if base.Ui32(v410) < base.Ui32(int32(32)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v453 = l3
	v456 = v392
	goto L76
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v422 = v410 & int32(-16)
	v425 = l3
	v427 = v307 - int32(16)
	v428 = v422
	goto L86
L84:
	;
	if base.Ui32(v399+v408) <= base.Ui32(v307+(v408^int32(-1))) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v453 = l3
	v456 = v392
	goto L76
L86:
	;
	v433 = int32(0)
	v437, v437__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v427, v425, v437, v437__h)
	v445 = int32(16)
	v450 = v428 - v445
	if v450 != 0 {
		v425 = v425 + v445
		v427 = v427 - v445
		v428 = v450
		goto L86
	} else {
		goto L88
	}
L87:
	;
	if v410 == v422 {
		goto L51
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v453 = l3 + v422
	v456 = v392 - v422
	goto L76
L90:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v469)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))) = uint8(v468)
	v472 = int32(1)
	v473 = v461 + v472
	v475 = v464 - v472
	if base.Ui32(v473) < base.Ui32(v475) {
		v461 = v473
		v464 = v475
		goto L90
	} else {
		goto L92
	}
L91:
	;
	goto L51
L92:
	;
	goto L91
}
func F_my_uca_strnxfrm_nopad_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v197 int32
	_ = v197
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v358, v358__h uint64
	_, _ = v358, v358__h
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_utf8mb3(m, v20+int32(8), v20)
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
		v300 = v149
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
	v65 = F_my_uca_scanner_next_utf8mb3(m, v20+v55, v20)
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
	v307 = l3 + v300
	v314 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L52
	} else {
		goto L53
	}
L26:
	;
	if v144 == int32(0) {
		v300 = v149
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
	v288 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v288
	v300 = v288
	goto L25
L32:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 4)))
	if v180 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v183 = int32(32)
	goto L35
L34:
	;
	v183 = int32(2)
	goto L35
L35:
	;
	if v180 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v185 = v183
	goto L38
L37:
	;
	v185 = int32(512)
	goto L38
L38:
	;
	v187 = int32(base.Ui32(v185) >> (uint(int32(8)) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v245 = v228
	v249 = v232
	goto L47
L40:
	;
	v228 = v166
	v232 = v171
	goto L39
L41:
	;
	goto L42
L42:
	;
	v195, v195__h = base.Simd_p_fx208(m, v187, v185)
	v197 = v171 & int32(2147483632)
	v208 = v166
	v212 = v197
	goto L43
L43:
	;
	base.Simd_p_v128_store(m, v208, int32(0), v195, v195__h)
	v220 = int32(16)
	base.Simd_p_v128_store(m, v208, v220, v195, v195__h)
	v225 = v212 - v220
	if v225 != 0 {
		v208 = v208 + int32(32)
		v212 = v225
		goto L43
	} else {
		goto L45
	}
L44:
	;
	if v171 == v197 {
		goto L31
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v228 = v166 + v197<<(uint(int32(1))%32)
	v232 = v171 & int32(15)
	goto L39
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v187)
	v262 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v262)), 0, 1))) = uint8(v185)
	v268 = v249 - v262
	if v268 != 0 {
		v245 = v245 + int32(2)
		v249 = v268
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L31
L49:
	;
	goto L48
L50:
	;
	m.G0 = v20 + int32(32)
	return
L51:
	;
	goto L50
L52:
	;
	if v314 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	if v314 == int32(0) {
		goto L51
	} else {
		goto L74
	}
L55:
	;
	v318 = v307 - int32(1)
	if base.Ui32(v318) < base.Ui32(l3) {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L62
	}
L58:
	;
	v320 = l3
	v324 = v318
	goto L59
L59:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	v330 = int32(-1)
	v331 = v329 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v331)
	v334 = v328 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))) = uint8(v334)
	v336 = int32(1)
	v337 = v320 + v336
	v339 = v324 - v336
	if base.Ui32(v337) <= base.Ui32(v339) {
		v320 = v337
		v324 = v339
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L51
L61:
	;
	goto L60
L62:
	;
	v342 = v307 - l3
	if base.Ui32(v342) < base.Ui32(int32(16)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v378 = v370
	goto L71
L64:
	;
	v370 = l3
	goto L63
L65:
	;
	goto L66
L66:
	;
	v346 = v342 & int32(-16)
	v348 = l3
	v350 = v346
	goto L67
L67:
	;
	v356 = int32(0)
	base.Simd_p_fx3(m, v348)
	v361 = int32(16)
	v364 = v350 - v361
	if v364 != 0 {
		v348 = v348 + v361
		v350 = v364
		goto L67
	} else {
		goto L69
	}
L68:
	;
	if v342 == v346 {
		goto L51
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	v370 = l3 + v346
	goto L63
L71:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	v384 = v382 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))) = uint8(v384)
	v387 = v378 + int32(1)
	if v387 != v307 {
		v378 = v387
		goto L71
	} else {
		goto L73
	}
L72:
	;
	goto L51
L73:
	;
	goto L72
L74:
	;
	v392 = v307 - int32(1)
	if base.Ui32(v392) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L75
	}
L75:
	;
	v397 = v307 - int32(2)
	v399 = l3 + int32(1)
	if base.Ui32(v399) < base.Ui32(v397) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v461 = v453
	v464 = v456
	goto L90
L77:
	;
	v401 = v397
	goto L79
L78:
	;
	v401 = v399
	goto L79
L79:
	;
	v402 = l3 ^ int32(-1) + v401
	v404 = base.B2i32(v402 != int32(0))
	v406 = int32(1)
	v408 = int32(base.Ui32(v402-v404)>>(uint(v406)%32)) + v404
	v410 = v408 + v406
	if base.Ui32(v410) < base.Ui32(int32(32)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v453 = l3
	v456 = v392
	goto L76
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v422 = v410 & int32(-16)
	v425 = l3
	v427 = v307 - int32(16)
	v428 = v422
	goto L86
L84:
	;
	if base.Ui32(v399+v408) <= base.Ui32(v307+(v408^int32(-1))) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v453 = l3
	v456 = v392
	goto L76
L86:
	;
	v433 = int32(0)
	v437, v437__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v427, v425, v437, v437__h)
	v445 = int32(16)
	v450 = v428 - v445
	if v450 != 0 {
		v425 = v425 + v445
		v427 = v427 - v445
		v428 = v450
		goto L86
	} else {
		goto L88
	}
L87:
	;
	if v410 == v422 {
		goto L51
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v453 = l3 + v422
	v456 = v392 - v422
	goto L76
L90:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v469)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))) = uint8(v468)
	v472 = int32(1)
	v473 = v461 + v472
	v475 = v464 - v472
	if base.Ui32(v473) < base.Ui32(v475) {
		v461 = v473
		v464 = v475
		goto L90
	} else {
		goto L92
	}
L91:
	;
	goto L51
L92:
	;
	goto L91
}
func F_my_uca_strnxfrm_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_ucs2(m, v20+int32(8), v20)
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
	v65 = F_my_uca_scanner_next_ucs2(m, v20+v55, v20)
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
