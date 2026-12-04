package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14partition_info16init_column_partEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(24))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v74 = int32(1)
			return v74
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(0)
			v20, v20__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v12, int32(0), v20, v20__h)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v25 = F_alloc_root(m, v23, int32(8))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v25 == int32(0) {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(0)
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(18586424)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v25
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v46
					v48 = int32(1)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v49 + v48
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
					if v54 != 0 {
						v58 = v54 * int32(20)
					} else {
						v58 = int32(640)
					}
					v59 = F_alloc_root(m, v53, v58)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						if v59 == int32(0) {
							v74 = v48
						} else {
							if v58 != 0 {
								base.MemoryFill(m, v59, int32(0), v58)
							} else {
							}
							v66 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v66
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v66
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v12
							v74 = int32(0)
						}
						return v74
					}
				}
			}
		}
	}
}
func F__ZN14partition_info17set_key_algorithmEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	switch v3 - int32(4) {
	case 0:
		goto L2
	case 1:
		goto L4
	case 2:
		goto L5
	case 3:
		goto L6
	default:
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v235
	return base.B2i32(v235 == int32(7))
L2:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v198 = int32(8815367)
	v199 = int32(0)
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	if v202 == v199 {
		v225 = v198
		v227 = v199
		goto L73
	} else {
		goto L74
	}
L3:
	;
	v235 = int32(7)
	goto L1
L4:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v157 = int32(8817688)
	v158 = int32(0)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if v161 == v158 {
		v184 = v157
		v186 = v158
		goto L60
	} else {
		goto L61
	}
L5:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v83 = int32(8819675)
	v84 = int32(0)
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v87 == v84 {
		v110 = v83
		v112 = v84
		goto L34
	} else {
		goto L35
	}
L6:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = int32(8819553)
	v9 = int32(0)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if v12 == v9 {
		v35 = v8
		v37 = v9
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v39-v41 == int32(0) {
		v235 = int32(1)
		goto L1
	} else {
		goto L19
	}
L8:
	;
	v39 = F_tolower(m, v37)
	mBase = m.M
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v41 = F_tolower(m, v40)
	mBase = m.M
	goto L7
L9:
	;
	v17 = v7 + int32(1)
	v18 = v8
	v19 = v12
	goto L10
L10:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v22 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v35 = v30
	v37 = v9
	goto L8
L12:
	;
	v35 = v18
	v37 = v19
	goto L8
L13:
	;
	goto L14
L14:
	;
	if v19 == v22 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v29 = int32(1)
	v30 = v18 + v29
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v31 != 0 {
		v17 = v17 + v29
		v18 = v30
		v19 = v31
		goto L10
	} else {
		goto L18
	}
L16:
	;
	v26 = F_tolower(m, v19)
	mBase = m.M
	v27 = F_tolower(m, v22)
	mBase = m.M
	if v26 == v27 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v35 = v18
	v37 = v19
	goto L8
L18:
	;
	goto L11
L19:
	;
	v45 = int32(8813449)
	v46 = int32(0)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if v49 == v46 {
		v72 = v45
		v74 = v46
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v76-v78 != 0 {
		goto L3
	} else {
		goto L32
	}
L21:
	;
	v76 = F_tolower(m, v74)
	mBase = m.M
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	v78 = F_tolower(m, v77)
	mBase = m.M
	goto L20
L22:
	;
	v54 = v7 + int32(1)
	v55 = v45
	v56 = v49
	goto L23
L23:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v59 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v72 = v67
	v74 = v46
	goto L21
L25:
	;
	v72 = v55
	v74 = v56
	goto L21
L26:
	;
	goto L27
L27:
	;
	if v56 == v59 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v66 = int32(1)
	v67 = v55 + v66
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v68 != 0 {
		v54 = v54 + v66
		v55 = v67
		v56 = v68
		goto L23
	} else {
		goto L31
	}
L29:
	;
	v63 = F_tolower(m, v56)
	mBase = m.M
	v64 = F_tolower(m, v59)
	mBase = m.M
	if v63 == v64 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v72 = v55
	v74 = v56
	goto L21
L31:
	;
	goto L24
L32:
	;
	v235 = int32(2)
	goto L1
L33:
	;
	if v114-v116 == int32(0) {
		v235 = int32(3)
		goto L1
	} else {
		goto L45
	}
L34:
	;
	v114 = F_tolower(m, v112)
	mBase = m.M
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	v116 = F_tolower(m, v115)
	mBase = m.M
	goto L33
L35:
	;
	v92 = v82 + int32(1)
	v93 = v83
	v94 = v87
	goto L36
L36:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v97 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v110 = v105
	v112 = v84
	goto L34
L38:
	;
	v110 = v93
	v112 = v94
	goto L34
L39:
	;
	goto L40
L40:
	;
	if v94 == v97 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v104 = int32(1)
	v105 = v93 + v104
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v106 != 0 {
		v92 = v92 + v104
		v93 = v105
		v94 = v106
		goto L36
	} else {
		goto L44
	}
L42:
	;
	v101 = F_tolower(m, v94)
	mBase = m.M
	v102 = F_tolower(m, v97)
	mBase = m.M
	if v101 == v102 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v110 = v93
	v112 = v94
	goto L34
L44:
	;
	goto L37
L45:
	;
	v120 = int32(8796636)
	v121 = int32(0)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v124 == v121 {
		v147 = v120
		v149 = v121
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v151-v153 != 0 {
		goto L3
	} else {
		goto L58
	}
L47:
	;
	v151 = F_tolower(m, v149)
	mBase = m.M
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v153 = F_tolower(m, v152)
	mBase = m.M
	goto L46
L48:
	;
	v129 = v82 + int32(1)
	v130 = v120
	v131 = v124
	goto L49
L49:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v134 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v147 = v142
	v149 = v121
	goto L47
L51:
	;
	v147 = v130
	v149 = v131
	goto L47
L52:
	;
	goto L53
L53:
	;
	if v131 == v134 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v141 = int32(1)
	v142 = v130 + v141
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	if v143 != 0 {
		v129 = v129 + v141
		v130 = v142
		v131 = v143
		goto L49
	} else {
		goto L57
	}
L55:
	;
	v138 = F_tolower(m, v131)
	mBase = m.M
	v139 = F_tolower(m, v134)
	mBase = m.M
	if v138 == v139 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v147 = v130
	v149 = v131
	goto L47
L57:
	;
	goto L50
L58:
	;
	v235 = int32(4)
	goto L1
L59:
	;
	if v188-v190 != 0 {
		goto L3
	} else {
		goto L71
	}
L60:
	;
	v188 = F_tolower(m, v186)
	mBase = m.M
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	v190 = F_tolower(m, v189)
	mBase = m.M
	goto L59
L61:
	;
	v166 = v156 + int32(1)
	v167 = v157
	v168 = v161
	goto L62
L62:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	if v171 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v184 = v179
	v186 = v158
	goto L60
L64:
	;
	v184 = v167
	v186 = v168
	goto L60
L65:
	;
	goto L66
L66:
	;
	if v168 == v171 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v178 = int32(1)
	v179 = v167 + v178
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	if v180 != 0 {
		v166 = v166 + v178
		v167 = v179
		v168 = v180
		goto L62
	} else {
		goto L70
	}
L68:
	;
	v175 = F_tolower(m, v168)
	mBase = m.M
	v176 = F_tolower(m, v171)
	mBase = m.M
	if v175 == v176 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v184 = v167
	v186 = v168
	goto L60
L70:
	;
	goto L63
L71:
	;
	v235 = int32(5)
	goto L1
L72:
	;
	if v229-v231 != 0 {
		goto L84
	} else {
		goto L85
	}
L73:
	;
	v229 = F_tolower(m, v227)
	mBase = m.M
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	v231 = F_tolower(m, v230)
	mBase = m.M
	goto L72
L74:
	;
	v207 = v197 + int32(1)
	v208 = v198
	v209 = v202
	goto L75
L75:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	if v212 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v225 = v220
	v227 = v199
	goto L73
L77:
	;
	v225 = v208
	v227 = v209
	goto L73
L78:
	;
	goto L79
L79:
	;
	if v209 == v212 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v219 = int32(1)
	v220 = v208 + v219
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v221 != 0 {
		v207 = v207 + v219
		v208 = v220
		v209 = v221
		goto L75
	} else {
		goto L83
	}
L81:
	;
	v216 = F_tolower(m, v209)
	mBase = m.M
	v217 = F_tolower(m, v212)
	mBase = m.M
	if v216 == v217 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v225 = v208
	v227 = v209
	goto L73
L83:
	;
	goto L76
L84:
	;
	v233 = int32(7)
	goto L86
L85:
	;
	v233 = int32(6)
	goto L86
L86:
	;
	v235 = v233
	goto L1
}
func F__ZN14partition_info17vers_set_intervalEP3THDP4Item13interval_typeS3_bPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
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
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v181 int64
	_ = v181
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	v6 = l5
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = l2
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4))) = l3
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 1))) = uint8(v6)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 1))))
	if v20&int32(4) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(96)
	return v216
L2:
	;
	v216 = int32(1)
	goto L1
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, v12+int32(92))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v33 = int32(1)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 696, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, l2, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L6
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	if v29 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	if v37 != 0 {
		v216 = v33
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v43 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v39, l3, v40+int32(8))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L13
	}
L11:
	;
	if l4 != 0 {
		goto L25
	} else {
		goto L26
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(8762562)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l6
	F_my_error(m, int32(4127), int32(0), v12)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L23
	}
L13:
	;
	if v43 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 1))))
	if v46 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 8)))
	if v47 != int64(0) {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	if v50 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	if v51 != 0 {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	if v52 != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	if v53 != 0 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 8)))
	if v54 != int64(0) {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 8)))
	if v57 != int64(0) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	goto L12
L23:
	;
	v216 = v33
	goto L1
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8732358)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l6
	F_my_error(m, int32(4127), int32(0), v12+int32(16))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L6
	} else {
		goto L64
	}
L25:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 68, 1))))
	if v68&int32(4) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2524, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	m.T0[v172].(func(*base.Module, int32, int32, int32))(m, v167, v12+int32(52), v170)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L6
	} else {
		goto L57
	}
L28:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 44, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, l4, l1, v12+int32(88))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 696, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int32) int32)(m, l4, int32(1))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L33
	}
L31:
	;
	if v77 != 0 {
		v216 = v33
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	if v82 != 0 {
		v216 = v33
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 92, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v84)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 52, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	if base.Ui32(int32(5)) < base.Ui32(v91) {
		goto L24
	} else {
		goto L37
	}
L37:
	;
	v96 = int32(1) << (uint(v91) % 32)
	if v96&int32(22) == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v151 = int32(0)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	if v152 != 0 {
		v216 = v151
		goto L1
	} else {
		goto L54
	}
L39:
	;
	if v96&int32(33) == int32(0) {
		goto L24
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	if v131 == int32(0) {
		goto L24
	} else {
		goto L50
	}
L42:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v107&int32(4) != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 332, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int32) int32)(m, v111, l1, v12+int32(52), v110|int32(25165824))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L6
	} else {
		goto L47
	}
L44:
	;
	v110 = int32(64)
	goto L46
L45:
	;
	v110 = int32(32)
	goto L46
L46:
	;
	goto L43
L47:
	;
	v124 = F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj(m, l1, v12+int32(52), v12+int32(48))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L6
	} else {
		goto L48
	}
L48:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v124
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	if v128 == int32(0) {
		goto L38
	} else {
		goto L49
	}
L49:
	;
	goto L24
L50:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 132, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32) int64)(m, v134)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L6
	} else {
		goto L51
	}
L51:
	;
	if base.Ui64(int64(2147483647)) < base.Ui64(v137) {
		goto L24
	} else {
		goto L52
	}
L52:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 132, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32) int64)(m, v141)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L6
	} else {
		goto L53
	}
L53:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = uint32(v144)
	goto L38
L54:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v155 <= v153 {
		v216 = v151
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = l6
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(4164), v159, v12+int32(32))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L6
	} else {
		goto L56
	}
L56:
	;
	v216 = v151
	goto L1
L57:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 32, 8)))
	if v176 != int64(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v193 = F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj(m, l1, v12+int32(52), v12+int32(48))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L6
	} else {
		goto L62
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = int32(0)
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 24, 8)))
	if v181 != int64(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4))) = int32(0)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 20, 4)))
	if v186 != 0 {
		goto L58
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = int32(0)
	goto L58
L62:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v193
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	if v197 != 0 {
		goto L24
	} else {
		goto L63
	}
L63:
	;
	v216 = int32(0)
	goto L1
L64:
	;
	goto L2
}
func F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v233 int64
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v254 int64
	_ = v254
	var v255 int64
	_ = v255
	var v256 int64
	_ = v256
	var v262 int32
	_ = v262
	var v263 int64
	_ = v263
	var v264 int64
	_ = v264
	var v277 int32
	_ = v277
	v8 = int32(1)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))))
	if v9 == v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v277 = v8
	goto L3
L3:
	;
	return v277
L4:
	;
	v126 = l0 + int32(192)
	v128 = l0 + int32(168)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
	v143 = int32(63)
	v145 = int32(6)
	v146 = int32(base.Ui32(v142+v143) >> (uint(v145) % 32))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	v151 = int32(base.Ui32(v147+v143) >> (uint(v145) % 32))
	v153 = v151 - int32(1)
	if base.Ui32(v146) < base.Ui32(v153) {
		goto L50
	} else {
		goto L51
	}
L5:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v99 == int32(0) {
		goto L4
	} else {
		goto L44
	}
L6:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v14 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 727, 1))))
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v24 = v8
	goto L10
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 432, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(36))), 0, 4)))
	v24 = v23
	goto L10
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 4)))
	v26 = m.T0[v25].(func(*base.Module) int32)(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v26&int32(8) != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v33 = int32(0)
	F_my_error(m, int32(1747), v33, v33)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v39 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	return int32(1)
L17:
	;
	return int32(1)
L18:
	;
	goto L19
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v50 = int32(base.Ui32(v44+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v50 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryFill(m, v51, int32(0), v50)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v55 = l1
	v60 = v39
	goto L23
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v63 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L4
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v93 = F__ZN14partition_info19add_named_partitionEPKcm(m, l0, v89, v92)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L11
	} else {
		goto L39
	}
L26:
	;
	v89 = int32(8953159)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 1))))
	if v68 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v67)), 0, 1))))
	if v72 == int32(0) {
		v89 = v63
		goto L25
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v76 = v62 + int32(4)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	if base.Ui32(v77) <= base.Ui32(v67) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L31
L33:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v89 = v88
	goto L25
L34:
	;
	v81 = F__ZN13Binary_string11realloc_rawEm(m, v76, v67+int32(1))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L11
	} else {
		goto L37
	}
L35:
	;
	v84 = v63
	goto L36
L36:
	;
	v86 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v67)), 0, 1))) = uint8(v86)
	goto L33
L37:
	;
	if v81 != 0 {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v84 = v83
	goto L36
L39:
	;
	if v93 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	return int32(1)
L41:
	;
	goto L42
L42:
	;
	v98 = v60 - int32(1)
	if v98 != 0 {
		v55 = v61
		v60 = v98
		goto L23
	} else {
		goto L43
	}
L43:
	;
	goto L24
L44:
	;
	v109 = int32(base.Ui32(v99+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v109 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	base.MemoryFill(m, v110, int32(255), v109)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v114 ^ int64(-1)
	goto L4
L48:
	;
	v277 = int32(0)
	goto L3
L49:
	;
	if base.Ui32(v151) <= base.Ui32(v146) {
		goto L70
	} else {
		goto L71
	}
L50:
	;
	v155 = v146
	goto L52
L51:
	;
	v155 = v153
	goto L52
L52:
	;
	if v155 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v242 = v140
	v245 = v141
	goto L49
L54:
	;
	goto L55
L55:
	;
	v162 = v140 + v155<<(uint(int32(3))%32)
	v164 = v140 + int32(8)
	if base.Ui32(v164) < base.Ui32(v162) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v222 = v209
	v225 = v212
	goto L67
L57:
	;
	v209 = v140
	v212 = v141
	goto L56
L58:
	;
	v166 = v162
	goto L60
L59:
	;
	v166 = v164
	goto L60
L60:
	;
	v167 = v140 ^ int32(-1) + v166
	if base.Ui32(v167) < base.Ui32(int32(40)) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v141-v140) {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v173 = int32(3)
	v176 = int32(base.Ui32(v167)>>(uint(v173)%32)) + int32(1)
	v178 = v176 & int32(1073741822)
	v180 = v178 << (uint(v173) % 32)
	v181 = v141 + v180
	v182 = v180 + v140
	v186 = v140
	v187 = v141
	v192 = v178
	goto L63
L63:
	;
	v196 = int32(0)
	base.Simd_p_fx0(m, v187, v186)
	v200 = int32(16)
	v205 = v192 - int32(2)
	if v205 != 0 {
		v186 = v186 + v200
		v187 = v187 + v200
		v192 = v205
		goto L63
	} else {
		goto L65
	}
L64:
	;
	if v178 == v176 {
		v242 = v182
		v245 = v181
		goto L49
	} else {
		goto L66
	}
L65:
	;
	goto L64
L66:
	;
	v209 = v182
	v212 = v181
	goto L56
L67:
	;
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = v233
	v235 = int32(8)
	v236 = v225 + v235
	v238 = v222 + v235
	if base.Ui32(v238) < base.Ui32(v162) {
		v222 = v238
		v225 = v236
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v242 = v238
	v245 = v236
	goto L49
L69:
	;
	goto L68
L70:
	;
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 8)))
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 8)))
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8))) = v254&(v255^v256) ^ v255
	goto L72
L71:
	;
	goto L72
L72:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 8)))
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 8))) = v263 & (v264 ^ int64(-1))
	goto L48
}
func F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if v17 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 448, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v27 = v17
	goto L3
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if base.Ui32(v27*v28) <= base.Ui32(int32(8192)) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return int32(0)
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v22
	v27 = v22
	goto L3
L6:
	;
	m.G0 = v15 + int32(16)
	return v204
L7:
	;
	v43 = l0 + int32(16)
	v44 = v5
	goto L10
L8:
	;
	goto L9
L9:
	;
	v193 = int32(0)
	F_my_error(m, int32(1499), v193, v193)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L4
	} else {
		goto L38
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v56 = int32(0)
	goto L12
L11:
	;
	v204 = int32(0)
	goto L6
L12:
	;
	goto L14
L13:
	;
	v188 = v44 + int32(1)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if base.Ui32(v188) < base.Ui32(v189) {
		v43 = v46
		v44 = v188
		goto L10
	} else {
		goto L37
	}
L14:
	;
	v61 = m.G1
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
	goto L17
L15:
	;
	v74 = int32(1)
	if v66 == int32(0) {
		v204 = v74
		goto L6
	} else {
		goto L20
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	v66 = F_thd_alloc(m, v64, int32(120))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	goto L15
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v77 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 24, 4))) = v77
	v79 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v66 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 20, 4))) = v66 + int32(16)
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 32, 8))) = v91
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 40, 8))) = v93
	v95, v95__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v66, int32(48), v95, v95__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 4))) = v77
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 68, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 72, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 76, 4))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4))) = v108
	v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 88, 2))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 90, 1))) = uint8(v77)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 88, 2))) = uint16(v110)
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 91, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 91, 1))) = uint8(v114)
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 1))) = uint8(v116)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 96, 4))) = v118
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 100, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 104, 4))) = v77
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 100, 1))) = uint8(v120)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 108, 4))) = v124
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 4))) = v126
	goto L21
L21:
	;
	v128 = m.G1
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(372))), 0, 4)))
	goto L24
L22:
	;
	if v133 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L4
	} else {
		goto L26
	}
L24:
	;
	v133 = F_thd_alloc(m, v131, int32(8))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(0)
	v204 = v74
	goto L6
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(18586424)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v133
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v154 + int32(1)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4)))
	v160 = F_strlen(m, v159)
	mBase = m.M
	v162 = v160 + int32(8)
	v163 = F_alloc_root(m, v158, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	if v163 == int32(0) {
		v204 = v74
		goto L6
	} else {
		goto L31
	}
L31:
	;
	if v162 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	base.MemoryFill(m, v163, int32(0), v162)
	goto L34
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v56
	v172 = F_my_snprintf(m, v163, v162, int32(8428848), v15)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4))) = v174
	v177 = F_strlen(m, v163)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = base.I64_extend_i32_u(v163) | base.I64_extend_i32_u(v177)<<(uint(int64(32))%64)
	v184 = v56 + int32(1)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if base.Ui32(v184) < base.Ui32(v185) {
		v56 = v184
		goto L12
	} else {
		goto L36
	}
L36:
	;
	goto L13
L37:
	;
	goto L11
L38:
	;
	v204 = int32(1)
	goto L6
}
func F__ZN14partition_infoC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v3 int32
	_ = v3
	var v9 int64
	_ = v9
	var v54 int32
	_ = v54
	v2, v2__h = 0x0, 0x0
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v3
	v9 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 8))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v9
	base.Simd_p_v128_store(m, l0, int32(88), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v9
	base.Simd_p_v128_store(m, l0, int32(144), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v3
	base.Simd_p_v128_store(m, l0, int32(240), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(344), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(328), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(312), v2, v2__h)
	base.Simd_p_v128_store(m, l0, v3, v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4))) = int32(16843009)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v3
	base.Simd_p_v128_store(m, l0, int32(280), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(296), v2, v2__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 1))) = uint8(v3)
	v54 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l0 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l0 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l0 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = l0 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v54
	return l0
}
