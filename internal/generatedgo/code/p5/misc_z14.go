package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z14buf_flush_waityb(m *base.Module, l0 int64, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15 int64
	_ = v15
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v36 int64
	_ = v36
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v206 int64
	_ = v206
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int64
	_ = v309
	var v312 int64
	_ = v312
	var v315 int64
	_ = v315
	var v318 int64
	_ = v318
	var v322 int32
	_ = v322
	var v325 int64
	_ = v325
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int64
	_ = v337
	var v341 int64
	_ = v341
	v7 = m.G0
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v42 = l0
	v45 = v41
	goto L14
L2:
	;
	v41 = int32(2)
	goto L1
L3:
	;
	v41 = int32(1)
	goto L1
L4:
	;
	v41 = int32(0)
	goto L1
L5:
	;
	v11 = int32(0)
	v12 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v15 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	if v12+v15&int64(8589934591) == l0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v21 = int32(0)
	v22 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746404, 0, 4)))
	if v26 < v21 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v36 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8)))))
	if base.Ui64(v36) < base.Ui64(l0) {
		goto L3
	} else {
		goto L13
	}
L9:
	;
	v29 = int64(8)
	goto L11
L10:
	;
	v29 = int64(0)
	goto L11
L11:
	;
	if l0 == v22+v29+int64(16) {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	goto L2
L14:
	;
	goto L18
L16:
	;
	v42 = v341
	v45 = int32(0)
	goto L14
L17:
	;
	v42 = v337
	v45 = int32(2)
	goto L14
L18:
	;
	switch v45 {
	case 0:
		goto L27
	case 1:
		goto L26
	default:
		goto L25
	}
L19:
	;
	if l1 == int32(0) {
		v341 = v42
		goto L16
	} else {
		goto L121
	}
L20:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L119
	} else {
		goto L120
	}
L21:
	;
	v219 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(0))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L20
	} else {
		goto L90
	}
L22:
	;
	v163 = int32(0)
	base.AtomicStore32_8(m, int32(18742592), v163, v163)
	v166 = int32(18742600)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 0, 4)))
	if v168 == v163 {
		goto L77
	} else {
		goto L78
	}
L23:
	;
	goto L60
L24:
	;
	if base.Ui64(v52) <= base.Ui64(v48) {
		goto L47
	} else {
		goto L48
	}
L25:
	;
	goto L31
L26:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8))), uint64(v42))
	v337 = v42
	goto L17
L27:
	;
	v48 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, v42)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	v52 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8)))))
	if base.Ui64(v42) <= base.Ui64(v48) {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	if base.Ui64(v42) <= base.Ui64(v52) {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	v45 = int32(1)
	goto L14
L31:
	;
	v59 = int32(27746216)
	goto L35
L34:
	;
	goto L22
L35:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v71 = int32(1)
	v75 = v70 & int32(2147483647)
	if v75 != v71 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v82 != 0 {
		goto L44
	} else {
		goto L45
	}
L37:
	;
	v78 = v70 - v71
	goto L39
L38:
	;
	v78 = int32(0)
	goto L39
L39:
	;
	if v75 != int32(2147483647) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v82 = v78
	goto L42
L41:
	;
	v82 = int32(0)
	goto L42
L42:
	;
	v84 = base.AtomicRmwCmpxchg32(m, v59, int32(0), v70, v82)
	if v84 != v70 {
		goto L35
	} else {
		goto L43
	}
L43:
	;
	goto L36
L44:
	;
	goto L34
L45:
	;
	v86 = int32(0)
	if base.B2i32(v69 == v86)&base.B2i32(v86 <= v70) != 0 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	F___wasilibc_futex_wake_wasix(m, v59, v75)
	mBase = m.M
	goto L44
L47:
	;
	v97 = int64(0)
	v98 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8))), uint64(v97))
	v100 = int32(18742696)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 0, 4)))
	if v102 == v98 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	return
L50:
	;
	goto L49
L51:
	;
	v106 = F___private_cond_signal(m, v100, int32(-1))
	mBase = m.M
	goto L50
L52:
	;
	goto L53
L53:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 12, 4)))
	if v107 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v109 = int32(18742704)
	goto L57
L55:
	;
	goto L56
L56:
	;
	goto L50
L57:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742704, 0, 4)))
	v116 = base.AtomicRmwCmpxchg32(m, v109, int32(0), v112, v112+int32(1))
	if v112 != v116 {
		goto L57
	} else {
		goto L59
	}
L58:
	;
	F___wasilibc_futex_wake_wasix(m, v109, int32(2147483647))
	mBase = m.M
	goto L56
L59:
	;
	goto L58
L60:
	;
	v126 = int32(27746216)
	goto L64
L63:
	;
	goto L21
L64:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v138 = int32(1)
	v142 = v137 & int32(2147483647)
	if v142 != v138 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v149 != 0 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	v145 = v137 - v138
	goto L68
L67:
	;
	v145 = int32(0)
	goto L68
L68:
	;
	if v142 != int32(2147483647) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v149 = v145
	goto L71
L70:
	;
	v149 = int32(0)
	goto L71
L71:
	;
	v151 = base.AtomicRmwCmpxchg32(m, v126, int32(0), v137, v149)
	if v151 != v137 {
		goto L64
	} else {
		goto L72
	}
L72:
	;
	goto L65
L73:
	;
	goto L63
L74:
	;
	v153 = int32(0)
	if base.B2i32(v136 == v153)&base.B2i32(v153 <= v137) != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	F___wasilibc_futex_wake_wasix(m, v126, v142)
	mBase = m.M
	goto L73
L76:
	;
	v193 = int32(0)
	v194 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569460), int32(0), 4)))))
	if v194&int32(67108864) == v193 {
		goto L86
	} else {
		goto L87
	}
L77:
	;
	v172 = F___private_cond_signal(m, v166, int32(1))
	mBase = m.M
	goto L76
L78:
	;
	goto L79
L79:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742600, 12, 4)))
	if v173 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v175 = int32(18742608)
	goto L83
L81:
	;
	goto L82
L82:
	;
	goto L76
L83:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742608, 0, 4)))
	v182 = base.AtomicRmwCmpxchg32(m, v175, int32(0), v178, v178+int32(1))
	if v178 != v182 {
		goto L83
	} else {
		goto L85
	}
L84:
	;
	F___wasilibc_futex_wake_wasix(m, v175, int32(1))
	mBase = m.M
	goto L82
L85:
	;
	goto L84
L86:
	;
	v215 = F___pthread_cond_timedwait(m, int32(18742696), int32(18742528), int32(0))
	mBase = m.M
	goto L89
L87:
	;
	v199 = int32(27556232)
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27556232, 0, 8)))
	v203 = v201 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27556232, 0, 8))) = v203
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27556240, 0, 8)))
	if v201 < v206 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27556240, 0, 8))) = v203
	goto L86
L89:
	;
	goto L21
L90:
	;
	goto L91
L91:
	;
	v223 = int32(27746216)
	v226 = F___pthread_rwlock_trywrlock(m, v223)
	mBase = m.M
	if v226 != int32(10) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	v296 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	goto L19
L94:
	;
	goto L92
L95:
	;
	goto L94
L96:
	;
	v231 = int32(-100)
	goto L97
L97:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v233 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v246 = F___pthread_rwlock_trywrlock(m, v223)
	mBase = m.M
	if v246 != int32(10) {
		goto L95
	} else {
		goto L105
	}
L99:
	;
	goto L98
L100:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v236 != 0 {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v237 = base.AtomicFence(m)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v238 == int32(0) {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v241 != 0 {
		goto L99
	} else {
		goto L103
	}
L103:
	;
	v242 = base.AtomicFence(m)
	v244 = v231 + int32(2)
	if v244 != 0 {
		v231 = v244
		goto L97
	} else {
		goto L104
	}
L104:
	;
	goto L99
L105:
	;
	goto L106
L106:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v252 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L95
L108:
	;
	v286 = F___pthread_rwlock_trywrlock(m, v223)
	mBase = m.M
	if v286 == int32(10) {
		goto L106
	} else {
		goto L118
	}
L109:
	;
	goto L110
L110:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v262 = base.AtomicRmwCmpxchg32(m, v223, int32(4), v258, v258+int32(1))
	if v258 != v262 {
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v265 = v252 | int32(-2147483648)
	v267 = base.AtomicRmwCmpxchg32(m, v223, int32(0), v252, v265)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v269 = F___timedwait(m, v223, v265)
	mBase = m.M
	goto L113
L112:
	;
	goto L111
L113:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v277 = base.AtomicRmwCmpxchg32(m, v223, int32(4), v273, v273-int32(1))
	if v273 != v277 {
		goto L113
	} else {
		goto L115
	}
L114:
	;
	if v269 == int32(0) {
		goto L108
	} else {
		goto L116
	}
L115:
	;
	goto L114
L116:
	;
	if v269 != int32(27) {
		goto L95
	} else {
		goto L117
	}
L117:
	;
	goto L108
L118:
	;
	goto L107
L119:
	;
	return
L120:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L121:
	;
	v308 = int32(0)
	v309 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v312 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v315 = v309 + v312&int64(8589934591)
	v318 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746404, 0, 4)))
	if v322 < v308 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v325 = int64(8)
	goto L124
L123:
	;
	v325 = int64(0)
	goto L124
L124:
	;
	if v315 == v318+v325+int64(16) {
		v341 = v315
		goto L16
	} else {
		goto L125
	}
L125:
	;
	v331 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27618920), int32(0), 8))), uint64(v315))
	v334 = int32(1)
	base.AtomicStore32_8(m, int32(27746204), v331, v334)
	v337 = v315
	goto L17
}
func F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v113 int64
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int64
	_ = v118
	var v129 int64
	_ = v129
	var v132 int64
	_ = v132
	var v133 int32
	_ = v133
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v145 int64
	_ = v145
	var v147 int64
	_ = v147
	var v149 int64
	_ = v149
	var v153 int64
	_ = v153
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v11 == int32(2) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v106 = v14
		v107 = v15
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v16|v17 == int32(0) {
			v58 = int32(0)
		} else {
			v25 = int32(31)
			v30 = v16*int32(365) + v17*v25 + v18 - v25
			if base.Ui32(v17) <= base.Ui32(int32(2)) {
				v42 = v16 - int32(1)
				v43 = v30
			} else {
				v40 = base.I32_div_s(v17<<(uint(int32(2))%32)+int32(23), int32(-10))
				v42 = v16
				v43 = v30 + v40
			}
			v45 = base.I32_div_s(v42, int32(4))
			v48 = base.I32_div_s(v42, int32(100))
			v49 = int32(3)
			v54 = base.I32_div_s(v48*v49+v49, int32(-4))
			v58 = v45 + v43 + v54
		}
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		if v59 == int32(2) {
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v106 = v58
			v107 = v62
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v63|v64 == int32(0) {
				v105 = int32(0)
			} else {
				v72 = int32(31)
				v77 = v63*int32(365) + v64*v72 + v65 - v72
				if base.Ui32(v64) <= base.Ui32(int32(2)) {
					v89 = v63 - int32(1)
					v90 = v77
				} else {
					v87 = base.I32_div_s(v64<<(uint(int32(2))%32)+int32(23), int32(-10))
					v89 = v63
					v90 = v77 + v87
				}
				v92 = base.I32_div_s(v89, int32(4))
				v95 = base.I32_div_s(v89, int32(100))
				v96 = int32(3)
				v101 = base.I32_div_s(v95*v96+v96, int32(-4))
				v105 = v92 + v90 + v101
			}
			v106 = v58
			v107 = v105
		}
	}
	v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v109 = base.I64_extend_i32_s(l2)
	v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v115 = int32(60)
	v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v129 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v132 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v141 = int64(1000000)
	v143 = v108 - v109*v110 + (v113+(base.I64_extend_i32_u(v114*v115)+(v118*int64(3600)+base.I64_extend_i32_s(v106-l2*v107)*int64(86400)))+(v129*int64(-3600)-(v132+base.I64_extend_i32_u(v133*v115)))*v109)*v141
	v144 = int64(63)
	v145 = v143 >> (uint(v144) % 64)
	v147 = v143 ^ v145 - v145
	v149 = base.I64_div_u_s(v147, v141)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v149
	v153 = v147 - v149*v141
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = uint32(v153)
	return base.I32_wrap_i64(int64(base.Ui64(v143) >> (uint(v144) % 64)))
}
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	F_init_alloc_root(m, l0, l1, l2, l3, l4)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(11762)
		return
	}
}
func F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int64
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int64
	_ = v181
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int64
	_ = v212
	var v215 int64
	_ = v215
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v236 int64
	_ = v236
	var v244 int64
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v258 int64
	_ = v258
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v400 int32
	_ = v400
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v611 int32
	_ = v611
	var v621 int32
	_ = v621
	var v631 int32
	_ = v631
	var v640 int32
	_ = v640
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v272&l0 != 0 {
		goto L92
	} else {
		goto L93
	}
L2:
	;
	v11 = int64(0)
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v130 = int64(0)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v138 <= int32(0) {
		goto L44
	} else {
		goto L45
	}
L5:
	;
	v272 = v129
	goto L1
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
	v129 = int32(2)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v22 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v61
	if v20 <= int32(0) {
		v116 = v20
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v61 = v11
	v62 = v21
	goto L9
L11:
	;
	goto L12
L12:
	;
	v27 = v22 + int32(9)
	v30 = v11
	v31 = v21
	goto L13
L13:
	;
	if base.Ui64(v30) <= base.Ui64(int64(18446744072)) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v61 = v53
	v62 = v49
	goto L9
L15:
	;
	v49 = v31 + int32(4)
	v53 = base.I64_extend_i32_s(v47) + v30*int64(1000000000)
	v54 = int32(9)
	v55 = v27 - v54
	if v54 < v55 {
		v27 = v55
		v30 = v53
		v31 = v49
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v47 = v37
	goto L15
L17:
	;
	goto L18
L18:
	;
	if v30 == int64(18446744073) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v40 < int32(709551616) {
		v47 = v40
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(-1)
	v129 = int32(2)
	goto L5
L22:
	;
	goto L21
L23:
	;
	goto L14
L24:
	;
	v129 = base.B2i32(int32(0) < v116)
	goto L5
L25:
	;
	v69 = v62
	v74 = v20
	goto L26
L26:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v77 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	switch l4 - int32(1) {
	case 0:
		goto L34
	case 1:
		goto L35
	case 2:
		goto L33
	default:
		v116 = v87
		goto L24
	}
L28:
	;
	v82 = int32(9)
	v85 = v74 - v82
	if v82 < v74 {
		v69 = v69 + int32(4)
		v74 = v85
		goto L26
	} else {
		goto L31
	}
L29:
	;
	v87 = v74
	goto L30
L30:
	;
	goto L27
L31:
	;
	v87 = v85
	goto L30
L32:
	;
	if v61 == int64(-1) {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	if v77 == int32(0) {
		v116 = v87
		goto L24
	} else {
		goto L38
	}
L34:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if (int32(6)-base.I32_wrap_i64(v61)&int32(1))*int32(100000000) <= v94 {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if int32(499999999) < v91 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v116 = v87
	goto L24
L37:
	;
	v116 = v87
	goto L24
L38:
	;
	goto L32
L39:
	;
	v129 = int32(2)
	goto L5
L40:
	;
	goto L41
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v61 + int64(1)
	v116 = v87
	goto L24
L42:
	;
	v272 = v271
	goto L1
L43:
	;
	if v136 <= int32(0) {
		v244 = v181
		v247 = v136
		goto L61
	} else {
		goto L62
	}
L44:
	;
	v181 = v130
	v182 = v137
	goto L43
L45:
	;
	goto L46
L46:
	;
	v146 = v130
	v147 = v137
	v148 = v138 + int32(9)
	goto L47
L47:
	;
	if int64(-9223372035) <= v146 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v181 = v173
	v182 = v169
	goto L43
L49:
	;
	v169 = v147 + int32(4)
	v173 = v146*int64(1000000000) - base.I64_extend_i32_s(v167)
	v174 = int32(9)
	v175 = v148 - v174
	if v174 < v175 {
		v146 = v173
		v147 = v169
		v148 = v175
		goto L47
	} else {
		goto L60
	}
L50:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v167 = v154
	goto L49
L51:
	;
	goto L52
L52:
	;
	if v146 == int64(-9223372036) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v157 < int32(854775809) {
		v167 = v157
		goto L49
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v163 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	v164 = int64(-9223372036854775807 - 1)
	goto L59
L58:
	;
	v164 = int64(9223372036854775807)
	goto L59
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v164
	v271 = int32(2)
	goto L42
L60:
	;
	goto L48
L61:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v250 != 0 {
		goto L86
	} else {
		goto L87
	}
L62:
	;
	v194 = v182
	v195 = v136
	goto L63
L63:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v198 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	switch l4 - int32(1) {
	case 0:
		goto L73
	case 1:
		goto L70
	case 2:
		goto L72
	case 3:
		goto L71
	default:
		v244 = v181
		v247 = v208
		goto L61
	}
L65:
	;
	v203 = int32(9)
	v206 = v195 - v203
	if v203 < v195 {
		v194 = v194 + int32(4)
		v195 = v206
		goto L63
	} else {
		goto L68
	}
L66:
	;
	v208 = v195
	goto L67
L67:
	;
	goto L64
L68:
	;
	v208 = v206
	goto L67
L69:
	;
	if v181 == int64(-9223372036854775807-1) {
		goto L80
	} else {
		goto L81
	}
L70:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v228 < int32(500000000) {
		v244 = v181
		v247 = v208
		goto L61
	} else {
		goto L79
	}
L71:
	;
	if v198 == int32(0) {
		v244 = v181
		v247 = v208
		goto L61
	} else {
		goto L77
	}
L72:
	;
	if v198 == int32(0) {
		v244 = v181
		v247 = v208
		goto L61
	} else {
		goto L75
	}
L73:
	;
	v212 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))))
	v215 = base.I64_rem_s(v181, int64(2))
	if (int64(6)-v215)*int64(100000000) <= v212 {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v244 = v181
	v247 = v208
	goto L61
L75:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v222 == int32(0) {
		goto L69
	} else {
		goto L76
	}
L76:
	;
	v244 = v181
	v247 = v208
	goto L61
L77:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v227 != 0 {
		goto L69
	} else {
		goto L78
	}
L78:
	;
	v244 = v181
	v247 = v208
	goto L61
L79:
	;
	goto L69
L80:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v235 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	v244 = v181 - int64(1)
	v247 = v208
	goto L61
L83:
	;
	v236 = int64(-9223372036854775807 - 1)
	goto L85
L84:
	;
	v236 = int64(9223372036854775807)
	goto L85
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v236
	v271 = int32(2)
	goto L42
L86:
	;
	if v250 != 0 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	if v244 != int64(-9223372036854775807-1) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(9223372036854775807)
	v271 = int32(2)
	goto L42
L89:
	;
	v258 = v244
	goto L91
L90:
	;
	v258 = int64(0) - v244
	goto L91
L91:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v258
	v271 = base.B2i32(int32(0) < v247)
	goto L42
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(83)
	v276 = int32(16)
	v277 = v9 + v276
	v279 = v9 + int32(12)
	v280 = int32(0)
	v291 = m.G0
	v293 = v291 - v276
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v299 = base.I32_rem_s(v295-int32(1), int32(9))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v276)), 0, 4)))
	if v295 == v280 {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	goto L94
L94:
	;
	m.G0 = v9 + int32(112)
	return v272
L95:
	;
	if l2 != 0 {
		goto L216
	} else {
		goto L217
	}
L96:
	;
	v425 = v414 & int32(65535)
	if int32(0)-v425 == v294 {
		goto L121
	} else {
		goto L122
	}
L97:
	;
	v414 = int32(0)
	v419 = v302
	goto L96
L98:
	;
	goto L99
L99:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	if v306 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v365 = base.I32_rem_u_s((v352-int32(1))&int32(65535), int32(9))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365<<(uint(int32(2))%32))), 16037152, 4)))
	if v356 < v368 {
		goto L115
	} else {
		goto L116
	}
L101:
	;
	v352 = v295
	v354 = v302
	v356 = v306
	goto L100
L102:
	;
	goto L103
L103:
	;
	v308 = v302 + int32(4)
	v311 = v295 + (v299 ^ int32(-1))
	v313 = v311 & int32(65535)
	if v313 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v414 = int32(0)
	v419 = v308
	goto L96
L105:
	;
	goto L106
L106:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	if v317 != 0 {
		v352 = v311
		v354 = v308
		v356 = v317
		goto L100
	} else {
		goto L107
	}
L107:
	;
	v327 = v313
	v331 = v302 + int32(8)
	goto L109
L108:
	;
	v352 = v335
	v354 = v340 - int32(4)
	v356 = v338
	goto L100
L109:
	;
	v335 = v327 - int32(9)
	v337 = v335 & int32(65535)
	if v337 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v414 = int32(0)
	v419 = v331
	goto L96
L111:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v340 = v331 + int32(4)
	if v338 == int32(0) {
		v327 = v337
		v331 = v340
		goto L109
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	goto L110
L114:
	;
	goto L108
L115:
	;
	v376 = v352
	v377 = v365
	goto L118
L116:
	;
	v400 = v352
	goto L117
L117:
	;
	v414 = v400
	v419 = v354
	goto L96
L118:
	;
	v384 = int32(1)
	v385 = v376 - v384
	v387 = v377 - v384
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v356 < v392 {
		v376 = v385
		v377 = v387
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v400 = v385
	goto L117
L120:
	;
	goto L119
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 4))) = int32(0)
	v433 = int32(1)
	v434 = v293 + int32(12)
	goto L123
L122:
	;
	v433 = v425
	v434 = v419
	goto L123
L123:
	;
	v436 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	goto L125
L125:
	;
	goto L126
L126:
	;
	if base.Ui32(v433) <= base.Ui32(int32(1)) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v441 = int32(1)
	goto L129
L128:
	;
	v441 = v433
	goto L129
L129:
	;
	goto L131
L131:
	;
	goto L132
L132:
	;
	v447 = v436 + (v441 + (base.B2i32(v294 != int32(0)) + v294))
	goto L135
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v490
	v498 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v490)), 0, 1))) = uint8(v498)
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v500 != 0 {
		goto L161
	} else {
		goto L162
	}
L135:
	;
	goto L136
L136:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v458 = v456 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v458
	if v447 < v456 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v489 = v294
	v490 = v447
	v492 = v433
	v493 = v294
	goto L133
L147:
	;
	goto L148
L148:
	;
	v461 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v462 = int32(0)
	v463 = v447 - v458
	v468 = v463 - base.B2i32(v294 != v462)&base.B2i32(v294 < v463)
	v469 = v294 - v468
	v470 = base.B2i32(v294 < v468)
	if v294 < v468 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v471 = v462
	goto L151
L150:
	;
	v471 = v469
	goto L151
L151:
	;
	v473 = int32(0)
	if v294 < v468 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v478 = v469
	goto L154
L153:
	;
	v478 = v473
	goto L154
L154:
	;
	goto L155
L155:
	;
	goto L157
L157:
	;
	goto L158
L158:
	;
	goto L160
L160:
	;
	v489 = v471
	v490 = v461 + (v471 + v441 + base.B2i32(v471 != v473))
	v492 = v478 + v433
	v493 = v471
	goto L133
L161:
	;
	v501 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v501)
	v505 = v9 + int32(17)
	goto L163
L162:
	;
	v505 = v277
	goto L163
L163:
	;
	if v493 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v661 = v441 - v492 - base.B2i32(v492 == int32(0))
	if v661 != 0 {
		goto L189
	} else {
		goto L190
	}
L165:
	;
	v508 = v505 + v441
	v509 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))) = uint8(v509)
	v512 = v508 + int32(1)
	if int32(0) < v493 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v516 = int32(0)
	if v516 < v492 {
		goto L169
	} else {
		goto L170
	}
L167:
	;
	v631 = v512
	goto L168
L168:
	;
	if v489 == v493 {
		goto L164
	} else {
		goto L187
	}
L169:
	;
	v519 = int32(8)
	goto L171
L170:
	;
	v519 = v516
	goto L171
L171:
	;
	v522 = base.I32_div_s(v519+v492, int32(9))
	v528 = v434 + v522<<(uint(int32(2))%32)
	v529 = v493
	v532 = v512
	goto L172
L172:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	v541 = int32(9)
	if base.Ui32(v541) <= base.Ui32(v529) {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	v631 = v611
	goto L168
L174:
	;
	v544 = v541
	goto L176
L175:
	;
	v544 = v529
	goto L176
L176:
	;
	if v544&int32(1) != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v548 = base.I32_div_s(v540, int32(100000000))
	v550 = v548 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 1))) = uint8(v550)
	v552 = int32(1)
	v562 = v532 + v552
	v563 = (v548*int32(-100000000) + v540) * int32(10)
	v564 = v544 - v552
	goto L179
L178:
	;
	v562 = v532
	v563 = v540
	v564 = v544
	goto L179
L179:
	;
	if v529 != int32(1) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v573 = v562
	v574 = v563
	v577 = v564
	goto L183
L181:
	;
	v611 = v562
	goto L182
L182:
	;
	v621 = int32(9)
	if v621 < v529 {
		v528 = v528 + int32(4)
		v529 = v529 - v621
		v532 = v611
		goto L172
	} else {
		goto L186
	}
L183:
	;
	v582 = base.I32_div_s(v574, int32(100000000))
	v583 = int32(48)
	v584 = v582 + v583
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v584)
	v590 = v582*int32(-100000000) + v574
	v592 = base.I32_div_s(v590, int32(10000000))
	v594 = v592 + v583
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573+int32(1))), 0, 1))) = uint8(v594)
	v601 = int32(2)
	v602 = v573 + v601
	v604 = v577 - v601
	if v604 != 0 {
		v573 = v602
		v574 = v592*int32(-1000000000) + v590*int32(100)
		v577 = v604
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v611 = v602
	goto L182
L185:
	;
	goto L184
L186:
	;
	goto L173
L187:
	;
	v640 = v489 - v493
	if v640 == int32(0) {
		goto L164
	} else {
		goto L188
	}
L188:
	;
	base.MemoryFill(m, v631, v280, v640)
	goto L164
L189:
	;
	if v661 != 0 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	v664 = v505
	goto L191
L191:
	;
	if v492 != 0 {
		goto L196
	} else {
		goto L197
	}
L192:
	;
	base.MemoryFill(m, v505, v280, v661)
	goto L194
L193:
	;
	goto L194
L194:
	;
	v664 = v505 + v661
	goto L191
L195:
	;
	goto L95
L196:
	;
	if v492 <= int32(0) {
		goto L195
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	v775 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 1))) = uint8(v775)
	goto L195
L199:
	;
	v671 = base.I32_div_u_s(v492+int32(8), int32(9))
	v675 = v664 + v492
	v677 = v434 + v671<<(uint(int32(2))%32)
	v683 = v492
	goto L200
L200:
	;
	v690 = v677 - int32(4)
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4)))
	v692 = int32(9)
	if base.Ui32(v692) <= base.Ui32(v683) {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	goto L195
L202:
	;
	if v683 != int32(1) {
		goto L209
	} else {
		goto L210
	}
L203:
	;
	v695 = v692
	goto L205
L204:
	;
	v695 = v683
	goto L205
L205:
	;
	if v695&int32(1) == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v712 = v675
	v713 = v691
	v714 = v695
	goto L202
L207:
	;
	goto L208
L208:
	;
	v700 = int32(1)
	v701 = v675 - v700
	v703 = base.I32_div_s(v691, int32(10))
	v708 = v703*int32(246) + v691 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 1))) = uint8(v708)
	v712 = v701
	v713 = v703
	v714 = v695 - v700
	goto L202
L209:
	;
	v725 = v713
	v726 = v712 - int32(2)
	v729 = v714
	goto L212
L210:
	;
	v757 = v712
	goto L211
L211:
	;
	v771 = int32(9)
	if v771 < v683 {
		v675 = v757
		v677 = v690
		v683 = v683 - v771
		goto L200
	} else {
		goto L215
	}
L212:
	;
	v734 = base.I32_div_s(v725, int32(10))
	v736 = base.I32_div_s(v725, int32(100))
	v737 = int32(246)
	v740 = int32(48)
	v741 = v734 + v736*v737 + v740
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 1))) = uint8(v741)
	v749 = v734*v737 + v725 + v740
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726+int32(1))), 0, 1))) = uint8(v749)
	v751 = int32(2)
	v752 = v726 - v751
	v754 = v729 - v751
	if v754 != 0 {
		v725 = v736
		v726 = v752
		v729 = v754
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v757 = v752 + int32(2)
	goto L211
L214:
	;
	goto L213
L215:
	;
	goto L201
L216:
	;
	v795 = int32(8726124)
	goto L218
L217:
	;
	v795 = int32(8726133)
	goto L218
L218:
	;
	v796 = F__Z25decimal_operation_resultsiPKcS0_(m, v272, v9+int32(16), v795)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	return int32(0)
L220:
	;
	goto L94
}
func F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v12) {
		v15 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18521900)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v15)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(343597383680)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(30)
		v31 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v10+int32(8), l1, l2, l3, int32(18522012), v10+int32(4))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v38 = int32(m.ExcTag)
			v39 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v42 == int32(1) {
				v45 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v45)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v47)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v38)
						m.ExcVals[0] = uint64(v39)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v38)
					m.ExcVals[0] = uint64(v39)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v33 + v34
			v37 = F_internal_str2dec(m, v33, l4, v10)
			mBase = m.M
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l1 + v66*(v67-v68)
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v73 != int32(1) {
				v86 = v37
				if l0&v86 != 0 {
					v91 = F__Z25decimal_operation_resultsiPKcS0_(m, v86, int32(8953159), int32(8763149))
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						if v86&int32(2) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = l4 + int32(20)
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
							v99 = int32(65)
							v100 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v100)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v99
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
							v115 = int32(9)
							v116 = base.I32_div_u_s(v99, v115)
							v119 = v99 - v116*v115
							if v119&int32(65535) != 0 {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v126 - int32(1)
								v132 = v110 + int32(4)
							} else {
								v132 = v110
							}
							v138 = v116 - int32(1)
							if base.Ui32(v138) < base.Ui32(int32(3)) {
								v167 = v132
								v171 = v116
								v175 = v167
								v179 = v171
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
									v188 = v179 - int32(1)
									if v188&int32(65535) != 0 {
										v175 = v175 + int32(4)
										v179 = v188
										continue
									} else {
										break
									}
									break
								}
							} else {
								v144 = v138&int32(65535) + int32(1)
								v146 = v144 & int32(131068)
								v154 = v132
								v156 = v146
								for {
									v159, v159__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v154, int32(0), v159, v159__h)
									v165 = v156 - int32(4)
									if v165 != 0 {
										v154 = v154 + int32(16)
										v156 = v165
										continue
									} else {
										break
									}
									break
								}
								if v146 == v144 {
								} else {
									v167 = v132 + v146<<(uint(int32(2))%32)
									v171 = v116 - v146
									v175 = v167
									v179 = v171
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
										v188 = v179 - int32(1)
										if v188&int32(65535) != 0 {
											v175 = v175 + int32(4)
											v179 = v188
											continue
										} else {
											break
										}
										break
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v100
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v98 != int32(0)))
						} else {
						}
						m.G0 = v10 + int32(112)
						return v86
					}
				} else {
					if v86&int32(2) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = l4 + int32(20)
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
						v99 = int32(65)
						v100 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v100)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v99
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
						v115 = int32(9)
						v116 = base.I32_div_u_s(v99, v115)
						v119 = v99 - v116*v115
						if v119&int32(65535) != 0 {
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v126 - int32(1)
							v132 = v110 + int32(4)
						} else {
							v132 = v110
						}
						v138 = v116 - int32(1)
						if base.Ui32(v138) < base.Ui32(int32(3)) {
							v167 = v132
							v171 = v116
							v175 = v167
							v179 = v171
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
								v188 = v179 - int32(1)
								if v188&int32(65535) != 0 {
									v175 = v175 + int32(4)
									v179 = v188
									continue
								} else {
									break
								}
								break
							}
						} else {
							v144 = v138&int32(65535) + int32(1)
							v146 = v144 & int32(131068)
							v154 = v132
							v156 = v146
							for {
								v159, v159__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
								base.Simd_p_v128_store(m, v154, int32(0), v159, v159__h)
								v165 = v156 - int32(4)
								if v165 != 0 {
									v154 = v154 + int32(16)
									v156 = v165
									continue
								} else {
									break
								}
								break
							}
							if v146 == v144 {
							} else {
								v167 = v132 + v146<<(uint(int32(2))%32)
								v171 = v116 - v146
								v175 = v167
								v179 = v171
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
									v188 = v179 - int32(1)
									if v188&int32(65535) != 0 {
										v175 = v175 + int32(4)
										v179 = v188
										continue
									} else {
										break
									}
									break
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v100
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v98 != int32(0)))
					} else {
					}
					m.G0 = v10 + int32(112)
					return v86
				}
			} else {
				v76 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v76)
				F_my_free(m, v68)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v86 = v37
					if l0&v86 != 0 {
						v91 = F__Z25decimal_operation_resultsiPKcS0_(m, v86, int32(8953159), int32(8763149))
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							if v86&int32(2) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = l4 + int32(20)
								v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
								v99 = int32(65)
								v100 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v100)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v99
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
								v115 = int32(9)
								v116 = base.I32_div_u_s(v99, v115)
								v119 = v99 - v116*v115
								if v119&int32(65535) != 0 {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v126 - int32(1)
									v132 = v110 + int32(4)
								} else {
									v132 = v110
								}
								v138 = v116 - int32(1)
								if base.Ui32(v138) < base.Ui32(int32(3)) {
									v167 = v132
									v171 = v116
									v175 = v167
									v179 = v171
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
										v188 = v179 - int32(1)
										if v188&int32(65535) != 0 {
											v175 = v175 + int32(4)
											v179 = v188
											continue
										} else {
											break
										}
										break
									}
								} else {
									v144 = v138&int32(65535) + int32(1)
									v146 = v144 & int32(131068)
									v154 = v132
									v156 = v146
									for {
										v159, v159__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v154, int32(0), v159, v159__h)
										v165 = v156 - int32(4)
										if v165 != 0 {
											v154 = v154 + int32(16)
											v156 = v165
											continue
										} else {
											break
										}
										break
									}
									if v146 == v144 {
									} else {
										v167 = v132 + v146<<(uint(int32(2))%32)
										v171 = v116 - v146
										v175 = v167
										v179 = v171
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
											v188 = v179 - int32(1)
											if v188&int32(65535) != 0 {
												v175 = v175 + int32(4)
												v179 = v188
												continue
											} else {
												break
											}
											break
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v100
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v98 != int32(0)))
							} else {
							}
							m.G0 = v10 + int32(112)
							return v86
						}
					} else {
						if v86&int32(2) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = l4 + int32(20)
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
							v99 = int32(65)
							v100 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v100)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v99
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
							v115 = int32(9)
							v116 = base.I32_div_u_s(v99, v115)
							v119 = v99 - v116*v115
							if v119&int32(65535) != 0 {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v126 - int32(1)
								v132 = v110 + int32(4)
							} else {
								v132 = v110
							}
							v138 = v116 - int32(1)
							if base.Ui32(v138) < base.Ui32(int32(3)) {
								v167 = v132
								v171 = v116
								v175 = v167
								v179 = v171
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
									v188 = v179 - int32(1)
									if v188&int32(65535) != 0 {
										v175 = v175 + int32(4)
										v179 = v188
										continue
									} else {
										break
									}
									break
								}
							} else {
								v144 = v138&int32(65535) + int32(1)
								v146 = v144 & int32(131068)
								v154 = v132
								v156 = v146
								for {
									v159, v159__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v154, int32(0), v159, v159__h)
									v165 = v156 - int32(4)
									if v165 != 0 {
										v154 = v154 + int32(16)
										v156 = v165
										continue
									} else {
										break
									}
									break
								}
								if v146 == v144 {
								} else {
									v167 = v132 + v146<<(uint(int32(2))%32)
									v171 = v116 - v146
									v175 = v167
									v179 = v171
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
										v188 = v179 - int32(1)
										if v188&int32(65535) != 0 {
											v175 = v175 + int32(4)
											v179 = v188
											continue
										} else {
											break
										}
										break
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v100
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v98 != int32(0)))
						} else {
						}
						m.G0 = v10 + int32(112)
						return v86
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1 + l2
		v63 = F_internal_str2dec(m, l1, l4, v10+int32(8))
		mBase = m.M
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v64
		v86 = v63
		if l0&v86 != 0 {
			v91 = F__Z25decimal_operation_resultsiPKcS0_(m, v86, int32(8953159), int32(8763149))
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				return int32(0)
			} else {
				if v86&int32(2) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = l4 + int32(20)
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
					v99 = int32(65)
					v100 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v100)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v99
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
					v115 = int32(9)
					v116 = base.I32_div_u_s(v99, v115)
					v119 = v99 - v116*v115
					if v119&int32(65535) != 0 {
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v126 - int32(1)
						v132 = v110 + int32(4)
					} else {
						v132 = v110
					}
					v138 = v116 - int32(1)
					if base.Ui32(v138) < base.Ui32(int32(3)) {
						v167 = v132
						v171 = v116
						v175 = v167
						v179 = v171
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
							v188 = v179 - int32(1)
							if v188&int32(65535) != 0 {
								v175 = v175 + int32(4)
								v179 = v188
								continue
							} else {
								break
							}
							break
						}
					} else {
						v144 = v138&int32(65535) + int32(1)
						v146 = v144 & int32(131068)
						v154 = v132
						v156 = v146
						for {
							v159, v159__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
							base.Simd_p_v128_store(m, v154, int32(0), v159, v159__h)
							v165 = v156 - int32(4)
							if v165 != 0 {
								v154 = v154 + int32(16)
								v156 = v165
								continue
							} else {
								break
							}
							break
						}
						if v146 == v144 {
						} else {
							v167 = v132 + v146<<(uint(int32(2))%32)
							v171 = v116 - v146
							v175 = v167
							v179 = v171
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
								v188 = v179 - int32(1)
								if v188&int32(65535) != 0 {
									v175 = v175 + int32(4)
									v179 = v188
									continue
								} else {
									break
								}
								break
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v100
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v98 != int32(0)))
				} else {
				}
				m.G0 = v10 + int32(112)
				return v86
			}
		} else {
			if v86&int32(2) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = l4 + int32(20)
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))))
				v99 = int32(65)
				v100 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(v100)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v99
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
				v115 = int32(9)
				v116 = base.I32_div_u_s(v99, v115)
				v119 = v99 - v116*v115
				if v119&int32(65535) != 0 {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v126 - int32(1)
					v132 = v110 + int32(4)
				} else {
					v132 = v110
				}
				v138 = v116 - int32(1)
				if base.Ui32(v138) < base.Ui32(int32(3)) {
					v167 = v132
					v171 = v116
					v175 = v167
					v179 = v171
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
						v188 = v179 - int32(1)
						if v188&int32(65535) != 0 {
							v175 = v175 + int32(4)
							v179 = v188
							continue
						} else {
							break
						}
						break
					}
				} else {
					v144 = v138&int32(65535) + int32(1)
					v146 = v144 & int32(131068)
					v154 = v132
					v156 = v146
					for {
						v159, v159__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
						base.Simd_p_v128_store(m, v154, int32(0), v159, v159__h)
						v165 = v156 - int32(4)
						if v165 != 0 {
							v154 = v154 + int32(16)
							v156 = v165
							continue
						} else {
							break
						}
						break
					}
					if v146 == v144 {
					} else {
						v167 = v132 + v146<<(uint(int32(2))%32)
						v171 = v116 - v146
						v175 = v167
						v179 = v171
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(999999999)
							v188 = v179 - int32(1)
							if v188&int32(65535) != 0 {
								v175 = v175 + int32(4)
								v179 = v188
								continue
							} else {
								break
							}
							break
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v100
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 1))) = uint8(base.B2i32(v98 != int32(0)))
			} else {
			}
			m.G0 = v10 + int32(112)
			return v86
		}
	}
}
func F__Z14sym_tab_add_idP9sym_tab_tPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(36))), 0, 4)))
	v20 = v18 + int32(120)
	if base.Ui32(v15) < base.Ui32(v20) {
		v23 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(116))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(36))), 0, 4)))
			v32 = v23
			v33 = v29
			v34 = v29 + int32(120)
			v35 = int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v35)), 0, 4))) = v34
			v38 = int32(0)
			v39 = v32 + v33
			base.MemoryFill(m, v39+int32(4), v38, int32(112))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(24))), 0, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v35)), 0, 4)))
			v58 = l2&int32(-8) + int32(8)
			v59 = v54 + v58
			if base.Ui32(v51) < base.Ui32(v59) {
				v63 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, l2+int32(1))
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					if v63 == int32(0) {
						v79 = v38
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
						v71 = v63
						v72 = v69
						v73 = v69 + v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(36))), 0, 4))) = v73
						v79 = v71 + v72
					}
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v79)), 0, 1))) = uint8(v83)
					if l2 != 0 {
						base.MemoryCopy(m, v79, l1, l2)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4))) = v79
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v89 = v39 + v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = int32(0)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v92
					if v92 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v88)), 4, 4))) = v39
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v39
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v97 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v39
					} else {
					}
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v101 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(-1)
					v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))))
					v112 = v110 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))) = uint8(v112)
					return v39
				}
			} else {
				v71 = v48
				v72 = v54
				v73 = v59
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(36))), 0, 4))) = v73
				v79 = v71 + v72
				v83 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v79)), 0, 1))) = uint8(v83)
				if l2 != 0 {
					base.MemoryCopy(m, v79, l1, l2)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4))) = v79
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v89 = v39 + v88
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = int32(0)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v92
				if v92 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v88)), 4, 4))) = v39
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v39
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if v97 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v39
				} else {
				}
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v101 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(-1)
				v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))))
				v112 = v110 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))) = uint8(v112)
				return v39
			}
		}
	} else {
		v32 = v12
		v33 = v18
		v34 = v20
		v35 = int32(36)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v35)), 0, 4))) = v34
		v38 = int32(0)
		v39 = v32 + v33
		base.MemoryFill(m, v39+int32(4), v38, int32(112))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16)
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(24))), 0, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v35)), 0, 4)))
		v58 = l2&int32(-8) + int32(8)
		v59 = v54 + v58
		if base.Ui32(v51) < base.Ui32(v59) {
			v63 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v47, l2+int32(1))
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				if v63 == int32(0) {
					v79 = v38
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
					v71 = v63
					v72 = v69
					v73 = v69 + v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(36))), 0, 4))) = v73
					v79 = v71 + v72
				}
				v83 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v79)), 0, 1))) = uint8(v83)
				if l2 != 0 {
					base.MemoryCopy(m, v79, l1, l2)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4))) = v79
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v89 = v39 + v88
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = int32(0)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v92
				if v92 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v88)), 4, 4))) = v39
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v39
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if v97 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v39
				} else {
				}
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v101 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(-1)
				v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))))
				v112 = v110 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))) = uint8(v112)
				return v39
			}
		} else {
			v71 = v48
			v72 = v54
			v73 = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(36))), 0, 4))) = v73
			v79 = v71 + v72
			v83 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v79)), 0, 1))) = uint8(v83)
			if l2 != 0 {
				base.MemoryCopy(m, v79, l1, l2)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4))) = v79
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v89 = v39 + v88
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = int32(0)
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v92
			if v92 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v88)), 4, 4))) = v39
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v39
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v97 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v39
			} else {
			}
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v101 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = int32(-1)
			v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))))
			v112 = v110 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 1))) = uint8(v112)
			return v39
		}
	}
}
