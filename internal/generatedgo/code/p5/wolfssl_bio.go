package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_MEMORY_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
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
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v235
L2:
	;
	v225 = int32(-1)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v225 <= v226 {
		goto L78
	} else {
		goto L79
	}
L3:
	;
	if v88 <= int32(0) {
		goto L2
	} else {
		goto L29
	}
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if base.Ui32(int32(1)) < base.Ui32((v26-int32(7))&int32(255)) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 276, 4)))
	if v11 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v15 = int32(0)
	v17 = m.T0[v11].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(10), v15, v15)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v21 = int32(0)
	if v21 < v17 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v24 = v17
	goto L11
L10:
	;
	v24 = v21
	goto L11
L11:
	;
	v88 = v24
	goto L3
L12:
	;
	switch v54&int32(255) - int32(3) {
	case 0:
		goto L23
	case 1:
		goto L22
	case 2:
		goto L21
	default:
		goto L2
	}
L13:
	;
	v54 = v26
	v55 = l0
	goto L12
L14:
	;
	goto L15
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v33 == int32(0) {
		v54 = v26
		v55 = l0
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v41 = v33
	goto L17
L17:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 1))))
	if base.Ui32((v43-int32(7))&int32(255)) <= base.Ui32(int32(1)) {
		v54 = v43
		v55 = v41
		goto L12
	} else {
		goto L19
	}
L18:
	;
	v54 = v43
	v55 = v41
	goto L12
L19:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	if v50 != 0 {
		v41 = v50
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	if v69 == int32(0) {
		goto L2
	} else {
		goto L25
	}
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 60, 4)))
	v88 = v66 - v67
	goto L3
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4)))
	if v62 == int32(0) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 316, 4)))
	v88 = v65
	goto L3
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4)))
	if v73 <= int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v88 = v73 - v72
	goto L3
L27:
	;
	if v72 < v73 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
	v88 = v77 + (v73 - v72)
	goto L3
L29:
	;
	v91 = int32(-1)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v92 == int32(0) {
		v235 = v91
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if v88 < l2 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v96 = v88
	goto L33
L32:
	;
	v96 = l2
	goto L33
L33:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v97-v98 < v96 {
		v235 = v91
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if v96 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	base.MemoryCopy(m, l1, v101+v98, v96)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v105 = v104 + v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v107 <= v105 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))))
	if v109&int32(2) != 0 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L40
L40:
	;
	if v105 < int32(100) {
		goto L53
	} else {
		goto L54
	}
L41:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v145
	return v96
L42:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v112
	goto L41
L43:
	;
	goto L44
L44:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	if base.Ui32(v115) < base.Ui32(int32(101)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v135 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v135
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = v135
	goto L41
L46:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	if v118 == int32(100) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if base.Ui32(v118) <= base.Ui32(int32(99)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = int32(100)
	goto L45
L49:
	;
	goto L50
L50:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v127 = F_wolfSSL_Realloc(m, v125, int32(136))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	if v127 == int32(0) {
		v235 = v91
		goto L1
	} else {
		goto L52
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 8))) = int64(584115552356)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v127
	goto L45
L53:
	;
	return v96
L54:
	;
	goto L55
L55:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))))
	if v151&int32(2) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	return v96
L57:
	;
	goto L58
L58:
	;
	v155 = v107 - v105
	if v155 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	base.MemoryCopy(m, v157, v157+v105, v155)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v162 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v162
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v165 = v164 - v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v167 == v162 {
		v235 = v91
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v170 = int32(100)
	if v165 <= v170 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = v212
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v215
	return v96
L64:
	;
	v173 = v170
	goto L66
L65:
	;
	v173 = v165
	goto L66
L66:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	if v173 == v174 {
		goto L63
	} else {
		goto L67
	}
L67:
	;
	if base.Ui32(v174) < base.Ui32(v173) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
	if base.Ui32(v177) < base.Ui32(v173) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v196 = int32(3)
	v199 = base.I32_div_u_s(v173+v196, v196)
	v201 = v199 << (uint(int32(2)) % 32)
	v202 = F_wolfSSL_Realloc(m, v195, v201)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L7
	} else {
		goto L76
	}
L71:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v180 = int32(3)
	v183 = base.I32_div_u_s(v173+v180, v180)
	v185 = v183 << (uint(int32(2)) % 32)
	v186 = F_wolfSSL_Realloc(m, v179, v185)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L7
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v173
	goto L63
L74:
	;
	if v186 == int32(0) {
		v235 = v91
		goto L1
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v186
	goto L73
L76:
	;
	if v202 == int32(0) {
		v235 = v91
		goto L1
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v202
	goto L63
L78:
	;
	v229 = v225
	goto L80
L79:
	;
	v229 = v226
	goto L80
L80:
	;
	v235 = v229
	goto L1
}
func F_wolfSSL_BIO_f_base64(m *base.Module) int32 {
	return int32(18534224)
}
func F_wolfSSL_BIO_get_ssl(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v3 = int32(0)
	if l0 == v3 {
		v14 = v3
	} else {
		if l1 == int32(0) {
			v14 = v3
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v8 != int32(3) {
				v14 = v3
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v11
				v14 = int32(1)
			}
		}
	}
	return v14
}
func F_wolfSSL_BIO_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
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
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int64
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 == v4 {
		v413 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v413
L2:
	;
	if l1 == int32(0) {
		v413 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 < int32(2) {
		v413 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v20 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v34 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	v33 = int32(-2)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v27 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(5), l1, l2, int32(0), int32(1))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v27 <= int32(0) {
		v413 = v27
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v33 = v27
	goto L5
L12:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	switch v43 - int32(4) {
	case 0:
		goto L21
	case 1:
		goto L20
	case 2:
		goto L22
	default:
		v397 = v33
		goto L16
	case 4:
		goto L19
	case 6:
		goto L18
	}
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 272, 4)))
	if v37 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v40 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v413 = v40
	goto L1
L16:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v403 == int32(0) {
		v413 = v397
		goto L1
	} else {
		goto L145
	}
L17:
	;
	v391 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v391)
	v397 = v391
	goto L16
L18:
	;
	v397 = int32(0)
	goto L16
L19:
	;
	v276 = int32(0)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v278 == v276 {
		v298 = v276
		goto L105
	} else {
		goto L106
	}
L20:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v174 == int32(0) {
		goto L17
	} else {
		goto L68
	}
L21:
	;
	if v34 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v46 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v413 = int32(-1)
	goto L1
L24:
	;
	goto L25
L25:
	;
	v50 = F_fgets(m, l1, l2, v46)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	if v50 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v397 = int32(-1)
	goto L16
L28:
	;
	goto L29
L29:
	;
	v55 = F_strlen(m, l1)
	mBase = m.M
	v397 = v55
	goto L16
L30:
	;
	if v75 == int32(0) {
		goto L17
	} else {
		goto L38
	}
L31:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v75 = v71 - v72
	goto L30
L32:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 276, 4)))
	if v58 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v62 = int32(0)
	v64 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(10), v62, v62)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v66 = int32(0)
	if v66 < v64 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v69 = v64
	goto L37
L36:
	;
	v69 = v66
	goto L37
L37:
	;
	v75 = v69
	goto L30
L38:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v78 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v130 <= int32(0) {
		goto L53
	} else {
		goto L54
	}
L40:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v91 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 276, 4)))
	if v81 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v88 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(3), int32(0), v12+int32(12))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L9
	} else {
		goto L43
	}
L43:
	;
	v130 = v88
	goto L39
L44:
	;
	v95 = v91
	v96 = l0
	goto L47
L45:
	;
	v110 = l0
	goto L46
L46:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 60, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v115 + v116
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 48, 4)))
	v130 = v119 - v115
	goto L39
L47:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 80, 1))))
	if v101 == int32(4) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v110 = v104
	goto L46
L49:
	;
	v104 = v95
	goto L51
L50:
	;
	v104 = v96
	goto L51
L51:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
	if v105 != 0 {
		v95 = v105
		v96 = v104
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	v397 = int32(-1)
	goto L16
L54:
	;
	goto L55
L55:
	;
	if v75 <= int32(0) {
		v161 = v75
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v166 = l2 - int32(1)
	if v161 < v166 {
		goto L64
	} else {
		goto L65
	}
L57:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v141 = int32(0)
	goto L58
L58:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v136)), 0, 1))))
	if v148 != int32(10) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v161 = v141 + int32(1)
	goto L56
L60:
	;
	v152 = v141 + int32(1)
	if v75 != v152 {
		v141 = v152
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	v161 = v75
	goto L56
L64:
	;
	v168 = v161
	goto L66
L65:
	;
	v168 = v166
	goto L66
L66:
	;
	v170 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v168)), 0, 1))) = uint8(v170)
	v172 = F_wolfSSL_BIO_MEMORY_read(m, l0, l1, v168)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	v397 = v172
	goto L16
L68:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 60, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 56, 4)))
	if v178 <= int32(0) {
		v183 = v178
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v184 = v183 - v177
	if v184 <= int32(0) {
		goto L17
	} else {
		goto L72
	}
L70:
	;
	if v177 < v178 {
		v183 = v178
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 48, 4)))
	v183 = v182
	goto L69
L72:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 24, 4)))
	v193 = int32(0)
	goto L74
L73:
	;
	v210 = int32(0)
	v212 = l2 - int32(1)
	if v209 < v212 {
		goto L80
	} else {
		goto L81
	}
L74:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+(v187+v177))), 0, 1))))
	if v200 != int32(10) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v209 = v193 + int32(1)
	goto L73
L76:
	;
	v204 = v193 + int32(1)
	if v184 != v204 {
		v193 = v204
		goto L74
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	v209 = v184
	goto L73
L80:
	;
	v214 = v209
	goto L82
L81:
	;
	v214 = v212
	goto L82
L82:
	;
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v214)), 0, 1))) = uint8(v216)
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v218 == int32(4) {
		v397 = v210
		goto L16
	} else {
		goto L83
	}
L83:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v221 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v397 = int32(-2)
	goto L16
L85:
	;
	goto L86
L86:
	;
	if v212 == int32(0) {
		v397 = v210
		goto L16
	} else {
		goto L87
	}
L87:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 60, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 56, 4)))
	if v228 <= int32(0) {
		v233 = v228
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v234 = v233 - v227
	if v234 < int32(0) {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	if v227 < v228 {
		v233 = v228
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 48, 4)))
	v233 = v232
	goto L88
L91:
	;
	v397 = int32(-1)
	goto L16
L92:
	;
	goto L93
L93:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 24, 4)))
	if v214 < v234 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v240 = v214
	goto L96
L95:
	;
	v240 = v234
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 60, 4))) = v240 + v227
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 88, 8))) = v244 + base.I64_extend_i32_u(v240)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 60, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 48, 4)))
	if v249 != v250 {
		v261 = v248
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 60, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 56, 4)))
	if v262 == v263 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 60, 4))) = int32(0)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 56, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 48, 4)))
	if v255 != v256 {
		v261 = v254
		goto L97
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 56, 4))) = int32(0)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v261 = v260
	goto L97
L100:
	;
	v265 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 60, 4))) = v265
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 56, 4))) = v265
	goto L102
L101:
	;
	goto L102
L102:
	;
	if v240 <= int32(0) {
		v397 = v240
		goto L16
	} else {
		goto L103
	}
L103:
	;
	if v240 == int32(0) {
		v397 = v240
		goto L16
	} else {
		goto L104
	}
L104:
	;
	base.MemoryCopy(m, l1, v227+v238, v240)
	v397 = v240
	goto L16
L105:
	;
	if v298 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 560, 4)))
	if v284 != 0 {
		v298 = int32(8796631)
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 552, 4)))
	v288 = v286 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v288) {
		v298 = int32(0)
		goto L105
	} else {
		goto L108
	}
L108:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
	v298 = v295
	goto L105
L109:
	;
	if base.Ui32(l2) < base.Ui32(v348) {
		v397 = v276
		goto L16
	} else {
		goto L133
	}
L110:
	;
	v348 = int32(0)
	goto L109
L111:
	;
	goto L112
L112:
	;
	v303 = int32(20)
	v305 = F_strcmp(m, v298, int32(8800273))
	mBase = m.M
	if v305 == int32(0) {
		v346 = v303
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v348 = v346
	goto L109
L114:
	;
	v309 = F_strcmp(m, v298, int32(8819077))
	mBase = m.M
	if v309 == int32(0) {
		v346 = v303
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v313 = F_strcmp(m, v298, int32(8812339))
	mBase = m.M
	if v313 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v348 = int32(32)
	goto L109
L117:
	;
	goto L118
L118:
	;
	v318 = F_strcmp(m, v298, int32(8813334))
	mBase = m.M
	if v318 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v348 = int32(16)
	goto L109
L120:
	;
	goto L121
L121:
	;
	v322 = int32(28)
	v324 = F_strcmp(m, v298, int32(8814951))
	mBase = m.M
	if v324 == int32(0) {
		v346 = v322
		goto L113
	} else {
		goto L122
	}
L122:
	;
	v328 = F_strcmp(m, v298, int32(8814540))
	mBase = m.M
	if v328 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v348 = int32(48)
	goto L109
L124:
	;
	goto L125
L125:
	;
	v333 = F_strcmp(m, v298, int32(8817854))
	mBase = m.M
	if v333 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v348 = int32(64)
	goto L109
L127:
	;
	goto L128
L128:
	;
	v338 = F_strcmp(m, v298, int32(8814979))
	mBase = m.M
	if v338 == int32(0) {
		v346 = v322
		goto L113
	} else {
		goto L129
	}
L129:
	;
	v344 = F_strcmp(m, v298, int32(8812438))
	mBase = m.M
	if v344 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v345 = int32(0)
	goto L132
L131:
	;
	v345 = int32(32)
	goto L132
L132:
	;
	v346 = v345
	goto L113
L133:
	;
	v350 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v350
	if v278 == v350 {
		v374 = v350
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v382 == int32(1) {
		goto L142
	} else {
		goto L143
	}
L135:
	;
	v375 = F_EvpMd2MacType(m, v374)
	mBase = m.M
	if base.B2i32(base.Ui32(int32(18)) <= base.Ui32(v375))&base.B2i32(v375 != int32(20)) != 0 {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 560, 4)))
	if v361 != 0 {
		v374 = int32(8796631)
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 552, 4)))
	v365 = v363 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v365) {
		v374 = int32(0)
		goto L135
	} else {
		goto L138
	}
L138:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
	v374 = v372
	goto L135
L139:
	;
	v382 = v350
	goto L141
L140:
	;
	v381 = F_wolfSSL_EVP_DigestFinal_Common(m, v278, l1, v12+int32(8), v375)
	mBase = m.M
	v382 = v381
	goto L141
L141:
	;
	goto L134
L142:
	;
	v386 = v383
	goto L144
L143:
	;
	v386 = v382
	goto L144
L144:
	;
	v397 = v386
	goto L16
L145:
	;
	v408 = m.T0[v403].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(133), l1, l2, int32(0), v397)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L9
	} else {
		goto L146
	}
L146:
	;
	v413 = v408
	goto L1
}
func F_wolfSSL_BIO_meth_set_gets(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_BIO_new_fp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v5 = F_wolfSSL_BIO_new(m, int32(18532764))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			if l0 == int32(0) {
				v25 = F_wolfSSL_BIO_free(m, v5)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 1))))
				if v11 != int32(6) {
					v25 = F_wolfSSL_BIO_free(m, v5)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4))) = l0
					v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 81, 1))))
					v22 = v15&int32(253) | l1<<(uint(int32(1))%32)&int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 81, 1))) = uint8(v22)
					return v5
				}
			}
		} else {
			return int32(0)
		}
	}
}
func F_wolfSSL_BIO_next(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		return v6
	}
}
func F_wolfSSL_BIO_reset(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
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
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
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
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	v5 = int32(-1)
	if l0 == int32(0) {
		v174 = v5
		return v174
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v8 == int32(0) {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			switch v23 - int32(4) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))))
				if v41&int32(2) != 0 {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v44
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v51 != 0 {
						F_wolfSSL_Free(m, v51)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							v54 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v54
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v54
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v59 == v54 {
								v174 = int32(1)
								return v174
							} else {
								v62 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v62
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v62
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v62
								return int32(1)
							}
						}
					} else {
						v54 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v54
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v54
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v59 == v54 {
							v174 = int32(1)
							return v174
						} else {
							v62 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v62
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v62
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v62
							return int32(1)
						}
					}
				}
			case 1:
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
				return int32(1)
			case 2:
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v29 = int32(0)
				v31 = F_fseek(m, v28, v29, v29)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v33 = int32(-1)
					} else {
						v33 = int32(1)
					}
					return v33
				}
			default:
				v174 = v5
				return v174
			case 4:
				v72 = int32(1)
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if v73 == int32(0) {
					v174 = v72
					return v174
				} else {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 560, 4)))
					if v78 != 0 {
						v91 = int32(8796631)
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 552, 4)))
						v82 = v80 - int32(3)
						if base.Ui32(int32(14)) < base.Ui32(v82) {
							v91 = int32(0)
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
							v91 = v89
						}
					}
					v92 = F_wolfSSL_EVP_MD_CTX_cleanup(m, v73)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v95 = int32(0)
						base.MemoryFill(m, v94, v95, int32(568))
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v98 == v95 {
						} else {
							v102 = int32(0)
							base.MemoryFill(m, v98, v102, int32(568))
							v105 = F_EvpMd2MacType(m, v91)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 552, 4))) = v105
							if v91 == v102 {
								base.MemoryFill(m, v98, int32(0), int32(424))
							} else {
								v114 = F_strcmp(m, v91, int32(8800273))
								mBase = m.M
								if v114 != 0 {
									v116 = F_strcmp(m, v91, int32(8819077))
									mBase = m.M
									if v116 != 0 {
										v121 = F_strcmp(m, v91, int32(8812339))
										mBase = m.M
										if v121 == int32(0) {
											v124 = F_wc_InitSha256(m, v98)
											mBase = m.M
										} else {
											v128 = F_strcmp(m, v91, int32(8814951))
											mBase = m.M
											if v128 == int32(0) {
												v131 = F_wc_InitSha224(m, v98)
												mBase = m.M
											} else {
												v135 = F_strcmp(m, v91, int32(8814540))
												mBase = m.M
												if v135 == int32(0) {
													v138 = F_wc_InitSha384(m, v98)
													mBase = m.M
												} else {
													v142 = F_strcmp(m, v91, int32(8814979))
													mBase = m.M
													if v142 == int32(0) {
														v145 = F_wc_InitSha512_2(m, v98)
														mBase = m.M
													} else {
														v149 = F_strcmp(m, v91, int32(8812438))
														mBase = m.M
														if v149 == int32(0) {
															v152 = F_wc_InitSha512_3(m, v98)
															mBase = m.M
														} else {
															v156 = F_strcmp(m, v91, int32(8817854))
															mBase = m.M
															if v156 == int32(0) {
																v159 = F_wc_InitSha512_1(m, v98)
																mBase = m.M
															} else {
																v163 = F_strcmp(m, v91, int32(8813334))
																mBase = m.M
																if v163 == int32(0) {
																	v166 = F_wc_InitMd5(m, v98)
																	mBase = m.M
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 552, 4))) = int32(0)
																}
															}
														}
													}
												}
											}
										}
									} else {
										v117 = F_wc_InitSha(m, v98)
										mBase = m.M
									}
								} else {
									v117 = F_wc_InitSha(m, v98)
									mBase = m.M
								}
							}
						}
						v174 = v72
						return v174
					}
				}
			}
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 276, 4)))
			if v11 == int32(0) {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
				switch v23 - int32(4) {
				case 0:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))))
					if v41&int32(2) != 0 {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v44
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v44
						return int32(1)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v51 != 0 {
							F_wolfSSL_Free(m, v51)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								v54 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v54
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v54
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v59 == v54 {
									v174 = int32(1)
									return v174
								} else {
									v62 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v62
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v62
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v62
									return int32(1)
								}
							}
						} else {
							v54 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v54
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v54
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v59 == v54 {
								v174 = int32(1)
								return v174
							} else {
								v62 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v62
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v62
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v62
								return int32(1)
							}
						}
					}
				case 1:
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
					return int32(1)
				case 2:
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v29 = int32(0)
					v31 = F_fseek(m, v28, v29, v29)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						if v31 != 0 {
							v33 = int32(-1)
						} else {
							v33 = int32(1)
						}
						return v33
					}
				default:
					v174 = v5
					return v174
				case 4:
					v72 = int32(1)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v73 == int32(0) {
						v174 = v72
						return v174
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 560, 4)))
						if v78 != 0 {
							v91 = int32(8796631)
						} else {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 552, 4)))
							v82 = v80 - int32(3)
							if base.Ui32(int32(14)) < base.Ui32(v82) {
								v91 = int32(0)
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
								v91 = v89
							}
						}
						v92 = F_wolfSSL_EVP_MD_CTX_cleanup(m, v73)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v95 = int32(0)
							base.MemoryFill(m, v94, v95, int32(568))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v98 == v95 {
							} else {
								v102 = int32(0)
								base.MemoryFill(m, v98, v102, int32(568))
								v105 = F_EvpMd2MacType(m, v91)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 552, 4))) = v105
								if v91 == v102 {
									base.MemoryFill(m, v98, int32(0), int32(424))
								} else {
									v114 = F_strcmp(m, v91, int32(8800273))
									mBase = m.M
									if v114 != 0 {
										v116 = F_strcmp(m, v91, int32(8819077))
										mBase = m.M
										if v116 != 0 {
											v121 = F_strcmp(m, v91, int32(8812339))
											mBase = m.M
											if v121 == int32(0) {
												v124 = F_wc_InitSha256(m, v98)
												mBase = m.M
											} else {
												v128 = F_strcmp(m, v91, int32(8814951))
												mBase = m.M
												if v128 == int32(0) {
													v131 = F_wc_InitSha224(m, v98)
													mBase = m.M
												} else {
													v135 = F_strcmp(m, v91, int32(8814540))
													mBase = m.M
													if v135 == int32(0) {
														v138 = F_wc_InitSha384(m, v98)
														mBase = m.M
													} else {
														v142 = F_strcmp(m, v91, int32(8814979))
														mBase = m.M
														if v142 == int32(0) {
															v145 = F_wc_InitSha512_2(m, v98)
															mBase = m.M
														} else {
															v149 = F_strcmp(m, v91, int32(8812438))
															mBase = m.M
															if v149 == int32(0) {
																v152 = F_wc_InitSha512_3(m, v98)
																mBase = m.M
															} else {
																v156 = F_strcmp(m, v91, int32(8817854))
																mBase = m.M
																if v156 == int32(0) {
																	v159 = F_wc_InitSha512_1(m, v98)
																	mBase = m.M
																} else {
																	v163 = F_strcmp(m, v91, int32(8813334))
																	mBase = m.M
																	if v163 == int32(0) {
																		v166 = F_wc_InitMd5(m, v98)
																		mBase = m.M
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 552, 4))) = int32(0)
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v117 = F_wc_InitSha(m, v98)
											mBase = m.M
										}
									} else {
										v117 = F_wc_InitSha(m, v98)
										mBase = m.M
									}
								}
							}
							v174 = v72
							return v174
						}
					}
				}
			} else {
				v15 = int32(0)
				v17 = m.T0[v11].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(1), v15, v15)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					return v17
				}
			}
		}
	}
}
func F_wolfSSL_BIO_set_conn_port(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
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
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	v3 = int32(0)
	if l0 == v3 {
		v82 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v82
L2:
	;
	if l1 == int32(0) {
		v82 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = l1
	goto L5
L4:
	;
	if v68 <= int32(0) {
		v82 = v3
		goto L1
	} else {
		goto L22
	}
L5:
	;
	v17 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v21 = v12 + int32(1)
	v23 = v17 & int32(255)
	if v23 == int32(32) {
		v12 = v21
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v28 = int32(1)
	switch v23 - int32(43) {
	case 0:
		v34 = v28
		goto L10
	default:
		goto L12
	case 2:
		goto L11
	}
L7:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v17-int32(14)) {
		v12 = v21
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v39 = int32(0)
	v41 = v37 - int32(48)
	if base.Ui32(v41) <= base.Ui32(int32(9)) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v36 = v21
	v37 = v35
	v38 = v34
	goto L9
L11:
	;
	v34 = int32(0)
	goto L10
L12:
	;
	v36 = v21 - int32(1)
	v37 = v17
	v38 = v28
	goto L9
L13:
	;
	v46 = v36 + int32(1)
	v47 = v41
	v48 = v39
	goto L16
L14:
	;
	v63 = v39
	goto L15
L15:
	;
	if v38 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v51 = int32(10)
	v53 = v48*v51 - v47
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v58 = v54 - int32(48)
	if base.Ui32(v58) < base.Ui32(v51) {
		v46 = v46 + int32(1)
		v47 = v58
		v48 = v53
		goto L16
	} else {
		goto L18
	}
L17:
	;
	v63 = v53
	goto L15
L18:
	;
	goto L17
L19:
	;
	v68 = int32(0) - v63
	goto L21
L20:
	;
	v68 = v63
	goto L21
L21:
	;
	goto L4
L22:
	;
	v71 = l0
	goto L23
L23:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 80, 1))))
	if v74 != int32(2) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 36, 2))) = uint16(v68)
	v82 = int32(1)
	goto L1
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
	if v77 != 0 {
		v71 = v77
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v82 = v3
	goto L1
}
func F_wolfSSL_BIO_up_ref(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = int32(1)
		v10 = base.AtomicRmwAdd32(m, l0+int32(104), int32(0), v8)
		return v8
	}
}
func F_wolfSSL_BIO_vprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
	v12 = int32(-1)
	if l0 == int32(0) {
		v52 = v12
		m.G0 = v9 + int32(16)
		return v52
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		switch v15 - int32(3) {
		case 0, 1:
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v25
			v27 = int32(0)
			v29 = F_vsnprintf(m, v27, v27, l1, v25)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 < int32(0) {
					v52 = v12
					m.G0 = v9 + int32(16)
					return v52
				} else {
					v34 = v29 + int32(1)
					v35 = F_wolfSSL_Malloc(m, v34)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						if v35 == int32(0) {
							v52 = v12
							m.G0 = v9 + int32(16)
							return v52
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							v40 = F_vsnprintf(m, v35, v34, l1, v39)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								if v40 < int32(0) {
									v47 = int32(-1)
									F_wolfSSL_Free(m, v35)
									mBase = m.M
									v49 = m.ExcPending
									if v49 != 0 {
										return int32(0)
									} else {
										v52 = v47
										m.G0 = v9 + int32(16)
										return v52
									}
								} else {
									v45 = F_wolfSSL_BIO_write(m, l0, v35, v40)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										v47 = v45
										F_wolfSSL_Free(m, v35)
										mBase = m.M
										v49 = m.ExcPending
										if v49 != 0 {
											return int32(0)
										} else {
											v52 = v47
											m.G0 = v9 + int32(16)
											return v52
										}
									}
								}
							}
						}
					}
				}
			}
		default:
			v52 = v12
			m.G0 = v9 + int32(16)
			return v52
		case 3:
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v18 == int32(0) {
				v52 = v12
				m.G0 = v9 + int32(16)
				return v52
			} else {
				v21 = F_vfprintf(m, v18, l1, l2)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v52 = v21
					m.G0 = v9 + int32(16)
					return v52
				}
			}
		}
	}
}
