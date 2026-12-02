package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11fil_space_t11flush_freedEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v216 int64
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int64
	_ = v234
	var v243 int64
	_ = v243
	var v248 int64
	_ = v248
	var v253 int32
	_ = v253
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int64
	_ = v269
	var v270 int64
	_ = v270
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	v3 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(48)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))))
	v21 = v19 & int32(6)
	if v21 != int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(48)
	return v359
L2:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742801, 0, 1))))
	if v25 == int32(0) {
		v359 = v3
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v30-int32(1)) < base.Ui32(v28) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L4
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(v28) < base.Ui32(v35+v30) {
		v359 = v3
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v39 = l0 + int32(140)
	goto L10
L9:
	;
	goto L8
L10:
	;
	goto L12
L11:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v79&int32(16) != 0 {
		goto L28
	} else {
		goto L29
	}
L12:
	;
	F__ZNSt3__25mutex4lockEv(m, v39)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v63 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	F__ZNSt3__25mutex6unlockEv(m, v39)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v71 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if base.Ui64(v71) < base.Ui64(v68) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v359 = v3
	goto L1
L22:
	;
	F__ZNSt3__25mutex6unlockEv(m, v39)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L16
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L11
L25:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v68, int32(1), int32(0))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L16
	} else {
		goto L26
	}
L26:
	;
	goto L10
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v107
	v110 = v16 + int32(40)
	if v107 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L28:
	;
	v86 = v79&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v86) {
		v102 = int32(0)
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v96 = int32(base.Ui32(v79)>>(uint(int32(1))%32)) & int32(7)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v96 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86<<(uint(int32(2))%32))), 16874308, 4)))
	v102 = v91
	goto L27
L32:
	;
	v100 = int32(512) << (uint(v96) % 32)
	goto L34
L33:
	;
	v100 = v99
	goto L34
L34:
	;
	v102 = v100
	goto L27
L35:
	;
	v121 = int32(0)
	if l1 == v121 {
		v336 = v121
		goto L39
	} else {
		goto L40
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v110
	v120 = v110
	goto L35
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4))) = v110
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = l0 + int32(168)
	v120 = v103
	goto L35
L39:
	;
	F__ZNSt3__25mutex6unlockEv(m, v39)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L16
	} else {
		goto L80
	}
L40:
	;
	if v21 == int32(2) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if v120 == v110 {
		v336 = v121
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if v120 == v110 {
		v336 = v121
		goto L39
	} else {
		goto L59
	}
L44:
	;
	v130 = v120
	v131 = v121
	goto L45
L45:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 20, 4)))
	v143 = int32(1)
	v145 = base.AtomicRmwAdd32(m, l0, int32(92), v143)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 8))) = int64(206158430208)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 8))) = int64(0)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 20, 4)))
	v162 = int32(0)
	F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(12), l0, v16+int32(20), base.I64_extend_i32_u(v154)*base.I64_extend_i32_u(v102), (v157-v154+v143)*v102, v162, v162)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L16
	} else {
		goto L47
	}
L46:
	;
	v336 = v213
	goto L39
L47:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	if v168 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v213 = v131 + v142 - v141 + int32(1)
	if v201 != v110 {
		v130 = v201
		v131 = v213
		goto L45
	} else {
		goto L58
	}
L49:
	;
	v172 = v168
	goto L52
L50:
	;
	goto L51
L51:
	;
	v185 = v130
	goto L55
L52:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	if v182 != 0 {
		v172 = v182
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v201 = v172
	goto L48
L55:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	if v185 != v197 {
		v185 = v196
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v201 = v196
	goto L48
L57:
	;
	goto L56
L58:
	;
	goto L46
L59:
	;
	v216 = base.I64_extend_i32_u(v102)
	v219 = v120
	v220 = v121
	goto L60
L60:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 20, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 16, 4)))
	if base.Ui32(v232) <= base.Ui32(v230) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v336 = v331
	goto L39
L62:
	;
	v234 = base.I64_extend_i32_u(v232)
	v243 = v216 * v234
	v248 = v234 - int64(1)
	goto L65
L63:
	;
	goto L64
L64:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	if v286 != 0 {
		goto L70
	} else {
		goto L71
	}
L65:
	;
	v253 = base.AtomicRmwAdd32(m, l0, int32(92), int32(1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 8))) = int64(73014444032)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 8))) = int64(0)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m, v16+int32(12), l0, v16+int32(20), v243, v102, v263, int32(0))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L16
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	v269 = v248 + int64(1)
	v270 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 20, 4))))
	if base.Ui64(v269) < base.Ui64(v270) {
		v243 = v243 + v216
		v248 = v269
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	v331 = v220 + v230 - v232 + int32(1)
	if v319 != v110 {
		v219 = v319
		v220 = v331
		goto L60
	} else {
		goto L79
	}
L70:
	;
	v290 = v286
	goto L73
L71:
	;
	goto L72
L72:
	;
	v303 = v219
	goto L76
L73:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	if v300 != 0 {
		v290 = v300
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v319 = v290
	goto L69
L76:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 8, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	if v303 != v315 {
		v303 = v314
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v319 = v314
	goto L69
L78:
	;
	goto L77
L79:
	;
	goto L61
L80:
	;
	v349 = v16 + int32(36)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	if v350 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v359 = v336
	goto L1
L82:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v349, v351)
	mBase = m.M
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v349, v353)
	mBase = m.M
	F___wrap_free(m, v350)
	mBase = m.M
	goto L84
L83:
	;
	goto L84
L84:
	;
	goto L81
}
func F__ZN11fil_space_t19acquire_and_prepareEv(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	v5 = m.G0
	goto L1
L1:
	;
	v7 = F___pthread_mutex_lock(m, int32(18739396))
	v9 = int32(0)
	goto L4
L2:
	;
	return v30
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	v40 = m.ExcPending
	if v40 != 0 {
		goto L16
	} else {
		goto L17
	}
L4:
	;
	v15 = base.AtomicRmwCmpxchg32(m, l0, int32(92), v9, v9+int32(1))
	if v9 != v15 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v22 = v19 & int32(-536870912)
	if v22 == int32(0) {
		v30 = int32(1)
		goto L10
	} else {
		goto L11
	}
L6:
	;
	if base.Ui32(v15) < base.Ui32(int32(1073741824)) {
		v9 = v15
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v19 = v9
	goto L8
L8:
	;
	goto L5
L9:
	;
	v19 = v15
	goto L8
L10:
	;
	v32 = F___pthread_mutex_unlock(m, int32(18739396))
	goto L2
L11:
	;
	if v22 == int32(536870912) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v27 = F__ZN11fil_space_t16prepare_acquiredEv(m, l0)
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v30 = int32(0)
	goto L10
L15:
	;
	v30 = v27
	goto L10
L16:
	;
	return int32(0)
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
