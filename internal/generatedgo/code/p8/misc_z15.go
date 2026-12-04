package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z15btr_read_failed7dberr_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	if l0 == int32(63) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v7 = F__Z24innodb_decryption_failedP3THDP12dict_table_t(m, int32(0), v6)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__Z15compare_double2PvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.F64_lt(v7, v8) != 0 {
		v11 = int32(-1)
	} else {
		v11 = base.F64_gt(v7, v8)
	}
	return v11
}
func F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v21 int32
	_ = v21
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
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 552, 4)))
	if v8 != 0 {
		v11 = F__ZN3THD20drop_temporary_tableEP5TABLEPbb(m, l0, l1, int32(0), int32(1))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 727, 1))))
		if v14 != 0 {
			v23 = int32(1)
		} else {
			v15 = int32(0)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 432, 4)))
			if v16 == v15 {
				v23 = v15
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
				v23 = v21
			}
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 340, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v24, int32(27))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 232, 4)))
			F__ZN11TDC_element5flushEP3THDb(m, v31, l0, int32(1))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				F__Z18close_thread_tableP3THDPP5TABLE(m, l0, l0+int32(208))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m, l0, v23, l2, l3, int32(20), int32(0))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__Z15fts_drop_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(704)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = l1
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v3
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639600, 0, 4)))
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(704)
	return v99
L2:
	;
	v99 = v42
	goto L1
L3:
	;
	v24 = v20
	v25 = v3
	v27 = int32(18639604)
	goto L6
L4:
	;
	goto L5
L5:
	;
	v62 = int32(0)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v63 == v62 {
		v99 = v62
		goto L1
	} else {
		goto L20
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v24
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v10+int32(8), v10+int32(48), int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v51 != 0 {
		v99 = v51
		goto L1
	} else {
		goto L19
	}
L8:
	;
	return int32(0)
L9:
	;
	v42 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v10+int32(48), int32(0))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v42 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v45 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	if v45 != int32(2) {
		goto L2
	} else {
		goto L14
	}
L12:
	;
	v51 = v25
	goto L13
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v52 != 0 {
		v24 = v52
		v25 = v51
		v27 = v27 + int32(4)
		goto L6
	} else {
		goto L18
	}
L14:
	;
	if v42 == int32(1000) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = v25
	goto L17
L16:
	;
	v50 = v42
	goto L17
L17:
	;
	v51 = v50
	goto L13
L18:
	;
	goto L7
L19:
	;
	goto L5
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(16))), 0, 4)))
	if v68 == int32(0) {
		v99 = v62
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v72 = v68 + int32(8)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if v73 == int32(0) {
		v99 = v62
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v79 = int32(0)
	v80 = v62
	goto L23
L23:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85*v79)), 0, 4)))
	v89 = F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t(m, l0, v88)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L8
	} else {
		goto L25
	}
L24:
	;
	v99 = v91
	goto L1
L25:
	;
	if v89 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v91 = v89
	goto L28
L27:
	;
	v91 = v80
	goto L28
L28:
	;
	v93 = v79 + int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if base.Ui32(v93) < base.Ui32(v94) {
		v79 = v93
		v80 = v91
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L24
}
func F__Z15fts_init_doc_idPK12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v12 = F___pthread_mutex_lock(m, v11)
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 8)))
	if v15 != v8 {
		v18 = F___pthread_mutex_unlock(m, v14)
		mBase = m.M
		m.G0 = v6 + int32(16)
		return
	} else {
		v23 = F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t(m, l0, int64(0), v6+int32(8), int32(0))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))))
			if v25&int32(2) == int32(0) {
				F__Z14fts_init_indexP12dict_table_tb(m, l0, int32(1))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
					v36 = v34 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v36)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
					v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 8))) = v40
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
					v44 = F___pthread_mutex_unlock(m, v43)
					mBase = m.M
					v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
					m.G0 = v6 + int32(16)
					return
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
				v36 = v34 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v36)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 160, 8))) = v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
				v44 = F___pthread_mutex_unlock(m, v43)
				mBase = m.M
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
				m.G0 = v6 + int32(16)
				return
			}
		}
	}
}
func F__Z15is_update_query16enum_sql_command(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32))), 27475920, 4)))
	return v4 & int32(1)
}
func F__Z15mysql_write_frmP18st_lock_param_typej(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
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
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v249 int64
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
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
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int64
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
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
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	v13 = m.G0
	v15 = v13 - int32(3296)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10312, 8)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4))) = v21
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = uint32(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = int32(8422881)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = int32(8573974)
	v34 = F_my_snprintf(m, v15+int32(2768), int32(512), int32(8506334), v15+int32(96))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v47 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(2240), int32(512), v42, v15+int32(2768), int32(8953159), int32(3))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4))) = int32(0)
	v54 = v15 + int32(1712)
	v56 = v15 + int32(2240)
	v61 = m.G0
	v63 = v61 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4))) = v15 + int32(80)
	if v56 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l1&int32(1) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	v66 = v54
	v67 = v56
	v68 = v65
	goto L8
L6:
	;
	v81 = v54
	goto L7
L7:
	;
	v86 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v86)
	goto L4
L8:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v71)
	if v71 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v81 = v66
	goto L7
L10:
	;
	v73 = int32(1)
	v66 = v66 + v73
	v67 = v67 + v73
	goto L8
L11:
	;
	goto L12
L12:
	;
	v78 = v68 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v80 != 0 {
		v67 = v80
		v68 = v78
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	m.G0 = v15 + int32(3296)
	return v702
L15:
	;
	if l1&int32(8) != 0 {
		goto L40
	} else {
		goto L41
	}
L16:
	;
	if l1&int32(32) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 660, 4)))
	if v112 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v106 = F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m, v94, v95, v96, l0-int32(-64), v100, l0+int32(44), l0+int32(60), int32(-2))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	if v106 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v702 = int32(1)
	goto L14
L21:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v118 = F__Z33generate_partition_syntax_for_frmP3THDP14partition_infoPjP14HA_CREATE_INFOP10Alter_info(m, v113, v112, v15+int32(124), v116, v117)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 96, 4))) = v128
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler(m, v15+int32(2768), v132, v133+int32(8), v136, v133-int32(-64), v139, v140, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L1
	} else {
		goto L28
	}
L24:
	;
	if v118 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v702 = int32(1)
	goto L14
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 248, 4))) = v118
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 324, 4))) = v124
	goto L23
L28:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2768, 4)))
	if v145 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 128, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2772, 4)))
	v156 = F__Z9writefilePKcS0_S0_bPKhm(m, v15+int32(1712), v149, v150, v152&int32(1), v145, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v702 = int32(1)
	goto L14
L32:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2768, 4)))
	F_my_free(m, v158)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v156 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	v167 = int32(0)
	v170 = F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m, v164, v15+int32(2240), v167, v167, v167)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L1
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v177 = F_my_delete(m, v15+int32(1712), int32(0))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L1
	} else {
		goto L39
	}
L37:
	;
	if v170 == int32(0) {
		goto L15
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	goto L31
L40:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v190 = v188 + int32(2214)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2768, 4))) = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 140, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 1296, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 10620, 4)))
	v198 = F_strlen(m, v190)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2772, 4))) = v198
	v202 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4))) = v202
	v205 = v15 + int32(1184)
	v210 = m.G0
	v212 = v210 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4))) = v15 - int32(-64)
	if v190 == v202 {
		v242 = v205
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	v314 = l1 & int32(16)
	if v314 != 0 {
		goto L69
	} else {
		goto L70
	}
L43:
	;
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 28, 8))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 10620, 4))) = int32(0)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 140, 4))) = v253
	v255 = int32(1)
	v259 = v188 + int32(44)
	v261 = v188 + int32(52)
	v263 = F__Z20ddl_log_create_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_b(m, v17, v253, v15+int32(2768), v259, v261, v255)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L1
	} else {
		goto L57
	}
L44:
	;
	v247 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v247)
	goto L43
L45:
	;
	v216 = v15 + int32(1696)
	v217 = v205
	v219 = v190
	goto L46
L46:
	;
	if v217 == v216 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v242 = v223
	goto L44
L48:
	;
	v242 = v216
	goto L44
L49:
	;
	goto L50
L50:
	;
	v223 = v217
	v225 = v219
	goto L52
L51:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4))) = v237 + int32(4)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	if v241 != 0 {
		v217 = v223
		v219 = v241
		goto L46
	} else {
		goto L56
	}
L52:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v228)
	if v228 == int32(0) {
		goto L51
	} else {
		goto L54
	}
L53:
	;
	v242 = v216
	goto L44
L54:
	;
	v232 = int32(1)
	v235 = v223 + v232
	if v235 != v216 {
		v223 = v235
		v225 = v225 + v232
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	goto L47
L57:
	;
	if v263 != 0 {
		v702 = v255
		goto L14
	} else {
		goto L58
	}
L58:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v273 = F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m, v186, v187, v265, l0-int32(-64), v196, l0+int32(44), l0+int32(60), int32(-2))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	if v273 != 0 {
		v702 = v255
		goto L14
	} else {
		goto L60
	}
L60:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 96, 4))) = v276
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler(m, v15+int32(656), v186, v261, v187, v280-int32(-64), v283, v284, v196)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 656, 4)))
	if v287 == int32(0) {
		v702 = v255
		goto L14
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 10620, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 140, 4))) = v192
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 128, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 660, 4)))
	v300 = F__Z9writefilePKcS0_S0_bPKhm(m, v15+int32(1184), v294, v295, v296&int32(1), v287, v299)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 656, 4)))
	F_my_free(m, v302)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	if v300 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v702 = int32(0)
	goto L14
L66:
	;
	goto L67
L67:
	;
	v311 = F_my_delete(m, v15+int32(1184), int32(0))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v702 = v255
	goto L14
L69:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v323 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(2768), int32(512), v319, v320, int32(8953159), int32(0))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L1
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	if l1&int32(2) == int32(0) {
		goto L114
	} else {
		goto L115
	}
L72:
	;
	v325 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = int32(27401568)
	v330 = v15 + int32(1184)
	v333 = v15 + int32(2768)
	v337 = m.G0
	v339 = v337 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 12, 4))) = v15 + int32(48)
	if v333 == v325 {
		v369 = v330
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 10312, 8)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v379
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = uint32(v377)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(8538224)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = int32(8573974)
	v392 = F_my_snprintf(m, v15+int32(128), int32(512), int32(8506334), v15+int32(32))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L1
	} else {
		goto L87
	}
L74:
	;
	v374 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v374)
	goto L73
L75:
	;
	v343 = v15 + int32(1697)
	v344 = v330
	v346 = v333
	goto L76
L76:
	;
	if v344 == v343 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v369 = v350
	goto L74
L78:
	;
	v369 = v343
	goto L74
L79:
	;
	goto L80
L80:
	;
	v350 = v344
	v352 = v346
	goto L82
L81:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 12, 4))) = v364 + int32(4)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	if v368 != 0 {
		v344 = v350
		v346 = v368
		goto L76
	} else {
		goto L86
	}
L82:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))) = uint8(v355)
	if v355 == int32(0) {
		goto L81
	} else {
		goto L84
	}
L83:
	;
	v369 = v343
	goto L74
L84:
	;
	v359 = int32(1)
	v362 = v350 + v359
	if v362 != v343 {
		v350 = v362
		v352 = v352 + v359
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	goto L77
L87:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	v403 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(656), int32(512), v398, v15+int32(128), int32(8953159), int32(3))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L1
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(27401568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = int32(0)
	v410 = v15 + int32(128)
	v412 = v15 + int32(656)
	v413 = int32(16)
	v417 = m.G0
	v419 = v417 - v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 12, 4))) = v15 + v413
	if v412 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v446 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4)))
	v450 = v15 + int32(656)
	v452 = v15 + int32(2768)
	v453 = m.G0
	v455 = v453 - int32(128)
	m.G0 = v455
	base.MemoryFill(m, v455+int32(32), int32(0), int32(96))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 104, 4))) = v448
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 120, 4))) = int32(3)
	v465 = int32(27401568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 24, 4))) = v465
	v468 = F_strlen(m, v465)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 8, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 28, 4))) = v468
	v471 = F_strlen(m, v452)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 16, 4))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 12, 4))) = v471
	v474 = F_strlen(m, v450)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 20, 4))) = v474
	v480 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v455+int32(8), v455+int32(4))
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L1
	} else {
		goto L99
	}
L90:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 12, 4)))
	v422 = v410
	v423 = v412
	v424 = v421
	goto L93
L91:
	;
	v437 = v410
	goto L92
L92:
	;
	v442 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))) = uint8(v442)
	goto L89
L93:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))) = uint8(v427)
	if v427 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v437 = v422
	goto L92
L95:
	;
	v429 = int32(1)
	v422 = v422 + v429
	v423 = v423 + v429
	goto L93
L96:
	;
	goto L97
L97:
	;
	v434 = v424 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 12, 4))) = v434
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	if v436 != 0 {
		v423 = v436
		v424 = v434
		goto L93
	} else {
		goto L98
	}
L98:
	;
	goto L94
L99:
	;
	if v480 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 12, 4))) = v486
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 8, 4))) = v485
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = v485
	goto L103
L101:
	;
	goto L102
L102:
	;
	m.G0 = v455 + int32(128)
	if v480 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L102
L104:
	;
	v508 = F___pthread_mutex_unlock(m, int32(27500920))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v444
	v510 = int32(1)
	v516 = F_my_rename(m, v15+int32(1184), v15+int32(128), int32(16))
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L1
	} else {
		goto L110
	}
L105:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	v500 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v496, int32(0), v17+int32(4))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L1
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v505 = F___pthread_mutex_unlock(m, int32(27500920))
	mBase = m.M
	v702 = int32(1)
	goto L14
L108:
	;
	if v500 == int32(0) {
		goto L104
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	if v516 != 0 {
		v702 = v510
		goto L14
	} else {
		goto L111
	}
L111:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 4, 4)))
	v526 = F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m, v519, v15+int32(656), v15+int32(2768), int32(2), int32(0))
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L1
	} else {
		goto L112
	}
L112:
	;
	if v526 != 0 {
		v702 = v510
		goto L14
	} else {
		goto L113
	}
L113:
	;
	goto L71
L114:
	;
	v702 = int32(0)
	goto L14
L115:
	;
	goto L116
L116:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 8, 4)))
	v548 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(2768), int32(512), v544, v545, int32(8953159), int32(0))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L1
	} else {
		goto L117
	}
L117:
	;
	v550 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v550
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(27401568)
	v555 = v15 + int32(1184)
	v558 = v15 + int32(2768)
	v560 = m.G0
	v562 = v560 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 12, 4))) = v15
	if v558 == v550 {
		v592 = v555
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v314 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L119:
	;
	v597 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 1))) = uint8(v597)
	goto L118
L120:
	;
	v566 = v15 + int32(1696)
	v567 = v555
	v569 = v558
	goto L121
L121:
	;
	if v567 == v566 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v592 = v573
	goto L119
L123:
	;
	v592 = v566
	goto L119
L124:
	;
	goto L125
L125:
	;
	v573 = v567
	v575 = v569
	goto L127
L126:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 12, 4))) = v587 + int32(4)
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4)))
	if v591 != 0 {
		v567 = v573
		v569 = v591
		goto L121
	} else {
		goto L131
	}
L127:
	;
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v578)
	if v578 == int32(0) {
		goto L126
	} else {
		goto L129
	}
L128:
	;
	v592 = v566
	goto L119
L129:
	;
	v582 = int32(1)
	v585 = v573 + v582
	if v585 != v566 {
		v573 = v585
		v575 = v575 + v582
		goto L127
	} else {
		goto L130
	}
L130:
	;
	goto L128
L131:
	;
	goto L122
L132:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	v694 = F__Z23ddl_log_increment_phasej(m, v693)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L1
	} else {
		goto L159
	}
L133:
	;
	v601 = int32(1)
	v605 = F_my_delete(m, v15+int32(1184), int32(16))
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L1
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v624 = int32(1)
	v630 = F_my_rename(m, v15+int32(1712), v15+int32(1184), int32(16))
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L1
	} else {
		goto L143
	}
L136:
	;
	if v605 != 0 {
		v689 = v601
		goto L132
	} else {
		goto L137
	}
L137:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 4)))
	v615 = F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m, v608, v15+int32(2768), v15+int32(2240), int32(1), int32(0))
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L1
	} else {
		goto L138
	}
L138:
	;
	if v615 != 0 {
		v689 = v601
		goto L132
	} else {
		goto L139
	}
L139:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 4)))
	v619 = F__Z23ddl_log_increment_phasej(m, v618)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L1
	} else {
		goto L140
	}
L140:
	;
	if v619 != 0 {
		v689 = v601
		goto L132
	} else {
		goto L141
	}
L141:
	;
	F__Z12ddl_log_syncv(m)
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L1
	} else {
		goto L142
	}
L142:
	;
	goto L135
L143:
	;
	if v630 != 0 {
		v689 = v624
		goto L132
	} else {
		goto L144
	}
L144:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 4, 4)))
	v640 = F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m, v633, v15+int32(2768), v15+int32(2240), int32(2), int32(0))
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L1
	} else {
		goto L145
	}
L145:
	;
	if v640 != 0 {
		v689 = v624
		goto L132
	} else {
		goto L146
	}
L146:
	;
	if l1&int32(4) == int32(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v689 = int32(0)
	goto L132
L148:
	;
	if v539 == int32(0) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v655 = F__Z33generate_partition_syntax_for_frmP3THDP14partition_infoPjP14HA_CREATE_INFOP10Alter_info(m, v650, v539, v15+int32(124), v653, v654)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L1
	} else {
		goto L150
	}
L150:
	;
	if v655 == int32(0) {
		v689 = v624
		goto L132
	} else {
		goto L151
	}
L151:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4)))
	v661 = v659 + int32(1)
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 768, 4)))
	if base.Ui32(v662) < base.Ui32(v661) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 324, 4))) = v677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 764, 4))) = v677
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 248, 4))) = v655
	goto L147
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 768, 4))) = v661
	v667 = F_strmake_root(m, v649+int32(68), v655, v659)
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L1
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	if v661 == int32(0) {
		goto L152
	} else {
		goto L158
	}
L156:
	;
	if v667 == int32(0) {
		v689 = v624
		goto L132
	} else {
		goto L157
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 760, 4))) = v667
	goto L152
L158:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 760, 4)))
	base.MemoryCopy(m, v674, v655, v661)
	goto L152
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 4))) = int32(0)
	F__Z12ddl_log_syncv(m)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L1
	} else {
		goto L160
	}
L160:
	;
	v702 = v689
	goto L14
}
func F__Z15part_type_errorP3THDP14partition_infoPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(592)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 328, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 312, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4))) = v10 + int32(334)
	goto L3
L1:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 1))))
	if v217 == int32(1) {
		goto L84
	} else {
		goto L85
	}
L2:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
	if v197 != int32(1) {
		goto L1
	} else {
		goto L78
	}
L3:
	;
	v25 = F__ZNK14partition_info13gen_part_typeEP3THDP6String(m, l3, l0, v10+int32(312))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v178 = int32(m.ExcTag)
	v179 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 1))))
	if v182 == int32(1) {
		goto L69
	} else {
		goto L70
	}
L6:
	;
	if v25 < int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v30 = v10 + int32(316)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 4)))
	v33 = v31 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 4))) = v33
	if l1 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v35 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 2))) = uint16(v35)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v10 + int32(54)
	goto L12
L9:
	;
	goto L10
L10:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	if v144 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L11:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
	if v130 != int32(1) {
		goto L1
	} else {
		goto L48
	}
L12:
	;
	v48 = F__ZNK14partition_info13gen_part_typeEP3THDP6String(m, l1, l0, v10+int32(32))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v111 = int32(m.ExcTag)
	v112 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
	if v115 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L15:
	;
	if v48 < int32(0) {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	v54 = v52 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v54
	v56 = int32(8953159)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	if v58 == int32(0) {
		v76 = v56
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	if v77 == int32(0) {
		v97 = v56
		goto L28
	} else {
		goto L29
	}
L18:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))))
	if v61 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	if base.Ui32(v64) <= base.Ui32(v54) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v58)), 0, 1))))
	if v63 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v76 = v58
	goto L17
L22:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v76 = v75
	goto L17
L23:
	;
	v68 = F__ZN13Binary_string11realloc_rawEm(m, v10+int32(36), v52)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L14
	} else {
		goto L26
	}
L24:
	;
	v71 = v58
	goto L25
L25:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v54)), 0, 1))) = uint8(v73)
	goto L22
L26:
	;
	if v68 != 0 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v71 = v70
	goto L25
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v76
	F_my_error(m, int32(4113), int32(0), v10+int32(16))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L14
	} else {
		goto L39
	}
L29:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 4)))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 1))))
	if v81 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 324, 4)))
	if base.Ui32(v84) <= base.Ui32(v80) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v77)), 0, 1))))
	if v83 != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v97 = v77
	goto L28
L33:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	v97 = v95
	goto L28
L34:
	;
	v88 = F__ZN13Binary_string11realloc_rawEm(m, v30, v80+int32(1))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L14
	} else {
		goto L37
	}
L35:
	;
	v91 = v77
	goto L36
L36:
	;
	v93 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v80)), 0, 1))) = uint8(v93)
	goto L33
L37:
	;
	if v88 != 0 {
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	v91 = v90
	goto L36
L39:
	;
	goto L2
L40:
	;
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v118)
	goto L43
L41:
	;
	goto L42
L42:
	;
	{
		m.ExcTag = uint32(v111)
		m.ExcVals[0] = uint64(v112)
		m.ExcPending = 1
	}
	goto L5
L43:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	F_my_free(m, v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L5
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v133)
	goto L49
L49:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	F_my_free(m, v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L5
	} else {
		goto L53
	}
L52:
	;
	goto L1
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l2
	F_my_error(m, int32(4113), int32(0), v10)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L5
	} else {
		goto L68
	}
L55:
	;
	v165 = int32(8953159)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 1))))
	if v148 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v33)), 0, 1))))
	if v152 == int32(0) {
		v165 = v144
		goto L54
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 324, 4)))
	if base.Ui32(v155) <= base.Ui32(v33) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L60
L62:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	v165 = v164
	goto L54
L63:
	;
	v157 = F__ZN13Binary_string11realloc_rawEm(m, v30, v31)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L5
	} else {
		goto L66
	}
L64:
	;
	v160 = v144
	goto L65
L65:
	;
	v162 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v33)), 0, 1))) = uint8(v162)
	goto L62
L66:
	;
	if v157 != 0 {
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	v160 = v159
	goto L65
L68:
	;
	goto L1
L69:
	;
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 1))) = uint8(v185)
	goto L72
L70:
	;
	goto L71
L71:
	;
	{
		m.ExcTag = uint32(v178)
		m.ExcVals[0] = uint64(v179)
		m.ExcPending = 1
	}
	goto L76
L72:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	F_my_free(m, v187)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L71
L74:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L73
L76:
	;
	return
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 1))) = uint8(v200)
	goto L79
L79:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	F_my_free(m, v202)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L1
L81:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L76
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
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 1))) = uint8(v220)
	goto L87
L85:
	;
	goto L86
L86:
	;
	m.G0 = v10 + int32(592)
	return
L87:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
	F_my_free(m, v222)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L86
L89:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L76
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
