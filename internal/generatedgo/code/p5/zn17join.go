package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v2
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v14 != v15 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = v14
	v20 = v2
	goto L4
L2:
	;
	v81 = v2
	goto L3
L3:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L9
	} else {
		goto L30
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 508, 4)))
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v81 = v32
	goto L3
L6:
	;
	v31 = v26
	goto L8
L7:
	;
	F__ZN13st_join_table22calc_used_field_lengthEb(m, v19, int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v32 = v31 + v20
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	goto L12
L9:
	;
	return
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 508, 4)))
	v31 = v30
	goto L8
L11:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v75 != v76 {
		v19 = v75
		v20 = v32
		goto L4
	} else {
		goto L29
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	if v41 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v48 = int32(0)
	v50 = v47 + int32(824)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 60, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 784, 4)))
	if v54 != 0 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v47 = v19
	goto L15
L17:
	;
	goto L18
L18:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 1))))
	if v44 != 0 {
		v47 = v41
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v75 = v19 + int32(824)
	goto L11
L20:
	;
	v75 = v71
	goto L11
L21:
	;
	v55 = v52
	goto L23
L22:
	;
	v55 = v48
	goto L23
L23:
	;
	v56 = int32(824)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4)))
	if base.Ui32(v51+v55*v56+v59*v56) <= base.Ui32(v50) {
		v71 = v48
		goto L20
	} else {
		goto L24
	}
L24:
	;
	goto L26
L26:
	;
	goto L27
L27:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 896, 4)))
	if v66 == int32(0) {
		v71 = v50
		goto L20
	} else {
		goto L28
	}
L28:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v71 = v69
	goto L20
L29:
	;
	goto L5
L30:
	;
	v91 = v89 + v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v91
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v95 = v93 - v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v99 == int32(1) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v147
	v153 = int32(1)
	v157 = base.I32_div_u_s(v96, v150+v91+v146+v97)
	v161 = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(v157), float64(0.7)))
	if base.Ui32(v161) <= base.Ui32(v153) {
		goto L53
	} else {
		goto L54
	}
L32:
	;
	v102 = int32(2)
	v103 = int32(4)
	v105 = v98 << (uint(int32(1)) % 32)
	v109 = base.I32_div_u_s(v96, v105+v95+v103)
	v111 = v105 + v102
	if base.Ui32(v109*v111) < base.Ui32(int32(65536)) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	v124 = int32(2)
	v125 = int32(4)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v127 = v98 + v126
	v131 = base.I32_div_u_s(v96, v127+v95+v125)
	v133 = v127 + v124
	if base.Ui32(v131*v133) < base.Ui32(int32(65536)) {
		goto L44
	} else {
		goto L45
	}
L35:
	;
	v146 = v111
	v147 = int32(2)
	v150 = v102
	goto L31
L36:
	;
	goto L37
L37:
	;
	v116 = int32(4)
	v119 = base.B2i32(base.Ui32(v98) < base.Ui32(v116))
	if base.Ui32(v98) < base.Ui32(v116) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v120 = v111
	goto L40
L39:
	;
	v120 = v105 + v116
	goto L40
L40:
	;
	if base.Ui32(v98) < base.Ui32(v116) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v123 = int32(2)
	goto L43
L42:
	;
	v123 = int32(4)
	goto L43
L43:
	;
	v146 = v120
	v147 = v103
	v150 = v123
	goto L31
L44:
	;
	v146 = v133
	v147 = int32(2)
	v150 = v124
	goto L31
L45:
	;
	goto L46
L46:
	;
	v138 = int32(4)
	v141 = base.B2i32(base.Ui32(v98) < base.Ui32(v138))
	if base.Ui32(v98) < base.Ui32(v138) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v142 = v133
	goto L49
L48:
	;
	v142 = v127 + v138
	goto L49
L49:
	;
	if base.Ui32(v98) < base.Ui32(v138) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v145 = int32(2)
	goto L52
L51:
	;
	v145 = int32(4)
	goto L52
L52:
	;
	v146 = v142
	v147 = v125
	v150 = v145
	goto L31
L53:
	;
	v164 = v153
	goto L55
L54:
	;
	v164 = v161
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v164
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v167 = v164 * v147
	v169 = v166 + (v96 - v167)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v169
	if v167 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	base.MemoryFill(m, v169, int32(0), v167)
	goto L58
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = int32(0)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v176
	return
}
