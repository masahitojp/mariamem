package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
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
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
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
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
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
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	v6 = int32(0)
	v10 = int32(1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 == v6 {
		v32 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l1 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if v14 == v15 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v24 != int32(-1) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v24 = v23
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	v24 = v19
	goto L3
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = base.B2i32(v27 == int32(0))
	goto L1
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v32 = v10
	goto L1
L12:
	;
	return v241
L13:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v230 | v231
	v241 = v228
	goto L12
L14:
	;
	v228 = v6
	v230 = int32(6)
	goto L13
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	if v58 == v59 {
		goto L30
	} else {
		goto L31
	}
L16:
	;
	v36 = int32(0)
	if v32 == v36 {
		v55 = v36
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v40 == v41 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v228 = v6
	v230 = int32(6)
	goto L13
L20:
	;
	v50 = base.B2i32(v48 == int32(-1))
	if v32 == v50 {
		goto L14
	} else {
		goto L25
	}
L21:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v48 = v47
	goto L20
L24:
	;
	v48 = v45
	goto L20
L25:
	;
	if v48 == int32(-1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v53 = int32(0)
	goto L28
L27:
	;
	v53 = l1
	goto L28
L28:
	;
	v55 = v53
	goto L15
L29:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32) int32)(m, l3, int32(64), v66)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L7
	} else {
		goto L34
	}
L30:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L7
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v66 = v65
	goto L29
L33:
	;
	v66 = v63
	goto L29
L34:
	;
	if v69 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v228 = v6
	v230 = int32(4)
	goto L13
L36:
	;
	goto L37
L37:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 52, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, l3, v66, int32(0))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4)))
	if v80 == v81 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v91 = v55
	v94 = l4
	v97 = v77
	goto L44
L40:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 40, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v79)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L7
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4))) = v80 + int32(4)
	goto L39
L43:
	;
	goto L39
L44:
	;
	v99 = int32(1)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v101 == int32(0) {
		v122 = v99
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v91 != 0 {
		goto L56
	} else {
		goto L57
	}
L47:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4)))
	if v104 == v105 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v112 != int32(-1) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 36, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32) int32)(m, v101)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L7
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v112 = v111
	goto L48
L52:
	;
	v112 = v109
	goto L48
L53:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = base.B2i32(v115 == int32(0))
	goto L46
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v122 = int32(1)
	goto L46
L56:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	if v124 == v125 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v138 = v99
	v139 = int32(0)
	goto L58
L58:
	;
	v141 = v97 - int32(48)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v138 == v122 {
		goto L68
	} else {
		goto L69
	}
L59:
	;
	v134 = base.B2i32(v132 == int32(-1))
	if v132 == int32(-1) {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L7
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v132 = v131
	goto L59
L63:
	;
	v132 = v129
	goto L59
L64:
	;
	v135 = int32(0)
	goto L66
L65:
	;
	v135 = v91
	goto L66
L66:
	;
	v138 = v134
	v139 = v135
	goto L58
L67:
	;
	v91 = v139
	v94 = v94 - int32(1)
	v97 = v141*int32(10) + v167
	goto L44
L68:
	;
	v180 = int32(1)
	if v142 == int32(0) {
		v199 = v180
		goto L83
	} else {
		goto L84
	}
L69:
	;
	if v94 < int32(2) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	if v147 == v148 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32, int32, int32) int32)(m, l3, int32(64), v155)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L7
	} else {
		goto L76
	}
L72:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 36, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32) int32)(m, v142)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L7
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v155 = v154
	goto L71
L75:
	;
	v155 = v152
	goto L71
L76:
	;
	if v158 == int32(0) {
		v241 = v141
		goto L12
	} else {
		goto L77
	}
L77:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 52, 4)))
	v167 = m.T0[v166].(func(*base.Module, int32, int32, int32) int32)(m, l3, v155, int32(0))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L7
	} else {
		goto L78
	}
L78:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 12, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4)))
	if v170 == v171 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v169)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L7
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 12, 4))) = v170 + int32(4)
	goto L67
L82:
	;
	goto L67
L83:
	;
	if v139 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L84:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	if v183 == v184 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v191 != int32(-1) {
		goto L90
	} else {
		goto L91
	}
L86:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 36, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32) int32)(m, v142)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L7
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v191 = v190
	goto L85
L89:
	;
	v191 = v188
	goto L85
L90:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v199 = base.B2i32(v194 == int32(0))
	goto L83
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v199 = v180
	goto L83
L93:
	;
	v228 = v141
	v230 = int32(2)
	goto L13
L94:
	;
	if v199 != 0 {
		goto L93
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16, 4)))
	if v203 == v204 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v241 = v141
	goto L12
L98:
	;
	if v199^base.B2i32(v211 == int32(-1)) != 0 {
		v241 = v141
		goto L12
	} else {
		goto L103
	}
L99:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 36, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32) int32)(m, v139)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L7
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v211 = v210
	goto L98
L102:
	;
	v211 = v208
	goto L98
L103:
	;
	goto L93
}
func F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v4 = m.G0
	v6 = F___cxa_allocate_exception(m, int32(8))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		v12 = int32(0)
		v13 = int32(m.ExcTag)
		v14 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v4
		F___cxa_free_exception(m, v12)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
		} else {
			{
				m.ExcTag = uint32(v13)
				m.ExcVals[0] = uint64(v14)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v8 = F__ZNSt11logic_errorC2EPKc(m, v6, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			v12 = v6
			v13 = int32(m.ExcTag)
			v14 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v4
			F___cxa_free_exception(m, v12)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
			} else {
				{
					m.ExcTag = uint32(v13)
					m.ExcVals[0] = uint64(v14)
					m.ExcPending = 1
				}
			}
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8961500)
			F___cxa_throw(m, v8, int32(8961512), int32(67))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
