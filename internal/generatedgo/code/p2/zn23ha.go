package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN23ha_innobase_inplace_ctxD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int64
	_ = v169
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v307 int32
	_ = v307
	v9 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16872152)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v12 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	goto L8
L4:
	;
	goto L3
L5:
	;
	F_dlfree(m, v12)
	mBase = m.M
	goto L4
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v16 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = F_malloc_usable_size(m, v12)
	mBase = m.M
	v23 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v20))
	goto L5
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v25 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L101
	} else {
		goto L102
	}
L11:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 8, 4)))
	if v263 != 0 {
		goto L90
	} else {
		goto L91
	}
L12:
	;
	goto L13
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4)))
	if v37 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L72
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
	if v38 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4)))
	v133 = int32(base.Ui32(v129)>>(uint(int32(20))%32)) & int32(1023)
	if v133 != 0 {
		goto L51
	} else {
		goto L52
	}
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L10
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v47 = v36 + int32(88)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 100, 4)))
	v49 = v37 + v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v50 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	if v56 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v48)), 0, 4))) = v52
	v56 = v52
	goto L23
L25:
	;
	goto L26
L26:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4))) = v54
	v56 = v54
	goto L23
L27:
	;
	v58 = v56 + v48
	goto L29
L28:
	;
	v58 = v47
	goto L29
L29:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = int64(0)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v63 - int32(1)
	goto L30
L30:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(164))), 0, 4)))
	goto L34
L33:
	;
	v76 = v37 + int32(188)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v79 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	goto L15
L38:
	;
	goto L37
L39:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
	if v82 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v86 = v37 + int32(200)
	goto L41
L41:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v94 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v90, v90|int32(-2147483648))
	if v90 != v94 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v97 = v37 + int32(196)
	goto L44
L43:
	;
	goto L42
L44:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v105 = base.AtomicRmwCmpxchg32(m, v97, int32(0), v101, v101+int32(1))
	if v101 != v105 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v107 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v97, v107)
	mBase = m.M
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v109&v107 == int32(0) {
		goto L38
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	v115 = v109
	goto L48
L48:
	;
	F___wait(m, v86, int32(0), v115)
	mBase = m.M
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v119&int32(2147483647) != 0 {
		v115 = v119
		goto L48
	} else {
		goto L50
	}
L49:
	;
	goto L38
L50:
	;
	goto L49
L51:
	;
	v137 = v133
	goto L54
L52:
	;
	v182 = v36
	goto L53
L53:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 340, 4)))
	if v188 != 0 {
		goto L67
	} else {
		goto L68
	}
L54:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 56, 4)))
	v145 = v137 - int32(1)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v145<<(uint(int32(5))%32))), 28, 4)))
	if v149 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v182 = v179
	goto L53
L56:
	;
	v151 = v149
	goto L59
L57:
	;
	goto L58
L58:
	;
	if v145 != 0 {
		v137 = v145
		goto L54
	} else {
		goto L66
	}
L59:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	if v151 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L58
L61:
	;
	if v158 != 0 {
		v151 = v158
		goto L59
	} else {
		goto L65
	}
L62:
	;
	F_dlfree(m, v151)
	mBase = m.M
	goto L61
L63:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v162 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v166 = F_malloc_usable_size(m, v151)
	mBase = m.M
	v169 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v166))
	goto L62
L65:
	;
	goto L60
L66:
	;
	goto L55
L67:
	;
	F__ZN5fts_tD2Ev(m, v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L10
	} else {
		goto L70
	}
L68:
	;
	v195 = v182
	goto L69
L69:
	;
	F__Z19dict_mem_table_freeP12dict_table_t(m, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L10
	} else {
		goto L71
	}
L70:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 340, 4))) = int32(0)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v195 = v194
	goto L69
L71:
	;
	goto L11
L72:
	;
	v199 = v37 + int32(236)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	if v202 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	F__Z19dict_mem_index_freeP12dict_index_t(m, v37)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L10
	} else {
		goto L89
	}
L75:
	;
	goto L73
L76:
	;
	goto L75
L77:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4)))
	if v205 == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v209 = v37 + int32(248)
	goto L79
L79:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	v217 = base.AtomicRmwCmpxchg32(m, v209, int32(0), v213, v213|int32(-2147483648))
	if v213 != v217 {
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v220 = v37 + int32(244)
	goto L82
L81:
	;
	goto L80
L82:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v228 = base.AtomicRmwCmpxchg32(m, v220, int32(0), v224, v224+int32(1))
	if v224 != v228 {
		goto L82
	} else {
		goto L84
	}
L83:
	;
	v230 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v220, v230)
	mBase = m.M
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	if v232&v230 == int32(0) {
		goto L76
	} else {
		goto L85
	}
L84:
	;
	goto L83
L85:
	;
	v238 = v232
	goto L86
L86:
	;
	F___wait(m, v209, int32(0), v238)
	mBase = m.M
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	if v242&int32(2147483647) != 0 {
		v238 = v242
		goto L86
	} else {
		goto L88
	}
L87:
	;
	goto L76
L88:
	;
	goto L87
L89:
	;
	goto L13
L90:
	;
	v265 = v263
	goto L93
L91:
	;
	goto L92
L92:
	;
	v284 = l0 + int32(208)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v285 != 0 {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v262, v265)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L10
	} else {
		goto L95
	}
L94:
	;
	goto L92
L95:
	;
	if v272 != 0 {
		v265 = v272
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	return l0
L98:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v284, v286)
	mBase = m.M
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v284, v288)
	mBase = m.M
	F___wrap_free(m, v285)
	mBase = m.M
	goto L100
L99:
	;
	goto L100
L100:
	;
	goto L97
L101:
	;
	return int32(0)
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN23ha_seq_group_by_handler8next_rowEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	v10 = int32(137)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v11 != int32(1) {
		v107 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v107
L2:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if v14 != int64(0) {
		v107 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if v17 == int64(0) {
		v107 = v10
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1296, 4)))
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 8)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 8)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 8)))
	v35 = base.I64_div_u_s(v28+(v29+(v30^int64(-1))), v28)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v37 == v25 {
		v107 = v25
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v46 = v37
	v50 = v44
	v52 = v36
	goto L6
L6:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 868, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v107 = v25
	goto L1
L8:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	if v90 != 0 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 72, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int64, int32) int32)(m, v54, v82, int32(1))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L18
	}
L10:
	;
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 8)))
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 8)))
	v82 = v74*v35 + int64(base.Ui64((v35-int64(1))*v35*v76)>>(uint(int64(1))%64))
	goto L9
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 84, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 248, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, v62)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L12
	} else {
		goto L14
	}
L12:
	;
	return int32(0)
L13:
	;
	switch v57 {
	case 0:
		goto L11
	default:
		goto L8
	case 2:
		goto L10
	}
L14:
	;
	if v65 == int32(0) {
		v82 = v35
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 348, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32) int32)(m, v62)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	if v72 != 0 {
		v82 = int64(0)
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v82 = v35
	goto L9
L18:
	;
	goto L8
L19:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 102, 1))))
	v95 = v91 & (v92 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v95)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	if v100 != 0 {
		v46 = v100
		v50 = v50 + int32(4)
		v52 = v99
		goto L6
	} else {
		goto L22
	}
L22:
	;
	goto L7
}
