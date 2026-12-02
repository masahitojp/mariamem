package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8ha_maria10delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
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
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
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
	var v119 int32
	_ = v119
	var v125 int64
	_ = v125
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v152 int64
	_ = v152
	var v157 int64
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
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v241 int32
	_ = v241
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1156, 4)))
	if v16 != int32(8) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v241
L2:
	;
	v31 = m.G0
	v33 = v31 - int32(32)
	m.G0 = v33
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 1))))
	if v35&int32(2) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 752, 4)))
	if v21 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(8726032)
	F_my_error(m, int32(1178), int32(0), v13)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v241 = int32(1)
	goto L1
L7:
	;
	m.G0 = v33 + int32(32)
	v241 = v219
	goto L1
L8:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
	goto L11
L9:
	;
	goto L10
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1358, 1))))
	if v48&int32(1) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(120)
	v219 = int32(120)
	goto L7
L12:
	;
	v52 = m.G1
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(368))), 0, 4)))
	goto L15
L13:
	;
	goto L14
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1284, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32) int32)(m, v15, l1)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L5
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(2)
	v219 = int32(2)
	goto L7
L16:
	;
	v193 = m.G1
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+int32(368))), 0, 4)))
	goto L50
L17:
	;
	if v59 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v61 = F__ma_mark_file_changed(m, v47)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if v61 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 664, 8))) = int64(-1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 892, 4)))
	if v65 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 608, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1120, 4)))
	v74 = v67 - int32(-64)
	v75 = v65
	v76 = int32(0)
	v78 = int64(0)
	goto L24
L22:
	;
	goto L23
L23:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1288, 4)))
	if v138 != 0 {
		goto L39
	} else {
		goto L40
	}
L24:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 288, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v80)>>(uint(v78)%64))&int64(1)) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v85 + int32(1)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(20))), 0, 1))))
	if v91 == int32(4) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v119 = v75
	goto L28
L28:
	;
	v125 = v78 + int64(1)
	if base.Ui64(v125) < base.Ui64(base.I64_extend_i32_u(v119)) {
		v74 = v74 + int32(116)
		v75 = v119
		v76 = v76 + int32(1)
		v78 = v125
		goto L24
	} else {
		goto L38
	}
L29:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4))) = v114 & int32(-4097)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 892, 4)))
	v119 = v118
	goto L28
L30:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8)))
	v95 = F__ma_ft_del(m, v15, v76, v66, l1, v94)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L5
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(44))), 0, 4)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8)))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 8)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(48))), 0, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v15, v33+int32(12), v76, v66, l1, v104, v105)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L35
	}
L33:
	;
	if v95 == int32(0) {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L16
L35:
	;
	v111 = m.T0[v101].(func(*base.Module, int32, int32) int32)(m, v15, v109)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L5
	} else {
		goto L36
	}
L36:
	;
	if v111 != 0 {
		goto L16
	} else {
		goto L37
	}
L37:
	;
	goto L29
L38:
	;
	goto L25
L39:
	;
	v139 = m.T0[v138].(func(*base.Module, int32, int32) int32)(m, v15, l1)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L5
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1280, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32) int32)(m, v15, l1)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L5
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4))) = v139
	goto L41
L43:
	;
	if v143 != 0 {
		goto L16
	} else {
		goto L44
	}
L44:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4))) = v146 - v147
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8)))
	v152 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = v151 - v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4))) = int32(1033)
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 672, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 672, 8))) = v157 + v152
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 336, 4))) = v161 | int32(448)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 52, 1))))
	v167 = int32(1)
	v168 = v166 | v167
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 52, 1))) = uint8(v168)
	v171 = F__ma_writeinfo(m, v15, v167)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 656, 4)))
	if v173 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v219 = int32(0)
	goto L7
L47:
	;
	goto L48
L48:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1180, 4)))
	m.T0[v173].(func(*base.Module, int32))(m, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	v180 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 656, 4))) = v180
	v219 = v180
	goto L7
L50:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v199 = F__ma_writeinfo(m, v15, int32(1))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L5
	} else {
		goto L51
	}
L51:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4))) = v201 | int32(4)
	v205 = int32(123)
	if v197 != v205 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v208 = int32(126)
	F__ma_set_fatal_error(m, v15, v208)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L5
	} else {
		goto L55
	}
L53:
	;
	v212 = v205
	goto L54
L54:
	;
	v213 = m.G1
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+int32(368))), 0, 4)))
	goto L56
L55:
	;
	v212 = v208
	goto L54
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = v212
	v219 = v212
	goto L7
}
func F__ZN8ha_maria12delete_tableEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(372))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 4)))
	v9 = F_maria_delete_table(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN8ha_maria16check_and_repairEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int64
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int64
	_ = v142
	var v147 int32
	_ = v147
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int64
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v13
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8))) = v15
	v18 = v11 + int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = int64(0)
	v23 = F_my_hrtime(m)
	mBase = m.M
	v25 = base.I64_div_u_s(v23, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = int32(16386)
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393537, 0, 1))))
	if v30 != 0 {
		v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
		if v72 == int64(0) {
			v174 = int32(1)
			m.G0 = v11 + int32(112)
			return v174
		} else {
			if v72&int64(8) == int64(0) {
			} else {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 8)))
				if v82 != int64(0) {
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v85 | int32(32768)
				}
			}
			v90 = l1 - int32(-64)
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
			v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 352, 8)))
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
			v97 = l1 + int32(5216)
			v98 = F___pthread_mutex_lock(m, v97)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v95
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v93
			v101 = F___pthread_mutex_unlock(m, v97)
			mBase = m.M
			v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
			v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 336, 1))))
			if v104&int32(2) == int32(0) {
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 360, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v111
				F__Z17sql_print_warningPKcz(m, int32(8908328), v11+int32(16))
				mBase = m.M
				v117 = m.ExcPending
				if v117 != 0 {
					return int32(0)
				} else {
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 716, 4)))
					v122 = m.T0[v121].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return int32(0)
					} else {
						if v122 == int32(0) {
							v165 = v3
							v167 = F___pthread_mutex_lock(m, v97)
							mBase = m.M
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
							v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
							v172 = F___pthread_mutex_unlock(m, v97)
							mBase = m.M
							v174 = v165
							m.G0 = v11 + int32(112)
							return v174
						} else {
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 360, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v128
							F__Z17sql_print_warningPKcz(m, int32(8908115), v11)
							mBase = m.M
							v132 = m.ExcPending
							if v132 != 0 {
								return int32(0)
							} else {
								v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
								v135 = int32(2)
								v137 = v133 | base.B2i32(base.Ui32(v135) < base.Ui32(v134))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v137)
								v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
								if v142&int64(4) == int64(0) {
									v147 = int32(2097154)
								} else {
									v147 = v135
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v147 | base.I32_wrap_i64(v142)<<(uint(int32(1))%32)&int32(4)
								v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 720, 4)))
								v159 = m.T0[v158].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
								mBase = m.M
								v160 = m.ExcPending
								if v160 != 0 {
									return int32(0)
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v133)
									v165 = base.B2i32(v159 != int32(0))
									v167 = F___pthread_mutex_lock(m, v97)
									mBase = m.M
									v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
									v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
									v172 = F___pthread_mutex_unlock(m, v97)
									mBase = m.M
									v174 = v165
									m.G0 = v11 + int32(112)
									return v174
								}
							}
						}
					}
				}
			} else {
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 360, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v128
				F__Z17sql_print_warningPKcz(m, int32(8908115), v11)
				mBase = m.M
				v132 = m.ExcPending
				if v132 != 0 {
					return int32(0)
				} else {
					v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
					v135 = int32(2)
					v137 = v133 | base.B2i32(base.Ui32(v135) < base.Ui32(v134))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v137)
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
					if v142&int64(4) == int64(0) {
						v147 = int32(2097154)
					} else {
						v147 = v135
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v147 | base.I32_wrap_i64(v142)<<(uint(int32(1))%32)&int32(4)
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 720, 4)))
					v159 = m.T0[v158].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
					mBase = m.M
					v160 = m.ExcPending
					if v160 != 0 {
						return int32(0)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v133)
						v165 = base.B2i32(v159 != int32(0))
						v167 = F___pthread_mutex_lock(m, v97)
						mBase = m.M
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
						v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
						v172 = F___pthread_mutex_unlock(m, v97)
						mBase = m.M
						v174 = v165
						m.G0 = v11 + int32(112)
						return v174
					}
				}
			}
		}
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 336, 4)))
		if v33&int32(2566) != int32(512) {
			v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
			if v72 == int64(0) {
				v174 = int32(1)
				m.G0 = v11 + int32(112)
				return v174
			} else {
				if v72&int64(8) == int64(0) {
				} else {
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 8)))
					if v82 != int64(0) {
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v85 | int32(32768)
					}
				}
				v90 = l1 - int32(-64)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
				v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 352, 8)))
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
				v97 = l1 + int32(5216)
				v98 = F___pthread_mutex_lock(m, v97)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v95
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v93
				v101 = F___pthread_mutex_unlock(m, v97)
				mBase = m.M
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 336, 1))))
				if v104&int32(2) == int32(0) {
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 360, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v111
					F__Z17sql_print_warningPKcz(m, int32(8908328), v11+int32(16))
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						return int32(0)
					} else {
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 716, 4)))
						v122 = m.T0[v121].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return int32(0)
						} else {
							if v122 == int32(0) {
								v165 = v3
								v167 = F___pthread_mutex_lock(m, v97)
								mBase = m.M
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
								v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
								v172 = F___pthread_mutex_unlock(m, v97)
								mBase = m.M
								v174 = v165
								m.G0 = v11 + int32(112)
								return v174
							} else {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 360, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v128
								F__Z17sql_print_warningPKcz(m, int32(8908115), v11)
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
									v135 = int32(2)
									v137 = v133 | base.B2i32(base.Ui32(v135) < base.Ui32(v134))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v137)
									v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
									if v142&int64(4) == int64(0) {
										v147 = int32(2097154)
									} else {
										v147 = v135
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v147 | base.I32_wrap_i64(v142)<<(uint(int32(1))%32)&int32(4)
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 720, 4)))
									v159 = m.T0[v158].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
									mBase = m.M
									v160 = m.ExcPending
									if v160 != 0 {
										return int32(0)
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v133)
										v165 = base.B2i32(v159 != int32(0))
										v167 = F___pthread_mutex_lock(m, v97)
										mBase = m.M
										v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
										v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
										v172 = F___pthread_mutex_unlock(m, v97)
										mBase = m.M
										v174 = v165
										m.G0 = v11 + int32(112)
										return v174
									}
								}
							}
						}
					}
				} else {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 360, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v128
					F__Z17sql_print_warningPKcz(m, int32(8908115), v11)
					mBase = m.M
					v132 = m.ExcPending
					if v132 != 0 {
						return int32(0)
					} else {
						v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
						v135 = int32(2)
						v137 = v133 | base.B2i32(base.Ui32(v135) < base.Ui32(v134))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v137)
						v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
						if v142&int64(4) == int64(0) {
							v147 = int32(2097154)
						} else {
							v147 = v135
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v147 | base.I32_wrap_i64(v142)<<(uint(int32(1))%32)&int32(4)
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 720, 4)))
						v159 = m.T0[v158].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
						mBase = m.M
						v160 = m.ExcPending
						if v160 != 0 {
							return int32(0)
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v133)
							v165 = base.B2i32(v159 != int32(0))
							v167 = F___pthread_mutex_lock(m, v97)
							mBase = m.M
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
							v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
							v172 = F___pthread_mutex_unlock(m, v97)
							mBase = m.M
							v174 = v165
							m.G0 = v11 + int32(112)
							return v174
						}
					}
				}
			}
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 688, 4)))
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
			F__ZN12Warning_info5clearEy(m, v39, v40)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 360, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v47
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1194), int32(8511111), v11+int32(48))
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 360, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v58
					F__Z21sql_print_informationPKcz(m, int32(8908297), v11+int32(32))
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v67 = F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt(m, l0, l1, v11+int32(80))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							if v67 == int32(0) {
								v174 = v3
								m.G0 = v11 + int32(112)
								return v174
							} else {
								v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
								if v72 == int64(0) {
									v174 = int32(1)
									m.G0 = v11 + int32(112)
									return v174
								} else {
									if v72&int64(8) == int64(0) {
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
										v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 8)))
										if v82 != int64(0) {
										} else {
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v85 | int32(32768)
										}
									}
									v90 = l1 - int32(-64)
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 352, 8)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
									v97 = l1 + int32(5216)
									v98 = F___pthread_mutex_lock(m, v97)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v95
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v93
									v101 = F___pthread_mutex_unlock(m, v97)
									mBase = m.M
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 336, 1))))
									if v104&int32(2) == int32(0) {
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 360, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v111
										F__Z17sql_print_warningPKcz(m, int32(8908328), v11+int32(16))
										mBase = m.M
										v117 = m.ExcPending
										if v117 != 0 {
											return int32(0)
										} else {
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 716, 4)))
											v122 = m.T0[v121].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												if v122 == int32(0) {
													v165 = v3
													v167 = F___pthread_mutex_lock(m, v97)
													mBase = m.M
													v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
													v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
													v172 = F___pthread_mutex_unlock(m, v97)
													mBase = m.M
													v174 = v165
													m.G0 = v11 + int32(112)
													return v174
												} else {
													v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 360, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v128
													F__Z17sql_print_warningPKcz(m, int32(8908115), v11)
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
														v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
														v135 = int32(2)
														v137 = v133 | base.B2i32(base.Ui32(v135) < base.Ui32(v134))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v137)
														v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
														if v142&int64(4) == int64(0) {
															v147 = int32(2097154)
														} else {
															v147 = v135
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v147 | base.I32_wrap_i64(v142)<<(uint(int32(1))%32)&int32(4)
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 720, 4)))
														v159 = m.T0[v158].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
														mBase = m.M
														v160 = m.ExcPending
														if v160 != 0 {
															return int32(0)
														} else {
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v133)
															v165 = base.B2i32(v159 != int32(0))
															v167 = F___pthread_mutex_lock(m, v97)
															mBase = m.M
															v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
															v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
															v172 = F___pthread_mutex_unlock(m, v97)
															mBase = m.M
															v174 = v165
															m.G0 = v11 + int32(112)
															return v174
														}
													}
												}
											}
										}
									} else {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 360, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v128
										F__Z17sql_print_warningPKcz(m, int32(8908115), v11)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))))
											v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2304, 4)))
											v135 = int32(2)
											v137 = v133 | base.B2i32(base.Ui32(v135) < base.Ui32(v134))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v137)
											v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394472, 0, 8)))
											if v142&int64(4) == int64(0) {
												v147 = int32(2097154)
											} else {
												v147 = v135
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v147 | base.I32_wrap_i64(v142)<<(uint(int32(1))%32)&int32(4)
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 720, 4)))
											v159 = m.T0[v158].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(80))
											mBase = m.M
											v160 = m.ExcPending
											if v160 != 0 {
												return int32(0)
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7541, 1))) = uint8(v133)
												v165 = base.B2i32(v159 != int32(0))
												v167 = F___pthread_mutex_lock(m, v97)
												mBase = m.M
												v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v168
												v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v170
												v172 = F___pthread_mutex_unlock(m, v97)
												mBase = m.M
												v174 = v165
												m.G0 = v11 + int32(112)
												return v174
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN8ha_maria9write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v205 int64
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v215 int32
	_ = v215
	var v218 int64
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int64
	_ = v248
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int64
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int64
	_ = v397
	var v398 int32
	_ = v398
	var v399 int64
	_ = v399
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int64
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int64
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v455 int64
	_ = v455
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v602 int32
	_ = v602
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v635 int32
	_ = v635
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v722 int32
	_ = v722
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v767 int32
	_ = v767
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v804 int32
	_ = v804
	var v820 int32
	_ = v820
	var v825 int32
	_ = v825
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v912 int32
	_ = v912
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v955 int32
	_ = v955
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v1008 int32
	_ = v1008
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1067 int32
	_ = v1067
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1121 int64
	_ = v1121
	var v1122 int64
	_ = v1122
	var v1129 int64
	_ = v1129
	var v1130 int64
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1181 int32
	_ = v1181
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1211 int32
	_ = v1211
	var v1218 int32
	_ = v1218
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1232 int32
	_ = v1232
	var v1243 int32
	_ = v1243
	var v1245 int64
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1247 int64
	_ = v1247
	var v1250 int64
	_ = v1250
	var v1251 int64
	_ = v1251
	var v1252 int64
	_ = v1252
	var v1256 int64
	_ = v1256
	var v1261 int32
	_ = v1261
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1287 int64
	_ = v1287
	var v1288 int64
	_ = v1288
	var v1289 int64
	_ = v1289
	var v1293 int64
	_ = v1293
	var v1296 int32
	_ = v1296
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1313 int64
	_ = v1313
	var v1314 int64
	_ = v1314
	var v1321 int64
	_ = v1321
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1374 int32
	_ = v1374
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1433 int32
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1442 int32
	_ = v1442
	var v1469 int64
	_ = v1469
	var v1471 int64
	_ = v1471
	var v1475 int64
	_ = v1475
	var v1479 int64
	_ = v1479
	var v1483 int64
	_ = v1483
	var v1487 int64
	_ = v1487
	var v1491 int64
	_ = v1491
	var v1495 int64
	_ = v1495
	var v1499 int64
	_ = v1499
	var v1503 int64
	_ = v1503
	var v1507 int64
	_ = v1507
	var v1511 int64
	_ = v1511
	var v1515 int64
	_ = v1515
	var v1519 int64
	_ = v1519
	var v1523 int64
	_ = v1523
	var v1527 int64
	_ = v1527
	var v1531 int64
	_ = v1531
	var v1535 int64
	_ = v1535
	var v1539 int64
	_ = v1539
	var v1543 int64
	_ = v1543
	var v1547 int64
	_ = v1547
	var v1551 int64
	_ = v1551
	var v1555 int64
	_ = v1555
	var v1559 int64
	_ = v1559
	var v1564 int64
	_ = v1564
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	var v1583 int32
	_ = v1583
	var v1610 int32
	_ = v1610
	var v1618 int32
	_ = v1618
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1626 int32
	_ = v1626
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1638 int32
	_ = v1638
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1652 int32
	_ = v1652
	var v1658 int32
	_ = v1658
	var v1662 int32
	_ = v1662
	var v1665 int32
	_ = v1665
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1673 int32
	_ = v1673
	var v1677 int32
	_ = v1677
	var v1686 int32
	_ = v1686
	var v1696 int32
	_ = v1696
	var v1699 int32
	_ = v1699
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1715 int32
	_ = v1715
	var v1718 int32
	_ = v1718
	var v1722 int32
	_ = v1722
	var v1724 int32
	_ = v1724
	var v1726 int32
	_ = v1726
	var v1734 int32
	_ = v1734
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1766 int32
	_ = v1766
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1773 int32
	_ = v1773
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1806 int32
	_ = v1806
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1825 int32
	_ = v1825
	var v1828 int32
	_ = v1828
	var v1832 int32
	_ = v1832
	var v1834 int32
	_ = v1834
	var v1836 int32
	_ = v1836
	var v1871 int64
	_ = v1871
	var v1872 int64
	_ = v1872
	var v1876 int32
	_ = v1876
	var v1879 int32
	_ = v1879
	var v1882 int32
	_ = v1882
	var v1885 int32
	_ = v1885
	var v1893 int64
	_ = v1893
	var v1894 int32
	_ = v1894
	var v1895 int32
	_ = v1895
	var v1897 int32
	_ = v1897
	var v1902 int32
	_ = v1902
	var v1903 int32
	_ = v1903
	var v1904 int32
	_ = v1904
	var v1905 int32
	_ = v1905
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1913 int32
	_ = v1913
	var v1914 int32
	_ = v1914
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1922 int64
	_ = v1922
	var v1923 int32
	_ = v1923
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1932 int32
	_ = v1932
	var v1938 int64
	_ = v1938
	var v1939 int64
	_ = v1939
	var v1940 int64
	_ = v1940
	var v1941 int64
	_ = v1941
	var v1942 int64
	_ = v1942
	var v1945 int32
	_ = v1945
	var v1948 int32
	_ = v1948
	var v1949 int32
	_ = v1949
	var v1955 int64
	_ = v1955
	var v1958 int64
	_ = v1958
	var v1962 float32
	_ = v1962
	var v1963 float32
	_ = v1963
	var v1966 float32
	_ = v1966
	var v1968 float64
	_ = v1968
	var v1969 float64
	_ = v1969
	var v1972 float64
	_ = v1972
	var v1974 int64
	_ = v1974
	var v1975 int64
	_ = v1975
	var v1976 int64
	_ = v1976
	var v1977 int64
	_ = v1977
	var v1978 int64
	_ = v1978
	var v1981 int64
	_ = v1981
	var v1982 int64
	_ = v1982
	var v1986 int64
	_ = v1986
	var v1988 int32
	_ = v1988
	var v1994 int64
	_ = v1994
	var v1995 int64
	_ = v1995
	var v1996 int64
	_ = v1996
	var v1997 int64
	_ = v1997
	var v1998 int64
	_ = v1998
	var v2001 int32
	_ = v2001
	var v2004 int32
	_ = v2004
	var v2005 int32
	_ = v2005
	var v2011 int64
	_ = v2011
	var v2014 int64
	_ = v2014
	var v2018 float32
	_ = v2018
	var v2019 float32
	_ = v2019
	var v2022 float32
	_ = v2022
	var v2024 float64
	_ = v2024
	var v2025 float64
	_ = v2025
	var v2028 float64
	_ = v2028
	var v2030 int64
	_ = v2030
	var v2031 int64
	_ = v2031
	var v2032 int64
	_ = v2032
	var v2033 int64
	_ = v2033
	var v2034 int64
	_ = v2034
	var v2037 int64
	_ = v2037
	var v2038 int64
	_ = v2038
	var v2042 int64
	_ = v2042
	var v2046 int32
	_ = v2046
	var v2047 int64
	_ = v2047
	var v2048 int64
	_ = v2048
	var v2053 int64
	_ = v2053
	var v2057 int32
	_ = v2057
	var v2061 int32
	_ = v2061
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2064 int32
	_ = v2064
	var v2068 int32
	_ = v2068
	var v2069 int32
	_ = v2069
	var v2070 int32
	_ = v2070
	var v2071 int32
	_ = v2071
	var v2073 int32
	_ = v2073
	var v2076 int32
	_ = v2076
	var v2077 int32
	_ = v2077
	var v2081 int32
	_ = v2081
	var v2091 int32
	_ = v2091
	var v2092 int32
	_ = v2092
	var v2093 int32
	_ = v2093
	var v2097 int32
	_ = v2097
	var v2100 int32
	_ = v2100
	var v2104 int32
	_ = v2104
	var v2106 int32
	_ = v2106
	var v2108 int32
	_ = v2108
	var v2115 int32
	_ = v2115
	var v2125 int32
	_ = v2125
	var v2126 int32
	_ = v2126
	var v2127 int32
	_ = v2127
	var v2131 int32
	_ = v2131
	var v2134 int32
	_ = v2134
	var v2138 int32
	_ = v2138
	var v2140 int32
	_ = v2140
	var v2142 int32
	_ = v2142
	var v2148 int32
	_ = v2148
	var v2151 int32
	_ = v2151
	var v2154 int32
	_ = v2154
	var v2157 int32
	_ = v2157
	var v2161 int32
	_ = v2161
	var v2165 int64
	_ = v2165
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2169 int32
	_ = v2169
	var v2174 int32
	_ = v2174
	var v2177 int32
	_ = v2177
	var v2178 int32
	_ = v2178
	var v2179 int32
	_ = v2179
	var v2182 int32
	_ = v2182
	var v2183 int32
	_ = v2183
	var v2186 int32
	_ = v2186
	var v2189 int32
	_ = v2189
	var v2190 int32
	_ = v2190
	var v2193 int32
	_ = v2193
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2200 int32
	_ = v2200
	var v2203 int32
	_ = v2203
	var v2204 int32
	_ = v2204
	var v2207 int32
	_ = v2207
	var v2210 int32
	_ = v2210
	var v2211 int32
	_ = v2211
	var v2214 int32
	_ = v2214
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2222 int32
	_ = v2222
	var v2224 int32
	_ = v2224
	var v2228 int32
	_ = v2228
	var v2232 int32
	_ = v2232
	var v2237 int32
	_ = v2237
	var v2247 int32
	_ = v2247
	var v2248 int64
	_ = v2248
	var v2250 int32
	_ = v2250
	var v2252 int32
	_ = v2252
	var v2255 int64
	_ = v2255
	var v2266 int64
	_ = v2266
	var v2274 int32
	_ = v2274
	var v2277 int32
	_ = v2277
	var v2280 int32
	_ = v2280
	var v2282 int32
	_ = v2282
	var v2288 int32
	_ = v2288
	var v2291 int32
	_ = v2291
	var v2292 int32
	_ = v2292
	var v2294 int32
	_ = v2294
	var v2297 int32
	_ = v2297
	var v2302 int32
	_ = v2302
	var v2304 int32
	_ = v2304
	var v2307 int32
	_ = v2307
	var v2308 int32
	_ = v2308
	var v2309 int32
	_ = v2309
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2315 int32
	_ = v2315
	var v2317 int32
	_ = v2317
	var v2323 int32
	_ = v2323
	var v2329 int32
	_ = v2329
	var v2333 int32
	_ = v2333
	var v2336 int32
	_ = v2336
	var v2338 int32
	_ = v2338
	var v2339 int32
	_ = v2339
	var v2340 int32
	_ = v2340
	var v2344 int32
	_ = v2344
	var v2348 int32
	_ = v2348
	var v2357 int32
	_ = v2357
	var v2364 int32
	_ = v2364
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2370 int32
	_ = v2370
	var v2371 int32
	_ = v2371
	var v2374 int32
	_ = v2374
	var v2378 int32
	_ = v2378
	var v2388 int32
	_ = v2388
	var v2389 int32
	_ = v2389
	var v2390 int32
	_ = v2390
	var v2394 int32
	_ = v2394
	var v2397 int32
	_ = v2397
	var v2401 int32
	_ = v2401
	var v2403 int32
	_ = v2403
	var v2405 int32
	_ = v2405
	var v2411 int32
	_ = v2411
	var v2414 int32
	_ = v2414
	var v2415 int64
	_ = v2415
	var v2416 int32
	_ = v2416
	var v2417 int32
	_ = v2417
	var v2418 int32
	_ = v2418
	var v2419 int32
	_ = v2419
	var v2420 int32
	_ = v2420
	var v2421 int32
	_ = v2421
	var v2429 int32
	_ = v2429
	var v2439 int32
	_ = v2439
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2445 int32
	_ = v2445
	var v2448 int32
	_ = v2448
	var v2452 int32
	_ = v2452
	var v2454 int32
	_ = v2454
	var v2456 int32
	_ = v2456
	var v2466 int32
	_ = v2466
	var v2476 int32
	_ = v2476
	var v2477 int32
	_ = v2477
	var v2478 int32
	_ = v2478
	var v2482 int32
	_ = v2482
	var v2485 int32
	_ = v2485
	var v2489 int32
	_ = v2489
	var v2491 int32
	_ = v2491
	var v2493 int32
	_ = v2493
	var v2502 int64
	_ = v2502
	var v2511 int32
	_ = v2511
	var v2514 int32
	_ = v2514
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2521 int32
	_ = v2521
	var v2524 int32
	_ = v2524
	var v2525 int32
	_ = v2525
	var v2576 int32
	_ = v2576
	var v2584 int32
	_ = v2584
	var v2585 int32
	_ = v2585
	var v2586 int32
	_ = v2586
	var v2587 int32
	_ = v2587
	var v2609 int32
	_ = v2609
	var v2614 int32
	_ = v2614
	var v2617 int32
	_ = v2617
	var v2620 int32
	_ = v2620
	var v2629 int32
	_ = v2629
	var v2631 int32
	_ = v2631
	var v2634 int32
	_ = v2634
	var v2648 int32
	_ = v2648
	var v2651 int32
	_ = v2651
	var v2652 int32
	_ = v2652
	var v2656 int32
	_ = v2656
	var v2657 int32
	_ = v2657
	var v2659 int32
	_ = v2659
	var v2663 int32
	_ = v2663
	var v2693 int32
	_ = v2693
	var v2696 int32
	_ = v2696
	var v2699 int32
	_ = v2699
	var v2704 int32
	_ = v2704
	var v2719 int32
	_ = v2719
	var v2727 int32
	_ = v2727
	var v2730 int32
	_ = v2730
	var v2731 int32
	_ = v2731
	var v2733 int32
	_ = v2733
	var v2734 int32
	_ = v2734
	var v2735 int32
	_ = v2735
	var v2738 int32
	_ = v2738
	var v2740 int32
	_ = v2740
	var v2751 int32
	_ = v2751
	var v2760 int32
	_ = v2760
	var v2773 int32
	_ = v2773
	v3 = int32(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
	if v28 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v2773
L2:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v39 = m.G0
	v41 = v39 + int32(-64)
	m.G0 = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1358, 1))))
	if v44&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	if l1 != v31 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v33 = F__ZN7handler21update_auto_incrementEv(m, l0)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v33 != 0 {
		v2773 = v33
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L2
L8:
	;
	m.G0 = v2760 - int32(-64)
	v2773 = v2751
	goto L1
L9:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(368))), 0, 4)))
	goto L12
L10:
	;
	goto L11
L11:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1539, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 337, 1))))
	if v55&int32(16) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(2)
	v2751 = int32(2)
	v2760 = v41
	goto L8
L13:
	;
	v2727 = m.G1
	v2730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2727+int32(368))), 0, 4)))
	goto L614
L14:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 8)))
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 808, 8)))
	if base.Ui64(v76) <= base.Ui64(v75) {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 824, 8)))
	if v60 != int64(1) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v69 = m.G1
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
	goto L21
L18:
	;
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 816, 8)))
	if v63 != int64(1) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
	if v66 != int64(1) {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(135)
	v2704 = v38
	v2719 = v41
	goto L13
L22:
	;
	v78 = m.G1
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(368))), 0, 4)))
	goto L25
L23:
	;
	goto L24
L24:
	;
	v84 = F__ma_mark_file_changed(m, v43)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L26
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(136)
	v2704 = v38
	v2719 = v41
	goto L13
L26:
	;
	if v84 != 0 {
		v2704 = v38
		v2719 = v41
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 19, 1))))
	if v86 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v98 = v3
	v100 = int32(2)
	goto L31
L29:
	;
	goto L30
L30:
	;
	v205 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 664, 8))) = v205
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1024, 1))))
	if v208&int32(32) == int32(0) {
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1124, 4)))
	v115 = v114 + v100
	v117 = v115 - int32(2)
	v118 = F__ma_unique_hash(m, v117, l1)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L5
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 288, 8)))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	if base.I32_wrap_i64(int64(base.Ui64(v120)>>(uint(base.I64_extend_i32_u(v121))%64))&int64(1)) != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v176 = v98 + int32(1)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 19, 1))))
	if base.Ui32(v176) < base.Ui32(v177) {
		v98 = v176
		v100 = v100 + int32(12)
		goto L31
	} else {
		goto L40
	}
L35:
	;
	v128 = F__ma_check_unique(m, v38, v117, l1, v118, int64(-1))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L5
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1120, 4)))
	v133 = int32(116)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v121*v133)), 72, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v137)), 3, 1))) = uint8(v118)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1120, 4)))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v141*v133)), 72, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	v149 = int32(base.Ui32(v118) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v146)), 2, 1))) = uint8(v149)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1120, 4)))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v152*v133)), 72, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v160 = int32(base.Ui32(v118) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v157)), 1, 1))) = uint8(v160)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1120, 4)))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v163*v133)), 72, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v171 = int32(base.Ui32(v118) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v168)), 0, 1))) = uint8(v171)
	goto L34
L38:
	;
	if v128 == int32(0) {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v2704 = v38
	v2719 = v41
	goto L13
L40:
	;
	goto L32
L41:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1264, 4)))
	v214 = m.T0[v213].(func(*base.Module, int32, int32) int64)(m, v38, l1)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L5
	} else {
		goto L44
	}
L42:
	;
	v218 = v205
	goto L43
L43:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 608, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 892, 4)))
	if v220 != 0 {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	if v214 == int64(-1) {
		v2704 = v38
		v2719 = v41
		goto L13
	} else {
		goto L45
	}
L45:
	;
	v218 = v214
	goto L43
L46:
	;
	v2174 = m.G1
	v2177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2174+int32(368))), 0, 4)))
	goto L476
L47:
	;
	v2115 = v229 + int32(4)
	goto L464
L48:
	;
	goto L451
L49:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1120, 4)))
	v222 = v54
	v225 = v38
	v228 = v43
	v229 = v221
	v231 = l1
	v237 = int64(0)
	v239 = v218
	v240 = v41
	v241 = v219
	v242 = v54
	v243 = v3
	goto L52
L50:
	;
	v1876 = v54
	v1879 = v38
	v1882 = v43
	v1885 = l1
	v1893 = v218
	v1894 = v41
	v1895 = v219
	v1897 = v3
	v1902 = int32(0)
	goto L51
L51:
	;
	v1903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 1292, 4)))
	if v1903 != 0 {
		goto L382
	} else {
		goto L383
	}
L52:
	;
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 288, 8)))
	if int64(base.Ui64(v248)>>(uint(v237)%64))&int64(1) == int64(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v1876 = v222
	v1879 = v225
	v1882 = v228
	v1885 = v231
	v1893 = v239
	v1894 = v240
	v1895 = v241
	v1897 = v243
	v1902 = base.I32_wrap_i64(v1871)
	goto L51
L54:
	;
	v1871 = v237 + int64(1)
	v1872 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 892, 4))))
	if base.Ui64(v1871) < base.Ui64(v1872) {
		v229 = v229 + int32(116)
		v237 = v1871
		goto L52
	} else {
		goto L381
	}
L55:
	;
	if v242 != 0 {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v1806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1032, 4))) = v1806 & int32(-4097)
	goto L369
L57:
	;
	v1777 = base.I32_wrap_i64(v237)
	v1778 = F__ma_ft_add(m, v225, v1777, v241, v231, v239)
	mBase = m.M
	v1779 = m.ExcPending
	if v1779 != 0 {
		goto L5
	} else {
		goto L366
	}
L58:
	;
	v1773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1032, 4))) = v1773 & int32(-4097)
	goto L54
L59:
	;
	v1768 = base.I32_wrap_i64(v237)
	v1769 = F__ma_ft_add(m, v225, v1768, v241, v231, v239)
	mBase = m.M
	v1770 = m.ExcPending
	if v1770 != 0 {
		goto L5
	} else {
		goto L364
	}
L60:
	;
	v282 = v229 + int32(4)
	v285 = F___pthread_rwlock_trywrlock(m, v282)
	mBase = m.M
	if v285 != int32(10) {
		goto L71
	} else {
		goto L72
	}
L61:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 540, 4)))
	if v254 == int32(0) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 44, 1))))
	if v265 == int32(4) {
		goto L59
	} else {
		goto L66
	}
L64:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+base.I32_wrap_i64(v237)*int32(340))), 0, 4)))
	if v261 == int32(0) {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 104, 4)))
	v271 = base.I32_wrap_i64(v237)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 56, 8)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 112, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v225, v240+int32(44), v271, v241, v231, v239, v273)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	v277 = m.T0[v268].(func(*base.Module, int32, int32) int32)(m, v225, v275)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	if v277 == int32(0) {
		goto L58
	} else {
		goto L69
	}
L69:
	;
	v2148 = v222
	v2151 = v225
	v2154 = v228
	v2157 = v231
	v2161 = v271
	v2165 = v239
	v2166 = v240
	v2167 = v241
	v2169 = v243
	goto L46
L70:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 64, 4))) = v351 + int32(1)
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 44, 1))))
	if v355 == int32(4) {
		goto L57
	} else {
		goto L95
	}
L71:
	;
	goto L70
L72:
	;
	v290 = int32(-100)
	goto L73
L73:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v292 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v305 = F___pthread_rwlock_trywrlock(m, v282)
	mBase = m.M
	if v305 != int32(10) {
		goto L71
	} else {
		goto L81
	}
L75:
	;
	goto L74
L76:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	if v295 != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v296 = base.AtomicFence(m)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v297 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	if v300 != 0 {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v301 = base.AtomicFence(m)
	v303 = v290 + int32(2)
	if v303 != 0 {
		v290 = v303
		goto L73
	} else {
		goto L80
	}
L80:
	;
	goto L75
L81:
	;
	goto L82
L82:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v311 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L71
L84:
	;
	v345 = F___pthread_rwlock_trywrlock(m, v282)
	mBase = m.M
	if v345 == int32(10) {
		goto L82
	} else {
		goto L94
	}
L85:
	;
	goto L86
L86:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v321 = base.AtomicRmwCmpxchg32(m, v282, int32(4), v317, v317+int32(1))
	if v317 != v321 {
		goto L86
	} else {
		goto L88
	}
L87:
	;
	v324 = v311 | int32(-2147483648)
	v326 = base.AtomicRmwCmpxchg32(m, v282, int32(0), v311, v324)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
	v328 = F___timedwait(m, v282, v324)
	mBase = m.M
	goto L89
L88:
	;
	goto L87
L89:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v336 = base.AtomicRmwCmpxchg32(m, v282, int32(4), v332, v332-int32(1))
	if v332 != v336 {
		goto L89
	} else {
		goto L91
	}
L90:
	;
	if v328 == int32(0) {
		goto L84
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	if v328 != int32(27) {
		goto L71
	} else {
		goto L93
	}
L93:
	;
	goto L84
L94:
	;
	goto L83
L95:
	;
	v358 = base.I32_wrap_i64(v237)
	goto L100
L96:
	;
	v1763 = m.G1
	v1766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1763+int32(368))), 0, 4)))
	goto L363
L97:
	;
	v1734 = F___pthread_mutex_unlock(m, v448+int32(8))
	mBase = m.M
	v1762 = int32(149)
	goto L96
L98:
	;
	goto L351
L99:
	;
	v1699 = F___pthread_mutex_unlock(m, v448+int32(8))
	mBase = m.M
	goto L98
L100:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 104, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 56, 8)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 112, 4)))
	v391 = m.T0[v390].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v225, v240+int32(44), v358, v241, v231, v239, v389)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L5
	} else {
		goto L102
	}
L101:
	;
	if v1583 == int32(73) {
		goto L347
	} else {
		goto L348
	}
L102:
	;
	v393 = m.T0[v385].(func(*base.Module, int32, int32) int32)(m, v225, v391)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L5
	} else {
		goto L103
	}
L103:
	;
	if v393 == int32(0) {
		goto L56
	} else {
		goto L104
	}
L104:
	;
	v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 720, 8)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v399 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 56, 8)))
	if v397 == v399 {
		goto L48
	} else {
		goto L105
	}
L105:
	;
	v401 = m.G1
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(368))), 0, 4)))
	goto L106
L106:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	if v405 != int32(121) {
		goto L48
	} else {
		goto L107
	}
L107:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 720, 8)))
	v410 = int32(0)
	v411 = m.G0
	v413 = v411 - int32(16)
	m.G0 = v413
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 8, 8))) = v409
	v416 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 64, 8)))
	if base.Ui64(v409) < base.Ui64(v416) {
		v448 = v410
		goto L108
	} else {
		goto L109
	}
L108:
	;
	m.G0 = v413 + int32(16)
	if v448 == int32(0) {
		goto L98
	} else {
		goto L115
	}
L109:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	v420 = int32(8)
	v423 = F_lf_hash_search(m, int32(18998912), v419, v413+v420, v420)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L5
	} else {
		goto L110
	}
L110:
	;
	if base.Ui32(v423) < base.Ui32(int32(2)) {
		v448 = v410
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	v430 = F___pthread_mutex_lock(m, v427+int32(8))
	mBase = m.M
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 108, 2))))
	if v432 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v435 = int32(8)
	v437 = F___pthread_mutex_unlock(m, v431+v435)
	mBase = m.M
	v438 = int32(0)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v439, int32(8), 4))), uint32(v438))
	v448 = v438
	goto L108
L113:
	;
	goto L114
L114:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	v444 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v443, int32(8), 4))), uint32(v444))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	v448 = v447
	goto L108
L115:
	;
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 72, 8)))
	if v455 != int64(-1) {
		goto L99
	} else {
		goto L116
	}
L116:
	;
	goto L118
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 32, 4))) = int32(18543108)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 24, 8))) = base.I64_extend_i32_u(v448)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 4, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4)))
	v498 = v240 + int32(24)
	v499 = m.G0
	v501 = v499 - int32(16)
	m.G0 = v501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 12, 4))) = v496
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 4)))
	if v504 != 0 {
		goto L131
	} else {
		goto L132
	}
L118:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v469 = int32(1)
	v473 = v468 & int32(2147483647)
	if v473 != v469 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v480 != 0 {
		goto L127
	} else {
		goto L128
	}
L120:
	;
	v476 = v468 - v469
	goto L122
L121:
	;
	v476 = int32(0)
	goto L122
L122:
	;
	if v473 != int32(2147483647) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v480 = v476
	goto L125
L124:
	;
	v480 = int32(0)
	goto L125
L125:
	;
	v482 = base.AtomicRmwCmpxchg32(m, v282, int32(0), v468, v480)
	if v482 != v468 {
		goto L118
	} else {
		goto L126
	}
L126:
	;
	goto L119
L127:
	;
	goto L117
L128:
	;
	v484 = int32(0)
	if base.B2i32(v467 == v484)&base.B2i32(v484 <= v468) != 0 {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	F___wasilibc_futex_wake_wasix(m, v282, v473)
	mBase = m.M
	goto L127
L130:
	;
	m.G0 = v501 + int32(16)
	if v1067 != 0 {
		goto L97
	} else {
		goto L231
	}
L131:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4)))
	if v511 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L132:
	;
	v506 = F_lf_pinbox_get_pins(m, int32(18997728))
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L5
	} else {
		goto L133
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 4))) = v506
	if v506 != 0 {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	v1067 = int32(-1)
	goto L130
L135:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 156, 4)))
	if v792 != 0 {
		goto L182
	} else {
		goto L183
	}
L136:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 4)))
	v756 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v755, int32(8), 4))), uint32(v756))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4))) = v544
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 16, 4))) = v760 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 56, 1))) = uint8(v756)
	v767 = v544
	goto L135
L137:
	;
	goto L140
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 8, 4))) = v511
	v674 = v511 + int32(72)
	v675 = F___pthread_mutex_lock(m, v674)
	mBase = m.M
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 96, 4)))
	if v676&int32(-2147418113) != 0 {
		goto L171
	} else {
		goto L172
	}
L140:
	;
	v540 = int32(-1)
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 4)))
	v544 = F_lf_hash_search(m, int32(18997708), v542, v498, int32(12))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L5
	} else {
		goto L144
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 8, 4))) = v544
	v554 = v544 + int32(72)
	v555 = F___pthread_mutex_lock(m, v554)
	mBase = m.M
	v557 = v544 + int32(24)
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 96, 4)))
	if v558&int32(-2147418113) != 0 {
		goto L147
	} else {
		goto L148
	}
L143:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 4)))
	v548 = F_lf_hash_insert(m, int32(18997708), v547, v498)
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L5
	} else {
		goto L145
	}
L144:
	;
	switch v544 {
	case 0:
		goto L143
	case 1:
		v1067 = v540
		goto L130
	default:
		goto L142
	}
L145:
	;
	if v548 != int32(-1) {
		goto L140
	} else {
		goto L146
	}
L146:
	;
	v1067 = v540
	goto L130
L147:
	;
	goto L150
L148:
	;
	v602 = v558
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 96, 4))) = v602 | int32(-2147483648)
	v621 = F___pthread_mutex_unlock(m, v554)
	mBase = m.M
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 20, 4)))
	if v622 == int32(0) {
		goto L136
	} else {
		goto L154
	}
L150:
	;
	v588 = F___pthread_cond_timedwait(m, v557, v554, int32(0))
	mBase = m.M
	goto L152
L151:
	;
	v602 = v589
	goto L149
L152:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 96, 4)))
	if v589&int32(-2147418113) != 0 {
		goto L150
	} else {
		goto L153
	}
L153:
	;
	goto L151
L154:
	;
	v625 = F___pthread_mutex_lock(m, v554)
	mBase = m.M
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 96, 4)))
	if v626 < int32(0) {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v667 = F___pthread_mutex_unlock(m, v554)
	mBase = m.M
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 32, 4)))
	v669 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v668, int32(8), 4))), uint32(v669))
	goto L140
L156:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4)))
	if v642 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 96, 4))) = v626 & int32(2147483647)
	goto L156
L158:
	;
	goto L159
L159:
	;
	v635 = (v626 - int32(1)) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 96, 4))) = v635 | v626&int32(2147418112)
	if v635 != 0 {
		goto L155
	} else {
		goto L160
	}
L160:
	;
	goto L156
L161:
	;
	goto L155
L162:
	;
	v646 = F___private_cond_signal(m, v557, int32(-1))
	mBase = m.M
	goto L161
L163:
	;
	goto L164
L164:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 12, 4)))
	if v647 != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v649 = v544 + int32(32)
	goto L168
L166:
	;
	goto L167
L167:
	;
	goto L161
L168:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 4)))
	v656 = base.AtomicRmwCmpxchg32(m, v649, int32(0), v652, v652+int32(1))
	if v652 != v656 {
		goto L168
	} else {
		goto L170
	}
L169:
	;
	F___wasilibc_futex_wake_wasix(m, v649, int32(2147483647))
	mBase = m.M
	goto L167
L170:
	;
	goto L169
L171:
	;
	goto L174
L172:
	;
	v722 = v676
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 96, 4))) = v722 | int32(-2147483648)
	v741 = F___pthread_mutex_unlock(m, v674)
	mBase = m.M
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 56, 1))))
	if v742 == int32(0) {
		v767 = v511
		goto L135
	} else {
		goto L178
	}
L174:
	;
	v708 = F___pthread_cond_timedwait(m, v511+int32(24), v674, int32(0))
	mBase = m.M
	goto L176
L175:
	;
	v722 = v709
	goto L173
L176:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 96, 4)))
	if v709&int32(-2147418113) != 0 {
		goto L174
	} else {
		goto L177
	}
L177:
	;
	goto L175
L178:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4)))
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 16, 4))) = v747 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4))) = int32(0)
	v753 = F_unlock_lock_and_free_resource(m, v495, v746)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L5
	} else {
		goto L179
	}
L179:
	;
	v1067 = int32(-1)
	goto L130
L180:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 12, 4)))
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 4, 4)))
	if v1040 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L181:
	;
	v901 = v875 + int32(72)
	v902 = F___pthread_mutex_lock(m, v901)
	mBase = m.M
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 96, 4)))
	if v903 < int32(0) {
		goto L198
	} else {
		goto L199
	}
L182:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 152, 4)))
	v798 = v793
	v804 = v792
	goto L185
L183:
	;
	goto L184
L184:
	;
	v854 = F_insert_dynamic(m, v496, v501+int32(8))
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L5
	} else {
		goto L189
	}
L185:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	if v820 == v496 {
		v875 = v767
		goto L181
	} else {
		goto L187
	}
L186:
	;
	goto L184
L187:
	;
	v825 = v804 - int32(1)
	if v825 != 0 {
		v798 = v798 + int32(4)
		v804 = v825
		goto L185
	} else {
		goto L188
	}
L188:
	;
	goto L186
L189:
	;
	if v854 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4)))
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 16, 4))) = v858 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4))) = int32(0)
	v864 = F_unlock_lock_and_free_resource(m, v495, v857)
	mBase = m.M
	v865 = m.ExcPending
	if v865 != 0 {
		goto L5
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 8, 4)))
	v871 = F_insert_dynamic(m, v866+int32(152), v501+int32(12))
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L5
	} else {
		goto L194
	}
L193:
	;
	v1067 = int32(-1)
	goto L130
L194:
	;
	if v871 != 0 {
		goto L180
	} else {
		goto L195
	}
L195:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 8, 4)))
	v875 = v873
	goto L181
L196:
	;
	v946 = F___pthread_mutex_unlock(m, v901)
	mBase = m.M
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 12, 4)))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 40, 4)))
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 4)))
	v951 = F_deadlock(m, v495, v947, int32(1), v950)
	mBase = m.M
	if v951 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L197:
	;
	v919 = v875 + int32(24)
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 0, 4)))
	if v921 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 96, 4))) = v903 & int32(2147483647)
	goto L197
L199:
	;
	goto L200
L200:
	;
	v912 = (v903 - int32(1)) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 96, 4))) = v912 | v903&int32(2147418112)
	if v912 != 0 {
		goto L196
	} else {
		goto L201
	}
L201:
	;
	goto L197
L202:
	;
	goto L196
L203:
	;
	v925 = F___private_cond_signal(m, v919, int32(-1))
	mBase = m.M
	goto L202
L204:
	;
	goto L205
L205:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 12, 4)))
	if v926 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v928 = v875 + int32(32)
	goto L209
L207:
	;
	goto L208
L208:
	;
	goto L202
L209:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 0, 4)))
	v935 = base.AtomicRmwCmpxchg32(m, v928, int32(0), v931, v931+int32(1))
	if v931 != v935 {
		goto L209
	} else {
		goto L211
	}
L210:
	;
	F___wasilibc_futex_wake_wasix(m, v928, int32(2147483647))
	mBase = m.M
	goto L208
L211:
	;
	goto L210
L212:
	;
	v1067 = int32(0)
	goto L130
L213:
	;
	goto L214
L214:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4)))
	if v955 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v1067 = int32(-1)
	goto L130
L216:
	;
	goto L217
L217:
	;
	v960 = v955 + int32(72)
	v961 = F___pthread_mutex_lock(m, v960)
	mBase = m.M
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 96, 4)))
	if v962&int32(-2147418113) != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	goto L221
L219:
	;
	v1008 = v962
	goto L220
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 96, 4))) = v1008 | int32(-2147483648)
	v1027 = F___pthread_mutex_unlock(m, v960)
	mBase = m.M
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4)))
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 16, 4))) = v1030 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4))) = int32(0)
	v1036 = F_unlock_lock_and_free_resource(m, v495, v1029)
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L5
	} else {
		goto L225
	}
L221:
	;
	v994 = F___pthread_cond_timedwait(m, v955+int32(24), v960, int32(0))
	mBase = m.M
	goto L223
L222:
	;
	v1008 = v995
	goto L220
L223:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 96, 4)))
	if v995&int32(-2147418113) != 0 {
		goto L221
	} else {
		goto L224
	}
L224:
	;
	goto L222
L225:
	;
	v1067 = int32(-1)
	goto L130
L226:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4)))
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 16, 4))) = v1054 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 28, 4))) = int32(0)
	v1060 = F_unlock_lock_and_free_resource(m, v495, v1053)
	mBase = m.M
	v1061 = m.ExcPending
	if v1061 != 0 {
		goto L5
	} else {
		goto L230
	}
L227:
	;
	goto L226
L228:
	;
	goto L229
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 4, 4))) = v1040 - int32(1)
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 0, 4)))
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 16, 4)))
	goto L226
L230:
	;
	v1067 = int32(-1)
	goto L130
L231:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126892, 0, 4)))
	m.T0[v1100].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, int32(0), int32(18543220), v240+int32(12), int32(8800430), int32(8706940), int32(255))
	mBase = m.M
	v1102 = m.ExcPending
	if v1102 != 0 {
		goto L5
	} else {
		goto L232
	}
L232:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 4, 4)))
	v1106 = v448 + int32(8)
	v1107 = m.G0
	v1108 = int32(16)
	v1109 = v1107 - v1108
	m.G0 = v1109
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 28, 4)))
	v1115 = m.G0
	v1117 = v1115 - v1108
	m.G0 = v1117
	v1120 = F___clock_gettime(m, int32(0), v1117)
	mBase = m.M
	v1121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117)), 0, 8)))
	v1122 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1117)), 8, 4))))
	m.G0 = v1117 + v1108
	v1129 = base.I64_div_u_s(v1122, int64(1000))
	v1130 = v1121*int64(1000000) + v1129
	goto L233
L233:
	;
	v1132 = v1111 + int32(72)
	v1133 = F___pthread_mutex_lock(m, v1132)
	mBase = m.M
	v1135 = v1111 + int32(24)
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 96, 4)))
	if v1136&int32(-2147418113) != 0 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	goto L237
L235:
	;
	v1181 = v1136
	goto L236
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 96, 4))) = v1181 | int32(-2147483648)
	v1199 = F___pthread_mutex_unlock(m, v1132)
	mBase = m.M
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 156, 4)))
	v1201 = F___pthread_mutex_lock(m, v1132)
	mBase = m.M
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 96, 4)))
	if v1202 < int32(0) {
		goto L243
	} else {
		goto L244
	}
L237:
	;
	v1166 = F___pthread_cond_timedwait(m, v1135, v1132, int32(0))
	mBase = m.M
	goto L239
L238:
	;
	v1181 = v1167
	goto L236
L239:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 96, 4)))
	if v1167&int32(-2147418113) != 0 {
		goto L237
	} else {
		goto L240
	}
L240:
	;
	goto L238
L241:
	;
	v1243 = F___pthread_mutex_unlock(m, v1132)
	mBase = m.M
	v1245 = v1130 * int64(1000)
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 36, 4)))
	v1247 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246)), 0, 4))))
	v1250 = v1245 + v1247*int64(1000000)
	v1251 = int64(1000000000)
	v1252 = base.I64_div_u_s(v1250, v1251)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 0, 8))) = v1252
	v1256 = v1250 - v1252*v1251
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 8, 4))) = uint32(v1256)
	if v1200 == int32(0) {
		goto L258
	} else {
		goto L259
	}
L242:
	;
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 4)))
	if v1218 == int32(0) {
		goto L248
	} else {
		goto L249
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 96, 4))) = v1202 & int32(2147483647)
	goto L242
L244:
	;
	goto L245
L245:
	;
	v1211 = (v1202 - int32(1)) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 96, 4))) = v1211 | v1202&int32(2147418112)
	if v1211 != 0 {
		goto L241
	} else {
		goto L246
	}
L246:
	;
	goto L242
L247:
	;
	goto L241
L248:
	;
	v1222 = F___private_cond_signal(m, v1135, int32(-1))
	mBase = m.M
	goto L247
L249:
	;
	goto L250
L250:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 12, 4)))
	if v1223 != 0 {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v1225 = v1111 + int32(32)
	goto L254
L252:
	;
	goto L253
L253:
	;
	goto L247
L254:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225)), 0, 4)))
	v1232 = base.AtomicRmwCmpxchg32(m, v1225, int32(0), v1228, v1228+int32(1))
	if v1228 != v1232 {
		goto L254
	} else {
		goto L256
	}
L255:
	;
	F___wasilibc_futex_wake_wasix(m, v1225, int32(2147483647))
	mBase = m.M
	goto L253
L256:
	;
	goto L255
L257:
	;
	v1307 = m.G0
	v1308 = int32(16)
	v1309 = v1307 - v1308
	m.G0 = v1309
	v1312 = F___clock_gettime(m, int32(0), v1309)
	mBase = m.M
	v1313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 0, 8)))
	v1314 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 8, 4))))
	m.G0 = v1309 + v1308
	v1321 = base.I64_div_u_s(v1314, int64(1000))
	goto L274
L258:
	;
	v1300 = int32(0)
	goto L257
L259:
	;
	goto L260
L260:
	;
	v1261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 56, 1))))
	if v1261 != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v1300 = int32(73)
	goto L257
L262:
	;
	goto L263
L263:
	;
	v1265 = F___pthread_cond_timedwait(m, v1111+int32(100), v1106, v1109)
	mBase = m.M
	if v1265 != int32(73) {
		v1300 = v1265
		goto L257
	} else {
		goto L264
	}
L264:
	;
	v1268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 56, 1))))
	if v1268 != 0 {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1300 = int32(73)
	goto L257
L266:
	;
	goto L267
L267:
	;
	v1270 = int32(0)
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 48, 4)))
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 0, 4)))
	v1274 = F_deadlock(m, v1104, v1104, v1270, v1273)
	mBase = m.M
	switch v1274 + int32(3) {
	case 0:
		v1300 = v1270
		goto L257
	default:
		goto L269
	case 3:
		goto L268
	}
L268:
	;
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 44, 4)))
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 0, 4)))
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 36, 4)))
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 0, 4)))
	if base.Ui32(v1279) <= base.Ui32(v1281) {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	v1300 = int32(-1)
	goto L257
L270:
	;
	v1300 = int32(73)
	goto L257
L271:
	;
	goto L272
L272:
	;
	v1287 = base.I64_extend_i32_u(v1279)*int64(1000000) + v1245
	v1288 = int64(1000000000)
	v1289 = base.I64_div_u_s(v1287, v1288)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 0, 8))) = v1289
	v1293 = v1287 - v1289*v1288
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 8, 4))) = uint32(v1293)
	v1296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 56, 1))))
	if v1296 != 0 {
		v1300 = int32(73)
		goto L257
	} else {
		goto L273
	}
L273:
	;
	v1299 = F___pthread_cond_timedwait(m, v1111+int32(100), v1106, v1109)
	mBase = m.M
	v1300 = v1299
	goto L257
L274:
	;
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 28, 4)))
	if v1323 != 0 {
		goto L277
	} else {
		goto L278
	}
L275:
	;
	m.G0 = v1109 + int32(16)
	v1610 = int32(0)
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126892, 0, 4)))
	m.T0[v1618].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v1610, v240+int32(12), v1610, int32(8800430), int32(8706940), int32(257))
	mBase = m.M
	v1620 = m.ExcPending
	if v1620 != 0 {
		goto L5
	} else {
		goto L318
	}
L276:
	;
	v1469 = base.I64_div_u_s(v1313*int64(1000000)+v1321-v1130, int64(10))
	v1471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998240, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1471) {
		v1567 = int32(0)
		goto L290
	} else {
		goto L291
	}
L277:
	;
	v1325 = v1323 + int32(72)
	v1326 = F___pthread_mutex_lock(m, v1325)
	mBase = m.M
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 96, 4)))
	if v1327&int32(-2147418113) != 0 {
		goto L280
	} else {
		goto L281
	}
L278:
	;
	goto L279
L279:
	;
	if v1300 != int32(73) {
		v1442 = v1300
		goto L276
	} else {
		goto L289
	}
L280:
	;
	goto L283
L281:
	;
	v1374 = v1327
	goto L282
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 96, 4))) = v1374 | int32(-2147483648)
	v1392 = F___pthread_mutex_unlock(m, v1325)
	mBase = m.M
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 28, 4)))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 16, 4))) = v1395 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 28, 4))) = int32(0)
	v1401 = F_unlock_lock_and_free_resource(m, v1104, v1394)
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L5
	} else {
		goto L287
	}
L283:
	;
	v1359 = F___pthread_cond_timedwait(m, v1323+int32(24), v1325, int32(0))
	mBase = m.M
	goto L285
L284:
	;
	v1374 = v1360
	goto L282
L285:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1323)), 96, 4)))
	if v1360&int32(-2147418113) != 0 {
		goto L283
	} else {
		goto L286
	}
L286:
	;
	goto L284
L287:
	;
	v1403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 56, 1))))
	if v1401|v1403 != 0 {
		v1442 = int32(-1)
		goto L276
	} else {
		goto L288
	}
L288:
	;
	goto L279
L289:
	;
	v1433 = int32(18997936)
	v1435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997936, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997936, 0, 4))) = v1435 + int32(1)
	v1583 = int32(73)
	goto L275
L290:
	;
	v1569 = v1567 << (uint(int32(2)) % 32)
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569)), 18997840, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569)), 18997840, 4))) = v1570 + int32(1)
	if v1442 != 0 {
		v1583 = v1442
		goto L275
	} else {
		goto L317
	}
L291:
	;
	v1475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998248, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1475) {
		v1567 = int32(1)
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v1479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998256, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1479) {
		v1567 = int32(2)
		goto L290
	} else {
		goto L293
	}
L293:
	;
	v1483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998264, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1483) {
		v1567 = int32(3)
		goto L290
	} else {
		goto L294
	}
L294:
	;
	v1487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998272, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1487) {
		v1567 = int32(4)
		goto L290
	} else {
		goto L295
	}
L295:
	;
	v1491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998280, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1491) {
		v1567 = int32(5)
		goto L290
	} else {
		goto L296
	}
L296:
	;
	v1495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998288, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1495) {
		v1567 = int32(6)
		goto L290
	} else {
		goto L297
	}
L297:
	;
	v1499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998296, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1499) {
		v1567 = int32(7)
		goto L290
	} else {
		goto L298
	}
L298:
	;
	v1503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998304, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1503) {
		v1567 = int32(8)
		goto L290
	} else {
		goto L299
	}
L299:
	;
	v1507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998312, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1507) {
		v1567 = int32(9)
		goto L290
	} else {
		goto L300
	}
L300:
	;
	v1511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998320, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1511) {
		v1567 = int32(10)
		goto L290
	} else {
		goto L301
	}
L301:
	;
	v1515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998328, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1515) {
		v1567 = int32(11)
		goto L290
	} else {
		goto L302
	}
L302:
	;
	v1519 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998336, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1519) {
		v1567 = int32(12)
		goto L290
	} else {
		goto L303
	}
L303:
	;
	v1523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998344, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1523) {
		v1567 = int32(13)
		goto L290
	} else {
		goto L304
	}
L304:
	;
	v1527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998352, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1527) {
		v1567 = int32(14)
		goto L290
	} else {
		goto L305
	}
L305:
	;
	v1531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998360, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1531) {
		v1567 = int32(15)
		goto L290
	} else {
		goto L306
	}
L306:
	;
	v1535 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998368, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1535) {
		v1567 = int32(16)
		goto L290
	} else {
		goto L307
	}
L307:
	;
	v1539 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998376, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1539) {
		v1567 = int32(17)
		goto L290
	} else {
		goto L308
	}
L308:
	;
	v1543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998384, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1543) {
		v1567 = int32(18)
		goto L290
	} else {
		goto L309
	}
L309:
	;
	v1547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998392, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1547) {
		v1567 = int32(19)
		goto L290
	} else {
		goto L310
	}
L310:
	;
	v1551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998400, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1551) {
		v1567 = int32(20)
		goto L290
	} else {
		goto L311
	}
L311:
	;
	v1555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998408, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1555) {
		v1567 = int32(21)
		goto L290
	} else {
		goto L312
	}
L312:
	;
	v1559 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998416, 0, 8)))
	if base.Ui64(v1469) <= base.Ui64(v1559) {
		v1567 = int32(22)
		goto L290
	} else {
		goto L313
	}
L313:
	;
	v1564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998424, 0, 8)))
	if base.Ui64(v1564) < base.Ui64(v1469) {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v1566 = int32(24)
	goto L316
L315:
	;
	v1566 = int32(23)
	goto L316
L316:
	;
	v1567 = v1566
	goto L290
L317:
	;
	v1575 = int32(18998216)
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998216, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998216, 0, 4))) = v1577 + int32(1)
	v1583 = int32(0)
	goto L275
L318:
	;
	v1621 = F___pthread_mutex_unlock(m, v1106)
	mBase = m.M
	if v1583 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1626 = F___pthread_rwlock_trywrlock(m, v282)
	mBase = m.M
	if v1626 != int32(10) {
		goto L323
	} else {
		goto L324
	}
L320:
	;
	goto L321
L321:
	;
	goto L101
L322:
	;
	goto L100
L323:
	;
	goto L322
L324:
	;
	v1631 = int32(-100)
	goto L325
L325:
	;
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v1633 == int32(0) {
		goto L327
	} else {
		goto L328
	}
L326:
	;
	v1646 = F___pthread_rwlock_trywrlock(m, v282)
	mBase = m.M
	if v1646 != int32(10) {
		goto L323
	} else {
		goto L333
	}
L327:
	;
	goto L326
L328:
	;
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	if v1636 != 0 {
		goto L327
	} else {
		goto L329
	}
L329:
	;
	v1637 = base.AtomicFence(m)
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v1638 == int32(0) {
		goto L327
	} else {
		goto L330
	}
L330:
	;
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	if v1641 != 0 {
		goto L327
	} else {
		goto L331
	}
L331:
	;
	v1642 = base.AtomicFence(m)
	v1644 = v1631 + int32(2)
	if v1644 != 0 {
		v1631 = v1644
		goto L325
	} else {
		goto L332
	}
L332:
	;
	goto L327
L333:
	;
	goto L334
L334:
	;
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v1652 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L335:
	;
	goto L323
L336:
	;
	v1686 = F___pthread_rwlock_trywrlock(m, v282)
	mBase = m.M
	if v1686 == int32(10) {
		goto L334
	} else {
		goto L346
	}
L337:
	;
	goto L338
L338:
	;
	v1658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v1662 = base.AtomicRmwCmpxchg32(m, v282, int32(4), v1658, v1658+int32(1))
	if v1658 != v1662 {
		goto L338
	} else {
		goto L340
	}
L339:
	;
	v1665 = v1652 | int32(-2147483648)
	v1667 = base.AtomicRmwCmpxchg32(m, v282, int32(0), v1652, v1665)
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
	v1669 = F___timedwait(m, v282, v1665)
	mBase = m.M
	goto L341
L340:
	;
	goto L339
L341:
	;
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v1677 = base.AtomicRmwCmpxchg32(m, v282, int32(4), v1673, v1673-int32(1))
	if v1673 != v1677 {
		goto L341
	} else {
		goto L343
	}
L342:
	;
	if v1669 == int32(0) {
		goto L336
	} else {
		goto L344
	}
L343:
	;
	goto L342
L344:
	;
	if v1669 != int32(27) {
		goto L323
	} else {
		goto L345
	}
L345:
	;
	goto L336
L346:
	;
	goto L335
L347:
	;
	v1696 = int32(146)
	goto L349
L348:
	;
	v1696 = int32(149)
	goto L349
L349:
	;
	v1762 = v1696
	goto L96
L350:
	;
	v2148 = v222
	v2151 = v225
	v2154 = v228
	v2157 = v231
	v2161 = v358
	v2165 = v239
	v2166 = v240
	v2167 = v241
	v2169 = v243
	goto L46
L351:
	;
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v1711 = int32(1)
	v1715 = v1710 & int32(2147483647)
	if v1715 != v1711 {
		goto L353
	} else {
		goto L354
	}
L352:
	;
	if v1722 != 0 {
		goto L360
	} else {
		goto L361
	}
L353:
	;
	v1718 = v1710 - v1711
	goto L355
L354:
	;
	v1718 = int32(0)
	goto L355
L355:
	;
	if v1715 != int32(2147483647) {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	v1722 = v1718
	goto L358
L357:
	;
	v1722 = int32(0)
	goto L358
L358:
	;
	v1724 = base.AtomicRmwCmpxchg32(m, v282, int32(0), v1710, v1722)
	if v1724 != v1710 {
		goto L351
	} else {
		goto L359
	}
L359:
	;
	goto L352
L360:
	;
	goto L350
L361:
	;
	v1726 = int32(0)
	if base.B2i32(v1709 == v1726)&base.B2i32(v1726 <= v1710) != 0 {
		goto L360
	} else {
		goto L362
	}
L362:
	;
	F___wasilibc_futex_wake_wasix(m, v282, v1715)
	mBase = m.M
	goto L360
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 0, 4))) = v1762
	v2148 = v222
	v2151 = v225
	v2154 = v228
	v2157 = v231
	v2161 = v358
	v2165 = v239
	v2166 = v240
	v2167 = v241
	v2169 = v243
	goto L46
L364:
	;
	if v1769 != 0 {
		v2148 = v222
		v2151 = v225
		v2154 = v228
		v2157 = v231
		v2161 = v1768
		v2165 = v239
		v2166 = v240
		v2167 = v241
		v2169 = v243
		goto L46
	} else {
		goto L365
	}
L365:
	;
	goto L58
L366:
	;
	if v1778 != 0 {
		goto L47
	} else {
		goto L367
	}
L367:
	;
	goto L56
L368:
	;
	goto L54
L369:
	;
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v1821 = int32(1)
	v1825 = v1820 & int32(2147483647)
	if v1825 != v1821 {
		goto L371
	} else {
		goto L372
	}
L370:
	;
	if v1832 != 0 {
		goto L378
	} else {
		goto L379
	}
L371:
	;
	v1828 = v1820 - v1821
	goto L373
L372:
	;
	v1828 = int32(0)
	goto L373
L373:
	;
	if v1825 != int32(2147483647) {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	v1832 = v1828
	goto L376
L375:
	;
	v1832 = int32(0)
	goto L376
L376:
	;
	v1834 = base.AtomicRmwCmpxchg32(m, v282, int32(0), v1820, v1832)
	if v1834 != v1820 {
		goto L369
	} else {
		goto L377
	}
L377:
	;
	goto L370
L378:
	;
	goto L368
L379:
	;
	v1836 = int32(0)
	if base.B2i32(v1819 == v1836)&base.B2i32(v1836 <= v1820) != 0 {
		goto L378
	} else {
		goto L380
	}
L380:
	;
	F___wasilibc_futex_wake_wasix(m, v282, v1825)
	mBase = m.M
	goto L378
L381:
	;
	goto L53
L382:
	;
	v1904 = m.T0[v1903].(func(*base.Module, int32, int32) int32)(m, v1879, v1885)
	mBase = m.M
	v1905 = m.ExcPending
	if v1905 != 0 {
		goto L5
	} else {
		goto L385
	}
L383:
	;
	goto L384
L384:
	;
	if v1893 != int64(-1) {
		goto L386
	} else {
		goto L387
	}
L385:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 132, 4))) = v1904
	goto L384
L386:
	;
	v1909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 1268, 4)))
	v1910 = m.T0[v1909].(func(*base.Module, int32, int32) int32)(m, v1879, v1885)
	mBase = m.M
	v1911 = m.ExcPending
	if v1911 != 0 {
		goto L5
	} else {
		goto L389
	}
L387:
	;
	goto L388
L388:
	;
	v1918 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 1543, 1))))
	if v1918 != 0 {
		goto L391
	} else {
		goto L392
	}
L389:
	;
	if v1910 != 0 {
		v2148 = v1876
		v2151 = v1879
		v2154 = v1882
		v2157 = v1885
		v2161 = v1902
		v2165 = v1893
		v2166 = v1894
		v2167 = v1895
		v2169 = v1897
		goto L46
	} else {
		goto L390
	}
L390:
	;
	v1912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 16, 4)))
	v1913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1912)), 48, 4)))
	v1914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1912)), 48, 4))) = v1913 + v1914
	goto L388
L391:
	;
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 16, 4)))
	v2047 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 0, 8)))
	v2048 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 0, 8))) = v2047 + v2048
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 1032, 4))) = int32(1031)
	v2053 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 672, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 672, 8))) = v2053 + v2048
	v2057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 336, 4))) = v2057 | int32(384)
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 16, 4)))
	v2062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2061)), 52, 1))))
	v2063 = int32(1)
	v2064 = v2062 | v2063
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2061)), 52, 1))) = uint8(v2064)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 112, 8))) = v1893
	v2068 = F__ma_writeinfo(m, v1879, v2063)
	mBase = m.M
	v2069 = m.ExcPending
	if v2069 != 0 {
		goto L5
	} else {
		goto L443
	}
L392:
	;
	v1919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 896, 4)))
	if v1919 == int32(0) {
		goto L391
	} else {
		goto L393
	}
L393:
	;
	v1922 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 216, 8)))
	v1923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 1120, 4)))
	v1929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1923+v1919*int32(116)-int32(44))), 0, 4)))
	v1930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1929)), 4, 4)))
	v1931 = v1885 + v1930
	v1932 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1929)), 20, 1))))
	switch v1932 - int32(2) {
	case 0:
		goto L408
	case 1:
		goto L407
	case 2:
		goto L405
	case 3:
		goto L401
	case 4:
		goto L400
	default:
		v1982 = int64(0)
		goto L395
	case 6:
		goto L406
	case 7:
		goto L404
	case 8:
		goto L399
	case 9:
		goto L398
	case 10:
		goto L403
	case 11:
		goto L402
	case 12:
		goto L397
	}
L394:
	;
	if base.Ui64(v1986) <= base.Ui64(v1922) {
		goto L391
	} else {
		goto L418
	}
L395:
	;
	v1986 = v1982
	goto L394
L396:
	;
	v1978 = int64(0)
	if v1978 < v1977 {
		goto L415
	} else {
		goto L416
	}
L397:
	;
	v1976 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 1))))
	v1977 = v1976
	goto L396
L398:
	;
	v1975 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 8)))
	v1986 = v1975
	goto L394
L399:
	;
	v1974 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 8)))
	v1977 = v1974
	goto L396
L400:
	;
	v1968 = float64(0)
	v1969 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 8)))
	if base.F64_le(v1969, v1968) != 0 {
		goto L412
	} else {
		goto L413
	}
L401:
	;
	v1962 = float32(0)
	v1963 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4)))
	if base.F32_le(v1963, v1962) != 0 {
		goto L409
	} else {
		goto L410
	}
L402:
	;
	v1955 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v1958 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931+int32(2))), 0, 1))))
	v1986 = v1955 | v1958<<(uint(int64(16))%64)
	goto L394
L403:
	;
	v1945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931+int32(2))), 0, 1))))
	v1948 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v1949 = int32(8)
	v1977 = base.I64_extend_i32_s((v1945<<(uint(int32(24))%32) | v1948<<(uint(v1949)%32)) >> (uint(v1949) % 32))
	goto L396
L404:
	;
	v1942 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4))))
	v1986 = v1942
	goto L394
L405:
	;
	v1941 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4))))
	v1977 = v1941
	goto L396
L406:
	;
	v1940 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v1986 = v1940
	goto L394
L407:
	;
	v1939 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v1977 = v1939
	goto L396
L408:
	;
	v1938 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 1))))
	v1986 = v1938
	goto L394
L409:
	;
	v1966 = v1962
	goto L411
L410:
	;
	v1966 = v1963
	goto L411
L411:
	;
	v1986 = base.I64_trunc_sat_f32_u(v1966)
	goto L394
L412:
	;
	v1972 = v1968
	goto L414
L413:
	;
	v1972 = v1969
	goto L414
L414:
	;
	v1986 = base.I64_trunc_sat_f64_u(v1972)
	goto L394
L415:
	;
	v1981 = v1977
	goto L417
L416:
	;
	v1981 = v1978
	goto L417
L417:
	;
	v1982 = v1981
	goto L395
L418:
	;
	v1988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1929)), 20, 1))))
	switch v1988 - int32(2) {
	case 0:
		goto L433
	case 1:
		goto L432
	case 2:
		goto L430
	case 3:
		goto L426
	case 4:
		goto L425
	default:
		v2038 = int64(0)
		goto L420
	case 6:
		goto L431
	case 7:
		goto L429
	case 8:
		goto L424
	case 9:
		goto L423
	case 10:
		goto L428
	case 11:
		goto L427
	case 12:
		goto L422
	}
L419:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 216, 8))) = v2042
	goto L391
L420:
	;
	v2042 = v2038
	goto L419
L421:
	;
	v2034 = int64(0)
	if v2034 < v2033 {
		goto L440
	} else {
		goto L441
	}
L422:
	;
	v2032 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 1))))
	v2033 = v2032
	goto L421
L423:
	;
	v2031 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 8)))
	v2042 = v2031
	goto L419
L424:
	;
	v2030 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 8)))
	v2033 = v2030
	goto L421
L425:
	;
	v2024 = float64(0)
	v2025 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 8)))
	if base.F64_le(v2025, v2024) != 0 {
		goto L437
	} else {
		goto L438
	}
L426:
	;
	v2018 = float32(0)
	v2019 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4)))
	if base.F32_le(v2019, v2018) != 0 {
		goto L434
	} else {
		goto L435
	}
L427:
	;
	v2011 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v2014 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931+int32(2))), 0, 1))))
	v2042 = v2011 | v2014<<(uint(int64(16))%64)
	goto L419
L428:
	;
	v2001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931+int32(2))), 0, 1))))
	v2004 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v2005 = int32(8)
	v2033 = base.I64_extend_i32_s((v2001<<(uint(int32(24))%32) | v2004<<(uint(v2005)%32)) >> (uint(v2005) % 32))
	goto L421
L429:
	;
	v1998 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4))))
	v2042 = v1998
	goto L419
L430:
	;
	v1997 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4))))
	v2033 = v1997
	goto L421
L431:
	;
	v1996 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v2042 = v1996
	goto L419
L432:
	;
	v1995 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 2))))
	v2033 = v1995
	goto L421
L433:
	;
	v1994 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 1))))
	v2042 = v1994
	goto L419
L434:
	;
	v2022 = v2018
	goto L436
L435:
	;
	v2022 = v2019
	goto L436
L436:
	;
	v2042 = base.I64_trunc_sat_f32_u(v2022)
	goto L419
L437:
	;
	v2028 = v2024
	goto L439
L438:
	;
	v2028 = v2025
	goto L439
L439:
	;
	v2042 = base.I64_trunc_sat_f64_u(v2028)
	goto L419
L440:
	;
	v2037 = v2033
	goto L442
L441:
	;
	v2037 = v2034
	goto L442
L442:
	;
	v2038 = v2037
	goto L420
L443:
	;
	v2070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 656, 4)))
	if v2070 != 0 {
		goto L444
	} else {
		goto L445
	}
L444:
	;
	v2071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 1180, 4)))
	m.T0[v2070].(func(*base.Module, int32))(m, v2071)
	mBase = m.M
	v2073 = m.ExcPending
	if v2073 != 0 {
		goto L5
	} else {
		goto L447
	}
L445:
	;
	goto L446
L446:
	;
	v2076 = int32(0)
	v2077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 1530, 1))))
	if v2077 == v2076 {
		v2751 = v2076
		v2760 = v1894
		goto L8
	} else {
		goto L448
	}
L447:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1879)), 656, 4))) = int32(0)
	goto L446
L448:
	;
	F__ma_update_status(m, v1879)
	mBase = m.M
	v2081 = m.ExcPending
	if v2081 != 0 {
		goto L5
	} else {
		goto L449
	}
L449:
	;
	v2751 = v2076
	v2760 = v1894
	goto L8
L450:
	;
	v2148 = v222
	v2151 = v225
	v2154 = v228
	v2157 = v231
	v2161 = v358
	v2165 = v239
	v2166 = v240
	v2167 = v241
	v2169 = v243
	goto L46
L451:
	;
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v2092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v2093 = int32(1)
	v2097 = v2092 & int32(2147483647)
	if v2097 != v2093 {
		goto L453
	} else {
		goto L454
	}
L452:
	;
	if v2104 != 0 {
		goto L460
	} else {
		goto L461
	}
L453:
	;
	v2100 = v2092 - v2093
	goto L455
L454:
	;
	v2100 = int32(0)
	goto L455
L455:
	;
	if v2097 != int32(2147483647) {
		goto L456
	} else {
		goto L457
	}
L456:
	;
	v2104 = v2100
	goto L458
L457:
	;
	v2104 = int32(0)
	goto L458
L458:
	;
	v2106 = base.AtomicRmwCmpxchg32(m, v282, int32(0), v2092, v2104)
	if v2106 != v2092 {
		goto L451
	} else {
		goto L459
	}
L459:
	;
	goto L452
L460:
	;
	goto L450
L461:
	;
	v2108 = int32(0)
	if base.B2i32(v2091 == v2108)&base.B2i32(v2108 <= v2092) != 0 {
		goto L460
	} else {
		goto L462
	}
L462:
	;
	F___wasilibc_futex_wake_wasix(m, v282, v2097)
	mBase = m.M
	goto L460
L463:
	;
	v2148 = v222
	v2151 = v225
	v2154 = v228
	v2157 = v231
	v2161 = v1777
	v2165 = v239
	v2166 = v240
	v2167 = v241
	v2169 = v243
	goto L46
L464:
	;
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 4, 4)))
	v2126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 0, 4)))
	v2127 = int32(1)
	v2131 = v2126 & int32(2147483647)
	if v2131 != v2127 {
		goto L466
	} else {
		goto L467
	}
L465:
	;
	if v2138 != 0 {
		goto L473
	} else {
		goto L474
	}
L466:
	;
	v2134 = v2126 - v2127
	goto L468
L467:
	;
	v2134 = int32(0)
	goto L468
L468:
	;
	if v2131 != int32(2147483647) {
		goto L469
	} else {
		goto L470
	}
L469:
	;
	v2138 = v2134
	goto L471
L470:
	;
	v2138 = int32(0)
	goto L471
L471:
	;
	v2140 = base.AtomicRmwCmpxchg32(m, v2115, int32(0), v2126, v2138)
	if v2140 != v2126 {
		goto L464
	} else {
		goto L472
	}
L472:
	;
	goto L465
L473:
	;
	goto L463
L474:
	;
	v2142 = int32(0)
	if base.B2i32(v2125 == v2142)&base.B2i32(v2142 <= v2126) != 0 {
		goto L473
	} else {
		goto L475
	}
L475:
	;
	F___wasilibc_futex_wake_wasix(m, v2115, v2131)
	mBase = m.M
	goto L473
L476:
	;
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2177)), 0, 4)))
	v2179 = m.G1
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2179+int32(368))), 0, 4)))
	goto L482
L477:
	;
	v2614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 540, 4)))
	if v2614 == int32(0) {
		goto L599
	} else {
		goto L600
	}
L478:
	;
	if v2165 == int64(-1) {
		v2609 = v2576
		goto L477
	} else {
		goto L594
	}
L479:
	;
	v2576 = int32(1)
	goto L478
L480:
	;
	v2514 = m.G1
	v2517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2514+int32(368))), 0, 4)))
	goto L590
L481:
	;
	v2222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 892, 4)))
	if base.Ui32(v2222) <= base.Ui32(v2161) {
		goto L494
	} else {
		goto L495
	}
L482:
	;
	v2183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2182)), 0, 4)))
	if v2183 == int32(121) {
		goto L481
	} else {
		goto L483
	}
L483:
	;
	v2186 = m.G1
	v2189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2186+int32(368))), 0, 4)))
	goto L484
L484:
	;
	v2190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2189)), 0, 4)))
	if v2190 == int32(135) {
		goto L481
	} else {
		goto L485
	}
L485:
	;
	v2193 = m.G1
	v2196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2193+int32(368))), 0, 4)))
	goto L486
L486:
	;
	v2197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2196)), 0, 4)))
	if v2197 == int32(149) {
		goto L481
	} else {
		goto L487
	}
L487:
	;
	v2200 = m.G1
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2200+int32(368))), 0, 4)))
	goto L488
L488:
	;
	v2204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2203)), 0, 4)))
	if v2204 == int32(146) {
		goto L481
	} else {
		goto L489
	}
L489:
	;
	v2207 = m.G1
	v2210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2207+int32(368))), 0, 4)))
	goto L490
L490:
	;
	v2211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 0, 4)))
	if v2211 == int32(158) {
		goto L481
	} else {
		goto L491
	}
L491:
	;
	v2214 = m.G1
	v2217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2214+int32(368))), 0, 4)))
	goto L492
L492:
	;
	v2218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2217)), 0, 4)))
	if v2218 != int32(128) {
		goto L480
	} else {
		goto L493
	}
L493:
	;
	goto L481
L494:
	;
	v2224 = int32(-1)
	goto L496
L495:
	;
	v2224 = v2161
	goto L496
L496:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 1080, 4))) = v2224
	if v2161 == int32(0) {
		v2576 = v2169
		goto L478
	} else {
		goto L497
	}
L497:
	;
	v2228 = int32(340)
	v2232 = int32(116)
	v2237 = v2161 - int32(1)
	v2247 = v2237
	v2248 = base.I64_extend_i32_u(v2161)
	v2250 = v2161*v2228 - v2228
	v2252 = v2161*v2232 - v2232
	v2255 = base.I64_extend_i32_u(v2237)
	goto L498
L498:
	;
	v2266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 288, 8)))
	if int64(base.Ui64(v2266)>>(uint(v2255)%64))&int64(1) == int64(0) {
		goto L500
	} else {
		goto L501
	}
L499:
	;
	v2576 = v2169
	goto L478
L500:
	;
	v2502 = int64(1)
	v2511 = v2247 - int32(1)
	if v2511 != int32(-1) {
		v2247 = v2511
		v2248 = v2248 - v2502
		v2250 = v2250 - int32(340)
		v2252 = v2252 - int32(116)
		v2255 = v2255 - v2502
		goto L498
	} else {
		goto L589
	}
L501:
	;
	if v2148 == int32(0) {
		goto L503
	} else {
		goto L504
	}
L502:
	;
	v2367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2364)), 44, 1))))
	if v2367 == int32(4) {
		goto L537
	} else {
		goto L538
	}
L503:
	;
	v2274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 1120, 4)))
	v2364 = v2274 + v2252
	v2366 = int32(0)
	goto L502
L504:
	;
	goto L505
L505:
	;
	v2277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 540, 4)))
	if v2277 == int32(0) {
		goto L507
	} else {
		goto L508
	}
L506:
	;
	v2294 = v2292 + int32(4)
	v2297 = F___pthread_rwlock_trywrlock(m, v2294)
	mBase = m.M
	if v2297 != int32(10) {
		goto L512
	} else {
		goto L513
	}
L507:
	;
	v2280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 1120, 4)))
	v2292 = v2280 + v2252
	goto L506
L508:
	;
	goto L509
L509:
	;
	v2282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 1120, 4)))
	v2288 = v2282 + (base.I32_wrap_i64(v2248)-int32(1))*int32(116)
	v2291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2250+v2277)), 0, 4)))
	if v2291 != 0 {
		v2364 = v2288
		v2366 = int32(0)
		goto L502
	} else {
		goto L510
	}
L510:
	;
	v2292 = v2288
	goto L506
L511:
	;
	v2364 = v2292
	v2366 = int32(1)
	goto L502
L512:
	;
	goto L511
L513:
	;
	v2302 = int32(-100)
	goto L514
L514:
	;
	v2304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 0, 4)))
	if v2304 == int32(0) {
		goto L516
	} else {
		goto L517
	}
L515:
	;
	v2317 = F___pthread_rwlock_trywrlock(m, v2294)
	mBase = m.M
	if v2317 != int32(10) {
		goto L512
	} else {
		goto L522
	}
L516:
	;
	goto L515
L517:
	;
	v2307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 4, 4)))
	if v2307 != 0 {
		goto L516
	} else {
		goto L518
	}
L518:
	;
	v2308 = base.AtomicFence(m)
	v2309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 0, 4)))
	if v2309 == int32(0) {
		goto L516
	} else {
		goto L519
	}
L519:
	;
	v2312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 4, 4)))
	if v2312 != 0 {
		goto L516
	} else {
		goto L520
	}
L520:
	;
	v2313 = base.AtomicFence(m)
	v2315 = v2302 + int32(2)
	if v2315 != 0 {
		v2302 = v2315
		goto L514
	} else {
		goto L521
	}
L521:
	;
	goto L516
L522:
	;
	goto L523
L523:
	;
	v2323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 0, 4)))
	if v2323 == int32(0) {
		goto L525
	} else {
		goto L526
	}
L524:
	;
	goto L512
L525:
	;
	v2357 = F___pthread_rwlock_trywrlock(m, v2294)
	mBase = m.M
	if v2357 == int32(10) {
		goto L523
	} else {
		goto L535
	}
L526:
	;
	goto L527
L527:
	;
	v2329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 4, 4)))
	v2333 = base.AtomicRmwCmpxchg32(m, v2294, int32(4), v2329, v2329+int32(1))
	if v2329 != v2333 {
		goto L527
	} else {
		goto L529
	}
L528:
	;
	v2336 = v2323 | int32(-2147483648)
	v2338 = base.AtomicRmwCmpxchg32(m, v2294, int32(0), v2323, v2336)
	v2339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 8, 4)))
	v2340 = F___timedwait(m, v2294, v2336)
	mBase = m.M
	goto L530
L529:
	;
	goto L528
L530:
	;
	v2344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 4, 4)))
	v2348 = base.AtomicRmwCmpxchg32(m, v2294, int32(4), v2344, v2344-int32(1))
	if v2344 != v2348 {
		goto L530
	} else {
		goto L532
	}
L531:
	;
	if v2340 == int32(0) {
		goto L525
	} else {
		goto L533
	}
L532:
	;
	goto L531
L533:
	;
	if v2340 != int32(27) {
		goto L512
	} else {
		goto L534
	}
L534:
	;
	goto L525
L535:
	;
	goto L524
L536:
	;
	if v2366 == int32(0) {
		goto L500
	} else {
		goto L575
	}
L537:
	;
	v2370 = F__ma_ft_del(m, v2151, v2247, v2167, v2157, v2165)
	mBase = m.M
	v2371 = m.ExcPending
	if v2371 != 0 {
		goto L5
	} else {
		goto L540
	}
L538:
	;
	goto L539
L539:
	;
	v2411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2364)), 108, 4)))
	v2414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 4, 4)))
	v2415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2414)), 56, 8)))
	v2416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2364)), 112, 4)))
	v2417 = m.T0[v2416].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v2151, v2166+int32(44), v2247, v2167, v2157, v2165, v2415)
	mBase = m.M
	v2418 = m.ExcPending
	if v2418 != 0 {
		goto L5
	} else {
		goto L556
	}
L540:
	;
	if v2370 == int32(0) {
		goto L536
	} else {
		goto L541
	}
L541:
	;
	v2374 = int32(1)
	if v2366 == int32(0) {
		v2576 = v2374
		goto L478
	} else {
		goto L542
	}
L542:
	;
	v2378 = v2364 + int32(4)
	goto L544
L543:
	;
	v2576 = v2374
	goto L478
L544:
	;
	v2388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2378)), 4, 4)))
	v2389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2378)), 0, 4)))
	v2390 = int32(1)
	v2394 = v2389 & int32(2147483647)
	if v2394 != v2390 {
		goto L546
	} else {
		goto L547
	}
L545:
	;
	if v2401 != 0 {
		goto L553
	} else {
		goto L554
	}
L546:
	;
	v2397 = v2389 - v2390
	goto L548
L547:
	;
	v2397 = int32(0)
	goto L548
L548:
	;
	if v2394 != int32(2147483647) {
		goto L549
	} else {
		goto L550
	}
L549:
	;
	v2401 = v2397
	goto L551
L550:
	;
	v2401 = int32(0)
	goto L551
L551:
	;
	v2403 = base.AtomicRmwCmpxchg32(m, v2378, int32(0), v2389, v2401)
	if v2403 != v2389 {
		goto L544
	} else {
		goto L552
	}
L552:
	;
	goto L545
L553:
	;
	goto L543
L554:
	;
	v2405 = int32(0)
	if base.B2i32(v2388 == v2405)&base.B2i32(v2405 <= v2389) != 0 {
		goto L553
	} else {
		goto L555
	}
L555:
	;
	F___wasilibc_futex_wake_wasix(m, v2378, v2394)
	mBase = m.M
	goto L553
L556:
	;
	v2419 = m.T0[v2411].(func(*base.Module, int32, int32) int32)(m, v2151, v2417)
	mBase = m.M
	v2420 = m.ExcPending
	if v2420 != 0 {
		goto L5
	} else {
		goto L557
	}
L557:
	;
	v2421 = int32(0)
	if base.B2i32(v2419 == v2421)|(v2366^int32(1)) == v2421 {
		goto L558
	} else {
		goto L559
	}
L558:
	;
	v2429 = v2364 + int32(4)
	goto L562
L559:
	;
	goto L560
L560:
	;
	if v2419 != 0 {
		goto L479
	} else {
		goto L574
	}
L561:
	;
	goto L479
L562:
	;
	v2439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2429)), 4, 4)))
	v2440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2429)), 0, 4)))
	v2441 = int32(1)
	v2445 = v2440 & int32(2147483647)
	if v2445 != v2441 {
		goto L564
	} else {
		goto L565
	}
L563:
	;
	if v2452 != 0 {
		goto L571
	} else {
		goto L572
	}
L564:
	;
	v2448 = v2440 - v2441
	goto L566
L565:
	;
	v2448 = int32(0)
	goto L566
L566:
	;
	if v2445 != int32(2147483647) {
		goto L567
	} else {
		goto L568
	}
L567:
	;
	v2452 = v2448
	goto L569
L568:
	;
	v2452 = int32(0)
	goto L569
L569:
	;
	v2454 = base.AtomicRmwCmpxchg32(m, v2429, int32(0), v2440, v2452)
	if v2454 != v2440 {
		goto L562
	} else {
		goto L570
	}
L570:
	;
	goto L563
L571:
	;
	goto L561
L572:
	;
	v2456 = int32(0)
	if base.B2i32(v2439 == v2456)&base.B2i32(v2456 <= v2440) != 0 {
		goto L571
	} else {
		goto L573
	}
L573:
	;
	F___wasilibc_futex_wake_wasix(m, v2429, v2445)
	mBase = m.M
	goto L571
L574:
	;
	goto L536
L575:
	;
	v2466 = v2364 + int32(4)
	goto L577
L576:
	;
	goto L500
L577:
	;
	v2476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466)), 4, 4)))
	v2477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466)), 0, 4)))
	v2478 = int32(1)
	v2482 = v2477 & int32(2147483647)
	if v2482 != v2478 {
		goto L579
	} else {
		goto L580
	}
L578:
	;
	if v2489 != 0 {
		goto L586
	} else {
		goto L587
	}
L579:
	;
	v2485 = v2477 - v2478
	goto L581
L580:
	;
	v2485 = int32(0)
	goto L581
L581:
	;
	if v2482 != int32(2147483647) {
		goto L582
	} else {
		goto L583
	}
L582:
	;
	v2489 = v2485
	goto L584
L583:
	;
	v2489 = int32(0)
	goto L584
L584:
	;
	v2491 = base.AtomicRmwCmpxchg32(m, v2466, int32(0), v2477, v2489)
	if v2491 != v2477 {
		goto L577
	} else {
		goto L585
	}
L585:
	;
	goto L578
L586:
	;
	goto L576
L587:
	;
	v2493 = int32(0)
	if base.B2i32(v2476 == v2493)&base.B2i32(v2493 <= v2477) != 0 {
		goto L586
	} else {
		goto L588
	}
L588:
	;
	F___wasilibc_futex_wake_wasix(m, v2466, v2482)
	mBase = m.M
	goto L586
L589:
	;
	goto L499
L590:
	;
	v2518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517)), 0, 4)))
	if v2518 == int32(201) {
		v2609 = v2169
		goto L477
	} else {
		goto L591
	}
L591:
	;
	v2521 = m.G1
	v2524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2521+int32(368))), 0, 4)))
	goto L592
L592:
	;
	v2525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2524)), 0, 4)))
	if v2525 == int32(202) {
		v2609 = v2169
		goto L477
	} else {
		goto L593
	}
L593:
	;
	goto L479
L594:
	;
	v2584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 1272, 4)))
	v2585 = m.T0[v2584].(func(*base.Module, int32) int32)(m, v2151)
	mBase = m.M
	v2586 = m.ExcPending
	if v2586 != 0 {
		goto L5
	} else {
		goto L595
	}
L595:
	;
	if v2585 != 0 {
		goto L596
	} else {
		goto L597
	}
L596:
	;
	v2587 = int32(1)
	goto L598
L597:
	;
	v2587 = v2576
	goto L598
L598:
	;
	v2609 = v2587
	goto L477
L599:
	;
	if v2609 != 0 {
		goto L609
	} else {
		goto L610
	}
L600:
	;
	v2617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 892, 4)))
	if v2617 == int32(0) {
		goto L599
	} else {
		goto L601
	}
L601:
	;
	v2620 = int32(0)
	v2629 = v2620
	v2631 = v2620
	v2634 = v2617
	goto L602
L602:
	;
	v2648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 540, 4)))
	if v2648 == int32(0) {
		v2659 = v2634
		goto L604
	} else {
		goto L605
	}
L603:
	;
	goto L599
L604:
	;
	v2663 = v2629 + int32(1)
	if base.Ui32(v2663) < base.Ui32(v2659) {
		v2629 = v2663
		v2631 = v2631 + int32(340)
		v2634 = v2659
		goto L602
	} else {
		goto L608
	}
L605:
	;
	v2651 = v2648 + v2631
	v2652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2651)), 0, 4)))
	if v2652 == int32(0) {
		v2659 = v2634
		goto L604
	} else {
		goto L606
	}
L606:
	;
	F_reset_tree(m, v2651)
	mBase = m.M
	v2656 = m.ExcPending
	if v2656 != 0 {
		goto L5
	} else {
		goto L607
	}
L607:
	;
	v2657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 892, 4)))
	v2659 = v2657
	goto L604
L608:
	;
	goto L603
L609:
	;
	F__ma_set_fatal_error(m, v2151, int32(126))
	mBase = m.M
	v2693 = m.ExcPending
	if v2693 != 0 {
		goto L5
	} else {
		goto L612
	}
L610:
	;
	goto L611
L611:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2151)), 1032, 4))) = int32(1029)
	v2696 = m.G1
	v2699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2696+int32(368))), 0, 4)))
	goto L613
L612:
	;
	goto L611
L613:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2699)), 0, 4))) = v2178
	v2704 = v2151
	v2719 = v2166
	goto L13
L614:
	;
	v2731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2730)), 0, 4)))
	v2733 = F__ma_writeinfo(m, v2704, int32(1))
	mBase = m.M
	v2734 = m.ExcPending
	if v2734 != 0 {
		goto L5
	} else {
		goto L615
	}
L615:
	;
	v2735 = m.G1
	v2738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2735+int32(368))), 0, 4)))
	goto L616
L616:
	;
	if v2731 != 0 {
		goto L617
	} else {
		goto L618
	}
L617:
	;
	v2740 = v2731
	goto L619
L618:
	;
	v2740 = int32(122)
	goto L619
L619:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2738)), 0, 4))) = v2740
	v2751 = v2740
	v2760 = v2719
	goto L8
}
