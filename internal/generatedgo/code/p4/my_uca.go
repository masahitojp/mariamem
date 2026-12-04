package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_coll_init_utf8mb3(m *base.Module, l0 int32, l1 int32) int32 {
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
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18428232, 0, 4)))
	if v28 == v30 {
		v46 = int32(18428248)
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
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18428236, 0, 4)))
	if v34 == v28 {
		v46 = int32(18428252)
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18428240, 0, 4)))
	if v39 == v28 {
		v46 = int32(18428256)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18428244, 0, 4)))
	if v28 != v42 {
		v54 = int32(0)
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v46 = int32(18428260)
	goto L18
}
func F_my_uca_hash_sort_nopad_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v82 int32
	_ = v82
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v17
	v21 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v9+int32(8), v9)
	mBase = m.M
	if int32(0) < v21 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = v21
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v9 + int32(32)
	return
L4:
	;
	v31 = int32(base.Ui32(v26) >> (uint(int32(8)) % 32))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v32 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L3
L6:
	;
	v82 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v9+int32(8), v9)
	mBase = m.M
	if int32(0) < v82 {
		v26 = v82
		goto L4
	} else {
		goto L15
	}
L7:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v61 + int32(3)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v61+v65&int32(63))*(v26&int32(255)) + v65<<(uint(int32(8))%32) ^ v65
	goto L6
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35 + int32(3)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v35+v39&int32(63))*v31 + v39<<(uint(int32(8))%32) ^ v39
	goto L7
L9:
	;
	goto L10
L10:
	;
	m.T0[v32].(func(*base.Module, int32, int32))(m, l0, v31)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v51 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	m.T0[v51].(func(*base.Module, int32, int32))(m, l0, v26&int32(255))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L6
L15:
	;
	goto L5
}
func F_my_uca_hash_sort_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	v36 = F_my_uca_scanner_next_utf8mb3(m, v12+v17, v12)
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
	v66 = F_my_uca_scanner_next_utf8mb3(m, v12+int32(8), v12)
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
	v189 = F_my_uca_scanner_next_utf8mb3(m, v12+int32(8), v12)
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
func F_my_uca_scanner_next_generic(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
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
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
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
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v269
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12 + int32(2)
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
	if v17 != 0 {
		v269 = v17
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v21, v10+int32(12), v24, v25)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	return int32(0)
L7:
	;
	if int32(0) < v28 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v36 = v28
	goto L11
L9:
	;
	goto L10
L10:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v258) <= base.Ui32(v257) {
		v269 = int32(-1)
		goto L1
	} else {
		goto L63
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41 + v36
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if base.Ui32(v46) < base.Ui32(v44) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	v269 = int32(65533)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	if v51 == int32(0) {
		v67 = v44
		goto L19
	} else {
		goto L20
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(0)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 104, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 20, 4)))
	v245 = m.T0[v244].(func(*base.Module, int32, int32, int32, int32) int32)(m, v238, v10+int32(12), v241, v242)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L6
	} else {
		goto L61
	}
L17:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v72)), 0, 1))))
	v227 = v79 + v69*v223<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v227 + int32(2)
	v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 2))))
	if v231 != 0 {
		v269 = v231
		goto L1
	} else {
		goto L60
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v64 + int32(26)
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 24, 2))))
	if v218 == int32(0) {
		goto L16
	} else {
		goto L59
	}
L19:
	;
	v69 = v67 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v69
	v72 = int32(base.Ui32(v67) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v72<<(uint(int32(2))%32))), 0, 4)))
	if v79 != 0 {
		goto L17
	} else {
		goto L24
	}
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v44&int32(4095))), 0, 1))))
	if v58&int32(129) == int32(0) {
		v67 = v44
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v64 = F_my_uca_context_weight_find(m, l0, l1, v44, int32(6))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	if v64 != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v67 = v66
	goto L19
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 4)))
	switch v82 {
	case 0:
		goto L31
	case 1:
		goto L30
	case 2:
		goto L29
	default:
		goto L28
	}
L25:
	;
	v269 = v214
	goto L1
L26:
	;
	v202 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v202)
	v205 = v200 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v205)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v214 = v201 & int32(65535)
	goto L25
L27:
	;
	v200 = v87
	v201 = int32(base.Ui32(v87)>>(uint(int32(15))%32)) | int32(64320)
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	v214 = int32(0)
	goto L25
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	v214 = int32(2)
	goto L25
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	v214 = int32(32)
	goto L25
L31:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v87 = v83 + v84<<(uint(int32(8))%32)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(56))), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v96) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104<<(uint(int32(1))%32))), 13654136, 2))))
	v200 = v184
	v201 = int32(64321)
	goto L26
L33:
	;
	if base.Ui32(v87-int32(19968)) < base.Ui32(int32(20992)) {
		goto L27
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v87-int32(19968)) < base.Ui32(int32(20902)) {
		goto L53
	} else {
		goto L54
	}
L36:
	;
	v104 = v87 - int32(64014)
	if base.B2i32(base.Ui32(v104) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v104)%32))&int32(1)) != 0 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v87, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if base.B2i32(v87&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v87-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v200 = v87
	v201 = int32(base.Ui32(v87)>>(uint(int32(15))%32)) + int32(64384)
	goto L26
L40:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v87-int32(183970)) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v87-int32(191457)) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v87-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v200 = v87 + int32(4096)
	v201 = int32(64256)
	goto L26
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v87-int32(111360)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v200 = v87 + int32(20112)
	v201 = int32(64257)
	goto L26
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v87-int32(101632)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v200 = v87 + int32(29952)
	v201 = int32(64258)
	goto L26
L51:
	;
	goto L52
L52:
	;
	v200 = v87
	v201 = int32(base.Ui32(v87)>>(uint(int32(15))%32)) + int32(64448)
	goto L26
L53:
	;
	v175 = int32(64320)
	goto L55
L54:
	;
	v175 = int32(64448)
	goto L55
L55:
	;
	if base.Ui32(v87-int32(13312)) < base.Ui32(int32(6582)) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v180 = int32(64384)
	goto L58
L57:
	;
	v180 = v175
	goto L58
L58:
	;
	v200 = v87
	v201 = int32(base.Ui32(v87)>>(uint(int32(15))%32)) + v180
	goto L26
L59:
	;
	v269 = v218
	goto L1
L60:
	;
	goto L16
L61:
	;
	if int32(0) < v245 {
		v36 = v245
		goto L11
	} else {
		goto L62
	}
L62:
	;
	goto L12
L63:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 84, 4)))
	v262 = v257 + v261
	if base.Ui32(v258) < base.Ui32(v262) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v264 = v258
	goto L66
L65:
	;
	v264 = v262
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v264
	v269 = int32(65535)
	goto L1
}
func F_my_uca_scanner_next_utf32(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v280
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9 + int32(2)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	if v14 != 0 {
		v280 = v14
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v16) < base.Ui32(v17+int32(4)) {
		v261 = v17
		v263 = v16
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	if base.Ui32(v263) <= base.Ui32(v261) {
		v280 = int32(-1)
		goto L1
	} else {
		goto L62
	}
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	v23 = v21 << (uint(int32(16)) % 32)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if base.Ui32(int32(1114111)) < base.Ui32(v23|v24<<(uint(int32(24))%32)) {
		v261 = v17
		v263 = v16
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))))
	v34 = v30 | v31<<(uint(int32(8))%32)
	v38 = v17
	v39 = v34 | v23
	v41 = v30
	v42 = v34
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38 + int32(4)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if base.Ui32(v48) < base.Ui32(v39) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v261 = v240
	v263 = v239
	goto L6
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	return int32(65533)
L12:
	;
	goto L13
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
	if v54 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v239) < base.Ui32(v240+int32(4)) {
		v261 = v240
		v263 = v239
		goto L6
	} else {
		goto L60
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v41
	v80 = int32(base.Ui32(v39) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v80<<(uint(int32(2))%32))), 0, 4)))
	if v87 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4)))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v42&int32(4095))), 0, 1))))
	if v61&int32(129) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v67 = F_my_uca_context_weight_find(m, l0, l1, v39, int32(6))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	if v67 == int32(0) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v67 + int32(26)
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 2))))
	if v76 != 0 {
		v280 = v76
		goto L1
	} else {
		goto L21
	}
L21:
	;
	goto L14
L22:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 24, 4)))
	switch v92 {
	case 0:
		goto L31
	case 1:
		goto L30
	case 2:
		goto L29
	default:
		goto L28
	}
L23:
	;
	goto L24
L24:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v80)), 0, 1))))
	v231 = v87 + v41*v227<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v231 + int32(2)
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))))
	if v235 != 0 {
		v280 = v235
		goto L1
	} else {
		goto L59
	}
L25:
	;
	v280 = v224
	goto L1
L26:
	;
	v212 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v212)
	v215 = v210 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v215)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	v224 = v211 & int32(65535)
	goto L25
L27:
	;
	v210 = v97
	v211 = int32(base.Ui32(v97)>>(uint(int32(15))%32)) | int32(64320)
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	v224 = int32(0)
	goto L25
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	v224 = int32(2)
	goto L25
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13654112)
	v224 = int32(32)
	goto L25
L31:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v97 = v93 + v94<<(uint(int32(8))%32)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(56))), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v106) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114<<(uint(int32(1))%32))), 13654136, 2))))
	v210 = v194
	v211 = int32(64321)
	goto L26
L33:
	;
	if base.Ui32(v97-int32(19968)) < base.Ui32(int32(20992)) {
		goto L27
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if base.Ui32(v97-int32(19968)) < base.Ui32(int32(20902)) {
		goto L53
	} else {
		goto L54
	}
L36:
	;
	v114 = v97 - int32(64014)
	if base.B2i32(base.Ui32(v114) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v114)%32))&int32(1)) != 0 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v97, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if base.B2i32(v97&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v97-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v210 = v97
	v211 = int32(base.Ui32(v97)>>(uint(int32(15))%32)) + int32(64384)
	goto L26
L40:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v97-int32(183970)) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v97-int32(191457)) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v97-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v210 = v97 + int32(4096)
	v211 = int32(64256)
	goto L26
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v97-int32(111360)) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v210 = v97 + int32(20112)
	v211 = int32(64257)
	goto L26
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v97-int32(101632)) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v210 = v97 + int32(29952)
	v211 = int32(64258)
	goto L26
L51:
	;
	goto L52
L52:
	;
	v210 = v97
	v211 = int32(base.Ui32(v97)>>(uint(int32(15))%32)) + int32(64448)
	goto L26
L53:
	;
	v185 = int32(64320)
	goto L55
L54:
	;
	v185 = int32(64448)
	goto L55
L55:
	;
	if base.Ui32(v97-int32(13312)) < base.Ui32(int32(6582)) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v190 = int32(64384)
	goto L58
L57:
	;
	v190 = v185
	goto L58
L58:
	;
	v210 = v97
	v211 = int32(base.Ui32(v97)>>(uint(int32(15))%32)) + v190
	goto L26
L59:
	;
	goto L14
L60:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 3, 1))))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2, 1))))
	v248 = v244 | v245<<(uint(int32(8))%32)
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 1, 1))))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	v255 = v249<<(uint(int32(16))%32) | v252<<(uint(int32(24))%32)
	if base.Ui32(v255) < base.Ui32(int32(1114112)) {
		v38 = v240
		v39 = v248 | v255
		v41 = v244
		v42 = v248
		goto L9
	} else {
		goto L61
	}
L61:
	;
	goto L10
L62:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 84, 4)))
	v271 = v261 + v270
	if base.Ui32(v263) < base.Ui32(v271) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v273 = v263
	goto L65
L64:
	;
	v273 = v271
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v273
	return int32(65535)
}
func F_my_uca_strnncoll_multilevel_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v271 int32
	_ = v271
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v481 int32
	_ = v481
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v540 int32
	_ = v540
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v581 int32
	_ = v581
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
	return v581
L2:
	;
	v581 = int32(0)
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
		goto L54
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
	v291 = int32(1)
	v294 = int32(base.Ui32(v32) >> (uint(v291) % 32))
	if v294 != 0 {
		v32 = v294
		v33 = v33 + v291
		goto L10
	} else {
		goto L53
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v44 = int32(13654112)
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
	v271 = v225
	goto L41
L41:
	;
	if v271 != 0 {
		v581 = v271
		goto L1
	} else {
		goto L52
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
	v251 = v13 + int32(-56)
	v252 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v13+int32(-24), v251)
	mBase = m.M
	v257 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v13+int32(-48), v251)
	mBase = m.M
	if v252 <= int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v264 = base.B2i32(v257 != v252) & base.B2i32(v257 < int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v264)
	if v264 != 0 {
		goto L12
	} else {
		goto L51
	}
L48:
	;
	goto L47
L49:
	;
	if v257 == v252 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v271 = v252 - v257
	goto L41
L52:
	;
	goto L12
L53:
	;
	goto L11
L54:
	;
	v306 = v17
	v307 = v7
	goto L55
L55:
	;
	if v306&int32(1) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L2
L57:
	;
	v560 = int32(1)
	v563 = int32(base.Ui32(v306) >> (uint(v560) % 32))
	if v563 != 0 {
		v306 = v563
		v307 = v307 + v560
		goto L55
	} else {
		goto L97
	}
L58:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v318 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v318
	v325 = v13 + int32(-24)
	v327 = v13 + int32(-48)
	v330 = v315 + v307*int32(40)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 36, 4)))
	v332 = int32(0)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v344 = v342 - v343
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v347 = v345 - v346
	if base.Ui32(v344) < base.Ui32(v347) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	if v499 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L60:
	;
	v499 = v481
	goto L59
L61:
	;
	v349 = v344
	goto L63
L62:
	;
	v349 = v347
	goto L63
L63:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v349) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v353 = v331 + int32(655360)
	v357 = v346
	v359 = v349
	goto L67
L65:
	;
	v428 = v346
	v430 = v349
	goto L66
L66:
	;
	if v430 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L79
	}
L67:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 1, 1))))
	v373 = int32(2)
	v375 = v353 + v368<<(uint(int32(10))%32) + v372<<(uint(v373)%32)
	v376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 2))))
	v378 = v376 << (uint(int32(16)) % 32)
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+v373)), 0, 2))))
	v382 = v378 | v381
	if v382 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L69
	}
L68:
	;
	v428 = v419
	v430 = v422
	goto L66
L69:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
	v390 = int32(2)
	v392 = v353 + v385<<(uint(int32(10))%32) + v389<<(uint(v390)%32)
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 2))))
	v395 = v393 << (uint(int32(16)) % 32)
	v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v390)), 0, 2))))
	v399 = v395 | v398
	if v399 != v382 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	if v399 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v414 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4))) = v367 + v414
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v419 = v417 + v414
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4))) = v419
	v422 = v359 - v414
	if base.Ui32(int32(1)) < base.Ui32(v422) {
		v357 = v419
		v359 = v422
		goto L67
	} else {
		goto L78
	}
L73:
	;
	v404 = int32(0)
	if base.B2i32(v378 == v395)&base.B2i32(base.B2i32(v381 == v404) != base.B2i32(v398 == v404)) != 0 {
		v481 = v332
		goto L60
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(v382) < base.Ui32(v399) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v413 = int32(-1)
	goto L77
L76:
	;
	v413 = int32(1)
	goto L77
L77:
	;
	v499 = v413
	goto L59
L78:
	;
	goto L68
L79:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	if v440-v441 != int32(1) {
		v481 = v332
		goto L60
	} else {
		goto L80
	}
L80:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	if v445-v428 != int32(1) {
		v481 = v332
		goto L60
	} else {
		goto L81
	}
L81:
	;
	v450 = v331 + int32(917504)
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))))
	v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v451<<(uint(int32(1))%32))), 0, 2))))
	if v455 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L82
	}
L82:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v458<<(uint(int32(1))%32))), 0, 2))))
	if v462 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L83
	}
L83:
	;
	v465 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4))) = v441 + v465
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4))) = v468 + v465
	v481 = v455 - v462
	goto L60
L84:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	if base.Ui32(v503) <= base.Ui32(v502) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	v540 = v499
	goto L86
L86:
	;
	if v540 != 0 {
		v581 = v540
		goto L1
	} else {
		goto L96
	}
L87:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	if base.Ui32(v506) <= base.Ui32(v505) {
		goto L57
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v330
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
	goto L91
L90:
	;
	goto L89
L91:
	;
	v525 = v13 + int32(-56)
	v526 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v13+int32(-24), v525)
	mBase = m.M
	v531 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v13+int32(-48), v525)
	mBase = m.M
	if v526 <= int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v540 = v526 - v531
	goto L86
L93:
	;
	goto L92
L94:
	;
	if v531 == v526 {
		goto L91
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	goto L57
L97:
	;
	goto L56
}
func F_my_uca_strnncoll_multilevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v44 = int32(13654112)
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
	v252 = F_my_uca_scanner_next_utf8mb3(m, v13+int32(-24), v13+int32(-56))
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
	v260 = F_my_uca_scanner_next_utf8mb3(m, v13+int32(-48), v13+int32(-56))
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
	v322 = int32(13654112)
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
	v530 = F_my_uca_scanner_next_utf8mb3(m, v13+int32(-24), v13+int32(-56))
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
	v536 = F_my_uca_scanner_next_utf8mb3(m, v13+int32(-48), v13+int32(-56))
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
func F_my_uca_strnncoll_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v219 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v9+int32(-24), v218)
	mBase = m.M
	v224 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v9+int32(-48), v218)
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
func F_my_uca_strnncoll_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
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
	return v243
L2:
	;
	if v196 != 0 {
		v243 = v196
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
		v243 = int32(0)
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
	v219 = F_my_uca_scanner_next_utf8mb4(m, v9+int32(-24), v9+int32(-56))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if l5 != 0 {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	goto L33
L35:
	;
	return int32(0)
L36:
	;
	v227 = F_my_uca_scanner_next_utf8mb4(m, v9+int32(-48), v9+int32(-56))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v219 <= int32(0) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	if v219 == v227 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	v232 = int32(0)
	v236 = base.B2i32(v219 != v227) & base.B2i32(v227 < v232)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v236)
	if v236 != 0 {
		v243 = v232
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v243 = v219 - v227
	goto L1
L43:
	;
	goto L42
}
func F_my_uca_strnncollsp_nchars_multilevel_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v133 int32
	_ = v133
	var v157 int32
	_ = v157
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v157
L2:
	;
	v27 = v15
	v28 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v157 = int32(0)
	goto L1
L5:
	;
	if v27&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v34 = m.G0
	v36 = v34 - int32(80)
	m.G0 = v36
	v38 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 56, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 60, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 64, 4))) = l2 + l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4))) = v32 + v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = l4 + l3
	v59 = l5
	v60 = l5
	goto L11
L8:
	;
	goto L9
L9:
	;
	v133 = int32(base.Ui32(v27) >> (uint(int32(1)) % 32))
	if v133 != 0 {
		v27 = v133
		v28 = v28 + int32(40)
		goto L5
	} else {
		goto L28
	}
L10:
	;
	m.G0 = v36 + int32(80)
	if v112 != 0 {
		v157 = v112
		goto L1
	} else {
		goto L27
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = int32(0)
	F_my_uca_scanner_next_pad_trim_generic(m, v36+int32(12), v36+int32(56), v36+int32(24), v59, l6, v36+int32(20))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v112 = int32(0)
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_generic(m, v36+int32(12), v36+int32(32), v36+int32(24), v60, l6, v36+int32(20))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v91 = v79 - v90
	if v91 != 0 {
		v112 = v91
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	if v92 == int32(2) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L12
L18:
	;
	if l6&int32(1) == int32(0) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	v59 = v59 - v78
	v60 = v60 - v108
	goto L11
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v99&int32(131072) == int32(0) {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v59) < base.Ui32(v60) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v112 = int32(-1)
	goto L10
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v59) <= base.Ui32(v60) {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	v112 = int32(1)
	goto L10
L27:
	;
	goto L9
L28:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_multilevel_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v125 int32
	_ = v125
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v125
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
	v125 = int32(0)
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
	v27 = m.G0
	v29 = v27 - int32(80)
	m.G0 = v29
	v31 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v24 + v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4))) = l3 + l4
	v45 = l5
	v49 = l5
	goto L12
L8:
	;
	goto L9
L9:
	;
	v104 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
	if v104 != 0 {
		v19 = v104
		v20 = v20 + int32(40)
		goto L5
	} else {
		goto L26
	}
L10:
	;
	if v96 != 0 {
		v125 = v96
		goto L1
	} else {
		goto L25
	}
L11:
	;
	m.G0 = v29 + int32(80)
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = int32(0)
	v55 = v29 + int32(12)
	v59 = v29 + int32(24)
	v61 = v29 + int32(20)
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m, v55, v29+int32(56), v59, v45, l6, v61)
	mBase = m.M
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m, v55, v29+int32(32), v59, v49, l6, v61)
	mBase = m.M
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v75 = v64 - v74
	if v75 != 0 {
		v96 = v75
		goto L11
	} else {
		goto L14
	}
L13:
	;
	v96 = int32(0)
	goto L11
L14:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	if v76 == int32(2) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	if l6&int32(1) == int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v45 = v45 - v63
	v49 = v49 - v92
	goto L12
L19:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v83&int32(131072) == int32(0) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	if base.Ui32(v45) < base.Ui32(v49) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v96 = int32(-1)
	goto L11
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v45) <= base.Ui32(v49) {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v96 = int32(1)
	goto L11
L25:
	;
	goto L9
L26:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_multilevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	v26 = F_my_uca_strnncollsp_nchars_onelevel_utf16(m, l0, v24+v20, l1, l2, l3, l4, l5, l6)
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
func F_my_uca_strnncollsp_nchars_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	v14 = int32(13654112)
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
	F_my_uca_scanner_next_pad_trim_utf16(m, v12+int32(12), v12+int32(56), v12+int32(24), v28, l7, v12+int32(20))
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
	F_my_uca_scanner_next_pad_trim_utf16(m, v12+int32(12), v12+int32(32), v12+int32(24), v32, l7, v12+int32(20))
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
func F_my_uca_strnncollsp_nchars_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	v14 = int32(13654112)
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
	F_my_uca_scanner_next_pad_trim_utf8mb3(m, v12+int32(12), v12+int32(56), v12+int32(24), v28, l7, v12+int32(20))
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
	F_my_uca_scanner_next_pad_trim_utf8mb3(m, v12+int32(12), v12+int32(32), v12+int32(24), v32, l7, v12+int32(20))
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
func F_my_uca_strnncollsp_nopad_multilevel_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v96 int32
	_ = v96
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v14
	goto L1
L1:
	;
	v40 = F_my_uca_scanner_next_generic(m, v10+int32(-24), v10+int32(-56))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v53 = v40 - v48
	if v53 != 0 {
		v96 = v53
		goto L9
	} else {
		goto L10
	}
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	v48 = F_my_uca_scanner_next_generic(m, v10+int32(-48), v10+int32(-56))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v40 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v40 == v48 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	m.G0 = v12 - int32(-64)
	return v96
L10:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v56 = int32(base.Ui32(v54) >> (uint(int32(1)) % 32))
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v64 = v56
	v65 = int32(40)
	goto L14
L12:
	;
	goto L13
L13:
	;
	v96 = int32(0)
	goto L9
L14:
	;
	if v64&int32(1) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v71 = F_my_uca_strnncollsp_onelevel_generic(m, l0, v69+v65, l1, l2, l3, l4)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v77 = int32(base.Ui32(v64) >> (uint(int32(1)) % 32))
	if v77 != 0 {
		v64 = v77
		v65 = v65 + int32(40)
		goto L14
	} else {
		goto L21
	}
L19:
	;
	if v71 != 0 {
		v96 = v71
		goto L9
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	goto L15
}
func F_my_uca_strnncollsp_nopad_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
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
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v177 int32
	_ = v177
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v13 = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l3 + l4
	v24 = v8 + int32(-24)
	v26 = v8 + int32(-48)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v40 = v38 - v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v43 = v41 - v42
	if base.Ui32(v40) < base.Ui32(v43) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v228
L2:
	;
	if v195 != 0 {
		v228 = v195
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v195 = v177
	goto L2
L4:
	;
	v45 = v40
	goto L6
L5:
	;
	v45 = v43
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v45) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v49 = v27 + int32(655360)
	v53 = v42
	v55 = v45
	goto L10
L8:
	;
	v124 = v42
	v126 = v45
	goto L9
L9:
	;
	if v126 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v69 = int32(2)
	v71 = v49 + v64<<(uint(int32(10))%32) + v68<<(uint(v69)%32)
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
	v74 = v72 << (uint(int32(16)) % 32)
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v69)), 0, 2))))
	v78 = v74 | v77
	if v78 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v124 = v115
	v126 = v118
	goto L9
L12:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))))
	v86 = int32(2)
	v88 = v49 + v81<<(uint(int32(10))%32) + v85<<(uint(v86)%32)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))))
	v91 = v89 << (uint(int32(16)) % 32)
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v86)), 0, 2))))
	v95 = v91 | v94
	if v95 != v78 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v95 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v110 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v63 + v110
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v115 = v113 + v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v115
	v118 = v55 - v110
	if base.Ui32(int32(1)) < base.Ui32(v118) {
		v53 = v115
		v55 = v118
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v100 = int32(0)
	if base.B2i32(v74 == v91)&base.B2i32(base.B2i32(v77 == v100) != base.B2i32(v94 == v100)) != 0 {
		v177 = v6
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v78) < base.Ui32(v95) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v109 = int32(-1)
	goto L20
L19:
	;
	v109 = int32(1)
	goto L20
L20:
	;
	v195 = v109
	goto L2
L21:
	;
	goto L11
L22:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v136-v137 != int32(1) {
		v177 = v6
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v141-v124 != int32(1) {
		v177 = v6
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v146 = v27 + int32(917504)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v147<<(uint(int32(1))%32))), 0, 2))))
	if v151 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v154<<(uint(int32(1))%32))), 0, 2))))
	if v158 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v161 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v137 + v161
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v164 + v161
	v177 = v151 - v158
	goto L3
L27:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v197) <= base.Ui32(v196) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v201) <= base.Ui32(v200) {
		v228 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v216 = v8 + int32(-56)
	v217 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-24), v216)
	mBase = m.M
	v222 = F_my_uca_scanner_next_no_contractions_utf8mb4(m, v8+int32(-48), v216)
	mBase = m.M
	if v217 <= int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v228 = v217 - v222
	goto L1
L34:
	;
	goto L33
L35:
	;
	if v217 == v222 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L34
}
func F_my_uca_strnncollsp_nopad_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v36 = F_my_uca_scanner_next_utf16(m, v8+int32(-24), v8+int32(-56))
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
	v44 = F_my_uca_scanner_next_utf16(m, v8+int32(-48), v8+int32(-56))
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
func F_my_uca_strnncollsp_onelevel_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v35 = F_my_uca_scanner_next_generic(m, v8+int32(-24), v8+int32(-56))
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
	v43 = F_my_uca_scanner_next_generic(m, v8+int32(-48), v8+int32(-56))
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
	v78 = F_my_uca_scanner_next_generic(m, v8+int32(-24), v8+int32(-56))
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
	v112 = F_my_uca_scanner_next_generic(m, v8+int32(-48), v8+int32(-56))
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
func F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	if l7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v243
	m.G0 = v20 + int32(32)
	return
L2:
	;
	v23 = l4 - int32(1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v37 = l3
	v38 = int32(0)
	goto L8
L3:
	;
	v219 = l3
	v228 = l6
	goto L4
L4:
	;
	v241 = v228 - l6
	v243 = v219 - l3
	v249 = int32(0)
	goto L1
L5:
	;
	v219 = v174
	v228 = l6 + v176
	goto L4
L6:
	;
	v241 = v201
	v243 = v203
	v249 = int32(2)
	goto L1
L7:
	;
	v201 = v38
	v203 = v37 - l3
	goto L6
L8:
	;
	v46 = l6 + v38
	v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if int32(0) <= v47 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	if base.Ui32(l4) <= base.Ui32(v37) {
		goto L7
	} else {
		goto L39
	}
L10:
	;
	goto L9
L11:
	;
	v176 = v38 + int32(1)
	if v176 != l7 {
		v37 = v174
		v38 = v176
		goto L8
	} else {
		goto L38
	}
L12:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v158 == int32(0) {
		goto L7
	} else {
		goto L36
	}
L13:
	;
	v53 = v27 + v47*v25<<(uint(int32(1))%32)
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))))
	if v54 == int32(0) {
		v174 = v37
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13654112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v46 + (l7 - v38)
	v72 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v20+int32(8), v20)
	mBase = m.M
	if int32(0) < v72 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2, 2))))
	if v57 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	if base.Ui32(v85) < base.Ui32(l4) {
		goto L33
	} else {
		goto L34
	}
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v85 = v37
	v86 = v72
	v88 = v37 - l3
	v89 = v76
	goto L22
L20:
	;
	v128 = v37
	goto L21
L21:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v138 = v137 - l6
	v139 = v128 - l3
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))))
	if v141 != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	if v89 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v128 = v114
	goto L21
L24:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v201 = v96 - l6
	v203 = v88
	goto L6
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v23) <= base.Ui32(v85) {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v99 = int32(8)
	v105 = v86<<(uint(v99)%32) | int32(base.Ui32(v86&int32(65280))>>(uint(v99)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))) = uint16(v105)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v109 = v107 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v109
	v111 = int32(2)
	v114 = v85 + v111
	v117 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v20+v99, v20)
	mBase = m.M
	if int32(0) < v117 {
		v85 = v114
		v86 = v117
		v88 = v88 + v111
		v89 = v109
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	v142 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v140 + v142
	v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))))
	if v146 != 0 {
		v241 = v138
		v243 = v139
		v249 = v142
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v241 = v138
	v243 = v139
	v249 = int32(0)
	goto L1
L32:
	;
	goto L31
L33:
	;
	v150 = int32(base.Ui32(v86) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v150)
	v154 = v85 + int32(1)
	goto L35
L34:
	;
	v154 = v85
	goto L35
L35:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v201 = v155 - l6
	v203 = v154 - l3
	goto L6
L36:
	;
	if base.Ui32(v23) <= base.Ui32(v37) {
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v162 = int32(8)
	v166 = v54<<(uint(v162)%32) | int32(base.Ui32(v54)>>(uint(v162)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v166)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v168 - int32(1)
	v174 = v37 + int32(2)
	goto L11
L38:
	;
	goto L5
L39:
	;
	v180 = int32(base.Ui32(v54) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v180)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v183 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v182 - v183
	v201 = v38 + v183
	v203 = v37 - l3 + v183
	goto L6
}
