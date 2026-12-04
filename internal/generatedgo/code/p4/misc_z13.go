package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v222 int32
	_ = v222
	var v233 int32
	_ = v233
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v301 int64
	_ = v301
	var v304 int64
	_ = v304
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v316 int64
	_ = v316
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v365 int32
	_ = v365
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744977, 0, 1))))
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 708, 4)))
	if v18 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	goto L10
L4:
	;
	v22 = F__Znwm(m, int32(12))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v33 = v18
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l1
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v36
	F__ZN9range_set9add_rangeE7range_t(m, v33, v14)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L7
	} else {
		goto L9
	}
L7:
	;
	return
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 708, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 704, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v22 + int32(4)
	v33 = v22
	goto L6
L9:
	;
	goto L3
L10:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(372))), 0, 4)))
	goto L13
L11:
	;
	if v44 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v66 = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v75 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v76 = base.I32_rem_u_s(v69*int32(1048577)+l1, v75)
	v77 = int32(2)
	v81 = base.I32_div_u_s(v76, int32(15))
	v86 = v68 + v76<<(uint(v77)%32) + v81<<(uint(v77)%32) + int32(4)
	v88 = v86 & int32(-64)
	v92 = v66
	goto L19
L15:
	;
	v50 = F__Z10thd_to_trxPK3THD(m, v44)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	if v50 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1472, 4))) = v54 + int32(1)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1468, 4)))
	if v58 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v61 + int64(1)
	goto L14
L19:
	;
	v102 = int32(0)
	v103 = base.AtomicRmwCmpxchg32(m, v88, v102, v92, v92+int32(1))
	v104 = base.B2i32(v103 == v92)
	if v104 == v102 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v103 == v92 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	if base.Ui32(v103) < base.Ui32(int32(1073741824)) {
		v92 = v103
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	goto L23
L25:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v222 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L26:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	if v111 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v119 = v111
	goto L30
L28:
	;
	goto L29
L29:
	;
	goto L43
L30:
	;
	v124 = v119 - int32(1)
	v129 = int32(-200)
	goto L32
L31:
	;
	goto L29
L32:
	;
	v138 = v129 + int32(10)
	if v138 != 0 {
		v129 = v138
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v143 = int32(0)
	goto L35
L34:
	;
	goto L33
L35:
	;
	v153 = int32(0)
	v154 = base.AtomicRmwCmpxchg32(m, v88, v153, v143, v143+int32(1))
	v155 = base.B2i32(v154 == v143)
	if v155 == v153 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v154 == v143 {
		goto L25
	} else {
		goto L41
	}
L37:
	;
	if base.Ui32(v154) < base.Ui32(int32(1073741824)) {
		v143 = v154
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	goto L39
L41:
	;
	if v124 != 0 {
		v119 = v124
		goto L30
	} else {
		goto L42
	}
L42:
	;
	goto L31
L43:
	;
	goto L45
L44:
	;
	goto L25
L45:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L46
L46:
	;
	v191 = int32(0)
	goto L48
L48:
	;
	v201 = int32(0)
	v202 = base.AtomicRmwCmpxchg32(m, v88, v201, v191, v191+int32(1))
	v203 = base.B2i32(v202 == v191)
	if v203 == v201 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v203 == int32(0) {
		goto L43
	} else {
		goto L54
	}
L50:
	;
	if base.Ui32(v202) < base.Ui32(int32(1073741824)) {
		v191 = v202
		goto L48
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	goto L49
L53:
	;
	goto L52
L54:
	;
	goto L44
L55:
	;
	m.G0 = v14 + int32(16)
	return
L56:
	;
	v365 = base.AtomicRmwSub32(m, v88, int32(0), int32(1))
	goto L55
L57:
	;
	v233 = v222
	goto L58
L58:
	;
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 8)))
	if base.I64_extend_i32_u(l1)|base.I64_extend_i32_u(v69)<<(uint(int64(32))%64) != v241 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 168, 4)))
	if v244 == int32(0) {
		goto L56
	} else {
		goto L64
	}
L60:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4)))
	if v243 != 0 {
		v233 = v243
		goto L58
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	goto L56
L64:
	;
	v247 = int32(1)
	v249 = base.AtomicRmwAdd32(m, v233, int32(180), v247)
	v252 = base.AtomicRmwSub32(m, v88, int32(0), v247)
	if base.Ui32(v249) <= base.Ui32(int32(1073741823)) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v257 = base.AtomicRmwSub32(m, v233, int32(180), int32(1))
	goto L55
L66:
	;
	goto L67
L67:
	;
	v258 = m.G1
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258+int32(4))), 0, 4)))
	goto L69
L68:
	;
	v289 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v233, int32(216), 4)))))
	if v289 != 0 {
		goto L81
	} else {
		goto L82
	}
L69:
	;
	v263 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v233, int32(164), 4)))))
	if v261 == v263 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 160, 4))) = v265 + int32(1)
	goto L68
L71:
	;
	goto L72
L72:
	;
	v270 = v233 + int32(32)
	v271 = int32(0)
	v274 = base.AtomicRmwCmpxchg32(m, v270, v271, v271, int32(3))
	if v274 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v270)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L7
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v279 = base.AtomicRmwOr32(m, v233, int32(156), int32(-2147483648))
	if v279 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L75
L77:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v270, v279)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L7
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v233, int32(164), 4))), uint32(v261))
	goto L68
L80:
	;
	goto L79
L81:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v233, int32(0))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L7
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v293 = int32(180)
	v294 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v233, int32(180), 4)))))
	v300 = base.AtomicRmwSub32(m, v233, v293, v294&int32(-536870912)-int32(3))
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v301) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L83
L85:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if base.Ui32(v331) <= base.Ui32(v330) {
		goto L93
	} else {
		goto L94
	}
L86:
	;
	v304 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v233, int32(16), 8))), uint64(v304))
	v328 = int32(2)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v310 = v308 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v310)
	v312 = int32(18)
	if v308&int32(8) != 0 {
		v328 = v312
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v316 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v233, int32(16), 8)))))
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v316) < base.Ui64(int64(2)) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v324 = int32(8)
	goto L92
L91:
	;
	v324 = int32(0)
	goto L92
L92:
	;
	v325 = v317&int32(247) | v324
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v325)
	v328 = v312
	goto L85
L93:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l2+int32(20), l2+int32(32), int32(8))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L7
	} else {
		goto L96
	}
L94:
	;
	v341 = v330
	goto L95
L95:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v345 = v342 + v341<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 4, 4))) = v328
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4))) = v233
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v348 + int32(1)
	goto L55
L96:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v341 = v340
	goto L95
}
func F__Z13fts0blex_initPPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	if l0 == int32(0) {
		v4 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(28)
		return
	} else {
		v8 = F___wrap_malloc(m, int32(92))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8
			if v8 == int32(0) {
				v13 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(48)
				return
			} else {
				base.MemoryFill(m, v8, int32(0), int32(92))
				return
			}
		}
	}
}
func F__Z13item_cmp_type11Item_resultS_(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	if l0 == l1 {
		return l0
	} else {
		v6 = int32(3)
		if l0 == v6 {
			v26 = v6
		} else {
			if l1 == int32(3) {
				v26 = v6
			} else {
				v11 = int32(5)
				if l0 == v11 {
					v26 = v11
				} else {
					if l1 == int32(5) {
						v26 = v11
					} else {
						switch l0 - int32(2) {
						case 0, 2:
							if (l1-int32(2))&int32(-3) != 0 {
								v25 = int32(1)
							} else {
								v25 = int32(4)
							}
							v26 = v25
						default:
							v26 = int32(1)
						}
					}
				}
			}
		}
		return v26
	}
}
func F__Z13rr_sequentialP11READ_RECORD(m *base.Module, l0 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4)))
	v6 = F__ZN7handler11ha_rnd_nextEPh(m, v4, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			return int32(0)
		} else {
			v14 = F__ZL15rr_handle_errorP11READ_RECORDi(m, l0, v6)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				return v14
			}
		}
	}
}
func F__Z13rr_unlock_rowP13st_join_table(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 360, 4)))
	m.T0[v5].(func(*base.Module, int32))(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
