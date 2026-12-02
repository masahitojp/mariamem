package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL17alter_close_tableP18st_lock_param_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v8 = v5
	goto L2
L1:
	;
	return v65
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	v12 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(400)
	m.G0 = v16
	v18 = int32(192)
	v19 = F_strmake(m, v16, v10, v18)
	mBase = m.M
	v23 = F_strmake(m, v19+int32(1), v11, v18)
	mBase = m.M
	if v8 == v12 {
		v44 = v12
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v65 = int32(0)
	goto L1
L4:
	;
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	m.G0 = v16 + int32(400)
	goto L4
L6:
	;
	v28 = v23 - v16 + int32(1)
	v29 = v8
	goto L7
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 340, 4)))
	if v35 != v28 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v44 = v12
	goto L5
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if v39 != 0 {
		v29 = v39
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4)))
	v38 = F_memcmp(m, v37, v16, v28)
	mBase = m.M
	if v38 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v44 = v29
	goto L5
L12:
	;
	goto L8
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 476, 4)))
	if v48 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	goto L3
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v50 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, l0, v49, v44)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if v60 != 0 {
		v8 = v60
		goto L2
	} else {
		goto L24
	}
L19:
	;
	return int32(0)
L20:
	;
	if v50 != 0 {
		v65 = v50
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v55 = F__ZN7handler8ha_closeEv(m, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if v55 != 0 {
		v65 = v55
		goto L1
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 476, 4))) = int32(0)
	goto L18
L24:
	;
	goto L15
}
func F__ZL17build_equal_itemsP4JOINP4ItemP10COND_EQUALP4ListI10TABLE_LISTEbPS4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v8 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v8
	if l1 == v8 {
		v27 = l2
		v28 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l3 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 304, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v10, l2, l6, l5)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v21 == int32(0) {
		v27 = l2
		v28 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = l2
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v27 = v25
	v28 = v17
	goto L1
L6:
	;
	return v28
L7:
	;
	if l4 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v32 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v36 = v31
	v40 = v32
	goto L10
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4)))
	if v44 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L6
L12:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v72 != 0 {
		v36 = v71
		v40 = v72
		goto L10
	} else {
		goto L21
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 600, 4)))
	v48 = int32(0)
	v52 = F__ZL17build_equal_itemsP4JOINP4ItemP10COND_EQUALP4ListI10TABLE_LISTEbPS4_b(m, l0, v44, v27, v47, v48, v40+int32(116), v48)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4))) = v52
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10300, 4)))
	if v55 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 4)))
	if v58 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 600, 4)))
	if v62 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v65 = v64
	goto L19
L18:
	;
	v65 = v40
	goto L19
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 44, 4)))
	F__Z15trace_conditionP3THDPKcS2_P4ItemS2_(m, v59, int32(8519499), int32(8477953), v52, v66)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	goto L12
L21:
	;
	goto L11
}
func F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v206 int64
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v281 int32
	_ = v281
	v14, v14__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	if l3 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8870072), int32(8702557), int32(1285))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L19
	} else {
		goto L64
	}
L2:
	;
	m.G0 = v17 + int32(32)
	return
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v28 = int32(0)
	v29 = v26
	goto L5
L4:
	;
	if v28 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v32 != v25 {
		v28 = v32
		v29 = v32
		goto L5
	} else {
		goto L7
	}
L6:
	;
	goto L4
L7:
	;
	goto L6
L8:
	;
	v39 = v28
	goto L11
L9:
	;
	goto L10
L10:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v234 != 0 {
		goto L1
	} else {
		goto L58
	}
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568156, 0, 4)))
	if base.Ui32(v48) < base.Ui32(v50) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v194 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, l3, v39)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L19
	} else {
		goto L48
	}
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568152, 0, 4)))
	if base.Ui32(v53) < base.Ui32(v48) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v56 = v39 + int32(16)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v57 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v60 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v57, v17+int32(8), v56)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v67 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v64, v17+int32(24), v56)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L19
	} else {
		goto L23
	}
L19:
	;
	return
L20:
	;
	if v60 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 28, 4)))
	v140 = v138 + int32(8)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	if v141 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L23:
	;
	if v67 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	v132 = v71
	goto L22
L25:
	;
	goto L26
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	v76 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v72, int32(40), int32(4))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v76
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(24))), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v90 = v86&int32(-8) + int32(8)
	v91 = v85 + v90
	if base.Ui32(v82) < base.Ui32(v91) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v95 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v73, v86+int32(1))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L19
	} else {
		goto L31
	}
L29:
	;
	v101 = v79
	v102 = v85
	v103 = v91
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(36))), 0, 4))) = v103
	v107 = v101 + v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	if v109 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(36))), 0, 4)))
	v101 = v95
	v102 = v99
	v103 = v99 + v90
	goto L30
L32:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	base.MemoryCopy(m, v107, v110, v109)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v112
	v115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v112)), 0, 1))) = uint8(v115)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v124 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v119, v17+int32(24), v17+int32(8))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L19
	} else {
		goto L35
	}
L35:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v126 + v127 + int32(216)
	v132 = v124
	goto L22
L36:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
	F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t(m, l0, v184, l2, v185)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L19
	} else {
		goto L47
	}
L37:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4)))
	if base.Ui32(v159) <= base.Ui32(v141) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
	if v144 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4)))
	v151 = v144 + v147*(v141-int32(1))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 32, 1))))
	if v152 != 0 {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 24, 4)))
	if base.Ui32(int32(65536)) < base.Ui32(v153) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 8)))
	if base.Ui64(v156) <= base.Ui64(l2) {
		v184 = v151
		goto L36
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v138)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L19
	} else {
		goto L46
	}
L44:
	;
	v164 = v141
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v164 + int32(1)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4)))
	v171 = v168 + v169*v164
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 8))) = int64(0)
	v174, v174__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v171, int32(16), v174, v174__h)
	base.Simd_p_v128_store(m, v171, int32(0), v14, v14__h)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v179 + int32(40)
	v184 = v171
	goto L36
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v164 = v163
	goto L45
L47:
	;
	goto L13
L48:
	;
	if v194 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v214 = int32(0)
	v215 = v212
	goto L54
L50:
	;
	F_dlfree(m, v194)
	mBase = m.M
	goto L49
L51:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v199 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v203 = F_malloc_usable_size(m, v194)
	mBase = m.M
	v206 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v203))
	goto L50
L53:
	;
	if v214 != 0 {
		v39 = v214
		goto L11
	} else {
		goto L57
	}
L54:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if v218 != v211 {
		v214 = v218
		v215 = v218
		goto L54
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	goto L55
L57:
	;
	goto L12
L58:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4)))
	if base.Ui32(v237) <= base.Ui32(v236) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v235)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L19
	} else {
		goto L62
	}
L60:
	;
	v242 = v236
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4))) = v242 + int32(1)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4)))
	v249 = v246 + v247*v242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 4))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8))) = l2
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v252 + int32(16)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 40, 8)))
	if base.Ui64(l2) <= base.Ui64(v257) {
		goto L2
	} else {
		goto L63
	}
L62:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4)))
	v242 = v241
	goto L61
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 40, 8))) = l2
	goto L2
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL17i_s_stopword_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637264, 0, 4)))
	if v10 == v4 {
		v49 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v49
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
	v19 = v10
	v20 = int32(18637268)
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v49 = int32(0)
	goto L1
L5:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 102, 1))))
	v29 = v25 & (v26 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v29)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v31 = int32(1)
	v32 = F_strlen(m, v19)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v23, v19, v32, v34)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v37 != 0 {
		v49 = v31
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v41 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v13)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	if v41 != 0 {
		v49 = v31
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v43 != 0 {
		v19 = v43
		v20 = v20 + int32(4)
		goto L3
	} else {
		goto L13
	}
L13:
	;
	goto L4
}
func F__ZL17i_s_stopword_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12594)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18745152)
	return int32(0)
}
func F__ZL17loc_on_close_freeP8st_mysql(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 432, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, v4)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if v5 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			m.T0[v11].(func(*base.Module, int32))(m, v5)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				v17 = base.AtomicRmwSub32(m, int32(0), int32(27477056), int32(1))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4)))
				F_my_free(m, v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4))) = int32(0)
					return
				}
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4)))
			F_my_free(m, v18)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4))) = int32(0)
				return
			}
		}
	}
}
func F__ZL17row_upd_clust_recmP10upd_node_tP12dict_index_tPtPP16mem_block_info_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(0)
	v21 = int32(2)
	v22 = l0 | v21
	v23 = int32(40)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v23)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v23)), 0, 4)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v32&v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732964), int32(8705500), int32(2420))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L8
	} else {
		goto L54
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8761507), int32(8705500), int32(2405))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L8
	} else {
		goto L53
	}
L3:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v180 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L4:
	;
	if v43 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v35 = F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t(m, v22, v31, l3, v30, v32, l5, l6)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v41 = F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t(m, v22, v31, v16+int32(12), l4, v30, v32, l5, v29, l6)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L8
	} else {
		goto L10
	}
L8:
	;
	return int32(0)
L9:
	;
	v43 = v35
	goto L4
L10:
	;
	v43 = v41
	goto L4
L11:
	;
	v172 = int32(0)
	goto L3
L12:
	;
	goto L13
L13:
	;
	v49 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	if v49 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v61 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v61 = int32(0)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739852, 0, 4)))
	v61 = base.B2i32(base.Ui32(v52+v54) < base.Ui32(int32(base.Ui32(v57)>>(uint(int32(2))%32))))
	goto L14
L18:
	;
	v172 = int32(42)
	goto L3
L19:
	;
	goto L20
L20:
	;
	F__ZN5mtr_t6commitEv(m, l6)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L8
	} else {
		goto L21
	}
L21:
	;
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 688, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 160, 4))) = v65
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 2))) = uint16(v65)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 712, 4))) = v65
	v82 = l6 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 176, 4))) = v82
	v85 = l6 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 168, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 164, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 172, 4))) = v82
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	v91 = v89 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v91)
	goto L22
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 37, 1))))
	if v94&int32(64) != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v108 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v31, int32(10), l6)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L8
	} else {
		goto L28
	}
L24:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))))
	v99 = v97 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 6, 1))) = uint8(v99)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 4)))
	if v102 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = v101
	goto L23
L28:
	;
	if v108 != 0 {
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v110 = int32(0)
	v113 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v110, int32(1024), v110)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	if v113 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4))) = v113
	goto L33
L32:
	;
	goto L33
L33:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v131 = int32(40)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v131)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v131)), 0, 4)))
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 72, 8)))
	v138 = F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m, l0|int32(10), v31, v16+int32(12), l4, v113, v16+int32(8), v129, v130, l5, v137, l6)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L8
	} else {
		goto L34
	}
L34:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v140 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if v138 != 0 {
		goto L1
	} else {
		goto L38
	}
L36:
	;
	v145 = v138
	goto L37
L37:
	;
	if v113 == int32(0) {
		v172 = v145
		goto L3
	} else {
		goto L40
	}
L38:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v143 = F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op(m, v31, v141, v140, l6, int32(2))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v145 = v143
	goto L37
L40:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
	if v148 == int32(0) {
		v172 = v145
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v152 = v148
	goto L42
L42:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v113, v152)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L8
	} else {
		goto L44
	}
L43:
	;
	v172 = v145
	goto L3
L44:
	;
	if v164 != 0 {
		v152 = v164
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	m.G0 = v16 + int32(16)
	return v172
L47:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	if v184 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v188 = v184
	goto L49
L49:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v183, v188)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L8
	} else {
		goto L51
	}
L50:
	;
	goto L46
L51:
	;
	if v200 != 0 {
		v188 = v200
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
	m.T0[v8].(func(*base.Module, int32))(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2488, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v6, v13, v14, v16, v18)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2488, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 84, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v6, v23, v24, v26, v28)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784384, 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784388, 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2488, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 84, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v6, v34, v36, v38, v40)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v45 = F_strlen(m, l3)
					mBase = m.M
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2488, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 84, 4)))
					v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v6, l3, v45, v47, v49)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 556, 4)))
						if v55 == int32(5) {
							v58 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 544, 8))) = v58
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 8))) = v58
							v62 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 17, 2))) = uint16(v62)
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 564, 1))))
							if v64 == v62 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 552, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 536, 8))) = int64(0)
							} else {
							}
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 688, 4)))
							v72 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 80, 4))) = v72
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 1))) = uint8(v72)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 560, 4)))
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 564, 1))))
							if v78 != 0 {
								v79 = v76
							} else {
								v79 = v72
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 556, 4))) = v79
						} else {
						}
						v81 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
						if v83 == int32(2) {
							F__ZN3THD12reset_killedEv(m, l0)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								v88 = m.G1
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = int32(0)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
								v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v6)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									if v98 != 0 {
										v100 = int32(-1)
									} else {
										v100 = int32(1)
									}
									return v100
								}
							}
						} else {
							v88 = m.G1
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = int32(0)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
							v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v6)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								if v98 != 0 {
									v100 = int32(-1)
								} else {
									v100 = int32(1)
								}
								return v100
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL17set_known_optionsP21st_lex_server_options(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v121 int32
	_ = v121
	var v148 int32
	_ = v148
	var v166 int32
	_ = v166
	var v169 int64
	_ = v169
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v377 int32
	_ = v377
	var v388 int32
	_ = v388
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v510 int64
	_ = v510
	var v513 int64
	_ = v513
	var v519 int64
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v553 int32
	_ = v553
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v595 int64
	_ = v595
	var v603 int64
	_ = v603
	var v609 int64
	_ = v609
	var v622 int64
	_ = v622
	var v631 int64
	_ = v631
	var v643 int64
	_ = v643
	var v645 int32
	_ = v645
	var v678 int64
	_ = v678
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v701 int32
	_ = v701
	var v709 int32
	_ = v709
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v12 == v2 {
		v709 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v709
L2:
	;
	v16 = v12
	goto L4
L3:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8724561)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v692
	F_my_error(m, int32(1912), int32(0), v9)
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L144
	} else {
		goto L145
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v21 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v709 = int32(0)
	goto L1
L6:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v690 != 0 {
		v16 = v690
		goto L4
	} else {
		goto L143
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v27 = int32(0)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16834384, 8, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 == v27 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v183 = v181 + v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v183
	v186 = v9 + int32(8)
	v188 = v9 + int32(12)
	v201 = m.G0
	v203 = v201 - int32(16)
	if v186 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L9:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v179
	goto L6
L10:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v177
	goto L6
L11:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = v175
	goto L6
L12:
	;
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v173
	goto L6
L13:
	;
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v171
	goto L6
L14:
	;
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8))) = v169
	goto L6
L15:
	;
	switch v166 - int32(1) {
	case 0:
		goto L14
	case 1:
		goto L13
	case 2:
		goto L12
	case 3:
		goto L11
	case 4:
		goto L10
	case 5:
		goto L9
	case 6:
		goto L8
	default:
		goto L6
	}
L16:
	;
	v166 = v148
	goto L15
L17:
	;
	v148 = v49 + int32(1)
	goto L16
L18:
	;
	goto L36
L19:
	;
	if v26 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v44 = v37
	v48 = v36 + int32(4)
	v49 = v27
	goto L23
L21:
	;
	goto L22
L22:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 48, 4)))
	v68 = v37
	v72 = int32(1)
	goto L27
L23:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v56 == int32(0) {
		goto L17
	} else {
		goto L25
	}
L24:
	;
	goto L18
L25:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v59 != 0 {
		v44 = v59
		v48 = v48 + int32(4)
		v49 = v49 + int32(1)
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v81 = v68
	v85 = v25
	v91 = v26
	goto L30
L28:
	;
	goto L18
L29:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v72<<(uint(int32(2))%32))), 0, 4)))
	if v121 != 0 {
		v68 = v121
		v72 = v72 + int32(1)
		goto L27
	} else {
		goto L35
	}
L30:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v93)), 0, 1))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v96)), 0, 1))))
	if v95 != v98 {
		goto L29
	} else {
		goto L32
	}
L31:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v26)), 0, 1))))
	if v106 == int32(0) {
		v148 = v72
		goto L16
	} else {
		goto L34
	}
L32:
	;
	v100 = int32(1)
	v105 = v91 - v100
	if v105 != 0 {
		v81 = v81 + v100
		v85 = v85 + v100
		v91 = v105
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	goto L29
L35:
	;
	goto L28
L36:
	;
	goto L38
L38:
	;
	goto L40
L40:
	;
	goto L41
L41:
	;
	v166 = int32(0)
	goto L15
L42:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if int32(0) < v679 {
		goto L3
	} else {
		goto L140
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4))) = v181
	v678 = int64(0)
	goto L42
L44:
	;
	if v305&int32(255) == int32(45) {
		goto L63
	} else {
		goto L64
	}
L45:
	;
	v298 = v203 + int32(12)
	v300 = v220
	v302 = v222
	v305 = v225
	v312 = v220 + int32(65535)
	goto L44
L46:
	;
	v207 = v203 + int32(12)
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	if v208 == int32(0) {
		v645 = v207
		goto L43
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	if base.Ui32(v245) <= base.Ui32(v181) {
		v279 = v181
		goto L54
	} else {
		goto L55
	}
L49:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v220 = v181
	v222 = v181 + int32(65535)
	v225 = v208
	goto L50
L50:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(1)+v225&int32(255))), 0, 1))))
	if v235&int32(8) == int32(0) {
		goto L45
	} else {
		goto L52
	}
L51:
	;
	v645 = v207
	goto L43
L52:
	;
	v240 = int32(1)
	v243 = v220 + v240
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if v244 != 0 {
		v220 = v243
		v222 = v222 + v240
		v225 = v244
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	if v279 == v245 {
		v645 = v186
		goto L43
	} else {
		goto L60
	}
L55:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v254 = v181
	goto L56
L56:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(1)+v266)), 0, 1))))
	if v268&int32(8) == int32(0) {
		v279 = v254
		goto L54
	} else {
		goto L58
	}
L57:
	;
	v279 = v245
	goto L54
L58:
	;
	v274 = v254 + int32(1)
	if v274 != v245 {
		v254 = v274
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))))
	v298 = v186
	v300 = v279
	v302 = v245
	v305 = v292
	v312 = v245
	goto L44
L61:
	;
	if v346&int32(255) == int32(48) {
		goto L76
	} else {
		goto L77
	}
L62:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))))
	v345 = v339
	v346 = v344
	v347 = v341
	v348 = v343
	v349 = v342
	goto L61
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(-1)
	v320 = v300 + int32(1)
	if v320 == v312 {
		v645 = v298
		goto L43
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if v327 != int32(43) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v339 = v320
	v341 = int32(368547758)
	v342 = int32(8)
	v343 = int32(92233720)
	goto L62
L67:
	;
	v345 = v300
	v346 = v327
	v347 = int32(737095516)
	v348 = int32(184467440)
	v349 = int32(15)
	goto L61
L68:
	;
	goto L69
L69:
	;
	v334 = v300 + int32(1)
	if v334 == v312 {
		v645 = v298
		goto L43
	} else {
		goto L70
	}
L70:
	;
	v339 = v334
	v341 = int32(737095516)
	v342 = int32(15)
	v343 = int32(184467440)
	goto L62
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(34)
	if v305&int32(255) == int32(45) {
		goto L137
	} else {
		goto L138
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v529
	v622 = base.I64_extend_i32_u(v493)*int64(10) + base.I64_extend_i32_u(v450)*int64(10000000000) + base.I64_extend_i32_u(v522)&int64(255)
	if v305&int32(255) == int32(45) {
		goto L133
	} else {
		goto L134
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v496
	v603 = base.I64_extend_i32_u(v493) + base.I64_extend_i32_u(v450)*int64(1000000000)
	if v305&int32(255) == int32(45) {
		goto L130
	} else {
		goto L131
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v576
	if v305&int32(255) == int32(45) {
		goto L127
	} else {
		goto L128
	}
L75:
	;
	if base.Ui32(v312) < base.Ui32(v399) {
		goto L87
	} else {
		goto L88
	}
L76:
	;
	v354 = int32(0)
	if v345+int32(1) == v312 {
		v575 = v354
		v576 = v302
		goto L74
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v388 = v346 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v388&int32(255)) {
		v645 = v298
		goto L43
	} else {
		goto L86
	}
L79:
	;
	v360 = v345 + int32(10)
	goto L80
L80:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360-int32(9))), 0, 1))))
	if v377 == int32(48) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v399 = v360
	v403 = v354
	v414 = v360 - int32(9)
	goto L75
L82:
	;
	if v360-int32(8) != v312 {
		v360 = v360 + int32(1)
		goto L80
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	goto L81
L85:
	;
	v575 = v354
	v576 = v302
	goto L74
L86:
	;
	v399 = v345 + int32(9)
	v403 = v388 & int32(255)
	v414 = v345 + int32(1)
	goto L75
L87:
	;
	v416 = v312
	goto L89
L88:
	;
	v416 = v399
	goto L89
L89:
	;
	if v414 != v416 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v422 = v403
	v423 = v414
	goto L93
L91:
	;
	v450 = v403
	v451 = v414
	goto L92
L92:
	;
	if v451 == v312 {
		v575 = v450
		v576 = v451
		goto L74
	} else {
		goto L97
	}
L93:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	v437 = (v433 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v437) {
		v575 = v422
		v576 = v423
		goto L74
	} else {
		goto L95
	}
L94:
	;
	v450 = v442
	v451 = v444
	goto L92
L95:
	;
	v442 = v422*int32(10) + v437
	v444 = v423 + int32(1)
	if v444 != v416 {
		v422 = v442
		v423 = v444
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v463 = v451 + int32(9)
	if base.Ui32(v312) < base.Ui32(v463) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v465 = v312
	goto L100
L99:
	;
	v465 = v463
	goto L100
L100:
	;
	v466 = int32(0)
	v471 = v466
	v475 = v466
	goto L103
L101:
	;
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))))
	v522 = v520 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v522&int32(255)) {
		goto L73
	} else {
		goto L112
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v501
	v510 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v501-v451)<<(uint(int32(2))%32))), 8963936, 4))))
	v513 = base.I64_extend_i32_u(v503) + v510*base.I64_extend_i32_u(v450)
	if v305&int32(255) == int32(45) {
		goto L109
	} else {
		goto L110
	}
L103:
	;
	v483 = v471 + v451
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))))
	v488 = (v484 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v488) {
		v501 = v483
		v503 = v475
		goto L102
	} else {
		goto L105
	}
L104:
	;
	if v312 != v465 {
		goto L101
	} else {
		goto L107
	}
L105:
	;
	v493 = v475*int32(10) + v488
	v495 = v471 + int32(1)
	v496 = v451 + v495
	if v496 != v465 {
		v471 = v495
		v475 = v493
		goto L103
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	if v495 == int32(9) {
		goto L73
	} else {
		goto L108
	}
L108:
	;
	v501 = v496
	v503 = v493
	goto L102
L109:
	;
	v519 = int64(0) - v513
	goto L111
L110:
	;
	v519 = v513
	goto L111
L111:
	;
	v678 = v519
	goto L42
L112:
	;
	v527 = v495 + v451
	v529 = v527 + int32(1)
	if v529 == v312 {
		goto L72
	} else {
		goto L113
	}
L113:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	v533 = v531 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v533&int32(255)) {
		goto L72
	} else {
		goto L114
	}
L114:
	;
	v539 = v527 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v539
	if v539 != v312 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v553 = v533 + v522*int32(10)
	if v450 != v348 {
		goto L122
	} else {
		goto L123
	}
L116:
	;
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 1))))
	if base.Ui32((v542-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L71
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	if base.Ui32(v348) < base.Ui32(v450) {
		goto L71
	} else {
		goto L121
	}
L119:
	;
	if base.Ui32(v450) <= base.Ui32(v348) {
		goto L115
	} else {
		goto L120
	}
L120:
	;
	goto L71
L121:
	;
	goto L115
L122:
	;
	v678 = base.I64_extend_i32_u(v493)*int64(100) + base.I64_extend_i32_u(v450)*int64(100000000000) + base.I64_extend_i32_u(v553)&int64(255)
	goto L42
L123:
	;
	if base.Ui32(v347) < base.Ui32(v493) {
		goto L71
	} else {
		goto L124
	}
L124:
	;
	if v493 != v347 {
		goto L122
	} else {
		goto L125
	}
L125:
	;
	if base.Ui32(v349) < base.Ui32(v553&int32(255)) {
		goto L71
	} else {
		goto L126
	}
L126:
	;
	goto L122
L127:
	;
	v595 = base.I64_extend_i32_s(int32(0) - v575)
	goto L129
L128:
	;
	v595 = base.I64_extend_i32_u(v575)
	goto L129
L129:
	;
	v678 = v595
	goto L42
L130:
	;
	v609 = int64(0) - v603
	goto L132
L131:
	;
	v609 = v603
	goto L132
L132:
	;
	v678 = v609
	goto L42
L133:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v622) {
		goto L71
	} else {
		goto L136
	}
L134:
	;
	v631 = v622
	goto L135
L135:
	;
	v678 = v631
	goto L42
L136:
	;
	v631 = int64(0) - v622
	goto L135
L137:
	;
	v643 = int64(-9223372036854775807 - 1)
	goto L139
L138:
	;
	v643 = int64(-1)
	goto L139
L139:
	;
	v678 = v643
	goto L42
L140:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v682 != v183 {
		goto L3
	} else {
		goto L141
	}
L141:
	;
	if base.Ui64(int64(2147483647)) < base.Ui64(v678) {
		goto L3
	} else {
		goto L142
	}
L142:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v678)
	goto L6
L143:
	;
	goto L5
L144:
	;
	return int32(0)
L145:
	;
	v709 = int32(1)
	goto L1
}
