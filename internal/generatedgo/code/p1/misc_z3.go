package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z30btr_cur_del_mark_set_clust_recP11buf_block_tPhP12dict_index_tPKtP9que_thr_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v8 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v16 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))))
	if v8 <= v16 {
		v19 = int32(-6)
	} else {
		v19 = int32(-5)
	}
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v19)), 0, 1))))
	if v21&int32(32) != 0 {
		v43 = v8
		m.G0 = v12 + int32(16)
		return v43
	} else {
		v24 = int32(0)
		v28 = F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m, l4, l2, l5, v24, v24, l1, l3, v12+int32(8))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v28 != 0 {
				v43 = v28
				m.G0 = v12 + int32(16)
				return v43
			} else {
				F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t(m, l0, l1, l6)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = int32(40)
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v34)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v34)), 0, 4)))
					v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
					v41 = F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t(m, l0, l1, l2, l3, v39, v40, l6)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v43 = v41
						m.G0 = v12 + int32(16)
						return v43
					}
				}
			}
		}
	}
}
func F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v10 + int32(192)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v20 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v110 = l0
	goto L3
L3:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4)))
	if v111 != 0 {
		goto L33
	} else {
		goto L34
	}
L4:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v110 = v109
	goto L3
L5:
	;
	goto L4
L6:
	;
	goto L7
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(12))), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v27 = v10 + int32(196)
	v29 = v20
	v30 = v27
	goto L8
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v37 = F_strcmp(m, v36, v25)
	mBase = m.M
	if v37 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v40 == v27 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v40 = v30
	goto L12
L11:
	;
	v40 = v29
	goto L12
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(base.Ui32(v37)>>(uint(int32(29))%32))&int32(4))), 0, 4)))
	if v46 != 0 {
		v29 = v46
		v30 = v40
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	goto L4
L15:
	;
	goto L16
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v52 = F_strcmp(m, v25, v51)
	mBase = m.M
	if int32(0) <= v52 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	if v55 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	goto L4
L20:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v40 == v83 {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v59 = v40
	goto L24
L22:
	;
	goto L23
L23:
	;
	v71 = v55
	goto L27
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v59 != v66 {
		v59 = v65
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v77 = v65
	goto L20
L26:
	;
	goto L25
L27:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v75 != 0 {
		v71 = v75
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v77 = v71
	goto L20
L29:
	;
	goto L28
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v77
	goto L32
L31:
	;
	goto L32
L32:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v86 - int32(1)
	F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v20, v40)
	mBase = m.M
	F___wrap_free(m, v40)
	mBase = m.M
	goto L19
L33:
	;
	v113 = v111 + int32(180)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v121 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v211 = v110
	goto L35
L35:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 52, 4)))
	if v212 != 0 {
		goto L65
	} else {
		goto L66
	}
L36:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v211 = v210
	goto L35
L37:
	;
	goto L36
L38:
	;
	goto L39
L39:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(12))), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	v128 = v111 + int32(184)
	v130 = v121
	v131 = v128
	goto L40
L40:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4)))
	v138 = F_strcmp(m, v137, v126)
	mBase = m.M
	if v138 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v141 == v128 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v141 = v131
	goto L44
L43:
	;
	v141 = v130
	goto L44
L44:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(base.Ui32(v138)>>(uint(int32(29))%32))&int32(4))), 0, 4)))
	if v147 != 0 {
		v130 = v147
		v131 = v141
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	goto L36
L47:
	;
	goto L48
L48:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	v153 = F_strcmp(m, v126, v152)
	mBase = m.M
	if int32(0) <= v153 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v156 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	goto L51
L51:
	;
	goto L36
L52:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	if v141 == v184 {
		goto L62
	} else {
		goto L63
	}
L53:
	;
	v160 = v141
	goto L56
L54:
	;
	goto L55
L55:
	;
	v172 = v156
	goto L59
L56:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v160 != v167 {
		v160 = v166
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v178 = v166
	goto L52
L58:
	;
	goto L57
L59:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	if v176 != 0 {
		v172 = v176
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v178 = v172
	goto L52
L61:
	;
	goto L60
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v178
	goto L64
L63:
	;
	goto L64
L64:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = v187 - int32(1)
	F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v121, v141)
	mBase = m.M
	F___wrap_free(m, v141)
	mBase = m.M
	goto L51
L65:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	if v213 != 0 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	goto L67
L67:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
	if v232 != 0 {
		goto L76
	} else {
		goto L77
	}
L68:
	;
	if v212 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v212, v214)
	mBase = m.M
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v212, v216)
	mBase = m.M
	F___wrap_free(m, v213)
	mBase = m.M
	goto L71
L70:
	;
	goto L71
L71:
	;
	goto L68
L72:
	;
	goto L67
L73:
	;
	F_dlfree(m, v212)
	mBase = m.M
	goto L72
L74:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v222 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v226 = F_malloc_usable_size(m, v212)
	mBase = m.M
	v229 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v226))
	goto L73
L76:
	;
	v233 = v232
	goto L79
L77:
	;
	goto L78
L78:
	;
	m.G0 = v7 + int32(16)
	return
L79:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v231, v233)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	return
L82:
	;
	if v237 != 0 {
		v233 = v237
		goto L79
	} else {
		goto L83
	}
L83:
	;
	goto L80
}
func F__Z30fil_set_max_space_id_if_biggerj(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	v3 = m.G0
	if base.Ui32(int32(-16)) <= base.Ui32(l0) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8785521), int32(8704066), int32(1514))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v12 = F___pthread_mutex_lock(m, int32(18739396))
		mBase = m.M
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739472, 0, 4)))
		if base.Ui32(v14) < base.Ui32(l0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739472, 0, 4))) = l0
		} else {
		}
		v19 = F___pthread_mutex_unlock(m, int32(18739396))
		mBase = m.M
		return
	}
}
func F__Z30my_datetime_packed_from_binaryPKhj(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v20 int64
	_ = v20
	var v25 int64
	_ = v25
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v75 int32
	_ = v75
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1))), 0, 4)))
	v14 = int32(8)
	v20 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v25 = base.I64_extend_i32_u(int32(base.Ui32((v8^base.I32_rotr(v8, int32(16)))&int32(-16711936))>>(uint(v14)%32))^base.I32_rotr(v8, v14)) | v20<<(uint(int64(32))%64) - int64(549755813888)
	if base.Ui32(l1) <= base.Ui32(int32(6)) {
		if int32(1)<<(uint(l1)%32)&int32(6) != 0 {
			v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
			v75 = v42 * int32(10000)
			return base.I64_extend_i32_s(v75) + v25<<(uint(int64(24))%64)
		} else {
			v33 = int32(1) << (uint(l1) % 32)
			if v33&int32(24) != 0 {
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 2))))
				v46 = int32(8)
				v75 = base.I32_extend16_s(v45<<(uint(v46)%32)|int32(base.Ui32(v45)>>(uint(v46)%32))) * int32(100)
				return base.I64_extend_i32_s(v75) + v25<<(uint(int64(24))%64)
			} else {
				if v33&int32(96) != 0 {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
					v56 = v54 << (uint(int32(8)) % 32)
					v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
					v61 = v57 & int32(255) << (uint(int32(16)) % 32)
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))))
					if v57 < int32(0) {
						v75 = v62 | v56 | v61 | int32(-16777216)
					} else {
						v75 = v62 | v61 | v56
					}
					return base.I64_extend_i32_s(v75) + v25<<(uint(int64(24))%64)
				} else {
					return v25 << (uint(int64(24)) % 64)
				}
			}
		}
	} else {
		return v25 << (uint(int64(24)) % 64)
	}
}
func F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m, l0, l1, l2, l3, int32(1), int32(4))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L19
	} else {
		goto L21
	}
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v24 = v19
	v25 = v15
	goto L5
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v31 == int32(0) {
		v54 = v30
		v55 = v31
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(4))), 0, 4))) = l2
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(20))), 0, 4)))
	F__Z18sym_tab_rebind_litP10sym_node_tPKvm(m, v68, l2, l3)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	if v55-v54 != 0 {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	goto L7
L9:
	;
	if v30 != v31 {
		v54 = v30
		v55 = v31
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v35 = int32(1)
	v39 = v27 + v35
	v40 = l1 + v35
	goto L11
L11:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v44 == int32(0) {
		v54 = v43
		v55 = v44
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v54 = v43
	v55 = v44
	goto L8
L13:
	;
	v47 = int32(1)
	if v43 == v44 {
		v39 = v39 + v47
		v40 = v40 + v47
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v59 = v25 - int32(1)
	if v59 != 0 {
		v24 = v24 + v18
		v25 = v59
		goto L5
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L6
L18:
	;
	goto L1
L19:
	;
	return
L20:
	;
	return
L21:
	;
	return
}
func F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v3 != 0 {
		v23 = v3
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
		return v24
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v6 = F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t(m, v4, v5)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v6
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v13 = F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m, v6, v11, v12, l0)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = int32(1)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v23 = v21
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
				return v24
			}
		}
	}
}
func F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v5 = F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l0, l2, l1, int32(18631296))
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		return
	}
}
func F__Z31unique_write_to_file_with_countPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l1
	v14 = l2 + int32(40)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 544, 4)))
	if base.Ui32(v16+v17) <= base.Ui32(v15) {
		if v17 == int32(0) {
			v32 = v16
		} else {
			if v17 != 0 {
				base.MemoryCopy(m, v16, l0, v17)
			} else {
			}
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
			v24 = v23 + v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v24
			v32 = v24
		}
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
		if base.Ui32(v32+int32(4)) <= base.Ui32(v33) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = l1
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v38 + int32(4)
			v50 = int32(0)
			m.G0 = v10 + int32(16)
			return v50
		} else {
			v46 = F__my_b_write(m, v14, v10+int32(12), int32(4))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v50 = base.B2i32(v46 != int32(0))
				m.G0 = v10 + int32(16)
				return v50
			}
		}
	} else {
		v27 = F__my_b_write(m, v14, l0, v17)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			if v27 != 0 {
				v50 = int32(1)
				m.G0 = v10 + int32(16)
				return v50
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
				v32 = v31
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				if base.Ui32(v32+int32(4)) <= base.Ui32(v33) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = l1
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v38 + int32(4)
					v50 = int32(0)
					m.G0 = v10 + int32(16)
					return v50
				} else {
					v46 = F__my_b_write(m, v14, v10+int32(12), int32(4))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v50 = base.B2i32(v46 != int32(0))
						m.G0 = v10 + int32(16)
						return v50
					}
				}
			}
		}
	}
}
func F__Z32os_file_create_subdirs_if_neededPKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int64
	_ = v191
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int64
	_ = v204
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v216 int64
	_ = v216
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = l0
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(160)
	return v242
L2:
	;
	F__ZN2ib5errorD2Ev(m, v21)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L14
	} else {
		goto L80
	}
L3:
	;
	base.MemoryFill(m, v9+int32(12), int32(0), int32(140))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v58 = F_strlen(m, l0)
	mBase = m.M
	v65 = v58 + int32(1)
	goto L18
L6:
	;
	v21 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v9+int32(12))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8921456)
	v27 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v21, v9+int32(156))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8910089)
	v33 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v27, v9+int32(156))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v37 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v33, v9+int32(152))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(8911146)
	v43 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v37, v9+int32(156))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L2
L14:
	;
	return int32(0)
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	if v77 == int32(0) {
		v242 = v2
		goto L1
	} else {
		goto L22
	}
L17:
	;
	goto L16
L18:
	;
	v67 = int32(0)
	if v65 == v67 {
		v77 = v67
		goto L17
	} else {
		goto L20
	}
L19:
	;
	v77 = v72
	goto L17
L20:
	;
	v71 = v65 - int32(1)
	v72 = v71 + l0
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v73 != int32(47) {
		v65 = v71
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	if base.Ui32(v77) <= base.Ui32(l0) {
		v94 = v77
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if l0 == v94 {
		v242 = v2
		goto L1
	} else {
		goto L29
	}
L24:
	;
	v82 = v77
	goto L25
L25:
	;
	v88 = v82 - int32(1)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v89 != int32(47) {
		v94 = v82
		goto L23
	} else {
		goto L27
	}
L26:
	;
	v94 = v88
	goto L23
L27:
	;
	if base.Ui32(l0) < base.Ui32(v88) {
		v82 = v88
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1, 1))))
	if v100 != 0 {
		v136 = v94
		goto L30
	} else {
		goto L31
	}
L30:
	;
	if l0 == v136 {
		v242 = v2
		goto L1
	} else {
		goto L43
	}
L31:
	;
	v102 = v94 - int32(1)
	if base.Ui32(v102) <= base.Ui32(l0) {
		v117 = v102
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if base.Ui32(v117) <= base.Ui32(l0) {
		v136 = v117
		goto L30
	} else {
		goto L38
	}
L33:
	;
	v105 = v102
	goto L34
L34:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v110 == int32(47) {
		v117 = v105
		goto L32
	} else {
		goto L36
	}
L35:
	;
	v117 = v114
	goto L32
L36:
	;
	v114 = v105 - int32(1)
	if base.Ui32(l0) < base.Ui32(v114) {
		v105 = v114
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v124 = v117
	goto L39
L39:
	;
	v130 = v124 - int32(1)
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v131 != int32(47) {
		v136 = v124
		goto L30
	} else {
		goto L41
	}
L40:
	;
	v136 = v130
	goto L30
L41:
	;
	if base.Ui32(l0) < base.Ui32(v130) {
		v124 = v130
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v142 = v136 - l0
	if v142 < int32(0) {
		v242 = v2
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v147 = F___wrap_malloc(m, v142+int32(1))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v142)), 0, 1))) = uint8(v150)
	if v142 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	base.MemoryCopy(m, v147, l0, v142)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v157 = F__Z14os_file_statusPKcPbP14os_file_type_t(m, v147, v9+int32(156), v9+int32(12))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L14
	} else {
		goto L51
	}
L49:
	;
	v242 = int32(0)
	goto L1
L50:
	;
	if v147 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L51:
	;
	if v157 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))))
	if v161&int32(1) != 0 {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v164 = F__Z32os_file_create_subdirs_if_neededPKc(m, v147)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L14
	} else {
		goto L55
	}
L54:
	;
	if v147 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L55:
	;
	if v164 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v168 = F_mkdir(m, v147)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L14
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if v147 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L59:
	;
	if v168 == int32(0) {
		goto L54
	} else {
		goto L60
	}
L60:
	;
	v172 = m.G1
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	if v173 == int32(20) {
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v177 = int32(0)
	v179 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, v147, int32(8525813), v177, v177)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L14
	} else {
		goto L62
	}
L62:
	;
	if v147 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v242 = int32(11)
	goto L1
L64:
	;
	F_dlfree(m, v147)
	mBase = m.M
	goto L63
L65:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v184 == int32(0) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v188 = F_malloc_usable_size(m, v147)
	mBase = m.M
	v191 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v188))
	goto L64
L67:
	;
	v242 = v164
	goto L1
L68:
	;
	F_dlfree(m, v147)
	mBase = m.M
	goto L67
L69:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v197 == int32(0) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v201 = F_malloc_usable_size(m, v147)
	mBase = m.M
	v204 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v201))
	goto L68
L71:
	;
	goto L49
L72:
	;
	F_dlfree(m, v147)
	mBase = m.M
	goto L71
L73:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v209 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v213 = F_malloc_usable_size(m, v147)
	mBase = m.M
	v216 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v213))
	goto L72
L75:
	;
	if v157 == int32(0) {
		v242 = int32(11)
		goto L1
	} else {
		goto L79
	}
L76:
	;
	F_dlfree(m, v147)
	mBase = m.M
	goto L75
L77:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v221 == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v225 = F_malloc_usable_size(m, v147)
	mBase = m.M
	v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
	goto L76
L79:
	;
	goto L49
L80:
	;
	v242 = int32(54)
	goto L1
}
func F__Z33fil_space_for_table_exists_in_memjj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v27 int32
	_ = v27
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
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	v8 = m.G0
	v9 = F__Z20dict_tf_to_fsp_flagsj(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L4
L3:
	;
	return v115
L4:
	;
	v14 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v19 = base.I32_rem_u_s(l0, v18)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v19<<(uint(int32(2))%32))), 0, 4)))
	if v23 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L1
	} else {
		goto L39
	}
L7:
	;
	v104 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v115 = int32(0)
	goto L3
L8:
	;
	v27 = v23
	goto L9
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(32))), 0, 4)))
	if l0 != v35 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4)))
	v39 = v38 ^ v9
	if v39&int32(134216703) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	if v37 != 0 {
		v27 = v37
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	goto L7
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 192, 4))) = v38&int32(134217727) | v9&int32(-134217728)
	v88 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v90 != 0 {
		goto L35
	} else {
		goto L36
	}
L16:
	;
	v44 = int32(16)
	v45 = v38 & v44
	if v9&v44 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	if v38&int32(15) != v76 {
		goto L7
	} else {
		goto L34
	}
L18:
	;
	if v39&int32(15) == int32(0) {
		goto L15
	} else {
		goto L33
	}
L19:
	;
	if v45 != 0 {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if v45 == int32(0) {
		goto L7
	} else {
		goto L28
	}
L22:
	;
	v48 = int32(15)
	v53 = int32(base.Ui32(v38)>>(uint(int32(6))%32)) & v48
	if v53 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v55 = v53
	goto L25
L24:
	;
	v55 = int32(5)
	goto L25
L25:
	;
	v56 = base.B2i32(v9&v48 == v55)
	if v9&v48 == v55 {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	if v56 == int32(0) {
		goto L7
	} else {
		goto L27
	}
L27:
	;
	goto L15
L28:
	;
	v64 = int32(base.Ui32(v9)>>(uint(int32(6))%32)) & int32(15)
	if v64 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v66 = v64
	goto L31
L30:
	;
	v66 = int32(5)
	goto L31
L31:
	;
	if v66 != v38&int32(15) {
		v76 = v66
		goto L17
	} else {
		goto L32
	}
L32:
	;
	goto L15
L33:
	;
	v76 = v9 & int32(15)
	goto L17
L34:
	;
	goto L15
L35:
	;
	return v27
L36:
	;
	goto L37
L37:
	;
	F__Z20fsp_flags_try_adjustP11fil_space_tj(m, v27, v9&int32(134217727))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L6
	} else {
		goto L38
	}
L38:
	;
	v115 = v27
	goto L3
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z33join_limit_shortcut_finalize_planP4JOINPd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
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
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 float64
	_ = v84
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 float64
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v110 float64
	_ = v110
	var v111 float64
	_ = v111
	var v116 int32
	_ = v116
	var v118 float64
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 float64
	_ = v236
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 float64
	_ = v269
	var v270 float64
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 float64
	_ = v279
	var v280 float64
	_ = v280
	var v281 float64
	_ = v281
	var v283 float64
	_ = v283
	var v286 float64
	_ = v286
	var v288 float64
	_ = v288
	var v292 float64
	_ = v292
	var v295 float64
	_ = v295
	var v296 float64
	_ = v296
	var v298 float64
	_ = v298
	var v302 float64
	_ = v302
	var v303 float64
	_ = v303
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v308 float64
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 float64
	_ = v329
	var v331 int32
	_ = v331
	var v332 float64
	_ = v332
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 float64
	_ = v342
	var v343 float64
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v362 int32
	_ = v362
	var v372 float64
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v400 int32
	_ = v400
	var v401 int64
	_ = v401
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v426 int32
	_ = v426
	var v427 int64
	_ = v427
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v477 int32
	_ = v477
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	v3 = int32(0)
	v21 = m.G0
	v23 = v21 + int32(-64)
	m.G0 = v23
	goto L3
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = int32(16257352)
	if v477 != 0 {
		goto L131
	} else {
		goto L132
	}
L2:
	;
	goto L126
L3:
	;
	goto L6
L4:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(16257352)
	if v122 != 0 {
		v466 = v381
		v477 = v121
		goto L1
	} else {
		goto L125
	}
L5:
	;
	v426 = int32(m.ExcTag)
	v427 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v432 = F__ZN18Json_writer_objectD2Ev(m, v21+int32(-16))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L123
	} else {
		goto L124
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 10300, 4)))
	if v26 != 0 {
		goto L18
	} else {
		goto L19
	}
L7:
	;
	goto L4
L8:
	;
	v400 = int32(m.ExcTag)
	v401 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v406 = F__ZN18Json_writer_objectD2Ev(m, v21+int32(-32))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L5
	} else {
		goto L122
	}
L9:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 20, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v377 = int32(296)
	v381 = F_memdup_root(m, v374, v375, v376*v377+v377)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L8
	} else {
		goto L121
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(16257352)
	v440 = int32(0)
	v441 = v352
	v451 = v362
	goto L2
L11:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 10300, 4)))
	if v124 != 0 {
		goto L48
	} else {
		goto L49
	}
L12:
	;
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
	v110 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8)))
	v111 = base.F64_div(base.F64_convert_i64_u(v108), v110)
	if base.F64_ge(v111, float64(1)) != 0 {
		goto L43
	} else {
		goto L44
	}
L13:
	;
	v70 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 1))) = uint8(v70)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(16257352)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4))) = v74
	if v74 == v70 {
		v106 = v57
		goto L12
	} else {
		goto L29
	}
L14:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 1))) = uint8(v64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(16257352)
	v106 = v63
	goto L12
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 4)))
	if v58 == int32(0) {
		goto L13
	} else {
		goto L28
	}
L16:
	;
	if v50 == int32(0) {
		v63 = v52
		goto L14
	} else {
		goto L27
	}
L17:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))) = uint8(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = int32(16257352)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))) = v41
	if v41 == v37 {
		v55 = v26
		v57 = v3
		goto L15
	} else {
		goto L22
	}
L18:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
	if v27 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 1))) = uint8(v30)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = int32(16257352)
	v50 = v26
	v52 = v30
	goto L16
L21:
	;
	goto L20
L22:
	;
	goto L23
L23:
	;
	F__ZN11Json_writer12start_objectEv(m, v41)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	v50 = v49
	v52 = v41
	goto L16
L25:
	;
	goto L8
L26:
	;
	goto L24
L27:
	;
	v55 = v50
	v57 = v52
	goto L15
L28:
	;
	v63 = v57
	goto L14
L29:
	;
	goto L30
L30:
	;
	v80 = F__ZN11Json_writer10add_memberEPKc(m, v74, int32(8658871))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L34
L32:
	;
	goto L5
L33:
	;
	goto L31
L34:
	;
	F__ZN11Json_writer12start_objectEv(m, v74)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v84 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
	v87 = F__ZN11Json_writer10add_memberEPKc(m, v74, int32(8553548))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L8
	} else {
		goto L38
	}
L36:
	;
	goto L5
L37:
	;
	goto L35
L38:
	;
	v90 = base.F64_div(base.F64_convert_i64_u(v85), v84)
	F__ZN11Json_writer10add_doubleEd(m, v74, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v93 = int32(0)
	if base.F64_ge(v90, float64(1)) == v93 {
		v116 = v74
		v118 = v90
		v121 = v57
		v122 = v93
		goto L11
	} else {
		goto L40
	}
L40:
	;
	v99 = F__ZN11Json_writer10add_memberEPKc(m, v74, int32(8446993))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L8
	} else {
		goto L41
	}
L41:
	;
	F__ZN11Json_writer7add_strEPKc(m, v74, int32(8600366))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L8
	} else {
		goto L42
	}
L42:
	;
	v352 = v74
	v362 = v57
	goto L10
L43:
	;
	v466 = int32(0)
	v477 = v106
	goto L1
L44:
	;
	goto L45
L45:
	;
	v116 = int32(0)
	v118 = v111
	v121 = v106
	v122 = int32(1)
	goto L11
L46:
	;
	goto L55
L47:
	;
	v135 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 1))) = uint8(v135)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16762568)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v139
	if v139 == v135 {
		v151 = v135
		goto L46
	} else {
		goto L52
	}
L48:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 36, 4)))
	if v125 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v128 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 1))) = uint8(v128)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16762568)
	v151 = v128
	goto L46
L51:
	;
	goto L50
L52:
	;
	v146 = F__ZN11Json_writer10add_memberEPKc(m, v139, int32(8413634))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L8
	} else {
		goto L53
	}
L53:
	;
	F__ZN11Json_writer11start_arrayEv(m, v139)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L8
	} else {
		goto L54
	}
L54:
	;
	v151 = v139
	goto L46
L55:
	;
	v154 = m.G0
	v156 = v154 - int32(48)
	m.G0 = v156
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v162 = v158 + v159*int32(296)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 88, 8)))
	v167 = v21 + int32(-33)
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v168)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 8))) = v165
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v174 = F__ZL27find_indexes_matching_orderP4JOINP5TABLEP8st_orderP6BitmapILj64EE(m, l0, v164, v171, v156+int32(40))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L57
	} else {
		goto L59
	}
L56:
	;
	if v151 != 0 {
		goto L76
	} else {
		goto L77
	}
L57:
	;
	v247 = int32(m.ExcTag)
	v248 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v251 = F__ZN17Json_writer_arrayD2Ev(m, v23)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L8
	} else {
		goto L75
	}
L58:
	;
	m.G0 = v156 + int32(48)
	goto L56
L59:
	;
	if v174 != 0 {
		v239 = v3
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 80, 4)))
	if v176 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 8)))
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
	v230 = F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_(m, int32(1), v214, v215, v164, v216, v210, v217, v156+int32(36), v156+int32(24), v156+int32(16), v156+int32(8), v156+int32(32), v156+int32(28))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L57
	} else {
		goto L73
	}
L62:
	;
	v199 = int32(64)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	if v200 == v199 {
		v210 = v199
		goto L61
	} else {
		goto L71
	}
L63:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
	if v177 != 0 {
		v239 = v3
		goto L58
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v183 = int32(64)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 28, 4)))
	if v185 == int32(0) {
		v210 = v183
		goto L61
	} else {
		goto L68
	}
L66:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 276, 4)))
	if v178 == int32(10) {
		v239 = v3
		goto L58
	} else {
		goto L67
	}
L67:
	;
	v198 = v176 + int32(16)
	goto L62
L68:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 36, 4)))
	v190 = m.T0[v189].(func(*base.Module, int32) int32)(m, v185)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L57
	} else {
		goto L69
	}
L69:
	;
	if v190 != 0 {
		v210 = v183
		goto L61
	} else {
		goto L70
	}
L70:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
	v198 = v193 + int32(28)
	goto L62
L71:
	;
	v203 = int32(1)
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v204)>>(uint(base.I64_extend_i32_u(v200))%64)))&v203 != 0 {
		v239 = v203
		goto L58
	} else {
		goto L72
	}
L72:
	;
	v210 = v200
	goto L61
L73:
	;
	if v230 == int32(0) {
		v239 = v230
		goto L58
	} else {
		goto L74
	}
L74:
	;
	v234 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v234)
	v236 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(-48))), 0, 8))) = v236
	v239 = v230
	goto L58
L75:
	;
	{
		m.ExcTag = uint32(v247)
		m.ExcVals[0] = uint64(v248)
		m.ExcPending = 1
	}
	goto L8
L76:
	;
	goto L79
L77:
	;
	goto L78
L78:
	;
	if v122 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L79:
	;
	F__ZN11Json_writer9end_arrayEv(m, v151)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L8
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	v265 = F__ZN11Json_writer10add_memberEPKc(m, v116, int32(8441082))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L8
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	v270 = base.F64_mul(v118, v269)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v275 = v271 + v272*int32(296)
	if v239 != 0 {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	F__ZN11Json_writer8add_boolEb(m, v116, v239)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L8
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 2192, 8)))
	v308 = base.F64_convert_i64_u(v307)
	if v122 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L90:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 31, 1))))
	if v276 != int32(1) {
		v303 = v270
		goto L89
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v295 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 48, 8)))
	v296 = base.F64_mul(base.F64_sub(float64(1), v118), v295)
	v298 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v298, v296), v270) != 0 {
		goto L100
	} else {
		goto L101
	}
L93:
	;
	v279 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8)))
	v280 = float64(0)
	v281 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 48, 8)))
	v283 = base.F64_sub(v270, base.F64_mul(v281, v118))
	if base.F64_lt(v283, v280) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v286 = v280
	goto L96
L95:
	;
	v286 = v283
	goto L96
L96:
	;
	v288 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v288, v279), v286) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v292 = base.F64_add(v279, v286)
	goto L99
L98:
	;
	v292 = v288
	goto L99
L99:
	;
	v303 = v292
	goto L89
L100:
	;
	v302 = base.F64_add(v270, v296)
	goto L102
L101:
	;
	v302 = v298
	goto L102
L102:
	;
	v303 = v302
	goto L89
L103:
	;
	v347 = F__ZN11Json_writer10add_memberEPKc(m, v116, int32(8435320))
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L8
	} else {
		goto L119
	}
L104:
	;
	v312 = F__ZN11Json_writer10add_memberEPKc(m, v116, int32(8435773))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L8
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v342 = base.F64_mul(v303, v308)
	v343 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	if base.F64_lt(v342, v343) != 0 {
		v372 = v342
		goto L9
	} else {
		goto L118
	}
L107:
	;
	F__ZN11Json_writer10add_doubleEd(m, v116, v269)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L8
	} else {
		goto L108
	}
L108:
	;
	v317 = F__ZN11Json_writer10add_memberEPKc(m, v116, int32(8543858))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L8
	} else {
		goto L109
	}
L109:
	;
	F__ZN11Json_writer10add_doubleEd(m, v116, v308)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L8
	} else {
		goto L110
	}
L110:
	;
	v322 = F__ZN11Json_writer10add_memberEPKc(m, v116, int32(8435754))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L8
	} else {
		goto L111
	}
L111:
	;
	F__ZN11Json_writer10add_doubleEd(m, v116, v303)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L8
	} else {
		goto L112
	}
L112:
	;
	v327 = F__ZN11Json_writer10add_memberEPKc(m, v116, int32(8578883))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L8
	} else {
		goto L113
	}
L113:
	;
	v329 = base.F64_mul(v303, v308)
	F__ZN11Json_writer10add_doubleEd(m, v116, v329)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L8
	} else {
		goto L114
	}
L114:
	;
	v332 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	if base.F64_lt(v329, v332) == int32(0) {
		goto L103
	} else {
		goto L115
	}
L115:
	;
	v337 = F__ZN11Json_writer10add_memberEPKc(m, v116, int32(8435320))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L8
	} else {
		goto L116
	}
L116:
	;
	F__ZN11Json_writer8add_boolEb(m, v116, int32(1))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L8
	} else {
		goto L117
	}
L117:
	;
	v372 = v329
	goto L9
L118:
	;
	v466 = int32(0)
	v477 = v121
	goto L1
L119:
	;
	F__ZN11Json_writer8add_boolEb(m, v116, int32(0))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L8
	} else {
		goto L120
	}
L120:
	;
	v352 = v116
	v362 = v121
	goto L10
L121:
	;
	goto L7
L122:
	;
	{
		m.ExcTag = uint32(v400)
		m.ExcVals[0] = uint64(v401)
		m.ExcPending = 1
	}
	goto L5
L123:
	;
	return int32(0)
L124:
	;
	{
		m.ExcTag = uint32(v426)
		m.ExcVals[0] = uint64(v427)
		m.ExcPending = 1
	}
	goto L123
L125:
	;
	v440 = v381
	v441 = v116
	v451 = v121
	goto L2
L126:
	;
	F__ZN11Json_writer10end_objectEv(m, v441)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v466 = v440
	v477 = v451
	goto L1
L128:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L123
	} else {
		goto L130
	}
L129:
	;
	goto L127
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	goto L134
L132:
	;
	goto L133
L133:
	;
	m.G0 = v23 - int32(-64)
	return v466
L134:
	;
	F__ZN11Json_writer10end_objectEv(m, v477)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L133
L136:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L123
	} else {
		goto L138
	}
L137:
	;
	goto L135
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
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
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v273 int64
	_ = v273
	var v275 int64
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int64
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v312 int64
	_ = v312
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	v8 = int32(0)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v16 != 0 {
		v354 = v8
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v376 = F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m, int32(0), l4|l5, l0, v42, l2, l6)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L28
	} else {
		goto L68
	}
L2:
	;
	return v354
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 37, 1))))
	if v18&int32(64) != 0 {
		v354 = v8
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(168))), 0, 4)))
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(42))), 0, 1))))
	if int32(0) <= v28 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v31 = int32(-5)
	goto L7
L6:
	;
	v31 = int32(-4)
	goto L7
L7:
	;
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v31)), 0, 2))))
	v34 = int32(8)
	v42 = int32(base.Ui32((v33<<(uint(v34)%32)|int32(base.Ui32(v33)>>(uint(v34)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v42 == int32(1) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v45 = int32(40)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v45)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v45)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(1300))), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(1304))), 0, 4)))
	if v53 != v56 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if l5 == int32(512) {
		goto L1
	} else {
		goto L33
	}
L10:
	;
	v65 = v53
	goto L13
L11:
	;
	goto L12
L12:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v103 = int32(base.Ui32(v99)>>(uint(int32(14))%32)) & int32(4095)
	if v103 != 0 {
		v120 = v103
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v72 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v83 = v65 + int32(4)
	if v83 != v56 {
		v65 = v83
		goto L13
	} else {
		goto L19
	}
L16:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 40, 4)))
	if v17 != v75 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 56, 4)))
	if v77&int32(6) == int32(2) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	goto L15
L19:
	;
	goto L14
L20:
	;
	v121 = int32(0)
	v123 = l1 + v120
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 2))))
	v125 = int32(8)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(2))), 0, 4)))
	v149 = base.I64_extend_i32_u(v124<<(uint(v125)%32)|int32(base.Ui32(v124)>>(uint(v125)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v137^base.I32_rotr(v137, int32(16)))&int32(-16711936))>>(uint(v125)%32))^base.I32_rotr(v137, v125))
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 8)))
	if base.Ui64(v149) <= base.Ui64(v150) {
		v166 = v121
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 4)))
	v110 = int32(base.Ui32(v106)>>(uint(int32(10))%32)) & int32(1023)
	if v110 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v120 = int32(0)
	goto L20
L23:
	;
	goto L24
L24:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v110<<(uint(int32(1))%32))), 4, 2))))
	v120 = v117 & int32(16383)
	goto L20
L25:
	;
	if l5 != int32(1024) {
		goto L9
	} else {
		goto L31
	}
L26:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 72, 8)))
	if v149 == v152 {
		v166 = v50
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v156 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18670784), v50, v149, int32(1))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(168))), 0, 4)))
	v164 = F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t(m, v156, v160, v163, l1, l2)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v166 = v164
	goto L25
L31:
	;
	if v50 == v166 {
		v354 = v121
		goto L2
	} else {
		goto L32
	}
L32:
	;
	goto L9
L33:
	;
	if v42 == int32(0) {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1432, 1))))
	if v188&int32(4) == int32(0) {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v194 = base.AtomicLoad32_8u(m, v50, int32(1384))
	if v194 != int32(1) {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v197 = m.G0
	v199 = v197 - int32(96)
	m.G0 = v199
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v205 = int32(base.Ui32(v201)>>(uint(int32(14))%32)) & int32(4095)
	if v205 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v208 = int32(36)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 16, 2))) = uint16(v208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4))) = int32(0)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v217 = int32(1023)
	v219 = int32(1)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v224 = int32(base.Ui32(v220)>>(uint(int32(10))%32)) & v217
	if base.Ui32(v224) <= base.Ui32(v219) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v240 = v205
	goto L39
L39:
	;
	m.G0 = v199 + int32(96)
	v244 = l1 + v240
	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 2))))
	v246 = int32(8)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+int32(2))), 0, 4)))
	v270 = base.I64_extend_i32_u(v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v258^base.I32_rotr(v258, int32(16)))&int32(-16711936))>>(uint(v246)%32))^base.I32_rotr(v258, v246))
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1416, 8)))
	if v270 == v271 {
		goto L1
	} else {
		goto L44
	}
L40:
	;
	v227 = v219
	goto L42
L41:
	;
	v227 = v224
	goto L42
L42:
	;
	v232 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l1, l2, v199+int32(16), int32(base.Ui32(v214)>>(uint(int32(20))%32))&v217, v227+int32(1), v199+int32(12))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L28
	} else {
		goto L43
	}
L43:
	;
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v227<<(uint(int32(1))%32))), 4, 2))))
	v240 = v237 & int32(16383)
	goto L39
L44:
	;
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1344, 8)))
	if base.Ui64(v270) < base.Ui64(v273) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1352, 8)))
	if base.Ui64(v270) < base.Ui64(v275) {
		goto L1
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v328 = int32(10)
	if v270 == int64(0) {
		v354 = v328
		goto L2
	} else {
		goto L61
	}
L48:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1360, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1364, 4)))
	if v277 == v278 {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	v290 = v277
	v292 = (v278 - v277) >> (uint(int32(3)) % 32)
	goto L50
L50:
	;
	v298 = int32(base.Ui32(v292) >> (uint(int32(1)) % 32))
	v301 = v290 + v298<<(uint(int32(3))%32)
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 8)))
	v305 = base.B2i32(base.Ui64(v304) < base.Ui64(v270))
	if base.Ui64(v304) < base.Ui64(v270) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v278 == v306 {
		goto L1
	} else {
		goto L59
	}
L52:
	;
	v306 = v301 + int32(8)
	goto L54
L53:
	;
	v306 = v290
	goto L54
L54:
	;
	if base.Ui64(v304) < base.Ui64(v270) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v310 = v292 + (v298 ^ int32(-1))
	goto L57
L56:
	;
	v310 = v298
	goto L57
L57:
	;
	if v310 != 0 {
		v290 = v306
		v292 = v310
		goto L50
	} else {
		goto L58
	}
L58:
	;
	goto L51
L59:
	;
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 8)))
	if base.Ui64(v270) < base.Ui64(v312) {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	goto L47
L61:
	;
	v333 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18670784), v50, v270, int32(0))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L28
	} else {
		goto L62
	}
L62:
	;
	if v333 == int32(0) {
		v354 = v328
		goto L2
	} else {
		goto L63
	}
L63:
	;
	v340 = F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m, int32(0), l4|l5, l0, v42, l2, l6)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L28
	} else {
		goto L64
	}
L64:
	;
	if base.Ui32(v340) <= base.Ui32(int32(10)) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v344 = int32(10)
	goto L67
L66:
	;
	v344 = v340
	goto L67
L67:
	;
	v354 = v344
	goto L2
L68:
	;
	return v376
}
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v37 int32
	_ = v37
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int64
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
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
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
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
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v233 int32
	_ = v233
	var v237, v237__h uint64
	_, _ = v237, v237__h
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v315 int64
	_ = v315
	var v316 int64
	_ = v316
	var v321 int64
	_ = v321
	var v324 int64
	_ = v324
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v333 int64
	_ = v333
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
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
	var v347 int64
	_ = v347
	var v351 int64
	_ = v351
	var v352 int64
	_ = v352
	var v354 int64
	_ = v354
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v441, v441__h uint64
	_, _ = v441, v441__h
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521, v521__h uint64
	_, _ = v521, v521__h
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v670 int32
	_ = v670
	var v671 int64
	_ = v671
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v708, v708__h uint64
	_, _ = v708, v708__h
	var v712, v712__h uint64
	_, _ = v712, v712__h
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	v8 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(1584)
	m.G0 = v18
	v20 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1036, 4))) = v20
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(1040), v22, v22__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1056, 2))) = uint16(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1416, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1488, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1408, 4))) = int32(18584248)
	base.Simd_p_v128_store(m, v18, int32(1496), v22, v22__h)
	v37 = v18 + int32(1408)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1412, 4))) = v37
	base.Simd_p_v128_store(m, v18, int32(808), v22, v22__h)
	base.Simd_p_v128_store(m, v18, int32(832), v22, v22__h)
	base.Simd_p_v128_store(m, v18, int32(368), v22, v22__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v20
	base.Simd_p_v128_store(m, v18, int32(4), v22, v22__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 2))) = uint16(v8)
	if l6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v55)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 727, 1))))
	if v59 != 0 {
		v68 = int32(1)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	goto L9
L5:
	;
	v60 = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 432, 4)))
	if v61 == v60 {
		v68 = v60
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(36))), 0, 4)))
	v68 = v66
	goto L4
L7:
	;
	v746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))))
	if v746 == int32(1) {
		goto L198
	} else {
		goto L199
	}
L8:
	;
	v739 = int32(1)
	goto L7
L9:
	;
	if l4 == int32(135) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 592, 4))) = v705
	base.Simd_p_fx317(m, v129, l1)
	goto L8
L11:
	;
	v670 = int32(m.ExcTag)
	v671 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))))
	if v674 == int32(1) {
		goto L181
	} else {
		goto L182
	}
L12:
	;
	v82 = v18 + int32(872)
	base.MemoryCopy(m, v82, l1, int32(164))
	if v82 != l1 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395716, 0, 4)))
	if v68 == v72 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4)))
	m.T0[v78].(func(*base.Module, int32, int32, int32))(m, v75, l4, int32(4096))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v739 = int32(1)
	goto L7
L18:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1036, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1048, 4))) = v90
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1040, 8))) = v92
	goto L20
L19:
	;
	goto L20
L20:
	;
	base.MemoryCopy(m, v18+int32(1060), l1+int32(188), int32(346))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1416, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1408, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 540, 4)))
	if v100 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v105 = v104
	goto L23
L22:
	;
	v105 = v37
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1412, 4))) = v105
	base.MemoryCopy(m, v18+int32(1420), l1+int32(548), int32(164))
	v114 = v18 + int32(24)
	base.MemoryCopy(m, v114, v58, int32(848))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 872, 4))) = v114
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
	v122 = F__Z14ha_lock_engineP3THDPK10handlerton(m, l0, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 432, 4))) = v122
	v129 = v18 + int32(1432)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
	v132 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v18+int32(24), v129, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L11
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4))) = v132
	v135 = int32(1)
	if v132 == int32(0) {
		v739 = v135
		goto L7
	} else {
		goto L26
	}
L26:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 808, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32, int32) int32)(m, v132, v18+int32(860))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L11
	} else {
		goto L27
	}
L27:
	;
	if v142 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	if v144 == int32(0) {
		v739 = v135
		goto L7
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547296, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v153, int64(32))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 515, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1387, 1))) = uint8(v157)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v162 = F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m, v18+int32(872), v161, l2, l3)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L11
	} else {
		goto L37
	}
L31:
	;
	goto L32
L32:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4)))
	m.T0[v148].(func(*base.Module, int32))(m, v144)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L8
L34:
	;
	goto L11
L35:
	;
	goto L33
L36:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	if v639 != 0 {
		goto L170
	} else {
		goto L171
	}
L37:
	;
	if v162 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v166 = F__Z14open_tmp_tableP5TABLE(m, v18+int32(872))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L11
	} else {
		goto L39
	}
L39:
	;
	if v166 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 872, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 360, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 116, 4)))
	v173 = m.T0[v172].(func(*base.Module, int32, int32) int32)(m, v169, v171)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L11
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 396, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32) int32)(m, v175)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L11
	} else {
		goto L44
	}
L43:
	;
	goto L36
L44:
	;
	if v178 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	v183 = F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m, v180, int64(0), int32(0))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L11
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 404, 4)))
	switch v186 - int32(1) {
	case 0:
		goto L52
	case 1:
		goto L51
	default:
		v210 = v185
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v212 = int32(1)
	v214 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v210, v212)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L11
	} else {
		goto L54
	}
L50:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v203)), 0, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32) int32)(m, v185)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L11
	} else {
		goto L53
	}
L51:
	;
	v198 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 352, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 404, 4))) = v198
	v203 = int32(644)
	goto L50
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 388, 4))) = int32(64)
	v191 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 404, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 352, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 332, 4))) = v191
	v203 = int32(636)
	goto L50
L53:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v210 = v209
	goto L49
L54:
	;
	if v214 != 0 {
		v739 = v212
		goto L7
	} else {
		goto L55
	}
L55:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1387, 1))))
	if v216 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v251 = v18 + int32(4)
	goto L65
L57:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 340, 4)))
	v223 = m.T0[v222].(func(*base.Module, int32, int32) int32)(m, v219, int32(23))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L11
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 320, 4)))
	v229 = m.T0[v228].(func(*base.Module, int32, int32) int32)(m, v225, int32(16))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L11
	} else {
		goto L61
	}
L60:
	;
	goto L56
L61:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 192, 8)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 1024, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 24, 8))) = v232
	v237, v237__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v233, int32(1032), v237, v237__h)
	base.Simd_p_v128_store(m, v233, int32(1048), v237, v237__h)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 724, 4)))
	m.T0[v245].(func(*base.Module, int32, int64, int32))(m, v233, v232, int32(0))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L11
	} else {
		goto L62
	}
L62:
	;
	goto L56
L63:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v609 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 352, 4))) = v609
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 404, 4))) = v609
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 644, 4)))
	v615 = m.T0[v614].(func(*base.Module, int32) int32)(m, v608)
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L11
	} else {
		goto L168
	}
L64:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 40, 4)))
	m.T0[v600].(func(*base.Module, int32, int32, int32))(m, v597, v592, int32(0))
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L11
	} else {
		goto L167
	}
L65:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 912, 4)))
	v273 = F__ZN7handler11ha_rnd_nextEPh(m, v271, v272)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L11
	} else {
		goto L67
	}
L66:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1387, 1))))
	if v372 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L67:
	;
	if v273 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 32, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 3568, 4))) = v280 + int32(1)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 32, 4)))
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 10112, 8)))
	v288 = v286 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 10112, 8))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 912, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 48, 4)))
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4544, 8)))
	if base.Ui64(v292) < base.Ui64(v288) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	goto L66
L71:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v285)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L11
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 1064, 4)))
	if v296 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L73
L75:
	;
	if v360 != 0 {
		v592 = v360
		goto L64
	} else {
		goto L94
	}
L76:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 648, 4)))
	v301 = m.T0[v300].(func(*base.Module, int32, int32) int32)(m, v277, v290)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L11
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 32, 4)))
	v307 = m.G0
	v309 = v307 - int32(16)
	m.G0 = v309
	v312 = F_gettimeofday(m, v309)
	mBase = m.M
	if v312 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v360 = v301
	goto L75
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 16, 8))) = v324
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10640, 4)))
	if v331 != 0 {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v324
	m.G0 = v309 + int32(16)
	goto L80
L82:
	;
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 8, 8)))
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 8)))
	v324 = v315 + v316*int64(1000000)
	goto L81
L83:
	;
	goto L84
L84:
	;
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v324 = v321 + int64(1)
	goto L81
L85:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 648, 4)))
	v341 = m.T0[v340].(func(*base.Module, int32, int32) int32)(m, v277, v290)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L11
	} else {
		goto L89
	}
L86:
	;
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 8)))
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 8))) = v332 + (v324 - v333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10640, 4))) = int32(0)
	goto L88
L87:
	;
	goto L88
L88:
	;
	goto L85
L89:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 1064, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 32, 4)))
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 8))) = v347 + int64(1)
	v351 = F_my_timer_microseconds(m)
	mBase = m.M
	v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 16, 8)))
	v354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 8, 8))) = v351 - v352 + v354
	F__Z24process_gap_time_trackerP3THDy(m, v345, v351)
	mBase = m.M
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 24, 4)))
	if v358 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v360 = v341
	goto L75
L91:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v345, v358, v351)
	mBase = m.M
	goto L93
L92:
	;
	goto L93
L93:
	;
	goto L90
L94:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v363 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	F__ZN3THD17send_kill_messageEv(m, l0)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L11
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10632, 4)))
	if v366 == int32(0) {
		goto L65
	} else {
		goto L99
	}
L98:
	;
	goto L63
L99:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, l0+int32(10624), int32(0))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L11
	} else {
		goto L100
	}
L100:
	;
	goto L65
L101:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	v376 = F__ZN7handler18ha_end_bulk_insertEv(m, v375)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L11
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v381 = F__ZN7handler16ha_write_tmp_rowEPh(m, v379, v380)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L11
	} else {
		goto L108
	}
L104:
	;
	if v376 != 0 {
		v592 = v376
		goto L64
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v406 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 352, 4))) = v406
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 404, 4))) = v406
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 644, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32) int32)(m, v405)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L11
	} else {
		goto L117
	}
L107:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v402)
	goto L106
L108:
	;
	if v381 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 96, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32, int32, int32) int32)(m, v383, v381, int32(3))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L11
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	if l6 == int32(0) {
		goto L106
	} else {
		goto L116
	}
L112:
	;
	if l5 == int32(0) {
		v592 = v381
		goto L64
	} else {
		goto L113
	}
L113:
	;
	if v387^int32(1) == int32(0) {
		v592 = v381
		goto L64
	} else {
		goto L114
	}
L114:
	;
	if l6 == int32(0) {
		goto L106
	} else {
		goto L115
	}
L115:
	;
	v402 = int32(1)
	goto L107
L116:
	;
	v402 = int32(0)
	goto L107
L117:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v415 = F__ZN7handler8ha_closeEv(m, v414)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L11
	} else {
		goto L118
	}
L118:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v417 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	goto L122
L120:
	;
	goto L121
L121:
	;
	v422 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v422
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 432, 4)))
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, v422, v426)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L11
	} else {
		goto L126
	}
L122:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 16, 4)))
	m.T0[v419].(func(*base.Module, int32))(m, v417)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L121
L124:
	;
	goto L11
L125:
	;
	goto L123
L126:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 456, 4)))
	v431 = F__Z11plugin_lockP3THDP13st_plugin_int(m, int32(0), v430)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L11
	} else {
		goto L127
	}
L127:
	;
	v433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 2))))
	v434 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))) = uint8(v434)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 456, 4))) = v431
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 872, 4))) = v437
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 2))) = uint16(v433)
	base.Simd_p_fx318(m, l1, v18)
	v445 = v18 + int32(872)
	base.MemoryCopy(m, l1, v445, int32(164))
	if l1 != v445 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v449
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 176, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 172, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 168, 4)))
	v454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v454 == int32(1) {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	base.MemoryCopy(m, l1+int32(188), v18+int32(1060), int32(346))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 544, 4))) = v474
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 536, 4))) = v476
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 540, 4)))
	if v474 != 0 {
		goto L135
	} else {
		goto L136
	}
L131:
	;
	v457 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))) = uint8(v457)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	F_my_free(m, v459)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L11
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v451
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v453
	goto L130
L134:
	;
	goto L133
L135:
	;
	v481 = v478
	goto L137
L136:
	;
	v481 = l1 + int32(536)
	goto L137
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 540, 4))) = v481
	base.MemoryCopy(m, l1+int32(548), v18+int32(1420), int32(164))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 8, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v493 = l1 + int32(168)
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 16, 1))))
	if v494 == int32(1) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v497 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 16, 1))) = uint8(v497)
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	F_my_free(m, v499)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L11
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 8, 4))) = v489
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 4, 4))) = v490
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4))) = v491
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 12, 4))) = v505
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 16, 1))) = uint8(v507)
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 17, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 17, 1))) = uint8(v509)
	v511 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 1))) = uint8(v511)
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1056, 1))))
	if v513 == int32(1) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	goto L140
L142:
	;
	v516 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1056, 1))) = uint8(v516)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1040, 4)))
	F_my_free(m, v518)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L11
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v521, v521__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18+int32(1040), int32(0), v521, v521__h)
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v524, v18+int32(24), int32(848))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 56, 4)))
	m.T0[v532].(func(*base.Module, int32, int32, int32))(m, v529, l1, v530)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L11
	} else {
		goto L146
	}
L145:
	;
	goto L144
L146:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v537 = v535 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v537
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v537
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v540 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 120, 4)))
	m.T0[v543].(func(*base.Module, int32, int32))(m, v540, int32(0))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L11
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v546 = int32(0)
	if v151 == v546 {
		v739 = v546
		goto L7
	} else {
		goto L151
	}
L150:
	;
	goto L149
L151:
	;
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8644417, 0, 1))))
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v554 == int32(0) {
		v577 = v553
		v578 = v554
		goto L153
	} else {
		goto L154
	}
L152:
	;
	if v578-v577 != 0 {
		goto L160
	} else {
		goto L161
	}
L153:
	;
	goto L152
L154:
	;
	if v553 != v554 {
		v577 = v553
		v578 = v554
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v562 = v151 + int32(1)
	v563 = int32(8644418)
	goto L156
L156:
	;
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 1))))
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 1))))
	if v567 == int32(0) {
		v577 = v566
		v578 = v567
		goto L153
	} else {
		goto L158
	}
L157:
	;
	v577 = v566
	v578 = v567
	goto L153
L158:
	;
	v570 = int32(1)
	if v566 == v567 {
		v562 = v562 + v570
		v563 = v563 + v570
		goto L156
	} else {
		goto L159
	}
L159:
	;
	goto L157
L160:
	;
	v580 = v151
	goto L162
L161:
	;
	v580 = int32(8579172)
	goto L162
L162:
	;
	if l0 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v739 = v546
	goto L7
L164:
	;
	v586 = F__current_thd(m)
	mBase = m.M
	v587 = v586
	goto L166
L165:
	;
	v587 = l0
	goto L166
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 7168, 4))) = int32(0)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 7164, 4))) = v580
	goto L163
L167:
	;
	goto L63
L168:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 876, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 872, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 360, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 780, 4)))
	m.T0[v621].(func(*base.Module, int32, int32))(m, v617, v619)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L11
	} else {
		goto L169
	}
L169:
	;
	goto L36
L170:
	;
	goto L173
L171:
	;
	goto L172
L172:
	;
	if l0 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L173:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 16, 4)))
	m.T0[v641].(func(*base.Module, int32))(m, v639)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	goto L172
L175:
	;
	goto L11
L176:
	;
	goto L174
L177:
	;
	goto L10
L178:
	;
	v649 = F__current_thd(m)
	mBase = m.M
	v650 = v649
	goto L180
L179:
	;
	v650 = l0
	goto L180
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 7168, 4))) = int32(0)
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 7164, 4))) = v151
	goto L177
L181:
	;
	v677 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))) = uint8(v677)
	goto L184
L182:
	;
	goto L183
L183:
	;
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1056, 1))))
	if v690 == int32(1) {
		goto L190
	} else {
		goto L191
	}
L184:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	F_my_free(m, v679)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	goto L183
L186:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	goto L185
L188:
	;
	return int32(0)
L189:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L190:
	;
	v693 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1056, 1))) = uint8(v693)
	goto L193
L191:
	;
	goto L192
L192:
	;
	{
		m.ExcTag = uint32(v670)
		m.ExcVals[0] = uint64(v671)
		m.ExcPending = 1
	}
	goto L188
L193:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1040, 4)))
	F_my_free(m, v695)
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	goto L192
L195:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L188
	} else {
		goto L197
	}
L196:
	;
	goto L194
L197:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L198:
	;
	v749 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))) = uint8(v749)
	goto L201
L199:
	;
	goto L200
L200:
	;
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1056, 1))))
	if v760 == int32(1) {
		goto L206
	} else {
		goto L207
	}
L201:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	F_my_free(m, v751)
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L200
L203:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v759 = m.ExcPending
	if v759 != 0 {
		goto L188
	} else {
		goto L205
	}
L204:
	;
	goto L202
L205:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L206:
	;
	v763 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1056, 1))) = uint8(v763)
	goto L209
L207:
	;
	goto L208
L208:
	;
	m.G0 = v18 + int32(1584)
	return v739
L209:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1040, 4)))
	F_my_free(m, v765)
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	goto L208
L211:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L188
	} else {
		goto L213
	}
L212:
	;
	goto L210
L213:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	v7 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v11 = F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m, l0, l1, l2, l3, l4, v7, v7)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v30 = v11
			if v30 != 0 {
				v47 = v30
				return v47
			} else {
				if v8 == int32(0) {
					v47 = v30
					return v47
				} else {
					v33 = int32(0)
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					if v34 == v33 {
						v47 = v33
						return v47
					} else {
						if l5 != 0 {
							v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
							if v37 != 0 {
								v47 = v33
								return v47
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
								if v38 == int32(0) {
									v47 = v33
									return v47
								} else {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return int32(0)
									} else {
										v47 = base.B2i32(v43 != int32(0))
										return v47
									}
								}
							}
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
							if v38 == int32(0) {
								v47 = v33
								return v47
							} else {
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return int32(0)
								} else {
									v47 = base.B2i32(v43 != int32(0))
									return v47
								}
							}
						}
					}
				}
			}
		} else {
			if v8 == int32(0) {
				v30 = v11
				if v30 != 0 {
					v47 = v30
					return v47
				} else {
					if v8 == int32(0) {
						v47 = v30
						return v47
					} else {
						v33 = int32(0)
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v34 == v33 {
							v47 = v33
							return v47
						} else {
							if l5 != 0 {
								v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
								if v37 != 0 {
									v47 = v33
									return v47
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
									if v38 == int32(0) {
										v47 = v33
										return v47
									} else {
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return int32(0)
										} else {
											v47 = base.B2i32(v43 != int32(0))
											return v47
										}
									}
								}
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
								if v38 == int32(0) {
									v47 = v33
									return v47
								} else {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return int32(0)
									} else {
										v47 = base.B2i32(v43 != int32(0))
										return v47
									}
								}
							}
						}
					}
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v17 == int32(0) {
					v30 = int32(0)
					if v30 != 0 {
						v47 = v30
						return v47
					} else {
						if v8 == int32(0) {
							v47 = v30
							return v47
						} else {
							v33 = int32(0)
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v34 == v33 {
								v47 = v33
								return v47
							} else {
								if l5 != 0 {
									v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
									if v37 != 0 {
										v47 = v33
										return v47
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
										if v38 == int32(0) {
											v47 = v33
											return v47
										} else {
											v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
											mBase = m.M
											v44 = m.ExcPending
											if v44 != 0 {
												return int32(0)
											} else {
												v47 = base.B2i32(v43 != int32(0))
												return v47
											}
										}
									}
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
									if v38 == int32(0) {
										v47 = v33
										return v47
									} else {
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return int32(0)
										} else {
											v47 = base.B2i32(v43 != int32(0))
											return v47
										}
									}
								}
							}
						}
					}
				} else {
					v21 = int32(1)
					v22 = int32(0)
					v26 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v8, l0, v22, v22, v21, l5, v22)
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v26 != 0 {
							v47 = v21
							return v47
						} else {
							v28 = F__ZL32not_null_fields_have_null_valuesP5TABLE(m, l1)
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								v30 = v28
								if v30 != 0 {
									v47 = v30
									return v47
								} else {
									if v8 == int32(0) {
										v47 = v30
										return v47
									} else {
										v33 = int32(0)
										v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										if v34 == v33 {
											v47 = v33
											return v47
										} else {
											if l5 != 0 {
												v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
												if v37 != 0 {
													v47 = v33
													return v47
												} else {
													v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
													if v38 == int32(0) {
														v47 = v33
														return v47
													} else {
														v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
														mBase = m.M
														v44 = m.ExcPending
														if v44 != 0 {
															return int32(0)
														} else {
															v47 = base.B2i32(v43 != int32(0))
															return v47
														}
													}
												}
											} else {
												v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
												if v38 == int32(0) {
													v47 = v33
													return v47
												} else {
													v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v43 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v41, int32(1))
													mBase = m.M
													v44 = m.ExcPending
													if v44 != 0 {
														return int32(0)
													} else {
														v47 = base.B2i32(v43 != int32(0))
														return v47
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
}
func F__Z36lock_rec_reset_and_inherit_gap_locksRK11buf_block_t9page_id_tmm(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v16 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v10+int32(8), int32(27585512), v15, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		v29 = int32(0)
		v31 = int32(m.ExcTag)
		v32 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		F__ZN14LockMultiGuardD2Ev(m, v29)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
		} else {
			{
				m.ExcTag = uint32(v31)
				m.ExcVals[0] = uint64(v32)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m, v19, v15, int32(1))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			v29 = v16
			v31 = int32(m.ExcTag)
			v32 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			F__ZN14LockMultiGuardD2Ev(m, v29)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
			} else {
				{
					m.ExcTag = uint32(v31)
					m.ExcVals[0] = uint64(v32)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v18, v15, v24, l1, v25, int32(1), l2)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				v29 = v16
				v31 = int32(m.ExcTag)
				v32 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				F__ZN14LockMultiGuardD2Ev(m, v29)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
				} else {
					{
						m.ExcTag = uint32(v31)
						m.ExcVals[0] = uint64(v32)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F__ZN14LockMultiGuardD2Ev(m, v16)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					m.G0 = v10 + int32(16)
					return
				}
			}
		}
	}
}
func F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	switch v4 {
	case 0, 1, 4, 5, 6, 7, 31, 40, 41, 71, 72, 74:
		F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb(m, l0, l1, int32(0))
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			return
		}
	default:
		return
	}
}
func F__Z37innobase_report_computed_value_failedP8dtuple_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int64
	_ = v196
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	v11 = m.G0
	v13 = v11 - int32(304)
	m.G0 = v13
	v16 = v13 + int32(164)
	base.MemoryFill(m, v16, int32(0), int32(140))
	v22 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v16)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(8918769)
		v28 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v22, v13+int32(12))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			v214 = int32(m.ExcTag)
			v215 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v13
			F__ZN2ib5errorD2Ev(m, v22)
			mBase = m.M
			v219 = m.ExcPending
			if v219 != 0 {
			} else {
				{
					m.ExcTag = uint32(v214)
					m.ExcVals[0] = uint64(v215)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v30 = m.G0
			v32 = v13 + int32(12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4))) = int32(16854092)
			v38 = v13 + int32(68)
			v39 = m.G0
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16879568, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v41
			v43 = int32(12)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-v43)), 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16879580, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v45)), 0, 4))) = v48
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16879572, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v51
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51-v43)), 0, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16879576, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v55)), 0, 4))) = v58
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60-v43)), 0, 4)))
			v64 = v32 + v63
			F__ZNSt3__28ios_base4initEPv(m, v64, v13+int32(16))
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				v160 = int32(m.ExcTag)
				v161 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v30
				v164 = F__ZNSt3__28ios_baseD2Ev(m, v38)
				mBase = m.M
				v165 = m.ExcPending
				if v165 != 0 {
				} else {
					{
						m.ExcTag = uint32(v160)
						m.ExcVals[0] = uint64(v161)
						m.ExcPending = 1
					}
				}
				v214 = int32(m.ExcTag)
				v215 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				F__ZN2ib5errorD2Ev(m, v22)
				mBase = m.M
				v219 = m.ExcPending
				if v219 != 0 {
				} else {
					{
						m.ExcTag = uint32(v214)
						m.ExcVals[0] = uint64(v215)
						m.ExcPending = 1
					}
				}
				return
			} else {
				v69 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 1))) = uint8(v69)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 8))) = int64(-4294967296)
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16879568, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v74
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(12))), 0, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16879580, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v78)), 0, 4))) = v81
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(16853556)
				v87 = F__ZNSt3__26localeC2Ev(m, v13+int32(20))
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					v160 = int32(m.ExcTag)
					v161 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v30
					v164 = F__ZNSt3__28ios_baseD2Ev(m, v38)
					mBase = m.M
					v165 = m.ExcPending
					if v165 != 0 {
					} else {
						{
							m.ExcTag = uint32(v160)
							m.ExcVals[0] = uint64(v161)
							m.ExcPending = 1
						}
					}
					v214 = int32(m.ExcTag)
					v215 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					F__ZN2ib5errorD2Ev(m, v22)
					mBase = m.M
					v219 = m.ExcPending
					if v219 != 0 {
					} else {
						{
							m.ExcTag = uint32(v214)
							m.ExcVals[0] = uint64(v215)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v89, v89__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v32, int32(12), v89, v89__h)
					base.Simd_p_v128_store(m, v32, int32(28), v89, v89__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(16853964)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4))) = int32(16)
					v102 = v13 + int32(48)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4))) = v102
					F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc(m, v102, int32(10), int32(0))
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						v108 = int32(m.ExcTag)
						v109 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v39
						v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 47, 1))))
						if v112 < int32(0) {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 44, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4)))
							if v116 == int32(0) {
							} else {
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v120 == int32(0) {
								} else {
									v124 = F_malloc_usable_size(m, v116)
									mBase = m.M
									v127 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v124))
								}
							}
							F_dlfree(m, v116)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(16853556)
						v131 = F__ZNSt3__26localeD1Ev(m, v87)
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
						} else {
							{
								m.ExcTag = uint32(v108)
								m.ExcVals[0] = uint64(v109)
								m.ExcPending = 1
							}
						}
						v160 = int32(m.ExcTag)
						v161 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v30
						v164 = F__ZNSt3__28ios_baseD2Ev(m, v38)
						mBase = m.M
						v165 = m.ExcPending
						if v165 != 0 {
						} else {
							{
								m.ExcTag = uint32(v160)
								m.ExcVals[0] = uint64(v161)
								m.ExcPending = 1
							}
						}
						v214 = int32(m.ExcTag)
						v215 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						F__ZN2ib5errorD2Ev(m, v22)
						mBase = m.M
						v219 = m.ExcPending
						if v219 != 0 {
						} else {
							{
								m.ExcTag = uint32(v214)
								m.ExcVals[0] = uint64(v215)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4))) = v102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = v102
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
						v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 47, 1))))
						if v137 < int32(0) {
							v140 = v136
						} else {
							v140 = v137
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4))) = v102 + v140
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16879556)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16879536)
						F__Z12dtuple_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPK8dtuple_t(m, v32, l0)
						mBase = m.M
						v148 = m.ExcPending
						if v148 != 0 {
							v149 = int32(m.ExcTag)
							v150 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v30
							v154 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED2Ev(m, v32, int32(16879568))
							mBase = m.M
							v155 = m.ExcPending
							if v155 != 0 {
							} else {
								{
									m.ExcTag = uint32(v149)
									m.ExcVals[0] = uint64(v150)
									m.ExcPending = 1
								}
							}
							v160 = int32(m.ExcTag)
							v161 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v30
							v164 = F__ZNSt3__28ios_baseD2Ev(m, v38)
							mBase = m.M
							v165 = m.ExcPending
							if v165 != 0 {
							} else {
								{
									m.ExcTag = uint32(v160)
									m.ExcVals[0] = uint64(v161)
									m.ExcPending = 1
								}
							}
							v214 = int32(m.ExcTag)
							v215 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							F__ZN2ib5errorD2Ev(m, v22)
							mBase = m.M
							v219 = m.ExcPending
							if v219 != 0 {
							} else {
								{
									m.ExcTag = uint32(v214)
									m.ExcVals[0] = uint64(v215)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v13+int32(152), v13+int32(16))
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								v199 = int32(m.ExcTag)
								v200 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v203 = F__ZN11rec_printerD1Ev(m, v32)
								mBase = m.M
								v204 = m.ExcPending
								if v204 != 0 {
								} else {
									{
										m.ExcTag = uint32(v199)
										m.ExcVals[0] = uint64(v200)
										m.ExcPending = 1
									}
								}
								v214 = int32(m.ExcTag)
								v215 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								F__ZN2ib5errorD2Ev(m, v22)
								mBase = m.M
								v219 = m.ExcPending
								if v219 != 0 {
								} else {
									{
										m.ExcTag = uint32(v214)
										m.ExcVals[0] = uint64(v215)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v175 = F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m, v28, v13+int32(152))
								mBase = m.M
								v176 = m.ExcPending
								if v176 != 0 {
									v177 = int32(m.ExcTag)
									v178 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v13
									v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 163, 1))))
									if v181 < int32(0) {
										v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
										if v185 == int32(0) {
										} else {
											v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v189 == int32(0) {
											} else {
												v193 = F_malloc_usable_size(m, v185)
												mBase = m.M
												v196 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v193))
											}
										}
										F_dlfree(m, v185)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v177)
										m.ExcVals[0] = uint64(v178)
										m.ExcPending = 1
									}
									v199 = int32(m.ExcTag)
									v200 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v13
									v203 = F__ZN11rec_printerD1Ev(m, v32)
									mBase = m.M
									v204 = m.ExcPending
									if v204 != 0 {
									} else {
										{
											m.ExcTag = uint32(v199)
											m.ExcVals[0] = uint64(v200)
											m.ExcPending = 1
										}
									}
									v214 = int32(m.ExcTag)
									v215 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v13
									F__ZN2ib5errorD2Ev(m, v22)
									mBase = m.M
									v219 = m.ExcPending
									if v219 != 0 {
									} else {
										{
											m.ExcTag = uint32(v214)
											m.ExcVals[0] = uint64(v215)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v221 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 163, 1))))
									if v221 < int32(0) {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
										v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
										if v225 == int32(0) {
										} else {
											v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v229 == int32(0) {
											} else {
												v233 = F_malloc_usable_size(m, v225)
												mBase = m.M
												v236 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v233))
											}
										}
										F_dlfree(m, v225)
										mBase = m.M
									} else {
									}
									v238 = F__ZN11rec_printerD1Ev(m, v32)
									mBase = m.M
									v239 = m.ExcPending
									if v239 != 0 {
										return
									} else {
										F__ZN2ib5errorD2Ev(m, v22)
										mBase = m.M
										v241 = m.ExcPending
										if v241 != 0 {
											return
										} else {
											m.G0 = v13 + int32(304)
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
