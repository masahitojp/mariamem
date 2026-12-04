package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	v3 = int32(0)
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v12 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if v12&int32(-1610612737) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v372
L2:
	;
	v18 = base.B2i32(v12 != int32(3))
	goto L4
L3:
	;
	v18 = v3
	goto L4
L4:
	;
	if v18 != 0 {
		v372 = v3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v20 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
	if v20 != 0 {
		v372 = v3
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v22 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 4)))))
	if v22 != 0 {
		v372 = v3
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v33 = int32(0)
	v34 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v35 = base.I32_rem_u_s(base.I32_wrap_i64(v10)+base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(32))%64)))*int32(1048577), v34)
	v36 = int32(2)
	v40 = base.I32_div_u_s(v35, int32(15))
	v45 = v24 + v35<<(uint(v36)%32) + v40<<(uint(v36)%32) + int32(4)
	v47 = v45 & int32(-64)
	v51 = base.AtomicRmwCmpxchg32(m, v47, v33, v33, int32(-2147483648))
	if v51 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v47)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v57 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v59 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if v59&int32(-1610612737) != 0 {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	return int32(0)
L12:
	;
	goto L10
L13:
	;
	v149 = int32(1)
	v150 = F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m, l0, v45, l1)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L11
	} else {
		goto L52
	}
L14:
	;
	v133 = F___wrap_calloc(m, int32(1), int32(200))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L11
	} else {
		goto L46
	}
L15:
	;
	v126 = int32(0)
	v127 = base.AtomicRmwSub32(m, v47, v126, int32(-2147483648))
	return v126
L16:
	;
	v65 = base.B2i32(v59 != int32(3))
	goto L18
L17:
	;
	v65 = int32(0)
	goto L18
L18:
	;
	if v65 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v67 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
	if v67 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v69 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 4)))))
	if v69 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	if base.Ui64(v57) <= base.Ui64(int64(2)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	switch base.I32_wrap_i64(v57) - int32(1) {
	case 0:
		goto L26
	case 1:
		goto L27
	default:
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if l1 != 0 {
		goto L15
	} else {
		goto L36
	}
L25:
	;
	if l1 != 0 {
		v147 = v3
		goto L13
	} else {
		goto L33
	}
L26:
	;
	v83 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v85 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	if v85 != int64(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v76 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v76) {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v79 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v79))
	v147 = v3
	goto L13
L29:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, l0)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L11
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v91 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L25
L32:
	;
	goto L31
L33:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v92 == int32(0) {
		v147 = v3
		goto L13
	} else {
		goto L34
	}
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v95 == int32(0) {
		v147 = v3
		goto L13
	} else {
		goto L35
	}
L35:
	;
	v99 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	goto L14
L36:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v100 == int32(0) {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v103 == int32(0) {
		goto L15
	} else {
		goto L38
	}
L38:
	;
	v107 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v109 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if v109&int32(-1610612737) != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v123 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L15
L40:
	;
	v115 = base.B2i32(v109 != int32(3))
	goto L42
L41:
	;
	v115 = int32(0)
	goto L42
L42:
	;
	if v115 != 0 {
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v117 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
	if v117 != 0 {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v119 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 4)))))
	if v119 == int32(0) {
		goto L14
	} else {
		goto L45
	}
L45:
	;
	goto L39
L46:
	;
	if v133 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v135 = F__ZN10buf_page_tC2ERKS_(m, v133, l0)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L11
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8708810), int32(8701809), int32(780))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L11
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 168, 4))) = int32(0)
	v141 = base.AtomicRmwAdd32(m, v135, int32(180), int32(1))
	v147 = v135
	goto L13
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	if v150 == int32(0) {
		v372 = v149
		goto L1
	} else {
		goto L53
	}
L53:
	;
	if v147 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v350 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
	if v350 != 0 {
		goto L106
	} else {
		goto L107
	}
L55:
	;
	v339 = base.AtomicRmwSub32(m, v47, int32(0), int32(-2147483648))
	goto L54
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = int32(0)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 192, 4)))
	v159 = v45
	goto L60
L57:
	;
	goto L58
L58:
	;
	if l1 != 0 {
		goto L54
	} else {
		goto L105
	}
L59:
	;
	if v156 != 0 {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v163 != 0 {
		v159 = v163 + int32(8)
		goto L60
	} else {
		goto L62
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v147
	goto L59
L62:
	;
	goto L61
L63:
	;
	F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m, l0, v147)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L11
	} else {
		goto L103
	}
L64:
	;
	v167 = int32(18742852)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 12, 4)))
	v171 = v147 + v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v156
	v173 = v156 + v170
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v174
	if v174 != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	goto L66
L66:
	;
	v296 = base.AtomicLoad32_16u(m, v147, int32(178))
	F__Z17buf_LRU_add_blockP10buf_page_tb(m, v147, int32(base.Ui32(v296&int32(32))>>(uint(int32(5))%32)))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L11
	} else {
		goto L102
	}
L67:
	;
	v190 = base.AtomicLoad32_16u(m, v147, int32(178))
	v192 = v190 & int32(7)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v192 != 0 {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v176)), 0, 4))) = v147
	goto L70
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = v147
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 8, 4)))
	if v156 == v180 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 8, 4))) = v147
	goto L73
L72:
	;
	goto L73
L73:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))) = v183 + int32(1)
	goto L67
L74:
	;
	v196 = int32(512) << (uint(v192) % 32)
	goto L76
L75:
	;
	v196 = v195
	goto L76
L76:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742092, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742092, 0, 4))) = v196 + v198
	v202 = base.AtomicLoad32_16u(m, v147, int32(178))
	if v202&int32(32) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	if base.Ui32(int32(513)) <= base.Ui32(v220) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v207 = int32(18742872)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4))) = v209 + int32(1)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 196, 4)))
	if v214 != v215 {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4))) = v147
	goto L77
L80:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
	if v224 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	if v220 != int32(512) {
		goto L63
	} else {
		goto L100
	}
L83:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	v228 = v226 - int32(25)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742140, 0, 4)))
	v233 = int32(base.Ui32(v230*v226) >> (uint(int32(10)) % 32))
	if base.Ui32(v228) < base.Ui32(v233) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L85
L85:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664686), int32(8701809), int32(451))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L11
	} else {
		goto L99
	}
L86:
	;
	v235 = v228
	goto L88
L87:
	;
	v235 = v233
	goto L88
L88:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	v241 = v239
	v244 = v224
	goto L90
L89:
	;
	goto L63
L90:
	;
	if base.Ui32(v241+int32(20)) < base.Ui32(v235) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8664695), int32(8701809), int32(480))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L11
	} else {
		goto L98
	}
L92:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4)))
	if v280 != 0 {
		v241 = v277
		v244 = v280
		goto L90
	} else {
		goto L97
	}
L93:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4))) = v253
	v255 = int32(18742872)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	v259 = v257 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4))) = v259
	v263 = base.AtomicRmwOr32_16u(m, v253, int32(178), int32(32))
	v277 = v259
	goto L92
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(v241) <= base.Ui32(v235+int32(20)) {
		goto L89
	} else {
		goto L96
	}
L96:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742868, 0, 4))) = v266
	v268 = int32(18742872)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4)))
	v272 = v270 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742872, 0, 4))) = v272
	v276 = base.AtomicRmwAnd32_16u(m, v244, int32(178), int32(-33))
	v277 = v272
	goto L92
L97:
	;
	goto L91
L98:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L100:
	;
	F__ZL16buf_LRU_old_initv(m)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L11
	} else {
		goto L101
	}
L101:
	;
	goto L63
L102:
	;
	goto L63
L103:
	;
	v315 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v316 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v316
	base.AtomicStore32_16(m, l0, int32(178), v316)
	F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m, v147+int32(32), v316)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L11
	} else {
		goto L104
	}
L104:
	;
	goto L55
L105:
	;
	goto L55
L106:
	;
	v352 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, l0, int32(0))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L11
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	if v147 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v357 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	goto L108
L110:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m, v147+int32(32))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L11
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L11
	} else {
		goto L114
	}
L113:
	;
	v364 = base.AtomicRmwSub32(m, v147, int32(180), int32(1))
	goto L112
L114:
	;
	v372 = v149
	goto L1
}
func F__Z17create_sort_indexP3THDP4JOINP13st_join_tableP8Filesort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int64
	_ = v195
	var v200 int32
	_ = v200
	var v202 int64
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	v5 = int32(0)
	if l3 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 740, 4)))
	v17 = v16
	goto L3
L2:
	;
	v17 = l3
	goto L3
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 472, 4))) = int32(0)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 796, 1))))
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if v18 == int32(0) {
		v155 = v5
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v23 = F__ZN13st_join_table12preread_initEv(m, l2)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v23 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	return int32(-1)
L9:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 568, 4)))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 35, 1))))
	if v161&int32(32) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 572, 4)))
	if v33 < int32(0) {
		v155 = v5
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v36 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v145 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v145)
	v155 = base.B2i32(v39 == int32(0))
	goto L9
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v39 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v72)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v72
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 584, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v78 != 0 {
		goto L30
	} else {
		goto L31
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = int32(0)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 572, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	if v43 == v45 {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 532, 4)))
	if v58 == int32(9) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 392, 4)))
	if base.Ui32(int32(63)) < base.Ui32(v48) {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 392, 4))) = int32(64)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 340, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v47, int32(8))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	goto L12
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v68
	if v68 != 0 {
		goto L12
	} else {
		goto L28
	}
L23:
	;
	v61 = F__Z13get_ft_selectP3THDP5TABLEj(m, l0, v19, v33)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L6
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 248, 8)))
	v66 = F__Z24get_quick_select_for_refP3THDP5TABLEP12st_table_refy(m, l0, v19, l2+int32(560), v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L27
	}
L26:
	;
	v68 = v61
	goto L22
L27:
	;
	v68 = v66
	goto L22
L28:
	;
	return int32(-1)
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v74
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 556, 4)))
	if v137 != int32(5) {
		v155 = v5
		goto L9
	} else {
		goto L45
	}
L30:
	;
	v84 = v77
	v85 = int32(1)
	v91 = v78
	goto L33
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v74
	v155 = v5
	goto L9
L33:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 588, 4)))
	v99 = v85
	goto L35
L34:
	;
	goto L32
L35:
	;
	v108 = v99 << (uint(int32(1)) % 32)
	if v99&v93 != 0 {
		v99 = v108
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v110 = F__ZN9store_key4copyEP3THD(m, v91, l0)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L6
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v110&int32(1) != 0 {
		goto L29
	} else {
		goto L39
	}
L39:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 600, 4)))
	if v114&v99 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 1))))
	if v117 != 0 {
		goto L29
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	if v120 != 0 {
		v84 = v84 + int32(4)
		v85 = v108
		v91 = v120
		goto L33
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	goto L34
L45:
	;
	return int32(-1)
L46:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 552, 4)))
	if v174 != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v167 = F__Z24get_schema_tables_resultP4JOIN23enum_schema_table_state(m, l1, int32(1))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L6
	} else {
		goto L48
	}
L48:
	;
	if v167 == int32(0) {
		goto L46
	} else {
		goto L49
	}
L49:
	;
	return int32(-1)
L50:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 320, 4)))
	v179 = m.T0[v178].(func(*base.Module, int32, int32) int32)(m, v175, int32(16))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L6
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = l1 + int32(192)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 440, 8)))
	v188 = F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy(m, l0, v19, v17, v185, l1, v187)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L6
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 744, 4))) = v188
	if v188 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 416, 8)))
	if v195&int64(32) == int64(0) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	if v155 != 0 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v200 = int32(224)
	goto L60
L59:
	;
	v200 = int32(240)
	goto L60
L60:
	;
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v200)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 8))) = v202
	goto L57
L61:
	;
	F__ZN10SQL_SELECT7cleanupEv(m, v18)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L6
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 392, 4)))
	if base.Ui32(v207) <= base.Ui32(int32(63)) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L63
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 392, 4))) = int32(64)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 340, 4)))
	v215 = m.T0[v214].(func(*base.Module, int32, int32) int32)(m, v206, int32(8))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L6
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 532, 4)))
	if v218 == int32(9) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L67
L69:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 272, 4)))
	m.T0[v222].(func(*base.Module, int32))(m, v217)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L6
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 404, 4)))
	switch v230 - int32(1) {
	case 0:
		goto L76
	case 1:
		goto L75
	default:
		goto L73
	}
L72:
	;
	v225 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 400, 4))) = v225
	return base.B2i32(v188 == v225)
L73:
	;
	return base.B2i32(v188 == int32(0))
L74:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v248)), 0, 4)))
	v251 = m.T0[v250].(func(*base.Module, int32) int32)(m, v217)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L6
	} else {
		goto L77
	}
L75:
	;
	v242 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 352, 4))) = v242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 404, 4))) = v242
	v247 = int32(644)
	goto L74
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 388, 4))) = int32(64)
	v235 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 404, 4))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 352, 4))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 332, 4))) = v235
	v247 = int32(636)
	goto L74
L77:
	;
	goto L73
}
func F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v168 int32
	_ = v168
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 1))))
	if v12 != 0 {
		v255 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v255
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2320, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 496, 4)))
	v16 = int32(131072)
	v17 = v15 & v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 496, 4))) = v15 | v16
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 1))))
	if v21&int32(4) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, v11, l0, l2)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v42 = v11
	goto L5
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2320, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 496, 4))) = v45&int32(-131073) | v17
	if v17 != 0 {
		v255 = v42
		goto L1
	} else {
		goto L11
	}
L6:
	;
	return int32(0)
L7:
	;
	if v28 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2320, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 496, 4))) = v34&int32(-131073) | v17
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v42 = v41
	goto L5
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v50 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v52 = v50
	goto L14
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v52 = v51
	goto L14
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
	goto L15
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v56 = F_alloc_root(m, v54, int32(172))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v56 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L6
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	return int32(0)
L21:
	;
	goto L22
L22:
	;
	v68 = int32(44)
	v73 = F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m, v56, l0, v53+v68, l2, l1+v68, l3, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L24
	}
L23:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v189 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L24:
	;
	v75 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 164, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 160, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = int32(16291872)
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 2))))
	if v82&int32(4) == v75 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	v90 = l1
	goto L28
L27:
	;
	if base.Ui32(v106) < base.Ui32(int32(2)) {
		goto L25
	} else {
		goto L54
	}
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 568, 4)))
	if v96 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4))) = int32(1)
	goto L25
L30:
	;
	goto L29
L31:
	;
	v102 = l1
	goto L34
L32:
	;
	goto L33
L33:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 604, 4)))
	if v152 != 0 {
		v90 = v152
		goto L28
	} else {
		goto L53
	}
L34:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 148, 4)))
	if v106 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4))) = v106
	if v106 != 0 {
		goto L27
	} else {
		goto L52
	}
L36:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 244, 4)))
	if v113 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 548, 4)))
	if v109 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4))) = v106
	goto L27
L39:
	;
	goto L35
L40:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v138 = v131 + int32(232)
	v139 = int32(0)
	goto L47
L41:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 180, 4)))
	if v116 == int32(0) {
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 481, 1))))
	if v124&int32(8) != 0 {
		goto L39
	} else {
		goto L46
	}
L44:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 481, 1))))
	if v119&int32(8) != 0 {
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v130 = v116 + int32(12)
	goto L40
L46:
	;
	v130 = v113 + int32(132)
	goto L40
L47:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	if v145 != 0 {
		v138 = v144
		v139 = v145
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v102 = v139
	goto L34
L49:
	;
	if v139 == int32(0) {
		goto L30
	} else {
		goto L50
	}
L50:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 600, 4)))
	if v149 != 0 {
		v138 = v149
		v139 = int32(0)
		goto L47
	} else {
		goto L51
	}
L51:
	;
	goto L48
L52:
	;
	goto L30
L53:
	;
	goto L30
L54:
	;
	v168 = v82 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 2))) = uint16(v168)
	goto L23
L55:
	;
	goto L58
L56:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 484, 4)))
	if v192 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 2))))
	v197 = v195 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 2))) = uint16(v197)
	goto L55
L58:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v201 = F_alloc_root(m, v199, int32(8))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v201 != 0 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L6
	} else {
		goto L62
	}
L61:
	;
	goto L59
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L63:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v209
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 684, 4)))
	if v212 == l1+int32(680) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 8, 4)))
	if v223 != v225 {
		v255 = v73
		goto L1
	} else {
		goto L69
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 684, 4))) = v201
	goto L68
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 4))) = v201
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 688, 4))) = v218 + int32(1)
	goto L65
L69:
	;
	goto L70
L70:
	;
	v228 = F_alloc_root(m, v223, int32(8))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v228 == int32(0) {
		v255 = v73
		goto L1
	} else {
		goto L75
	}
L72:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L6
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 692, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v238
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 4)))
	if v241 == l1+int32(692) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 4))) = v228
	goto L78
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 692, 4))) = v228
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = v247 + int32(1)
	v255 = v73
	goto L1
}
func F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v116 int64
	_ = v116
	var v122 int64
	_ = v122
	var v126 int64
	_ = v126
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v154 int64
	_ = v154
	var v157 int64
	_ = v157
	var v159 int64
	_ = v159
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v171 int32
	_ = v171
	var v184 int32
	_ = v184
	var v187 int64
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v381 int64
	_ = v381
	var v384 int64
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = int32(1)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	if v23 == base.B2i32(v24 != int32(0)) {
		v28 = v20
	} else {
		v28 = int32(-1)
	}
	switch l2 {
	case 0:
		v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v539 = v536 + v537*v28
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v539
		if base.Ui32(int32(9999)) < base.Ui32(v539) {
			if l4 == int32(0) {
				v688 = v20
				m.G0 = v18 + int32(16)
				return v688
			} else {
				v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if v652 == int32(2) {
					v655 = int32(8635969)
				} else {
					v655 = int32(8634795)
				}
				v671 = v655
				v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
				v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
				v676 = int32(1)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
				mBase = m.M
				v682 = m.ExcPending
				if v682 != 0 {
					return int32(0)
				} else {
					v688 = v676
					m.G0 = v18 + int32(16)
					return v688
				}
			}
		} else {
			v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v543 != int32(2) {
			} else {
				v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v546 != int32(29) {
				} else {
					if v539&int32(3) != 0 {
						v562 = int32(365)
					} else {
						v553 = base.I32_rem_u_s(v539, int32(100))
						if v553 != 0 {
							v562 = int32(366)
						} else {
							v558 = base.I32_rem_u_s(v539, int32(400))
							if v558 != 0 {
								v559 = int32(365)
							} else {
								v559 = int32(366)
							}
							if v539 != 0 {
								v561 = v559
							} else {
								v561 = int32(365)
							}
							v562 = v561
						}
					}
					if v562 == int32(366) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(28)
					}
				}
			}
			v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v634 = base.B2i32(v632 == int32(2))
			if l4 == int32(0) {
				v688 = v634
				m.G0 = v18 + int32(16)
				return v688
			} else {
				if v632 == int32(2) {
					v671 = int32(8635969)
					v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
					v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
					v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
					v676 = int32(1)
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
					mBase = m.M
					v682 = m.ExcPending
					if v682 != 0 {
						return int32(0)
					} else {
						v688 = v676
						m.G0 = v18 + int32(16)
						return v688
					}
				} else {
					v688 = v634
					m.G0 = v18 + int32(16)
					return v688
				}
			}
		}
	case 1, 2, 9:
		v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		v579 = v567 + (v568+v569*v28)*int32(12) + v575*v28 - int32(1)
		if base.Ui32(int32(119999)) < base.Ui32(v579) {
			if l4 == int32(0) {
				v688 = v20
				m.G0 = v18 + int32(16)
				return v688
			} else {
				v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if v652 == int32(2) {
					v655 = int32(8635969)
				} else {
					v655 = int32(8634795)
				}
				v671 = v655
				v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
				v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
				v676 = int32(1)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
				mBase = m.M
				v682 = m.ExcPending
				if v682 != 0 {
					return int32(0)
				} else {
					v688 = v676
					m.G0 = v18 + int32(16)
					return v688
				}
			}
		} else {
			v582 = int32(12)
			v583 = base.I32_div_u_s(v579, v582)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v583
			v587 = v579 - v583*v582
			v589 = v587 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v589
			v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 18550528, 1))))
			v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if base.Ui32(v592) <= base.Ui32(v591) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v591
				if v589 != int32(2) {
				} else {
					if v583&int32(3) != 0 {
						v610 = int32(365)
					} else {
						v601 = base.I32_rem_u_s(v583, int32(100))
						if v601 != 0 {
							v610 = int32(366)
						} else {
							v606 = base.I32_rem_u_s(v583, int32(400))
							if v606 != 0 {
								v607 = int32(365)
							} else {
								v607 = int32(366)
							}
							if v583 != 0 {
								v609 = v607
							} else {
								v609 = int32(365)
							}
							v610 = v609
						}
					}
					if v610 != int32(366) {
					} else {
						v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v613 + int32(1)
					}
				}
			}
			v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v634 = base.B2i32(v632 == int32(2))
			if l4 == int32(0) {
				v688 = v634
				m.G0 = v18 + int32(16)
				return v688
			} else {
				if v632 == int32(2) {
					v671 = int32(8635969)
					v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
					v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
					v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
					v676 = int32(1)
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
					mBase = m.M
					v682 = m.ExcPending
					if v682 != 0 {
						return int32(0)
					} else {
						v688 = v676
						m.G0 = v18 + int32(16)
						return v688
					}
				} else {
					v688 = v634
					m.G0 = v18 + int32(16)
					return v688
				}
			}
		}
	case 3:
		v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v337|v338 == int32(0) {
			v379 = int32(0)
		} else {
			v346 = int32(31)
			v351 = v337*int32(365) + v338*v346 + v339 - v346
			if base.Ui32(v338) <= base.Ui32(int32(2)) {
				v363 = v337 - int32(1)
				v364 = v351
			} else {
				v361 = base.I32_div_s(v338<<(uint(int32(2))%32)+int32(23), int32(-10))
				v363 = v337
				v364 = v351 + v361
			}
			v366 = base.I32_div_s(v363, int32(4))
			v369 = base.I32_div_s(v363, int32(100))
			v370 = int32(3)
			v375 = base.I32_div_s(v369*v370+v370, int32(-4))
			v379 = v366 + v364 + v375
		}
		v381 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))))
		v384 = base.I64_extend_i32_s(v379) + v381*base.I64_extend_i32_s(v28)
		if base.Ui64(int64(2147483647)) < base.Ui64(v384) {
			if l4 == int32(0) {
				v688 = v20
				m.G0 = v18 + int32(16)
				return v688
			} else {
				v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if v652 == int32(2) {
					v655 = int32(8635969)
				} else {
					v655 = int32(8634795)
				}
				v671 = v655
				v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
				v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
				v676 = int32(1)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
				mBase = m.M
				v682 = m.ExcPending
				if v682 != 0 {
					return int32(0)
				} else {
					v688 = v676
					m.G0 = v18 + int32(16)
					return v688
				}
			}
		} else {
			v387 = base.I32_wrap_i64(v384)
			if base.Ui32(v387-int32(3652425)) < base.Ui32(int32(-3652059)) {
				if l4 == int32(0) {
					v688 = v20
					m.G0 = v18 + int32(16)
					return v688
				} else {
					v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
					if v652 == int32(2) {
						v655 = int32(8635969)
					} else {
						v655 = int32(8634795)
					}
					v671 = v655
					v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
					v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
					v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
					v676 = int32(1)
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
					mBase = m.M
					v682 = m.ExcPending
					if v682 != 0 {
						return int32(0)
					} else {
						v688 = v676
						m.G0 = v18 + int32(16)
						return v688
					}
				}
			} else {
				v392 = int32(100)
				v395 = base.I32_div_u_s(v387*v392, int32(36525))
				v400 = v395 - int32(1)
				v401 = int32(2)
				v407 = base.I32_div_u_s(v400&int32(65535), v392)
				v408 = int32(3)
				v414 = v395*int32(-365) + v387 - int32(base.Ui32(v400)>>(uint(v401)%32)) + int32(base.Ui32(v407*v408+v408)>>(uint(v401)%32))
				if v395&v408 != 0 {
					v428 = int32(365)
				} else {
					v419 = base.I32_rem_u_s(v395, int32(100))
					if v419 != 0 {
						v428 = int32(366)
					} else {
						v424 = base.I32_rem_u_s(v395, int32(400))
						if v424 != 0 {
							v425 = int32(365)
						} else {
							v425 = int32(366)
						}
						if v395 != 0 {
							v427 = v425
						} else {
							v427 = int32(365)
						}
						v428 = v427
					}
				}
				if base.Ui32(v428) < base.Ui32(v414) {
					v432 = v428
					v433 = v414
					v435 = v395
					for {
						v445 = v433 - v432
						v447 = v435 + int32(1)
						if v447&int32(3) != 0 {
							v461 = int32(365)
						} else {
							v452 = base.I32_rem_u_s(v447, int32(100))
							if v452 != 0 {
								v461 = int32(366)
							} else {
								v457 = base.I32_rem_u_s(v447, int32(400))
								if v457 != 0 {
									v458 = int32(365)
								} else {
									v458 = int32(366)
								}
								if v447 != 0 {
									v460 = v458
								} else {
									v460 = int32(365)
								}
								v461 = v460
							}
						}
						if base.Ui32(v461) < base.Ui32(v445) {
							v432 = v461
							v433 = v445
							v435 = v447
							continue
						} else {
							break
						}
						break
					}
					v465 = v461
					v466 = v445
					v468 = v447
				} else {
					v465 = v428
					v466 = v414
					v468 = v395
				}
				v478 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v478
				v482 = int32(59)
				v484 = base.B2i32(v465 == int32(366)) & base.B2i32(base.Ui32(v482) < base.Ui32(v466))
				v486 = v466 - v478
				if v484 != 0 {
					v490 = v486
				} else {
					v490 = v466
				}
				v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18550528, 0, 1))))
				if base.Ui32(v492) < base.Ui32(v490) {
					v497 = v490
					v498 = int32(1)
					v501 = v492
					for {
						v511 = v498 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v511
						v515 = v497 - v501
						v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(18550528))), 0, 1))))
						if base.Ui32(v516) < base.Ui32(v515) {
							v497 = v515
							v498 = v511
							v501 = v516
							continue
						} else {
							break
						}
						break
					}
					v520 = v515
				} else {
					v520 = v490
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v468
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v520 + v484&base.B2i32(v486 == v482)
				v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v634 = base.B2i32(v632 == int32(2))
				if l4 == int32(0) {
					v688 = v634
					m.G0 = v18 + int32(16)
					return v688
				} else {
					if v632 == int32(2) {
						v671 = int32(8635969)
						v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
						v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
						v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
						v676 = int32(1)
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
						mBase = m.M
						v682 = m.ExcPending
						if v682 != 0 {
							return int32(0)
						} else {
							v688 = v676
							m.G0 = v18 + int32(16)
							return v688
						}
					} else {
						v688 = v634
						m.G0 = v18 + int32(16)
						return v688
					}
				}
			}
		}
	case 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		v29 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
		v32 = base.I32_div_u_s(v30, int32(24))
		v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
		v37 = base.I64_div_u_s(v35, int64(1440))
		v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
		v41 = base.I64_div_u_s(v39, int64(86400))
		if base.Ui64(int64(3652424)) < base.Ui64(v29+base.I64_extend_i32_u(v32)+v37+v41) {
			if l4 == int32(0) {
				v688 = v20
				m.G0 = v18 + int32(16)
				return v688
			} else {
				v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if v652 == int32(2) {
					v655 = int32(8635969)
				} else {
					v655 = int32(8634795)
				}
				v671 = v655
				v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
				v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
				v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
				v676 = int32(1)
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
				mBase = m.M
				v682 = m.ExcPending
				if v682 != 0 {
					return int32(0)
				} else {
					v688 = v676
					m.G0 = v18 + int32(16)
					return v688
				}
			}
		} else {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if v45 == int32(2) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v102 = v29
				v103 = v35
				v104 = v24
				v105 = v30
				v106 = v39
				v107 = v48
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v49|v50 == int32(0) {
					v91 = int32(0)
				} else {
					v58 = int32(31)
					v63 = v49*int32(365) + v50*v58 + int32(1) - v58
					if base.Ui32(v50) <= base.Ui32(int32(2)) {
						v75 = v49 - int32(1)
						v76 = v63
					} else {
						v73 = base.I32_div_s(v50<<(uint(int32(2))%32)+int32(23), int32(-10))
						v75 = v49
						v76 = v63 + v73
					}
					v78 = base.I32_div_s(v75, int32(4))
					v81 = base.I32_div_s(v75, int32(100))
					v82 = int32(3)
					v87 = base.I32_div_s(v81*v82+v82, int32(-4))
					v91 = v78 + v76 + v87
				}
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v95 = v91 + v92 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v95
				v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
				v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))))
				v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
				v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				v102 = v98
				v103 = v100
				v104 = v97
				v105 = v101
				v106 = v99
				v107 = v95
			}
			v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
			v109 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
			v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
			v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
			v113 = int64(24)
			v116 = int64(60)
			v122 = int64(1000000)
			v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 8)))
			v141 = v108 + (v109+(v110+(v111+base.I64_extend_i32_u(v107)*v113)*v116)*v116)*v122 + base.I64_extend_i32_s(v28)*(v126+(((base.I64_extend_i32_u(v105)+v102*v113)*v116+v103)*v116+v106)*v122)
			v142 = int64(63)
			v144 = base.I32_wrap_i64(int64(base.Ui64(v141) >> (uint(v142) % 64)))
			v145 = v104 ^ v144
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v145)
			v148 = v141 >> (uint(v142) % 64)
			v150 = v141 ^ v148 - v148
			v152 = base.I64_div_u_s(v150, v122)
			v154 = base.I64_rem_u_s(v152, v116)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = uint32(v154)
			v157 = base.I64_div_u_s(v150, int64(60000000))
			v159 = base.I64_rem_u_s(v157, v116)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = uint32(v159)
			v163 = v150 - v152*v122
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = uint32(v163)
			v166 = base.I64_div_u_s(v150, int64(3600000000))
			if v45 == int32(2) {
				if base.Ui64(int64(3020399999999)) < base.Ui64(v150) {
					if l4 == int32(0) {
						v688 = v20
						m.G0 = v18 + int32(16)
						return v688
					} else {
						v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						if v652 == int32(2) {
							v655 = int32(8635969)
						} else {
							v655 = int32(8634795)
						}
						v671 = v655
						v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
						v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
						v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
						v676 = int32(1)
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
						mBase = m.M
						v682 = m.ExcPending
						if v682 != 0 {
							return int32(0)
						} else {
							v688 = v676
							m.G0 = v18 + int32(16)
							return v688
						}
					}
				} else {
					v171 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v171
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = uint32(v166)
					v688 = v171
					m.G0 = v18 + int32(16)
					return v688
				}
			} else {
				if v104&int32(255) != v144 {
					if l4 == int32(0) {
						v688 = v20
						m.G0 = v18 + int32(16)
						return v688
					} else {
						v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						if v652 == int32(2) {
							v655 = int32(8635969)
						} else {
							v655 = int32(8634795)
						}
						v671 = v655
						v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
						v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
						v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
						v676 = int32(1)
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
						mBase = m.M
						v682 = m.ExcPending
						if v682 != 0 {
							return int32(0)
						} else {
							v688 = v676
							m.G0 = v18 + int32(16)
							return v688
						}
					}
				} else {
					if l2 != int32(4) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(1)
					} else {
					}
					v184 = base.I32_rem_u_s(base.I32_wrap_i64(v166), int32(24))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v184
					v187 = base.I64_div_u_s(v150, int64(86400000000))
					v188 = base.I32_wrap_i64(v187)
					if base.Ui32(v188-int32(3652425)) < base.Ui32(int32(-3652059)) {
						if l4 == int32(0) {
							v688 = v20
							m.G0 = v18 + int32(16)
							return v688
						} else {
							v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
							if v652 == int32(2) {
								v655 = int32(8635969)
							} else {
								v655 = int32(8634795)
							}
							v671 = v655
							v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
							v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
							v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
							v676 = int32(1)
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
							mBase = m.M
							v682 = m.ExcPending
							if v682 != 0 {
								return int32(0)
							} else {
								v688 = v676
								m.G0 = v18 + int32(16)
								return v688
							}
						}
					} else {
						v193 = int32(100)
						v196 = base.I32_div_u_s(v188*v193, int32(36525))
						v201 = v196 - int32(1)
						v202 = int32(2)
						v208 = base.I32_div_u_s(v201&int32(65535), v193)
						v209 = int32(3)
						v215 = v196*int32(-365) + v188 - int32(base.Ui32(v201)>>(uint(v202)%32)) + int32(base.Ui32(v208*v209+v209)>>(uint(v202)%32))
						if v196&v209 != 0 {
							v229 = int32(365)
						} else {
							v220 = base.I32_rem_u_s(v196, int32(100))
							if v220 != 0 {
								v229 = int32(366)
							} else {
								v225 = base.I32_rem_u_s(v196, int32(400))
								if v225 != 0 {
									v226 = int32(365)
								} else {
									v226 = int32(366)
								}
								if v196 != 0 {
									v228 = v226
								} else {
									v228 = int32(365)
								}
								v229 = v228
							}
						}
						if base.Ui32(v229) < base.Ui32(v215) {
							v233 = v229
							v234 = v215
							v236 = v196
							for {
								v246 = v234 - v233
								v248 = v236 + int32(1)
								if v248&int32(3) != 0 {
									v262 = int32(365)
								} else {
									v253 = base.I32_rem_u_s(v248, int32(100))
									if v253 != 0 {
										v262 = int32(366)
									} else {
										v258 = base.I32_rem_u_s(v248, int32(400))
										if v258 != 0 {
											v259 = int32(365)
										} else {
											v259 = int32(366)
										}
										if v248 != 0 {
											v261 = v259
										} else {
											v261 = int32(365)
										}
										v262 = v261
									}
								}
								if base.Ui32(v262) < base.Ui32(v246) {
									v233 = v262
									v234 = v246
									v236 = v248
									continue
								} else {
									break
								}
								break
							}
							v266 = v262
							v267 = v246
							v269 = v248
						} else {
							v266 = v229
							v267 = v215
							v269 = v196
						}
						v279 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v279
						v283 = int32(59)
						v285 = base.B2i32(v266 == int32(366)) & base.B2i32(base.Ui32(v283) < base.Ui32(v267))
						v287 = v267 - v279
						if v285 != 0 {
							v291 = v287
						} else {
							v291 = v267
						}
						v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18550528, 0, 1))))
						if base.Ui32(v293) < base.Ui32(v291) {
							v298 = v291
							v299 = int32(1)
							v302 = v293
							for {
								v312 = v299 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v312
								v316 = v298 - v302
								v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(18550528))), 0, 1))))
								if base.Ui32(v317) < base.Ui32(v316) {
									v298 = v316
									v299 = v312
									v302 = v317
									continue
								} else {
									break
								}
								break
							}
							v321 = v316
						} else {
							v321 = v291
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v269
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v321 + v285&base.B2i32(v287 == v283)
						v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						v634 = base.B2i32(v632 == int32(2))
						if l4 == int32(0) {
							v688 = v634
							m.G0 = v18 + int32(16)
							return v688
						} else {
							if v632 == int32(2) {
								v671 = int32(8635969)
								v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
								v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
								v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 1764, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v671
								v676 = int32(1)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, v676, int32(1441), v674, v18)
								mBase = m.M
								v682 = m.ExcPending
								if v682 != 0 {
									return int32(0)
								} else {
									v688 = v676
									m.G0 = v18 + int32(16)
									return v688
								}
							} else {
								v688 = v634
								m.G0 = v18 + int32(16)
								return v688
							}
						}
					}
				}
			}
		}
	default:
		v688 = v20
		m.G0 = v18 + int32(16)
		return v688
	}
}
func F__Z17dict_foreign_freeP14dict_foreign_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	if v5 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v24 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	if v4 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v4, v6)
	mBase = m.M
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v4, v8)
	mBase = m.M
	F___wrap_free(m, v5)
	mBase = m.M
	goto L7
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	goto L3
L9:
	;
	F_dlfree(m, v4)
	mBase = m.M
	goto L8
L10:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v14 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v18 = F_malloc_usable_size(m, v4)
	mBase = m.M
	v21 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v18))
	goto L9
L12:
	;
	v25 = v24
	goto L15
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v23, v25)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	return
L18:
	;
	if v28 != 0 {
		v25 = v28
		goto L15
	} else {
		goto L19
	}
L19:
	;
	goto L16
}
func F__Z17dict_is_partitionPKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	v2 = int32(35)
	v3 = F___strchrnul(m, l0, v2)
	mBase = m.M
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v5 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v9 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v9 = v3
	goto L4
L3:
	;
	v9 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	v10 = v9
	goto L8
L6:
	;
	goto L7
L7:
	;
	return int32(0)
L8:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
	if v11|int32(32) != int32(112) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v22 = int32(35)
	v23 = F___strchrnul(m, v10+int32(1), v22)
	mBase = m.M
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v25 == v22 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))))
	if v16 != int32(35) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	return v10
L13:
	;
	if v29 != 0 {
		v10 = v29
		goto L8
	} else {
		goto L17
	}
L14:
	;
	v29 = v23
	goto L16
L15:
	;
	v29 = int32(0)
	goto L16
L16:
	;
	goto L13
L17:
	;
	goto L9
}
func F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = F_strlen(m, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = l1
	v15 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, l0, v8+int32(8), l2, l3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(16)
		return v15
	}
}
func F__Z17fil_space_decryptPK11fil_space_tPhS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v7&int32(16) != 0 {
		v14 = v7&int32(15) - int32(3)
		if base.Ui32(int32(5)) <= base.Ui32(v14) {
			v31 = int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14<<(uint(int32(2))%32))), 16875512, 4)))
			v31 = v19
		}
	} else {
		v24 = int32(base.Ui32(v7)>>(uint(int32(1))%32)) & int32(7)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
		if v24 != 0 {
			v28 = int32(512) << (uint(v24) % 32)
		} else {
			v28 = v27
		}
		v31 = v28
	}
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v35 = F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m, v33, v7, v34, l1, v31, l2)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		if v35 != 0 {
			v40 = int32(0)
		} else {
			if v31 != 0 {
				base.MemoryCopy(m, l2, l1, v31)
			} else {
			}
			v40 = l2
		}
		return v40
	}
}
func F__Z17find_locked_tableP5TABLEPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(400)
	m.G0 = v8
	goto L3
L1:
	;
	goto L12
L2:
	;
	goto L1
L3:
	;
	v12 = v8
	v13 = l1
	v14 = int32(192)
	goto L6
L5:
	;
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v30)
	v32 = v21
	goto L2
L6:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v16)
	if v16 == int32(0) {
		v32 = v12
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v20 = int32(1)
	v21 = v12 + v20
	v25 = v14 - v20
	if v25 != 0 {
		v12 = v21
		v13 = v13 + v20
		v14 = v25
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	if l0 == int32(0) {
		v110 = v4
		goto L19
	} else {
		goto L20
	}
L11:
	;
	goto L10
L12:
	;
	v40 = v32 + int32(1)
	v41 = l2
	v42 = int32(192)
	goto L15
L14:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v58)
	v60 = v49
	goto L11
L15:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v44)
	if v44 == int32(0) {
		v60 = v40
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v48 = int32(1)
	v49 = v40 + v48
	v53 = v42 - v48
	if v53 != 0 {
		v40 = v49
		v41 = v41 + v48
		v42 = v53
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	m.G0 = v8 + int32(400)
	return v110
L20:
	;
	v68 = v60 - v8 + int32(1)
	v69 = l0
	goto L21
L21:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 340, 4)))
	if v75 != v68 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v110 = v4
	goto L19
L23:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
	if v105 != 0 {
		v69 = v105
		goto L21
	} else {
		goto L35
	}
L24:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 336, 4)))
	v78 = int32(0)
	if v68 == v78 {
		v102 = v78
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v102 != 0 {
		goto L23
	} else {
		goto L34
	}
L26:
	;
	goto L25
L27:
	;
	v83 = v77
	v84 = v8
	v85 = v68
	goto L28
L28:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == v90 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v102 = v89 - v90
	goto L26
L30:
	;
	v92 = int32(1)
	v97 = v85 - v92
	if v97 != 0 {
		v83 = v83 + v92
		v84 = v84 + v92
		v85 = v97
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v102 = v78
	goto L26
L34:
	;
	v110 = v69
	goto L19
L35:
	;
	goto L22
}
func F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int64
	_ = v139
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int64
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v323 int32
	_ = v323
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v555 int32
	_ = v555
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v584 int32
	_ = v584
	v15 = m.G0
	v17 = v15 - int32(864)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 700, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 696, 4))) = int32(8768466)
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 680, 8))) = v22
	v24 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 672, 4))) = v24
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if l4 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(864)
	return v584
L2:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 176, 1))))
	if v31&int32(1) == int32(0) {
		v584 = v24
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	v38 = F__Z10trx_createv(m)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v52 = l1
	goto L8
L8:
	;
	if l4 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	return int32(0)
L10:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	F__Z22trx_start_internal_lowP5trx_tb(m, v38, (v43^int32(-1))&int32(1))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1428, 4))) = int32(8660549)
	v52 = v38
	goto L8
L12:
	;
	v150 = int32(0)
	if v149 != 0 {
		v555 = v150
		goto L38
	} else {
		goto L39
	}
L13:
	;
	v58 = F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm(m, v52, v17+int32(672), int32(8660471), v17+int32(656))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 656, 4))) = l3
	v63 = m.G0
	v65 = v63 - int32(176)
	m.G0 = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4))) = int32(8660471)
	v70 = F___wrap_malloc(m, int32(1025))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L9
	} else {
		goto L17
	}
L16:
	;
	v149 = v58
	goto L12
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 156, 4))) = v70
	v76 = F_snprintf(m, v70, int32(32), int32(8424798), v65)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 160, 4))) = v76
	v82 = F__Z20fts_config_set_valueP5trx_tP11fts_table_tPKcPK12fts_string_t(m, v52, v17+int32(672), int32(8660471), v65+int32(156))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	if v82 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v85 = v65 + int32(16)
	base.MemoryFill(m, v85, int32(0), int32(140))
	v91 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v85)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L9
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v70 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4))) = int32(8897850)
	goto L24
L24:
	;
	v97 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v91, v65+int32(172))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	F__ZN2ib5errorD2Ev(m, v91)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L9
	} else {
		goto L33
	}
L26:
	;
	v118 = int32(m.ExcTag)
	v119 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v65
	F__ZN2ib5errorD2Ev(m, v91)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L9
	} else {
		goto L32
	}
L27:
	;
	v99 = F__ZN2ib6loggerlsE7dberr_t(m, v97, v82)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4))) = int32(8714287)
	v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v65+int32(172))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v109 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v105, v65+int32(168))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4))) = int32(8912782)
	v115 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v109, v65+int32(172))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L25
L32:
	;
	{
		m.ExcTag = uint32(v118)
		m.ExcVals[0] = uint64(v119)
		m.ExcPending = 1
	}
	goto L9
L33:
	;
	goto L22
L34:
	;
	m.G0 = v65 + int32(176)
	v149 = v82
	goto L12
L35:
	;
	F_dlfree(m, v70)
	mBase = m.M
	goto L34
L36:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v132 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v136 = F_malloc_usable_size(m, v70)
	mBase = m.M
	v139 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v136))
	goto L35
L38:
	;
	if l1 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L39:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 656, 4)))
	if v151 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v555 = int32(1)
	goto L38
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 176, 4))) = int32(2)
	goto L40
L42:
	;
	goto L43
L43:
	;
	if l4 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 180, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 12, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 184, 4)))
	if v432 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L45:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	if v172&int32(2) != 0 {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 664, 8))) = int64(654)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 660, 4))) = v17
	v164 = F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m, v52, v17+int32(672), int32(8637277), v17+int32(660))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L9
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if l2 == int32(0) {
		goto L44
	} else {
		goto L52
	}
L49:
	;
	if v164 != 0 {
		v555 = v150
		goto L38
	} else {
		goto L50
	}
L50:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 660, 4)))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	if v167 != 0 {
		v170 = v166
		goto L45
	} else {
		goto L51
	}
L51:
	;
	goto L44
L52:
	;
	v170 = l2
	goto L45
L53:
	;
	v193 = F__Z24fts_valid_stopword_tablePKcPS0_(m, v170, v17+int32(856))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L9
	} else {
		goto L64
	}
L54:
	;
	goto L55
L55:
	;
	v177 = int32(0)
	v181 = base.AtomicRmwCmpxchg32(m, int32(18741824), v177, v177, int32(2147483647))
	if v181 != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	if v182 == int32(0) {
		goto L53
	} else {
		goto L62
	}
L58:
	;
	goto L56
L59:
	;
	v182 = int32(10)
	goto L61
L60:
	;
	v182 = v177
	goto L61
L61:
	;
	goto L58
L62:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L9
	} else {
		goto L63
	}
L63:
	;
	goto L53
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 188, 4))) = v193
	if v193 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v197 = v28 + int32(176)
	v198 = F__Z10trx_createv(m)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L9
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	if v358&int32(2) == int32(0) {
		goto L111
	} else {
		goto L112
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1428, 4))) = int32(8651265)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 184, 4)))
	if v202 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 188, 4)))
	v207 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(16), v206)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L9
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v210 = F__Z16pars_info_createv(m)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L9
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 184, 4))) = v207
	goto L71
L73:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v210, int32(8660484), v170)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L9
	} else {
		goto L74
	}
L74:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 856, 4)))
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v210, int32(8663661), v216)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L9
	} else {
		goto L75
	}
L75:
	;
	F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v210, int32(8699204), int32(12408), v197)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L9
	} else {
		goto L76
	}
L76:
	;
	v224 = F__Z8pars_sqlP11pars_info_tPKc(m, v210, int32(8940560))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L9
	} else {
		goto L78
	}
L77:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v224)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L9
	} else {
		goto L109
	}
L78:
	;
	v226 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v198, v224)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L9
	} else {
		goto L79
	}
L79:
	;
	if v226 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v234 = v226
	goto L83
L81:
	;
	goto L82
L82:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v198)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L9
	} else {
		goto L108
	}
L83:
	;
	v243 = F__ZN5trx_t8rollbackEPKy(m, v198, int32(0))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L9
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	if v234 == int32(33) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v302 = F__ZN2ib4warnD2Ev(m, v254)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L9
	} else {
		goto L105
	}
L87:
	;
	v248 = v17 + int32(716)
	base.MemoryFill(m, v248, int32(0), int32(140))
	v254 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v248)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L9
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v270 = v17 + int32(716)
	base.MemoryFill(m, v270, int32(0), int32(140))
	v276 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v270)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L9
	} else {
		goto L96
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4))) = int32(8915317)
	goto L91
L91:
	;
	v260 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v254, v17+int32(860))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v262 = int32(m.ExcTag)
	v263 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v266 = F__ZN2ib4warnD2Ev(m, v254)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L9
	} else {
		goto L95
	}
L94:
	;
	goto L86
L95:
	;
	{
		m.ExcTag = uint32(v262)
		m.ExcVals[0] = uint64(v263)
		m.ExcPending = 1
	}
	goto L9
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4))) = int32(8911765)
	goto L97
L97:
	;
	v282 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v276, v17+int32(860))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	F__ZN2ib5errorD2Ev(m, v276)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L9
	} else {
		goto L104
	}
L99:
	;
	v293 = int32(m.ExcTag)
	v294 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	F__ZN2ib5errorD2Ev(m, v276)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L9
	} else {
		goto L103
	}
L100:
	;
	v284 = F__ZN2ib6loggerlsE7dberr_t(m, v282, v234)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4))) = int32(8851263)
	v290 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v284, v17+int32(860))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L98
L103:
	;
	{
		m.ExcTag = uint32(v293)
		m.ExcVals[0] = uint64(v294)
		m.ExcPending = 1
	}
	goto L9
L104:
	;
	goto L77
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1496, 4))) = int32(0)
	v306 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v198, v224)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L9
	} else {
		goto L106
	}
L106:
	;
	if v306 != 0 {
		v234 = v306
		goto L83
	} else {
		goto L107
	}
L107:
	;
	goto L84
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = int32(8)
	goto L77
L109:
	;
	F__ZN5trx_t4freeEv(m, v198)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L9
	} else {
		goto L110
	}
L110:
	;
	goto L67
L111:
	;
	goto L114
L112:
	;
	goto L113
L113:
	;
	if v193 == int32(0) {
		goto L44
	} else {
		goto L130
	}
L114:
	;
	v363 = int32(18741824)
	goto L118
L115:
	;
	goto L113
L117:
	;
	goto L115
L118:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v375 = int32(1)
	v379 = v374 & int32(2147483647)
	if v379 != v375 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v386 != 0 {
		goto L127
	} else {
		goto L128
	}
L120:
	;
	v382 = v374 - v375
	goto L122
L121:
	;
	v382 = int32(0)
	goto L122
L122:
	;
	if v379 != int32(2147483647) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v386 = v382
	goto L125
L124:
	;
	v386 = int32(0)
	goto L125
L125:
	;
	v388 = base.AtomicRmwCmpxchg32(m, v363, int32(0), v374, v386)
	if v388 != v374 {
		goto L118
	} else {
		goto L126
	}
L126:
	;
	goto L119
L127:
	;
	goto L117
L128:
	;
	v390 = int32(0)
	if base.B2i32(v373 == v390)&base.B2i32(v390 <= v374) != 0 {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	F___wasilibc_futex_wake_wasix(m, v363, v379)
	mBase = m.M
	goto L127
L130:
	;
	if l4 != 0 {
		v555 = int32(1)
		goto L38
	} else {
		goto L131
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 660, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 668, 4))) = int32(0)
	v405 = F_strlen(m, v170)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 664, 4))) = v405
	v412 = F__Z20fts_config_set_valueP5trx_tP11fts_table_tPKcPK12fts_string_t(m, v52, v17+int32(672), int32(8637277), v17+int32(660))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L9
	} else {
		goto L132
	}
L132:
	;
	v555 = base.B2i32(v412 == int32(0))
	goto L38
L133:
	;
	v437 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(16), int32(18522012))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L9
	} else {
		goto L136
	}
L134:
	;
	v440 = v432
	goto L135
L135:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639440, 0, 4)))
	if v442 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 184, 4))) = v437
	v440 = v437
	goto L135
L137:
	;
	v447 = int32(18639444)
	v448 = v442
	goto L140
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 176, 4))) = int32(4)
	goto L40
L140:
	;
	v460 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v430, int32(40), int32(4))
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L9
	} else {
		goto L142
	}
L141:
	;
	goto L139
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 728, 4))) = v460
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 8, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+int32(24))), 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+int32(36))), 0, 4)))
	v470 = F_strlen(m, v448)
	mBase = m.M
	v474 = v470&int32(-8) + int32(8)
	v475 = v469 + v474
	if base.Ui32(v466) < base.Ui32(v475) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 716, 4))) = v498
	if v470 != 0 {
		goto L149
	} else {
		goto L150
	}
L144:
	;
	v480 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v431, v470+int32(1))
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L9
	} else {
		goto L147
	}
L145:
	;
	v488 = v469
	v489 = v463
	v490 = v475
	goto L146
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+int32(36))), 0, 4))) = v490
	v498 = v488 + v489
	goto L143
L147:
	;
	if v480 == int32(0) {
		v498 = int32(0)
		goto L143
	} else {
		goto L148
	}
L148:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480+int32(36))), 0, 4)))
	v488 = v486
	v489 = v480
	v490 = v486 + v474
	goto L146
L149:
	;
	base.MemoryCopy(m, v498, v448, v470)
	goto L151
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 720, 4))) = v470
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 716, 4)))
	v504 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502+v470)), 0, 1))) = uint8(v504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 724, 4))) = v504
	v509 = v17 + int32(716)
	F__Z10rbt_insertP8ib_rbt_tPKvS2_(m, v440, v509, v509)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L9
	} else {
		goto L152
	}
L152:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 4)))
	if v514 != 0 {
		v447 = v447 + int32(4)
		v448 = v514
		goto L140
	} else {
		goto L153
	}
L153:
	;
	goto L141
L154:
	;
	if v555 != 0 {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	goto L156
L156:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 184, 4)))
	if v571 != 0 {
		v584 = v555
		goto L1
	} else {
		goto L164
	}
L157:
	;
	F__ZN5trx_t4freeEv(m, v52)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L9
	} else {
		goto L163
	}
L158:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v52)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L9
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v567 = F__ZN5trx_t8rollbackEPKy(m, v52, int32(0))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L9
	} else {
		goto L162
	}
L161:
	;
	goto L157
L162:
	;
	goto L157
L163:
	;
	goto L156
L164:
	;
	v574 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(16), int32(18522012))
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L9
	} else {
		goto L165
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 184, 4))) = v574
	v584 = v555
	goto L1
}
func F__Z17innodb_binlog_oobP3THDPKhmPPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v54 int64
	_ = v54
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int64
	_ = v96
	var v97 int64
	_ = v97
	var v102 int32
	_ = v102
	var v106 int64
	_ = v106
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v124 int64
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int64
	_ = v133
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v156 int32
	_ = v156
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L28
	} else {
		goto L29
	}
L2:
	;
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
	if v9 == int64(-1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = int64(-1)
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
	v21 = F___pthread_mutex_lock(m, int32(27589428))
	mBase = m.M
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8)))
	if base.Ui64(v14) <= base.Ui64(v23) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	v144 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L4
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4)))
	if v26 != v28+int32(1024) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v34 = v26 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4))) = v34
	v36 = v34
	goto L9
L8:
	;
	v36 = v26
	goto L9
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8))) = v14
	v44 = (v36 - int32(1)) & int32(1023) * int32(24)
	v46 = v44 + int32(27589800)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(27589816))), 0, 8))) = v15
	v54 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if v36 == v28 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8)))
	if v133 != int64(0) {
		goto L5
	} else {
		goto L27
	}
L11:
	;
	v61 = v28&int32(1023)*int32(24) + int32(27589800)
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
	if base.Ui64(v54) < base.Ui64(v62) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v65 = v28 + int32(1)
	if v36 == v65 {
		v88 = v36
		v91 = v61
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4))) = v88
	v96 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 8)))
	if base.Ui64(v96) <= base.Ui64(v97+int64(1)) {
		goto L21
	} else {
		goto L22
	}
L14:
	;
	v71 = v65
	v73 = v61
	goto L15
L15:
	;
	v79 = v71&int32(1023)*int32(24) + int32(27589800)
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	if base.Ui64(v54) < base.Ui64(v80) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v88 = v36
	v91 = v79
	goto L13
L17:
	;
	v88 = v71
	v91 = v73
	goto L13
L18:
	;
	goto L19
L19:
	;
	v83 = v71 + int32(1)
	if v36 != v83 {
		v71 = v83
		v73 = v79
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v102 = int32(3)
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v97)&v102<<(uint(v102)%32), int32(27589536), 8))), uint64(v106))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 8)))
	v110 = v109
	goto L23
L22:
	;
	v110 = v97
	goto L23
L23:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8)))
	if v110 != v112 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v115 = int32(3)
	v118 = base.I32_wrap_i64(v112) & v115 << (uint(v115) % 32)
	v120 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v118, int32(27589568), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v118, int32(27589536), 8))), uint64(v120))
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v124
	goto L26
L25:
	;
	goto L26
L26:
	;
	v128 = F_pthread_cond_broadcast(m, int32(27589456))
	mBase = m.M
	v130 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L4
L27:
	;
	v137 = F_pthread_cond_signal(m, int32(27589456))
	mBase = m.M
	goto L5
L28:
	;
	return int32(0)
L29:
	;
	return int32(0)
}
func F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v172 int64
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v198 int32
	_ = v198
	v3 = l2
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	switch l1&int32(7) - int32(2) {
	case 0, 1:
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v51 + int32(1)
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 194, 1))))
		if base.Ui32(v55) <= base.Ui32(int32(7)) {
			v59 = v55 + int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 194, 1))) = uint8(v59)
			v99 = v3 + v55<<(uint(int32(6))%32) + int32(768)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
			v101 = v99
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
			v112 = v109 + v111
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
			if v115 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
			v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
			if v120 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
			} else {
			}
			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
			if v130 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
			if v134 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
			} else {
			}
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
			if l1&int32(256) != 0 {
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
				if v144 == int32(0) {
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
				} else {
				}
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
			} else {
			}
			v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
			F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
			mBase = m.M
			v157 = m.ExcPending
			if v157 != 0 {
				return
			} else {
				v159 = int32(0)
				v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v160&int32(4096) == v159 {
				} else {
					v165 = int32(27551816)
					v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
					v169 = v167 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
					v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
					if v167 < v172 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
					}
				}
				v179 = int32(0)
				v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v180&int32(16384) == v179 {
				} else {
					v185 = int32(27552008)
					v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
					v189 = v187 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
					v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
					if v187 < v192 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
					}
				}
				v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				m.G0 = v14 + int32(16)
				return
			}
		} else {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1280, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(24))), 0, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(36))), 0, 4)))
			v75 = v73 - int32(-64)
			if base.Ui32(v70) < base.Ui32(v75) {
				v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v66, int32(64))
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return
				} else {
					if v79 == int32(0) {
						v99 = int32(0)
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
						v88 = v79
						v89 = v85
						v90 = v85 - int32(-64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(36))), 0, 4))) = v90
						v99 = v88 + v89
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
					v101 = v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
					v112 = v109 + v111
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
					if v115 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
					} else {
					}
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
					if v130 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
					if v134 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
					} else {
					}
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
					if l1&int32(256) != 0 {
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
						if v144 == int32(0) {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
						} else {
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
					} else {
					}
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
					F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						v159 = int32(0)
						v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v160&int32(4096) == v159 {
						} else {
							v165 = int32(27551816)
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
							v169 = v167 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
							if v167 < v172 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
							}
						}
						v179 = int32(0)
						v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v180&int32(16384) == v179 {
						} else {
							v185 = int32(27552008)
							v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
							v189 = v187 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
							v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
							if v187 < v192 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
							}
						}
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						m.G0 = v14 + int32(16)
						return
					}
				}
			} else {
				v88 = v67
				v89 = v73
				v90 = v75
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(36))), 0, 4))) = v90
				v99 = v88 + v89
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
				v101 = v99
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
				v112 = v109 + v111
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
				if v115 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
				} else {
				}
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
				if v130 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
				if v134 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
				} else {
				}
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
				if l1&int32(256) != 0 {
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
					if v144 == int32(0) {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
					} else {
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
				} else {
				}
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
				mBase = m.M
				v157 = m.ExcPending
				if v157 != 0 {
					return
				} else {
					v159 = int32(0)
					v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v160&int32(4096) == v159 {
					} else {
						v165 = int32(27551816)
						v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
						v169 = v167 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
						if v167 < v172 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
						}
					}
					v179 = int32(0)
					v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v180&int32(16384) == v179 {
					} else {
						v185 = int32(27552008)
						v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
						v189 = v187 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
						v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
						if v187 < v192 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
						}
					}
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					m.G0 = v14 + int32(16)
					return
				}
			}
		}
	case 2:
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v20 + int32(1)
		if l1 != int32(4) {
			v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 194, 1))))
			if base.Ui32(v55) <= base.Ui32(int32(7)) {
				v59 = v55 + int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 194, 1))) = uint8(v59)
				v99 = v3 + v55<<(uint(int32(6))%32) + int32(768)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
				v101 = v99
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
				v112 = v109 + v111
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
				if v115 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
				} else {
				}
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
				if v130 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
				if v134 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
				} else {
				}
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
				if l1&int32(256) != 0 {
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
					if v144 == int32(0) {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
					} else {
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
				} else {
				}
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
				mBase = m.M
				v157 = m.ExcPending
				if v157 != 0 {
					return
				} else {
					v159 = int32(0)
					v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v160&int32(4096) == v159 {
					} else {
						v165 = int32(27551816)
						v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
						v169 = v167 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
						if v167 < v172 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
						}
					}
					v179 = int32(0)
					v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v180&int32(16384) == v179 {
					} else {
						v185 = int32(27552008)
						v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
						v189 = v187 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
						v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
						if v187 < v192 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
						}
					}
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					m.G0 = v14 + int32(16)
					return
				}
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1280, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(24))), 0, 4)))
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(36))), 0, 4)))
				v75 = v73 - int32(-64)
				if base.Ui32(v70) < base.Ui32(v75) {
					v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v66, int32(64))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return
					} else {
						if v79 == int32(0) {
							v99 = int32(0)
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
							v88 = v79
							v89 = v85
							v90 = v85 - int32(-64)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(36))), 0, 4))) = v90
							v99 = v88 + v89
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
						v101 = v99
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
						v112 = v109 + v111
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
						if v115 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
						if v120 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
						} else {
						}
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
						if v130 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
						if v134 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
						} else {
						}
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
						if l1&int32(256) != 0 {
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
							if v144 == int32(0) {
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
							} else {
							}
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
						} else {
						}
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
						F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
							return
						} else {
							v159 = int32(0)
							v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
							if v160&int32(4096) == v159 {
							} else {
								v165 = int32(27551816)
								v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
								v169 = v167 + int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
								v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
								if v167 < v172 {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
								}
							}
							v179 = int32(0)
							v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
							if v180&int32(16384) == v179 {
							} else {
								v185 = int32(27552008)
								v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
								v189 = v187 + int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
								v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
								if v187 < v192 {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
								}
							}
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							m.G0 = v14 + int32(16)
							return
						}
					}
				} else {
					v88 = v67
					v89 = v73
					v90 = v75
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(36))), 0, 4))) = v90
					v99 = v88 + v89
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
					v101 = v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
					v112 = v109 + v111
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
					if v115 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
					} else {
					}
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
					if v130 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
					if v134 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
					} else {
					}
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
					if l1&int32(256) != 0 {
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
						if v144 == int32(0) {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
						} else {
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
					} else {
					}
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
					F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						v159 = int32(0)
						v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v160&int32(4096) == v159 {
						} else {
							v165 = int32(27551816)
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
							v169 = v167 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
							if v167 < v172 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
							}
						}
						v179 = int32(0)
						v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v180&int32(16384) == v179 {
						} else {
							v185 = int32(27552008)
							v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
							v189 = v187 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
							v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
							if v187 < v192 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
							}
						}
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						m.G0 = v14 + int32(16)
						return
					}
				}
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v26
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(328), 4))), uint32(v3))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1568, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1572, 4)))
			if base.Ui32(v31) <= base.Ui32(v30) {
				F__ZN17small_vector_base9grow_by_1EPvm(m, v3+int32(1564), v3+int32(1576), int32(4))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1568, 4)))
					v41 = v40
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1564, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v41<<(uint(int32(2))%32))), 0, 4))) = v26
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1568, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1568, 4))) = v47 + int32(1)
					v101 = v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
					v112 = v109 + v111
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
					if v115 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
					} else {
					}
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
					if v130 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
					if v134 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
					} else {
					}
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
					if l1&int32(256) != 0 {
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
						if v144 == int32(0) {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
						} else {
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
					} else {
					}
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
					F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						v159 = int32(0)
						v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v160&int32(4096) == v159 {
						} else {
							v165 = int32(27551816)
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
							v169 = v167 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
							if v167 < v172 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
							}
						}
						v179 = int32(0)
						v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v180&int32(16384) == v179 {
						} else {
							v185 = int32(27552008)
							v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
							v189 = v187 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
							v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
							if v187 < v192 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
							}
						}
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						m.G0 = v14 + int32(16)
						return
					}
				}
			} else {
				v41 = v30
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1564, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v41<<(uint(int32(2))%32))), 0, 4))) = v26
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1568, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1568, 4))) = v47 + int32(1)
				v101 = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
				v112 = v109 + v111
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
				if v115 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
				} else {
				}
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
				if v130 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
				if v134 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
				} else {
				}
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
				if l1&int32(256) != 0 {
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
					if v144 == int32(0) {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
					} else {
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
				} else {
				}
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
				mBase = m.M
				v157 = m.ExcPending
				if v157 != 0 {
					return
				} else {
					v159 = int32(0)
					v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v160&int32(4096) == v159 {
					} else {
						v165 = int32(27551816)
						v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
						v169 = v167 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
						if v167 < v172 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
						}
					}
					v179 = int32(0)
					v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v180&int32(16384) == v179 {
					} else {
						v185 = int32(27552008)
						v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
						v189 = v187 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
						v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
						if v187 < v192 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
						}
					}
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					m.G0 = v14 + int32(16)
					return
				}
			}
		}
	default:
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 194, 1))))
		if base.Ui32(v55) <= base.Ui32(int32(7)) {
			v59 = v55 + int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 194, 1))) = uint8(v59)
			v99 = v3 + v55<<(uint(int32(6))%32) + int32(768)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
			v101 = v99
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
			v112 = v109 + v111
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
			if v115 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
			v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
			if v120 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
			} else {
			}
			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
			if v130 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
			if v134 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
			} else {
			}
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
			if l1&int32(256) != 0 {
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
				if v144 == int32(0) {
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
				} else {
				}
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
			} else {
			}
			v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
			F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
			mBase = m.M
			v157 = m.ExcPending
			if v157 != 0 {
				return
			} else {
				v159 = int32(0)
				v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v160&int32(4096) == v159 {
				} else {
					v165 = int32(27551816)
					v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
					v169 = v167 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
					v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
					if v167 < v172 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
					}
				}
				v179 = int32(0)
				v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
				if v180&int32(16384) == v179 {
				} else {
					v185 = int32(27552008)
					v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
					v189 = v187 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
					v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
					if v187 < v192 {
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
					}
				}
				v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				m.G0 = v14 + int32(16)
				return
			}
		} else {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1280, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(24))), 0, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(36))), 0, 4)))
			v75 = v73 - int32(-64)
			if base.Ui32(v70) < base.Ui32(v75) {
				v79 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v66, int32(64))
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return
				} else {
					if v79 == int32(0) {
						v99 = int32(0)
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4)))
						v88 = v79
						v89 = v85
						v90 = v85 - int32(-64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(36))), 0, 4))) = v90
						v99 = v88 + v89
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
					v101 = v99
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
					v112 = v109 + v111
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
					if v115 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
					if v120 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
					} else {
					}
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
					if v130 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
					if v134 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
					} else {
					}
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
					if l1&int32(256) != 0 {
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
						if v144 == int32(0) {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
						} else {
						}
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
					} else {
					}
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
					F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						v159 = int32(0)
						v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v160&int32(4096) == v159 {
						} else {
							v165 = int32(27551816)
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
							v169 = v167 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
							if v167 < v172 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
							}
						}
						v179 = int32(0)
						v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
						if v180&int32(16384) == v179 {
						} else {
							v185 = int32(27552008)
							v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
							v189 = v187 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
							v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
							if v187 < v192 {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
							}
						}
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						m.G0 = v14 + int32(16)
						return
					}
				}
			} else {
				v88 = v67
				v89 = v73
				v90 = v75
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(36))), 0, 4))) = v90
				v99 = v88 + v89
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v99
				v101 = v99
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = l1 | int32(8)
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = l0
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1296, 4)))
				v112 = v109 + v111
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4))) = int32(0)
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v115
				if v115 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v111)), 4, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1292, 4))) = v109
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4)))
				if v120 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1288, 4))) = v109
				} else {
				}
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1284, 4))) = v124 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 4))) = int32(0)
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 44, 4))) = v130
				if v130 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 48, 4))) = v109
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v109
				v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
				if v134 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v109
				} else {
				}
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v138 + int32(1)
				if l1&int32(256) != 0 {
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4)))
					if v144 == int32(0) {
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 132, 4))) = v147
					} else {
					}
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3, int32(128), 4))), uint32(v109))
				} else {
				}
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
				F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v151+int32(1300), v14+int32(12))
				mBase = m.M
				v157 = m.ExcPending
				if v157 != 0 {
					return
				} else {
					v159 = int32(0)
					v160 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v160&int32(4096) == v159 {
					} else {
						v165 = int32(27551816)
						v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8)))
						v169 = v167 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551816, 0, 8))) = v169
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8)))
						if v167 < v172 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551824, 0, 8))) = v169
						}
					}
					v179 = int32(0)
					v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
					if v180&int32(16384) == v179 {
					} else {
						v185 = int32(27552008)
						v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8)))
						v189 = v187 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552008, 0, 8))) = v189
						v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8)))
						if v187 < v192 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552016, 0, 8))) = v189
						}
					}
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					m.G0 = v14 + int32(16)
					return
				}
			}
		}
	}
}
func F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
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
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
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
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	v10 = m.G0
	v12 = v10 - int32(2384)
	m.G0 = v12
	v15 = v12 + int32(1856)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2376, 4))) = v15
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v24 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15, int32(512), v20, v21, int32(27401568), int32(0))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2380, 4))) = v24
		v29 = int32(1)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v34 = F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m, v12+int32(2376), v32, v29)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 == int32(0) {
				v151 = v29
				m.G0 = v12 + int32(2384)
				return v151
			} else {
				v38 = int32(16843964)
				v40 = v34 + int32(8)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16843964, 4, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
				if v43 == v44 {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16843964, 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
					v48 = F_strncmp(m, v46, v47, v43)
					mBase = m.M
					v51 = base.B2i32(v48 == int32(0))
				} else {
					v51 = int32(0)
				}
				if v51 == int32(0) {
					v151 = v29
					m.G0 = v12 + int32(2384)
					return v151
				} else {
					v55 = v12 + int32(544)
					base.MemoryFill(m, v55, int32(0), int32(1304))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1008, 8))) = int64(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 940, 4))) = v12 + int32(1176)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v70 = F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m, v34, v55, v66, int32(18631552), int32(16), int32(18547160))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						if v70 != 0 {
							v151 = v29
							m.G0 = v12 + int32(2384)
							return v151
						} else {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v76 = F__Z21rename_in_schema_fileP3THDPKcS2_S2_S2_(m, l0, v72, v73, v74, v75)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if v76 != 0 {
									v151 = v29
									m.G0 = v12 + int32(2384)
									return v151
								} else {
									v79 = v12 + int32(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v79
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v85 = int32(8953159)
									v88 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v79, int32(512), v84, v85, v85, int32(0))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v88
										v92 = v12 + int32(1856)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2376, 4))) = v92
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v101 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v92, int32(512), v97, v98, int32(27401568), int32(0))
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2380, 4))) = v101
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v101 - v88
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2376, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v88 + v106
											v115 = F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m, v12+int32(8), v12, int32(18631544), v12+int32(544), int32(18631552))
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												if v115 != 0 {
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
													v121 = F__Z21rename_in_schema_fileP3THDPKcS2_S2_S2_(m, l0, v117, v118, v119, v120)
													mBase = m.M
													v122 = m.ExcPending
													if v122 != 0 {
														return int32(0)
													} else {
														v151 = v29
														m.G0 = v12 + int32(2384)
														return v151
													}
												} else {
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
													if v123 != 0 {
														v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														base.MemoryCopy(m, v12+int32(544), v126, v123)
													} else {
													}
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
													if v128 != 0 {
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
														base.MemoryCopy(m, v12+int32(544), v131, v128)
													} else {
													}
													v133 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(544)+v123)), 0, 1))) = uint8(v133)
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
													if v140 == v133 {
														F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v12+int32(544), v123+int32(1))
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
															return int32(0)
														} else {
															v151 = v133
															m.G0 = v12 + int32(2384)
															return v151
														}
													} else {
														v151 = v133
														m.G0 = v12 + int32(2384)
														return v151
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
