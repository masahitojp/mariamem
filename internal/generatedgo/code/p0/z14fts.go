package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z14fts_init_indexP12dict_table_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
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
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = F___pthread_mutex_lock(m, v18)
	mBase = m.M
	goto L3
L2:
	;
	goto L3
L3:
	;
	v23 = v18 + int32(28)
	v24 = F___pthread_mutex_lock(m, v23)
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
	if v25 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v28 = F__ZL19fts_get_docs_createP11fts_cache_t(m, v18)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v31 = F___pthread_mutex_unlock(m, v23)
	mBase = m.M
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	v35 = v33 & int32(1)
	if v35 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	return
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4))) = v28
	goto L6
L9:
	;
	m.G0 = v15 + int32(16)
	return
L10:
	;
	if v203 != 0 {
		goto L65
	} else {
		goto L66
	}
L11:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8421124), int32(8702557), int32(5469))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L7
	} else {
		goto L64
	}
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8649614), int32(8702557), int32(4545))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L7
	} else {
		goto L63
	}
L13:
	;
	if l1 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L14:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v36
	if v36 == int64(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v40 = F__Z10trx_createv(m)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L18
	}
L16:
	;
	v64 = v36
	goto L17
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(8))), 0, 4)))
	if v68 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	F__Z22trx_start_internal_lowP5trx_tb(m, v40, int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L7
	} else {
		goto L19
	}
L19:
	;
	v47 = F__ZL22fts_read_synced_doc_idPK12dict_table_tPyP5trx_t(m, l0, v15+int32(8), v40)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v40)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	F__ZN5trx_t4freeEv(m, v40)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	if v47 != 0 {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	if v53 == int64(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 8))) = v60
	v64 = v60
	goto L17
L25:
	;
	v60 = int64(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v58 = v53 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v58
	v60 = v58
	goto L24
L28:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	v144 = v142 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v144)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
	v148 = v146 + int32(8)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v149 == int32(0) {
		goto L13
	} else {
		goto L43
	}
L29:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v71 == int32(0) {
		goto L11
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 176, 1))))
	if v81&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v77 = F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_(m, int32(0), v64, v71, int32(2), int32(12404), l0)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	goto L28
L34:
	;
	v84 = int32(0)
	v86 = int32(1)
	v88 = F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb(m, l0, v84, v84, v86, v86)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L7
	} else {
		goto L37
	}
L35:
	;
	v96 = v65
	goto L36
L36:
	;
	v100 = v96
	v103 = int32(0)
	goto L39
L37:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(8))), 0, 4)))
	if v93 == int32(0) {
		goto L28
	} else {
		goto L38
	}
L38:
	;
	v96 = v90
	goto L36
L39:
	;
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v115 = v112 + v113*v103
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v120 = F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_(m, int32(0), v111, v117, int32(2), int32(12405), v115)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L7
	} else {
		goto L41
	}
L40:
	;
	goto L28
L41:
	;
	v123 = v103 + int32(1)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(8))), 0, 4)))
	if base.Ui32(v123) < base.Ui32(v127) {
		v100 = v124
		v103 = v123
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v155 = int32(0)
	v161 = v149
	goto L44
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4)))
	v168 = v165 + v166*v155
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	if v169 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L13
L46:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v170 == int32(0) {
		goto L12
	} else {
		goto L49
	}
L47:
	;
	v178 = v161
	goto L48
L48:
	;
	v180 = v155 + int32(1)
	if base.Ui32(v180) < base.Ui32(v178) {
		v155 = v180
		v161 = v178
		goto L44
	} else {
		goto L51
	}
L49:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v169)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L7
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = int32(0)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v178 = v177
	goto L48
L51:
	;
	goto L45
L52:
	;
	v196 = F___pthread_mutex_unlock(m, v18)
	mBase = m.M
	goto L54
L53:
	;
	goto L54
L54:
	;
	if v35 != 0 {
		goto L9
	} else {
		goto L55
	}
L55:
	;
	goto L56
L56:
	;
	v199 = int32(0)
	v203 = base.AtomicRmwCmpxchg32(m, int32(18739648), v199, v199, int32(2147483647))
	goto L60
L59:
	;
	goto L10
L60:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L7
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	F__Z22fts_optimize_add_tableP12dict_table_t(m, l0)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L7
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	goto L70
L70:
	;
	v222 = int32(18739648)
	goto L74
L71:
	;
	goto L9
L73:
	;
	goto L71
L74:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v234 = int32(1)
	v238 = v233 & int32(2147483647)
	if v238 != v234 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v245 != 0 {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v241 = v233 - v234
	goto L78
L77:
	;
	v241 = int32(0)
	goto L78
L78:
	;
	if v238 != int32(2147483647) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v245 = v241
	goto L81
L80:
	;
	v245 = int32(0)
	goto L81
L81:
	;
	v247 = base.AtomicRmwCmpxchg32(m, v222, int32(0), v233, v245)
	if v247 != v233 {
		goto L74
	} else {
		goto L82
	}
L82:
	;
	goto L75
L83:
	;
	goto L73
L84:
	;
	v249 = int32(0)
	if base.B2i32(v232 == v249)&base.B2i32(v249 <= v233) != 0 {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	F___wasilibc_futex_wake_wasix(m, v222, v238)
	mBase = m.M
	goto L83
}
