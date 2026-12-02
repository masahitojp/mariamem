package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	if l2 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = int32(5)
	goto L3
L2:
	;
	v23 = int32(1)
	goto L3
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
	return int32(0)
L6:
	;
	goto L9
L7:
	;
	goto L8
L8:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739692, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739688, 0, 4)))
	v116 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64)))+base.I32_wrap_i64(l0)*int32(31), v115)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v116<<(uint(int32(2))%32))), 0, 4)))
	if v120 != 0 {
		goto L41
	} else {
		goto L42
	}
L9:
	;
	v38 = int32(18739648)
	v41 = F___pthread_rwlock_tryrdlock(m, v38)
	mBase = m.M
	if v41 != int32(10) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L8
L12:
	;
	goto L10
L13:
	;
	goto L12
L14:
	;
	v46 = int32(-100)
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v48 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v61 = F___pthread_rwlock_tryrdlock(m, v38)
	mBase = m.M
	if v61 != int32(10) {
		goto L13
	} else {
		goto L23
	}
L17:
	;
	goto L16
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v51 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v52 = base.AtomicFence(m)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v53 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v56 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v57 = base.AtomicFence(m)
	v59 = v46 + int32(2)
	if v59 != 0 {
		v46 = v59
		goto L15
	} else {
		goto L22
	}
L22:
	;
	goto L17
L23:
	;
	goto L24
L24:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v68 = int32(2147483647)
	if v67&v68 != v68 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L13
L26:
	;
	v103 = F___pthread_rwlock_tryrdlock(m, v38)
	mBase = m.M
	if v103 == int32(10) {
		goto L24
	} else {
		goto L36
	}
L27:
	;
	goto L28
L28:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v79 = base.AtomicRmwCmpxchg32(m, v38, int32(4), v75, v75+int32(1))
	if v75 != v79 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v81 = int32(-1)
	v83 = base.AtomicRmwCmpxchg32(m, v38, int32(0), v67, v81)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v86 = F___timedwait(m, v38, v81)
	mBase = m.M
	goto L31
L30:
	;
	goto L29
L31:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v94 = base.AtomicRmwCmpxchg32(m, v38, int32(4), v90, v90-int32(1))
	if v90 != v94 {
		goto L31
	} else {
		goto L33
	}
L32:
	;
	if v86 == int32(0) {
		goto L26
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	if v86 != int32(27) {
		goto L13
	} else {
		goto L35
	}
L35:
	;
	goto L26
L36:
	;
	goto L25
L37:
	;
	goto L118
L38:
	;
	return v309
L39:
	;
	v303 = base.AtomicRmwAdd32(m, v296, int32(352), int32(1))
	v309 = v296
	goto L38
L40:
	;
	if l1 != 0 {
		v296 = v126
		goto L39
	} else {
		goto L89
	}
L41:
	;
	v126 = v120
	goto L44
L42:
	;
	goto L43
L43:
	;
	if base.B2i32(l2 == int32(3)) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	if v131 == l0 {
		goto L40
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	if v133 != 0 {
		v126 = v133
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v219 = F__Z21dict_load_table_on_idy17dict_err_ignore_t(m, l0, v23)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L86
	} else {
		goto L87
	}
L49:
	;
	if l1 != 0 {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v182 = int32(0)
	if l1 != 0 {
		v309 = v182
		goto L38
	} else {
		goto L69
	}
L52:
	;
	goto L53
L53:
	;
	v146 = int32(18739648)
	goto L57
L56:
	;
	goto L37
L57:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v158 = int32(1)
	v162 = v157 & int32(2147483647)
	if v162 != v158 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v169 != 0 {
		goto L66
	} else {
		goto L67
	}
L59:
	;
	v165 = v157 - v158
	goto L61
L60:
	;
	v165 = int32(0)
	goto L61
L61:
	;
	if v162 != int32(2147483647) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v169 = v165
	goto L64
L63:
	;
	v169 = int32(0)
	goto L64
L64:
	;
	v171 = base.AtomicRmwCmpxchg32(m, v146, int32(0), v157, v169)
	if v171 != v157 {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	goto L58
L66:
	;
	goto L56
L67:
	;
	v173 = int32(0)
	if base.B2i32(v156 == v173)&base.B2i32(v173 <= v157) != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	F___wasilibc_futex_wake_wasix(m, v146, v162)
	mBase = m.M
	goto L66
L69:
	;
	goto L70
L70:
	;
	v183 = int32(18739648)
	goto L74
L73:
	;
	v309 = v182
	goto L38
L74:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v195 = int32(1)
	v199 = v194 & int32(2147483647)
	if v199 != v195 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v206 != 0 {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v202 = v194 - v195
	goto L78
L77:
	;
	v202 = int32(0)
	goto L78
L78:
	;
	if v199 != int32(2147483647) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v206 = v202
	goto L81
L80:
	;
	v206 = int32(0)
	goto L81
L81:
	;
	v208 = base.AtomicRmwCmpxchg32(m, v183, int32(0), v194, v206)
	if v208 != v194 {
		goto L74
	} else {
		goto L82
	}
L82:
	;
	goto L75
L83:
	;
	goto L73
L84:
	;
	v210 = int32(0)
	if base.B2i32(v193 == v210)&base.B2i32(v210 <= v194) != 0 {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	F___wasilibc_futex_wake_wasix(m, v183, v199)
	mBase = m.M
	goto L83
L86:
	;
	return int32(0)
L87:
	;
	if v219 != 0 {
		v296 = v219
		goto L39
	} else {
		goto L88
	}
L88:
	;
	return int32(0)
L89:
	;
	if l3 == int32(0) {
		v247 = v126
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L102
L91:
	;
	v251 = base.AtomicRmwAdd32(m, v247, int32(352), int32(1))
	v253 = v247
	goto L90
L92:
	;
	if l4 == int32(0) {
		v247 = v126
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	v230 = int32(47)
	v231 = F___strchrnul(m, v229, v230)
	mBase = m.M
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	if v233 == v230 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v237 == int32(0) {
		v247 = v126
		goto L91
	} else {
		goto L98
	}
L95:
	;
	v237 = v231
	goto L97
L96:
	;
	v237 = int32(0)
	goto L97
L97:
	;
	goto L94
L98:
	;
	if v229 == v237 {
		v247 = v126
		goto L91
	} else {
		goto L99
	}
L99:
	;
	v243 = F__Z23dict_acquire_mdl_sharedILb0EEP12dict_table_tS1_P11MDL_contextPP10MDL_ticket15dict_table_op_t(m, v126, l3+int32(296), l4, l2)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L86
	} else {
		goto L100
	}
L100:
	;
	if v243 != 0 {
		v247 = v243
		goto L91
	} else {
		goto L101
	}
L101:
	;
	v253 = int32(0)
	goto L90
L102:
	;
	v255 = int32(18739648)
	goto L106
L105:
	;
	v309 = v253
	goto L38
L106:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v267 = int32(1)
	v271 = v266 & int32(2147483647)
	if v271 != v267 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if v278 != 0 {
		goto L115
	} else {
		goto L116
	}
L108:
	;
	v274 = v266 - v267
	goto L110
L109:
	;
	v274 = int32(0)
	goto L110
L110:
	;
	if v271 != int32(2147483647) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v278 = v274
	goto L113
L112:
	;
	v278 = int32(0)
	goto L113
L113:
	;
	v280 = base.AtomicRmwCmpxchg32(m, v255, int32(0), v266, v278)
	if v280 != v266 {
		goto L106
	} else {
		goto L114
	}
L114:
	;
	goto L107
L115:
	;
	goto L105
L116:
	;
	v282 = int32(0)
	if base.B2i32(v265 == v282)&base.B2i32(v282 <= v266) != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	F___wasilibc_futex_wake_wasix(m, v255, v271)
	mBase = m.M
	goto L115
L118:
	;
	v317 = int32(0)
	v321 = base.AtomicRmwCmpxchg32(m, int32(18739648), v317, v317, int32(2147483647))
	goto L122
L119:
	;
	if v321 != 0 {
		goto L125
	} else {
		goto L126
	}
L121:
	;
	goto L119
L122:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L86
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v328 = F__Z21dict_load_table_on_idy17dict_err_ignore_t(m, l0, v23)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L86
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	goto L130
L130:
	;
	v330 = int32(18739648)
	goto L134
L131:
	;
	if v328 != 0 {
		goto L4
	} else {
		goto L146
	}
L133:
	;
	goto L131
L134:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v342 = int32(1)
	v346 = v341 & int32(2147483647)
	if v346 != v342 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if v353 != 0 {
		goto L143
	} else {
		goto L144
	}
L136:
	;
	v349 = v341 - v342
	goto L138
L137:
	;
	v349 = int32(0)
	goto L138
L138:
	;
	if v346 != int32(2147483647) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v353 = v349
	goto L141
L140:
	;
	v353 = int32(0)
	goto L141
L141:
	;
	v355 = base.AtomicRmwCmpxchg32(m, v330, int32(0), v341, v353)
	if v355 != v341 {
		goto L134
	} else {
		goto L142
	}
L142:
	;
	goto L135
L143:
	;
	goto L133
L144:
	;
	v357 = int32(0)
	if base.B2i32(v340 == v357)&base.B2i32(v357 <= v341) != 0 {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	F___wasilibc_futex_wake_wasix(m, v330, v346)
	mBase = m.M
	goto L143
L146:
	;
	goto L5
}
