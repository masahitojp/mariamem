package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19binlog_chunk_reader7releaseEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v63 int32
	_ = v63
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v5 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
		v8 = F___pthread_mutex_lock(m, v7)
		mBase = m.M
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		if v9 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824623), int32(8704502), int32(277))
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v13 = v9 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v13
			if v13 != 0 {
			} else {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5, 1))))
				if v15 == int32(0) {
					v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 7, 1))))
					if v18 != int32(1) {
					} else {
						v22 = v7 + int32(28)
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						if v24 == int32(0) {
							v28 = F___private_cond_signal(m, v22, int32(-1))
							mBase = m.M
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
							if v29 != 0 {
								v31 = v7 + int32(36)
								for {
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
									v38 = base.AtomicRmwCmpxchg32(m, v31, int32(0), v34, v34+int32(1))
									if v34 != v38 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v31, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					}
				} else {
					v22 = v7 + int32(28)
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					if v24 == int32(0) {
						v28 = F___private_cond_signal(m, v22, int32(-1))
						mBase = m.M
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
						if v29 != 0 {
							v31 = v7 + int32(36)
							for {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
								v38 = base.AtomicRmwCmpxchg32(m, v31, int32(0), v34, v34+int32(1))
								if v34 != v38 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v31, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				}
			}
			v48 = F___pthread_mutex_unlock(m, v7)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
			return
		}
	} else {
		if l1 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
		}
		return
	}
}
func F__ZN19binlog_chunk_reader9read_dataEPhib(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v92 int64
	_ = v92
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v142 int64
	_ = v142
	var v154 int32
	_ = v154
	var v158 int64
	_ = v158
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int64
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int64
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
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
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int64
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v335 int64
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v375 int32
	_ = v375
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(160)
	m.G0 = v16
	if l2 == v5 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824623), int32(8704502), int32(277))
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L11
	} else {
		goto L98
	}
L2:
	;
	m.G0 = v16 + int32(160)
	return v358
L3:
	;
	v358 = v5
	goto L2
L4:
	;
	goto L5
L5:
	;
	v21 = l1
	v22 = l2
	v29 = v5
	goto L6
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v358 = v344
	goto L2
L8:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v61 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	v34 = F__ZN19binlog_chunk_reader18fetch_current_pageEv(m, l0)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v40 = int32(0)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))))
	if v41 != int32(1) {
		v358 = v40
		goto L2
	} else {
		goto L13
	}
L11:
	;
	return int32(0)
L12:
	;
	switch v34 + int32(1) {
	case 0:
		v358 = v34
		goto L2
	case 1:
		goto L10
	default:
		goto L8
	}
L13:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	if base.Ui64(v45) < base.Ui64(v44) {
		v358 = v40
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(144))), 0, 4))) = int32(8661181)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 8))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 8))) = v47
	F__Z15sql_print_errorPKcz(m, int32(8512714), v16+int32(128))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v358 = int32(-1)
	goto L2
L16:
	;
	if v344 <= int32(0) {
		goto L91
	} else {
		goto L92
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v259 + int32(1)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v266 != 0 {
		goto L68
	} else {
		goto L69
	}
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(0)
	v233 = v224 + v225 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v233
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if v235&int32(64) != 0 {
		goto L63
	} else {
		goto L64
	}
L19:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v221 = v212
	v222 = v213
	v224 = v215
	v225 = v220
	v226 = v217
	goto L18
L20:
	;
	v194 = v189 - v193
	if base.Ui32(v194) < base.Ui32(v22) {
		goto L54
	} else {
		goto L55
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v104)
	v181 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 2))) = uint16(v181)
	v183 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v183
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v185
	v189 = v87
	v193 = v183
	goto L20
L22:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	if base.Ui64(v64) <= base.Ui64(base.I64_extend_i32_u(v65+v66<<(uint(v68)%32))) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 1))))
	if v173 != int32(1) {
		v189 = v61
		v193 = v172
		goto L20
	} else {
		goto L51
	}
L25:
	;
	v358 = v29
	goto L2
L26:
	;
	goto L27
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	if base.Ui32(v74-int32(7)) <= base.Ui32(v65) {
		v253 = v21
		v254 = v22
		v258 = v29
		v259 = v66
		goto L17
	} else {
		goto L28
	}
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v79 = v78 + v65
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v80 == int32(255) {
		v253 = v21
		v254 = v22
		v258 = v29
		v259 = v66
		goto L17
	} else {
		goto L29
	}
L29:
	;
	if v80 == int32(0) {
		v358 = v80
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(1))), 0, 2))))
	if base.Ui32(v74-v65) < base.Ui32(v87+int32(7)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16))), 0, 4))) = int32(8590283)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v92
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = base.I64_extend_i32_u(v66)
	F__Z15sql_print_errorPKcz(m, int32(8512714), v16)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L11
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v104 = base.I32_extend8_s(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v87
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))))
	if v106 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v358 = int32(-1)
	goto L2
L35:
	;
	if int32(0) <= v104 {
		goto L21
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if (v131^v104)&int32(63) != 0 {
		goto L44
	} else {
		goto L45
	}
L38:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 1))))
	if v111 != 0 {
		goto L21
	} else {
		goto L39
	}
L39:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
	if v112 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v115 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 1))) = uint8(v115)
	v221 = v21
	v222 = v22
	v224 = v87
	v225 = v65
	v226 = v29
	goto L18
L41:
	;
	goto L42
L42:
	;
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(112))), 0, 4))) = int32(8579786)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 8))) = v117
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8))) = base.I64_extend_i32_u(v66)
	F__Z15sql_print_errorPKcz(m, int32(8512714), v16+int32(96))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L11
	} else {
		goto L43
	}
L43:
	;
	v358 = int32(-1)
	goto L2
L44:
	;
	if int64(1)<<(uint(base.I64_extend_i32_u(v104))%64)&int64(20) != int64(0) {
		v221 = v21
		v222 = v22
		v224 = v87
		v225 = v65
		v226 = v29
		goto L18
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v104 < int32(0) {
		goto L21
	} else {
		goto L49
	}
L47:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(80))), 0, 4))) = int32(8579831)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8))) = v142
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = base.I64_extend_i32_u(v66)
	F__Z15sql_print_errorPKcz(m, int32(8512714), v16-int32(-64))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L11
	} else {
		goto L48
	}
L48:
	;
	v358 = int32(-1)
	goto L2
L49:
	;
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(48))), 0, 4))) = int32(8579831)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8))) = v158
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = base.I64_extend_i32_u(v66)
	F__Z15sql_print_errorPKcz(m, int32(8512714), v16+int32(32))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L11
	} else {
		goto L50
	}
L50:
	;
	v358 = int32(-1)
	goto L2
L51:
	;
	if v172 != 0 {
		v212 = v21
		v213 = v22
		v215 = v61
		v217 = v29
		goto L19
	} else {
		goto L52
	}
L52:
	;
	v176 = int32(0)
	v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if v176 <= v177 {
		v189 = v61
		v193 = v176
		goto L20
	} else {
		goto L53
	}
L53:
	;
	v212 = v21
	v213 = v22
	v215 = v61
	v217 = v29
	goto L19
L54:
	;
	v196 = v194
	goto L56
L55:
	;
	v196 = v22
	goto L56
L56:
	;
	if v196 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	base.MemoryCopy(m, v21, v197+v198+v193+int32(3), v196)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v205 = v204 + v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v205
	v207 = v196 + v29
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v205) < base.Ui32(v208) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v358 = v207
	goto L2
L61:
	;
	goto L62
L62:
	;
	v212 = v21 + v196
	v213 = v22 - v196
	v215 = v208
	v217 = v207
	goto L19
L63:
	;
	v238 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 2))) = uint16(v238)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	if base.Ui32(v233) < base.Ui32(v241-int32(7)) {
		v339 = v221
		v340 = v222
		v344 = v226
		goto L16
	} else {
		goto L66
	}
L66:
	;
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	if base.Ui64(v245) <= base.Ui64(base.I64_extend_i32_u(v246<<(uint(v248)%32)+v233)) {
		v339 = v221
		v340 = v222
		v344 = v226
		goto L16
	} else {
		goto L67
	}
L67:
	;
	v253 = v221
	v254 = v222
	v258 = v226
	v259 = v246
	goto L17
L68:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	v269 = F___pthread_mutex_lock(m, v268)
	mBase = m.M
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	if v270 == int32(0) {
		goto L1
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v314 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v314
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v316 < v314 {
		v339 = v253
		v340 = v254
		v344 = v258
		goto L16
	} else {
		goto L88
	}
L71:
	;
	v274 = v270 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = v274
	if v274 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v309 = F___pthread_mutex_unlock(m, v268)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
	goto L70
L73:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 5, 1))))
	if v276 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 7, 1))))
	if v279 != int32(1) {
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v283 = v268 + int32(28)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	if v285 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L76
L78:
	;
	goto L72
L79:
	;
	v289 = F___private_cond_signal(m, v283, int32(-1))
	mBase = m.M
	goto L78
L80:
	;
	goto L81
L81:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
	if v290 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v292 = v268 + int32(36)
	goto L85
L83:
	;
	goto L84
L84:
	;
	goto L78
L85:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v299 = base.AtomicRmwCmpxchg32(m, v292, int32(0), v295, v295+int32(1))
	if v295 != v299 {
		goto L85
	} else {
		goto L87
	}
L86:
	;
	F___wasilibc_futex_wake_wasix(m, v292, int32(2147483647))
	mBase = m.M
	goto L84
L87:
	;
	goto L86
L88:
	;
	v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	if base.Ui64(base.I64_extend_i32_u(v320<<(uint(v322)%32))) < base.Ui64(v319) {
		v339 = v253
		v340 = v254
		v344 = v258
		goto L16
	} else {
		goto L89
	}
L89:
	;
	v327 = F_my_close(m, v316, int32(0))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L11
	} else {
		goto L90
	}
L90:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1)
	v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v335 + int64(1)
	v339 = v253
	v340 = v254
	v344 = v258
	goto L16
L91:
	;
	if v340 != 0 {
		v21 = v339
		v22 = v340
		v29 = v344
		goto L6
	} else {
		goto L97
	}
L92:
	;
	if l3 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v358 = v344
	goto L2
L94:
	;
	goto L95
L95:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))))
	if v351 == int32(1) {
		goto L91
	} else {
		goto L96
	}
L96:
	;
	v358 = v344
	goto L2
L97:
	;
	goto L7
L98:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN19binlog_chunk_readerC2EPNSt3__26atomicIyEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int64
	_ = v5
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v10 int32
	_ = v10
	var v23 int32
	_ = v23
	v3 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v3
	v5 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v5
	v7, v7__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(16), v7, v7__h)
	v10 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))) = uint8(v10)
	v23 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 2))) = uint16(v23)
	return l0
}
