package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ftb_find_relevance_add_word_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v143 int64
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v168 int32
	_ = v168
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 4)))
	v21 = int32(2)
	v22 = base.I32_div_s(v20, v21)
	if v21 <= v20 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = v22
	v29 = int32(0)
	v30 = v20
	goto L4
L2:
	;
	v78 = v22
	goto L3
L3:
	;
	v91 = int32(0)
	if v78 < v91 {
		v168 = v91
		goto L20
	} else {
		goto L21
	}
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v26<<(uint(int32(2))%32))), 0, 4)))
	v45 = v43 + int32(58)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 52, 4)))
	v47 = int32(1)
	v48 = v46 - v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))))
	if v50&v47 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v78 = v74
	goto L3
L6:
	;
	v69 = base.B2i32(v67 < int32(0))
	if v67 < int32(0) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 108, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v49, l1, l2, v45, v48)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 108, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v49, l1, l2, v45, v48, v16+int32(14))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L10
	} else {
		goto L12
	}
L10:
	;
	return int32(0)
L11:
	;
	v67 = v57
	goto L6
L12:
	;
	v67 = v65
	goto L6
L13:
	;
	v70 = v29
	goto L15
L14:
	;
	v70 = v26
	goto L15
L15:
	;
	if v67 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v71 = v26
	goto L18
L17:
	;
	v71 = v30
	goto L18
L18:
	;
	v74 = base.I32_div_s(v70+v71, int32(2))
	if int32(1) < v71-v70 {
		v26 = v74
		v29 = v70
		v30 = v71
		goto L4
	} else {
		goto L19
	}
L19:
	;
	goto L5
L20:
	;
	m.G0 = v16 + int32(16)
	return v168
L21:
	;
	v96 = v78
	v101 = v78 << (uint(int32(2)) % 32)
	goto L22
L22:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v101)), 0, 4)))
	v113 = v111 + int32(58)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 52, 4)))
	v115 = int32(1)
	v116 = v114 - v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 1))))
	if v118&v115 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v96 = v96 - int32(1)
	v101 = v101 - int32(4)
	goto L22
L25:
	;
	if v133 != 0 {
		goto L31
	} else {
		goto L32
	}
L26:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 108, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v117, l1, l2, v113, v116)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L10
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 108, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v117, l1, l2, v113, v116, v16+int32(15))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L10
	} else {
		goto L30
	}
L29:
	;
	v133 = v125
	goto L25
L30:
	;
	v133 = v131
	goto L25
L31:
	;
	if v96 <= int32(0) {
		v168 = v91
		goto L20
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 8)))
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 8)))
	if v142 == v143 {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 452, 1))))
	if v136&int32(1) == int32(0) {
		v168 = v91
		goto L20
	} else {
		goto L35
	}
L35:
	;
	goto L24
L36:
	;
	if v96 <= int32(0) {
		v168 = v91
		goto L20
	} else {
		goto L40
	}
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 8))) = v142
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v147 = F__ftb_climb_the_tree_2(m, v19, v111, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L10
	} else {
		goto L38
	}
L38:
	;
	if v147 == int32(0) {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v168 = int32(1)
	goto L20
L40:
	;
	goto L24
}
func F_ftb_parse_query_internal_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = l1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(0)
	v16 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 38, 1))) = uint8(v16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(0)
	v22 = l1 + l2
	v27 = F_maria_ft_get_word(m, v13, v8+int32(44), v22, v8+int32(8), v8+int32(24))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	goto L6
L4:
	;
	goto L5
L5:
	;
	m.G0 = v8 + int32(48)
	return int32(0)
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v36, v37, v8+int32(24))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v49 = F_maria_ft_get_word(m, v13, v8+int32(44), v22, v8+int32(8), v8+int32(24))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if v49 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
}
