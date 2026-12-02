package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z18buf_buddy_free_lowPvm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v140 int64
	_ = v140
	var v150 int64
	_ = v150
	var v154 int64
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int64
	_ = v187
	var v195 int64
	_ = v195
	var v209 int32
	_ = v209
	var v220 int64
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
	var v313 int64
	_ = v313
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v411 int32
	_ = v411
	var v412 int64
	_ = v412
	var v415 int64
	_ = v415
	var v433 int32
	_ = v433
	v14 = m.G0
	v18 = l1*int32(24) + int32(18739840)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 312, 4))) = v19 - int32(1)
	v23 = l0
	v24 = l1
	goto L1
L1:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if v37-int32(10) == v24 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v433 = v24 + int32(1)
	v23 = int32(-1024) << (uint(v433) % 32) & v23
	v24 = v433
	goto L1
L4:
	;
	v411 = v296 + int32(18740152)
	v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 16, 8)))
	v415 = base.I64_div_u_s(v313+v312*int64(1000000000)-(v276+v275*int64(1000000000)), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 16, 8))) = v412 + v415
	goto L3
L5:
	;
	return
L6:
	;
	goto L9
L7:
	;
	goto L8
L8:
	;
	v66 = v24 << (uint(int32(4)) % 32)
	v70 = v66 + int32(18740716)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(18739840))), 876, 4)))
	if base.Ui32(v71) < base.Ui32(int32(16)) {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(2))%32)+int32(16874736))), 0, 4)))
	goto L12
L11:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, v23&int32(-2097152)+int32(base.Ui32(v23&int32(2097151)-v51)>>(uint(v46)%32))*int32(224))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	return
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 34, 4))) = int32(-251658241)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v380 = v23 + v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4))) = int32(0)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4))) = v383
	if v383 != 0 {
		goto L89
	} else {
		goto L90
	}
L17:
	;
	v76 = int32(1024) << (uint(v24) % 32)
	if v23&v76 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v79 = int32(0) - v76
	goto L20
L19:
	;
	v79 = v76
	goto L20
L20:
	;
	v80 = v23 + v79
	v82 = v80 + int32(34)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	if v83 == int32(-251658241) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v86 != v24 {
		goto L16
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	if v109 == int32(0) {
		goto L16
	} else {
		goto L32
	}
L24:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v89 = v80 + v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	if v90 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v96 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v90)), 0, 4))) = v92
	v96 = v92
	goto L25
L27:
	;
	goto L28
L28:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v94
	v96 = v94
	goto L25
L29:
	;
	v98 = v88 + v96
	goto L31
L30:
	;
	v98 = v70
	goto L31
L31:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = v99
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = int64(0)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v103 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(-1)
	goto L3
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v113 = v109 + v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v114 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v120 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112)), 0, 4))) = v116
	v120 = v116
	goto L33
L35:
	;
	goto L36
L36:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v118
	v120 = v118
	goto L33
L37:
	;
	v122 = v120 + v112
	goto L39
L38:
	;
	v122 = v70
	goto L39
L39:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4))) = v123
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = int64(0)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v127 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 34, 4))) = int32(-1)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))))
	v140 = int64(8)
	v150 = v135 << (uint(int64(32)) % 64)
	v154 = v135<<(uint(int64(24))%64)&int64(4278190080) | v135<<(uint(v140)%64)&int64(16711680) | (int64(base.Ui64(v135)>>(uint(v140)%64))&int64(65280) | int64(base.Ui64(v150)>>(uint(int64(56))%64)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v162 = int32(8)
	v171 = int32(0)
	v172 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v173 = base.I32_rem_u_s(base.I32_wrap_i64(v154)+(int32(base.Ui32((v156^base.I32_rotr(v156, int32(16)))&int32(-16711936))>>(uint(v162)%32))^base.I32_rotr(v156, v162))*int32(1048577), v172)
	v174 = int32(2)
	v178 = base.I32_div_u_s(v173, int32(15))
	v183 = v134 + v173<<(uint(v174)%32) + v178<<(uint(v174)%32) + int32(4)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if v184 == v171 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 34, 4))) = int32(-251658241)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v346 = v109 + v345
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4))) = int32(0)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4))) = v349
	if v349 != 0 {
		goto L83
	} else {
		goto L84
	}
L41:
	;
	v187 = base.I64_extend_i32_u(v156)
	v195 = v187 | v150
	v209 = v184
	goto L42
L42:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 8)))
	if v154|(v187<<(uint(int64(56))%64)|v187&int64(65280)<<(uint(int64(40))%64)|(v195&int64(16711680)<<(uint(int64(24))%64)|v195&int64(4278190080)<<(uint(int64(8))%64))) != v220 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 172, 4)))
	if v223 != v80 {
		goto L40
	} else {
		goto L48
	}
L44:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 8, 4)))
	if v222 != 0 {
		v209 = v222
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	goto L40
L48:
	;
	v227 = base.AtomicLoad32_16u(m, v209, int32(178))
	v229 = v227 & int32(7)
	if v229 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v232 = int32(512) << (uint(v229) % 32)
	goto L51
L50:
	;
	v232 = int32(0)
	goto L51
L51:
	;
	if v232 != v76 {
		goto L40
	} else {
		goto L52
	}
L52:
	;
	v235 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v209, int32(180), 4)))))
	if v235&int32(-1610612737) != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v241 = base.B2i32(v235 != int32(3))
	goto L55
L54:
	;
	v241 = int32(0)
	goto L55
L55:
	;
	if v241 != 0 {
		goto L40
	} else {
		goto L56
	}
L56:
	;
	v243 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v209, int32(156), 4)))))
	if v243 != 0 {
		goto L40
	} else {
		goto L57
	}
L57:
	;
	v245 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v209, int32(32), 4)))))
	if v245 != 0 {
		goto L40
	} else {
		goto L58
	}
L58:
	;
	v247 = v183 & int32(-64)
	v248 = int32(0)
	v251 = base.AtomicRmwCmpxchg32(m, v247, v248, v248, int32(-2147483648))
	if v251 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v247)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L14
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v255 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v209, int32(180), 4)))))
	if v255&int32(-1610612737) != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L61
L63:
	;
	v328 = base.AtomicRmwSub32(m, v247, int32(0), int32(-2147483648))
	goto L40
L64:
	;
	v261 = base.B2i32(v255 != int32(3))
	goto L66
L65:
	;
	v261 = int32(0)
	goto L66
L66:
	;
	if v261 != 0 {
		goto L63
	} else {
		goto L67
	}
L67:
	;
	v263 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v209, int32(156), 4)))))
	if v263 != 0 {
		goto L63
	} else {
		goto L68
	}
L68:
	;
	v265 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v209, int32(32), 4)))))
	if v265 != 0 {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	goto L70
L70:
	;
	v269 = m.G0
	v270 = int32(16)
	v271 = v269 - v270
	m.G0 = v271
	v274 = F___clock_gettime(m, int32(1), v271)
	mBase = m.M
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 8)))
	v276 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))))
	m.G0 = v271 + v270
	goto L73
L72:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L14
	} else {
		goto L82
	}
L73:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 172, 4)))
	if v80 != v283 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8698368), int32(8701305), int32(537))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	if v76 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	base.MemoryCopy(m, v109, v80, v76)
	goto L80
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 172, 4))) = v109
	v294 = base.AtomicRmwSub32(m, v247, int32(0), int32(-2147483648))
	v296 = v24 * int32(24)
	v298 = v296 + int32(18739840)
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 320, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 320, 8))) = v299 + int64(1)
	v306 = m.G0
	v307 = int32(16)
	v308 = v306 - v307
	m.G0 = v308
	v311 = F___clock_gettime(m, int32(1), v308)
	mBase = m.M
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 8)))
	v313 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4))))
	m.G0 = v308 + v307
	goto L81
L81:
	;
	goto L4
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v351)), 0, 4))) = v109
	goto L85
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v109
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	if v355 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v109
	goto L88
L87:
	;
	goto L88
L88:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v359 + int32(1)
	goto L16
L89:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v385)), 0, 4))) = v23
	goto L91
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v23
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	if v389 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v23
	goto L94
L93:
	;
	goto L94
L94:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v393 + int32(1)
	goto L5
}
func F__Z18end_sj_materializeP4JOINP13st_join_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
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
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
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
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	v4 = int32(0)
	if l2 != 0 {
		v156 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v156
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(156))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 188, 4)))
	v16 = v13 + int32(176)
	v18 = v16
	goto L3
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
	v36 = int32(1)
	v39 = F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m, v9, v14, v35, v16, v36, int32(0), v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L11
	}
L5:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 348, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v26)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	return int32(0)
L9:
	;
	if v29 == int32(0) {
		v18 = v25
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v156 = v4
	goto L1
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16248, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 556, 4)))
	if v42 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(-1)
L13:
	;
	goto L14
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3568, 4))) = v51 + int32(1)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8)))
	v59 = v57 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4544, 8)))
	if base.Ui64(v62) < base.Ui64(v59) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v56)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1064, 4)))
	if v66 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L17
L19:
	;
	v133 = int32(0)
	if v130 == v133 {
		v156 = v133
		goto L1
	} else {
		goto L38
	}
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 648, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32) int32)(m, v48, v47)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L8
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 32, 4)))
	v77 = m.G0
	v79 = v77 - int32(16)
	m.G0 = v79
	v82 = F_gettimeofday(m, v79)
	mBase = m.M
	if v82 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v130 = v71
	goto L19
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 8))) = v94
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10640, 4)))
	if v101 != 0 {
		goto L30
	} else {
		goto L31
	}
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v94
	m.G0 = v79 + int32(16)
	goto L24
L26:
	;
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 8)))
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	v94 = v85 + v86*int64(1000000)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v94 = v91 + int64(1)
	goto L25
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 648, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32) int32)(m, v48, v47)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L8
	} else {
		goto L33
	}
L30:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8)))
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8))) = v102 + (v94 - v103)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 10640, 4))) = int32(0)
	goto L32
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1064, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 32, 4)))
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v117 + int64(1)
	v121 = F_my_timer_microseconds(m)
	mBase = m.M
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 8)))
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 8))) = v121 - v122 + v124
	F__Z24process_gap_time_trackerP3THDy(m, v115, v121)
	mBase = m.M
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
	if v128 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v130 = v111
	goto L19
L35:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v115, v128, v121)
	mBase = m.M
	goto L37
L36:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 96, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int32, int32) int32)(m, v136, v130, int32(3))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L8
	} else {
		goto L39
	}
L39:
	;
	if v140 == int32(0) {
		v156 = v133
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v144 = int32(0)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4)))
	v150 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v9, v14, v145, v13+int32(92), v130, int32(1), v144)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L8
	} else {
		goto L41
	}
L41:
	;
	v156 = v144 - v150
	goto L1
}
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L4
L2:
	;
	goto L3
L3:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	v86 = int32(47)
	v87 = F___strchrnul(m, v85, v86)
	mBase = m.M
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v89 == v86 {
		goto L33
	} else {
		goto L34
	}
L4:
	;
	v10 = int32(18739648)
	v13 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v13 != int32(10) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L3
L7:
	;
	goto L5
L8:
	;
	goto L7
L9:
	;
	v18 = int32(-100)
	goto L10
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v20 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v33 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v33 != int32(10) {
		goto L8
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v23 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v24 = base.AtomicFence(m)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v25 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v28 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v29 = base.AtomicFence(m)
	v31 = v18 + int32(2)
	if v31 != 0 {
		v18 = v31
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	goto L19
L19:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v40 = int32(2147483647)
	if v39&v40 != v40 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L8
L21:
	;
	v75 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v75 == int32(10) {
		goto L19
	} else {
		goto L31
	}
L22:
	;
	goto L23
L23:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v51 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v47, v47+int32(1))
	if v47 != v51 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v53 = int32(-1)
	v55 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v39, v53)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v58 = F___timedwait(m, v10, v53)
	mBase = m.M
	goto L26
L25:
	;
	goto L24
L26:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v62, v62-int32(1))
	if v62 != v66 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if v58 == int32(0) {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v58 != int32(27) {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L21
L31:
	;
	goto L20
L32:
	;
	v95 = int32(1)
	if v93 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v93 = v87
	goto L35
L34:
	;
	v93 = int32(0)
	goto L35
L35:
	;
	goto L32
L36:
	;
	v98 = v93 - v85 + v95
	goto L38
L37:
	;
	v98 = v95
	goto L38
L38:
	;
	if v98 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	base.MemoryCopy(m, l1, v85, v98)
	goto L41
L40:
	;
	goto L41
L41:
	;
	if l2 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	v138 = l1 + v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(1599296582)
	v142 = v138 + int32(4)
	v143 = F__Z16fts_get_table_idPK11fts_table_tPc(m, l0, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L61
	} else {
		goto L62
	}
L45:
	;
	v102 = int32(18739648)
	goto L49
L46:
	;
	goto L44
L48:
	;
	goto L46
L49:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v114 = int32(1)
	v118 = v113 & int32(2147483647)
	if v118 != v114 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v125 != 0 {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	v121 = v113 - v114
	goto L53
L52:
	;
	v121 = int32(0)
	goto L53
L53:
	;
	if v118 != int32(2147483647) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v125 = v121
	goto L56
L55:
	;
	v125 = int32(0)
	goto L56
L56:
	;
	v127 = base.AtomicRmwCmpxchg32(m, v102, int32(0), v113, v125)
	if v127 != v113 {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	goto L50
L58:
	;
	goto L48
L59:
	;
	v129 = int32(0)
	if base.B2i32(v112 == v129)&base.B2i32(v129 <= v113) != 0 {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	F___wasilibc_futex_wake_wasix(m, v102, v118)
	mBase = m.M
	goto L58
L61:
	;
	return
L62:
	;
	v145 = v143 + v142
	v146 = int32(95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))) = uint8(v146)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v151 = F___stpcpy(m, v145+int32(1), v150)
	mBase = m.M
	goto L63
L63:
	;
	return
}
func F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v26 int64
	_ = v26
	var v31 int64
	_ = v31
	var v36 int64
	_ = v36
	var v45 int32
	_ = v45
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int64
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int64
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int64
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v158 int64
	_ = v158
	var v163 int64
	_ = v163
	var v168 int64
	_ = v168
	var v177 int32
	_ = v177
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int64
	_ = v209
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int64
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int64
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int64
	_ = v254
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v274 int64
	_ = v274
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v319
L2:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071488, 0, 8)))
	v22 = int64(32)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071472, 0, 8)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071456, 0, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071440, 0, 8)))
	v45 = l1
	goto L5
L3:
	;
	goto L4
L4:
	;
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8728343), int32(7), base.I32_wrap_i64(v141), base.I32_wrap_i64(int64(base.Ui64(v141)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L7
	} else {
		goto L31
	}
L5:
	;
	v63 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, int32(0), v45, int32(1))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v63 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
	if v69 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v36), base.I32_wrap_i64(int64(base.Ui64(v36)>>(uint(v22)%64))), base.I32_wrap_i64(v80), base.I32_wrap_i64(int64(base.Ui64(v80)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L7
	} else {
		goto L17
	}
L12:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 1))))
	if v70&int32(32) == int32(0) {
		v319 = v63
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v63)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L7
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	goto L11
L17:
	;
	if v89 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v45 = int32(16071448)
	goto L5
L19:
	;
	goto L20
L20:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v31), base.I32_wrap_i64(int64(base.Ui64(v31)>>(uint(v22)%64))), base.I32_wrap_i64(v95), base.I32_wrap_i64(int64(base.Ui64(v95)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	if v104 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v45 = int32(16071464)
	goto L5
L23:
	;
	goto L24
L24:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v26), base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(v22)%64))), base.I32_wrap_i64(v110), base.I32_wrap_i64(int64(base.Ui64(v110)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	if v119 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v45 = int32(16071480)
	goto L5
L27:
	;
	goto L28
L28:
	;
	v124 = int32(0)
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	v135 = m.T0[v134].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v21), base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(v22)%64))), base.I32_wrap_i64(v126), base.I32_wrap_i64(int64(base.Ui64(v126)>>(uint(int64(32))%64))), v124)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	if v135 != 0 {
		v319 = v124
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v45 = int32(16071496)
	goto L5
L31:
	;
	if v150 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071488, 0, 8)))
	v154 = int64(32)
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071472, 0, 8)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071456, 0, 8)))
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16071440, 0, 8)))
	v177 = l1
	goto L35
L33:
	;
	goto L34
L34:
	;
	if l2 != 0 {
		goto L58
	} else {
		goto L59
	}
L35:
	;
	v194 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l0, v177, int32(1))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L7
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	if v194 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(36))), 0, 4)))
	if v198 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v168), base.I32_wrap_i64(int64(base.Ui64(v168)>>(uint(v154)%64))), base.I32_wrap_i64(v209), base.I32_wrap_i64(int64(base.Ui64(v209)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L7
	} else {
		goto L47
	}
L41:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 1))))
	if v199&int32(32) == int32(0) {
		v319 = v194
		goto L1
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, l0, v194)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L7
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	goto L40
L46:
	;
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 8, 8)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4)))
	v283 = m.T0[v282].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8728343), int32(7), base.I32_wrap_i64(v274), base.I32_wrap_i64(int64(base.Ui64(v274)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L7
	} else {
		goto L55
	}
L47:
	;
	if v218 == int32(0) {
		v268 = int32(16071440)
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v163), base.I32_wrap_i64(int64(base.Ui64(v163)>>(uint(v154)%64))), base.I32_wrap_i64(v224), base.I32_wrap_i64(int64(base.Ui64(v224)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L7
	} else {
		goto L49
	}
L49:
	;
	if v233 == int32(0) {
		v268 = int32(16071456)
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4)))
	v248 = m.T0[v247].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v158), base.I32_wrap_i64(int64(base.Ui64(v158)>>(uint(v154)%64))), base.I32_wrap_i64(v239), base.I32_wrap_i64(int64(base.Ui64(v239)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	if v248 == int32(0) {
		v268 = int32(16071472)
		goto L46
	} else {
		goto L52
	}
L52:
	;
	v252 = int32(0)
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4)))
	v263 = m.T0[v262].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v153), base.I32_wrap_i64(int64(base.Ui64(v153)>>(uint(v154)%64))), base.I32_wrap_i64(v254), base.I32_wrap_i64(int64(base.Ui64(v254)>>(uint(int64(32))%64))), v252)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	if v263 != 0 {
		v319 = v252
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v268 = int32(16071488)
	goto L46
L55:
	;
	if v283 != 0 {
		v177 = v268 + int32(8)
		goto L35
	} else {
		goto L56
	}
L56:
	;
	goto L36
L57:
	;
	v313 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l0, v311)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L7
	} else {
		goto L65
	}
L58:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2472, 4)))
	if v302 != 0 {
		v319 = v302
		goto L1
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 4)))
	if v308 != 0 {
		v319 = v308
		goto L1
	} else {
		goto L64
	}
L61:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401352, 0, 4)))
	if v304 != 0 {
		v311 = v304
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 4)))
	if v305 != 0 {
		v319 = v305
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401348, 0, 4)))
	v311 = v307
	goto L57
L64:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401348, 0, 4)))
	v311 = v310
	goto L57
L65:
	;
	v319 = v313
	goto L1
}
func F__Z18lock_prdt_rec_movePK11buf_block_t9page_id_t(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v16 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v10+int32(8), int32(27585520), v15, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__ZN14LockMultiGuardD2Ev(m, v16)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L2
	} else {
		goto L31
	}
L2:
	;
	return
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v19 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = v19
	goto L5
L5:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 8)))
	if v29 != l1 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	if v100 != 0 {
		v24 = v100
		goto L5
	} else {
		goto L30
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4)))
	if v31 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 1))))
	if v34&int32(1) == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v41 = v24
	goto L11
L11:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 64, 1))))
	v48 = v46 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 64, 1))) = uint8(v48)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4)))
	if v46&int32(1) != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1328, 4))) = v54 - int32(1)
	goto L15
L14:
	;
	goto L15
L15:
	;
	if v50&int32(256) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 56, 4))) = v61 & int32(-257)
	goto L18
L17:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m, v50, l0, v65, v66, v41+int32(68), int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 8)))
	v82 = v41
	goto L24
L21:
	;
	v72 = int32(m.ExcTag)
	v73 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN14LockMultiGuardD2Ev(m, v16)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L2
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	{
		m.ExcTag = uint32(v72)
		m.ExcVals[0] = uint64(v73)
		m.ExcPending = 1
	}
	goto L2
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4)))
	if v87 == int32(0) {
		goto L1
	} else {
		goto L26
	}
L25:
	;
	v41 = v87
	goto L11
L26:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 40, 8)))
	if v90 != v79 {
		v82 = v87
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 48, 4)))
	if v92 == int32(0) {
		v82 = v87
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 64, 1))))
	if v95&int32(1) == int32(0) {
		v82 = v87
		goto L24
	} else {
		goto L29
	}
L29:
	;
	goto L25
L30:
	;
	goto L6
L31:
	;
	m.G0 = v10 + int32(16)
	return
}
func F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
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
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v477, v477__h uint64
	_, _ = v477, v477__h
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v521 int32
	_ = v521
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v562 int32
	_ = v562
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v612 int32
	_ = v612
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v690 int32
	_ = v690
	var v693, v693__h uint64
	_, _ = v693, v693__h
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v716 int64
	_ = v716
	var v718 int64
	_ = v718
	var v720 int64
	_ = v720
	var v722 int64
	_ = v722
	var v725 int64
	_ = v725
	var v727 int64
	_ = v727
	var v732 int32
	_ = v732
	var v743 int32
	_ = v743
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v767 int32
	_ = v767
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v800 int32
	_ = v800
	var v813 int32
	_ = v813
	var v825 int32
	_ = v825
	v21 = m.G0
	v23 = v21 - int32(4080)
	m.G0 = v23
	v25 = m.G1
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1904, 8)))
	if l6&int32(64) != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1904, 8))) = v29 | int64(67108864)
	goto L4
L3:
	;
	goto L4
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	v38 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, int32(0), v37, l0)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v49 = l6 & int32(1)
	v50 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v23+int32(2720), int32(511), v45, v46, int32(8951523), v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v59 = l6 & int32(2)
	v60 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v23+int32(2208), int32(511), v55, v56, int32(8951523), v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L9
	}
L8:
	;
	m.G0 = v23 + int32(4080)
	return v825
L9:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400472, 0, 4)))
	if base.Ui32(int32(513)) <= base.Ui32(v60+v63) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(511)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v23 + int32(2208)
	F_my_error(m, int32(1860), int32(0), v23)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if v38 != 0 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v825 = int32(1)
	goto L8
L14:
	;
	if v767 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L15:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 16, 4)))
	m.T0[v756].(func(*base.Module, int32))(m, v38)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L5
	} else {
		goto L158
	}
L16:
	;
	if v678 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L17:
	;
	v641 = F__Z15rename_file_extPKcS0_S0_(m, v23+int32(2720), v23+int32(2208), int32(27399392))
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		goto L5
	} else {
		goto L143
	}
L18:
	;
	v215 = int32(0)
	v216 = int32(1)
	if l6&int32(4) == v215 {
		v242 = v215
		v244 = v216
		goto L36
	} else {
		goto L37
	}
L19:
	;
	v210 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v38, v198, v199)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L5
	} else {
		goto L34
	}
L20:
	;
	v77 = v23 + int32(2720)
	v79 = v23 + int32(2208)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v81 != int32(2) {
		v198 = v77
		v199 = v79
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	if l6&int32(16) == int32(0) {
		goto L17
	} else {
		goto L33
	}
L23:
	;
	if l6&int32(16) != 0 {
		goto L19
	} else {
		goto L32
	}
L24:
	;
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 8)))
	if v84&int64(67108864) != int64(0) {
		v198 = v77
		v199 = v79
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v89 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3436, 4))) = v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3232, 1))) = uint8(v89)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 36, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v94, v95, v23+int32(3232), int32(201))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3436, 4))) = v102
	v108 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+(v23+int32(3232)))), 0, 1))) = uint8(v108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4))) = v108
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 656, 1))) = uint8(v108)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 36, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v115, v116, v23+int32(656), int32(201))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4))) = v123
	v127 = v23 + int32(656)
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v127)), 0, 1))) = uint8(v129)
	v139 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v23+int32(1696), int32(511), v23+int32(3232), v127, int32(8951523), v49)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v141 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3436, 4))) = v141
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3232, 1))) = uint8(v141)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v146, v147, v23+int32(3232), int32(201))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L5
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3436, 4))) = v154
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+(v23+int32(3232)))), 0, 1))) = uint8(v160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4))) = v160
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 656, 1))) = uint8(v160)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 36, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v167, v168, v23+int32(656), int32(201))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 860, 4))) = v175
	v179 = v23 + int32(656)
	v181 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v179)), 0, 1))) = uint8(v181)
	v191 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v23+int32(1184), int32(511), v23+int32(3232), v179, int32(8951523), v59)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L5
	} else {
		goto L31
	}
L31:
	;
	v198 = v23 + int32(1696)
	v199 = v23 + int32(1184)
	goto L23
L32:
	;
	goto L17
L33:
	;
	v213 = v23 + int32(2720)
	v214 = v23 + int32(2208)
	goto L18
L34:
	;
	if v210 != 0 {
		v743 = v210
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v213 = v198
	v214 = v199
	goto L18
L36:
	;
	if v38 == int32(0) {
		v673 = v242
		v678 = v244
		goto L16
	} else {
		goto L46
	}
L37:
	;
	v226 = F__Z15rename_file_extPKcS0_S0_(m, v23+int32(2720), v23+int32(2208), int32(27399392))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	if v226 == int32(0) {
		v242 = v215
		v244 = v216
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v230 = m.G1
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(368))), 0, 4)))
	goto L40
L40:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	if v38 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v767 = v234
	goto L14
L42:
	;
	goto L43
L43:
	;
	v237 = int32(0)
	if v234 == int32(44) {
		v242 = v215
		v244 = v237
		goto L36
	} else {
		goto L44
	}
L44:
	;
	v240 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v38, v214, v213)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	v242 = v234
	v244 = v237
	goto L36
L46:
	;
	if v242 != 0 {
		v673 = v242
		v678 = v244
		goto L16
	} else {
		goto L47
	}
L47:
	;
	v248 = v23 + int32(656)
	if (v248^v213)&int32(3) != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v363 = v23 + int32(128)
	if (v363^v214)&int32(3) != 0 {
		goto L84
	} else {
		goto L85
	}
L49:
	;
	v361 = v356
	goto L48
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))) = uint8(v334)
	if v334&int32(255) == int32(0) {
		goto L75
	} else {
		goto L76
	}
L51:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	v332 = v248
	v333 = v213
	v334 = v254
	goto L50
L52:
	;
	goto L53
L53:
	;
	if v213&int32(3) == int32(0) {
		v303 = v248
		v304 = v213
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v311 = int32(-2139062144)
	if (int32(16843008)-v308|v308)&v311 != v311 {
		v332 = v303
		v333 = v304
		v334 = v308
		goto L50
	} else {
		goto L71
	}
L55:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v259)
	if v259 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v361 = v248
	goto L48
L57:
	;
	goto L58
L58:
	;
	v264 = v23 + int32(657)
	v266 = v213 + int32(1)
	if v266&int32(3) == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v303 = v264
	v304 = v266
	goto L54
L60:
	;
	goto L61
L61:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 1))) = uint8(v271)
	if v271 == int32(0) {
		v356 = v264
		goto L49
	} else {
		goto L62
	}
L62:
	;
	v276 = v23 + int32(658)
	v278 = v213 + int32(2)
	if v278&int32(3) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v303 = v276
	v304 = v278
	goto L54
L64:
	;
	goto L65
L65:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))) = uint8(v283)
	if v283 == int32(0) {
		v356 = v276
		goto L49
	} else {
		goto L66
	}
L66:
	;
	v287 = int32(3)
	v288 = v23 + int32(659)
	v290 = v213 + v287
	if v290&v287 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v303 = v288
	v304 = v290
	goto L54
L68:
	;
	goto L69
L69:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v295)
	if v295 == int32(0) {
		v356 = v288
		goto L49
	} else {
		goto L70
	}
L70:
	;
	v303 = v23 + int32(660)
	v304 = v213 + int32(4)
	goto L54
L71:
	;
	v315 = v303
	v316 = v304
	v317 = v308
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = v317
	v320 = int32(4)
	v321 = v315 + v320
	v324 = v316 + v320
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v328 = int32(-2139062144)
	if (int32(16843008)-v325|v325)&v328 == v328 {
		v315 = v321
		v316 = v324
		v317 = v325
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v332 = v321
	v333 = v324
	v334 = v325
	goto L50
L74:
	;
	goto L73
L75:
	;
	v361 = v332
	goto L48
L76:
	;
	goto L77
L77:
	;
	v345 = v333 + int32(1)
	v346 = v332
	goto L78
L78:
	;
	v347 = int32(1)
	v348 = v346 + v347
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v349)
	if v349 != 0 {
		v345 = v345 + v347
		v346 = v348
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v356 = v348
	goto L49
L80:
	;
	goto L79
L81:
	;
	v477, v477__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(4016), v477, v477__h)
	base.Simd_p_v128_store(m, v23, int32(4040), v477, v477__h)
	base.Simd_p_v128_store(m, v23, int32(3576), v477, v477__h)
	v486 = int32(1)
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, v28, v23+int32(3232), v489, int32(0), v491, v23+int32(2208), v486)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L5
	} else {
		goto L114
	}
L82:
	;
	v476 = v471
	goto L81
L83:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))) = uint8(v449)
	if v449&int32(255) == int32(0) {
		goto L108
	} else {
		goto L109
	}
L84:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v447 = v363
	v448 = v214
	v449 = v369
	goto L83
L85:
	;
	goto L86
L86:
	;
	if v214&int32(3) == int32(0) {
		v418 = v363
		v419 = v214
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4)))
	v426 = int32(-2139062144)
	if (int32(16843008)-v423|v423)&v426 != v426 {
		v447 = v418
		v448 = v419
		v449 = v423
		goto L83
	} else {
		goto L104
	}
L88:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))) = uint8(v374)
	if v374 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v476 = v363
	goto L81
L90:
	;
	goto L91
L91:
	;
	v379 = v23 + int32(129)
	v381 = v214 + int32(1)
	if v381&int32(3) == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v418 = v379
	v419 = v381
	goto L87
L93:
	;
	goto L94
L94:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v386)
	if v386 == int32(0) {
		v471 = v379
		goto L82
	} else {
		goto L95
	}
L95:
	;
	v391 = v23 + int32(130)
	v393 = v214 + int32(2)
	if v393&int32(3) == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v418 = v391
	v419 = v393
	goto L87
L97:
	;
	goto L98
L98:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v398)
	if v398 == int32(0) {
		v471 = v391
		goto L82
	} else {
		goto L99
	}
L99:
	;
	v402 = int32(3)
	v403 = v23 + int32(131)
	v405 = v214 + v402
	if v405&v402 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v418 = v403
	v419 = v405
	goto L87
L101:
	;
	goto L102
L102:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))) = uint8(v410)
	if v410 == int32(0) {
		v471 = v403
		goto L82
	} else {
		goto L103
	}
L103:
	;
	v418 = v23 + int32(132)
	v419 = v214 + int32(4)
	goto L87
L104:
	;
	v430 = v418
	v431 = v419
	v432 = v423
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4))) = v432
	v435 = int32(4)
	v436 = v430 + v435
	v439 = v431 + v435
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	v443 = int32(-2139062144)
	if (int32(16843008)-v440|v440)&v443 == v443 {
		v430 = v436
		v431 = v439
		v432 = v440
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v447 = v436
	v448 = v439
	v449 = v440
	goto L83
L107:
	;
	goto L106
L108:
	;
	v476 = v447
	goto L81
L109:
	;
	goto L110
L110:
	;
	v460 = v448 + int32(1)
	v461 = v447
	goto L111
L111:
	;
	v462 = int32(1)
	v463 = v461 + v462
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))) = uint8(v464)
	if v464 != 0 {
		v460 = v460 + v462
		v461 = v463
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v471 = v463
	goto L82
L113:
	;
	goto L112
L114:
	;
	v500 = F__Z14open_table_defP3THDP11TABLE_SHAREj(m, v28, v23+int32(3232), int32(9))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L5
	} else {
		goto L116
	}
L115:
	;
	v624 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v38, v214, v213)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L5
	} else {
		goto L141
	}
L116:
	;
	if v500 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3880, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3876, 4)))
	F__ZN11TABLE_SHARE7destroyEv(m, v23+int32(3232))
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L5
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v23+int32(3232))
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L5
	} else {
		goto L140
	}
L120:
	;
	if base.Ui32(v504) <= base.Ui32(v505) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v673 = int32(0)
	v678 = v244
	goto L16
L122:
	;
	goto L123
L123:
	;
	v521 = v505
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4))) = v521
	v537 = F_my_snprintf(m, v361, int32(16), int32(8428829), v23+int32(112))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L5
	} else {
		goto L126
	}
L125:
	;
	v673 = int32(0)
	v678 = v244
	goto L16
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = v521
	v544 = F_my_snprintf(m, v476, int32(16), int32(8428829), v23+int32(96))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L5
	} else {
		goto L127
	}
L127:
	;
	v550 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v38, v23+int32(656), v23+int32(128))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L5
	} else {
		goto L128
	}
L128:
	;
	if v550 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	if base.Ui32(v521) < base.Ui32(v505) {
		v612 = v550
		goto L115
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v597 = v521 + int32(1)
	if v504 != v597 {
		v521 = v597
		goto L124
	} else {
		goto L139
	}
L132:
	;
	v562 = v521
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4))) = v562
	v578 = F_my_snprintf(m, v361, int32(16), int32(8428829), v23+int32(80))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L5
	} else {
		goto L135
	}
L134:
	;
	v612 = v550
	goto L115
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 4))) = v562
	v585 = F_my_snprintf(m, v476, int32(16), int32(8428829), v23-int32(-64))
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L5
	} else {
		goto L136
	}
L136:
	;
	v591 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v38, v23+int32(128), v23+int32(656))
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L5
	} else {
		goto L137
	}
L137:
	;
	v594 = v562 - int32(1)
	if base.Ui32(v505) <= base.Ui32(v594) {
		v562 = v594
		goto L133
	} else {
		goto L138
	}
L138:
	;
	goto L134
L139:
	;
	goto L125
L140:
	;
	v612 = v486
	goto L115
L141:
	;
	v631 = F__Z15rename_file_extPKcS0_S0_(m, v23+int32(2208), v23+int32(2720), int32(27399392))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L5
	} else {
		goto L142
	}
L142:
	;
	v673 = v612
	v678 = v244
	goto L16
L143:
	;
	if v641 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v643 = m.G1
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643+int32(368))), 0, 4)))
	goto L147
L145:
	;
	v649 = int32(0)
	goto L146
L146:
	;
	v650 = int32(1)
	if l6&int32(8) == int32(0) {
		v673 = v649
		v678 = v650
		goto L16
	} else {
		goto L148
	}
L147:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	v649 = v647
	goto L146
L148:
	;
	if v38 == int32(0) {
		v673 = v649
		v678 = v650
		goto L16
	} else {
		goto L149
	}
L149:
	;
	v663 = F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m, v38, v23+int32(2208), v23+int32(2720), int32(2), int32(0))
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L5
	} else {
		goto L150
	}
L150:
	;
	v673 = v649
	v678 = v650
	goto L16
L151:
	;
	if v38 == int32(0) {
		v767 = v673
		goto L14
	} else {
		goto L157
	}
L152:
	;
	if v673|l6&int32(3) != 0 {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v690 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3304, 4))) = v690
	v693, v693__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(3288), v693, v693__h)
	base.Simd_p_v128_store(m, v23, int32(3272), v693, v693__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3236, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3232, 4))) = int32(8778782)
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 816, 4)))
	v705 = m.T0[v704].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L5
	} else {
		goto L154
	}
L154:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3305, 1))) = uint8(v705)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3304, 1))) = uint8(v705)
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 444, 4)))
	v711 = m.T0[v710].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L5
	} else {
		goto L155
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3264, 4))) = v711
	v714 = F_strlen(m, v711)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3268, 4))) = v714
	v716 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3248, 8))) = v716
	v718 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3256, 8))) = v718
	v720 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3240, 8))) = v720
	v722 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3272, 8))) = v722
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3296, 8))) = v720
	v725 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3280, 8))) = v725
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3288, 8))) = v727
	F__Z14backup_log_ddlPK15backup_log_info(m, v23+int32(3232))
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L5
	} else {
		goto L156
	}
L156:
	;
	v743 = v690
	goto L15
L157:
	;
	v743 = v673
	goto L15
L158:
	;
	v767 = v743
	goto L14
L159:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1904, 8))) = v29
	v825 = base.B2i32(v767 != int32(0))
	goto L8
L160:
	;
	if v767 != int32(54) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v767
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v23 + int32(2208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v23 + int32(2720)
	F_my_error(m, int32(1025), int32(0), v23+int32(16))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L5
	} else {
		goto L168
	}
L162:
	;
	if v767 != int32(131) {
		goto L161
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = v793
	F_my_error(m, int32(1049), int32(0), v23+int32(48))
	mBase = m.M
	v800 = m.ExcPending
	if v800 != 0 {
		goto L5
	} else {
		goto L167
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(8781664)
	F_my_error(m, int32(1235), int32(0), v23+int32(32))
	mBase = m.M
	v792 = m.ExcPending
	if v792 != 0 {
		goto L5
	} else {
		goto L166
	}
L166:
	;
	goto L159
L167:
	;
	goto L159
L168:
	;
	goto L159
}
