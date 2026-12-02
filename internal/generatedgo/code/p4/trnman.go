package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_trnman_end_trn(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int64
	_ = v378
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v470 int32
	_ = v470
	v3 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 2))))
	v23 = F___pthread_mutex_lock(m, int32(18999032))
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v29 != int32(18998440) {
		v80 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v88 = l0 + int32(8)
	v89 = F___pthread_mutex_lock(m, v88)
	mBase = m.M
	if l1 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 8)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998820, 0, 4)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 8)))
	if base.Ui64(v34) <= base.Ui64(v37) {
		v80 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v41 = v36
	v42 = v3
	goto L4
L4:
	;
	v55 = v42 - int32(1)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 44, 4)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 72, 8)))
	if base.Ui64(v57) < base.Ui64(v34) {
		v41 = v56
		v42 = v55
		goto L4
	} else {
		goto L6
	}
L5:
	;
	if v56 == v36 {
		v80 = v3
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L5
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998820, 0, 4))) = v56
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4))) = int32(18998776)
	v67 = int32(18998892)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998892, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998892, 0, 4))) = v69 + v55
	v80 = v36
	goto L1
L8:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v91
	goto L10
L9:
	;
	goto L10
L10:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v93 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = int32(18543108)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = base.I64_extend_i32_u(l0)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v98 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	v351 = F___pthread_mutex_unlock(m, v88)
	mBase = m.M
	if l1 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L13
L15:
	;
	v109 = v3
	goto L18
L16:
	;
	goto L17
L17:
	;
	if v18 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L18:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v109<<(uint(int32(2))%32))), 0, 4)))
	if v18 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L17
L20:
	;
	v297 = v109 + int32(1)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if base.Ui32(v297) < base.Ui32(v298) {
		v109 = v297
		goto L18
	} else {
		goto L65
	}
L21:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32) int32)(m, v118, v18)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v126 = v118 + int32(72)
	v127 = F___pthread_mutex_lock(m, v126)
	mBase = m.M
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 4)))
	if v128&int32(-2147418113) != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	return int32(0)
L25:
	;
	if v121 != 0 {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	goto L30
L28:
	;
	v160 = v128
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 4))) = v160 | int32(-2147483648)
	v171 = F___pthread_mutex_unlock(m, v126)
	mBase = m.M
	v173 = v118 + int32(152)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 156, 4)))
	if v174 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v149 = F___pthread_cond_timedwait(m, v118+int32(24), v126, int32(0))
	mBase = m.M
	goto L32
L31:
	;
	v160 = v150
	goto L29
L32:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 4)))
	if v150&int32(-2147418113) != 0 {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
	v221 = v219 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = v221
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 16, 4)))
	v225 = (v221 - v209) * v224
	if v225 != 0 {
		goto L43
	} else {
		goto L44
	}
L35:
	;
	v209 = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v187 = int32(0)
	v189 = v178
	goto L38
L38:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	if v195 == v93 {
		v209 = v187
		goto L34
	} else {
		goto L40
	}
L39:
	;
	v209 = v174
	goto L34
L40:
	;
	v200 = v187 + int32(1)
	if v174 != v200 {
		v187 = v200
		v189 = v189 + int32(4)
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 156, 4)))
	if v232 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v228 = v226 + v209*v224
	base.MemoryCopy(m, v228, v228+v224, v225)
	goto L45
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v236 = v118 + int32(100)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	if v238 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v262 = F_unlock_lock_and_free_resource(m, v93, v118)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L24
	} else {
		goto L59
	}
L49:
	;
	goto L48
L50:
	;
	v242 = F___private_cond_signal(m, v236, int32(-1))
	mBase = m.M
	goto L49
L51:
	;
	goto L52
L52:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 12, 4)))
	if v243 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v245 = v118 + int32(108)
	goto L56
L54:
	;
	goto L55
L55:
	;
	goto L49
L56:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v252 = base.AtomicRmwCmpxchg32(m, v245, int32(0), v248, v248+int32(1))
	if v248 != v252 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	F___wasilibc_futex_wake_wasix(m, v245, int32(2147483647))
	mBase = m.M
	goto L55
L58:
	;
	goto L57
L59:
	;
	if v18 == int32(0) {
		goto L20
	} else {
		goto L60
	}
L60:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v270 = v268 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v270
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	v274 = (v270 - v109) * v273
	if v274 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L14
L62:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v277 = v275 + v109*v273
	base.MemoryCopy(m, v277, v277+v273, v274)
	goto L64
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	goto L19
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = int32(0)
	goto L68
L67:
	;
	goto L68
L68:
	;
	goto L14
L69:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
	v378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8))) = v378
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542960, 0, 4)))
	v384 = m.T0[v383].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, base.B2i32(v377 != int32(18998552)))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L24
	} else {
		goto L73
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v80
	v374 = l0
	goto L69
L71:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
	if v355 == int32(18998552) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(18998664)
	v360 = int32(18998712)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998712, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v361
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 44, 4))) = l0
	v364 = int32(18998892)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998892, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998892, 0, 4))) = v366 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998712, 0, 4))) = l0
	v374 = v80
	goto L69
L73:
	;
	v386 = int32(18998888)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998888, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998888, 0, 4))) = v388 - int32(1)
	v393 = F___pthread_mutex_unlock(m, int32(18999032))
	mBase = m.M
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
	v399 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v395+v21<<(uint(int32(2))%32), int32(0), 4))), uint32(v399))
	if v374 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v410 = v374
	goto L77
L75:
	;
	goto L76
L76:
	;
	F_lf_pinbox_put_pins(m, v20)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L24
	} else {
		goto L84
	}
L77:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 44, 4)))
	v422 = F_lf_hash_delete(m, int32(18998912), v20, v410+int32(56), int32(8))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L24
	} else {
		goto L79
	}
L78:
	;
	goto L76
L79:
	;
	v425 = v410 + int32(8)
	v426 = F___pthread_mutex_lock(m, v425)
	mBase = m.M
	v427 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 108, 2))) = uint16(v427)
	v429 = F___pthread_mutex_unlock(m, v425)
	mBase = m.M
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998900, 0, 4)))
	v432 = v431
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 44, 4))) = v432
	v448 = int32(0)
	v450 = base.AtomicRmwCmpxchg32(m, v448, int32(18998900), v432, v410)
	if base.B2i32(v450 == v432) == v448 {
		v432 = v450
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v417 != 0 {
		v410 = v417
		goto L77
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	goto L78
L84:
	;
	m.G0 = v18 + int32(16)
	return base.B2i32(v384 != int32(0))
}
func F_trnman_exists_active_transactions(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	v4 = int32(0)
	if l2 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = F___pthread_mutex_lock(m, int32(18999032))
	mBase = m.M
	goto L3
L2:
	;
	goto L3
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
	if v12 == int32(18998552) {
		v35 = v4
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v18 = v12
	goto L6
L6:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8)))
	if base.B2i32(base.Ui64(l0) < base.Ui64(v21))&base.B2i32(base.Ui64(v21) <= base.Ui64(l1)) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v35 = int32(1)
	goto L4
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	if v27 != int32(18998552) {
		v18 = v27
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v35 = v4
	goto L4
L12:
	;
	v40 = F___pthread_mutex_unlock(m, int32(18999032))
	mBase = m.M
	goto L14
L13:
	;
	goto L14
L14:
	;
	return v35
}
