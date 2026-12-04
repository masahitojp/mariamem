package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN7btr_sea16disable_and_lockEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v424 int32
	_ = v424
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	goto L1
L1:
	;
	v10 = int32(18741824)
	v13 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v13 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if v85 != 0 {
		goto L29
	} else {
		goto L30
	}
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v18 = int32(-100)
	goto L7
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v20 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v33 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v33 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v23 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v24 = base.AtomicFence(m)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v25 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v28 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v29 = base.AtomicFence(m)
	v31 = v18 + int32(2)
	if v31 != 0 {
		v18 = v31
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v40 = int32(2147483647)
	if v39&v40 != v40 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v75 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v75 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v51 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v47, v47+int32(1))
	if v47 != v51 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v53 = int32(-1)
	v55 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v39, v53)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v58 = F___timedwait(m, v10, v53)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v62, v62-int32(1))
	if v62 != v66 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v58 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v58 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v87 = int32(18673728)
	v88 = int32(0)
	goto L32
L30:
	;
	goto L31
L31:
	;
	v126 = base.AtomicLoad32_8u(m, int32(18673664), int32(0))
	if v126 != 0 {
		goto L49
	} else {
		goto L50
	}
L32:
	;
	goto L34
L33:
	;
	goto L31
L34:
	;
	v96 = int32(0)
	v100 = base.AtomicRmwCmpxchg32(m, v87, v96, v96, int32(2147483647))
	goto L38
L35:
	;
	if v100 != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	goto L35
L38:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v87)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v112 = v88 + int32(1)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if base.Ui32(v112) < base.Ui32(v114) {
		v87 = v87 + int32(128)
		v88 = v112
		goto L32
	} else {
		goto L46
	}
L44:
	;
	return int32(0)
L45:
	;
	goto L43
L46:
	;
	goto L33
L47:
	;
	return v126
L48:
	;
	v279 = m.G0
	v281 = v279 - int32(32)
	m.G0 = v281
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 24, 8))) = int64(0)
	v286 = v281 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 20, 4))) = v286
	goto L106
L49:
	;
	v128 = int32(0)
	base.AtomicStore32_8(m, int32(18673664), v128, v128)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741904, 0, 4)))
	if v132 == v128 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	goto L89
L52:
	;
	goto L73
L53:
	;
	v136 = v132
	goto L54
L54:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 92, 4)))
	if v143 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741904, 0, 4)))
	if v166 == int32(0) {
		goto L52
	} else {
		goto L63
	}
L56:
	;
	v144 = v143
	goto L59
L57:
	;
	goto L58
L58:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 156, 4)))
	if v164 != 0 {
		v136 = v164
		goto L54
	} else {
		goto L62
	}
L59:
	;
	v152 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(76), 4))), uint32(v152))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 60, 4)))
	if v155 != 0 {
		v144 = v155
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	goto L60
L62:
	;
	goto L55
L63:
	;
	v170 = v166
	goto L64
L64:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 92, 4)))
	if v177 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L52
L66:
	;
	v178 = v177
	goto L69
L67:
	;
	goto L68
L68:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 156, 4)))
	if v198 != 0 {
		v170 = v198
		goto L64
	} else {
		goto L72
	}
L69:
	;
	v186 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v178, int32(76), 4))), uint32(v186))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 60, 4)))
	if v189 != 0 {
		v178 = v189
		goto L69
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	goto L70
L72:
	;
	goto L65
L73:
	;
	v207 = int32(18741824)
	goto L77
L76:
	;
	goto L48
L77:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v219 = int32(1)
	v223 = v218 & int32(2147483647)
	if v223 != v219 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v230 != 0 {
		goto L86
	} else {
		goto L87
	}
L79:
	;
	v226 = v218 - v219
	goto L81
L80:
	;
	v226 = int32(0)
	goto L81
L81:
	;
	if v223 != int32(2147483647) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v230 = v226
	goto L84
L83:
	;
	v230 = int32(0)
	goto L84
L84:
	;
	v232 = base.AtomicRmwCmpxchg32(m, v207, int32(0), v218, v230)
	if v232 != v218 {
		goto L77
	} else {
		goto L85
	}
L85:
	;
	goto L78
L86:
	;
	goto L76
L87:
	;
	v234 = int32(0)
	if base.B2i32(v217 == v234)&base.B2i32(v234 <= v218) != 0 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	F___wasilibc_futex_wake_wasix(m, v207, v223)
	mBase = m.M
	goto L86
L89:
	;
	v243 = int32(18741824)
	goto L93
L92:
	;
	goto L47
L93:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v255 = int32(1)
	v259 = v254 & int32(2147483647)
	if v259 != v255 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v266 != 0 {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v262 = v254 - v255
	goto L97
L96:
	;
	v262 = int32(0)
	goto L97
L97:
	;
	if v259 != int32(2147483647) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v266 = v262
	goto L100
L99:
	;
	v266 = int32(0)
	goto L100
L100:
	;
	v268 = base.AtomicRmwCmpxchg32(m, v243, int32(0), v254, v266)
	if v268 != v254 {
		goto L93
	} else {
		goto L101
	}
L101:
	;
	goto L94
L102:
	;
	goto L92
L103:
	;
	v270 = int32(0)
	if base.B2i32(v253 == v270)&base.B2i32(v270 <= v254) != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	F___wasilibc_futex_wake_wasix(m, v243, v259)
	mBase = m.M
	goto L102
L105:
	;
	v434 = v281 + int32(20)
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 24, 4)))
	if v435 != 0 {
		goto L145
	} else {
		goto L146
	}
L106:
	;
	v289 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295<<(uint(int32(2))%32)+int32(16876944))), 0, 4)))
	v301 = base.I32_div_u_s(v293, v300)
	v309 = v291 + (v293-v301*v300)*int32(224) + v301<<(uint(int32(21))%32)
	v313 = v291
	goto L109
L108:
	;
	m.ExcPending = 0
	m.G0 = v281
	F__ZSt9terminatev(m)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L44
	} else {
		goto L143
	}
L109:
	;
	if base.Ui32(v309) <= base.Ui32(v313) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v370 = v321
	goto L129
L111:
	;
	goto L110
L112:
	;
	v320 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 20, 4)))
	if v321 != v286 {
		goto L111
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324<<(uint(int32(2))%32)+int32(16876944))), 0, 4)))
	v333 = v313
	goto L116
L115:
	;
	goto L105
L116:
	;
	if base.B2i32(base.Ui32(v333) < base.Ui32(v313+v329*int32(224)))&base.B2i32(base.Ui32(v333) < base.Ui32(v309)) == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v313 = v313 + int32(2097152)
	goto L109
L119:
	;
	goto L120
L120:
	;
	v349 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v333, int32(216), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 16, 4))) = v349
	if v349 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 20, 4)))
	if v351 == int32(1) {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	goto L123
L123:
	;
	v333 = v333 + int32(224)
	goto L116
L124:
	;
	v365 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v333, int32(216), 4))), uint32(v365))
	goto L123
L125:
	;
	F__ZNSt3__23setIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7emplaceB8ne200100IJRS2_EEENS_4pairINS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEEDpOT_(m, v281+int32(8), v281+int32(20), v281+int32(16))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L108
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v362 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v349, int32(76), 4))), uint32(v362))
	goto L124
L128:
	;
	goto L124
L129:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 4)))
	F__Z20btr_search_lazy_freeP12dict_index_t(m, v378)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L108
	} else {
		goto L131
	}
L130:
	;
	goto L105
L131:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 4, 4)))
	if v381 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v402 != v286 {
		v370 = v402
		goto L129
	} else {
		goto L142
	}
L133:
	;
	v383 = v381
	goto L136
L134:
	;
	goto L135
L135:
	;
	v391 = v370
	goto L139
L136:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	if v390 != 0 {
		v383 = v390
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v402 = v383
	goto L132
L139:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 8, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	if v391 != v400 {
		v391 = v399
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v402 = v399
	goto L132
L141:
	;
	goto L140
L142:
	;
	goto L130
L143:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L144:
	;
	m.G0 = v281 + int32(32)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if v445 == int32(0) {
		goto L47
	} else {
		goto L148
	}
L145:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	F__ZNSt3__26__treeIP12dict_index_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v434, v436)
	mBase = m.M
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4)))
	F__ZNSt3__26__treeIP12dict_index_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v434, v438)
	mBase = m.M
	F___wrap_free(m, v435)
	mBase = m.M
	goto L147
L146:
	;
	goto L147
L147:
	;
	goto L144
L148:
	;
	v450 = int32(18673728)
	v451 = int32(0)
	goto L149
L149:
	;
	F__ZN7btr_sea9partition5clearEv(m, v450)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L44
	} else {
		goto L151
	}
L150:
	;
	goto L47
L151:
	;
	v463 = v451 + int32(1)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if base.Ui32(v463) < base.Ui32(v465) {
		v450 = v450 + int32(128)
		v451 = v463
		goto L149
	} else {
		goto L152
	}
L152:
	;
	goto L150
}
func F__ZN7btr_sea5allocEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v1 = l0
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if v12 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v91
L2:
	;
	v91 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v18 = int32(18673760)
	v22 = v2
	goto L5
L5:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(0), 4))), uint32(v1))
	goto L7
L6:
	;
	v91 = v83
	goto L1
L7:
	;
	v29 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(0), 4)))))
	v31 = base.I32_div_u_s(v29, int32(15))
	v35 = int32(-64)
	v38 = ((v29+v31)<<(uint(int32(2))%32) - v35) & v35
	v39 = F___wrap_posix_memalign(m, v9+int32(12), int32(64), v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v39 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	if v38 != 0 {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v51 != 0 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v53 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4))) = v53
	if v22 == v53 {
		v91 = v53
		goto L1
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	v65 = v18 - int32(160)
	v67 = int32(0) - v22
	goto L19
L19:
	;
	F__ZN7btr_sea9partition5clearEv(m, v65)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L21
	}
L20:
	;
	v91 = v53
	goto L1
L21:
	;
	v75 = v67 + int32(1)
	if v75 != 0 {
		v65 = v65 - int32(128)
		v67 = v75
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	base.MemoryFill(m, v51, int32(0), v38)
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4))) = v51
	v83 = int32(1)
	v85 = v22 + v83
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if base.Ui32(v85) < base.Ui32(v87) {
		v18 = v18 + int32(128)
		v22 = v85
		goto L5
	} else {
		goto L26
	}
L26:
	;
	goto L6
}
