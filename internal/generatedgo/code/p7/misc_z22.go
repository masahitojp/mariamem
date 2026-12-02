package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z22add_virtual_expressionP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(28))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(0)
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 10, 1))) = uint8(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(127)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(18767492)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l1
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 2))) = uint16(v19)
		} else {
		}
		return v7
	}
}
func F__Z22binlog_write_up_to_nowv(m *base.Module) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	v6 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	if v8 == int32(0) {
		return
	} else {
		v13 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612240, 0, 4)))
		v18 = v13
		for {
			__spinGuard++
			if __spinGuard&16383 == 0 {
				base.SpinRelax()
			}
			v23 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
			if v18 != v23 {
				v18 = v23
				continue
			} else {
				break
			}
			break
		}
		if v18 == int64(-1) {
			return
		} else {
			F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m, v8, v18, v15)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy(m, v8, v18)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			}
		}
	}
}
func F__Z22btr_root_fseg_validatemRK11buf_block_tRK11fil_space_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v13 = v12 + l0
	v14 = int32(8)
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v14)), 0, 2))))
	v23 = (v16<<(uint(v14)%32) | int32(base.Ui32(v16)>>(uint(v14)%32))) & int32(65535)
	if base.Ui32(v23) < base.Ui32(int32(38)) {
		v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = uint32(v46)
		F__Z15sql_print_errorPKcz(m, int32(8424189), v10)
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return int32(0)
		} else {
			v61 = int32(0)
			m.G0 = v10 + int32(16)
			return v61
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		if base.Ui32(v27-int32(8)) < base.Ui32(v23) {
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = uint32(v46)
			F__Z15sql_print_errorPKcz(m, int32(8424189), v10)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				v61 = int32(0)
				m.G0 = v10 + int32(16)
				return v61
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v39 = int32(8)
			if v32 == int32(base.Ui32((v33^base.I32_rotr(v33, int32(16)))&int32(-16711936))>>(uint(v39)%32))^base.I32_rotr(v33, v39) {
				v61 = int32(1)
				m.G0 = v10 + int32(16)
				return v61
			} else {
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = uint32(v46)
				F__Z15sql_print_errorPKcz(m, int32(8424189), v10)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					v61 = int32(0)
					m.G0 = v10 + int32(16)
					return v61
				}
			}
		}
	}
}
func F__Z22bulk_execution_per_rowP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9968, 4)))
	if v2 != 0 {
		v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 807, 1))))
		v7 = v3 ^ int32(1)
	} else {
		v7 = int32(0)
	}
	return v7 & int32(1)
}
func F__Z22calc_sum_of_all_statusP17system_status_var(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v127 int32
	_ = v127
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v246 int64
	_ = v246
	var v247 int64
	_ = v247
	var v250 int64
	_ = v250
	var v251 int64
	_ = v251
	var v254 int64
	_ = v254
	var v255 int64
	_ = v255
	var v258 int64
	_ = v258
	var v259 int64
	_ = v259
	var v262 int64
	_ = v262
	var v263 int64
	_ = v263
	var v266 int64
	_ = v266
	var v267 int64
	_ = v267
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v274 int64
	_ = v274
	var v275 int64
	_ = v275
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v282 int64
	_ = v282
	var v283 int64
	_ = v283
	var v286 int64
	_ = v286
	var v287 int64
	_ = v287
	var v290 int64
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int64
	_ = v300
	var v304 int64
	_ = v304
	var v306 int64
	_ = v306
	var v309 int64
	_ = v309
	var v310 int64
	_ = v310
	var v314 int64
	_ = v314
	var v315 int64
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	v2 = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 8))) = int64(0)
	v8 = int32(27400632)
	v11 = F___pthread_rwlock_tryrdlock(m, v8)
	mBase = m.M
	if v11 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400616, 0, 4)))
	if v80 == int32(27400620) {
		v329 = v2
		goto L26
	} else {
		goto L27
	}
L2:
	;
	goto L1
L3:
	;
	v16 = int32(-100)
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v18 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v31 = F___pthread_rwlock_tryrdlock(m, v8)
	mBase = m.M
	if v31 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v21 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v22 = base.AtomicFence(m)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v23 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v26 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v27 = base.AtomicFence(m)
	v29 = v16 + int32(2)
	if v29 != 0 {
		v16 = v29
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v38 = int32(2147483647)
	if v37&v38 != v38 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v73 = F___pthread_rwlock_tryrdlock(m, v8)
	mBase = m.M
	if v73 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v49 = base.AtomicRmwCmpxchg32(m, v8, int32(4), v45, v45+int32(1))
	if v45 != v49 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v51 = int32(-1)
	v53 = base.AtomicRmwCmpxchg32(m, v8, int32(0), v37, v51)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 8, 4)))
	v56 = F___timedwait(m, v8, v51)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v64 = base.AtomicRmwCmpxchg32(m, v8, int32(4), v60, v60-int32(1))
	if v60 != v64 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v56 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v56 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	goto L59
L27:
	;
	if v80 == int32(0) {
		v329 = v2
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v87 = v80
	v88 = v2
	goto L29
L29:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 7544, 1))))
	if v91 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v329 = v324
	goto L26
L31:
	;
	v95 = v87 + int32(2784)
	v96 = int32(0)
	v110 = base.B2i32(base.Ui32(v87+int32(3784)) <= base.Ui32(l0)) | base.B2i32(base.Ui32(l0+int32(1000)) <= base.Ui32(v95))
	if v110 != 0 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	goto L33
L33:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 7404, 4)))
	if v318 != 0 {
		goto L53
	} else {
		goto L54
	}
L34:
	;
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 3920, 8)))
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 8))) = v314 + v315
	goto L33
L35:
	;
	v116 = v96
	goto L38
L36:
	;
	v153 = v96
	v155 = v95
	goto L37
L37:
	;
	v158 = l0 + v153
	v162 = v96
	goto L41
L38:
	;
	v124 = l0 + v116
	v125 = int32(0)
	v127 = v95 + v116
	v133 = int32(16)
	base.Simd_p_fx589(m, v124, v95, v116, v127)
	v145 = v116 + int32(32)
	if v145 != int32(992) {
		v116 = v145
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v153 = int32(992)
	v155 = v87 + int32(3776)
	goto L37
L40:
	;
	goto L39
L41:
	;
	v169 = v162 + v158
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v155)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v170 + v172
	v176 = v162 + int32(4)
	if v176 != int32(8) {
		v162 = v176
		goto L41
	} else {
		goto L43
	}
L42:
	;
	if v110 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L42
L44:
	;
	v188 = v176 - int32(1000)
	goto L47
L45:
	;
	goto L46
L46:
	;
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 8)))
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1000, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 8))) = v242 + v243
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 8)))
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1008, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 8))) = v246 + v247
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 8)))
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1016, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 8))) = v250 + v251
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 8)))
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1024, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 8))) = v254 + v255
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 8)))
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1032, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 8))) = v258 + v259
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 8)))
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1040, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 8))) = v262 + v263
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 8)))
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 8))) = v266 + v267
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 8)))
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1080, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 8))) = v270 + v271
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 8)))
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1048, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 8))) = v274 + v275
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8)))
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1056, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8))) = v278 + v279
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 8)))
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1064, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 8))) = v282 + v283
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 8)))
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1088, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 8))) = v286 + v287
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1144, 8)))
	if l0 == int32(27402648) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v195 = v188 + v158
	v196 = int32(1000)
	v197 = v195 + v196
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v199 = v188 + v155
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v196)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v198 + v202
	v205 = int32(1004)
	v206 = v195 + v205
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v205)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v207 + v210
	v213 = int32(1008)
	v214 = v195 + v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v213)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v215 + v218
	v221 = int32(1012)
	v222 = v195 + v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v221)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v223 + v226
	v230 = v188 + int32(16)
	if int32(0)-v153 != v230 {
		v188 = v230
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
	v293 = m.G0
	v295 = v293 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4))) = int32(27403792)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
	v299 = int32(0)
	v300 = base.AtomicRmwAdd64(m, v298, v299, v290)
	v304 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27395872), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403776, 0, 8))) = v304
	goto L34
L51:
	;
	goto L52
L52:
	;
	v306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 8))) = v306 + v290
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 8)))
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 8))) = v309 + v310
	goto L34
L53:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1104, 4))) = v319 + int32(1)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v324 = v88 + int32(1)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	if v325 == int32(27400620) {
		v329 = v324
		goto L26
	} else {
		goto L56
	}
L56:
	;
	if v325 != 0 {
		v87 = v325
		v88 = v324
		goto L29
	} else {
		goto L57
	}
L57:
	;
	goto L30
L58:
	;
	return v329
L59:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v343 = int32(1)
	v347 = v342 & int32(2147483647)
	if v347 != v343 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v354 != 0 {
		goto L68
	} else {
		goto L69
	}
L61:
	;
	v350 = v342 - v343
	goto L63
L62:
	;
	v350 = int32(0)
	goto L63
L63:
	;
	if v347 != int32(2147483647) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v354 = v350
	goto L66
L65:
	;
	v354 = int32(0)
	goto L66
L66:
	;
	v356 = base.AtomicRmwCmpxchg32(m, v8, int32(0), v342, v354)
	if v356 != v342 {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	goto L60
L68:
	;
	goto L58
L69:
	;
	v358 = int32(0)
	if base.B2i32(v341 == v358)&base.B2i32(v358 <= v342) != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	F___wasilibc_futex_wake_wasix(m, v8, v347)
	mBase = m.M
	goto L68
}
func F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	v7 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v23 = int32(40)
	v24, v24__h = base.Simd_p_v128_load64_zero(m, l0, v23)
	__sv1, __sv1__h = base.Simd_p_fx976(m, v24, v24__h, 0x100000001, 0x100000001, 0x3ff000003ff, 0x3ff000003ff, 0xfffffc00fffffc00, 0xfffffc00fffffc00)
	base.Simd_p_v128_store64_lane(m, l0, v23, v7, __sv1, __sv1__h)
	v36 = v22 & int32(1023)
	if l2 != 0 {
		v38 = v22 + int32(1)
		if (v38^int32(base.Ui32(v22)>>(uint(int32(10))%32)))&int32(1023) == int32(0) {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v47 = v46
		} else {
			v47 = l1
		}
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		if v36 != 0 {
			if v48 != 0 {
				v92 = v48
				v101 = v92
				v102 = v36
				for {
					v112 = F_strlen(m, v101)
					mBase = m.M
					v114 = int32(1)
					v115 = v112 + v101 + v114
					v117 = v102 - v114
					if v117 != 0 {
						v101 = v115
						v102 = v117
						continue
					} else {
						break
					}
					break
				}
				v124 = v115
				v126 = v92
				v142 = v124 - v126
				v144 = v126
				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
				v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(24))), 0, 4)))
				v157 = F_strlen(m, l2)
				mBase = m.M
				v159 = v157 + int32(1)
				v160 = v159 + v142
				v164 = (v160 + int32(7)) & int32(-8)
				v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(36))), 0, 4)))
				v168 = v164 + v167
				if base.Ui32(v156) < base.Ui32(v168) {
					v171 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, v160)
					mBase = m.M
					v172 = m.ExcPending
					if v172 != 0 {
						return
					} else {
						if v171 == int32(0) {
							v189 = int32(0)
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(36))), 0, 4)))
							v179 = v171
							v180 = v177
							v181 = v177 + v164
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
							v189 = v179 + v180
						}
						if v142 == int32(0) {
						} else {
							if v142 == int32(0) {
							} else {
								base.MemoryCopy(m, v189, v144, v142)
							}
						}
						if v159 != 0 {
							base.MemoryCopy(m, v142+v189, l2, v159)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
						v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v218 = v215 + v36*int32(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
						v225 = int32(8)
						v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
						F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
						mBase = m.M
						v242 = m.ExcPending
						if v242 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
							v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
							v262 = l4 & int32(49152)
							if v262 != int32(32768) {
								if v262 != int32(16384) {
								} else {
									v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
									v270 = v267&int32(64512) | v36
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
								}
							} else {
								v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
								v274 = l0 + int32(78)
								v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
								v276 = int32(16)
								v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
								v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
							}
							m.G0 = v20 + int32(16)
							return
						}
					}
				} else {
					v179 = v153
					v180 = v167
					v181 = v168
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
					v189 = v179 + v180
					if v142 == int32(0) {
					} else {
						if v142 == int32(0) {
						} else {
							base.MemoryCopy(m, v189, v144, v142)
						}
					}
					if v159 != 0 {
						base.MemoryCopy(m, v142+v189, l2, v159)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v218 = v215 + v36*int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
					v225 = int32(8)
					v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
					F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
					mBase = m.M
					v242 = m.ExcPending
					if v242 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
						v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
						v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
						v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
						v262 = l4 & int32(49152)
						if v262 != int32(32768) {
							if v262 != int32(16384) {
							} else {
								v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
								v270 = v267&int32(64512) | v36
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
							}
						} else {
							v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
							v274 = l0 + int32(78)
							v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
							v276 = int32(16)
							v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
							v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
						}
						m.G0 = v20 + int32(16)
						return
					}
				}
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(24))), 0, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(36))), 0, 4)))
				v57 = v38 & int32(1023)
				v61 = (v57 + int32(7)) & int32(2040)
				v62 = v55 + v61
				if base.Ui32(v52) < base.Ui32(v62) {
					v64 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, v57)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						if v64 == int32(0) {
							v68 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v68
							v142 = v68
							v144 = v68
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(36))), 0, 4)))
							v76 = v74
							v77 = v74 + v61
							v78 = v64
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4))) = v77
							v82 = v76 + v78
							if v57 != 0 {
								base.MemoryFill(m, v82, int32(0), v57)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v82
							if v78 != 0 {
								v92 = v82
								v101 = v92
								v102 = v36
								for {
									v112 = F_strlen(m, v101)
									mBase = m.M
									v114 = int32(1)
									v115 = v112 + v101 + v114
									v117 = v102 - v114
									if v117 != 0 {
										v101 = v115
										v102 = v117
										continue
									} else {
										break
									}
									break
								}
								v124 = v115
								v126 = v92
								v142 = v124 - v126
								v144 = v126
							} else {
								v142 = int32(0)
								v144 = int32(0)
							}
						}
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(24))), 0, 4)))
						v157 = F_strlen(m, l2)
						mBase = m.M
						v159 = v157 + int32(1)
						v160 = v159 + v142
						v164 = (v160 + int32(7)) & int32(-8)
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(36))), 0, 4)))
						v168 = v164 + v167
						if base.Ui32(v156) < base.Ui32(v168) {
							v171 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, v160)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								return
							} else {
								if v171 == int32(0) {
									v189 = int32(0)
								} else {
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(36))), 0, 4)))
									v179 = v171
									v180 = v177
									v181 = v177 + v164
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
									v189 = v179 + v180
								}
								if v142 == int32(0) {
								} else {
									if v142 == int32(0) {
									} else {
										base.MemoryCopy(m, v189, v144, v142)
									}
								}
								if v159 != 0 {
									base.MemoryCopy(m, v142+v189, l2, v159)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
								v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								v218 = v215 + v36*int32(20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
								v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
								v225 = int32(8)
								v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
								F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
								mBase = m.M
								v242 = m.ExcPending
								if v242 != 0 {
									return
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
									v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
									v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
									v262 = l4 & int32(49152)
									if v262 != int32(32768) {
										if v262 != int32(16384) {
										} else {
											v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
											v270 = v267&int32(64512) | v36
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
										}
									} else {
										v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
										v274 = l0 + int32(78)
										v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
										v276 = int32(16)
										v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
										v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
									}
									m.G0 = v20 + int32(16)
									return
								}
							}
						} else {
							v179 = v153
							v180 = v167
							v181 = v168
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
							v189 = v179 + v180
							if v142 == int32(0) {
							} else {
								if v142 == int32(0) {
								} else {
									base.MemoryCopy(m, v189, v144, v142)
								}
							}
							if v159 != 0 {
								base.MemoryCopy(m, v142+v189, l2, v159)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							v218 = v215 + v36*int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
							v225 = int32(8)
							v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
							F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
							mBase = m.M
							v242 = m.ExcPending
							if v242 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
								v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
								v262 = l4 & int32(49152)
								if v262 != int32(32768) {
									if v262 != int32(16384) {
									} else {
										v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
										v270 = v267&int32(64512) | v36
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
									}
								} else {
									v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
									v274 = l0 + int32(78)
									v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
									v276 = int32(16)
									v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
									v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
								}
								m.G0 = v20 + int32(16)
								return
							}
						}
					}
				} else {
					v76 = v55
					v77 = v62
					v78 = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(36))), 0, 4))) = v77
					v82 = v76 + v78
					if v57 != 0 {
						base.MemoryFill(m, v82, int32(0), v57)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v82
					if v78 != 0 {
						v92 = v82
						v101 = v92
						v102 = v36
						for {
							v112 = F_strlen(m, v101)
							mBase = m.M
							v114 = int32(1)
							v115 = v112 + v101 + v114
							v117 = v102 - v114
							if v117 != 0 {
								v101 = v115
								v102 = v117
								continue
							} else {
								break
							}
							break
						}
						v124 = v115
						v126 = v92
						v142 = v124 - v126
						v144 = v126
					} else {
						v142 = int32(0)
						v144 = int32(0)
					}
					v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(24))), 0, 4)))
					v157 = F_strlen(m, l2)
					mBase = m.M
					v159 = v157 + int32(1)
					v160 = v159 + v142
					v164 = (v160 + int32(7)) & int32(-8)
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(36))), 0, 4)))
					v168 = v164 + v167
					if base.Ui32(v156) < base.Ui32(v168) {
						v171 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, v160)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return
						} else {
							if v171 == int32(0) {
								v189 = int32(0)
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(36))), 0, 4)))
								v179 = v171
								v180 = v177
								v181 = v177 + v164
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
								v189 = v179 + v180
							}
							if v142 == int32(0) {
							} else {
								if v142 == int32(0) {
								} else {
									base.MemoryCopy(m, v189, v144, v142)
								}
							}
							if v159 != 0 {
								base.MemoryCopy(m, v142+v189, l2, v159)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							v218 = v215 + v36*int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
							v225 = int32(8)
							v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
							F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
							mBase = m.M
							v242 = m.ExcPending
							if v242 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
								v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
								v262 = l4 & int32(49152)
								if v262 != int32(32768) {
									if v262 != int32(16384) {
									} else {
										v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
										v270 = v267&int32(64512) | v36
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
									}
								} else {
									v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
									v274 = l0 + int32(78)
									v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
									v276 = int32(16)
									v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
									v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
								}
								m.G0 = v20 + int32(16)
								return
							}
						}
					} else {
						v179 = v153
						v180 = v167
						v181 = v168
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
						v189 = v179 + v180
						if v142 == int32(0) {
						} else {
							if v142 == int32(0) {
							} else {
								base.MemoryCopy(m, v189, v144, v142)
							}
						}
						if v159 != 0 {
							base.MemoryCopy(m, v142+v189, l2, v159)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
						v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v218 = v215 + v36*int32(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
						v225 = int32(8)
						v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
						F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
						mBase = m.M
						v242 = m.ExcPending
						if v242 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
							v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
							v262 = l4 & int32(49152)
							if v262 != int32(32768) {
								if v262 != int32(16384) {
								} else {
									v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
									v270 = v267&int32(64512) | v36
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
								}
							} else {
								v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
								v274 = l0 + int32(78)
								v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
								v276 = int32(16)
								v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
								v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
							}
							m.G0 = v20 + int32(16)
							return
						}
					}
				}
			}
		} else {
			if v48 != 0 {
				v124 = v48
				v126 = v48
				v142 = v124 - v126
				v144 = v126
			} else {
				v88 = int32(0)
				v142 = v88
				v144 = v88
			}
			v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
			v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(24))), 0, 4)))
			v157 = F_strlen(m, l2)
			mBase = m.M
			v159 = v157 + int32(1)
			v160 = v159 + v142
			v164 = (v160 + int32(7)) & int32(-8)
			v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(36))), 0, 4)))
			v168 = v164 + v167
			if base.Ui32(v156) < base.Ui32(v168) {
				v171 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, v160)
				mBase = m.M
				v172 = m.ExcPending
				if v172 != 0 {
					return
				} else {
					if v171 == int32(0) {
						v189 = int32(0)
					} else {
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(36))), 0, 4)))
						v179 = v171
						v180 = v177
						v181 = v177 + v164
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
						v189 = v179 + v180
					}
					if v142 == int32(0) {
					} else {
						if v142 == int32(0) {
						} else {
							base.MemoryCopy(m, v189, v144, v142)
						}
					}
					if v159 != 0 {
						base.MemoryCopy(m, v142+v189, l2, v159)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v218 = v215 + v36*int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
					v225 = int32(8)
					v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
					F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
					mBase = m.M
					v242 = m.ExcPending
					if v242 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
						v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
						v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
						v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
						v262 = l4 & int32(49152)
						if v262 != int32(32768) {
							if v262 != int32(16384) {
							} else {
								v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
								v270 = v267&int32(64512) | v36
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
							}
						} else {
							v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
							v274 = l0 + int32(78)
							v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
							v276 = int32(16)
							v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
							v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
						}
						m.G0 = v20 + int32(16)
						return
					}
				}
			} else {
				v179 = v153
				v180 = v167
				v181 = v168
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(36))), 0, 4))) = v181
				v189 = v179 + v180
				if v142 == int32(0) {
				} else {
					if v142 == int32(0) {
					} else {
						base.MemoryCopy(m, v189, v144, v142)
					}
				}
				if v159 != 0 {
					base.MemoryCopy(m, v142+v189, l2, v159)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v189
				v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				v218 = v215 + v36*int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
				v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
				v225 = int32(8)
				v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
				F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
				mBase = m.M
				v242 = m.ExcPending
				if v242 != 0 {
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
					v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
					v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
					v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
					v262 = l4 & int32(49152)
					if v262 != int32(32768) {
						if v262 != int32(16384) {
						} else {
							v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
							v270 = v267&int32(64512) | v36
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
						}
					} else {
						v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
						v274 = l0 + int32(78)
						v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
						v276 = int32(16)
						v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
						v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
					}
					m.G0 = v20 + int32(16)
					return
				}
			}
		}
	} else {
		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v218 = v215 + v36*int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = l4
		v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v220&int32(-8388608) | v36
		v225 = int32(8)
		v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 7, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l5<<(uint(v225)%32)&int32(16776960) | l3&int32(255) | v232<<(uint(int32(24))%32)
		F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v20+int32(12), v20+v225)
		mBase = m.M
		v242 = m.ExcPending
		if v242 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 8))) = int64(-8589934592)
			v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
			v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
			v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v245<<(uint(int32(27))%32)&int32(939524096) | (v250&int32(-1056964609) | v253<<(uint(int32(24))%32)&int32(117440512))
			v262 = l4 & int32(49152)
			if v262 != int32(32768) {
				if v262 != int32(16384) {
				} else {
					v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
					v270 = v267&int32(64512) | v36
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v270)
				}
			} else {
				v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
				v274 = l0 + int32(78)
				v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
				v276 = int32(16)
				v283 = (v272|v275<<(uint(v276)%32))&int32(15729663) | v36<<(uint(int32(10))%32)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))) = uint16(v283)
				v286 = int32(base.Ui32(v283) >> (uint(v276) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v286)
			}
			m.G0 = v20 + int32(16)
			return
		}
	}
}
func F__Z22dict_stats_empty_tableP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v78 int64
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	v11 = l0 + int32(280)
	v13 = int32(0)
	v17 = base.AtomicRmwCmpxchg32(m, v11, v13, v13, int32(2147483647))
	if v17 != 0 {
		F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v11)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			v24 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v24
			v26, v26__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(232), v26, v26__h)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v29 - v24
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			if v33 != 0 {
				v36 = v33
				for {
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 25, 1))))
					if v42&int32(8) == int32(0) {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
						v49 = int32(base.Ui32(v47) >> (uint(int32(10)) % 32))
						v51 = v49 & int32(1023)
						if v51 == int32(0) {
						} else {
							v54 = int32(0)
							if v51 != int32(1) {
								v61 = int32(8)
								v63 = v54
								for {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
									v70 = int32(8)
									v72 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v61-v70)), 0, 8))) = v72
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
									v78 = int64(1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v61-v70)), 0, 8))) = v78
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v61-v70)), 0, 8))) = v72
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v61)), 0, 8))) = v72
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v61)), 0, 8))) = v78
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v61)), 0, 8))) = v72
									v101 = v63 + int32(2)
									if v49&int32(1022) != v101 {
										v61 = v61 + int32(16)
										v63 = v101
										continue
									} else {
										break
									}
									break
								}
								if v47&int32(1024) == int32(0) {
								} else {
									v110 = v101
									v116 = v110 << (uint(int32(3)) % 32)
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
									v119 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v117)), 0, 8))) = v119
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v116)), 0, 8))) = int64(1)
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v116)), 0, 8))) = v119
								}
							} else {
								v110 = v54
								v116 = v110 << (uint(int32(3)) % 32)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
								v119 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v117)), 0, 8))) = v119
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v116)), 0, 8))) = int64(1)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v116)), 0, 8))) = v119
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 8))) = int64(4294967297)
					} else {
					}
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 60, 4)))
					if v147 != 0 {
						v36 = v147
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v156 = int32(216)
			v157 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
			v159 = v157 | int32(1)
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4))), uint32(v159))
			for {
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v173 = int32(1)
				v177 = v172 & int32(2147483647)
				if v177 != v173 {
					v180 = v172 - v173
				} else {
					v180 = int32(0)
				}
				if v177 != int32(2147483647) {
					v184 = v180
				} else {
					v184 = int32(0)
				}
				v186 = base.AtomicRmwCmpxchg32(m, v11, int32(0), v172, v184)
				if v186 != v172 {
					continue
				} else {
					break
				}
				break
			}
			if v184 != 0 {
			} else {
				v188 = int32(0)
				if base.B2i32(v171 == v188)&base.B2i32(v188 <= v172) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v11, v177)
					mBase = m.M
				}
			}
			return
		}
	} else {
		v24 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v24
		v26, v26__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(232), v26, v26__h)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v29 - v24
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		if v33 != 0 {
			v36 = v33
			for {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 25, 1))))
				if v42&int32(8) == int32(0) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
					v49 = int32(base.Ui32(v47) >> (uint(int32(10)) % 32))
					v51 = v49 & int32(1023)
					if v51 == int32(0) {
					} else {
						v54 = int32(0)
						if v51 != int32(1) {
							v61 = int32(8)
							v63 = v54
							for {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
								v70 = int32(8)
								v72 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v61-v70)), 0, 8))) = v72
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
								v78 = int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v61-v70)), 0, 8))) = v78
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v61-v70)), 0, 8))) = v72
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v61)), 0, 8))) = v72
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v61)), 0, 8))) = v78
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v61)), 0, 8))) = v72
								v101 = v63 + int32(2)
								if v49&int32(1022) != v101 {
									v61 = v61 + int32(16)
									v63 = v101
									continue
								} else {
									break
								}
								break
							}
							if v47&int32(1024) == int32(0) {
							} else {
								v110 = v101
								v116 = v110 << (uint(int32(3)) % 32)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
								v119 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v117)), 0, 8))) = v119
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v116)), 0, 8))) = int64(1)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v116)), 0, 8))) = v119
							}
						} else {
							v110 = v54
							v116 = v110 << (uint(int32(3)) % 32)
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
							v119 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v117)), 0, 8))) = v119
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v116)), 0, 8))) = int64(1)
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v116)), 0, 8))) = v119
						}
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 8))) = int64(4294967297)
				} else {
				}
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 60, 4)))
				if v147 != 0 {
					v36 = v147
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v156 = int32(216)
		v157 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
		v159 = v157 | int32(1)
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4))), uint32(v159))
		for {
			v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
			v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v173 = int32(1)
			v177 = v172 & int32(2147483647)
			if v177 != v173 {
				v180 = v172 - v173
			} else {
				v180 = int32(0)
			}
			if v177 != int32(2147483647) {
				v184 = v180
			} else {
				v184 = int32(0)
			}
			v186 = base.AtomicRmwCmpxchg32(m, v11, int32(0), v172, v184)
			if v186 != v172 {
				continue
			} else {
				break
			}
			break
		}
		if v184 != 0 {
		} else {
			v188 = int32(0)
			if base.B2i32(v171 == v188)&base.B2i32(v188 <= v172) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v11, v177)
				mBase = m.M
			}
		}
		return
	}
}
func F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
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
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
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
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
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
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	v17 = m.G0
	v18 = int32(16)
	v19 = v17 - v18
	m.G0 = v19
	v21 = int32(-1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16837216, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v29 = m.G0
	v31 = v29 - v18
	m.G0 = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = v23
	v36 = F_strlen(m, v23)
	mBase = m.M
	v38 = F_find_type_eol(m, v31+int32(12), v24+int32(104), int32(1), v36+v23)
	mBase = m.M
	m.G0 = v31 + v18
	goto L3
L1:
	;
	m.G0 = v19 + int32(16)
	return v259
L2:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 140, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v79 = int32(1)
	v82 = F__ZN7handler13ha_index_initEjb(m, v78, v38-v79, v79)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L9
	} else {
		goto L12
	}
L3:
	;
	if int32(0) < v38 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16837216, 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v51 = m.G0
	v52 = int32(16)
	v53 = v51 - v52
	m.G0 = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4))) = v45
	v58 = F_strlen(m, v45)
	mBase = m.M
	v60 = F_find_type_eol(m, v53+int32(12), v46+int32(104), int32(1), v58+v45)
	mBase = m.M
	m.G0 = v53 + v52
	goto L7
L5:
	;
	goto L6
L6:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 976, 4)))
	F_my_message(m, int32(1244), v70, int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	if int32(0) < v60 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	v259 = v21
	goto L1
L11:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 72, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int64, int32) int32)(m, v76, base.I64_extend_i32_s(l4), int32(1))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L9
	} else {
		goto L23
	}
L12:
	;
	if v82 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v87 = int32(1)
	v90 = F__ZN7handler13ha_index_initEjb(m, v86, v60-v87, v87)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 404, 4)))
	if v95 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	if v90 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 388, 4))) = int32(64)
	v98 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 404, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 352, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 332, 4))) = v98
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 636, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L9
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 976, 4)))
	F_my_message(m, int32(1244), v111, int32(0))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L9
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v259 = v21
	goto L1
L23:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 152, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v76)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L9
	} else {
		goto L24
	}
L24:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 396, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v76, v19+int32(8), v125, v127, int32(0))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v133 = int32(0)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v140 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v134, v135, v19+int32(8), int32(1), v133)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L9
	} else {
		goto L27
	}
L26:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 388, 4))) = int32(64)
	v226 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 404, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 352, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 332, 4))) = v226
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 636, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32) int32)(m, v223)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L9
	} else {
		goto L44
	}
L27:
	;
	if v140 != 0 {
		v217 = v133
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v152 = v133
	goto L29
L29:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 116, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32) int64)(m, v76)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L9
	} else {
		goto L31
	}
L30:
	;
	v217 = v200
	goto L26
L31:
	;
	if l4&int32(65535) != base.I32_wrap_i64(v162)&int32(65535) {
		v217 = v152
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 116, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32) int64)(m, v77)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L9
	} else {
		goto L33
	}
L33:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 72, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int64, int32) int32)(m, v172, v170, int32(1))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 152, 4)))
	v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, v172)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L9
	} else {
		goto L35
	}
L35:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 396, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v172, v19, v180, v182, int32(0))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L9
	} else {
		goto L36
	}
L36:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v192 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v188, v189, v19, int32(1), int32(0))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L9
	} else {
		goto L37
	}
L37:
	;
	if v192 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_(m, l0, v152, l3, l5, l6, l7, l8)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L9
	} else {
		goto L41
	}
L39:
	;
	v200 = v152
	goto L40
L40:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v203 = F__ZN7handler13ha_index_nextEPh(m, v201, v202)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L9
	} else {
		goto L42
	}
L41:
	;
	v200 = v152 + int32(1)
	goto L40
L42:
	;
	if v203 == int32(0) {
		v152 = v200
		goto L29
	} else {
		goto L43
	}
L43:
	;
	goto L30
L44:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 388, 4))) = int32(64)
	v239 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 404, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 352, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 332, 4))) = v239
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 636, 4)))
	v247 = m.T0[v246].(func(*base.Module, int32) int32)(m, v236)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L9
	} else {
		goto L45
	}
L45:
	;
	v259 = v217
	goto L1
}
func F__Z22my_timestamp_to_binaryPK10my_timevalPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	v4 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v5) >> (uint(int32(24)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v5)>>(uint(int32(16))%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v5)>>(uint(int32(8))%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v5)
	base.Simd_p_v128_store32_lane(m, l1, v4, v4, __sv1, __sv1__h)
	if base.Ui32(int32(6)) < base.Ui32(l2) {
		return
	} else {
		v25 = int32(1) << (uint(l2) % 32)
		if v25&int32(6) == int32(0) {
			if v25&int32(24) != 0 {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v56 = base.I32_div_u_s(v54, int32(100))
				v57 = int32(8)
				v63 = v56<<(uint(v57)%32) | int32(base.Ui32(v56&int32(65280))>>(uint(v57)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v63)
				return
			} else {
				if int32(1)<<(uint(l2)%32)&int32(96) == int32(0) {
					return
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v40 = int32(base.Ui32(v38) >> (uint(int32(16)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v40)
					v42 = int32(8)
					v48 = v38<<(uint(v42)%32) | int32(base.Ui32(v38&int32(65280))>>(uint(v42)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v48)
					return
				}
			}
		} else {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v52 = base.I32_div_u_s(v50, int32(10000))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v52)
			return
		}
	}
}
func F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v153 int64
	_ = v153
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v206 int32
	_ = v206
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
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
	var v283 int32
	_ = v283
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v360 int32
	_ = v360
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int64
	_ = v471
	var v488, v488__h uint64
	_, _ = v488, v488__h
	var v509, v509__h uint64
	_, _ = v509, v509__h
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v572, v572__h uint64
	_, _ = v572, v572__h
	var v575 int64
	_ = v575
	var v582 int32
	_ = v582
	var v598, v598__h uint64
	_, _ = v598, v598__h
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int64
	_ = v674
	var v675 int32
	_ = v675
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v772 int32
	_ = v772
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v798 int32
	_ = v798
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v819 int32
	_ = v819
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v852 int64
	_ = v852
	var v862 int32
	_ = v862
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v910 int32
	_ = v910
	v8 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(80)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	if v23 == v8 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(80)
	return v910
L2:
	;
	v27 = int32(0)
	F_my_error(m, int32(1113), v27, v27)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(312))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4))) = v33
	v40 = l2 - int32(-64)
	v52 = v40
	goto L9
L5:
	;
	return int32(0)
L6:
	;
	v910 = v8
	goto L1
L7:
	;
	v910 = int32(0)
	goto L1
L8:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	switch v103 - int32(2) {
	case 0, 4:
		goto L23
	default:
		v108 = v102
		goto L22
	}
L9:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v60 == int32(0) {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = v94
	F_my_error(m, int32(1166), int32(0), v21+int32(48))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L5
	} else {
		goto L21
	}
L11:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4)))
	if v63 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 4))) = v64 & int32(-2)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 64, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 8))) = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 336, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, v70, v60, v21+int32(56), v21+int32(76))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	if v77 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 332, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v79, l0, v80, v60, int32(0), v21+int32(56))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if v86 != 0 {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	v89 = v60 + int32(40)
	v90 = F__Z17check_column_nameRK11Lex_cstring(m, v89)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if v90 == int32(0) {
		v52 = v59
		goto L9
	} else {
		goto L20
	}
L20:
	;
	goto L10
L21:
	;
	goto L7
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4))) = v108
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v113 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, int32(0), v111, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L5
	} else {
		goto L24
	}
L23:
	;
	v108 = v102 | int32(1)
	goto L22
L24:
	;
	if v113 == int32(0) {
		v910 = v8
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10620, 4)))
	if v117 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 0, 4)))
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 16, 4)))
	m.T0[v874].(func(*base.Module, int32))(m, v862)
	mBase = m.M
	v876 = m.ExcPending
	if v876 != 0 {
		goto L5
	} else {
		goto L149
	}
L27:
	;
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	if v783 != v785 {
		goto L138
	} else {
		goto L139
	}
L28:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 136, 4)))
	if v121 == int32(0) {
		v772 = v113
		goto L27
	} else {
		goto L31
	}
L29:
	;
	v241 = v117
	goto L30
L30:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4)))
	if v245 != 0 {
		goto L44
	} else {
		goto L45
	}
L31:
	;
	v124 = m.T0[v121].(func(*base.Module) int32)(m)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L5
	} else {
		goto L32
	}
L32:
	;
	if v124&int32(8) == int32(0) {
		v772 = v113
		goto L27
	} else {
		goto L33
	}
L33:
	;
	goto L34
L34:
	;
	v130 = m.G1
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(372))), 0, 4)))
	goto L37
L35:
	;
	if v135 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L39
	}
L37:
	;
	v135 = F_thd_alloc(m, v133, int32(392))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10620, 4))) = int32(0)
	v862 = v113
	goto L26
L41:
	;
	goto L42
L42:
	;
	v147 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 368, 4))) = v147
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 364, 2))) = uint16(v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 272, 4))) = v147
	v153 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 264, 8))) = v153
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 220, 8))) = v153
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 216, 1))) = uint8(v147)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 72, 4))) = v147
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 64, 8))) = v153
	v163, v163__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v135, int32(88), v163, v163__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 104, 4))) = v147
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 136, 8))) = v153
	base.Simd_p_v128_store(m, v135, int32(144), v163, v163__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 160, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 256, 4))) = v147
	base.Simd_p_v128_store(m, v135, int32(240), v163, v163__h)
	base.Simd_p_v128_store(m, v135, int32(344), v163, v163__h)
	base.Simd_p_v128_store(m, v135, int32(328), v163, v163__h)
	base.Simd_p_v128_store(m, v135, int32(312), v163, v163__h)
	base.Simd_p_v128_store(m, v135, v147, v163, v163__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 372, 4))) = int32(16843009)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 4))) = v147
	base.Simd_p_v128_store(m, v135, int32(280), v163, v163__h)
	base.Simd_p_v128_store(m, v135, int32(296), v163, v163__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 376, 8))) = v153
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 384, 1))) = uint8(v147)
	v206 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 20, 4))) = v135 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 36, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 28, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 32, 4))) = v135 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 40, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 44, 4))) = v135 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 60, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 56, 4))) = v135 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 52, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10620, 4))) = v135
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 452, 4)))
	m.T0[v234].(func(*base.Module, int32, int32))(m, v113, v135)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L5
	} else {
		goto L43
	}
L43:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v238 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 382, 1))) = uint8(v238)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 312, 4))) = v237
	v241 = v135
	goto L30
L44:
	;
	v255 = v245
	v259 = v244
	goto L47
L45:
	;
	goto L46
L46:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
	if v360&int32(1) != 0 {
		goto L65
	} else {
		goto L66
	}
L47:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4)))
	if v264 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 4))) = v264
	v266 = F_strlen(m, v264)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4))) = v266
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4)))
	v273 = F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc(m, l0, v21+int32(56), int32(1024), int32(1793), v272)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L5
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4)))
	if v280 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	if v273 != 0 {
		v910 = v8
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4)))
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+v276)), 0, 1))) = uint8(v278)
	goto L51
L54:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4)))
	if v341 != 0 {
		v255 = v341
		v259 = v340
		goto L47
	} else {
		goto L64
	}
L55:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
	v295 = v283
	goto L56
L56:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 4, 4)))
	if v302 == int32(0) {
		goto L54
	} else {
		goto L58
	}
L58:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 68, 4)))
	if v305 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 4))) = v305
	v307 = F_strlen(m, v305)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4))) = v307
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 56, 4)))
	v314 = F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc(m, l0, v21+int32(56), int32(1024), int32(1793), v313)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L5
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v295 = v321
	goto L56
L62:
	;
	if v314 != 0 {
		v910 = v8
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 68, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4)))
	v319 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+v317)), 0, 1))) = uint8(v319)
	goto L61
L64:
	;
	goto L48
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = int32(8781279)
	F_my_error(m, int32(1506), int32(0), v21+int32(16))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L5
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	if v372 == v243 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v862 = v113
	goto L26
L69:
	;
	v387 = F__ZN14partition_info20check_partition_infoEP3THDPP10handlertonP7handlerP14HA_CREATE_INFOPS_(m, v241, l0, v21+int32(68), v113, l1, int32(0))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L5
	} else {
		goto L79
	}
L70:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 312, 4)))
	if v374 != 0 {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 105, 1))))
	if v375&int32(16) != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L72
L74:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 312, 4))) = v378
	goto L69
L75:
	;
	goto L76
L76:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 312, 4)))
	if v380 != 0 {
		goto L69
	} else {
		goto L77
	}
L77:
	;
	v381 = F__Z21ha_default_handlertonP3THD(m, l0)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L5
	} else {
		goto L78
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 312, 4))) = v381
	goto L69
L79:
	;
	if v387 != 0 {
		v862 = v113
		goto L26
	} else {
		goto L80
	}
L80:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 312, 4))) = v389
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 224, 4)))
	if v391 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v407 = F__Z33generate_partition_syntax_for_frmP3THDP14partition_infoPjP14HA_CREATE_INFOP10Alter_info(m, l0, v241, v21+int32(72), l1, l2)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L5
	} else {
		goto L85
	}
L82:
	;
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 1))))
	if v394&int32(32) != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v397
	F_my_error(m, int32(4124), int32(0), v21+int32(32))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L5
	} else {
		goto L84
	}
L84:
	;
	v862 = v113
	goto L26
L85:
	;
	if v407 == int32(0) {
		v862 = v113
		goto L26
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 248, 4))) = v407
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 324, 4))) = v412
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 136, 4)))
	if v415 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
	if v435 == v752 {
		v772 = v113
		goto L27
	} else {
		goto L134
	}
L88:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 16, 4)))
	m.T0[v441].(func(*base.Module, int32))(m, v113)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L5
	} else {
		goto L98
	}
L89:
	;
	v418 = m.T0[v415].(func(*base.Module) int32)(m)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L5
	} else {
		goto L90
	}
L90:
	;
	if v418&int32(1) == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 316, 4)))
	if v424 != int32(4) {
		goto L88
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	if v435 != v437 {
		goto L87
	} else {
		goto L97
	}
L94:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 136, 4)))
	v429 = m.T0[v428].(func(*base.Module) int32)(m)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L5
	} else {
		goto L95
	}
L95:
	;
	if v429&int32(16) == int32(0) {
		goto L88
	} else {
		goto L96
	}
L96:
	;
	goto L93
L97:
	;
	goto L88
L98:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v445
	v447 = int32(0)
	v448 = m.G0
	v450 = v448 - int32(16)
	m.G0 = v450
	goto L99
L99:
	;
	v452 = m.G1
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452+int32(372))), 0, 4)))
	goto L102
L100:
	;
	if v457 != 0 {
		goto L106
	} else {
		goto L107
	}
L101:
	;
	m.ExcPending = 0
	m.G0 = v450
	F__ZSt9terminatev(m)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L5
	} else {
		goto L104
	}
L102:
	;
	v457 = F_thd_alloc(m, v455, int32(1816))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	goto L100
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	m.G0 = v450 + int32(16)
	if v683 == int32(0) {
		v910 = v8
		goto L1
	} else {
		goto L118
	}
L106:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	v467 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 136, 4))) = v467
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 124, 4))) = v467
	v471 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 116, 8))) = v471
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 112, 4))) = v466
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 104, 4))) = v467
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 24, 8))) = v471
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 4, 8))) = v471
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 132, 4))) = v457
	base.MemoryFill(m, v457+int32(144), v467, int32(68))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 232, 8))) = v471
	v488, v488__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v457, int32(216), v488, v488__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 368, 4))) = v467
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 352, 4))) = v467
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 332, 4))) = v467
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 252, 8))) = v471
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 248, 1))) = uint8(v467)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 240, 8))) = int64(8192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 372, 1))) = uint8(v467)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1064, 8))) = v471
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 392, 8))) = int64(34359738432)
	v509, v509__h = 0xffffffffffffffff, 0x4000000040
	base.Simd_p_v128_store(m, v457, int32(376), v509, v509__h)
	base.Simd_p_v128_store(m, v457, int32(400), v488, v488__h)
	base.Simd_p_v128_store(m, v457, int32(416), v488, v488__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1080, 1))) = uint8(v467)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1084, 4))) = v467
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1088, 1))) = uint8(v467)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1072, 8))) = int64(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1120, 4))) = v467
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1112, 8))) = v471
	base.Simd_p_v128_store(m, v457, int32(1096), v488, v488__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1136, 4))) = v467
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1144, 8))) = v471
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1152, 4))) = v467
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1128, 8))) = v471
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1212, 8))) = int64(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1208, 2))) = uint16(v467)
	base.MemoryFill(m, v457+int32(432), v467, int32(632))
	base.Simd_p_v128_store(m, v457, int32(1224), v488, v488__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1588, 4))) = v467
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4))) = int32(16068704)
	v558 = v457 + int32(1580)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1584, 4))) = v558
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1580, 4))) = int32(18584248)
	v565 = int32(512)
	F_init_alloc_root(m, v467, v457+int32(1256), v565, v565, v467)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L5
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = int32(1816)
	F_my_error(m, int32(1037), int32(4096), v450)
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L5
	} else {
		goto L117
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 388, 4))) = int32(64)
	v572, v572__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v457, int32(1240), v572, v572__h)
	v575 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1292, 8))) = v575
	base.Simd_p_v128_store(m, v457, int32(1300), v572, v572__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1456, 4))) = int32(6)
	v582 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1452, 1))) = uint8(v582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1428, 4))) = v582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1484, 8))) = v575
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1448, 4))) = v582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1432, 8))) = v575
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1492, 1))) = uint8(v582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1496, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1460, 8))) = int64(4294967295)
	v598, v598__h = 0xffffffff00000000, 0x2ffffffff
	base.Simd_p_v128_store(m, v457, int32(1412), v598, v598__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1348, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1536, 4))) = v582
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1648, 1))) = uint8(v582)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1336, 8))) = v575
	base.Simd_p_v128_store(m, v457, int32(1396), v572, v572__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1500, 2))) = uint16(v582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1576, 4))) = v582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1588, 8))) = v575
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1476, 8))) = v575
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1470, 1))) = uint8(v582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1580, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1584, 4))) = v558
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1652, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1748, 4))) = v582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1700, 8))) = v575
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1696, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1760, 4))) = v582
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1548, 2))) = uint16(v582)
	base.Simd_p_v128_store(m, v457, int32(1320), v572, v572__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1550, 1))) = uint8(v582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1712, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1624, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1600, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1552, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1504, 4))) = v582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1680, 8))) = v575
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1656, 4))) = v582
	v656 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1469, 1))) = uint8(v656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1316, 4))) = v241
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 320, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1470, 1))) = uint8(base.B2i32(v659 != v582))
	v663 = m.G1
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663+int32(372))), 0, 4)))
	goto L110
L110:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 20, 4)))
	v668 = F__ZN12ha_partition20initialize_partitionEP11st_mem_root(m, v457, v667)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L5
	} else {
		goto L111
	}
L111:
	;
	if v668 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v670 = F__ZN12ha_partitionD2Ev(m, v457)
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L5
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 700, 4)))
	v674 = m.T0[v673].(func(*base.Module, int32) int64)(m, v457)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L5
	} else {
		goto L116
	}
L115:
	;
	v683 = v447
	goto L105
L116:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 16, 8))) = v674
	v683 = v457
	goto L105
L117:
	;
	v683 = v447
	goto L105
L118:
	;
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 373, 1))))
	if v690 != int32(1) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 320, 4)))
	if v733 == int32(0) {
		v772 = v683
		goto L27
	} else {
		goto L128
	}
L120:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 328, 4)))
	if v693 == int32(0) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 448, 4)))
	v698 = m.T0[v697].(func(*base.Module, int32, int32) int32)(m, v683, l1)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L5
	} else {
		goto L122
	}
L122:
	;
	if v698 == v693 {
		goto L119
	} else {
		goto L123
	}
L123:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 24, 4)))
	if base.Ui32(v701) < base.Ui32(int32(2)) {
		v772 = v683
		goto L27
	} else {
		goto L124
	}
L124:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4)))
	v715 = v704
	v717 = int32(1)
	goto L125
L125:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 84, 4))) = int32(2)
	v729 = v717 + int32(1)
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 24, 4)))
	if base.Ui32(v729) < base.Ui32(v730) {
		v715 = v724
		v717 = v729
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v772 = v683
	goto L27
L127:
	;
	goto L126
L128:
	;
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 375, 1))))
	if v736 != int32(1) {
		v772 = v683
		goto L27
	} else {
		goto L129
	}
L129:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 332, 4)))
	if v739 == int32(0) {
		v772 = v683
		goto L27
	} else {
		goto L130
	}
L130:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 448, 4)))
	v744 = m.T0[v743].(func(*base.Module, int32, int32) int32)(m, v683, l1)
	mBase = m.M
	v745 = m.ExcPending
	if v745 != 0 {
		goto L5
	} else {
		goto L131
	}
L131:
	;
	if v744 == v739 {
		v772 = v683
		goto L27
	} else {
		goto L132
	}
L132:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 448, 4)))
	v749 = m.T0[v748].(func(*base.Module, int32, int32) int32)(m, v683, l1)
	mBase = m.M
	v750 = m.ExcPending
	if v750 != 0 {
		goto L5
	} else {
		goto L133
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 332, 4))) = v749
	v772 = v683
	goto L27
L134:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 16, 4)))
	m.T0[v755].(func(*base.Module, int32))(m, v113)
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L5
	} else {
		goto L135
	}
L135:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
	v761 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, int32(0), v759, v760)
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L5
	} else {
		goto L136
	}
L136:
	;
	if v761 == int32(0) {
		v910 = v8
		goto L1
	} else {
		goto L137
	}
L137:
	;
	v772 = v761
	goto L27
L138:
	;
	v840 = F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m, l0, l1, l2, v21+int32(76), v772, l4, l5, l3)
	mBase = m.M
	v841 = m.ExcPending
	if v841 != 0 {
		goto L5
	} else {
		goto L145
	}
L139:
	;
	v798 = l2 + int32(40)
	goto L140
L140:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 4, 4)))
	if v808 == int32(0) {
		goto L138
	} else {
		goto L142
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(8719233)
	F_my_error(m, int32(1506), int32(0), v21)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L5
	} else {
		goto L144
	}
L142:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 8, 4)))
	if v811 != int32(6) {
		v798 = v807
		goto L140
	} else {
		goto L143
	}
L143:
	;
	goto L141
L144:
	;
	v862 = v772
	goto L26
L145:
	;
	if v840 != 0 {
		v862 = v772
		goto L26
	} else {
		goto L146
	}
L146:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v842
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler(m, v21+int32(56), l0, l2+int32(8), l1, v40, v848, v849, v772)
	mBase = m.M
	v851 = m.ExcPending
	if v851 != 0 {
		goto L5
	} else {
		goto L147
	}
L147:
	;
	v852 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v852
	if base.I32_wrap_i64(v852) != 0 {
		v910 = v772
		goto L1
	} else {
		goto L148
	}
L148:
	;
	v862 = v772
	goto L26
L149:
	;
	goto L7
}
func F__Z22print_final_join_orderP4JOIN(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 float64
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
	var v110 float64
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	goto L2
L1:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v147 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10300, 4)))
	if v13 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v143 = v107
	goto L1
L4:
	;
	v134 = int32(m.ExcTag)
	v135 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v140 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L50
	} else {
		goto L51
	}
L5:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	goto L27
L6:
	;
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v57)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16762568)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v61
	if v61 == v57 {
		goto L22
	} else {
		goto L23
	}
L7:
	;
	v51 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v51)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16762568)
	v74 = v2
	v75 = v50
	goto L5
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4)))
	if v45 == int32(0) {
		goto L6
	} else {
		goto L21
	}
L9:
	;
	if v37 == int32(0) {
		v50 = v39
		goto L7
	} else {
		goto L20
	}
L10:
	;
	v24 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v28
	if v28 == v24 {
		v42 = v13
		v44 = v2
		goto L8
	} else {
		goto L15
	}
L11:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	if v14 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v17 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v17)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
	v37 = v13
	v39 = v17
	goto L9
L14:
	;
	goto L13
L15:
	;
	goto L16
L16:
	;
	F__ZN11Json_writer12start_objectEv(m, v28)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10300, 4)))
	v37 = v36
	v39 = v28
	goto L9
L18:
	;
	goto L4
L19:
	;
	goto L17
L20:
	;
	v42 = v37
	v44 = v39
	goto L8
L21:
	;
	v50 = v44
	goto L7
L22:
	;
	v74 = int32(0)
	v75 = v44
	goto L5
L23:
	;
	goto L24
L24:
	;
	v68 = F__ZN11Json_writer10add_memberEPKc(m, v61, int32(8534415))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	F__ZN11Json_writer11start_arrayEv(m, v61)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v74 = v61
	v75 = v44
	goto L5
L27:
	;
	v80 = int32(0)
	v81 = v76
	goto L30
L28:
	;
	goto L3
L29:
	;
	v120 = int32(m.ExcTag)
	v121 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v124 = F__ZN17Json_writer_arrayD2Ev(m, v10)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L4
	} else {
		goto L49
	}
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v80) < base.Ui32(v85) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v74 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	if v74 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	F__ZN11Json_writer14add_table_nameEPK13st_join_table(m, v74, v81)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L29
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v80 = v80 + int32(1)
	v81 = v81 + int32(824)
	goto L30
L38:
	;
	goto L37
L39:
	;
	F__ZN11Json_writer9end_arrayEv(m, v74)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L29
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v95 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v95)
	v97 = int32(0)
	if v75 == v97 {
		v143 = v97
		goto L1
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v100 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8)))
	v102 = F__ZN11Json_writer10add_memberEPKc(m, v75, int32(8458825))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L29
	} else {
		goto L44
	}
L44:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v104, v100)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L29
	} else {
		goto L45
	}
L45:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	if v107 == int32(0) {
		v143 = v97
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v110 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	v112 = F__ZN11Json_writer10add_memberEPKc(m, v107, int32(8436255))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L29
	} else {
		goto L47
	}
L47:
	;
	F__ZN11Json_writer10add_doubleEd(m, v104, v110)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L29
	} else {
		goto L48
	}
L48:
	;
	goto L28
L49:
	;
	{
		m.ExcTag = uint32(v120)
		m.ExcVals[0] = uint64(v121)
		m.ExcPending = 1
	}
	goto L4
L50:
	;
	return
L51:
	;
	{
		m.ExcTag = uint32(v134)
		m.ExcVals[0] = uint64(v135)
		m.ExcPending = 1
	}
	goto L50
L52:
	;
	if v143 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))))
	if v150&int32(1) != 0 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	goto L55
L55:
	;
	F__ZN11Json_writer9end_arrayEv(m, v147)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L52
L57:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L50
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	m.G0 = v10 + int32(32)
	return
L61:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v163&int32(1) != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	goto L63
L63:
	;
	F__ZN11Json_writer10end_objectEv(m, v143)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L60
L65:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L50
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z22row_search_max_autoincP12dict_index_t(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v415 int32
	_ = v415
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 float32
	_ = v493
	var v494 float32
	_ = v494
	var v497 float32
	_ = v497
	var v501 float64
	_ = v501
	var v502 float64
	_ = v502
	var v505 float64
	_ = v505
	var v511 int64
	_ = v511
	var v514 int32
	_ = v514
	var v518 int64
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int64
	_ = v522
	var v525 int32
	_ = v525
	var v529 int64
	_ = v529
	var v532 int64
	_ = v532
	var v535 int64
	_ = v535
	var v538 int64
	_ = v538
	var v541 int64
	_ = v541
	var v544 int64
	_ = v544
	var v547 int64
	_ = v547
	var v550 int64
	_ = v550
	var v553 int64
	_ = v553
	var v556 int64
	_ = v556
	var v559 int64
	_ = v559
	var v562 int64
	_ = v562
	var v565 int64
	_ = v565
	var v568 int64
	_ = v568
	var v573 int64
	_ = v573
	var v574 int64
	_ = v574
	var v577 int64
	_ = v577
	var v578 int64
	_ = v578
	var v584 int64
	_ = v584
	var v594 int32
	_ = v594
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	v6 = int64(0)
	v15 = m.G0
	v17 = v15 - int32(832)
	m.G0 = v17
	goto L1
L1:
	;
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v17 + int32(32)
	v34 = v17 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4))) = v34
	v37 = v17 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 164, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4))) = v34
	goto L4
L2:
	;
	F__ZN5mtr_tD2Ev(m, v17)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L117
	} else {
		goto L119
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L117
	} else {
		goto L118
	}
L4:
	;
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = v41
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 2))) = uint16(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 712, 4))) = v41
	v58 = v17 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4))) = v58
	v61 = v17 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 164, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4))) = v58
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))))
	v67 = v65 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))) = uint8(v67)
	goto L5
L5:
	;
	v69 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 760, 4))) = v69
	v71 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 752, 8))) = v71
	v73, v73__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(736), v73, v73__h)
	base.Simd_p_v128_store(m, v17, int32(720), v73, v73__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 768, 8))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 776, 4))) = v69
	base.Simd_p_v128_store(m, v17, int32(784), v73, v73__h)
	base.Simd_p_v128_store(m, v17, int32(800), v73, v73__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 816, 4))) = v69
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(10))), 0, 1))))
	v95 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 764, 4))) = v95
	v97 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 800, 4))) = v97
	v104 = v94 << (uint(int32(16)) % 32) & int32(4194304)
	v106 = int32(base.Ui32(v104) >> (uint(int32(22)) % 32))
	if v106 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v107 = v95
	goto L8
L7:
	;
	v107 = v97
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 804, 4))) = v107
	goto L11
L9:
	;
	F__ZN5mtr_t6commitEv(m, v17)
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L3
	} else {
		goto L116
	}
L10:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 828, 4))) = int32(0)
	v455 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 720, 2))) = uint16(v455)
	goto L73
L11:
	;
	v112 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, v17+int32(720), v106, l0, int32(1), v17)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L3
	} else {
		goto L72
	}
L14:
	;
	if v112 != 0 {
		v584 = v6
		goto L9
	} else {
		goto L15
	}
L15:
	;
	if v104 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v267 != 0 {
		v439 = v267
		goto L10
	} else {
		goto L71
	}
L17:
	;
	goto L20
L18:
	;
	goto L19
L19:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 36, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 724, 4)))
	v303 = v301
	v306 = v300
	goto L51
L20:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 732, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 168, 4)))
	v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 42, 1))))
	if v132 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v270 = v267 - v131 - int32(99)
	if base.Ui32(int32(17)) < base.Ui32(v270) {
		goto L16
	} else {
		goto L44
	}
L23:
	;
	v267 = v245
	goto L22
L24:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v142 = v131 + int32(99)
	v147 = v142
	v149 = v142
	goto L27
L25:
	;
	goto L26
L26:
	;
	v194 = v131 + int32(101)
	v199 = v194
	v201 = v194
	goto L36
L27:
	;
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(2))), 0, 2))))
	if v159 == int32(0) {
		v267 = v142
		goto L22
	} else {
		goto L29
	}
L28:
	;
	v245 = v187
	goto L23
L29:
	;
	v162 = int32(8)
	v170 = (v136 - int32(1)) & (v147 + (v159<<(uint(v162)%32)|int32(base.Ui32(v159)>>(uint(v162)%32)))&int32(65535))
	if base.Ui32(v170) < base.Ui32(int32(112)) {
		v267 = v142
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(40))), 0, 2))))
	v174 = int32(8)
	if base.Ui32((v173<<(uint(v174)%32)|int32(base.Ui32(v173)>>(uint(v174)%32)))&int32(65535)) < base.Ui32(v170) {
		v267 = v142
		goto L22
	} else {
		goto L31
	}
L31:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(5))), 0, 1))))
	if v184&int32(48) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v187 = v149
	goto L34
L33:
	;
	v187 = v147
	goto L34
L34:
	;
	if v170 != int32(112) {
		v147 = v131 + v170
		v149 = v187
		goto L27
	} else {
		goto L35
	}
L35:
	;
	goto L28
L36:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199-int32(2))), 0, 2))))
	v212 = int32(8)
	v218 = (v211<<(uint(v212)%32) | int32(base.Ui32(v211)>>(uint(v212)%32))) & int32(65535)
	if base.Ui32(v218) < base.Ui32(int32(116)) {
		v267 = v194
		goto L22
	} else {
		goto L38
	}
L37:
	;
	v245 = v235
	goto L23
L38:
	;
	v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(40))), 0, 2))))
	v222 = int32(8)
	if base.Ui32((v221<<(uint(v222)%32)|int32(base.Ui32(v221)>>(uint(v222)%32)))&int32(65535)) < base.Ui32(v218) {
		v267 = v194
		goto L22
	} else {
		goto L39
	}
L39:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199-int32(6))), 0, 1))))
	if v232&int32(48) != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v235 = v201
	goto L42
L41:
	;
	v235 = v199
	goto L42
L42:
	;
	if v211 != int32(29696) {
		v199 = v131 + v218
		v201 = v235
		goto L36
	} else {
		goto L43
	}
L43:
	;
	goto L37
L44:
	;
	if int32(1)<<(uint(v270)%32)&int32(139269) == int32(0) {
		goto L16
	} else {
		goto L45
	}
L45:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 732, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 168, 4)))
	v281 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 42, 1))))
	v282 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 768, 4))) = v282
	if v282 <= v281 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v288 = int32(101)
	goto L48
L47:
	;
	v288 = int32(99)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 724, 4))) = v280 + v288
	v293 = F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t(m, v17+int32(720), v17)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L13
	} else {
		goto L49
	}
L49:
	;
	if v293 != 0 {
		goto L20
	} else {
		goto L50
	}
L50:
	;
	v584 = v6
	goto L9
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 768, 4))) = int32(0)
	v319 = v303
	v322 = v306
	goto L53
L52:
	;
	v439 = v396
	goto L10
L53:
	;
	v333 = v322 + int32(65535)
	if v333&v319&int32(65531) == int32(112) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+v296&int32(1)-int32(6))), 0, 1))))
	if v415&int32(48) != 0 {
		v303 = v396
		v306 = v398
		goto L51
	} else {
		goto L70
	}
L55:
	;
	v403 = v396 & v397
	switch v403&int32(65535) - int32(99) {
	case 0, 2:
		v319 = v396
		v322 = v398
		goto L53
	default:
		goto L68
	}
L56:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 732, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 168, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 12, 4)))
	if v341 == int32(-1) {
		v584 = v6
		goto L9
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v354 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 768, 4))) = v354
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319-int32(2))), 0, 2))))
	v359 = int32(8)
	v365 = (v358<<(uint(v359)%32) | int32(base.Ui32(v358)>>(uint(v359)%32))) & int32(65535)
	v369 = v319 & (v354 - v322)
	v370 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 42, 1))))
	if v370 < v354 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v347 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v17+int32(720), v17, int32(0))
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L13
	} else {
		goto L60
	}
L60:
	;
	if v347 != 0 {
		v584 = v6
		goto L9
	} else {
		goto L61
	}
L61:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 724, 4)))
	v396 = v353
	v397 = v350 + int32(65535)
	v398 = v350
	goto L55
L62:
	;
	if v358 == int32(0) {
		v584 = v6
		goto L9
	} else {
		goto L65
	}
L63:
	;
	v380 = v365
	v381 = int32(116)
	goto L64
L64:
	;
	if base.Ui32(v380) < base.Ui32(v381) {
		v584 = v6
		goto L9
	} else {
		goto L66
	}
L65:
	;
	v380 = (v322 - int32(1)) & (v319 + v365)
	v381 = int32(112)
	goto L64
L66:
	;
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(40))), 0, 2))))
	v386 = int32(8)
	if base.Ui32((v385<<(uint(v386)%32)|int32(base.Ui32(v385)>>(uint(v386)%32)))&int32(65535)) < base.Ui32(v380) {
		v584 = v6
		goto L9
	} else {
		goto L67
	}
L67:
	;
	v394 = v380 + v369
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 724, 4))) = v394
	v396 = v394
	v397 = v333
	v398 = v322
	goto L55
L68:
	;
	if v403&int32(65531) == int32(112) {
		v319 = v396
		v322 = v398
		goto L53
	} else {
		goto L69
	}
L69:
	;
	goto L54
L70:
	;
	goto L52
L71:
	;
	v584 = v6
	goto L9
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v467 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v439, l0, v17+int32(720), int32(base.Ui32(v459)>>(uint(int32(20))%32))&int32(1023), int32(1), v17+int32(828))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 6, 2))))
	v478 = v476 & int32(49152)
	if v478 == int32(32768) {
		v486 = int32(-1)
		goto L78
	} else {
		goto L79
	}
L75:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L3
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 4, 1))))
	switch v488 - int32(6) {
	case 0:
		goto L81
	default:
		v584 = v6
		goto L9
	case 3:
		goto L83
	case 4:
		goto L82
	}
L79:
	;
	if v478 == int32(49152) {
		v486 = int32(-2)
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v486 = v476 & int32(16383)
	goto L78
L81:
	;
	if base.Ui32(v486-int32(9)) < base.Ui32(int32(-8)) {
		v584 = v6
		goto L9
	} else {
		goto L92
	}
L82:
	;
	if v486 != int32(8) {
		v584 = v6
		goto L9
	} else {
		goto L88
	}
L83:
	;
	if v486 != int32(4) {
		v584 = v6
		goto L9
	} else {
		goto L84
	}
L84:
	;
	v493 = float32(0)
	v494 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	if base.F32_le(v494, v493) != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v497 = v493
	goto L87
L86:
	;
	v497 = v494
	goto L87
L87:
	;
	v584 = base.I64_trunc_sat_f32_u(v497)
	goto L9
L88:
	;
	v501 = float64(0)
	v502 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 8)))
	if base.F64_le(v502, v501) != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v505 = v501
	goto L91
L90:
	;
	v505 = v502
	goto L91
L91:
	;
	v584 = base.I64_trunc_sat_f64_u(v505)
	goto L9
L92:
	;
	v511 = int64(0)
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
	if int32(0) <= base.I32_extend8_s(v514) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v574 = int64(0)
	if v574 < v573 {
		goto L110
	} else {
		goto L111
	}
L94:
	;
	v518 = int64(-256)
	goto L96
L95:
	;
	v518 = v511
	goto L96
L96:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	v521 = v519 & int32(512)
	if v521 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v522 = v511
	goto L99
L98:
	;
	v522 = v518
	goto L99
L99:
	;
	if v521 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v525 = v514
	goto L102
L101:
	;
	v525 = v514 ^ int32(128)
	goto L102
L102:
	;
	v529 = v522 | base.I64_extend_i32_u(v525)&int64(255)
	if base.Ui32(v486) < base.Ui32(int32(2)) {
		v573 = v529
		goto L93
	} else {
		goto L103
	}
L103:
	;
	v532 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 1, 1))))
	v535 = v532 | v529<<(uint(int64(8))%64)
	if v486 == int32(2) {
		v573 = v535
		goto L93
	} else {
		goto L104
	}
L104:
	;
	v538 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 2, 1))))
	v541 = v538 | v535<<(uint(int64(8))%64)
	if v486 == int32(3) {
		v573 = v541
		goto L93
	} else {
		goto L105
	}
L105:
	;
	v544 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 3, 1))))
	v547 = v544 | v541<<(uint(int64(8))%64)
	if v486 == int32(4) {
		v573 = v547
		goto L93
	} else {
		goto L106
	}
L106:
	;
	v550 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 1))))
	v553 = v550 | v547<<(uint(int64(8))%64)
	if v486 == int32(5) {
		v573 = v553
		goto L93
	} else {
		goto L107
	}
L107:
	;
	v556 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 5, 1))))
	v559 = v556 | v553<<(uint(int64(8))%64)
	if v486 == int32(6) {
		v573 = v559
		goto L93
	} else {
		goto L108
	}
L108:
	;
	v562 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 6, 1))))
	v565 = v562 | v559<<(uint(int64(8))%64)
	if v486 == int32(7) {
		v573 = v565
		goto L93
	} else {
		goto L109
	}
L109:
	;
	v568 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 7, 1))))
	v573 = v568 | v565<<(uint(int64(8))%64)
	goto L93
L110:
	;
	v577 = v573
	goto L112
L111:
	;
	v577 = v574
	goto L112
L112:
	;
	if v521 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v578 = v573
	goto L115
L114:
	;
	v578 = v577
	goto L115
L115:
	;
	v584 = v578
	goto L9
L116:
	;
	goto L2
L117:
	;
	return int64(0)
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L119:
	;
	m.G0 = v17 + int32(832)
	return v584
}
func F__Z22sel_arg_range_seq_initPvjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1124, 4))) = v5
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))) = uint8(v7)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1120, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v5
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v15
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4))) = v5
	return l0
}
