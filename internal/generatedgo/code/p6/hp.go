package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_hp_rec_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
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
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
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
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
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
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v263 int32
	_ = v263
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v17 = v13
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(21))), 0, 1))))
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v263 = v17 + int32(24)
	if base.Ui32(v263) < base.Ui32(v13+v12*int32(24)) {
		v17 = v263
		goto L4
	} else {
		goto L73
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(8))), 0, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v33)), 0, 1))))
	v36 = v35 & v30
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v33)), 0, 1))))
	if v36 != v38&v30 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v45 = int32(0)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(20))), 0, 1))))
	switch v48 - int32(1) {
	case 0:
		goto L17
	default:
		v210 = v45
		goto L14
	case 14:
		goto L16
	case 18:
		goto L15
	}
L10:
	;
	return int32(1)
L11:
	;
	goto L12
L12:
	;
	if v36 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(16))), 0, 2))))
	v223 = v210 + v222
	v224 = int32(0)
	if v223 == v224 {
		v248 = v224
		goto L64
	} else {
		goto L65
	}
L15:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(23))), 0, 1))))
	if v163 == int32(0) {
		v210 = v45
		goto L14
	} else {
		goto L57
	}
L16:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
	v98 = l2 + v97
	v99 = l1 + v97
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(22))), 0, 1))))
	if v102 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L17:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
	v54 = l2 + v53
	v55 = l1 + v53
	v57 = v17 + int32(16)
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 88, 4)))
	if base.Ui32(v60) < base.Ui32(int32(2)) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 108, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v83, v55, v85, v54, v84)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L22
	} else {
		goto L31
	}
L19:
	;
	v83 = v59
	v84 = v58
	v85 = v58
	goto L18
L20:
	;
	goto L21
L21:
	;
	v64 = base.I32_div_u_s(v58, v60)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 104, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32, int32, int32, int32) int32)(m, v59, v55, v58+v55, v64)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	if base.Ui32(v67) < base.Ui32(v71) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v73 = v67
	goto L26
L25:
	;
	v73 = v71
	goto L26
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 104, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, v59, v54, v71+v54, v64)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	if base.Ui32(v77) < base.Ui32(v79) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v81 = v77
	goto L30
L29:
	;
	v81 = v79
	goto L30
L30:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v83 = v82
	v84 = v81
	v85 = v73
	goto L18
L31:
	;
	if v89 == int32(0) {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	return int32(1)
L33:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(16))), 0, 2))))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v125) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v105 = int32(1)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v117 = v109
	v118 = v98 + v105
	v119 = v99 + v105
	v120 = v110
	goto L33
L35:
	;
	goto L36
L36:
	;
	v111 = int32(2)
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))))
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 2))))
	v117 = v115
	v118 = v98 + v111
	v119 = v99 + v111
	v120 = v116
	goto L33
L37:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 108, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v148, v119, v150, v118, v149)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L22
	} else {
		goto L55
	}
L38:
	;
	v129 = base.I32_div_u_s(v123, v125)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 104, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32) int32)(m, v124, v119, v117+v119, v129)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L22
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if base.Ui32(v120) < base.Ui32(v123) {
		goto L49
	} else {
		goto L50
	}
L41:
	;
	if base.Ui32(v132) < base.Ui32(v117) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v135 = v132
	goto L44
L43:
	;
	v135 = v117
	goto L44
L44:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 104, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4)))
	v139 = m.T0[v138].(func(*base.Module, int32, int32, int32, int32) int32)(m, v124, v118, v120+v118, v129)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L22
	} else {
		goto L45
	}
L45:
	;
	if base.Ui32(v139) < base.Ui32(v120) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v142 = v139
	goto L48
L47:
	;
	v142 = v120
	goto L48
L48:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v148 = v143
	v149 = v142
	v150 = v135
	goto L37
L49:
	;
	v145 = v120
	goto L51
L50:
	;
	v145 = v123
	goto L51
L51:
	;
	if base.Ui32(v117) < base.Ui32(v123) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v147 = v117
	goto L54
L53:
	;
	v147 = v123
	goto L54
L54:
	;
	v148 = v124
	v149 = v145
	v150 = v147
	goto L37
L55:
	;
	if v155 == int32(0) {
		goto L6
	} else {
		goto L56
	}
L56:
	;
	return int32(1)
L57:
	;
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(12))), 0, 2))))
	v169 = l1 + v168
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(22))), 0, 1))))
	if base.Ui32(v173+v163) <= base.Ui32(int32(8)) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v201 = int32(255)
	if v198&v201 == int32(base.Ui32(v199)>>(uint(v173)%32))&v197&v201 {
		v210 = int32(-1)
		goto L14
	} else {
		goto L62
	}
L59:
	;
	v177 = int32(-1)
	v180 = v177<<(uint(v163)%32) ^ v177
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v168)), 0, 1))))
	v197 = v180
	v198 = v180 & int32(base.Ui32(v170)>>(uint(v173)%32))
	v199 = v184
	goto L58
L60:
	;
	goto L61
L61:
	;
	v185 = int32(-1)
	v188 = v185<<(uint(v163)%32) ^ v185
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1, 1))))
	v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v168)), 0, 2))))
	v197 = v188
	v198 = v188 & int32(base.Ui32(v189<<(uint(int32(8))%32)|v170)>>(uint(v173)%32))
	v199 = v196
	goto L58
L62:
	;
	return int32(1)
L63:
	;
	if v248 == int32(0) {
		goto L6
	} else {
		goto L72
	}
L64:
	;
	goto L63
L65:
	;
	v229 = l1 + v217
	v230 = l2 + v217
	v231 = v223
	goto L66
L66:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	if v235 == v236 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v248 = v235 - v236
	goto L64
L68:
	;
	v238 = int32(1)
	v243 = v231 - v238
	if v243 != 0 {
		v229 = v229 + v238
		v230 = v230 + v238
		v231 = v243
		goto L66
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	goto L67
L71:
	;
	v248 = v224
	goto L64
L72:
	;
	return int32(1)
L73:
	;
	goto L5
}
