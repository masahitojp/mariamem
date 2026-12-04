package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_json_get_path_start(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v10
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4))) = int32(-1)
	return
}
func F_json_norm_value_comp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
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
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v8 != v9 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v8 - v9
L2:
	;
	goto L3
L3:
	;
	v13 = int32(0)
	switch v8 - int32(1) {
	case 0:
		goto L8
	case 1:
		goto L7
	case 2:
		goto L6
	case 3:
		goto L5
	default:
		v180 = v13
		goto L4
	}
L4:
	;
	return v180
L5:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v118 != v119 {
		goto L45
	} else {
		goto L46
	}
L6:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v100 != v101 {
		goto L38
	} else {
		goto L39
	}
L7:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v68 == v69 {
		goto L26
	} else {
		goto L27
	}
L8:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v16 == v17 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v29 = int32(8)
	v32 = int32(0)
	goto L17
L10:
	;
	if v16 == int32(0) {
		v180 = v13
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v16) < base.Ui32(v17) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L9
L14:
	;
	v25 = int32(-1)
	goto L16
L15:
	;
	v25 = int32(1)
	goto L16
L16:
	;
	return v25
L17:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v36 = v35 + v29
	v37 = int32(8)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-v37)), 0, 4)))
	v40 = int32(4)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-v40)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v44 = v43 + v29
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-v37)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44-v40)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18486876, 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18486768), v39, v42, v47, v50, int32(0))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v180 = int32(0)
	goto L4
L19:
	;
	return int32(0)
L20:
	;
	if v55 != 0 {
		v180 = v55
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v59 = F_json_norm_value_comp(m, v36, v44)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if v59 != 0 {
		v180 = v59
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v65 = v32 + int32(1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v65) < base.Ui32(v66) {
		v29 = v29 + int32(40)
		v32 = v65
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L18
L25:
	;
	v82 = v73
	v84 = v73
	goto L33
L26:
	;
	if v68 == int32(0) {
		v180 = v13
		goto L4
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v68) < base.Ui32(v69) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v73 = int32(0)
	goto L25
L30:
	;
	v78 = int32(-1)
	goto L32
L31:
	;
	v78 = int32(1)
	goto L32
L32:
	;
	return v78
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v91 = F_json_norm_value_comp(m, v87+v82, v89+v82)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L19
	} else {
		goto L35
	}
L34:
	;
	v180 = int32(0)
	goto L4
L35:
	;
	if v91 != 0 {
		v180 = v91
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v97 = v84 + int32(1)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v97) < base.Ui32(v98) {
		v82 = v82 + int32(32)
		v84 = v97
		goto L33
	} else {
		goto L37
	}
L37:
	;
	goto L34
L38:
	;
	if base.Ui32(v100) < base.Ui32(v101) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18486876, 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18486768), v109, v100, v110, v100, int32(0))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L19
	} else {
		goto L44
	}
L41:
	;
	v106 = int32(-1)
	goto L43
L42:
	;
	v106 = int32(1)
	goto L43
L43:
	;
	return v106
L44:
	;
	return v115
L45:
	;
	if base.Ui32(v118) < base.Ui32(v119) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v118 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	v124 = int32(-1)
	goto L50
L49:
	;
	v124 = int32(1)
	goto L50
L50:
	;
	return v124
L51:
	;
	v180 = v176
	goto L4
L52:
	;
	v176 = int32(0)
	goto L51
L53:
	;
	goto L54
L54:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	if v133 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	v176 = v167 - v169
	goto L51
L56:
	;
	v165 = v127
	v167 = int32(0)
	goto L55
L57:
	;
	goto L58
L58:
	;
	v137 = int32(1)
	v141 = v126 + v137
	v142 = v127
	v143 = v118 - v137
	v144 = v133
	goto L60
L59:
	;
	v165 = v161
	v167 = v163
	goto L55
L60:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v144 != v146 {
		v161 = v142
		v163 = v144
		goto L59
	} else {
		goto L62
	}
L61:
	;
	v161 = v155
	v163 = int32(0)
	goto L59
L62:
	;
	if v146 == int32(0) {
		v161 = v142
		v163 = v144
		goto L59
	} else {
		goto L63
	}
L63:
	;
	if v143 == int32(0) {
		v161 = v142
		v163 = v144
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v152 = int32(1)
	v155 = v142 + v152
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	if v156 != 0 {
		v141 = v141 + v152
		v142 = v155
		v143 = v143 - v152
		v144 = v156
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
}
