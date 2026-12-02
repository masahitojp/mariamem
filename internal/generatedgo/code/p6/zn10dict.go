package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10dict_sys_t9lock_waitEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v236 int32
	_ = v236
	var v246 int64
	_ = v246
	v6 = m.G0
	v8 = v6 - int32(160)
	m.G0 = v8
	goto L4
L1:
	;
	m.G0 = v8 + int32(160)
	return
L2:
	;
	v246 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18739584), int32(0), 8))), uint64(v246))
	goto L1
L3:
	;
	goto L57
L4:
	;
	v15 = m.G0
	v16 = int32(16)
	v17 = v15 - v16
	m.G0 = v17
	v20 = F___clock_gettime(m, int32(0), v17)
	mBase = m.M
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v22 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))))
	m.G0 = v17 + v16
	v29 = base.I64_div_u_s(v22, int64(1000))
	v30 = v21*int64(1000000) + v29
	goto L7
L5:
	;
	v169 = F__ZN2ib4warnD2Ev(m, v143)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L54
	} else {
		goto L56
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L54
	} else {
		goto L55
	}
L7:
	;
	v32 = base.AtomicRmwCmpxchg64(m, int32(18739584), int32(0), int64(0), v30)
	if v32 == int64(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	goto L11
L9:
	;
	goto L10
L10:
	;
	if base.Ui64(v32) <= base.Ui64(v30) {
		goto L39
	} else {
		goto L40
	}
L11:
	;
	v35 = int32(18739648)
	v38 = F___pthread_rwlock_trywrlock(m, v35)
	mBase = m.M
	if v38 != int32(10) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	goto L14
L16:
	;
	v43 = int32(-100)
	goto L17
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v45 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v58 = F___pthread_rwlock_trywrlock(m, v35)
	mBase = m.M
	if v58 != int32(10) {
		goto L15
	} else {
		goto L25
	}
L19:
	;
	goto L18
L20:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v48 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v49 = base.AtomicFence(m)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v50 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v53 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v54 = base.AtomicFence(m)
	v56 = v43 + int32(2)
	if v56 != 0 {
		v43 = v56
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L19
L25:
	;
	goto L26
L26:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v64 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L15
L28:
	;
	v98 = F___pthread_rwlock_trywrlock(m, v35)
	mBase = m.M
	if v98 == int32(10) {
		goto L26
	} else {
		goto L38
	}
L29:
	;
	goto L30
L30:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v74 = base.AtomicRmwCmpxchg32(m, v35, int32(4), v70, v70+int32(1))
	if v70 != v74 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v77 = v64 | int32(-2147483648)
	v79 = base.AtomicRmwCmpxchg32(m, v35, int32(0), v64, v77)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v81 = F___timedwait(m, v35, v77)
	mBase = m.M
	goto L33
L32:
	;
	goto L31
L33:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v89 = base.AtomicRmwCmpxchg32(m, v35, int32(4), v85, v85-int32(1))
	if v85 != v89 {
		goto L33
	} else {
		goto L35
	}
L34:
	;
	if v81 == int32(0) {
		goto L28
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	if v81 != int32(27) {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	goto L28
L38:
	;
	goto L27
L39:
	;
	v110 = base.I64_div_u_s(v30-v32, int64(1000000))
	v112 = base.I32_wrap_i64(v110)
	goto L41
L40:
	;
	v112 = int32(0)
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740928, 0, 4)))
	if base.Ui32(v115) <= base.Ui32(v112) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	F__ZNK10buf_pool_t16print_flush_infoEv(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	if base.Ui32(v112) <= base.Ui32(int32(base.Ui32(v115)>>(uint(int32(2))%32))) {
		goto L3
	} else {
		goto L49
	}
L45:
	;
	v120 = v8 + int32(12)
	base.MemoryFill(m, v120, int32(0), int32(140))
	v126 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v120)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v126, int32(16874480))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L6
	} else {
		goto L47
	}
L47:
	;
	F__ZN2ib5fatalD2Ev(m, v126)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L6
	} else {
		goto L48
	}
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v137 = v8 + int32(12)
	base.MemoryFill(m, v137, int32(0), int32(140))
	v143 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v137)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L6
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8895867)
	v149 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v143, v8+int32(156))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L6
	} else {
		goto L51
	}
L51:
	;
	v153 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v149, v8+int32(152))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L6
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8593788)
	v159 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v153, v8+int32(156))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L6
	} else {
		goto L53
	}
L53:
	;
	goto L5
L54:
	;
	return
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	goto L3
L57:
	;
	v173 = int32(18739648)
	v176 = F___pthread_rwlock_trywrlock(m, v173)
	mBase = m.M
	if v176 != int32(10) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L1
L61:
	;
	goto L60
L62:
	;
	v181 = int32(-100)
	goto L63
L63:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v183 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v196 = F___pthread_rwlock_trywrlock(m, v173)
	mBase = m.M
	if v196 != int32(10) {
		goto L61
	} else {
		goto L71
	}
L65:
	;
	goto L64
L66:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v186 != 0 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v187 = base.AtomicFence(m)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v188 == int32(0) {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v191 != 0 {
		goto L65
	} else {
		goto L69
	}
L69:
	;
	v192 = base.AtomicFence(m)
	v194 = v181 + int32(2)
	if v194 != 0 {
		v181 = v194
		goto L63
	} else {
		goto L70
	}
L70:
	;
	goto L65
L71:
	;
	goto L72
L72:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v202 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L61
L74:
	;
	v236 = F___pthread_rwlock_trywrlock(m, v173)
	mBase = m.M
	if v236 == int32(10) {
		goto L72
	} else {
		goto L84
	}
L75:
	;
	goto L76
L76:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v212 = base.AtomicRmwCmpxchg32(m, v173, int32(4), v208, v208+int32(1))
	if v208 != v212 {
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v215 = v202 | int32(-2147483648)
	v217 = base.AtomicRmwCmpxchg32(m, v173, int32(0), v202, v215)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v219 = F___timedwait(m, v173, v215)
	mBase = m.M
	goto L79
L78:
	;
	goto L77
L79:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v227 = base.AtomicRmwCmpxchg32(m, v173, int32(4), v223, v223-int32(1))
	if v223 != v227 {
		goto L79
	} else {
		goto L81
	}
L80:
	;
	if v219 == int32(0) {
		goto L74
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	if v219 != int32(27) {
		goto L61
	} else {
		goto L83
	}
L83:
	;
	goto L74
L84:
	;
	goto L73
}
