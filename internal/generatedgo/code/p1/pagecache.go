package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_pagecache_delete_pages(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int64
	_ = v15
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v278 int32
	_ = v278
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v327 int32
	_ = v327
	var v330 int64
	_ = v330
	var v333 int64
	_ = v333
	v15 = l2
	v20 = base.I64_extend_i32_u(l3)
	goto L1
L1:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 238, 1))))
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return int32(0)
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16001520, 0, 4)))
	v28 = l0 + int32(108)
	goto L8
L4:
	;
	v327 = int32(0)
	goto L5
L5:
	;
	if v327 != 0 {
		goto L94
	} else {
		goto L95
	}
L6:
	;
	v327 = v307
	goto L5
L7:
	;
	v303 = F___pthread_mutex_unlock(m, v28)
	mBase = m.M
	v307 = v302
	goto L6
L8:
	;
	v45 = F___pthread_mutex_lock(m, v28)
	mBase = m.M
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 238, 1))))
	if v46 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v302 = int32(0)
	goto L7
L10:
	;
	goto L9
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v50 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v49 + v50
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(76))), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+(v54+base.I32_wrap_i64(v15))&(v56-v50)<<(uint(int32(2))%32))), 0, 4)))
	if v63 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 4))) = v123 + int32(1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 1))))
	if v128&int32(12) != 0 {
		goto L35
	} else {
		goto L36
	}
L13:
	;
	v67 = v63
	goto L16
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v49
	if v49 != 0 {
		goto L10
	} else {
		goto L23
	}
L16:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 56, 8)))
	if v15 == v75 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4)))
	if v77 == v54 {
		goto L12
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v79 != 0 {
		v67 = v79
		goto L16
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	goto L17
L23:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v92 == int32(0) {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 84, 4)))
	v97 = v95 + int32(4)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v99 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L10
L26:
	;
	v103 = F___private_cond_signal(m, v97, int32(1))
	mBase = m.M
	goto L25
L27:
	;
	goto L28
L28:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4)))
	if v104 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v106 = v95 + int32(12)
	goto L32
L30:
	;
	goto L31
L31:
	;
	goto L25
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v113 = base.AtomicRmwCmpxchg32(m, v106, int32(0), v109, v109+int32(1))
	if v109 != v113 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	F___wasilibc_futex_wake_wasix(m, v106, int32(1))
	mBase = m.M
	goto L31
L34:
	;
	goto L33
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 4))) = v123
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v134 = v132 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v134
	if v134 != 0 {
		goto L10
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 52, 4)))
	if v168 != 0 {
		goto L50
	} else {
		goto L51
	}
L38:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v136 == int32(0) {
		goto L10
	} else {
		goto L39
	}
L39:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 84, 4)))
	v141 = v139 + int32(4)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v143 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v302 = int32(0)
	goto L7
L41:
	;
	v147 = F___private_cond_signal(m, v141, int32(1))
	mBase = m.M
	goto L40
L42:
	;
	goto L43
L43:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4)))
	if v148 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v150 = v139 + int32(12)
	goto L47
L45:
	;
	goto L46
L46:
	;
	goto L40
L47:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v157 = base.AtomicRmwCmpxchg32(m, v150, int32(0), v153, v153+int32(1))
	if v153 != v157 {
		goto L47
	} else {
		goto L49
	}
L48:
	;
	F___wasilibc_futex_wake_wasix(m, v150, int32(1))
	mBase = m.M
	goto L46
L49:
	;
	goto L48
L50:
	;
	v190 = v168
	goto L52
L51:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v127 == v169 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 52, 4))) = v190 + int32(1)
	v196 = F_make_lock_and_pin(m, l0, v127, int32(4), int32(2))
	mBase = m.M
	if v196 != 0 {
		goto L62
	} else {
		goto L63
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = int32(0)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 52, 4)))
	v190 = v188
	goto L52
L54:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L53
L55:
	;
	goto L56
L56:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4))) = v173
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v175
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v127 == v177 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v179
	goto L59
L58:
	;
	goto L59
L59:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v181 != v127 {
		goto L53
	} else {
		goto L60
	}
L60:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v183
	goto L53
L61:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v206 = v204 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v206
	if v206 != 0 {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	F_unreg_request_2(m, l0, v127, int32(1))
	mBase = m.M
	goto L61
L63:
	;
	goto L64
L64:
	;
	v200 = F_pagecache_delete_internal(m, l0, v127, v67, int32(1))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	return int32(0)
L66:
	;
	v302 = v200
	goto L7
L67:
	;
	v240 = F___pthread_mutex_unlock(m, v28)
	mBase = m.M
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v243 = v241 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v243
	if v243 != 0 {
		goto L80
	} else {
		goto L81
	}
L68:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v208 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 84, 4)))
	v213 = v211 + int32(4)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	if v215 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L67
L71:
	;
	v219 = F___private_cond_signal(m, v213, int32(1))
	mBase = m.M
	goto L70
L72:
	;
	goto L73
L73:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 4)))
	if v220 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v222 = v211 + int32(12)
	goto L77
L75:
	;
	goto L76
L76:
	;
	goto L70
L77:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v229 = base.AtomicRmwCmpxchg32(m, v222, int32(0), v225, v225+int32(1))
	if v225 != v229 {
		goto L77
	} else {
		goto L79
	}
L78:
	;
	F___wasilibc_futex_wake_wasix(m, v222, int32(1))
	mBase = m.M
	goto L76
L79:
	;
	goto L78
L80:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 238, 1))))
	if v278 != 0 {
		goto L8
	} else {
		goto L93
	}
L81:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v245 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 84, 4)))
	v250 = v248 + int32(4)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	if v252 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L80
L84:
	;
	v256 = F___private_cond_signal(m, v250, int32(1))
	mBase = m.M
	goto L83
L85:
	;
	goto L86
L86:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 12, 4)))
	if v257 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v259 = v248 + int32(12)
	goto L90
L88:
	;
	goto L89
L89:
	;
	goto L83
L90:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v266 = base.AtomicRmwCmpxchg32(m, v259, int32(0), v262, v262+int32(1))
	if v262 != v266 {
		goto L90
	} else {
		goto L92
	}
L91:
	;
	F___wasilibc_futex_wake_wasix(m, v259, int32(1))
	mBase = m.M
	goto L89
L92:
	;
	goto L91
L93:
	;
	v307 = int32(0)
	goto L6
L94:
	;
	return int32(1)
L95:
	;
	goto L96
L96:
	;
	v330 = int64(1)
	v333 = v20 - v330
	if v333 != int64(0) {
		v15 = v15 + v330
		v20 = v333
		goto L1
	} else {
		goto L97
	}
L97:
	;
	goto L2
}
