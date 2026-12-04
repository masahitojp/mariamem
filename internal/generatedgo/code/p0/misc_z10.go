package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z10field_convP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v11 == v12 {
				v29 = v3
				return v29
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 152, 4)))
				v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					if v16 == int32(0) {
						v29 = v3
						return v29
					} else {
						base.MemoryCopy(m, v11, v12, v16)
						return int32(0)
					}
				}
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v29 = v25
				return v29
			}
		}
	}
}
func F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v59 int32
	_ = v59
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v14 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v59
L5:
	;
	v21 = v14
	v22 = int32(4)
	v23 = int32(1)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v59 = int32(0)
	goto L4
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v22-int32(4))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l3, v21, v28, l1, l2, int32(0))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	if v32 == int32(0) {
		v59 = v23
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v22)), 0, 4)))
	if v44 != 0 {
		v21 = v44
		v22 = v22 + int32(4)
		v23 = v23 + int32(1)
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
}
func F__Z10fts_commitP5trx_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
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
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int64
	_ = v141
	var v148 int64
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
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
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v320 int32
	_ = v320
	var v340 int32
	_ = v340
	v2 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1596, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v24 = v2
	v25 = v22
	goto L2
L1:
	;
	goto L6
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v28 != v21 {
		v24 = v28
		v25 = v28
		goto L2
	} else {
		goto L4
	}
L3:
	;
	goto L1
L4:
	;
	goto L3
L5:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L6:
	;
	v31 = v2
	v37 = v24
	goto L9
L8:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L147
	} else {
		goto L148
	}
L9:
	;
	if v31 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	m.G0 = v14 + int32(48)
	return
L11:
	;
	goto L10
L12:
	;
	if v37 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v45 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 340, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	goto L17
L15:
	;
	v278 = int32(54)
	goto L16
L16:
	;
	goto L127
L17:
	;
	v52 = F__Z10trx_createv(m)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v60 = F__Z10rbt_createmPFiPKvS0_E(m, int32(24), int32(12409))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L22
	}
L19:
	;
	goto L8
L20:
	;
	F__Z22trx_start_internal_lowP5trx_tb(m, v52, int32(1))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	v63 = int32(0)
	goto L23
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(8))), 0, 4)))
	if base.Ui32(v63) < base.Ui32(v77) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v60
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v52
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 120, 4)))
	if v164 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L25:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	v82 = v79 + v80*v63
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4)))
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = v84
	v90 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v60, v14+int32(32), v14+int32(40))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L8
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
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v92 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v63 = v63 + int32(1)
	goto L23
L30:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4)))
	if int32(4) <= v96 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v83
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v148
	v154 = F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m, v60, v14+int32(32), v14+int32(8))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L8
	} else {
		goto L51
	}
L33:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8788516), int32(8702712), int32(2111))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L8
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if int32(4) <= v83 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L5
L37:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8788496), int32(8702712), int32(2112))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L8
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v111 = int32(4)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(v111)%32)+v83<<(uint(int32(2))%32)+int32(16859744))), 0, 4)))
	if v118 == v111 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L5
L41:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8788474), int32(8702712), int32(2115))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L8
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4))) = v118
	if v118 != int32(3) {
		goto L29
	} else {
		goto L45
	}
L44:
	;
	goto L5
L45:
	;
	v129 = F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m, v60, v95)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L8
	} else {
		goto L46
	}
L46:
	;
	if v129 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v63 = v63 + int32(1)
	goto L23
L48:
	;
	F_dlfree(m, v129)
	mBase = m.M
	goto L47
L49:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v134 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v138 = F_malloc_usable_size(m, v129)
	mBase = m.M
	v141 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v138))
	goto L48
L51:
	;
	goto L29
L52:
	;
	goto L55
L53:
	;
	goto L54
L54:
	;
	goto L68
L55:
	;
	v168 = v51 + int32(28)
	v169 = F___pthread_mutex_lock(m, v168)
	mBase = m.M
	goto L56
L56:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 120, 4)))
	if v170 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	goto L61
L59:
	;
	goto L60
L60:
	;
	goto L65
L61:
	;
	v173 = F__ZL19fts_get_docs_createP11fts_cache_t(m, v51)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 120, 4))) = v173
	goto L60
L63:
	;
	goto L8
L64:
	;
	goto L62
L65:
	;
	v177 = F___pthread_mutex_unlock(m, v168)
	mBase = m.M
	goto L66
L66:
	;
	goto L54
L68:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v186 = int32(0)
	v187 = v184
	goto L72
L69:
	;
	if v186 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L71:
	;
	goto L69
L72:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	if v190 != v183 {
		v186 = v190
		v187 = v190
		goto L72
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	goto L73
L75:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v52)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L8
	} else {
		goto L125
	}
L76:
	;
	v263 = int32(0)
	goto L75
L77:
	;
	goto L78
L78:
	;
	v195 = v186
	goto L79
L79:
	;
	v207 = v195 + int32(16)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 24, 4)))
	switch v208 {
	case 0:
		goto L84
	case 1:
		goto L85
	case 2:
		goto L82
	default:
		goto L83
	}
L80:
	;
	v263 = v228
	goto L75
L81:
	;
	goto L103
L82:
	;
	goto L99
L83:
	;
	goto L95
L84:
	;
	goto L91
L85:
	;
	goto L86
L86:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v212 = F__ZL10fts_deleteP15fts_trx_table_tP13fts_trx_row_t(m, v209, v211, v207)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v212 != 0 {
		v228 = v212
		goto L81
	} else {
		goto L90
	}
L88:
	;
	goto L8
L89:
	;
	goto L87
L90:
	;
	goto L84
L91:
	;
	F__Z7fts_addP15fts_trx_table_tP13fts_trx_row_t(m, v48, v207)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v228 = int32(0)
	goto L81
L93:
	;
	goto L8
L94:
	;
	goto L92
L95:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702712), int32(2764))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L97:
	;
	goto L8
L98:
	;
	goto L96
L99:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v226 = F__ZL10fts_deleteP15fts_trx_table_tP13fts_trx_row_t(m, v223, v225, v207)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v228 = v226
	goto L81
L101:
	;
	goto L8
L102:
	;
	goto L100
L103:
	;
	if v195 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	if v228 != 0 {
		v263 = v228
		goto L75
	} else {
		goto L123
	}
L106:
	;
	goto L104
L107:
	;
	v261 = int32(0)
	goto L106
L108:
	;
	goto L109
L109:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v234 == v235 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v261 = v253
	goto L106
L111:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v239 = v195
	goto L114
L112:
	;
	goto L113
L113:
	;
	v249 = v234
	goto L120
L114:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 12, 4)))
	if v237 == v242 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v253 = v242
	goto L110
L116:
	;
	v261 = int32(0)
	goto L106
L117:
	;
	goto L118
L118:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 8, 4)))
	if v239 == v245 {
		v239 = v242
		goto L114
	} else {
		goto L119
	}
L119:
	;
	goto L115
L120:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	if v251 != v235 {
		v249 = v251
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v253 = v249
	goto L110
L122:
	;
	goto L121
L123:
	;
	if v261 != 0 {
		v195 = v261
		goto L79
	} else {
		goto L124
	}
L124:
	;
	goto L80
L125:
	;
	F__ZN5trx_t4freeEv(m, v52)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L8
	} else {
		goto L126
	}
L126:
	;
	v278 = v263
	goto L16
L127:
	;
	if v37 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	v31 = v278
	v37 = v320
	goto L9
L130:
	;
	goto L128
L131:
	;
	v320 = int32(0)
	goto L130
L132:
	;
	goto L133
L133:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v293 == v294 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v320 = v312
	goto L130
L135:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v298 = v37
	goto L138
L136:
	;
	goto L137
L137:
	;
	v308 = v293
	goto L144
L138:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4)))
	if v296 == v301 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v312 = v301
	goto L134
L140:
	;
	v320 = int32(0)
	goto L130
L141:
	;
	goto L142
L142:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 8, 4)))
	if v298 == v304 {
		v298 = v301
		goto L138
	} else {
		goto L143
	}
L143:
	;
	goto L139
L144:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 4, 4)))
	if v310 != v294 {
		v308 = v310
		goto L144
	} else {
		goto L146
	}
L145:
	;
	v312 = v308
	goto L134
L146:
	;
	goto L145
L147:
	;
	return
L148:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z10is_keywordPKcj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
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
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	if base.Ui32(l1-int32(30)) < base.Ui32(int32(-29)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v97
L2:
	;
	v97 = int32(0)
	goto L1
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32)+int32(16803388))), 0, 4)))
	v17 = v15 & int32(255)
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v54 = v49 >> (uint(int32(16)) % 32)
	if v54 == int32(696) {
		goto L2
	} else {
		goto L13
	}
L5:
	;
	v49 = v15
	v51 = l0
	goto L4
L6:
	;
	goto L7
L7:
	;
	v22 = v15
	v23 = v17
	v24 = l0
	goto L8
L8:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16803136, 1))))
	if base.Ui32(v27) < base.Ui32(v23) {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v49 = v44
	v51 = v35
	goto L4
L10:
	;
	if base.Ui32(int32(base.Ui32(v22)>>(uint(int32(8))%32))&int32(255)) < base.Ui32(v27) {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v35 = v24 + int32(1)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(base.Ui32(v22)>>(uint(int32(16))%32))-v23+v27)<<(uint(int32(2))%32)+int32(16803392))), 0, 4)))
	v46 = v44 & int32(255)
	if v46 != 0 {
		v22 = v44
		v23 = v46
		v24 = v35
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	v57 = v51 - l0
	v58 = l1 - v57
	if v58 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(1)
L15:
	;
	goto L16
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54<<(uint(int32(4))%32)+int32(18574400))), 0, 4)))
	v71 = v67 + v57
	v73 = v51
	v74 = v58
	goto L17
L17:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16803136, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16803136, 1))))
	if v76 != v78 {
		goto L2
	} else {
		goto L19
	}
L18:
	;
	v97 = v80
	goto L1
L19:
	;
	v80 = int32(1)
	v86 = v74 - v80
	if v86 != 0 {
		v71 = v71 + v80
		v73 = v73 + v80
		v74 = v86
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
}
func F__Z10my_tz_freev(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27501316, 0, 1))))
	if v2 != 0 {
		v4 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27501316, 0, 1))) = uint8(v4)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27501288, 0, 4)))
		F_my_hash_free(m, int32(27501188))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			F_my_hash_free(m, int32(27501124))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				F_free_root(m, int32(27501252), int32(0))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
func F__Z10sub_selectP4JOINP13st_join_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
	var v17 int32
	_ = v17
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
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
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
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
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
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
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v48 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 800, 8)))
	if v11 == int64(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = int32(0)
	v22 = v11
	goto L4
L4:
	;
	if base.I32_wrap_i64(v22&int64(1)) != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v17)), 0, 4)))
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 796, 1))) = uint8(v30)
	goto L8
L7:
	;
	goto L8
L8:
	;
	v35 = int64(base.Ui64(v22) >> (uint(int64(1)) % 64))
	if v35 != int64(0) {
		v17 = v17 + int32(4)
		v22 = v35
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
L10:
	;
	if l2 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	if base.Ui32(v48) < base.Ui32(l1) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 506, 1))) = uint8(v67)
	goto L10
L14:
	;
	v53 = l1
	goto L15
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 506, 1))) = uint8(v61)
	v64 = v53 + int32(824)
	if base.Ui32(v64) <= base.Ui32(v48) {
		v53 = v64
		goto L15
	} else {
		goto L17
	}
L16:
	;
	goto L10
L17:
	;
	goto L16
L18:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+int32(824), int32(1))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8))) = v89 + int64(1)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 4)))
	if v93 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	return int32(0)
L22:
	;
	return v83
L23:
	;
	v97 = v93
	goto L26
L24:
	;
	goto L25
L25:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 796, 1))))
	if v121 != 0 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 4)))
	if v104 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L25
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 36, 4)))
	if v110 != 0 {
		v97 = v110
		goto L26
	} else {
		goto L33
	}
L29:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	v106 = F__ZN7handler18ha_delete_all_rowsEv(m, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L21
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v108 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 9, 1))) = uint8(v108)
	goto L28
L32:
	;
	goto L28
L33:
	;
	goto L27
L34:
	;
	v128 = int32(0)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 812, 4)))
	if v129 == v128 {
		v150 = v128
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v122 = F__ZN13st_join_table12preread_initEv(m, l1)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L21
	} else {
		goto L36
	}
L36:
	;
	if v122 == int32(0) {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	return int32(-1)
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = l1
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v153 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L39:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 816, 1))))
	if v132 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v135 = F__ZN13st_join_table24build_range_rowid_filterEv(m, l1)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L21
	} else {
		goto L43
	}
L41:
	;
	v142 = v129
	goto L42
L42:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int32)(m, v143)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L21
	} else {
		goto L48
	}
L43:
	;
	if v135 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(-1)
L45:
	;
	goto L46
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 812, 4)))
	if v139 == int32(0) {
		v150 = v128
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v142 = v139
	goto L42
L48:
	;
	v150 = base.B2i32(v146 == int32(0))
	goto L38
L49:
	;
	return v493
L50:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	if v189 != 0 {
		goto L59
	} else {
		goto L60
	}
L51:
	;
	v175 = int32(1)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16248, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 64, 4))) = v175
	v182 = l0 + int32(368)
	if v150 != 0 {
		v187 = v175
		v188 = v182
		goto L50
	} else {
		goto L56
	}
L52:
	;
	v156 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))) = uint16(v156)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 60, 4))) = l1
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v159 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 172, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32) int32)(m, v159)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L21
	} else {
		goto L54
	}
L54:
	;
	if v164 != 0 {
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v166 = int32(1)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16248, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 64, 4))) = v166
	v187 = v166
	v188 = l0 + int32(368)
	goto L50
L56:
	;
	v183 = F__Z26join_tab_execution_startupP13st_join_table(m, l1)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L21
	} else {
		goto L57
	}
L57:
	;
	if v183 < int32(0) {
		v493 = v183
		goto L49
	} else {
		goto L58
	}
L58:
	;
	v187 = v183
	v188 = v182
	goto L50
L59:
	;
	v190 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 720, 1))) = uint8(v190)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v192 = int32(1)
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 545, 1))))
	if v193 == v192 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	goto L64
L63:
	;
	goto L64
L64:
	;
	if v187 != int32(1) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L21
	} else {
		goto L69
	}
L66:
	;
	v218 = v192
	goto L67
L67:
	;
	v221 = l1 + int32(104)
	v226 = v218
	v227 = int32(0)
	goto L76
L68:
	;
	v215 = F__ZL20evaluate_join_recordP4JOINP13st_join_tablei(m, l0, l1, v201)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L21
	} else {
		goto L73
	}
L69:
	;
	if v201 != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 724, 4)))
	if v203 == int32(0) {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 36, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 316, 4)))
	m.T0[v210].(func(*base.Module, int32, int32))(m, v207, v208)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L21
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	v218 = v215
	goto L67
L74:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 545, 1))))
	if v484 == int32(1) {
		goto L154
	} else {
		goto L155
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = int32(0)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291-int32(140))), 0, 4)))
	if v448 != 0 {
		goto L143
	} else {
		goto L144
	}
L76:
	;
	if v226 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v385 = v302
	goto L126
L78:
	;
	goto L77
L79:
	;
	if v226 != int32(1) {
		v477 = v226
		goto L74
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	if base.Ui32(v307) < base.Ui32(l1) {
		goto L103
	} else {
		goto L104
	}
L82:
	;
	v235 = int32(0)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v236 == v235 {
		v477 = v235
		goto L74
	} else {
		goto L83
	}
L83:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 1))))
	if v239 != 0 {
		v477 = v235
		goto L74
	} else {
		goto L84
	}
L84:
	;
	if base.Ui32(l1) <= base.Ui32(v236) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v243 = l1
	goto L88
L86:
	;
	v291 = l1
	goto L87
L87:
	;
	v300 = v291 - int32(764)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 56, 4)))
	if v302 == int32(0) {
		goto L75
	} else {
		goto L102
	}
L88:
	;
	v253 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(48))), 0, 2))) = uint16(v253)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 424, 4)))
	if v257 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v291 = v287
	goto L87
L90:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 288, 4)))
	base.MemoryCopy(m, v258, v259, v257)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v262 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 506, 1))) = uint8(v262)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 472, 4))) = v264 | int32(32)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 576, 4)))
	if v269 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(20))), 0, 4)))
	if v279 != 0 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	if v269 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 188, 4)))
	base.MemoryFill(m, v274, int32(255), v269)
	goto L93
L96:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 172, 4)))
	v282 = m.T0[v281].(func(*base.Module, int32) int32)(m, v279)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L21
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v287 = v243 + int32(824)
	if base.Ui32(v287) <= base.Ui32(v236) {
		v243 = v287
		goto L88
	} else {
		goto L101
	}
L99:
	;
	if v282 == int32(0) {
		v477 = v235
		goto L74
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	goto L89
L102:
	;
	v306 = v291 - int32(824)
	goto L78
L103:
	;
	v477 = int32(0)
	goto L74
L104:
	;
	goto L105
L105:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	if v310 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v364 = int32(0)
	if v363 != 0 {
		v377 = v363
		v378 = v364
		goto L121
	} else {
		goto L122
	}
L107:
	;
	if v338 != 0 {
		goto L115
	} else {
		goto L116
	}
L108:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v332 = m.T0[v331].(func(*base.Module, int32) int32)(m, v221)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L21
	} else {
		goto L113
	}
L109:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 720, 1))))
	if v313 != int32(1) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 708, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 36, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 112, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 712, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 716, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v316, v318, v319+v320*int32(120), v324, int32(0))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L21
	} else {
		goto L111
	}
L111:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v329 = m.T0[v328].(func(*base.Module, int32) int32)(m, v221)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L21
	} else {
		goto L112
	}
L112:
	;
	v338 = v329
	goto L107
L113:
	;
	if v227&int32(1) == int32(0) {
		v363 = v332
		goto L106
	} else {
		goto L114
	}
L114:
	;
	v338 = v332
	goto L107
L115:
	;
	v340 = F__ZL20evaluate_join_recordP4JOINP13st_join_tablei(m, l0, l1, v338)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L21
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 112, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 712, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v346*int32(120))), 72, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 708, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 716, 4)))
	v353 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v350, v351, v352)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L21
	} else {
		goto L119
	}
L118:
	;
	v226 = v340
	v227 = int32(1)
	goto L76
L119:
	;
	if v353 == int32(0) {
		v226 = int32(0)
		v227 = int32(1)
		goto L76
	} else {
		goto L120
	}
L120:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	v358 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 720, 1))) = uint8(v358)
	v363 = v358
	goto L106
L121:
	;
	v379 = F__ZL20evaluate_join_recordP4JOINP13st_join_tablei(m, l0, l1, v377)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L21
	} else {
		goto L125
	}
L122:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 724, 4)))
	if v365 == int32(0) {
		v377 = v363
		v378 = v364
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 36, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 316, 4)))
	m.T0[v372].(func(*base.Module, int32, int32))(m, v369, v370)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L21
	} else {
		goto L124
	}
L124:
	;
	v375 = int32(0)
	v377 = v375
	v378 = v375
	goto L121
L125:
	;
	v226 = v379
	v227 = v378
	goto L76
L126:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 52, 4)))
	if v391 != v306 {
		goto L75
	} else {
		goto L128
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v401
	v477 = v235
	goto L74
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = v385
	v394 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 48, 1))) = uint8(v394)
	if base.Ui32(v385) <= base.Ui32(v306) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	goto L127
L130:
	;
	v401 = v385
	goto L133
L131:
	;
	goto L132
L132:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 56, 4)))
	if v430 == int32(0) {
		goto L75
	} else {
		goto L141
	}
L133:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(20))), 0, 4)))
	if v409 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	goto L132
L135:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 172, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32) int32)(m, v409)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L21
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v417 = v401 + int32(824)
	if base.Ui32(v417) <= base.Ui32(v306) {
		v401 = v417
		goto L133
	} else {
		goto L140
	}
L138:
	;
	if v412 == int32(0) {
		goto L129
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	goto L134
L141:
	;
	v385 = v430
	goto L126
L142:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291-int32(724))), 0, 4)))
	v468 = m.T0[v467].(func(*base.Module, int32, int32, int32) int32)(m, l0, v291, int32(0))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L21
	} else {
		goto L150
	}
L143:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v450 = F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD(m, v448, v449)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L21
	} else {
		goto L147
	}
L144:
	;
	goto L145
L145:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291-int32(128))), 0, 4)))
	if v457 == int32(0) {
		goto L142
	} else {
		goto L148
	}
L146:
	;
	v477 = int32(0)
	goto L74
L147:
	;
	switch v450 + int32(1) {
	case 0:
		v477 = v450
		goto L74
	default:
		goto L142
	case 2:
		goto L146
	}
L148:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	if base.Ui32(v460) <= base.Ui32(v457) {
		goto L142
	} else {
		goto L149
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v457
	goto L142
L150:
	;
	if v468 != int32(1) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v473 = v468
	goto L153
L152:
	;
	v473 = int32(0)
	goto L153
L153:
	;
	v477 = v473
	goto L74
L154:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 4, 4)))
	goto L156
L155:
	;
	goto L156
L156:
	;
	v493 = v477
	goto L49
}
