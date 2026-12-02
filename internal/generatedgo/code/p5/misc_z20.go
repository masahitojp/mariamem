package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z20fts_find_index_cachePK11fts_cache_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	if v9 == v3 {
		v26 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v26
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v14 = v13
	v17 = v9
	goto L3
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if l1 != v19 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v26 = v14
	goto L1
L5:
	;
	v23 = v17 - int32(1)
	if v23 != 0 {
		v14 = v14 + v12
		v17 = v23
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v26 = v3
	goto L1
}
func F__Z20ibb_write_xa_prepareP3THDP31handler_binlog_event_group_infoh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v95 int64
	_ = v95
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v143 int32
	_ = v143
	var v147 int64
	_ = v147
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v153 int64
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int64
	_ = v161
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int64
	_ = v174
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612428, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619096, 0, 4)))
	if v43 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	v17 = v9 + int32(40) + v10<<(uint(int32(5))%32)
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	v24 = F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m, v8, v6, v11, v12, v18+int64(1), v11, v21, v22, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v30 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	v32 = int64(0)
	v37 = F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m, v8, v6, v30, v31, v32, v32, v32, v32, v32)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v41 = v24
	goto L1
L7:
	;
	v41 = v37
	goto L1
L8:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
	F__Z15log_write_up_toybPK19completion_callback(m, v44, v43&int32(1), int32(0))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	if v50 != int64(-1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L10
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(-1)
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v62 = F___pthread_mutex_lock(m, int32(27587252))
	mBase = m.M
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612208, 0, 8)))
	if base.Ui64(v55) <= base.Ui64(v64) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	return v41
L15:
	;
	goto L14
L16:
	;
	v185 = F___pthread_mutex_unlock(m, int32(27587252))
	mBase = m.M
	goto L15
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612224, 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612228, 0, 4)))
	if v67 != v69+int32(1024) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v75 = v67 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612224, 0, 4))) = v75
	v77 = v75
	goto L20
L19:
	;
	v77 = v67
	goto L20
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612208, 0, 8))) = v55
	v85 = (v77 - int32(1)) & int32(1023) * int32(24)
	v87 = v85 + int32(27587624)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 8))) = v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8))) = v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(27587640))), 0, 8))) = v56
	v95 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if v77 == v69 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612200, 0, 8)))
	if v174 != int64(0) {
		goto L16
	} else {
		goto L38
	}
L22:
	;
	v102 = v69&int32(1023)*int32(24) + int32(27587624)
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	if base.Ui64(v95) < base.Ui64(v103) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v106 = v69 + int32(1)
	if v77 == v106 {
		v129 = v77
		v132 = v102
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612228, 0, 4))) = v129
	v137 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 8)))
	if base.Ui64(v137) <= base.Ui64(v138+int64(1)) {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	v112 = v106
	v114 = v102
	goto L26
L26:
	;
	v120 = v112&int32(1023)*int32(24) + int32(27587624)
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	if base.Ui64(v95) < base.Ui64(v121) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v129 = v77
	v132 = v120
	goto L24
L28:
	;
	v129 = v112
	v132 = v114
	goto L24
L29:
	;
	goto L30
L30:
	;
	v124 = v112 + int32(1)
	if v77 != v124 {
		v112 = v124
		v114 = v120
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v143 = int32(3)
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v138)&v143<<(uint(v143)%32), int32(27587360), 8))), uint64(v147))
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 8)))
	v151 = v150
	goto L34
L33:
	;
	v151 = v138
	goto L34
L34:
	;
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612216, 0, 8)))
	if v151 != v153 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v156 = int32(3)
	v159 = base.I32_wrap_i64(v153) & v156 << (uint(v156) % 32)
	v161 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v159, int32(27587392), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v159, int32(27587360), 8))), uint64(v161))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612216, 0, 8))) = v165
	goto L37
L36:
	;
	goto L37
L37:
	;
	v169 = F_pthread_cond_broadcast(m, int32(27587280))
	mBase = m.M
	v171 = F___pthread_mutex_unlock(m, int32(27587252))
	mBase = m.M
	goto L15
L38:
	;
	v178 = F_pthread_cond_signal(m, int32(27587280))
	mBase = m.M
	goto L16
}
func F__Z20init_read_record_idxP11READ_RECORDP3THDP5TABLEbjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 424, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 288, 4)))
		base.MemoryCopy(m, v10, v11, v9)
	} else {
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 576, 4)))
	if v14 == int32(0) {
	} else {
		if v14 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 188, 4)))
			base.MemoryFill(m, v19, int32(255), v14)
		}
	}
	v22 = int32(0)
	base.MemoryFill(m, l0+int32(8), v22, int32(88))
	v28 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))) = uint8(v28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(9888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 472, 4))) = v22
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 404, 4)))
	if v37 != 0 {
		v54 = v22
		if l4 != 0 {
			v57 = int32(9889)
		} else {
			v57 = int32(9890)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v57
		return v54
	} else {
		v39 = F__ZN7handler13ha_index_initEjb(m, v36, l3, int32(1))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			if v39 == int32(0) {
				v54 = v22
				if l4 != 0 {
					v57 = int32(9889)
				} else {
					v57 = int32(9890)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v57
				return v54
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 40, 4)))
				m.T0[v48].(func(*base.Module, int32, int32, int32))(m, v45, v39, int32(0))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					v54 = int32(1)
					if l4 != 0 {
						v57 = int32(9889)
					} else {
						v57 = int32(9890)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v57
					return v54
				}
			}
		}
	}
}
func F__Z20lock_trx_handle_waitP5trx_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	v7 = base.AtomicLoad32_8u(m, l0, int32(192))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	if v11 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v337 = int32(16)
	goto L3
L3:
	;
	return v337
L4:
	;
	v15 = base.AtomicLoad32_8u(m, l0, int32(192))
	return v15 << (uint(int32(4)) % 32)
L5:
	;
	goto L6
L6:
	;
	v20 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	v23 = base.AtomicLoad32_8u(m, l0, int32(192))
	if v23 != 0 {
		v330 = int32(16)
		goto L7
	} else {
		goto L8
	}
L7:
	;
	F__ZN10lock_sys_t14deadlock_checkEv(m)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L119
	} else {
		goto L159
	}
L8:
	;
	v24 = int32(0)
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	if v26 == v24 {
		v330 = v24
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v29 = m.G0
	goto L14
L10:
	;
	v330 = v323
	goto L7
L11:
	;
	goto L143
L12:
	;
	goto L127
L13:
	;
	v239 = int32(15)
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 57, 1))))
	if v240&int32(1) == int32(0) {
		v247 = v239
		goto L12
	} else {
		goto L125
	}
L14:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 1))))
	if v30&int32(8) != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v229 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	if v229 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L119
	} else {
		goto L120
	}
L17:
	;
	if v54 == int32(0) {
		v185 = v26
		goto L77
	} else {
		goto L78
	}
L18:
	;
	goto L21
L19:
	;
	goto L20
L20:
	;
	goto L31
L21:
	;
	v33 = int32(27585408)
	goto L27
L24:
	;
	goto L17
L25:
	;
	v54 = v52
	goto L24
L26:
	;
	v52 = int32(10)
	goto L25
L27:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	switch v40&int32(2147483647) - int32(2147483646) {
	case 0:
		v52 = int32(6)
		goto L25
	case 1:
		goto L26
	default:
		goto L29
	}
L28:
	;
	v54 = int32(0)
	goto L24
L29:
	;
	v48 = base.AtomicRmwCmpxchg32(m, v33, int32(0), v40, v40+int32(1))
	if v48 != v40 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v60 = int32(0)
	v64 = base.AtomicRmwCmpxchg32(m, int32(27585408), v60, v60, int32(2147483647))
	goto L35
L32:
	;
	if v64 != 0 {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	goto L32
L35:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	goto L61
L39:
	;
	v97 = int32(15)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 57, 1))))
	if v98&int32(1) == int32(0) {
		v105 = v97
		goto L38
	} else {
		goto L59
	}
L40:
	;
	if v77 != 0 {
		goto L51
	} else {
		goto L52
	}
L41:
	;
	v70 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	goto L44
L42:
	;
	goto L43
L43:
	;
	v83 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	v95 = v83
	goto L39
L44:
	;
	v73 = int32(0)
	v77 = base.AtomicRmwCmpxchg32(m, int32(27585408), v73, v73, int32(2147483647))
	goto L48
L47:
	;
	goto L40
L48:
	;
	goto L50
L50:
	;
	goto L47
L51:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27585408))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L16
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v88 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	v90 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	v92 = base.AtomicLoad32_8u(m, l0, int32(192))
	if v92 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L53
L55:
	;
	v105 = int32(16)
	goto L38
L56:
	;
	goto L57
L57:
	;
	if v90 != 0 {
		v95 = v90
		goto L39
	} else {
		goto L58
	}
L58:
	;
	v105 = int32(0)
	goto L38
L59:
	;
	F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m, v95)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L16
	} else {
		goto L60
	}
L60:
	;
	v105 = v97
	goto L38
L61:
	;
	v108 = int32(27585408)
	goto L65
L64:
	;
	v323 = v105
	goto L10
L65:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v120 = int32(1)
	v124 = v119 & int32(2147483647)
	if v124 != v120 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v131 != 0 {
		goto L74
	} else {
		goto L75
	}
L67:
	;
	v127 = v119 - v120
	goto L69
L68:
	;
	v127 = int32(0)
	goto L69
L69:
	;
	if v124 != int32(2147483647) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v131 = v127
	goto L72
L71:
	;
	v131 = int32(0)
	goto L72
L72:
	;
	v133 = base.AtomicRmwCmpxchg32(m, v108, int32(0), v119, v131)
	if v133 != v119 {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	goto L66
L74:
	;
	goto L64
L75:
	;
	v135 = int32(0)
	if base.B2i32(v118 == v135)&base.B2i32(v135 <= v119) != 0 {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	F___wasilibc_futex_wake_wasix(m, v108, v124)
	mBase = m.M
	goto L74
L77:
	;
	goto L97
L78:
	;
	v147 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	goto L79
L79:
	;
	v148 = int32(27585408)
	goto L85
L80:
	;
	if v169 != 0 {
		goto L89
	} else {
		goto L90
	}
L82:
	;
	goto L80
L83:
	;
	v169 = v167
	goto L82
L84:
	;
	v167 = int32(10)
	goto L83
L85:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	switch v155&int32(2147483647) - int32(2147483646) {
	case 0:
		v167 = int32(6)
		goto L83
	case 1:
		goto L84
	default:
		goto L87
	}
L86:
	;
	v169 = int32(0)
	goto L82
L87:
	;
	v163 = base.AtomicRmwCmpxchg32(m, v148, int32(0), v155, v155+int32(1))
	if v163 != v155 {
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27585408))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L16
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v177 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	v179 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	v181 = base.AtomicLoad32_8u(m, l0, int32(192))
	if v181 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	goto L91
L93:
	;
	v284 = int32(16)
	goto L11
L94:
	;
	goto L95
L95:
	;
	if v179 != 0 {
		v185 = v179
		goto L77
	} else {
		goto L96
	}
L96:
	;
	v284 = int32(0)
	goto L11
L97:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 40, 4)))
	v188 = v186 + int32(280)
	v190 = int32(0)
	v194 = base.AtomicRmwCmpxchg32(m, v188, v190, v190, int32(2147483647))
	goto L101
L98:
	;
	if v194 != 0 {
		goto L105
	} else {
		goto L106
	}
L100:
	;
	goto L98
L101:
	;
	goto L103
L103:
	;
	goto L100
L104:
	;
	if v206 != 0 {
		goto L115
	} else {
		goto L116
	}
L105:
	;
	v200 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	goto L108
L106:
	;
	goto L107
L107:
	;
	v212 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	v238 = v212
	goto L13
L108:
	;
	v202 = int32(0)
	v206 = base.AtomicRmwCmpxchg32(m, v188, v202, v202, int32(2147483647))
	goto L112
L111:
	;
	goto L104
L112:
	;
	goto L114
L114:
	;
	goto L111
L115:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v188)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L16
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v216 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	goto L15
L118:
	;
	goto L117
L119:
	;
	return int32(0)
L120:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L121:
	;
	v247 = int32(0)
	goto L12
L122:
	;
	goto L123
L123:
	;
	v234 = base.AtomicLoad32_8u(m, l0, int32(192))
	if v234 == int32(0) {
		v238 = v229
		goto L13
	} else {
		goto L124
	}
L124:
	;
	v247 = int32(16)
	goto L12
L125:
	;
	F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m, v238)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L119
	} else {
		goto L126
	}
L126:
	;
	v247 = v239
	goto L12
L127:
	;
	goto L131
L128:
	;
	v284 = v247
	goto L11
L130:
	;
	goto L128
L131:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v260 = int32(1)
	v264 = v259 & int32(2147483647)
	if v264 != v260 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v271 != 0 {
		goto L140
	} else {
		goto L141
	}
L133:
	;
	v267 = v259 - v260
	goto L135
L134:
	;
	v267 = int32(0)
	goto L135
L135:
	;
	if v264 != int32(2147483647) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v271 = v267
	goto L138
L137:
	;
	v271 = int32(0)
	goto L138
L138:
	;
	v273 = base.AtomicRmwCmpxchg32(m, v188, int32(0), v259, v271)
	if v273 != v259 {
		goto L131
	} else {
		goto L139
	}
L139:
	;
	goto L132
L140:
	;
	goto L130
L141:
	;
	v275 = int32(0)
	if base.B2i32(v258 == v275)&base.B2i32(v275 <= v259) != 0 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	F___wasilibc_futex_wake_wasix(m, v188, v264)
	mBase = m.M
	goto L140
L143:
	;
	v287 = int32(27585408)
	goto L147
L144:
	;
	v323 = v284
	goto L10
L146:
	;
	goto L144
L147:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v299 = int32(1)
	v303 = v298 & int32(2147483647)
	if v303 != v299 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v310 != 0 {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	v306 = v298 - v299
	goto L151
L150:
	;
	v306 = int32(0)
	goto L151
L151:
	;
	if v303 != int32(2147483647) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v310 = v306
	goto L154
L153:
	;
	v310 = int32(0)
	goto L154
L154:
	;
	v312 = base.AtomicRmwCmpxchg32(m, v287, int32(0), v298, v310)
	if v312 != v298 {
		goto L147
	} else {
		goto L155
	}
L155:
	;
	goto L148
L156:
	;
	goto L146
L157:
	;
	v314 = int32(0)
	if base.B2i32(v297 == v314)&base.B2i32(v314 <= v298) != 0 {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	F___wasilibc_futex_wake_wasix(m, v287, v303)
	mBase = m.M
	goto L156
L159:
	;
	v334 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	v337 = v330
	goto L3
}
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v203, v203__h uint64
	_, _ = v203, v203__h
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v258 int32
	_ = v258
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v322 int32
	_ = v322
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v347, v347__h uint64
	_, _ = v347, v347__h
	var v350, v350__h uint64
	_, _ = v350, v350__h
	var v353, v353__h uint64
	_, _ = v353, v353__h
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v364 int32
	_ = v364
	var v367, v367__h uint64
	_, _ = v367, v367__h
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v396 int32
	_ = v396
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v439 int32
	_ = v439
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v621 int32
	_ = v621
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v730 int32
	_ = v730
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v764 int32
	_ = v764
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v786 int32
	_ = v786
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v828, v828__h uint64
	_, _ = v828, v828__h
	var v837 int32
	_ = v837
	var v838, v838__h uint64
	_, _ = v838, v838__h
	var v840, v840__h uint64
	_, _ = v840, v840__h
	var v841, v841__h uint64
	_, _ = v841, v841__h
	var v847, v847__h uint64
	_, _ = v847, v847__h
	var v850 int32
	_ = v850
	var v855 int32
	_ = v855
	var v862 int32
	_ = v862
	var v876 int32
	_ = v876
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v913 int32
	_ = v913
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v958 int32
	_ = v958
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v997 int32
	_ = v997
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1023, v1023__h uint64
	_, _ = v1023, v1023__h
	var v1032 int32
	_ = v1032
	var v1033, v1033__h uint64
	_, _ = v1033, v1033__h
	var v1037, v1037__h uint64
	_, _ = v1037, v1037__h
	var v1041 int32
	_ = v1041
	var v1048, v1048__h uint64
	_, _ = v1048, v1048__h
	var v1050 int32
	_ = v1050
	var v1053, v1053__h uint64
	_, _ = v1053, v1053__h
	var v1058 int32
	_ = v1058
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1100 int32
	_ = v1100
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1111 int32
	_ = v1111
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1137 int32
	_ = v1137
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1201, v1201__h uint64
	_, _ = v1201, v1201__h
	var v1203 int32
	_ = v1203
	var v1208 int32
	_ = v1208
	var v1226 int32
	_ = v1226
	var v1235 int32
	_ = v1235
	var v1254 int32
	_ = v1254
	var v1259 int32
	_ = v1259
	var v1276 int32
	_ = v1276
	var v1317 int32
	_ = v1317
	var v1324 int32
	_ = v1324
	var v1328 int32
	_ = v1328
	var v1333 int32
	_ = v1333
	v7 = int32(0)
	v20 = int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	if v22&v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(l4) < base.Ui32(v103) {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	v29 = v27 & int32(7)
	if v29 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 2))))
	v68 = int32(8)
	v76 = int32(base.Ui32((v67<<(uint(v68)%32)|int32(base.Ui32(v67)>>(uint(v68)%32)))&int32(2046)) >> (uint(int32(1)) % 32))
	v77 = int32(0)
	if l3 == v77 {
		v101 = v77
		v103 = v76
		goto L1
	} else {
		goto L15
	}
L5:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v47&int32(4096) != 0 {
		v101 = v7
		v103 = int32(2)
		goto L1
	} else {
		goto L10
	}
L6:
	;
	switch v29 - int32(1) {
	case 0:
		goto L5
	default:
		v101 = v7
		v103 = v20
		goto L1
	case 3:
		goto L9
	}
L7:
	;
	v39 = v7
	goto L8
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	v101 = v39
	v103 = v42&int32(1023) + v39
	goto L1
L9:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(5))), 0, 1))))
	v35 = int32(48)
	v39 = base.B2i32(v34&v35 == v35)
	goto L8
L10:
	;
	if v47&int32(64) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v101 = v7
	v103 = v60&int32(1023) + int32(1)
	goto L1
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v60 = int32(base.Ui32(v54) >> (uint(int32(10)) % 32))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	v60 = v59
	goto L11
L15:
	;
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(5))), 0, 2))))
	v85 = int32(8)
	if base.Ui32((v82&int32(63743)<<(uint(v85)%32)|int32(base.Ui32(v82&int32(63488))>>(uint(v85)%32)))&int32(65535)) < base.Ui32(int32(9)) {
		v101 = v77
		v103 = v76
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v98 = v96 & int32(1023)
	if base.Ui32(v76) < base.Ui32(v98) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v100 = v98
	goto L19
L18:
	;
	v100 = v76
	goto L19
L19:
	;
	v101 = v77
	v103 = v100
	goto L1
L20:
	;
	v105 = l4
	goto L22
L21:
	;
	v105 = v103
	goto L22
L22:
	;
	v107 = v105 + int32(3)
	if l2 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 2))) = uint16(v105)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4)))
	if v101 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L24:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if base.Ui32(v107) <= base.Ui32(v108) {
		v124 = l2
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v111 = v107 << (uint(int32(1)) % 32)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v112 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L26
L28:
	;
	v115 = F__ZL20mem_heap_create_funcmm(m, v111)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v120 = v112
	goto L30
L30:
	;
	v121 = F__ZL14mem_heap_allocP16mem_block_info_tm(m, v120, v111)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L31
	} else {
		goto L33
	}
L31:
	;
	return int32(0)
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v115
	v120 = v115
	goto L30
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))) = uint16(v107)
	v124 = v121
	goto L23
L34:
	;
	if v128&int32(1) != 0 {
		goto L103
	} else {
		goto L104
	}
L35:
	;
	if v128&int32(1) == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v136 = int32(20)
	v138 = int32(1023)
	v139 = int32(base.Ui32(v135)>>(uint(v136)%32)) & v138
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v139 != int32(base.Ui32(v140)>>(uint(v136)%32))&v138 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v158 = v152 & int32(1023)
	if base.Ui32(v139) < base.Ui32(v158) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	v270 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(6))), 0, 1))))
	v272 = v270 & int32(255)
	if v270 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L40:
	;
	goto L39
L41:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v161 = v158 - v139
	if base.Ui32(int32(5)) <= base.Ui32(v161) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v171 = v161 & int32(3)
	if v171 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v227 = v139
	goto L46
L46:
	;
	v238 = v160 + v227*int32(12)
	v241 = v158 - v227
	goto L53
L47:
	;
	v173 = v171
	goto L49
L48:
	;
	v173 = int32(4)
	goto L49
L49:
	;
	v178 = v160 + v139*int32(12)
	v180 = v173 + v139 - v158
	goto L50
L50:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(36))), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(24))), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(12))), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v196 = int32(0)
	v203, v203__h = base.Simd_p_fx776(m, v195, v194, v191)
	v206, v206__h = base.Simd_p_v128_load32_lane(m, v188, v196, int32(3), v203, v203__h)
	v217 = v180 + int32(4)
	if v217 != 0 {
		v178 = v178 + int32(48)
		v180 = v217
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v227 = v139 + (v161 - v173)
	goto L46
L52:
	;
	goto L51
L53:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v258 = v241 - int32(1)
	if v258 != 0 {
		v238 = v238 + int32(12)
		v241 = v258
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L43
L55:
	;
	goto L54
L56:
	;
	v278 = int32(7)
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v278)), 0, 1))))
	v284 = v272&int32(127) | v280<<(uint(v278)%32)
	v285 = int32(-7)
	goto L58
L57:
	;
	v284 = v272
	v285 = int32(-6)
	goto L58
L58:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v291 = int32(1023)
	v292 = int32(base.Ui32(v288)>>(uint(int32(10))%32)) & v291
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v294 = v284 + v139
	v296 = v288 & v291
	if base.Ui32(v294) < base.Ui32(v296) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v299 = v296 - (v284 + v139)
	if base.Ui32(int32(5)) <= base.Ui32(v299) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v439 = v292
	goto L61
L61:
	;
	v449 = int32(1)
	v450 = l0 + v285 - v449
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2, 2))))
	if base.Ui32(v457) <= base.Ui32(v449) {
		goto L74
	} else {
		goto L75
	}
L62:
	;
	v309 = v299 & int32(3)
	if v309 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v384 = v292
	v385 = v294
	goto L64
L64:
	;
	v396 = v296 - v385
	v404 = v293 + v385*int32(12)
	v407 = v384
	goto L71
L65:
	;
	v311 = v309
	goto L67
L66:
	;
	v311 = int32(4)
	goto L67
L67:
	;
	v312 = v299 - v311
	v322 = v293 + v294*int32(12)
	v324, v324__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v292)
	v325 = v312
	goto L68
L68:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(36))), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(24))), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(12))), 0, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v343 = int32(0)
	v360, v360__h = base.Simd_p_fx181(m, v342, v341, v338, v335, v324, v324__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v364 = v325 - int32(4)
	if v364 != 0 {
		v322 = v322 + int32(48)
		v324, v324__h = v360, v360__h
		v325 = v364
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v367, v367__h = base.Simd_p_fx96(m, v360, v360__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v367, v367__h)
	v384 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	v385 = v294 + v312
	goto L64
L70:
	;
	goto L69
L71:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v419 = int32(1)
	v423 = v407 + int32(base.Ui32(v416)>>(uint(int32(8))%32))&v419 - v419
	v427 = v396 - v419
	if v427 != 0 {
		v396 = v427
		v404 = v404 + int32(12)
		v407 = v423
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v439 = v423
	goto L61
L73:
	;
	goto L72
L74:
	;
	v460 = v449
	goto L76
L75:
	;
	v460 = v457
	goto L76
L76:
	;
	v463 = int32(0)
	v468 = v450 - int32(base.Ui32(v439+int32(7))>>(uint(int32(3))%32))
	v471 = int32(1)
	v473 = v463
	v474 = v293
	v475 = v463
	v478 = v124 + int32(6)
	v479 = v463
	v482 = v450
	goto L77
L77:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if int32(base.Ui32(v486)>>(uint(int32(10))%32))&int32(1023)+int32(2) == v475 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v603 = v586 | (v581 ^ int32(-1) + l0) | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 2))) = uint16(v603)
	return v124
L79:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 2))) = uint16(v580)
	v596 = v475 + int32(1)
	if v460 != v596 {
		v468 = v581
		v471 = v582
		v473 = v583
		v474 = v584 + int32(12)
		v475 = v596
		v478 = v478 + int32(2)
		v479 = v586
		v482 = v587
		goto L77
	} else {
		goto L99
	}
L80:
	;
	v496 = int32(16384)
	v499 = v473 + int32(20)
	v580 = v499&int32(16383) | v496
	v581 = v468
	v582 = v471
	v583 = v499
	v584 = v474 - int32(12)
	v586 = v479 | v496
	v587 = v482
	goto L79
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(v284+(v139+int32(1))) <= base.Ui32(v475) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v580 = v473 | int32(-16384)
	v581 = v468
	v582 = v471
	v583 = v473
	v584 = v474
	v586 = v479 | int32(8192)
	v587 = v482
	goto L79
L84:
	;
	goto L85
L85:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 1, 1))))
	if v510&int32(1) != 0 {
		v531 = v471
		v532 = v482
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 8, 2))))
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(10))), 0, 1))))
	v539 = v533 | v536<<(uint(int32(16))%32)
	if v539&int32(4190208) == int32(0) {
		goto L93
	} else {
		goto L94
	}
L87:
	;
	if v471&int32(255) != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v518 = v482
	v519 = v471
	goto L90
L89:
	;
	v515 = int32(1)
	v518 = v482 - v515
	v519 = v515
	goto L90
L90:
	;
	v521 = v519 << (uint(int32(1)) % 32)
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	if v519&v522 == int32(0) {
		v531 = v521
		v532 = v518
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v580 = v473&int32(16383) | int32(-32768)
	v581 = v468
	v582 = v521
	v583 = v473
	v584 = v474
	v586 = v479
	v587 = v518
	goto L79
L92:
	;
	v579 = v473 + v576
	v580 = v579
	v581 = v575
	v582 = v531
	v583 = v579
	v584 = v474
	v586 = v479
	v587 = v532
	goto L79
L93:
	;
	v545 = v468 - int32(1)
	v546 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 1))))
	v548 = v546 & int32(255)
	if int32(0) <= v546 {
		v575 = v545
		v576 = v548
		goto L92
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v575 = v468
	v576 = int32(base.Ui32(v539)>>(uint(int32(12))%32)) & int32(1023)
	goto L92
L96:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 4, 4)))
	if v551&int32(16711680) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 1))))
	v560 = v548 << (uint(int32(8)) % 32)
	v564 = v558 | v560&int32(16128) + v473
	v566 = v560 & int32(16384)
	v580 = v564 | v566
	v581 = v468 - int32(2)
	v582 = v531
	v583 = v564
	v584 = v474
	v586 = v566 | v479
	v587 = v532
	goto L79
L98:
	;
	switch v551&int32(255) - int32(5) {
	case 0, 9:
		goto L97
	default:
		v575 = v545
		v576 = v548
		goto L92
	}
L99:
	;
	goto L78
L100:
	;
	F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m, l0, l1, v124, l3, int32(0), int32(3))
	mBase = m.M
	v1333 = m.ExcPending
	if v1333 != 0 {
		goto L31
	} else {
		goto L210
	}
L101:
	;
	F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m, l0, l1, v124, l3, int32(0), int32(2))
	mBase = m.M
	v1328 = m.ExcPending
	if v1328 != 0 {
		goto L31
	} else {
		goto L209
	}
L102:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8890085), int32(8705966), int32(733))
	mBase = m.M
	v1324 = m.ExcPending
	if v1324 != 0 {
		goto L31
	} else {
		goto L208
	}
L103:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(3))), 0, 1))))
	v612 = v610 & int32(7)
	if v612 == int32(0) {
		goto L101
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v774 = v105 & int32(65535)
	v777 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 2))))
	v780 = int32(8)
	v786 = v777&int32(65031)<<(uint(v780)%32) | int32(base.Ui32(v777&int32(65024))>>(uint(v780)%32))
	v790 = int32(base.Ui32(v786&int32(2046)) >> (uint(int32(1)) % 32))
	if base.Ui32(v774) < base.Ui32(v790) {
		goto L137
	} else {
		goto L138
	}
L106:
	;
	switch v612 - int32(1) {
	case 0:
		goto L108
	case 1, 2:
		goto L109
	case 3:
		goto L100
	default:
		v639 = int32(-1)
		goto L107
	}
L107:
	;
	v640 = int32(6)
	v643 = l0 - v640
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 1))))
	v646 = int32(0)
	v653 = int32(8)
	v654 = v646
	v656 = v124 + v640
	v657 = v646
	v661 = v643 - v644
	v662 = int32(1)
	v664 = v643
	goto L117
L108:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v621&int32(4096) != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = int32(557061)
	return v124
L110:
	;
	v639 = int32(1)
	goto L107
L111:
	;
	goto L112
L112:
	;
	if v621&int32(64) != 0 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v639 = v635 & int32(1023)
	goto L107
L114:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4)))
	v635 = int32(base.Ui32(v629) >> (uint(int32(10)) % 32))
	goto L113
L115:
	;
	goto L116
L116:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	v635 = v634
	goto L113
L117:
	;
	if v654 == v639 {
		v744 = v661
		v745 = v662
		v746 = v664
		v749 = v657 + int32(4)
		goto L120
	} else {
		goto L121
	}
L118:
	;
	v770 = v753 ^ int32(-1) + l0 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 2))) = uint16(v770)
	return v124
L119:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 2))) = uint16(v750)
	v764 = v654 + int32(1)
	if base.Ui32(v764) < base.Ui32(v105) {
		v653 = v653 + int32(12)
		v654 = v764
		v656 = v656 + int32(2)
		v657 = v751
		v661 = v753
		v662 = v754
		v664 = v755
		goto L117
	} else {
		goto L136
	}
L120:
	;
	v750 = v749
	v751 = v749
	v753 = v744
	v754 = v745
	v755 = v746
	goto L119
L121:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v673 = v672 + v653
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673-int32(8))), 0, 4)))
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 1, 1))))
	if v677&int32(1) != 0 {
		v698 = v662
		v699 = v664
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v700 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 2))))
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673+int32(2))), 0, 1))))
	v710 = int32(base.Ui32(v700|v703<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
	if v710 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L123:
	;
	if v662&int32(255) != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v685 = v664
	v686 = v662
	goto L126
L125:
	;
	v682 = int32(1)
	v685 = v664 - v682
	v686 = v682
	goto L126
L126:
	;
	v688 = v686 << (uint(int32(1)) % 32)
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 1))))
	if v686&v689 == int32(0) {
		v698 = v688
		v699 = v685
		goto L122
	} else {
		goto L127
	}
L127:
	;
	v750 = v657&int32(16383) | int32(-32768)
	v751 = v657
	v753 = v661
	v754 = v688
	v755 = v685
	goto L119
L128:
	;
	v714 = v661 - int32(1)
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 1))))
	v716 = base.I32_extend8_s(v715)
	if int32(0) <= v716 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	v744 = v661
	v745 = v698
	v746 = v699
	v749 = v710 + v657
	goto L120
L131:
	;
	v744 = v714
	v745 = v698
	v746 = v699
	v749 = v716&int32(255) + v657
	goto L120
L132:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 4, 4)))
	if v719&int32(16711680) != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	if v715&int32(64) != 0 {
		goto L102
	} else {
		goto L135
	}
L134:
	;
	switch v719&int32(255) - int32(5) {
	case 0, 9:
		goto L133
	default:
		goto L131
	}
L135:
	;
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 1))))
	v744 = v661 - int32(2)
	v745 = v698
	v746 = v699
	v749 = v730 | v715<<(uint(int32(8))%32)&int32(16128) + v657
	goto L120
L136:
	;
	goto L118
L137:
	;
	v792 = v774
	goto L139
L138:
	;
	v792 = v790
	goto L139
L139:
	;
	if v777&int32(256) != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if base.Ui32(v1174) < base.Ui32(v105) {
		goto L194
	} else {
		goto L195
	}
L141:
	;
	v795 = int32(1)
	if base.Ui32(v792) <= base.Ui32(v795) {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L143
L143:
	;
	v980 = int32(1)
	if base.Ui32(v792) <= base.Ui32(v980) {
		goto L174
	} else {
		goto L175
	}
L144:
	;
	v798 = v795
	goto L146
L145:
	;
	v798 = v792
	goto L146
L146:
	;
	v799 = int32(0)
	if base.Ui32(v792) < base.Ui32(int32(16)) {
		v862 = v799
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v1171 = v790 + int32(6)
	v1174 = v798
	goto L140
L148:
	;
	v876 = int32(1)
	if v798&v876 != 0 {
		goto L158
	} else {
		goto L159
	}
L149:
	;
	v802 = int32(6)
	v803 = v124 + v802
	if base.Ui32(v803) < base.Ui32(l0-v802) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	if base.Ui32(l0-v798-int32(6)) < base.Ui32(v803+v798<<(uint(int32(1))%32)) {
		v862 = v799
		goto L148
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v817 = v798 & int32(32760)
	v819 = v803
	v822 = v817
	v824 = l0 - int32(14)
	v828, v828__h = 0x0, 0x0
	goto L154
L153:
	;
	goto L152
L154:
	;
	v837 = int32(0)
	v838, v838__h = base.Simd_p_v128_load64_zero(m, v824, v837)
	v840, v840__h = base.Simd_p_fx777(m, v819, v838, v838__h, v828, v828__h, 0x8080808080808080, 0x8080808080808080, 0x0, 0x0)
	v850 = int32(8)
	v855 = v822 - v850
	if v855 != 0 {
		v819 = v819 + int32(16)
		v822 = v855
		v824 = v824 - v850
		v828, v828__h = v840, v840__h
		goto L154
	} else {
		goto L156
	}
L155:
	;
	if v792 == v817 {
		goto L147
	} else {
		goto L157
	}
L156:
	;
	goto L155
L157:
	;
	v862 = v817
	goto L148
L158:
	;
	v883 = int32(1)
	v884 = v862 | v883
	v890 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v862-int32(7))), 0, 1))))
	v892 = v890 & int32(255)
	if v890 < int32(0) {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	v900 = v862
	goto L160
L160:
	;
	if v862|v876 == v798 {
		goto L147
	} else {
		goto L164
	}
L161:
	;
	v897 = v892 ^ int32(32896)
	goto L163
L162:
	;
	v897 = v892
	goto L163
L163:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(4)+v884<<(uint(v883)%32))), 0, 2))) = uint16(v897)
	v900 = v884
	goto L160
L164:
	;
	v913 = l0 - v900 - int32(8)
	v916 = v792 - v900
	v918 = v900<<(uint(int32(1))%32) + v124 + int32(6)
	goto L165
L165:
	;
	v933 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913+int32(1))), 0, 1))))
	v935 = v933 & int32(255)
	if v933 < int32(0) {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	goto L147
L167:
	;
	v940 = v935 ^ int32(32896)
	goto L169
L168:
	;
	v940 = v935
	goto L169
L169:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 0, 2))) = uint16(v940)
	v944 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v913)), 0, 1))))
	v946 = v944 & int32(255)
	if v944 < int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v951 = v946 ^ int32(32896)
	goto L172
L171:
	;
	v951 = v946
	goto L172
L172:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918+int32(2))), 0, 2))) = uint16(v951)
	v953 = int32(2)
	v958 = v916 - v953
	if v958 != 0 {
		v913 = v913 - v953
		v916 = v958
		v918 = v918 + int32(4)
		goto L165
	} else {
		goto L173
	}
L173:
	;
	goto L166
L174:
	;
	v983 = v980
	goto L176
L175:
	;
	v983 = v792
	goto L176
L176:
	;
	v987 = (v786 + int32(6)) & int32(65535)
	v988 = int32(0)
	if base.Ui32(v792) < base.Ui32(int32(8)) {
		v1064 = v987
		v1065 = v988
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v1079 = int32(1)
	if v983&v1079 != 0 {
		goto L187
	} else {
		goto L188
	}
L178:
	;
	v991 = int32(6)
	v992 = v124 + v991
	if base.Ui32(v992) < base.Ui32(l0-v991) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v997 = v983 << (uint(int32(1)) % 32)
	if base.Ui32(l0-v997-int32(6)) < base.Ui32(v992+v997) {
		v1064 = v987
		v1065 = v988
		goto L177
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	v1012 = v983 & int32(32764)
	v1014 = l0 - int32(14)
	v1017 = v1012
	v1019 = v124 + int32(6)
	v1023, v1023__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v987)
	goto L183
L182:
	;
	goto L181
L183:
	;
	v1032 = int32(0)
	v1033, v1033__h = base.Simd_p_v128_load64_zero(m, v1014, v1032)
	v1037, v1037__h = base.Simd_p_fx778(m, v1033, v1033__h, v1023, v1023__h)
	base.Simd_p_v128_store64_lane(m, v1019, v1032, v1032, v1037, v1037__h)
	v1041 = int32(8)
	v1048, v1048__h = base.Simd_p_fx779(m, v1023, v1023__h, v1037, v1037__h, 0x4000400040004000, 0x4000400040004000)
	v1050 = v1017 - int32(4)
	if v1050 != 0 {
		v1014 = v1014 - v1041
		v1017 = v1050
		v1019 = v1019 + v1041
		v1023, v1023__h = v1048, v1048__h
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v1053, v1053__h = base.Simd_p_fx236(m, v1048, v1048__h)
	__sv2, __sv2__h = base.Simd_p_fx222(m, v1053, v1053__h)
	v1058 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
	if v792 == v1012 {
		v1171 = v1058
		v1174 = v983
		goto L140
	} else {
		goto L186
	}
L185:
	;
	goto L184
L186:
	;
	v1064 = v1058
	v1065 = v1012
	goto L177
L187:
	;
	v1083 = int32(1)
	v1088 = v1065 | v1083
	v1093 = int32(8)
	v1095 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v1065<<(uint(v1083)%32)-v1093)), 0, 2))))
	v1100 = v1095<<(uint(v1093)%32) | int32(base.Ui32(v1095)>>(uint(v1093)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(4)+v1088<<(uint(v1083)%32))), 0, 2))) = uint16(v1100)
	v1105 = v1064 | v1100&int32(16384)
	v1106 = v1088
	goto L189
L188:
	;
	v1105 = v1064
	v1106 = v1065
	goto L189
L189:
	;
	if v1065|v1079 == v983 {
		v1171 = v1105
		v1174 = v983
		goto L140
	} else {
		goto L190
	}
L190:
	;
	v1111 = v1106 << (uint(int32(1)) % 32)
	v1119 = l0 - v1111 - int32(10)
	v1121 = v792 - v1106
	v1122 = v1105
	v1124 = v124 + v1111 + int32(8)
	goto L191
L191:
	;
	v1137 = int32(2)
	v1141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119+v1137)), 0, 2))))
	v1142 = int32(8)
	v1146 = v1141<<(uint(v1142)%32) | int32(base.Ui32(v1141)>>(uint(v1142)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124-v1137)), 0, 2))) = uint16(v1146)
	v1148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 2))))
	v1153 = v1148<<(uint(v1142)%32) | int32(base.Ui32(v1148)>>(uint(v1142)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 2))) = uint16(v1153)
	v1155 = int32(16384)
	v1160 = v1153&v1155 | (v1122 | v1146&v1155)
	v1161 = int32(4)
	v1166 = v1121 - v1137
	if v1166 != 0 {
		v1119 = v1119 - v1161
		v1121 = v1166
		v1122 = v1160
		v1124 = v1124 + v1161
		goto L191
	} else {
		goto L193
	}
L192:
	;
	v1171 = v1160
	v1174 = v983
	goto L140
L193:
	;
	goto L192
L194:
	;
	v1189 = v124 + v1174<<(uint(int32(1))%32)
	v1190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1189)), 4, 2))))
	v1192 = v1190 | int32(-16384)
	v1193 = v105 - v1174
	if base.Ui32(int32(8)) <= base.Ui32(v1193) {
		goto L198
	} else {
		goto L199
	}
L195:
	;
	v1317 = v1171
	goto L196
L196:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 2))) = uint16(v1317)
	return v124
L197:
	;
	v1317 = v1171 | int32(8192)
	goto L196
L198:
	;
	v1197 = v1193 & int32(-8)
	v1201, v1201__h = base.Simd_p_i16x8_splat(v1192)
	v1203 = v1189 + int32(6)
	v1208 = v1197
	goto L201
L199:
	;
	v1235 = v1174
	goto L200
L200:
	;
	v1254 = v1235<<(uint(int32(1))%32) + v124 + int32(6)
	v1259 = v105 - v1235
	goto L205
L201:
	;
	base.Simd_p_v128_store(m, v1203, int32(0), v1201, v1201__h)
	v1226 = v1208 - int32(8)
	if v1226 != 0 {
		v1203 = v1203 + int32(16)
		v1208 = v1226
		goto L201
	} else {
		goto L203
	}
L202:
	;
	if v1193 == v1197 {
		goto L197
	} else {
		goto L204
	}
L203:
	;
	goto L202
L204:
	;
	v1235 = v1174 + v1197
	goto L200
L205:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 2))) = uint16(v1192)
	v1276 = v1259 - int32(1)
	if v1276 != 0 {
		v1254 = v1254 + int32(2)
		v1259 = v1276
		goto L205
	} else {
		goto L207
	}
L206:
	;
	goto L197
L207:
	;
	goto L206
L208:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L209:
	;
	return v124
L210:
	;
	return v124
}
func F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	v17 = int32(1)
	v18 = l3 + v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = v19 - l0 + v17
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	switch v24 + int32(7) {
	case 0:
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(32)
			F_my_error(m, int32(4043), int32(0), v9+int32(-32))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 172, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(32)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, int32(4043), v43, v9+int32(-16))
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	default:
		m.G0 = v11 - int32(-64)
		return
	case 3, 5, 6:
		v56 = int32(4042)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v56, int32(0), v11)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
			v68 = base.I32_rem_u_s(v56, int32(1000))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v68<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v56, v72, v9+int32(-48))
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 4:
		v56 = int32(4041)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v56, int32(0), v11)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
			v68 = base.I32_rem_u_s(v56, int32(1000))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v68<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v56, v72, v9+int32(-48))
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 8:
		v56 = int32(4044)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v56, int32(0), v11)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
			v68 = base.I32_rem_u_s(v56, int32(1000))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v68<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v56, v72, v9+int32(-48))
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	case 10:
		v56 = int32(4051)
		if l4 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
			F_my_error(m, v56, int32(0), v11)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		} else {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
			v68 = base.I32_rem_u_s(v56, int32(1000))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v68<<(uint(int32(2))%32))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v22
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v18
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v16, l4, v56, v72, v9+int32(-48))
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return
			} else {
				m.G0 = v11 - int32(-64)
				return
			}
		}
	}
}
func F__Z20trx_free_at_shutdownP5trx_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v304 int64
	_ = v304
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v353 int64
	_ = v353
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	if v9 == int32(3) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if v203 != 0 {
		goto L71
	} else {
		goto L72
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8891371), int32(8701352), int32(713))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L68
	} else {
		goto L70
	}
L3:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1776, 4)))
	if v47 == int32(91118598) {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	v13 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	if v13 == int32(4) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	if v17 != int32(2) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v21 != int32(1) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if v25 == int32(3) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v25 == int32(5) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v31 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v33) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744381, 0, 1))))
	if v37 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))))
	if v39&int32(1) != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v43 == int32(0) {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	goto L3
L15:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))))
	v52 = v50 & int32(159)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))) = uint8(v52)
	goto L18
L16:
	;
	goto L17
L17:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749383), int32(8701352), int32(714))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L68
	} else {
		goto L69
	}
L18:
	;
	v55 = l0 + int32(88)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v62&int32(15) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L1
L22:
	;
	v68 = int32(10)
	v70 = base.AtomicRmwCmpxchg32(m, v55, int32(4), int32(0), v68)
	v203 = v70 & v68
	goto L21
L23:
	;
	goto L24
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v76 = v74 & int32(1073741823)
	v77 = m.G1
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(4))), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
	if v76 != v81 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v203 = v196
	goto L21
L26:
	;
	v196 = v190
	goto L25
L27:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4))) = v166
	v169 = v80 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))) = v169
	v172 = l0 + int32(104)
	if v166 != v169 {
		goto L64
	} else {
		goto L65
	}
L28:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	if v153 == int32(0) {
		v163 = v150
		goto L27
	} else {
		goto L60
	}
L29:
	;
	v106 = int32(56)
	if v76 == int32(1073741822) {
		v190 = v106
		goto L26
	} else {
		goto L36
	}
L30:
	;
	if v73&int32(8) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v73&int32(3) != int32(1) {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
	if int32(0) <= v87 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))) = int32(0)
	v150 = v74 & int32(1073741824)
	goto L28
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v99) {
		v190 = int32(6)
		goto L26
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))) = v99 + int32(1)
	v196 = int32(0)
	goto L25
L36:
	;
	if v76 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v73&int32(128) != 0 {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	if v74 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v196 = int32(10)
	goto L25
L41:
	;
	if v73&int32(4) != 0 {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 76, 4)))
	if v118 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v131 = v81
	goto L45
L45:
	;
	v136 = base.AtomicRmwCmpxchg32(m, v55, int32(4), v74, v131|v74&int32(1073741824))
	if v74 != v136 {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 76, 4))) = int32(-12)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 80, 4))) = l0 + int32(104)
	if v123 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v129 = v81 | int32(-2147483648)
	goto L51
L50:
	;
	v129 = v81
	goto L51
L51:
	;
	v131 = v129
	goto L45
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 80, 4))) = int32(0)
	v140 = int32(12)
	if v73&v140 == v140 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	if v73&int32(8) == int32(0) {
		v163 = v74
		goto L27
	} else {
		goto L59
	}
L55:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	if v144 != 0 {
		v190 = v106
		goto L26
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v196 = int32(10)
	goto L25
L58:
	;
	goto L57
L59:
	;
	v150 = v74
	goto L28
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 80, 4))) = int32(0)
	if v73&int32(4) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v162 = int32(56)
	goto L63
L62:
	;
	v162 = int32(10)
	goto L63
L63:
	;
	v196 = v162
	goto L25
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166-int32(4))), 0, 4))) = v172
	goto L66
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 72, 4))) = v172
	v178 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 80, 4))) = v178
	if v163 == v178 {
		v190 = v178
		goto L26
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))) = int32(0)
	v190 = int32(62)
	goto L26
L68:
	;
	return
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v55)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L68
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v220 = int32(5)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v220))
	goto L75
L74:
	;
	goto L73
L75:
	;
	v223 = F___pthread_mutex_unlock(m, v55)
	mBase = m.M
	goto L76
L76:
	;
	F__ZN5trx_t13release_locksEv(m, l0)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L68
	} else {
		goto L78
	}
L78:
	;
	v230 = l0 + int32(1752)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 4)))
	if v231 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4))) = l0 + int32(1756)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1756, 8))) = int64(0)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
	if v242 != 0 {
		goto L87
	} else {
		goto L88
	}
L80:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v230, v232)
	mBase = m.M
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v230, v234)
	mBase = m.M
	F___wrap_free(m, v231)
	mBase = m.M
	goto L82
L81:
	;
	goto L82
L82:
	;
	goto L79
L83:
	;
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 1))))
	if v377 != int32(1) {
		goto L130
	} else {
		goto L131
	}
L84:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L68
	} else {
		goto L129
	}
L85:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8791820), int32(8703539), int32(1525))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L68
	} else {
		goto L128
	}
L86:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L68
	} else {
		goto L127
	}
L87:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4)))
	switch v243 - int32(1) {
	case 0, 1, 3:
		goto L92
	default:
		goto L91
	case 4:
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4)))
	if v313 != 0 {
		goto L111
	} else {
		goto L112
	}
L90:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 64, 4)))
	if v269 == int32(0) {
		goto L86
	} else {
		goto L99
	}
L91:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8703539), int32(1517))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L68
	} else {
		goto L98
	}
L92:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v247 != int32(1) {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v251 != 0 {
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v253) {
		goto L90
	} else {
		goto L95
	}
L95:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v257 != 0 {
		goto L90
	} else {
		goto L96
	}
L96:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8544665), int32(8703539), int32(1514))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L68
	} else {
		goto L97
	}
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L98:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L99:
	;
	v273 = v268 - int32(-64)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 76, 4)))
	v275 = v242 + v274
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 4)))
	if v276 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v282 != 0 {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276+v274)), 0, 4))) = v278
	v282 = v278
	goto L100
L102:
	;
	goto L103
L103:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 72, 4))) = v280
	v282 = v280
	goto L100
L104:
	;
	v284 = v282 + v274
	goto L106
L105:
	;
	v284 = v273
	goto L106
L106:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4))) = v285
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 8))) = int64(0)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v289 - int32(1)
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4)))
	if v293 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1532, 4))) = int32(0)
	goto L89
L108:
	;
	F_dlfree(m, v293)
	mBase = m.M
	goto L107
L109:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v297 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v301 = F_malloc_usable_size(m, v293)
	mBase = m.M
	v304 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v301))
	goto L108
L111:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 4, 4)))
	if v314 != int32(5) {
		goto L85
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	goto L83
L114:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1536, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 64, 4)))
	if v318 == int32(0) {
		goto L84
	} else {
		goto L115
	}
L115:
	;
	v322 = v317 - int32(-64)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 76, 4)))
	v324 = v313 + v323
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4)))
	if v325 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if v331 != 0 {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+v323)), 0, 4))) = v327
	v331 = v327
	goto L116
L118:
	;
	goto L119
L119:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 72, 4))) = v329
	v331 = v329
	goto L116
L120:
	;
	v333 = v331 + v323
	goto L122
L121:
	;
	v333 = v322
	goto L122
L122:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4))) = v334
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = int64(0)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v338 - int32(1)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4)))
	if v342 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 4))) = int32(0)
	goto L113
L124:
	;
	F_dlfree(m, v342)
	mBase = m.M
	goto L123
L125:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v346 == int32(0) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v350 = F_malloc_usable_size(m, v342)
	mBase = m.M
	v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
	goto L124
L127:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L129:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L130:
	;
	v380 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4))), uint32(v380))
	F__ZN5trx_t4freeEv(m, l0)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L68
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8414188), int32(8701352), int32(723))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L68
	} else {
		goto L134
	}
L133:
	;
	return
L134:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z20user_variables_resetv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v2 = m.G1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(372))), 0, 4)))
	if v5 != 0 {
		F_my_hash_reset(m, v5+int32(1664))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
