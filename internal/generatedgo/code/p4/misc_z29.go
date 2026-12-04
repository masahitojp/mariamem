package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z29close_thread_tables_for_queryP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v6 == int32(0) {
		v46 = F__Z19close_thread_tablesP3THD(m, l0)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return
		} else {
			return
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2352, 4)))
		if v9 == int32(0) {
			v46 = F__Z19close_thread_tablesP3THD(m, l0)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				return
			}
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 1))))
			if v12 == int32(1) {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10624, 4)))
				v17 = F___pthread_mutex_lock(m, v16)
				mBase = m.M
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10628, 4)))
				v20 = v18 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10628, 4))) = v20
				v23 = v15 + int32(10624)
				if v20 == int32(0) {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10632, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10624, 4)))
					v28 = F___pthread_mutex_unlock(m, v27)
					mBase = m.M
					if v26 == int32(0) {
						v37 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 1))) = uint8(v37)
						v46 = F__Z19close_thread_tablesP3THD(m, l0)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							return
						}
					} else {
						F__ZN10Apc_target20process_apc_requestsEb(m, v23, int32(1))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return
						} else {
							v37 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 1))) = uint8(v37)
							v46 = F__Z19close_thread_tablesP3THD(m, l0)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v35 = F___pthread_mutex_unlock(m, v34)
					mBase = m.M
					v37 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 1))) = uint8(v37)
					v46 = F__Z19close_thread_tablesP3THD(m, l0)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v46 = F__Z19close_thread_tablesP3THD(m, l0)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__Z29fts_optimize_index_fetch_nodePvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st(m, v5, l1, v6, int32(18521900))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__Z29log_crypt_read_checkpoint_bufPKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8, v8__h = base.Simd_p_v128_load(m, l0, int32(40))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550120, 0, 4))) = v10
	base.Simd_p_v128_store(m, int32(27550088), v2, v8, v8__h)
	v15 = int32(27550080)
	v16 = int32(16)
	v19 = int32(-16711936)
	v21 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550080, 0, 4))) = int32(base.Ui32((v6^base.I32_rotr(v6, v16))&v19)>>(uint(v21)%32)) ^ base.I32_rotr(v6, v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550084, 0, 4))) = int32(base.Ui32((v5^base.I32_rotr(v5, v16))&v19)>>(uint(v21)%32)) ^ base.I32_rotr(v5, v21)
	v41 = F__ZL14init_crypt_keyP12crypt_info_tb(m, v15, v2)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		return int32(0)
	} else {
		return v41
	}
}
func F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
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
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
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
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v223 int64
	_ = v223
	var v228 int64
	_ = v228
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int64
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v365 int32
	_ = v365
	var v368 int64
	_ = v368
	var v373 int64
	_ = v373
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int64
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int64
	_ = v429
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int64
	_ = v499
	var v514 int32
	_ = v514
	v10 = int32(0)
	v17 = m.G0
	if l4 == int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L9
	}
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v22&l4 != int64(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(0)
L6:
	;
	return v514
L7:
	;
	if v45 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L8:
	;
	if l4 != int64(-9223372036854775807-1) {
		goto L60
	} else {
		goto L61
	}
L9:
	;
	if v33 == int32(11) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 872, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L3
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 248, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L3
	} else {
		goto L21
	}
L13:
	;
	if v39 != int32(12) {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	goto L15
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v45 = F_alloc_root(m, v43, int32(176))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	goto L7
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v514 = l2
	goto L6
L21:
	;
	if v55 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if l4 != int64(-9223372036854775807-1) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if l7 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	if l8 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 236, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	if v63&int64(-4611686018427387905) == int64(-9223372036854775807-1) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	return int32(0)
L28:
	;
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 2))))
	if v73 == int32(3) {
		v514 = v10
		goto L6
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 236, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L3
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	if v78&(l3^int64(-1)) != int64(0) {
		v514 = v10
		goto L6
	} else {
		goto L33
	}
L33:
	;
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 2))))
	if v85 != int32(2) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 112, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L3
	} else {
		goto L42
	}
L35:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 276, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L3
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 820, 4)))
	m.T0[v97].(func(*base.Module, int32, int32))(m, l2, l5&int32(255))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L3
	} else {
		goto L40
	}
L38:
	;
	if v90 != int32(1) {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	goto L20
L41:
	;
	v151 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 2))) = uint16(v151)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 820, 4)))
	m.T0[v156].(func(*base.Module, int32, int32))(m, l2, l5&int32(255))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L3
	} else {
		goto L59
	}
L42:
	;
	if v102 != int32(1) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 872, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	if v108 != int32(1) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 396, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L3
	} else {
		goto L46
	}
L46:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 112, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32) int32)(m, v116)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L3
	} else {
		goto L48
	}
L48:
	;
	if l7 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 112, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32) int32)(m, v122)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L3
	} else {
		goto L54
	}
L50:
	;
	if v126 != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v128 = F__Z11test_if_refP4ItemP10Item_fieldS0_(m, l1, v116, v122)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L3
	} else {
		goto L52
	}
L52:
	;
	if v128 == int32(0) {
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v132 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 2))) = uint16(v132)
	return int32(0)
L54:
	;
	if l7 != 0 {
		goto L41
	} else {
		goto L55
	}
L55:
	;
	if v138 != 0 {
		goto L41
	} else {
		goto L56
	}
L56:
	;
	v140 = F__Z11test_if_refP4ItemP10Item_fieldS0_(m, l1, v122, v116)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L3
	} else {
		goto L57
	}
L57:
	;
	if v140 == int32(0) {
		goto L41
	} else {
		goto L58
	}
L58:
	;
	v144 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 2))) = uint16(v144)
	return int32(0)
L59:
	;
	goto L20
L60:
	;
	goto L65
L61:
	;
	if l8 == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 236, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32) int64)(m, l2)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L3
	} else {
		goto L63
	}
L63:
	;
	if v168&int64(-4611686018427387905) == int64(-9223372036854775807-1) {
		goto L60
	} else {
		goto L64
	}
L64:
	;
	return int32(0)
L65:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v178 = F_alloc_root(m, v176, int32(152))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v178 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L3
	} else {
		goto L69
	}
L68:
	;
	goto L66
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	return int32(0)
L71:
	;
	goto L72
L72:
	;
	v190 = F__ZN4ItemC2EP3THD(m, v178, l0)
	mBase = m.M
	v191 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 80, 8))) = v191
	v193 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 70, 2))) = uint16(v193)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(16363304)
	v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 68, 2))))
	v203 = v201 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 68, 2))) = uint16(v203)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 120, 8))) = v191
	v207 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 112, 1))) = uint8(v207)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 104, 8))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v193
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 140, 4))) = v193
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 132, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 136, 4))) = v190 + int32(132)
	v223 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(16216200)
	v228 = v223 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v228)>>(uint(int64(32))%64))) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v233 = int32(-1)
	goto L75
L74:
	;
	v233 = base.I32_wrap_i64(v228)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4))) = v233
	goto L76
L76:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v236].(func(*base.Module, int32))(m, v190)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v246 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 112, 1))) = uint8(v246)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 128, 4))) = int32(16253456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(16252556)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 4)))
	if v253 != 0 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	v239 = int32(m.ExcTag)
	v240 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v243 = F__ZN16Item_basic_valueD2Ev(m, v190)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L3
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	{
		m.ExcTag = uint32(v239)
		m.ExcVals[0] = uint64(v240)
		m.ExcPending = 1
	}
	goto L3
L81:
	;
	v264 = v253
	v267 = v252
	goto L84
L82:
	;
	goto L83
L83:
	;
	v322 = F__ZN9Item_cond10fix_fieldsEP3THDPP4Item(m, v190, l0, int32(0))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L3
	} else {
		goto L98
	}
L84:
	;
	v272 = F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb(m, l0, l1, v264, l3, int64(0), l5, l6, l7, int32(0))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L3
	} else {
		goto L86
	}
L85:
	;
	goto L83
L86:
	;
	if v272 == int32(0) {
		v514 = v10
		goto L6
	} else {
		goto L87
	}
L87:
	;
	goto L88
L88:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v278 = F_alloc_root(m, v276, int32(8))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v278 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L90:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L3
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	if v304 != 0 {
		v264 = v304
		v267 = v303
		goto L84
	} else {
		goto L97
	}
L94:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4))) = int32(0)
	goto L93
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4))) = v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))) = int32(18586424)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))) = v278
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 136, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 136, 4))) = v297
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 140, 4))) = v299 + int32(1)
	goto L93
L97:
	;
	goto L85
L98:
	;
	if v322 != 0 {
		v514 = v10
		goto L6
	} else {
		goto L99
	}
L99:
	;
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 104, 8))) = v324
	v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 68, 2))))
	v328 = v326 | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 68, 2))) = uint16(v328)
	return v190
L100:
	;
	return int32(0)
L101:
	;
	goto L102
L102:
	;
	v335 = F__ZN4ItemC2EP3THD(m, v45, l0)
	mBase = m.M
	v336 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 80, 8))) = v336
	v338 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 70, 2))) = uint16(v338)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(16363304)
	v346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 68, 2))))
	v348 = v346 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 68, 2))) = uint16(v348)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 120, 8))) = v336
	v352 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 112, 1))) = uint8(v352)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 104, 8))) = v336
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 96, 4))) = v338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 140, 4))) = v338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 132, 4))) = int32(18586424)
	v365 = v335 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 136, 4))) = v365
	v368 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(16216200)
	v373 = v368 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v373)>>(uint(int64(32))%64))) != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v378 = int32(-1)
	goto L105
L104:
	;
	v378 = base.I32_wrap_i64(v373)
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4))) = v378
	goto L106
L106:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v381].(func(*base.Module, int32))(m, v335)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v391 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 168, 4))) = v391
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 112, 1))) = uint8(v391)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 156, 4))) = v391
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 164, 4))) = v335 + int32(160)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4)))
	if v407 != 0 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	v384 = int32(m.ExcTag)
	v385 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v388 = F__ZN16Item_basic_valueD2Ev(m, v335)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L3
	} else {
		goto L110
	}
L109:
	;
	goto L107
L110:
	;
	{
		m.ExcTag = uint32(v384)
		m.ExcVals[0] = uint64(v385)
		m.ExcPending = 1
	}
	goto L3
L111:
	;
	v421 = v407
	v424 = v406
	goto L114
L112:
	;
	goto L113
L113:
	;
	v491 = int32(0)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 140, 4)))
	switch v492 {
	case 0:
		v514 = v491
		goto L6
	case 1:
		goto L138
	default:
		goto L137
	}
L114:
	;
	if base.B2i32(l4 == int64(-9223372036854775807-1))&l8 != 0 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L113
L116:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 4, 4)))
	if v474 != 0 {
		v421 = v474
		v424 = v473
		goto L114
	} else {
		goto L136
	}
L117:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 236, 4)))
	v429 = m.T0[v428].(func(*base.Module, int32) int64)(m, v421)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L3
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v436 = F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb(m, l0, l1, v421, l3, l4, l5, l6, l7, int32(0))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L3
	} else {
		goto L123
	}
L120:
	;
	if v429&int64(-4611686018427387905) != int64(-9223372036854775807-1) {
		goto L116
	} else {
		goto L121
	}
L121:
	;
	goto L119
L122:
	;
	if v440 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L123:
	;
	if v436 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	goto L127
L125:
	;
	goto L126
L126:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 556, 4)))
	if v449 != int32(5) {
		goto L116
	} else {
		goto L132
	}
L127:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v440 = F_alloc_root(m, v438, int32(8))
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L3
	} else {
		goto L131
	}
L130:
	;
	goto L122
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	return int32(0)
L133:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = int32(0)
	goto L116
L134:
	;
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 4, 4))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4))) = int32(18586424)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v440
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 136, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 136, 4))) = v465
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 140, 4))) = v467 + int32(1)
	goto L116
L136:
	;
	goto L115
L137:
	;
	v497 = F__ZN9Item_cond10fix_fieldsEP3THDPP4Item(m, v335, l0, int32(0))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L3
	} else {
		goto L139
	}
L138:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 4, 4)))
	return v494
L139:
	;
	if v497 != 0 {
		v514 = v491
		goto L6
	} else {
		goto L140
	}
L140:
	;
	v499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 104, 8))) = v499 & l3
	return v335
}
func F__Z29row_undo_search_clust_to_pcurP11undo_node_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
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
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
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
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v177 int64
	_ = v177
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326, v326__h uint64
	_, _ = v326, v326__h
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
	var v336, v336__h uint64
	_, _ = v336, v336__h
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371, v371__h uint64
	_, _ = v371, v371__h
	var v392 int32
	_ = v392
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427, v427__h uint64
	_, _ = v427, v427__h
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
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472, v472__h uint64
	_, _ = v472, v472__h
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v517 int32
	_ = v517
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v579 int32
	_ = v579
	var v596 int32
	_ = v596
	var v597 int64
	_ = v597
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	v2 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(1328)
	m.G0 = v19
	v22 = v19 + int32(608)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 688, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v19 + int32(640)
	v38 = v19 + int32(772)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4))) = v38
	v41 = v19 + int32(780)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 164, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4))) = v38
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4))) = int32(0)
	v47 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v47)
	goto L2
L2:
	;
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 688, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 4))) = v49
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 2))) = uint16(v49)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v49
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 712, 4))) = v49
	v66 = v19 + int32(772)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4))) = v66
	v69 = v19 + int32(780)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 164, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4))) = v66
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6, 1))))
	v75 = v73 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6, 1))) = uint8(v75)
	goto L5
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(1)
	F__ZN5mtr_tD2Ev(m, v22)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L67
	} else {
		goto L69
	}
L4:
	;
	v596 = int32(m.ExcTag)
	v597 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN5mtr_tD2Ev(m, v22)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L67
	} else {
		goto L68
	}
L5:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 92, 4)))
	v80 = l0 + int32(88)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v83 = F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t(m, v80, int32(2), v77, v82, v22)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v83 == int32(0) {
		v563 = v2
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8)
	F__ZN5mtr_t6commitEv(m, v22)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L4
	} else {
		goto L66
	}
L8:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 32, 4)))
	v96 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v87, v78, v19, int32(base.Ui32(v88)>>(uint(int32(20))%32))&int32(1023), int32(-1), v19+int32(604))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4)))
	v102 = int32(base.Ui32(v98)>>(uint(int32(14))%32)) & int32(4095)
	if v102 != 0 {
		v119 = v102
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v120 = v119 + v87
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 6, 2))))
	v122 = int32(8)
	v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v122)), 0, 1))))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 9, 4)))
	v150 = base.I64_extend_i32_u(v121<<(uint(v122)%32)|int32(base.Ui32(v121)>>(uint(v122)%32)))&int64(65535)<<(uint(int64(40))%64) | v134<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v138^base.I32_rotr(v138, int32(16)))&int32(-16711936))>>(uint(v122)%32))^base.I32_rotr(v138, v122))
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	if v150 == v151 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(28))), 0, 4)))
	v109 = int32(base.Ui32(v105)>>(uint(int32(10))%32)) & int32(1023)
	if v109 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v119 = int32(0)
	goto L10
L13:
	;
	goto L14
L14:
	;
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v109<<(uint(int32(1))%32))), 4, 2))))
	v119 = v116 & int32(16383)
	goto L10
L15:
	;
	v154 = l0 + int32(212)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 36, 1))))
	if v158&int32(32) != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v534 = base.B2i32(v150 == v151)
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4)))
	if v535 == int32(0) {
		v563 = v534
		goto L7
	} else {
		goto L60
	}
L18:
	;
	v164 = v154
	goto L20
L19:
	;
	v161 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v161
	v164 = v161
	goto L20
L20:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v166 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(1), v78, v87, v96, int32(0), v164, v165)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v166
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(46))), 0, 2))))
	if v172&int32(16368) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v237 == int32(12) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	if base.Ui64(int64(36028797018963967)) < base.Ui64(v177) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
	if v180&int32(1) != 0 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v186 = int32(16)
	v187 = int32(0)
	goto L26
L26:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
	v203 = v202 + v186
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v204 & int32(-256)
	v208 = int32(20)
	v211 = v187 + int32(1)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(44))), 0, 4)))
	if base.Ui32(v211) < base.Ui32(int32(base.Ui32(v215)>>(uint(v208)%32))&int32(1023)) {
		v186 = v186 + v208
		v187 = v211
		goto L26
	} else {
		goto L28
	}
L27:
	;
	goto L22
L28:
	;
	goto L27
L29:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v80)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L4
	} else {
		goto L59
	}
L30:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(24))), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 6, 2))))
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 2, 2))))
	v249 = int32(20)
	v250 = (v246 + v247) * v249
	v254 = (v250 + v249) & int32(8388600)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(36))), 0, 4)))
	v258 = v254 + v257
	if base.Ui32(v244) < base.Ui32(v258) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = int64(0)
	goto L29
L33:
	;
	v262 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v240, v250+int32(16))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L4
	} else {
		goto L36
	}
L34:
	;
	v268 = v241
	v269 = v257
	v270 = v258
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(36))), 0, 4))) = v270
	v274 = v268 + v269
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 6, 2))) = uint16(v246)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 2, 2))) = uint16(v247)
	v277 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v277)
	v281 = v274 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4))) = v281
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 2))) = uint16(v247)
	if v246 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(36))), 0, 4)))
	v268 = v262
	v269 = v266
	v270 = v266 + v254
	goto L35
L37:
	;
	v288 = v281 + v247*int32(20)
	goto L39
L38:
	;
	v288 = v277
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 12, 4))) = v288
	if v247 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if v246 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L41:
	;
	if v247 != int32(1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v300 = int32(20)
	v302 = v277
	goto L45
L43:
	;
	v349 = v277
	goto L44
L44:
	;
	v363 = v349 * int32(20)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4)))
	v365 = v363 + v364
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4)))
	v367 = v366 + v363
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 16, 4))) = v368
	v370 = int32(0)
	base.Simd_p_fx0(m, v367, v365)
	goto L40
L45:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4)))
	v317 = int32(20)
	v318 = v315 + v300 - v317
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4)))
	v322 = v319 + v300 - v317
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4))) = v323
	v325 = int32(0)
	base.Simd_p_fx0(m, v322, v318)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4)))
	v330 = v329 + v300
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4)))
	v332 = v331 + v300
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 16, 4))) = v333
	base.Simd_p_fx0(m, v332, v330)
	v342 = v302 + int32(2)
	if v247&int32(65534) != v342 {
		v300 = v300 + int32(40)
		v302 = v342
		goto L45
	} else {
		goto L47
	}
L46:
	;
	if v247&int32(1) == int32(0) {
		goto L40
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	v349 = v342
	goto L44
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = v274
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m, v274, l0+int32(220), v78, v494, v495)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L4
	} else {
		goto L58
	}
L50:
	;
	v392 = int32(0)
	if v246 != int32(1) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v401 = int32(20)
	v403 = v392
	goto L54
L52:
	;
	v450 = v392
	goto L53
L53:
	;
	v464 = v450 * int32(20)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 12, 4)))
	v466 = v464 + v465
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
	v468 = v467 + v464
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 16, 4))) = v469
	v471 = int32(0)
	base.Simd_p_fx0(m, v468, v466)
	goto L49
L54:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 12, 4)))
	v418 = int32(20)
	v419 = v416 + v401 - v418
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
	v423 = v420 + v401 - v418
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 16, 4))) = v424
	v426 = int32(0)
	base.Simd_p_fx0(m, v423, v419)
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 12, 4)))
	v431 = v430 + v401
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
	v433 = v432 + v401
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 16, 4))) = v434
	base.Simd_p_fx0(m, v433, v431)
	v443 = v403 + int32(2)
	if v246&int32(65534) != v443 {
		v401 = v401 + int32(40)
		v403 = v443
		goto L54
	} else {
		goto L56
	}
L55:
	;
	if v246&int32(1) == int32(0) {
		goto L49
	} else {
		goto L57
	}
L56:
	;
	goto L55
L57:
	;
	v450 = v443
	goto L53
L58:
	;
	goto L29
L59:
	;
	goto L17
L60:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 8, 4)))
	if v538 == int32(0) {
		v563 = v534
		goto L7
	} else {
		goto L61
	}
L61:
	;
	v542 = v538
	goto L62
L62:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v535, v542)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L4
	} else {
		goto L64
	}
L63:
	;
	v563 = v534
	goto L7
L64:
	;
	if v557 != 0 {
		v542 = v557
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	goto L3
L67:
	;
	return int32(0)
L68:
	;
	{
		m.ExcTag = uint32(v596)
		m.ExcVals[0] = uint64(v597)
		m.ExcPending = 1
	}
	goto L67
L69:
	;
	m.G0 = v19 + int32(1328)
	return v563
}
