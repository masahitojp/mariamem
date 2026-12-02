package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL27check_session_only_variableP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v8 == int32(2) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(8753585)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v11
		F_my_error(m, int32(1238), int32(0), v6)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v6 + int32(16)
			return base.B2i32(v8 == int32(2))
		}
	} else {
		m.G0 = v6 + int32(16)
		return base.B2i32(v8 == int32(2))
	}
}
func F__ZL27fts_query_index_fetch_nodesPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v128 int64
	_ = v128
	var v130 int32
	_ = v130
	var v133 int64
	_ = v133
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v146 int64
	_ = v146
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v269 int32
	_ = v269
	v12, v12__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(400)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if base.Ui32(v19) < base.Ui32(int32(337)) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812107), int32(8704731), int32(3417))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L15
	} else {
		goto L42
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759065), int32(8704731), int32(3370))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L15
	} else {
		goto L41
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823254), int32(8704731), int32(3354))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L15
	} else {
		goto L40
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8723941), int32(8704731), int32(3331))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L15
	} else {
		goto L39
	}
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v24-int32(2)) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756440), int32(8704731), int32(3445))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L15
	} else {
		goto L38
	}
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(8))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 392, 8))) = int64(0)
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(376), v35, v35__h)
	base.Simd_p_v128_store(m, v16, int32(360), v12, v12__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 340, 4))) = v16
	if v24 != int32(2) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 200, 4)))
	v64 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v59, v16+int32(352), v16+int32(340))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 344, 4))) = v19
	if v19 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	if v43 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 344, 4))) = v47
	if v47 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	base.MemoryCopy(m, v16, v51, v47)
	goto L9
L14:
	;
	base.MemoryCopy(m, v16, v29, v19)
	goto L9
L15:
	;
	return int32(0)
L16:
	;
	if v64 != 0 {
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if v32 == int32(0) {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 352, 4)))
	v72 = v70 + int32(16)
	v74 = v32
	v78 = int32(1)
	v82 = int32(0)
	goto L19
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 4)))
	if v87 == int32(-1) {
		goto L2
	} else {
		goto L21
	}
L20:
	;
	if v209|base.B2i32(v214 == int32(5)) == int32(0) {
		goto L1
	} else {
		goto L37
	}
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	switch v78 - int32(1) {
	case 0:
		goto L24
	case 1:
		goto L28
	case 2:
		goto L27
	case 3:
		goto L26
	default:
		goto L25
	}
L22:
	;
	v214 = v78 + int32(1)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(8))), 0, 4)))
	if v209 != 0 {
		goto L33
	} else {
		goto L34
	}
L23:
	;
	v209 = int32(0)
	v211 = v82
	goto L22
L24:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 8)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v198 = int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 8))) = v191 + base.I64_extend_i32_u(int32(base.Ui32((v192^base.I32_rotr(v192, int32(16)))&int32(-16711936))>>(uint(v198)%32))^base.I32_rotr(v192, v198))
	goto L23
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704731), int32(3410))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L15
	} else {
		goto L32
	}
L26:
	;
	v180 = int32(0)
	v184 = F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm(m, v22, v72, v72, v16+int32(360), v90, v87, v180)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L15
	} else {
		goto L31
	}
L27:
	;
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
	v139 = int64(56)
	v141 = int64(65280)
	v143 = int64(40)
	v146 = int64(16711680)
	v148 = int64(24)
	v150 = int64(4278190080)
	v152 = int64(8)
	v173 = v138<<(uint(v139)%64) | v138&v141<<(uint(v143)%64) | (v138&v146<<(uint(v148)%64) | v138&v150<<(uint(v152)%64)) | (int64(base.Ui64(v138)>>(uint(v152)%64))&v150 | int64(base.Ui64(v138)>>(uint(v148)%64))&v146 | (int64(base.Ui64(v138)>>(uint(v143)%64))&v141 | int64(base.Ui64(v138)>>(uint(v139)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 368, 8))) = v173
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	if v175 != int32(2) {
		goto L23
	} else {
		goto L30
	}
L28:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
	v94 = int64(56)
	v96 = int64(65280)
	v98 = int64(40)
	v101 = int64(16711680)
	v103 = int64(24)
	v105 = int64(4278190080)
	v107 = int64(8)
	v128 = v93<<(uint(v94)%64) | v93&v96<<(uint(v98)%64) | (v93&v101<<(uint(v103)%64) | v93&v105<<(uint(v107)%64)) | (int64(base.Ui64(v93)>>(uint(v107)%64))&v105 | int64(base.Ui64(v93)>>(uint(v103)%64))&v101 | (int64(base.Ui64(v93)>>(uint(v98)%64))&v96 | int64(base.Ui64(v93)>>(uint(v94)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 360, 8))) = v128
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	if v130 != int32(2) {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 8)))
	v209 = base.B2i32(v133 != int64(0)) & base.B2i32(base.Ui64(v133) < base.Ui64(v128))
	v211 = v82
	goto L22
L30:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 8)))
	v209 = base.B2i32(base.Ui64(v173) < base.Ui64(v178))
	v211 = v82
	goto L22
L31:
	;
	v209 = v180
	v211 = v184
	goto L22
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v219 = int32(0)
	goto L35
L34:
	;
	v219 = v218
	goto L35
L35:
	;
	if v219 != 0 {
		v74 = v218
		v78 = v214
		v82 = v211
		goto L19
	} else {
		goto L36
	}
L36:
	;
	goto L20
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 196, 4))) = v211
	m.G0 = v16 + int32(400)
	return base.B2i32(v211 == int32(0))
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL27ora_join_process_expressionP3THDP4ItemP9table_posj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v301 int32
	_ = v301
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v7 + int32(-16)
	v22 = int64(4294967856)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v22
	v33 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v7+int32(-56), v7+int32(-20), int32(4))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 - int32(-64)
	return v301
L2:
	;
	return int32(0)
L3:
	;
	if v33 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v301 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 104, 4)))
	v42 = l2 + v39*int32(56)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	if v43 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v301 = int32(0)
	goto L1
L8:
	;
	if v92 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L9:
	;
	v44 = int32(1)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
	if v45 == v44 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v101 = v7 + int32(-48)
	v102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = int32(16780264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = l0
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v108 == int32(5) {
		v131 = v102
		goto L28
	} else {
		goto L29
	}
L12:
	;
	v49 = int32(0)
	F_my_error(m, int32(4235), v49, v49)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L2
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v54 = v7 + int32(-48)
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = int32(16780264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = l0
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v61 == int32(5) {
		v84 = v55
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v301 = v44
	goto L1
L16:
	;
	goto L21
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4))) = v84
	goto L16
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	if v65 == int32(3) {
		v84 = v55
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	if v68 == v69 {
		v84 = v55
		goto L17
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v68
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = v74
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v84 = v82
	goto L17
L21:
	;
	v87 = m.G1
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(372))), 0, 4)))
	goto L24
L23:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L2
	} else {
		goto L26
	}
L24:
	;
	v92 = F_thd_alloc(m, v90, int32(8))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	goto L8
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	goto L32
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4))) = v131
	goto L27
L29:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
	if v112 == int32(3) {
		v131 = v102
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
	if v115 == v116 {
		v131 = v102
		goto L28
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = v115
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v123
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v131 = v129
	goto L28
L32:
	;
	v134 = m.G1
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(372))), 0, 4)))
	goto L35
L33:
	;
	if v139 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L2
	} else {
		goto L37
	}
L35:
	;
	v139 = F_thd_alloc(m, v137, int32(8))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
	if v166 != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(0)
	goto L38
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(18584248)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v139
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = v160 + int32(1)
	goto L38
L42:
	;
	goto L7
L43:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4))) = v168
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4))) = v170
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4))) = v172
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 20, 4))) = v174
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4))) = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 24, 4))) = v178
	goto L45
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	if v200 != 0 {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(18584248)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4))) = v92
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = v194 + int32(1)
	goto L46
L50:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if v216 == int32(0) {
		goto L7
	} else {
		goto L54
	}
L51:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4))) = v202
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4))) = v206
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 20, 4))) = v208
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 24, 4))) = v212
	goto L53
L52:
	;
	goto L53
L53:
	;
	goto L50
L54:
	;
	v219 = v215
	v220 = v216
	goto L55
L55:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 104, 4)))
	goto L57
L56:
	;
	goto L7
L57:
	;
	v226 = m.G1
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(372))), 0, 4)))
	goto L60
L58:
	;
	v241 = l2 + v225*int32(56)
	if v231 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L59:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L2
	} else {
		goto L62
	}
L60:
	;
	v231 = F_thd_alloc(m, v229, int32(8))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	goto L58
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L63:
	;
	goto L67
L64:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = int32(0)
	goto L63
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(18584248)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4))) = v231
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4))) = v253
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4))) = v255 + int32(1)
	goto L63
L67:
	;
	v259 = m.G1
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(372))), 0, 4)))
	goto L70
L68:
	;
	if v264 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L2
	} else {
		goto L72
	}
L70:
	;
	v264 = F_thd_alloc(m, v262, int32(8))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	goto L68
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4)))
	if v290 != 0 {
		v219 = v289
		v220 = v290
		goto L55
	} else {
		goto L77
	}
L74:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = int32(0)
	goto L73
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 4))) = v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = int32(18584248)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4))) = v264
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4))) = v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4))) = v285 + int32(1)
	goto L73
L77:
	;
	goto L56
}
func F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v275 int32
	_ = v275
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(24))), 0, 4)))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v20 = int32(20)
	v21 = v19 * v20
	v25 = (v21 + v20) & int32(4194296)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4)))
	v29 = v25 + v28
	if base.Ui32(v18) < base.Ui32(v29) {
		v33 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l3, v21+int32(16))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(36))), 0, 4)))
			v41 = v33
			v42 = v39
			v43 = v39 + v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(36))), 0, 4))) = v43
			v47 = v41 + v42
			v48 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 2))) = uint16(v48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 2))) = uint16(v19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v48
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v47 + int32(16)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v19)
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
			if v59&int32(64) != 0 {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
				v70 = int32(base.Ui32(v64) >> (uint(int32(10)) % 32))
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
				v70 = v69
			}
			v72 = v70 & int32(1023)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v72)
			if v19 == int32(0) {
			} else {
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				v84 = v80 | v81&int32(-256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v84
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86
				v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 2))))
				v93 = v84&int32(-16776961) | v90<<(uint(int32(8))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v93
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
				v100 = v93&int32(-117440513) | v97&int32(117440512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100&int32(-939524097) | v104&int32(939524096)
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
				if v109&int32(16) == int32(0) {
				} else {
					if v80 != int32(14) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86 | int32(2048)
					}
				}
				v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
				if base.Ui32(int32(49152)) <= base.Ui32(v121) {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 16, 4)))
					v137 = v129
					v138 = v128
				} else {
					if base.I32_extend16_s(v121) < int32(-16384) {
						v136 = int32(-1)
					} else {
						v136 = v121 & int32(16383)
					}
					v137 = v136
					v138 = l0
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v138
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v137
				v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))))
				v143 = v141 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v143)
				v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
				if v147&int32(49152) == int32(16384) {
					v153 = v141 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v153)
				} else {
				}
				if v19 == int32(1) {
				} else {
					v162 = l1 + int32(40)
					v167 = l2 + int32(8)
					v170 = v47
					v171 = int32(12)
					v172 = v19 - int32(1)
					for {
						v179 = v170 + int32(52)
						v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
						v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v171)), 0, 4)))
						v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 1))))
						v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
						v187 = v183 | v184&int32(-256)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v187
						v190 = v170 + int32(48)
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = v191
						v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 5, 2))))
						v198 = v187&int32(-16776961) | v195<<(uint(int32(8))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v198
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
						v205 = v198&int32(-117440513) | v202&int32(117440512)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v205
						v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v205&int32(-939524097) | v209&int32(939524096)
						v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
						if v214&int32(16) == int32(0) {
						} else {
							if v183 != int32(14) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = v191 | int32(2048)
							}
						}
						v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 2))))
						if base.Ui32(v224) <= base.Ui32(int32(49151)) {
							v228 = int32(16383)
							v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167-int32(2))), 0, 2))))
							v234 = v232 & v228
							if base.I32_extend16_s(v224) < int32(-16384) {
								v239 = int32(-1)
							} else {
								v239 = v224&v228 - v234
							}
							v246 = l0 + v234
							v247 = v239
						} else {
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
							v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v171)), 0, 4)))
							v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4)))
							v246 = v244
							v247 = v245
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v246
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(44))), 0, 4))) = v247
						v255 = v170 + int32(40)
						v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
						v258 = v256 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v258)
						v260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 2))))
						if v260&int32(49152) == int32(16384) {
							v266 = v256 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v266)
						} else {
						}
						v275 = v172 - int32(1)
						if v275 != 0 {
							v167 = v167 + int32(2)
							v170 = v170 + int32(20)
							v171 = v171 + int32(12)
							v172 = v275
							continue
						} else {
							break
						}
						break
					}
				}
			}
			return v47
		}
	} else {
		v41 = v15
		v42 = v28
		v43 = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(36))), 0, 4))) = v43
		v47 = v41 + v42
		v48 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 6, 2))) = uint16(v48)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 2))) = uint16(v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v48)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v48
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v47 + int32(16)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v19)
		v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
		if v59&int32(64) != 0 {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
			v70 = int32(base.Ui32(v64) >> (uint(int32(10)) % 32))
		} else {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
			v70 = v69
		}
		v72 = v70 & int32(1023)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 2))) = uint16(v72)
		if v19 == int32(0) {
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
			v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
			v84 = v80 | v81&int32(-256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v84
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86
			v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 2))))
			v93 = v84&int32(-16776961) | v90<<(uint(int32(8))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v93
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
			v100 = v93&int32(-117440513) | v97&int32(117440512)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4))) = v100&int32(-939524097) | v104&int32(939524096)
			v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
			if v109&int32(16) == int32(0) {
			} else {
				if v80 != int32(14) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 28, 4))) = v86 | int32(2048)
				}
			}
			v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
			if base.Ui32(int32(49152)) <= base.Ui32(v121) {
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4)))
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 16, 4)))
				v137 = v129
				v138 = v128
			} else {
				if base.I32_extend16_s(v121) < int32(-16384) {
					v136 = int32(-1)
				} else {
					v136 = v121 & int32(16383)
				}
				v137 = v136
				v138 = l0
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v138
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v137
			v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))))
			v143 = v141 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v143)
			v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6))), 0, 2))))
			if v147&int32(49152) == int32(16384) {
				v153 = v141 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v153)
			} else {
			}
			if v19 == int32(1) {
			} else {
				v162 = l1 + int32(40)
				v167 = l2 + int32(8)
				v170 = v47
				v171 = int32(12)
				v172 = v19 - int32(1)
				for {
					v179 = v170 + int32(52)
					v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+v171)), 0, 4)))
					v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 1))))
					v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
					v187 = v183 | v184&int32(-256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v187
					v190 = v170 + int32(48)
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = v191
					v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 5, 2))))
					v198 = v187&int32(-16776961) | v195<<(uint(int32(8))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v198
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
					v205 = v198&int32(-117440513) | v202&int32(117440512)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v205
					v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v205&int32(-939524097) | v209&int32(939524096)
					v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
					if v214&int32(16) == int32(0) {
					} else {
						if v183 != int32(14) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = v191 | int32(2048)
						}
					}
					v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 2))))
					if base.Ui32(v224) <= base.Ui32(int32(49151)) {
						v228 = int32(16383)
						v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167-int32(2))), 0, 2))))
						v234 = v232 & v228
						if base.I32_extend16_s(v224) < int32(-16384) {
							v239 = int32(-1)
						} else {
							v239 = v224&v228 - v234
						}
						v246 = l0 + v234
						v247 = v239
					} else {
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
						v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v171)), 0, 4)))
						v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
						v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4)))
						v246 = v244
						v247 = v245
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v246
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(44))), 0, 4))) = v247
					v255 = v170 + int32(40)
					v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
					v258 = v256 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v258)
					v260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 2))))
					if v260&int32(49152) == int32(16384) {
						v266 = v256 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v266)
					} else {
					}
					v275 = v172 - int32(1)
					if v275 != 0 {
						v167 = v167 + int32(2)
						v170 = v170 + int32(20)
						v171 = v171 + int32(12)
						v172 = v275
						continue
					} else {
						break
					}
					break
				}
			}
		}
		return v47
	}
}
func F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
		if v13 == int32(0) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v27
			if v27 == v23 {
				v40 = v12
				v42 = int32(0)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
				if v43 != 0 {
					v94 = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
					if v94 != 0 {
						F__ZN11Json_writer10end_objectEv(m, v94)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16257352)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
					if v48 == v44 {
						v94 = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
						if v94 != 0 {
							F__ZN11Json_writer10end_objectEv(m, v94)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(32)
								return
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						v54 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8577882))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZN11Json_writer12start_objectEv(m, v48)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								v75 = int32(m.ExcTag)
								v76 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
								} else {
									{
										m.ExcTag = uint32(v75)
										m.ExcVals[0] = uint64(v76)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v59 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8629982))
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									v68 = int32(m.ExcTag)
									v69 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
									} else {
										{
											m.ExcTag = uint32(v68)
											m.ExcVals[0] = uint64(v69)
											m.ExcPending = 1
										}
									}
									v75 = int32(m.ExcTag)
									v76 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
									} else {
										{
											m.ExcTag = uint32(v75)
											m.ExcVals[0] = uint64(v76)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN11Json_writer7add_strEP4Item(m, v48, l1)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										v68 = int32(m.ExcTag)
										v69 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
										} else {
											{
												m.ExcTag = uint32(v68)
												m.ExcVals[0] = uint64(v69)
												m.ExcPending = 1
											}
										}
										v75 = int32(m.ExcTag)
										v76 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
										} else {
											{
												m.ExcTag = uint32(v75)
												m.ExcVals[0] = uint64(v76)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v64 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8530050))
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											v68 = int32(m.ExcTag)
											v69 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
											} else {
												{
													m.ExcTag = uint32(v68)
													m.ExcVals[0] = uint64(v69)
													m.ExcPending = 1
												}
											}
											v75 = int32(m.ExcTag)
											v76 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
											} else {
												{
													m.ExcTag = uint32(v75)
													m.ExcVals[0] = uint64(v76)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN11Json_writer7add_strEP4Item(m, v48, l2)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												v68 = int32(m.ExcTag)
												v69 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
												mBase = m.M
												v73 = m.ExcPending
												if v73 != 0 {
												} else {
													{
														m.ExcTag = uint32(v68)
														m.ExcVals[0] = uint64(v69)
														m.ExcPending = 1
													}
												}
												v75 = int32(m.ExcTag)
												v76 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
												} else {
													{
														m.ExcTag = uint32(v75)
														m.ExcVals[0] = uint64(v76)
														m.ExcPending = 1
													}
												}
												return
											} else {
												F__ZN11Json_writer10end_objectEv(m, v48)
												mBase = m.M
												v85 = m.ExcPending
												if v85 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v91 = m.ExcPending
													if v91 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v94 = v42
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
													if v94 != 0 {
														F__ZN11Json_writer10end_objectEv(m, v94)
														mBase = m.M
														v98 = m.ExcPending
														if v98 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v104 = m.ExcPending
															if v104 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v10 + int32(32)
															return
														}
													} else {
														m.G0 = v10 + int32(32)
														return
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
			} else {
				F__ZN11Json_writer12start_objectEv(m, v27)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
					v35 = v34
					v37 = v27
					if v35 == int32(0) {
						v94 = v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
						if v94 != 0 {
							F__ZN11Json_writer10end_objectEv(m, v94)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(32)
								return
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						v40 = v35
						v42 = v37
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
						if v43 != 0 {
							v94 = v42
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
							if v94 != 0 {
								F__ZN11Json_writer10end_objectEv(m, v94)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(32)
									return
								}
							} else {
								m.G0 = v10 + int32(32)
								return
							}
						} else {
							v44 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v44)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16257352)
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v48
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
							if v48 == v44 {
								v94 = v42
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
								if v94 != 0 {
									F__ZN11Json_writer10end_objectEv(m, v94)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(32)
										return
									}
								} else {
									m.G0 = v10 + int32(32)
									return
								}
							} else {
								v54 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8577882))
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									v75 = int32(m.ExcTag)
									v76 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
									} else {
										{
											m.ExcTag = uint32(v75)
											m.ExcVals[0] = uint64(v76)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN11Json_writer12start_objectEv(m, v48)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										v75 = int32(m.ExcTag)
										v76 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
										} else {
											{
												m.ExcTag = uint32(v75)
												m.ExcVals[0] = uint64(v76)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v59 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8629982))
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											v68 = int32(m.ExcTag)
											v69 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
											} else {
												{
													m.ExcTag = uint32(v68)
													m.ExcVals[0] = uint64(v69)
													m.ExcPending = 1
												}
											}
											v75 = int32(m.ExcTag)
											v76 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
											} else {
												{
													m.ExcTag = uint32(v75)
													m.ExcVals[0] = uint64(v76)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN11Json_writer7add_strEP4Item(m, v48, l1)
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												v68 = int32(m.ExcTag)
												v69 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
												mBase = m.M
												v73 = m.ExcPending
												if v73 != 0 {
												} else {
													{
														m.ExcTag = uint32(v68)
														m.ExcVals[0] = uint64(v69)
														m.ExcPending = 1
													}
												}
												v75 = int32(m.ExcTag)
												v76 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
												} else {
													{
														m.ExcTag = uint32(v75)
														m.ExcVals[0] = uint64(v76)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v64 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8530050))
												mBase = m.M
												v65 = m.ExcPending
												if v65 != 0 {
													v68 = int32(m.ExcTag)
													v69 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
													mBase = m.M
													v73 = m.ExcPending
													if v73 != 0 {
													} else {
														{
															m.ExcTag = uint32(v68)
															m.ExcVals[0] = uint64(v69)
															m.ExcPending = 1
														}
													}
													v75 = int32(m.ExcTag)
													v76 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v82 = m.ExcPending
													if v82 != 0 {
													} else {
														{
															m.ExcTag = uint32(v75)
															m.ExcVals[0] = uint64(v76)
															m.ExcPending = 1
														}
													}
													return
												} else {
													F__ZN11Json_writer7add_strEP4Item(m, v48, l2)
													mBase = m.M
													v67 = m.ExcPending
													if v67 != 0 {
														v68 = int32(m.ExcTag)
														v69 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
														mBase = m.M
														v73 = m.ExcPending
														if v73 != 0 {
														} else {
															{
																m.ExcTag = uint32(v68)
																m.ExcVals[0] = uint64(v69)
																m.ExcPending = 1
															}
														}
														v75 = int32(m.ExcTag)
														v76 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v82 = m.ExcPending
														if v82 != 0 {
														} else {
															{
																m.ExcTag = uint32(v75)
																m.ExcVals[0] = uint64(v76)
																m.ExcPending = 1
															}
														}
														return
													} else {
														F__ZN11Json_writer10end_objectEv(m, v48)
														mBase = m.M
														v85 = m.ExcPending
														if v85 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v91 = m.ExcPending
															if v91 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v94 = v42
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
															if v94 != 0 {
																F__ZN11Json_writer10end_objectEv(m, v94)
																mBase = m.M
																v98 = m.ExcPending
																if v98 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	m.G0 = v10 + int32(32)
																	return
																}
															} else {
																m.G0 = v10 + int32(32)
																return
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
			}
		} else {
			v16 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
			v35 = v12
			v37 = v16
			if v35 == int32(0) {
				v94 = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
				if v94 != 0 {
					F__ZN11Json_writer10end_objectEv(m, v94)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					m.G0 = v10 + int32(32)
					return
				}
			} else {
				v40 = v35
				v42 = v37
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
				if v43 != 0 {
					v94 = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
					if v94 != 0 {
						F__ZN11Json_writer10end_objectEv(m, v94)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16257352)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
					if v48 == v44 {
						v94 = v42
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
						if v94 != 0 {
							F__ZN11Json_writer10end_objectEv(m, v94)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(32)
								return
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						v54 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8577882))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZN11Json_writer12start_objectEv(m, v48)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								v75 = int32(m.ExcTag)
								v76 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
								} else {
									{
										m.ExcTag = uint32(v75)
										m.ExcVals[0] = uint64(v76)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v59 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8629982))
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									v68 = int32(m.ExcTag)
									v69 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
									} else {
										{
											m.ExcTag = uint32(v68)
											m.ExcVals[0] = uint64(v69)
											m.ExcPending = 1
										}
									}
									v75 = int32(m.ExcTag)
									v76 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
									} else {
										{
											m.ExcTag = uint32(v75)
											m.ExcVals[0] = uint64(v76)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN11Json_writer7add_strEP4Item(m, v48, l1)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										v68 = int32(m.ExcTag)
										v69 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
										} else {
											{
												m.ExcTag = uint32(v68)
												m.ExcVals[0] = uint64(v69)
												m.ExcPending = 1
											}
										}
										v75 = int32(m.ExcTag)
										v76 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
										} else {
											{
												m.ExcTag = uint32(v75)
												m.ExcVals[0] = uint64(v76)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v64 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8530050))
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											v68 = int32(m.ExcTag)
											v69 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
											} else {
												{
													m.ExcTag = uint32(v68)
													m.ExcVals[0] = uint64(v69)
													m.ExcPending = 1
												}
											}
											v75 = int32(m.ExcTag)
											v76 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
											} else {
												{
													m.ExcTag = uint32(v75)
													m.ExcVals[0] = uint64(v76)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN11Json_writer7add_strEP4Item(m, v48, l2)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												v68 = int32(m.ExcTag)
												v69 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
												mBase = m.M
												v73 = m.ExcPending
												if v73 != 0 {
												} else {
													{
														m.ExcTag = uint32(v68)
														m.ExcVals[0] = uint64(v69)
														m.ExcPending = 1
													}
												}
												v75 = int32(m.ExcTag)
												v76 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
												} else {
													{
														m.ExcTag = uint32(v75)
														m.ExcVals[0] = uint64(v76)
														m.ExcPending = 1
													}
												}
												return
											} else {
												F__ZN11Json_writer10end_objectEv(m, v48)
												mBase = m.M
												v85 = m.ExcPending
												if v85 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v91 = m.ExcPending
													if v91 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v94 = v42
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
													if v94 != 0 {
														F__ZN11Json_writer10end_objectEv(m, v94)
														mBase = m.M
														v98 = m.ExcPending
														if v98 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v104 = m.ExcPending
															if v104 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															m.G0 = v10 + int32(32)
															return
														}
													} else {
														m.G0 = v10 + int32(32)
														return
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
	} else {
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
		v35 = v12
		v37 = v16
		if v35 == int32(0) {
			v94 = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
			if v94 != 0 {
				F__ZN11Json_writer10end_objectEv(m, v94)
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v104 = m.ExcPending
					if v104 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(32)
					return
				}
			} else {
				m.G0 = v10 + int32(32)
				return
			}
		} else {
			v40 = v35
			v42 = v37
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
			if v43 != 0 {
				v94 = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
				if v94 != 0 {
					F__ZN11Json_writer10end_objectEv(m, v94)
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					m.G0 = v10 + int32(32)
					return
				}
			} else {
				v44 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16257352)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v48
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
				if v48 == v44 {
					v94 = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
					if v94 != 0 {
						F__ZN11Json_writer10end_objectEv(m, v94)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					v54 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8577882))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v75 = int32(m.ExcTag)
						v76 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
						} else {
							{
								m.ExcTag = uint32(v75)
								m.ExcVals[0] = uint64(v76)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F__ZN11Json_writer12start_objectEv(m, v48)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v59 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8629982))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								v68 = int32(m.ExcTag)
								v69 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
								} else {
									{
										m.ExcTag = uint32(v68)
										m.ExcVals[0] = uint64(v69)
										m.ExcPending = 1
									}
								}
								v75 = int32(m.ExcTag)
								v76 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
								} else {
									{
										m.ExcTag = uint32(v75)
										m.ExcVals[0] = uint64(v76)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZN11Json_writer7add_strEP4Item(m, v48, l1)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									v68 = int32(m.ExcTag)
									v69 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
									} else {
										{
											m.ExcTag = uint32(v68)
											m.ExcVals[0] = uint64(v69)
											m.ExcPending = 1
										}
									}
									v75 = int32(m.ExcTag)
									v76 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
									} else {
										{
											m.ExcTag = uint32(v75)
											m.ExcVals[0] = uint64(v76)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v64 = F__ZN11Json_writer10add_memberEPKc(m, v48, int32(8530050))
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										v68 = int32(m.ExcTag)
										v69 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
										} else {
											{
												m.ExcTag = uint32(v68)
												m.ExcVals[0] = uint64(v69)
												m.ExcPending = 1
											}
										}
										v75 = int32(m.ExcTag)
										v76 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
										} else {
											{
												m.ExcTag = uint32(v75)
												m.ExcVals[0] = uint64(v76)
												m.ExcPending = 1
											}
										}
										return
									} else {
										F__ZN11Json_writer7add_strEP4Item(m, v48, l2)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											v68 = int32(m.ExcTag)
											v69 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v72 = F__ZN18Json_writer_objectD2Ev(m, v10)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
											} else {
												{
													m.ExcTag = uint32(v68)
													m.ExcVals[0] = uint64(v69)
													m.ExcPending = 1
												}
											}
											v75 = int32(m.ExcTag)
											v76 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v81 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
											} else {
												{
													m.ExcTag = uint32(v75)
													m.ExcVals[0] = uint64(v76)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN11Json_writer10end_objectEv(m, v48)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v91 = m.ExcPending
												if v91 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v94 = v42
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
												if v94 != 0 {
													F__ZN11Json_writer10end_objectEv(m, v94)
													mBase = m.M
													v98 = m.ExcPending
													if v98 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v104 = m.ExcPending
														if v104 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														m.G0 = v10 + int32(32)
														return
													}
												} else {
													m.G0 = v10 + int32(32)
													return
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
}
func F__ZL27write_log_convert_partitionP18st_lock_param_type(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	v8 = m.G0
	v10 = v8 - int32(1600)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = v14
	} else {
		v15 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v15
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v25 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v10+int32(16), int32(512), v21, v22, int32(8951523), int32(0))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m, v10+int32(544), l0, int32(0))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			v35 = F___pthread_mutex_lock(m, int32(27498744))
			mBase = m.M
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 44, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 52, 4)))
			v46 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v10+int32(1072), int32(512), v42, v43, int32(8951523), int32(0))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v48 = int32(1)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
				if v37&int32(8192) != 0 {
					v62 = v48
				} else {
					v62 = int32(2)
				}
				v63 = F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m, v49, v10+int32(12), v10+int32(16), v10+int32(1072), int32(0), v62)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v50
					if v63 != 0 {
						v78 = F___pthread_mutex_unlock(m, int32(27498744))
						mBase = m.M
						v79 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v79
						F_my_error(m, int32(1565), v79, v79)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							v86 = v48
							m.G0 = v10 + int32(1600)
							return v86
						}
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
						v72 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v68, int32(0), v12+int32(4))
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							if v72 != 0 {
								v78 = F___pthread_mutex_unlock(m, int32(27498744))
								mBase = m.M
								v79 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v79
								F_my_error(m, int32(1565), v79, v79)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									v86 = v48
									m.G0 = v10 + int32(1600)
									return v86
								}
							} else {
								v75 = F___pthread_mutex_unlock(m, int32(27498744))
								mBase = m.M
								v86 = int32(0)
								m.G0 = v10 + int32(1600)
								return v86
							}
						}
					}
				}
			}
		}
	}
}
