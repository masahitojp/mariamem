package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v231 int64
	_ = v231
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v323 int32
	_ = v323
	if l1 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v323 = base.AtomicRmwSub32(m, l0, int32(180), int32(1))
	return int32(0)
L2:
	;
	v11 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v107 = l0 + int32(32)
	v108 = m.G1
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(4))), 0, 4)))
	goto L35
L5:
	;
	v19 = base.AtomicRmwCmpxchg32(m, l0, int32(156), v11, v11+int32(1))
	v20 = base.B2i32(v19 == v11)
	if v20 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v20 == int32(0) {
		goto L1
	} else {
		goto L11
	}
L7:
	;
	if int32(0) <= v19 {
		v11 = v19
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	goto L9
L11:
	;
	v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v29 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))))
	if v28|v29<<(uint(int64(32))%64) == l2 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v50 = base.AtomicLoad32_16u(m, l0, int32(30))
	if v50 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v35 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v35) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v40 = base.AtomicRmwSub32(m, l0, int32(156), int32(1))
	if v40 != int32(-2147483647) {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, l0+int32(32))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	goto L1
L20:
	;
	v55 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, l0, int32(30), v55)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v59 = base.AtomicLoad32_16u(m, l0, int32(178))
	if v59&int32(16) != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if base.Ui32(v83) <= base.Ui32(v82) {
		goto L30
	} else {
		goto L31
	}
L24:
	;
	v64 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
	if v64 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v66 = base.AtomicLoad32_16u(m, l0, int32(30))
	if v66 == int32(0) {
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v79 = base.AtomicRmwOr32_16u(m, l0, int32(178), int32(16))
	goto L23
L28:
	;
	v71 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	if base.Ui32((v71-v66)&int32(65535)) <= base.Ui32(v64) {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l3+int32(20), l3+int32(32), int32(8))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L18
	} else {
		goto L33
	}
L31:
	;
	v93 = v82
	goto L32
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v97 = v94 + v93<<(uint(int32(3))%32)
	v98 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = l0
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v101 + v98
	return l0
L33:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v93 = v92
	goto L32
L34:
	;
	v203 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4)))))
	if v111 == v203 {
		goto L62
	} else {
		goto L63
	}
L35:
	;
	v113 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4)))))
	if v111 != v113 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 2))))
	if v115 != 0 {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v118 = base.AtomicRmwAdd32(m, l0, int32(156), int32(-2147483648))
	if v118 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v107, v118)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L18
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 162, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v121
	v125 = base.AtomicRmwSub32(m, l0, int32(180), int32(1))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v129 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L40
L42:
	;
	return l0
L43:
	;
	goto L42
L44:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v134 = v129 << (uint(int32(3)) % 32)
	v135 = int32(8)
	v136 = v134 - v135
	if v136&v135 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v141 != l0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v154 = v132
	goto L47
L47:
	;
	if v136 == int32(0) {
		goto L43
	} else {
		goto L51
	}
L48:
	;
	v154 = v132 + int32(8)
	goto L47
L49:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	if v143&int32(4) == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = v143 ^ int32(6)
	goto L48
L51:
	;
	v158 = v154
	goto L52
L52:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	if v163 != l0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L43
L54:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(8))), 0, 4)))
	if v179 != l0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v165 = int32(4)
	v166 = v158 + v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v167&v165 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v167 ^ int32(6)
	goto L54
L57:
	;
	v194 = v158 + int32(16)
	if v194 != v132+v134 {
		v158 = v194
		goto L52
	} else {
		goto L60
	}
L58:
	;
	v182 = v158 + int32(12)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v183&int32(4) == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v183 ^ int32(6)
	goto L57
L60:
	;
	goto L53
L61:
	;
	v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v231 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))))
	if v230|v231<<(uint(int64(32))%64) == l2 {
		goto L72
	} else {
		goto L73
	}
L62:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v207 = v205 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v207
	v229 = v207
	goto L61
L63:
	;
	goto L64
L64:
	;
	v209 = int32(0)
	v212 = base.AtomicRmwCmpxchg32(m, v107, v209, v209, int32(3))
	if v212 != 0 {
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v216 = base.AtomicRmwCmpxchg32(m, l0, int32(156), int32(0), int32(-2147483648))
	if v216 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v217 = int32(3)
	v219 = base.AtomicRmwSub32(m, v107, int32(0), v217)
	if v219 == v217 {
		goto L1
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v224 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v224
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4))), uint32(v111))
	v229 = v224
	goto L61
L69:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v107)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L18
	} else {
		goto L70
	}
L70:
	;
	goto L1
L71:
	;
	v259 = base.AtomicLoad32_16u(m, l0, int32(30))
	if v259 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	v237 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v237) {
		goto L71
	} else {
		goto L75
	}
L73:
	;
	v241 = v229
	goto L74
L74:
	;
	v243 = v241 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v243
	if v243 != 0 {
		goto L1
	} else {
		goto L76
	}
L75:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v241 = v240
	goto L74
L76:
	;
	v245 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4))), uint32(v245))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4))), uint32(v245))
	v251 = int32(3)
	v253 = base.AtomicRmwSub32(m, l0, int32(32), v251)
	if v253 == v251 {
		goto L1
	} else {
		goto L77
	}
L77:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v107)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L18
	} else {
		goto L78
	}
L78:
	;
	goto L1
L79:
	;
	v264 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, l0, int32(30), v264)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v268 = base.AtomicLoad32_16u(m, l0, int32(178))
	if v268&int32(16) != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if base.Ui32(v292) <= base.Ui32(v291) {
		goto L89
	} else {
		goto L90
	}
L83:
	;
	v273 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
	if v273 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v275 = base.AtomicLoad32_16u(m, l0, int32(30))
	if v275 == int32(0) {
		goto L82
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v288 = base.AtomicRmwOr32_16u(m, l0, int32(178), int32(16))
	goto L82
L87:
	;
	v280 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	if base.Ui32((v280-v275)&int32(65535)) <= base.Ui32(v273) {
		goto L82
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l3+int32(20), l3+int32(32), int32(8))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L18
	} else {
		goto L92
	}
L90:
	;
	v302 = v291
	goto L91
L91:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v306 = v303 + v302<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4))) = l0
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v310 + int32(1)
	return l0
L92:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v302 = v301
	goto L91
}
func F__Z23buf_unzip_LRU_add_blockP11buf_block_tm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v5 == int32(0) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893678), int32(8701654), int32(628))
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		if v8 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893678), int32(8701654), int32(628))
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740712, 0, 4)))
			v13 = l0 + v12
			if l1 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = int32(0)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740708, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v17
				if v17 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v12)), 4, 4))) = l0
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740708, 0, 4))) = l0
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740704, 0, 4)))
				if v24 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740704, 0, 4))) = l0
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(0)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740704, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v30
				if v30 != 0 {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740712, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v33)), 0, 4))) = l0
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740704, 0, 4))) = l0
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740708, 0, 4)))
				if v39 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740708, 0, 4))) = l0
				}
			}
			v43 = int32(18740700)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740700, 0, 4))) = v45 + int32(1)
			return
		}
	}
}
func F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	v7 = m.G0
	v9 = v7 - int32(656)
	m.G0 = v9
	v11 = F__Z16pars_info_createv(m)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		if v15 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v16 != int32(1) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8780560), int32(8702202), int32(1004))
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if l0 == int32(0) {
					v21 = F__Z10trx_createv(m)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						v23 = v21
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1428, 4))) = int32(8501028)
						F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v11, int32(8699049), int32(12393), l2)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							F__Z18fts_get_table_namePK11fts_table_tPcb(m, l1, v9, int32(0))
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v11, int32(8637282), v9)
								mBase = m.M
								v35 = m.ExcPending
								if v35 != 0 {
									return int32(0)
								} else {
									v37 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, l1, v11, int32(8803243))
									mBase = m.M
									v38 = m.ExcPending
									if v38 != 0 {
										return int32(0)
									} else {
										v39 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v23, v37)
										mBase = m.M
										v40 = m.ExcPending
										if v40 != 0 {
											return int32(0)
										} else {
											F__Z20trx_commit_for_mysqlP5trx_t(m, v23)
											mBase = m.M
											v42 = m.ExcPending
											if v42 != 0 {
												return int32(0)
											} else {
												F__Z14que_graph_freeP10que_fork_t(m, v37)
												mBase = m.M
												v44 = m.ExcPending
												if v44 != 0 {
													return int32(0)
												} else {
													if v39 == int32(0) {
														v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v50 = m.G0
														v51 = int32(16)
														v52 = v50 - v51
														m.G0 = v52
														v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
														v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
														F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_(m, v54, v54+v55<<(uint(int32(3))%32), v52+int32(15))
														mBase = m.M
														m.G0 = v52 + v51
													} else {
													}
													if l0 == int32(0) {
														F__ZN5trx_t4freeEv(m, v23)
														mBase = m.M
														v68 = m.ExcPending
														if v68 != 0 {
															return int32(0)
														} else {
															m.G0 = v9 + int32(656)
															return v39
														}
													} else {
														m.G0 = v9 + int32(656)
														return v39
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v23 = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1428, 4))) = int32(8501028)
					F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v11, int32(8699049), int32(12393), l2)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						F__Z18fts_get_table_namePK11fts_table_tPcb(m, l1, v9, int32(0))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v11, int32(8637282), v9)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								v37 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, l1, v11, int32(8803243))
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return int32(0)
								} else {
									v39 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, v23, v37)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return int32(0)
									} else {
										F__Z20trx_commit_for_mysqlP5trx_t(m, v23)
										mBase = m.M
										v42 = m.ExcPending
										if v42 != 0 {
											return int32(0)
										} else {
											F__Z14que_graph_freeP10que_fork_t(m, v37)
											mBase = m.M
											v44 = m.ExcPending
											if v44 != 0 {
												return int32(0)
											} else {
												if v39 == int32(0) {
													v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v50 = m.G0
													v51 = int32(16)
													v52 = v50 - v51
													m.G0 = v52
													v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
													v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
													F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_(m, v54, v54+v55<<(uint(int32(3))%32), v52+int32(15))
													mBase = m.M
													m.G0 = v52 + v51
												} else {
												}
												if l0 == int32(0) {
													F__ZN5trx_t4freeEv(m, v23)
													mBase = m.M
													v68 = m.ExcPending
													if v68 != 0 {
														return int32(0)
													} else {
														m.G0 = v9 + int32(656)
														return v39
													}
												} else {
													m.G0 = v9 + int32(656)
													return v39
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
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760131), int32(8702202), int32(1003))
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v396 int32
	_ = v396
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27458904), int32(0), 4)))))
	if l4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v396
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l1
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	F_my_qsort(m, v245, v246, int32(8), int32(3307))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L19
	} else {
		goto L58
	}
L3:
	;
	if v17 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403944, 0, 4)))
	v34 = v26
	goto L9
L6:
	;
	v106 = int32(0)
	goto L7
L7:
	;
	if v106 != 0 {
		v396 = int32(1)
		goto L1
	} else {
		goto L25
	}
L8:
	;
	v106 = v94
	goto L7
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v46 = F_strlen(m, v42)
	mBase = m.M
	v53 = v46 + int32(1)
	goto L14
L10:
	;
	v94 = int32(0)
	goto L8
L11:
	;
	v90 = v34 + int32(8)
	if base.Ui32(v90) < base.Ui32(v26+v25<<(uint(int32(3))%32)) {
		v34 = v90
		goto L9
	} else {
		goto L24
	}
L12:
	;
	if v65 == int32(0) {
		goto L11
	} else {
		goto L18
	}
L13:
	;
	goto L12
L14:
	;
	v55 = int32(0)
	if v53 == v55 {
		v65 = v55
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v65 = v60
	goto L13
L16:
	;
	v59 = v53 - int32(1)
	v60 = v59 + v42
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v61 != int32(46) {
		v53 = v59
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v68 = F_strlen(m, v65)
	mBase = m.M
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400472, 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 108, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v31, v65, v68, int32(27399392), v71, int32(0))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	if v75 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v79)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32) int32)(m, l3, v81)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if v84 == int32(0) {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v94 = int32(1)
	goto L8
L24:
	;
	goto L10
L25:
	;
	v110 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3306), int32(1), int32(8), v13)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v112 == int32(0) {
		v396 = v110
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	F_my_qsort(m, v116, v117, int32(4), int32(3305))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	v122 = int32(4)
	v123 = v116 + v122
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if base.Ui32(v123) <= base.Ui32(v125+v126<<(uint(int32(2))%32)-v122) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v133 = v124
	v134 = v116
	v135 = v123
	v140 = v125
	goto L32
L30:
	;
	v224 = v124
	v225 = v116
	v231 = v125
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4))) = (v225-v231)>>(uint(int32(2))%32) + int32(1)
	v396 = v110
	goto L1
L32:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	if v144 == v146 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v224 = v211
	v225 = v212
	v231 = v214
	goto L31
L34:
	;
	v215 = int32(4)
	v216 = v135 + v215
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
	if base.Ui32(v216) <= base.Ui32(v214+v217<<(uint(int32(2))%32)-v215) {
		v133 = v211
		v134 = v212
		v135 = v216
		v140 = v214
		goto L32
	} else {
		goto L57
	}
L35:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if v144 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L37
L37:
	;
	v201 = int32(4)
	v202 = v134 + v201
	if v134 != v135-v201 {
		goto L54
	} else {
		goto L55
	}
L38:
	;
	if v198 == int32(0) {
		v211 = v133
		v212 = v134
		v214 = v140
		goto L34
	} else {
		goto L53
	}
L39:
	;
	v198 = int32(0)
	goto L38
L40:
	;
	goto L41
L41:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v155 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	v198 = v189 - v191
	goto L38
L43:
	;
	v187 = v149
	v189 = int32(0)
	goto L42
L44:
	;
	goto L45
L45:
	;
	v159 = int32(1)
	v163 = v148 + v159
	v164 = v149
	v165 = v144 - v159
	v166 = v155
	goto L47
L46:
	;
	v187 = v183
	v189 = v185
	goto L42
L47:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if v166 != v168 {
		v183 = v164
		v185 = v166
		goto L46
	} else {
		goto L49
	}
L48:
	;
	v183 = v177
	v185 = int32(0)
	goto L46
L49:
	;
	if v168 == int32(0) {
		v183 = v164
		v185 = v166
		goto L46
	} else {
		goto L50
	}
L50:
	;
	if v165 == int32(0) {
		v183 = v164
		v185 = v166
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v174 = int32(1)
	v177 = v164 + v174
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v178 != 0 {
		v163 = v163 + v174
		v164 = v177
		v165 = v165 - v174
		v166 = v178
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	goto L37
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v145
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v209 = v207
	v210 = v208
	goto L56
L55:
	;
	v209 = v133
	v210 = v140
	goto L56
L56:
	;
	v211 = v209
	v212 = v202
	v214 = v210
	goto L34
L57:
	;
	goto L33
L58:
	;
	v253 = F__Z31extension_based_table_discoveryP9st_my_dirPKcPN10handlerton15discovered_listE(m, l2, int32(27399392), l3)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L19
	} else {
		goto L59
	}
L59:
	;
	if v253 != 0 {
		v396 = int32(1)
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v258 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3306), int32(1), int32(8), v13)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L19
	} else {
		goto L61
	}
L61:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v260 == int32(0) {
		v396 = v258
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	F_my_qsort(m, v264, v265, int32(4), int32(3305))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L19
	} else {
		goto L63
	}
L63:
	;
	v270 = int32(4)
	v271 = v264 + v270
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
	if base.Ui32(v271) <= base.Ui32(v273+v274<<(uint(int32(2))%32)-v270) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v281 = v272
	v282 = v264
	v283 = v271
	v288 = v273
	goto L67
L65:
	;
	v372 = v272
	v373 = v264
	v379 = v273
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 4))) = (v373-v379)>>(uint(int32(2))%32) + int32(1)
	v396 = v258
	goto L1
L67:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4)))
	if v292 == v294 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v372 = v359
	v373 = v360
	v379 = v362
	goto L66
L69:
	;
	v363 = int32(4)
	v364 = v283 + v363
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
	if base.Ui32(v364) <= base.Ui32(v362+v365<<(uint(int32(2))%32)-v363) {
		v281 = v359
		v282 = v360
		v283 = v364
		v288 = v362
		goto L67
	} else {
		goto L92
	}
L70:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	if v292 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	goto L72
L72:
	;
	v349 = int32(4)
	v350 = v282 + v349
	if v282 != v283-v349 {
		goto L89
	} else {
		goto L90
	}
L73:
	;
	if v346 == int32(0) {
		v359 = v281
		v360 = v282
		v362 = v288
		goto L69
	} else {
		goto L88
	}
L74:
	;
	v346 = int32(0)
	goto L73
L75:
	;
	goto L76
L76:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	if v303 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	v346 = v337 - v339
	goto L73
L78:
	;
	v335 = v297
	v337 = int32(0)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v307 = int32(1)
	v311 = v296 + v307
	v312 = v297
	v313 = v292 - v307
	v314 = v303
	goto L82
L81:
	;
	v335 = v331
	v337 = v333
	goto L77
L82:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
	if v314 != v316 {
		v331 = v312
		v333 = v314
		goto L81
	} else {
		goto L84
	}
L83:
	;
	v331 = v325
	v333 = int32(0)
	goto L81
L84:
	;
	if v316 == int32(0) {
		v331 = v312
		v333 = v314
		goto L81
	} else {
		goto L85
	}
L85:
	;
	if v313 == int32(0) {
		v331 = v312
		v333 = v314
		goto L81
	} else {
		goto L86
	}
L86:
	;
	v322 = int32(1)
	v325 = v312 + v322
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
	if v326 != 0 {
		v311 = v311 + v322
		v312 = v325
		v313 = v313 - v322
		v314 = v326
		goto L82
	} else {
		goto L87
	}
L87:
	;
	goto L83
L88:
	;
	goto L72
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = v293
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v357 = v355
	v358 = v356
	goto L91
L90:
	;
	v357 = v281
	v358 = v288
	goto L91
L91:
	;
	v359 = v357
	v360 = v350
	v362 = v358
	goto L69
L92:
	;
	goto L68
}
func F__Z23init_global_table_statsv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v1 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396052, 0, 4)))
	v13 = F_my_hash_init2(m, v1, int32(27499280), v1, v5, v7, v1, v1, int32(11814), int32(663), v1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		return
	}
}
func F__Z23initialize_schema_tablePv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v86 int64
	_ = v86
	var v91 int32
	_ = v91
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412556, 0, 4)))
	v16 = F_my_malloc(m, int32(44), int32(48))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v91
L2:
	;
	return int32(0)
L3:
	;
	if v16 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v91 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v16
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	if v25 == int32(0) {
		v91 = v2
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 8))) = int64(-1)
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if v34 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v37 = base.B2i32(v34 == int32(129))
	if v37 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v52 != 0 {
		goto L20
	} else {
		goto L21
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v40
	F__Z15sql_print_errorPKcz(m, int32(8837669), v10)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	F_my_free(m, v16)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L2
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	if v34 == int32(129) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v51 = int32(129)
	goto L19
L18:
	;
	v51 = int32(1)
	goto L19
L19:
	;
	v91 = v51
	goto L1
L20:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v86
	v91 = v2
	goto L1
L21:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if v54 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v61 = v53 + int32(56)
	goto L23
L23:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61-int32(28))), 0, 4)))
	if v68 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L20
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v76 != 0 {
		v61 = v61 + int32(40)
		goto L23
	} else {
		goto L28
	}
L26:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v71 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(11508)
	goto L20
L28:
	;
	goto L24
}
func F__Z23mysql_del_sys_var_chainP7sys_var(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	v3 = int32(27404784)
	v5 = F___pthread_mutex_lock(m, v3)
	mBase = m.M
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l0 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4))) = v7 + int32(1)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v23 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v23)
	goto L1
L5:
	;
	v15 = F_pthread_cond_wait(m, int32(27404808), v3)
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
	if v16 != 0 {
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4))) = v17 - int32(1)
	goto L4
L7:
	;
	goto L6
L8:
	;
	v25 = l0
	goto L11
L9:
	;
	goto L10
L10:
	;
	v34 = int32(27404784)
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
	if v36 != 0 {
		goto L19
	} else {
		goto L20
	}
L11:
	;
	v28 = F_my_hash_delete(m, int32(27470988), v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v31 != 0 {
		v25 = v31
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	v54 = int32(27471056)
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471056, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471056, 0, 8))) = v56 + int64(1)
	return
L17:
	;
	v53 = F___pthread_mutex_unlock(m, v34)
	mBase = m.M
	goto L16
L18:
	;
	v51 = F_pthread_cond_signal(m, int32(27404808))
	mBase = m.M
	goto L17
L19:
	;
	v37 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v37)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	if v39 != 0 {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v40 = F___pthread_mutex_lock(m, v34)
	mBase = m.M
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
	v43 = v41 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v43
	if v43 != 0 {
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L17
L23:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
	if v45 == int32(0) {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L18
}
func F__Z23page_zip_write_node_ptrP11buf_block_tPhmmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v157 int64
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v185 int32
	_ = v185
	var v190 int64
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(42))), 0, 2))))
	v17 = base.AtomicLoad32_16u(m, l0, int32(178))
	v18 = int32(4)
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v18)), 0, 2))))
	v21 = l1 + l2
	v23 = v21 - v18
	v24 = int32(8)
	v25 = base.I32_rotr(l3, v24)
	v33 = v25 ^ int32(base.Ui32((l3^base.I32_rotr(l3, int32(16)))&int32(-16711936))>>(uint(v24)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v33
	v38 = v17 & int32(7)
	if v38 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	v99 = int32(0)
	v100 = base.B2i32(v98 == v99)
	if v100 == v99 {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v41 = int32(512) << (uint(v38) % 32)
	goto L5
L4:
	;
	v41 = int32(0)
	goto L5
L5:
	;
	v42 = int32(9)
	v44 = int32(7)
	v58 = v12 + (v41 - (v15<<(uint(v42)%32)|int32(base.Ui32(v15)>>(uint(v44)%32)))&int32(65534)) - (v20<<(uint(v44)%32)|int32(base.Ui32(v20)>>(uint(v42)%32)))&int32(32764)
	v60 = v58 + int32(8)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v61 != v33&int32(255) {
		v96 = v23
		v97 = v60
		v98 = v18
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 1))))
	if v65 != int32(base.Ui32(v33)>>(uint(int32(8))%32))&int32(255) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v73 = int32(3)
	v96 = v21 - v73
	v97 = v58 + int32(9)
	v98 = v73
	goto L2
L8:
	;
	goto L9
L9:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2, 1))))
	if v76 != int32(base.Ui32(v33)>>(uint(int32(16))%32))&int32(255) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v82 = int32(2)
	v96 = v21 - v82
	v97 = v58 + int32(10)
	v98 = v82
	goto L2
L11:
	;
	goto L12
L12:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 3, 1))))
	if v87 == int32(base.Ui32(v25)>>(uint(int32(24))%32)) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v93 = int32(1)
	v96 = v21 - v93
	v97 = v58 + int32(11)
	v98 = v93
	goto L2
L14:
	;
	base.MemoryCopy(m, v97, v96, v98)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v111) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v185&int32(1) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L18:
	;
	v114 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v114))
	goto L17
L19:
	;
	goto L20
L20:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v119 = v117 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v119)
	if v117&int32(3) == int32(1) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L17
L22:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v125 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v133 = v130
	v134 = v125 << (uint(int32(3)) % 32)
	goto L24
L24:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v137 != l0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L21
L26:
	;
	v169 = int32(8)
	v172 = v134 - v169
	if v172 != 0 {
		v133 = v133 + v169
		v134 = v172
		goto L24
	} else {
		goto L34
	}
L27:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(4))), 0, 4)))
	if v141&int32(6) == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	if v141&int32(16) != 0 {
		goto L21
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(4))), 0, 4))) = v141 | int32(16)
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v153&int32(8) != 0 {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	v157 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v157) < base.Ui64(int64(2)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v165 = int32(8)
	goto L33
L32:
	;
	v165 = int32(0)
	goto L33
L33:
	;
	v166 = v158&int32(247) | v165
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v166)
	goto L17
L34:
	;
	goto L25
L35:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v195 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v190, l0, v98, int32(1), (v97-v106)&int32(65535))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v208 = v58 + int32(12) - v106
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v208)
	goto L1
L38:
	;
	return
L39:
	;
	if v100 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryCopy(m, v195, v97, v98)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 516, 4))) = v195 + v98 - v200 - int32(8)
	goto L37
}
func F__Z23thd_init_client_charsetP3THDj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18544884, 0, 1))))
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v173
L2:
	;
	v64 = int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
	if v65 == v64 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v17 = F_get_charset(m, l1, int32(0))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401380, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4))) = v23
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27401364, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 8))) = v26
	v28 = int32(0)
	v29 = m.G0
	v30 = int32(16)
	v31 = v29 - v30
	m.G0 = v31
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v38 = v31 + int32(12)
	v39 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v28, v34, v36, v38)
	mBase = m.M
	v40 = int32(1)
	v41 = v39 ^ v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10456, 1))) = uint8(v41)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v48 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v28, v44, v45, v38)
	mBase = m.M
	v50 = v48 ^ v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10457, 1))) = uint8(v50)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2480, 4)))
	v57 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v28, v53, v54, v38)
	mBase = m.M
	v59 = v57 ^ v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10458, 1))) = uint8(v59)
	m.G0 = v31 + v30
	goto L9
L6:
	;
	return int32(0)
L7:
	;
	if v17 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v173 = v3
	goto L1
L10:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	if v80&int32(32) == int32(0) {
		v122 = v17
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v68 != int32(17) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8448656)
	F_my_error(m, int32(1231), int32(0), v12)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L6
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	v173 = v64
	goto L1
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7400, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4))) = v122
	v134 = int32(0)
	v135 = m.G0
	v136 = int32(16)
	v137 = v135 - v136
	m.G0 = v137
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v144 = v137 + int32(12)
	v145 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v134, v140, v142, v144)
	mBase = m.M
	v146 = int32(1)
	v147 = v145 ^ v146
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10456, 1))) = uint8(v147)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v154 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v134, v150, v151, v144)
	mBase = m.M
	v156 = v154 ^ v146
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10457, 1))) = uint8(v156)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2480, 4)))
	v163 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v134, v159, v160, v144)
	mBase = m.M
	v165 = v163 ^ v146
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10458, 1))) = uint8(v165)
	m.G0 = v137 + v136
	goto L31
L17:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401520, 0, 4)))
	if v86 <= int32(0) {
		v122 = v17
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v93 = v86 - int32(1)
	v95 = v3
	goto L19
L19:
	;
	v102 = int32(base.Ui32(v93+v95) >> (uint(int32(1)) % 32))
	v104 = v102 << (uint(int32(3)) % 32)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(27400680))), 776, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v68 != v108 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(27401456))), 4, 4)))
	v122 = v120
	goto L16
L21:
	;
	v112 = base.B2i32(base.Ui32(v108) < base.Ui32(v68))
	if base.Ui32(v108) < base.Ui32(v68) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	v113 = v102 + int32(1)
	goto L26
L25:
	;
	v113 = v95
	goto L26
L26:
	;
	if base.Ui32(v108) < base.Ui32(v68) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v116 = v93
	goto L29
L28:
	;
	v116 = v102 - int32(1)
	goto L29
L29:
	;
	if v113 <= v116 {
		v93 = v116
		v95 = v113
		goto L19
	} else {
		goto L30
	}
L30:
	;
	v122 = v17
	goto L16
L31:
	;
	v173 = int32(0)
	goto L1
}
