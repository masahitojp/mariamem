package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	v5 = m.G0
	goto L5
L1:
	;
	return
L2:
	;
	goto L125
L3:
	;
	goto L109
L4:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 57, 1))))
	if v193&int32(1) == int32(0) {
		goto L3
	} else {
		goto L107
	}
L5:
	;
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v6&int32(8) != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v190 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	if v190 != 0 {
		v191 = v190
		goto L4
	} else {
		goto L106
	}
L7:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L104
	} else {
		goto L105
	}
L8:
	;
	if v30 == int32(0) {
		v148 = l1
		goto L65
	} else {
		goto L66
	}
L9:
	;
	goto L12
L10:
	;
	goto L11
L11:
	;
	goto L22
L12:
	;
	v9 = int32(27587584)
	goto L18
L15:
	;
	goto L8
L16:
	;
	v30 = v28
	goto L15
L17:
	;
	v28 = int32(10)
	goto L16
L18:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	switch v16&int32(2147483647) - int32(2147483646) {
	case 0:
		v28 = int32(6)
		goto L16
	case 1:
		goto L17
	default:
		goto L20
	}
L19:
	;
	v30 = int32(0)
	goto L15
L20:
	;
	v24 = base.AtomicRmwCmpxchg32(m, v9, int32(0), v16, v16+int32(1))
	if v24 != v16 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v36 = int32(0)
	v40 = base.AtomicRmwCmpxchg32(m, int32(27587584), v36, v36, int32(2147483647))
	goto L26
L23:
	;
	if v40 != 0 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	goto L23
L26:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	goto L49
L30:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 57, 1))))
	if v68&int32(1) == int32(0) {
		goto L29
	} else {
		goto L47
	}
L31:
	;
	if v53 != 0 {
		goto L42
	} else {
		goto L43
	}
L32:
	;
	v46 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	goto L35
L33:
	;
	goto L34
L34:
	;
	v59 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	v67 = v59
	goto L30
L35:
	;
	v49 = int32(0)
	v53 = base.AtomicRmwCmpxchg32(m, int32(27587584), v49, v49, int32(2147483647))
	goto L39
L38:
	;
	goto L31
L39:
	;
	goto L41
L41:
	;
	goto L38
L42:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L7
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v64 = F___pthread_mutex_lock(m, int32(27587712))
	mBase = m.M
	v66 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	if v66 != 0 {
		v67 = v66
		goto L30
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	goto L29
L47:
	;
	F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m, v67)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	goto L29
L49:
	;
	v76 = int32(27587584)
	goto L53
L52:
	;
	goto L1
L53:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v88 = int32(1)
	v92 = v87 & int32(2147483647)
	if v92 != v88 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v99 != 0 {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	v95 = v87 - v88
	goto L57
L56:
	;
	v95 = int32(0)
	goto L57
L57:
	;
	if v92 != int32(2147483647) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v99 = v95
	goto L60
L59:
	;
	v99 = int32(0)
	goto L60
L60:
	;
	v101 = base.AtomicRmwCmpxchg32(m, v76, int32(0), v87, v99)
	if v101 != v87 {
		goto L53
	} else {
		goto L61
	}
L61:
	;
	goto L54
L62:
	;
	goto L52
L63:
	;
	v103 = int32(0)
	if base.B2i32(v86 == v103)&base.B2i32(v103 <= v87) != 0 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	F___wasilibc_futex_wake_wasix(m, v76, v92)
	mBase = m.M
	goto L62
L65:
	;
	goto L82
L66:
	;
	v115 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	goto L67
L67:
	;
	v116 = int32(27587584)
	goto L73
L68:
	;
	if v137 != 0 {
		goto L77
	} else {
		goto L78
	}
L70:
	;
	goto L68
L71:
	;
	v137 = v135
	goto L70
L72:
	;
	v135 = int32(10)
	goto L71
L73:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	switch v123&int32(2147483647) - int32(2147483646) {
	case 0:
		v135 = int32(6)
		goto L71
	case 1:
		goto L72
	default:
		goto L75
	}
L74:
	;
	v137 = int32(0)
	goto L70
L75:
	;
	v131 = base.AtomicRmwCmpxchg32(m, v116, int32(0), v123, v123+int32(1))
	if v131 != v123 {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27587584))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L7
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v145 = F___pthread_mutex_lock(m, int32(27587712))
	mBase = m.M
	v147 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	if v147 != 0 {
		v148 = v147
		goto L65
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	goto L2
L82:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 40, 4)))
	v152 = v150 + int32(280)
	v154 = int32(0)
	v158 = base.AtomicRmwCmpxchg32(m, v152, v154, v154, int32(2147483647))
	goto L86
L83:
	;
	if v158 != 0 {
		goto L90
	} else {
		goto L91
	}
L85:
	;
	goto L83
L86:
	;
	goto L88
L88:
	;
	goto L85
L89:
	;
	if v170 != 0 {
		goto L100
	} else {
		goto L101
	}
L90:
	;
	v164 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	goto L93
L91:
	;
	goto L92
L92:
	;
	v176 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(128), 4)))))
	v191 = v176
	goto L4
L93:
	;
	v166 = int32(0)
	v170 = base.AtomicRmwCmpxchg32(m, v152, v166, v166, int32(2147483647))
	goto L97
L96:
	;
	goto L89
L97:
	;
	goto L99
L99:
	;
	goto L96
L100:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v152)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L7
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v180 = F___pthread_mutex_lock(m, int32(27587712))
	mBase = m.M
	goto L6
L103:
	;
	goto L102
L104:
	;
	return
L105:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L106:
	;
	goto L3
L107:
	;
	F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m, v191)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L104
	} else {
		goto L108
	}
L108:
	;
	goto L3
L109:
	;
	goto L113
L110:
	;
	goto L2
L112:
	;
	goto L110
L113:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v213 = int32(1)
	v217 = v212 & int32(2147483647)
	if v217 != v213 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v224 != 0 {
		goto L122
	} else {
		goto L123
	}
L115:
	;
	v220 = v212 - v213
	goto L117
L116:
	;
	v220 = int32(0)
	goto L117
L117:
	;
	if v217 != int32(2147483647) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v224 = v220
	goto L120
L119:
	;
	v224 = int32(0)
	goto L120
L120:
	;
	v226 = base.AtomicRmwCmpxchg32(m, v152, int32(0), v212, v224)
	if v226 != v212 {
		goto L113
	} else {
		goto L121
	}
L121:
	;
	goto L114
L122:
	;
	goto L112
L123:
	;
	v228 = int32(0)
	if base.B2i32(v211 == v228)&base.B2i32(v228 <= v212) != 0 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	F___wasilibc_futex_wake_wasix(m, v152, v217)
	mBase = m.M
	goto L122
L125:
	;
	v240 = int32(27587584)
	goto L129
L126:
	;
	goto L1
L128:
	;
	goto L126
L129:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v252 = int32(1)
	v256 = v251 & int32(2147483647)
	if v256 != v252 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v263 != 0 {
		goto L138
	} else {
		goto L139
	}
L131:
	;
	v259 = v251 - v252
	goto L133
L132:
	;
	v259 = int32(0)
	goto L133
L133:
	;
	if v256 != int32(2147483647) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v263 = v259
	goto L136
L135:
	;
	v263 = int32(0)
	goto L136
L136:
	;
	v265 = base.AtomicRmwCmpxchg32(m, v240, int32(0), v251, v263)
	if v265 != v251 {
		goto L129
	} else {
		goto L137
	}
L137:
	;
	goto L130
L138:
	;
	goto L128
L139:
	;
	v267 = int32(0)
	if base.B2i32(v250 == v267)&base.B2i32(v267 <= v251) != 0 {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	F___wasilibc_futex_wake_wasix(m, v240, v256)
	mBase = m.M
	goto L138
}
func F__ZN10lock_sys_t7wr_lockEv(m *base.Module) {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	v5 = int32(0)
	v9 = base.AtomicRmwCmpxchg32(m, int32(27587584), v5, v5, int32(2147483647))
	if v9 != 0 {
		F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
