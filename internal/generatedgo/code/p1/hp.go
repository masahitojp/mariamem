package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_hp_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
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
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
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
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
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
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = v12
	v18 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(21))), 0, 1))))
	if v28 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	goto L3
L6:
	;
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16))), 0, 2))))
	v267 = v16 + int32(24)
	if base.Ui32(v267) < base.Ui32(v12+v11*int32(24)) {
		v16 = v267
		v18 = v257 + v264
		goto L4
	} else {
		goto L75
	}
L7:
	;
	return v253
L8:
	;
	v253 = int32(1)
	goto L7
L9:
	;
	v62 = int32(0)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(20))), 0, 1))))
	switch v65 - int32(1) {
	case 0:
		goto L23
	default:
		v196 = v62
		v198 = v59
		goto L20
	case 14:
		goto L22
	case 18:
		goto L21
	}
L10:
	;
	v59 = v18
	goto L9
L11:
	;
	goto L12
L12:
	;
	v32 = v18 + int32(1)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v35)), 0, 1))))
	v38 = v37 & v28
	v39 = int32(0)
	v40 = base.B2i32(v38 != v39)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v38 == v39 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v41&int32(255) != v40 {
		goto L8
	} else {
		goto L19
	}
L14:
	;
	if v41&int32(255) != v40 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(20))), 0, 1))))
	if v51 == int32(15) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v54 = v18 + int32(3)
	goto L18
L17:
	;
	v54 = v32
	goto L18
L18:
	;
	v257 = v54
	goto L6
L19:
	;
	v59 = v32
	goto L9
L20:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16))), 0, 2))))
	v208 = v196 + v207
	v209 = int32(0)
	if v208 == v209 {
		v233 = v209
		goto L66
	} else {
		goto L67
	}
L21:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(23))), 0, 1))))
	if v163 == int32(0) {
		v196 = v62
		v198 = v59
		goto L20
	} else {
		goto L60
	}
L22:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
	v112 = l1 + v111
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(22))), 0, 1))))
	if v115 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
	v71 = l1 + v70
	v73 = v16 + int32(16)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 2))))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 4)))
	if base.Ui32(v76) < base.Ui32(int32(2)) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v99, v71, v100, v59, v101)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L28
	} else {
		goto L37
	}
L25:
	;
	v99 = v75
	v100 = v74
	v101 = v74
	goto L24
L26:
	;
	goto L27
L27:
	;
	v80 = base.I32_div_u_s(v74, v76)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v59, v74+v59, v80)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 2))))
	if base.Ui32(v83) < base.Ui32(v87) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v89 = v83
	goto L32
L31:
	;
	v89 = v87
	goto L32
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v71, v87+v71, v80)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 2))))
	if base.Ui32(v93) < base.Ui32(v95) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v97 = v93
	goto L36
L35:
	;
	v97 = v95
	goto L36
L36:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v99 = v98
	v100 = v97
	v101 = v89
	goto L24
L37:
	;
	if v105 == int32(0) {
		v257 = v59
		goto L6
	} else {
		goto L38
	}
L38:
	;
	goto L8
L39:
	;
	v121 = int32(2)
	v122 = v59 + v121
	v123 = v112 + v115
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16))), 0, 2))))
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 88, 4)))
	if base.Ui32(v121) <= base.Ui32(v129) {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	v120 = v118
	goto L39
L41:
	;
	goto L42
L42:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
	v120 = v119
	goto L39
L43:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 108, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v157 = m.T0[v156].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v150, v123, v153, v122, v152)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L28
	} else {
		goto L58
	}
L44:
	;
	v133 = base.I32_div_u_s(v126, v129)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 104, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32) int32)(m, v128, v122, v122+v127, v133)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L28
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(v120) < base.Ui32(v126) {
		goto L55
	} else {
		goto L56
	}
L47:
	;
	if base.Ui32(v136) < base.Ui32(v127) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v139 = v136
	goto L50
L49:
	;
	v139 = v127
	goto L50
L50:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 104, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32, int32, int32) int32)(m, v128, v123, v120+v123, v133)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L28
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(v120) < base.Ui32(v143) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v146 = v120
	goto L54
L53:
	;
	v146 = v143
	goto L54
L54:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v150 = v147
	v152 = v139
	v153 = v146
	goto L43
L55:
	;
	v149 = v120
	goto L57
L56:
	;
	v149 = v126
	goto L57
L57:
	;
	v150 = v128
	v152 = v127
	v153 = v149
	goto L43
L58:
	;
	if v157 == int32(0) {
		v257 = v122
		goto L6
	} else {
		goto L59
	}
L59:
	;
	goto L8
L60:
	;
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(12))), 0, 2))))
	v169 = l1 + v168
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(22))), 0, 1))))
	if base.Ui32(int32(9)) <= base.Ui32(v173+v163) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 1, 1))))
	v181 = v177<<(uint(int32(8))%32) | v170
	goto L63
L62:
	;
	v181 = v170
	goto L63
L63:
	;
	v182 = int32(-1)
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v184 != (v182<<(uint(v163)%32)^v182)&int32(base.Ui32(v181)>>(uint(v173)%32))&int32(255) {
		v253 = int32(1)
		goto L7
	} else {
		goto L64
	}
L64:
	;
	v196 = v182
	v198 = v59 + int32(1)
	goto L20
L65:
	;
	if v233 == int32(0) {
		v257 = v198
		goto L6
	} else {
		goto L74
	}
L66:
	;
	goto L65
L67:
	;
	v214 = l1 + v203
	v215 = v198
	v216 = v208
	goto L68
L68:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	if v220 == v221 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v233 = v220 - v221
	goto L66
L70:
	;
	v223 = int32(1)
	v228 = v216 - v223
	if v228 != 0 {
		v214 = v214 + v223
		v215 = v215 + v223
		v216 = v228
		goto L68
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	goto L69
L73:
	;
	v233 = v209
	goto L66
L74:
	;
	goto L8
L75:
	;
	goto L5
}
func F_hp_rec_hashnr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v229 int32
	_ = v229
	var v243 int32
	_ = v243
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	base.Simd_p_fx328(m, v15)
	goto L1
L1:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v27 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v40 = v28
	goto L5
L3:
	;
	goto L4
L4:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	m.G0 = v15 + int32(32)
	return v243
L5:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 2))))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 21, 1))))
	if v48 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v229 = v40 + int32(24)
	if base.Ui32(v229) < base.Ui32(v28+v27*int32(24)) {
		v40 = v229
		goto L5
	} else {
		goto L47
	}
L8:
	;
	v64 = l1 + v46
	v65 = v64 + v47
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 1))))
	switch v66 - int32(1) {
	case 0:
		goto L14
	default:
		v137 = v65
		goto L11
	case 14:
		goto L13
	case 18:
		goto L12
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 1))))
	if v53&v48 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v58 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v57<<(uint(v58)%32) | v58 ^ v57
	goto L7
L11:
	;
	if base.Ui32(v137) <= base.Ui32(v64) {
		goto L7
	} else {
		goto L37
	}
L12:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 23, 1))))
	if v115 == int32(0) {
		v137 = v65
		goto L11
	} else {
		goto L36
	}
L13:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 22, 1))))
	if v89 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v70) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v73 = base.I32_div_u_s(v47, v70)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 104, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32, int32) int32)(m, v69, v64, v65, v73)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v83 = v47
	goto L17
L17:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 108, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 36, 4)))
	m.T0[v86].(func(*base.Module, int32, int32, int32, int32))(m, v15, v69, v64, v83)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L18
	} else {
		goto L23
	}
L18:
	;
	return int32(0)
L19:
	;
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 2))))
	if base.Ui32(v76) < base.Ui32(v80) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v82 = v76
	goto L22
L21:
	;
	v82 = v80
	goto L22
L22:
	;
	v83 = v82
	goto L17
L23:
	;
	goto L7
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v96) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v94 = v92
	goto L24
L26:
	;
	goto L27
L27:
	;
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
	v94 = v93
	goto L24
L28:
	;
	v99 = v64 + v89
	v101 = base.I32_div_u_s(v47, v96)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 104, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, int32, int32, int32) int32)(m, v95, v99, v94+v99, v101)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L18
	} else {
		goto L31
	}
L29:
	;
	v106 = v47
	goto L30
L30:
	;
	if base.Ui32(v94) < base.Ui32(v106) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v106 = v104
	goto L30
L32:
	;
	v110 = v94
	goto L34
L33:
	;
	v110 = v106
	goto L34
L34:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 108, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 36, 4)))
	m.T0[v112].(func(*base.Module, int32, int32, int32, int32))(m, v15, v95, v64+v89, v110)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L18
	} else {
		goto L35
	}
L35:
	;
	goto L7
L36:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v118 + int32(3)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v122*(v118+v123&int32(63)) + v123<<(uint(int32(8))%32) ^ v123
	v137 = v65 - int32(1)
	goto L11
L37:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if (v137-(l1+v46))&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v159 = v64 + int32(1)
	v160 = v146*(v141&int32(63)+v140) + v141<<(uint(int32(8))%32) ^ v141
	v161 = v140 + int32(3)
	goto L40
L39:
	;
	v159 = v64
	v160 = v141
	v161 = v140
	goto L40
L40:
	;
	if v46 != v137+(l1^int32(-1)) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v163 = v159
	v165 = v160
	v166 = v161
	goto L44
L42:
	;
	v204 = v160
	v205 = v161
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v205
	goto L7
L44:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(1))), 0, 1))))
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	v179 = int32(63)
	v183 = int32(8)
	v186 = v178*(v166+v165&v179) + v165<<(uint(v183)%32) ^ v165
	v196 = v177*(v166+v186&v179+int32(3)) + v186<<(uint(v183)%32) ^ v186
	v198 = v166 + int32(6)
	v200 = v163 + int32(2)
	if base.Ui32(v200) < base.Ui32(v137) {
		v163 = v200
		v165 = v196
		v166 = v198
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v204 = v196
	v205 = v198
	goto L43
L46:
	;
	goto L45
L47:
	;
	goto L6
}
