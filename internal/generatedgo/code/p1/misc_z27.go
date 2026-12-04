package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int64
	_ = v20
	var v24 int64
	_ = v24
	var v32 int32
	_ = v32
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v76 int64
	_ = v76
	var v79 int32
	_ = v79
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int64
	_ = v189
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v236 int32
	_ = v236
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v244 int64
	_ = v244
	var v247 int64
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	v13 = m.G0
	v15 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
	if v15&int32(1) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8))) = int64(0)
	return
L2:
	;
	return
L3:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 8))) = v20 + int64(1)
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
	if v15&int32(2) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v240 = int64(base.Ui64(v24)>>(uint(int64(4))%64)) + int64(16)
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744936, 0, 8)))
	if base.Ui64(v240) < base.Ui64(v242) {
		goto L59
	} else {
		goto L60
	}
L5:
	;
	if v15&int32(4) != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v37 = base.I64_div_u_s(v24, int64(10))
	if v15&int32(8) != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
	if v32 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v49 = int32(1)
	goto L12
L11:
	;
	v42 = int32(0)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744932, 0, 1))))
	v49 = base.B2i32(v15&int32(16) == v42) & base.B2i32(v45 != v42)
	goto L12
L12:
	;
	if v49 == int32(0) {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	if base.Ui64(v20) <= base.Ui64(v37) {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v55 = F_strstr(m, v53, int32(8573973))
	mBase = m.M
	if v55 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	goto L16
L16:
	;
	v58 = F___pthread_mutex_lock(m, int32(27569548))
	mBase = m.M
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4)))
	if v60 == v62 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L57
	} else {
		goto L58
	}
L19:
	;
	v218 = F___pthread_mutex_unlock(m, int32(27569548))
	mBase = m.M
	goto L1
L20:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569544, 0, 4)))
	if base.Ui32(v62) < base.Ui32(v95) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v66 = v60
	goto L22
L22:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8)))
	if v56 != v76 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v62 != v66 {
		goto L19
	} else {
		goto L28
	}
L24:
	;
	v79 = v66 + int32(16)
	if v79 != v62 {
		v66 = v79
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	goto L20
L28:
	;
	goto L20
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4))) = v196
	v206 = F___pthread_mutex_unlock(m, int32(27569548))
	mBase = m.M
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569628, 0, 4)))
	if v208 == int32(0) {
		goto L1
	} else {
		goto L55
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8))) = v56
	v196 = v62 + int32(16)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v102 = v62 - v60
	v106 = v102>>(uint(int32(4))%32) + int32(1)
	if base.Ui32(int32(268435456)) <= base.Ui32(v106) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L18
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v112 = v95 - v60
	v114 = v112 >> (uint(int32(3)) % 32)
	if base.Ui32(v106) < base.Ui32(v114) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	v116 = v114
	goto L39
L38:
	;
	v116 = v106
	goto L39
L39:
	;
	if base.Ui32(int32(2147483632)) <= base.Ui32(v112) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v119 = int32(268435455)
	goto L42
L41:
	;
	v119 = v116
	goto L42
L42:
	;
	v120 = F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L18
	} else {
		goto L43
	}
L43:
	;
	v122 = v102 + v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8))) = v56
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4)))
	v131 = v122 + (v127 - v129)
	v133 = v122 + int32(16)
	if v129 != v127 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v139 = v131
	v140 = v127
	goto L47
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569544, 0, 4))) = v120 + v119<<(uint(int32(4))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569540, 0, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569536, 0, 4))) = v131
	if v127 == int32(0) {
		v196 = v133
		goto L29
	} else {
		goto L50
	}
L47:
	;
	v150 = int32(0)
	base.Simd_p_fx0(m, v140, v139)
	v154 = int32(16)
	v157 = v140 + v154
	if v157 != v129 {
		v139 = v139 + v154
		v140 = v157
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	goto L48
L50:
	;
	if v127 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v196 = v133
	goto L29
L52:
	;
	F_dlfree(m, v127)
	mBase = m.M
	goto L51
L53:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v182 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v186 = F_malloc_usable_size(m, v127)
	mBase = m.M
	v189 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v186))
	goto L52
L55:
	;
	v211 = int32(0)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	m.T0[v214].(func(*base.Module, int32, int32, int32))(m, v208, v211, v211)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L18
	} else {
		goto L56
	}
L56:
	;
	goto L1
L57:
	;
	return
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v244 = v240
	goto L61
L60:
	;
	v244 = v242
	goto L61
L61:
	;
	if v242 == int64(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v247 = v240
	goto L64
L63:
	;
	v247 = v244
	goto L64
L64:
	;
	if base.Ui64(v20) <= base.Ui64(v247) {
		goto L2
	} else {
		goto L65
	}
L65:
	;
	v249 = F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m, l1, l0)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L57
	} else {
		goto L66
	}
L66:
	;
	goto L2
}
func F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v16 = v9
	goto L4
L2:
	;
	goto L3
L3:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	if v55 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v28 = int32(20)
	v30 = v26 + v27*v28
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))))
	v33 = v31 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))) = uint8(v33)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v25 - v35 + v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v22 + v35 - v28
	v45 = v16 + int32(12)
	if base.Ui32(v45) < base.Ui32(v9+v8*int32(12)) {
		v16 = v45
		goto L4
	} else {
		goto L6
	}
L5:
	;
	goto L3
L6:
	;
	goto L5
L7:
	;
	v59 = v55
	goto L10
L8:
	;
	goto L9
L9:
	;
	return
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v54, v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	return
L13:
	;
	if v63 != 0 {
		v59 = v63
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
}
func F__Z27fsp_binlog_tablespace_closey(m *base.Module, l0 int64) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v181 int64
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int64
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int64
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int64
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int64
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m, v14, l0, int32(-1))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	v20 = base.I32_wrap_i64(l0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v20&int32(1)*int32(28))), 108, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v29 = F___pthread_mutex_lock(m, v19)
	mBase = m.M
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 8)))
	if v30 == l0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	F__Z24log_buffer_flush_to_diskb(m, int32(1))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L1
	} else {
		goto L42
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8487119), int32(8704502), int32(644))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L41
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892274), int32(8704502), int32(635))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L1
	} else {
		goto L40
	}
L6:
	;
	v33 = v19 + int32(88)
	v36 = base.I32_wrap_i64(l0) & int32(1)
	v39 = v33 + v36*int32(28)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v40 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8542803), int32(8704502), int32(629))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L1
	} else {
		goto L39
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42<<(uint(int32(2))%32))), 0, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 5, 1))))
	if v47 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	if v62 != int32(-1) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	if v40 != int32(1) {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 6, 1))))
	if v50&int32(1) == int32(0) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+base.B2i32(v36 == int32(0))*int32(28))), 8, 4)))
	if v60 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 156, 1))))
	if v65 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 80, 8))) = l0 + int64(1)
	v151 = F___pthread_mutex_unlock(m, v19)
	mBase = m.M
	goto L3
L19:
	;
	goto L22
L20:
	;
	v90 = v62
	goto L21
L21:
	;
	v98 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 156, 1))) = uint8(v98)
	v100 = F___pthread_mutex_unlock(m, v19)
	mBase = m.M
	v102 = F_my_sync(m, v90, int32(16))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L1
	} else {
		goto L26
	}
L22:
	;
	v83 = F___pthread_cond_timedwait(m, v19+int32(28), v19, int32(0))
	mBase = m.M
	goto L24
L23:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v90 = v85
	goto L21
L24:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 156, 1))))
	if v84 != 0 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	if v102 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v104 = F___pthread_mutex_lock(m, v19)
	mBase = m.M
	F__ZN20fsp_binlog_page_fifo14free_page_listEy(m, v19, l0)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 156, 1))) = uint8(v107)
	v110 = v19 + int32(28)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	if v112 == v107 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L18
L30:
	;
	v116 = F___private_cond_signal(m, v110, int32(-1))
	mBase = m.M
	goto L29
L31:
	;
	goto L32
L32:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
	if v117 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v119 = v19 + int32(36)
	goto L36
L34:
	;
	goto L35
L35:
	;
	goto L29
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v126 = base.AtomicRmwCmpxchg32(m, v119, int32(0), v122, v122+int32(1))
	if v122 != v126 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	F___wasilibc_futex_wake_wasix(m, v119, int32(2147483647))
	mBase = m.M
	goto L35
L38:
	;
	goto L37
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
	v170 = int32(3)
	v173 = v20 & v170 << (uint(v170) % 32)
	v174 = int32(27589568)
	v175 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v173, int32(27589568), 8)))))
	v177 = base.I64_extend_i32_u(v26 << (uint(v28) % 32))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v173, int32(27589568), 8))), uint64(v177))
	v181 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v173, int32(27589536), 8)))))
	if base.Ui64(v181) < base.Ui64(v175) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v183 = m.G0
	v185 = v183 - int32(1408)
	m.G0 = v185
	v188 = int32(3)
	v191 = base.I32_wrap_i64(l0) & v188 << (uint(v188) % 32)
	v193 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v191, int32(27589536), 8)))))
	if base.Ui64(v175) <= base.Ui64(v193) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	return
L46:
	;
	m.G0 = v185 + int32(1408)
	goto L45
L47:
	;
	v200 = F__ZN23ha_innodb_binlog_readerC2Ebyy(m, v185+int32(8), int32(1), l0, v193)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v203 = v200 + int32(40)
	goto L49
L49:
	;
	goto L53
L51:
	;
	v273 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 124, 1))) = uint8(v273)
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 8))) = v275
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 60, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 56, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 16, 8))) = base.I64_extend_i32_u(v277 + v278<<(uint(v280)%32))
	goto L49
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = int32(16875576)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1336, 4)))
	if v235 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L53:
	;
	v216 = int32(0)
	v218 = F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec(m, v200, v216, v216)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v226 = int32(m.ExcTag)
	v227 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v185
	v230 = F__ZN23ha_innodb_binlog_readerD2Ev(m, v200)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L1
	} else {
		goto L59
	}
L56:
	;
	v221 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v191+int32(27589536), int32(0), 8)))))
	if base.Ui64(v175) <= base.Ui64(v221) {
		goto L52
	} else {
		goto L57
	}
L57:
	;
	F__ZN19binlog_chunk_reader4seekEyy(m, v203, l0, v221)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L51
L59:
	;
	{
		m.ExcTag = uint32(v226)
		m.ExcVals[0] = uint64(v227)
		m.ExcPending = 1
	}
	goto L1
L60:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 128, 4)))
	if v248 != v200+int32(144) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	F_dlfree(m, v235)
	mBase = m.M
	goto L60
L62:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v239 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v243 = F_malloc_usable_size(m, v235)
	mBase = m.M
	v246 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v243))
	goto L61
L64:
	;
	goto L67
L65:
	;
	goto L66
L66:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v203)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L1
	} else {
		goto L72
	}
L67:
	;
	F_my_free(m, v248)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L66
L69:
	;
	m.ExcPending = 0
	m.G0 = v185
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L1
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = int32(16875908)
	goto L73
L73:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 32, 4)))
	F_my_free(m, v264)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	m.ExcPending = 0
	m.G0 = v185
	F__ZSt9terminatev(m)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L1
	} else {
		goto L77
	}
L76:
	;
	goto L46
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z27join_read_next_same_or_nullP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 548, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 576, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 4)))
	v12 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v7, v8, v10, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v63 = v12
			return v63
		} else {
			if v12 == int32(137) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 472, 4))) = int32(1)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 548, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 616, 4)))
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
				if v31 != 0 {
					v63 = int32(-1)
					return v63
				} else {
					v32 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v32)
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4)))
					v36 = int32(0)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 576, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 564, 4)))
					if v40 != 0 {
						v42 = int32(1)
						v53 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v40-v42))%64))^int32(-1))<<(uint(v42)%32) | v42
					} else {
						v53 = v36
					}
					v55 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v38, v35, v39, v53, int32(0))
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						if v55 == int32(0) {
							v63 = v36
							return v63
						} else {
							v59 = F__Z12report_errorP5TABLEi(m, v34, v55)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								v63 = v59
								return v63
							}
						}
					}
				}
			} else {
				v22 = F__Z12report_errorP5TABLEi(m, v6, v12)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if int32(0) <= v22 {
						v63 = v22
						return v63
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 548, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 616, 4)))
						v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
						if v31 != 0 {
							v63 = int32(-1)
							return v63
						} else {
							v32 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v32)
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4)))
							v36 = int32(0)
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 576, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 564, 4)))
							if v40 != 0 {
								v42 = int32(1)
								v53 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v40-v42))%64))^int32(-1))<<(uint(v42)%32) | v42
							} else {
								v53 = v36
							}
							v55 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v38, v35, v39, v53, int32(0))
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								if v55 == int32(0) {
									v63 = v36
									return v63
								} else {
									v59 = F__Z12report_errorP5TABLEi(m, v34, v55)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										v63 = v59
										return v63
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
