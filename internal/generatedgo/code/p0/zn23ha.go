package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN23ha_innobase_inplace_ctx11log_failureEP18Alter_inplace_infoP5TABLE7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int32(40)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v13)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1504, 4)))
	switch l3 {
	case 0:
		v84 = v5
		m.G0 = v10 + int32(32)
		return v84
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 36, 4)))
		F__Z15my_error_innodb7dberr_tPKcm(m, l3, v76, v77&int32(16383))
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
			return int32(0)
		} else {
			v84 = int32(1)
			m.G0 = v10 + int32(32)
			return v84
		}
	case 17:
		if v19 != int32(-1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v28 = v24 + v19*int32(120)
		} else {
			v28 = v5
		}
		F__Z18print_keydup_errorP5TABLEP6st_keym(m, l2, v28)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			v84 = int32(1)
			m.G0 = v10 + int32(32)
			return v84
		}
	default:
		switch l3 - int32(52) {
		case 0:
			if v19 == int32(-1) {
				v67 = int32(8721105)
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				if v56 == int32(0) {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 92, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
					v67 = v61
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v19*int32(120))), 56, 4)))
					v67 = v66
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v67
			F_my_error(m, int32(1712), int32(0), v10+int32(16))
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				return int32(0)
			} else {
				v84 = int32(1)
				m.G0 = v10 + int32(32)
				return v84
			}
		default:
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 36, 4)))
			F__Z15my_error_innodb7dberr_tPKcm(m, l3, v76, v77&int32(16383))
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
				return int32(0)
			} else {
				v84 = int32(1)
				m.G0 = v10 + int32(32)
				return v84
			}
		case 4:
			if v19 == int32(-1) {
				v47 = int32(8721105)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				if v36 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 92, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
					v47 = v41
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v19*int32(120))), 56, 4)))
					v47 = v46
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v47
			F_my_error(m, int32(1799), int32(0), v10)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v84 = int32(1)
				m.G0 = v10 + int32(32)
				return v84
			}
		}
	}
}
func F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v156 int32
	_ = v156
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int64
	_ = v174
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v233 int64
	_ = v233
	var v235 int64
	_ = v235
	var v243 int64
	_ = v243
	var v251 int64
	_ = v251
	var v253 int32
	_ = v253
	var v258 int64
	_ = v258
	var v262 int64
	_ = v262
	var v267 int32
	_ = v267
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v275 int64
	_ = v275
	var v276 int32
	_ = v276
	var v278 int64
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v294 int64
	_ = v294
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int64
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4)))
	if v18 != 0 {
		v406 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v406
L2:
	;
	v20 = l0 + int32(40)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 34, 1))))
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v74 != 0 {
		v406 = v4
		goto L1
	} else {
		goto L16
	}
L4:
	;
	v74 = int32(1)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v29 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	if v29 != int64(-1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v34 = v29
	goto L10
L8:
	;
	v68 = int32(0)
	goto L9
L9:
	;
	v74 = v68
	goto L3
L10:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if base.Ui64(v37+int64(1)) < base.Ui64(v34) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v68 = base.B2i32(base.Ui64(base.I64_extend_i32_u(v55|v56<<(uint(v58)%32))) < base.Ui64(v50))
	goto L9
L12:
	;
	v74 = int32(1)
	goto L3
L13:
	;
	goto L14
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 76, 4)))
	v44 = int32(3)
	v49 = int32(0)
	v50 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v42+base.I32_wrap_i64(v37)&v44<<(uint(v44)%32), int32(0), 8)))))
	v53 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	if v53 != v34 {
		v34 = v53
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v76 = F___pthread_mutex_lock(m, int32(27589428))
	mBase = m.M
	v84 = int64(0)
	v89 = v4
	goto L17
L17:
	;
	v92 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4)))
	if v94 == v96 {
		v243 = v84
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v251 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v253 = int32(3)
	v258 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v251)&v253<<(uint(v253)%32), int32(27589536), 8)))))
	if v258 != int64(0) {
		v273 = v251
		v275 = v258
		goto L52
	} else {
		goto L53
	}
L20:
	;
	v101 = v96 & int32(1023) * int32(24)
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 27589800, 8)))
	if base.Ui64(v102) <= base.Ui64(v92) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v105 = v101 + int32(27589800)
	v107 = v96 + int32(1)
	if v94 == v107 {
		v133 = v94
		v141 = v105
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v212 = v94
	goto L23
L23:
	;
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v212-int32(1))&int32(1023)*int32(24)+int32(27589800))), 0, 8)))
	if base.Ui64(v92) < base.Ui64(v233) {
		goto L49
	} else {
		goto L50
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4))) = v133
	v150 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 8)))
	if base.Ui64(v150) <= base.Ui64(v151+int64(1)) {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	v112 = v107
	v117 = v105
	goto L26
L26:
	;
	v125 = v112 & int32(1023) * int32(24)
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 27589800, 8)))
	if base.Ui64(v92) < base.Ui64(v126) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v133 = v94
	v141 = v129
	goto L24
L28:
	;
	v133 = v112
	v141 = v117
	goto L24
L29:
	;
	goto L30
L30:
	;
	v129 = v125 + int32(27589800)
	v131 = v112 + int32(1)
	if v94 != v131 {
		v112 = v131
		v117 = v129
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v156 = int32(3)
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v151)&v156<<(uint(v156)%32), int32(27589536), 8))), uint64(v160))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 8)))
	v164 = v163
	goto L34
L33:
	;
	v164 = v151
	goto L34
L34:
	;
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8)))
	if v164 != v166 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v169 = int32(3)
	v172 = base.I32_wrap_i64(v166) & v169 << (uint(v169) % 32)
	v174 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v172, int32(27589568), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v172, int32(27589536), 8))), uint64(v174))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v178
	goto L37
L36:
	;
	goto L37
L37:
	;
	v181 = int32(27589456)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 0, 4)))
	if v183 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4)))
	if v208 == v210 {
		v243 = v84
		goto L19
	} else {
		goto L48
	}
L39:
	;
	v187 = F___private_cond_signal(m, v181, int32(-1))
	mBase = m.M
	goto L38
L40:
	;
	goto L41
L41:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 12, 4)))
	if v188 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v190 = int32(27589464)
	goto L45
L43:
	;
	goto L44
L44:
	;
	goto L38
L45:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589464, 0, 4)))
	v197 = base.AtomicRmwCmpxchg32(m, v190, int32(0), v193, v193+int32(1))
	if v193 != v197 {
		goto L45
	} else {
		goto L47
	}
L46:
	;
	F___wasilibc_futex_wake_wasix(m, v190, int32(2147483647))
	mBase = m.M
	goto L44
L47:
	;
	goto L46
L48:
	;
	v212 = v208
	goto L23
L49:
	;
	v235 = v233
	goto L51
L50:
	;
	v235 = v84
	goto L51
L51:
	;
	v243 = v235
	goto L19
L52:
	;
	v276 = int32(0)
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if base.Ui64(v278) < base.Ui64(v273) {
		v290 = int32(1)
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if v262+int64(1) != v251 {
		v273 = v251
		v275 = int64(0)
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v267 = int32(3)
	v272 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v262)&v267<<(uint(v267)%32), int32(27589536), 8)))))
	v273 = v262
	v275 = v272
	goto L52
L55:
	;
	v402 = F___pthread_cond_timedwait(m, int32(27589456), int32(27589428), int32(0))
	mBase = m.M
	goto L102
L56:
	;
	if v243 != int64(0) {
		goto L81
	} else {
		goto L82
	}
L57:
	;
	if v290 != 0 {
		v351 = v276
		v352 = v89
		goto L56
	} else {
		goto L60
	}
L58:
	;
	if base.Ui64(v273) < base.Ui64(v278) {
		v290 = int32(0)
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v290 = base.B2i32(base.Ui64(base.I64_extend_i32_u(v282|v283<<(uint(v285)%32))) < base.Ui64(v275))
	goto L57
L60:
	;
	if v243 == int64(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	if l1 != 0 {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8)))
	if v294 != int64(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8))) = v243
	v300 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	F__Z15log_write_up_toybPK19completion_callback(m, v243, int32(1), int32(0))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	return int32(0)
L65:
	;
	v308 = F___pthread_mutex_lock(m, int32(27589428))
	mBase = m.M
	v309 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8))) = v309
	v84 = v309
	goto L17
L66:
	;
	v313 = F_thd_kill_level(m, l1)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L64
	} else {
		goto L69
	}
L67:
	;
	v341 = v89
	goto L68
L68:
	;
	if l2 == int32(0) {
		goto L55
	} else {
		goto L79
	}
L69:
	;
	if v313 != 0 {
		v351 = v276
		v352 = v89
		goto L56
	} else {
		goto L70
	}
L70:
	;
	if v89 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if l1 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v341 = int32(1)
	goto L68
L74:
	;
	v321 = m.G1
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(372))), 0, 4)))
	goto L77
L75:
	;
	v325 = l1
	goto L76
L76:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 16, 4)))
	m.T0[v333].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v325, int32(27589456), int32(27589428), int32(18549712), v16+int32(4), int32(8800898), int32(8704550), int32(3779))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L64
	} else {
		goto L78
	}
L77:
	;
	v325 = v324
	goto L76
L78:
	;
	goto L73
L79:
	;
	v346 = F___pthread_cond_timedwait(m, int32(27589456), int32(27589428), l2)
	mBase = m.M
	if v346 != int32(73) {
		v84 = v243
		v89 = v341
		goto L17
	} else {
		goto L80
	}
L80:
	;
	v351 = int32(1)
	v352 = v341
	goto L56
L81:
	;
	v355 = int32(27589456)
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 0, 4)))
	if v357 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	goto L83
L83:
	;
	if v352 != 0 {
		goto L94
	} else {
		goto L95
	}
L84:
	;
	goto L83
L85:
	;
	v361 = F___private_cond_signal(m, v355, int32(1))
	mBase = m.M
	goto L84
L86:
	;
	goto L87
L87:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589456, 12, 4)))
	if v362 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v364 = int32(27589464)
	goto L91
L89:
	;
	goto L90
L90:
	;
	goto L84
L91:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589464, 0, 4)))
	v371 = base.AtomicRmwCmpxchg32(m, v364, int32(0), v367, v367+int32(1))
	if v367 != v371 {
		goto L91
	} else {
		goto L93
	}
L92:
	;
	F___wasilibc_futex_wake_wasix(m, v364, int32(1))
	mBase = m.M
	goto L90
L93:
	;
	goto L92
L94:
	;
	if l1 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v398 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	v406 = v351
	goto L1
L97:
	;
	v385 = m.G1
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(372))), 0, 4)))
	goto L100
L98:
	;
	v389 = l1
	goto L99
L99:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 20, 4)))
	m.T0[v394].(func(*base.Module, int32, int32, int32, int32, int32))(m, v389, v16+int32(4), int32(8800898), int32(8704550), int32(3808))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L64
	} else {
		goto L101
	}
L100:
	;
	v389 = v388
	goto L99
L101:
	;
	v406 = v351
	goto L1
L102:
	;
	v84 = v243
	v89 = v341
	goto L17
}
