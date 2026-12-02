package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL28create_json_schema_max_itemsP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16747500)
		} else {
		}
		return v7
	}
}
func F__ZL28fill_innodb_locks_from_cacheP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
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
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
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
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int64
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
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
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
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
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
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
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
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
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
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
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
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v296 int32
	_ = v296
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(784)
	m.G0 = v14
	goto L1
L1:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v289 = int32(m.ExcTag)
	v290 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__Z22trx_i_s_cache_end_readv(m)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L97
	} else {
		goto L98
	}
L4:
	;
	m.G0 = v14 + int32(784)
	return v266
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v20
	goto L8
L6:
	;
	goto L7
L7:
	;
	goto L12
L8:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v14+int32(16))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v266 = v4
	goto L4
L10:
	;
	goto L3
L11:
	;
	goto L9
L12:
	;
	v29 = F__Z38trx_i_s_possibly_fetch_data_into_cachev(m)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v29 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L3
L15:
	;
	goto L13
L16:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(16777216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = base.I64_rotl(v31, int64(32))
	goto L19
L17:
	;
	goto L18
L18:
	;
	F__Z24trx_i_s_cache_start_readv(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L3
	} else {
		goto L23
	}
L19:
	;
	F__Z17sql_print_warningPKcz(m, int32(8484267), v14)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	goto L3
L22:
	;
	goto L20
L23:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v46 = F__Z27trx_i_s_cache_get_rows_used9i_s_table(m, int32(1))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v55 = v4
	goto L25
L25:
	;
	if base.Ui32(v46) <= base.Ui32(v55) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	F__Z22trx_i_s_cache_end_readv(m)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L3
	} else {
		goto L96
	}
L27:
	;
	goto L26
L28:
	;
	v257 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v62 = F__Z25trx_i_s_cache_get_nth_row9i_s_tablem(m, int32(1), v55)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v66 = F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm(m, v62, v14+int32(688))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	if v69 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 102, 1))))
	v74 = v70 & (v71 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v77 = v14 + int32(688)
	v80 = F_strlen(m, v77)
	mBase = m.M
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 48, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, int32, int32) int32)(m, v68, v77, v80, v82)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L3
	} else {
		goto L40
	}
L36:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v249 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v248)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L3
	} else {
		goto L94
	}
L37:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 102, 1))))
	v243 = v241 | v242
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v243)
	goto L36
L38:
	;
	if v131 != 0 {
		goto L84
	} else {
		goto L85
	}
L39:
	;
	v257 = int32(1)
	goto L27
L40:
	;
	if v85 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int64, int32) int32)(m, v87, v88, int32(1))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L3
	} else {
		goto L42
	}
L42:
	;
	if v92 != 0 {
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	v95 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 26, 1))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 72, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int64, int32) int32)(m, v94, v95, int32(1))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	if v99 != 0 {
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	if v104 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v105 = int64(1)
	goto L48
L47:
	;
	v105 = int64(2)
	goto L48
L48:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 72, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int64, int32) int32)(m, v101, v105, int32(1))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L3
	} else {
		goto L49
	}
L49:
	;
	if v109 != 0 {
		goto L39
	} else {
		goto L50
	}
L50:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v115 = F_strlen(m, v114)
	mBase = m.M
	v116 = F__Z21innobase_convert_namePcmPKcmP3THD(m, v14+int32(32), int32(655), v114, v115, l0)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L3
	} else {
		goto L51
	}
L51:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v120 = v14 + int32(32)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 48, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32, int32, int32) int32)(m, v118, v120, v116-v120, v125)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L3
	} else {
		goto L52
	}
L52:
	;
	if v128 != 0 {
		goto L39
	} else {
		goto L53
	}
L53:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	if v132 == int32(0) {
		goto L38
	} else {
		goto L54
	}
L54:
	;
	if v131 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 102, 1))))
	v139 = v135 & (v136 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))) = uint8(v139)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v141 = F_strlen(m, v132)
	mBase = m.M
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 48, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32, int32, int32) int32)(m, v130, v132, v141, v143)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L3
	} else {
		goto L58
	}
L58:
	;
	if v146 != 0 {
		goto L39
	} else {
		goto L59
	}
L59:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4))))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 72, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32, int64, int32) int32)(m, v148, v149, int32(1))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L3
	} else {
		goto L60
	}
L60:
	;
	if v153 != 0 {
		goto L39
	} else {
		goto L61
	}
L61:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	if v156 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 102, 1))))
	v161 = v157 & (v158 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v161)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4))))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 72, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int64, int32) int32)(m, v163, v164, int32(1))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L3
	} else {
		goto L65
	}
L65:
	;
	if v168 != 0 {
		goto L39
	} else {
		goto L66
	}
L66:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 4)))
	if v171 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 102, 1))))
	v176 = v172 & (v173 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v176)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v179 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 2))))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 72, 4)))
	v183 = m.T0[v182].(func(*base.Module, int32, int64, int32) int32)(m, v178, v179, int32(1))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L3
	} else {
		goto L70
	}
L70:
	;
	if v183 != 0 {
		goto L39
	} else {
		goto L71
	}
L71:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
	if v186 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 102, 1))))
	v191 = v187 & (v188 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v191)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
	if v195 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	if v194 != 0 {
		v238 = v194
		v240 = v193
		goto L37
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	if v194 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L36
L79:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 102, 1))))
	v202 = v198 & (v199 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))) = uint8(v202)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v204 = F_strlen(m, v195)
	mBase = m.M
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 48, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32, int32, int32, int32) int32)(m, v193, v195, v204, v206)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L3
	} else {
		goto L82
	}
L82:
	;
	if v209 == int32(0) {
		goto L36
	} else {
		goto L83
	}
L83:
	;
	goto L39
L84:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 102, 1))))
	v220 = v218 | v219
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))) = uint8(v220)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 4)))
	if v223 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 102, 1))))
	v226 = v224 | v225
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v226)
	goto L89
L88:
	;
	goto L89
L89:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 8, 4)))
	if v229 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 102, 1))))
	v232 = v230 | v231
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v232)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4)))
	if v235 == int32(0) {
		goto L36
	} else {
		goto L93
	}
L93:
	;
	v238 = v235
	v240 = v234
	goto L37
L94:
	;
	v251 = int32(1)
	if v249 == int32(0) {
		v55 = v55 + v251
		goto L25
	} else {
		goto L95
	}
L95:
	;
	v257 = v251
	goto L27
L96:
	;
	v266 = v257
	goto L4
L97:
	;
	return int32(0)
L98:
	;
	{
		m.ExcTag = uint32(v289)
		m.ExcVals[0] = uint64(v290)
		m.ExcPending = 1
	}
	goto L97
}
func F__ZL28i_s_cmp_per_index_reset_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12590)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18743440)
	return int32(0)
}
func F__ZL28innodb_encrypt_tables_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	v6 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587024, 0, 1))))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = F___pthread_mutex_lock(m, int32(27586872))
	mBase = m.M
	v13 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4))) = v7
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586860, 0, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	goto L3
L3:
	;
	v144 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	return
L4:
	;
	v104 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v105 = int32(27587124)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587124, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587124, 0, 4))) = v107 + int32(1)
	v111 = int32(27586900)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	if v113 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L5:
	;
	v32 = v29
	goto L12
L6:
	;
	v20 = base.AtomicLoad32_8u(m, int32(27586864), int32(0))
	if v20 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v25 = int32(18739480)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739480, 0, 4)))
	if v26 == v25 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	v21 = int32(18739480)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739480, 0, 4)))
	if v22 != v21 {
		v29 = v22
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L4
L11:
	;
	v29 = v26
	goto L5
L12:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 121, 1))))
	if v34 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L4
L14:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v96 != int32(18739480) {
		v32 = v96
		goto L12
	} else {
		goto L38
	}
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	if v35 == int32(-2) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 122, 1))))
	if v38 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v42 = int32(0)
	goto L18
L18:
	;
	v49 = base.AtomicRmwCmpxchg32(m, v32, int32(76), v42, v42+int32(1))
	if v42 != v49 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v42) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	if base.Ui32(v49) < base.Ui32(int32(1073741824)) {
		v42 = v49
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	goto L14
L24:
	;
	v55 = F__ZN11fil_space_t16prepare_acquiredEv(m, v32-int32(16))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 116, 4)))
	if v59 != 0 {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	return
L28:
	;
	if v55 == int32(0) {
		goto L14
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	v91 = base.AtomicRmwSub32(m, v32, int32(76), int32(1))
	goto L14
L31:
	;
	v73 = int32(18739500)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739500, 0, 4)))
	v76 = v32 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739500, 0, 4))) = v76
	v80 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 121, 1))) = uint8(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(18739496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32-int32(4))), 0, 4))) = v74
	goto L30
L32:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 96, 4)))
	if v60 != 0 {
		goto L30
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	if v70 == int32(0) {
		goto L30
	} else {
		goto L37
	}
L35:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	v63 = int32(0)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 92, 4)))
	if base.B2i32(v62 == v63) == base.B2i32(v65 == v63) {
		goto L30
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	goto L31
L38:
	;
	goto L13
L39:
	;
	v138 = F___pthread_mutex_unlock(m, int32(27586872))
	mBase = m.M
	goto L3
L40:
	;
	v117 = F___private_cond_signal(m, v111, int32(-1))
	mBase = m.M
	goto L39
L41:
	;
	goto L42
L42:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
	if v118 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v120 = int32(27586908)
	goto L46
L44:
	;
	goto L45
L45:
	;
	goto L39
L46:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
	v127 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v123, v123+int32(1))
	if v123 != v127 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	F___wasilibc_futex_wake_wasix(m, v120, int32(2147483647))
	mBase = m.M
	goto L45
L48:
	;
	goto L47
}
func F__ZL28innodb_sys_foreign_cols_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12614)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18751760)
	return int32(0)
}
func F__ZL28update_weight_for_single_argP7SEL_ARG(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v3 == int32(0) {
		v6 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v6
		return v6
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 48, 4)))
		if v11 == int32(0) {
			v14 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 60, 4))) = v14
			v22 = v14
		} else {
			v17 = F__ZL28update_weight_for_single_argP7SEL_ARG(m, v11)
			mBase = m.M
			v19 = v17 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 60, 4))) = v19
			v22 = v19
		}
		v24 = v22 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v24
		return v24
	}
}
