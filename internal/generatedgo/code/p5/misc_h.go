package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_HaveUniqueSessionObj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4)))
	if int32(2) <= v4 {
		v7 = F_wolfSSL_SESSION_dup(m, v3)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
				F_wolfSSL_FreeSession(m, v15, v16)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v7
					return int32(1)
				}
			}
		}
	} else {
		return int32(1)
	}
}
func F_handle_manager(m *base.Module, l0 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = F_my_thread_init(m)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475560, 0, 4))) = v20
	v23 = F___pthread_mutex_lock(m, int32(27475564))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475648, 0, 4))) = int32(1)
	v27 = int32(27475592)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475592, 0, 4)))
	if v29 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27475652, 0, 1))))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475644, 0, 4)))
	if v57 != 0 {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v33 = F___private_cond_signal(m, v27, int32(1))
	mBase = m.M
	goto L4
L6:
	;
	goto L7
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475592, 12, 4)))
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v36 = int32(27475600)
	goto L11
L9:
	;
	goto L10
L10:
	;
	goto L4
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475600, 0, 4)))
	v43 = base.AtomicRmwCmpxchg32(m, v36, int32(0), v39, v39+int32(1))
	if v39 != v43 {
		goto L11
	} else {
		goto L13
	}
L12:
	;
	F___wasilibc_futex_wake_wasix(m, v36, int32(1))
	mBase = m.M
	goto L10
L13:
	;
	goto L12
L14:
	;
	v58 = int32(0)
	goto L16
L15:
	;
	v58 = v55
	goto L16
L16:
	;
	if v58 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v62 = v57
	v63 = int32(0)
	v64 = v55
	v66 = int32(1)
	goto L20
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475648, 0, 4))) = int32(2)
	v246 = int32(27475564)
	v247 = F___pthread_mutex_unlock(m, v246)
	mBase = m.M
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475564, 0, 4)))
	goto L63
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398192, 0, 4)))
	if v70 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L19
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475644, 0, 4))) = int32(0)
	v206 = F___pthread_mutex_unlock(m, int32(27475564))
	mBase = m.M
	if v195 != 0 {
		goto L52
	} else {
		goto L53
	}
L23:
	;
	if (base.B2i32(v63 != int32(0))&base.B2i32(v63 != int32(27))|v64)&int32(1) != 0 {
		v195 = v62
		v196 = v63
		v199 = v66
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if v66 != 0 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	if v62 != 0 {
		v195 = v62
		v196 = v63
		v199 = v66
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L28
L28:
	;
	v91 = F___pthread_cond_timedwait(m, int32(27475592), int32(27475564), int32(0))
	mBase = m.M
	goto L30
L29:
	;
	v195 = v93
	v196 = v91
	v199 = v66
	goto L22
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475644, 0, 4)))
	if base.B2i32(v91 != int32(0))&base.B2i32(v91 != int32(27)) != 0 {
		v195 = v93
		v196 = v91
		v199 = v66
		goto L22
	} else {
		goto L31
	}
L31:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27475652, 0, 1))))
	if v100&int32(1) != 0 {
		v195 = v93
		v196 = v91
		v199 = v66
		goto L22
	} else {
		goto L32
	}
L32:
	;
	if v93 == int32(0) {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	v108 = m.G0
	v109 = int32(16)
	v110 = v108 - v109
	m.G0 = v110
	v113 = F___clock_gettime(m, int32(0), v110)
	mBase = m.M
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8)))
	v115 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4))))
	m.G0 = v110 + v109
	v122 = base.I64_div_u_s(v115, int64(1000))
	goto L37
L35:
	;
	v142 = v62
	v143 = v64
	goto L36
L36:
	;
	if base.B2i32(v63 != int32(0))&base.B2i32(v63 != int32(27)) != 0 {
		v176 = v142
		v177 = v63
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v125 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27398192, 0, 4))))
	v126 = int64(1000000000)
	v130 = v125*v126 + (v114*int64(1000000)+v122)*int64(1000)
	v132 = base.I64_div_u_s(v130, v126)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v132
	v136 = v130 - v132*v126
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = uint32(v136)
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27475652, 0, 1))))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475644, 0, 4)))
	v142 = v141
	v143 = v139
	goto L36
L38:
	;
	if v177 != int32(218) {
		goto L47
	} else {
		goto L48
	}
L39:
	;
	if v143&int32(1) != 0 {
		v176 = v142
		v177 = v63
		goto L38
	} else {
		goto L40
	}
L40:
	;
	if v142 != 0 {
		v176 = v142
		v177 = v63
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L42
L42:
	;
	v162 = F___pthread_cond_timedwait(m, int32(27475592), int32(27475564), v10)
	mBase = m.M
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475644, 0, 4)))
	if base.B2i32(v162 != int32(0))&base.B2i32(v162 != int32(27)) != 0 {
		v176 = v164
		v177 = v162
		goto L38
	} else {
		goto L44
	}
L43:
	;
	v176 = v164
	v177 = v162
	goto L38
L44:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27475652, 0, 1))))
	if v171&int32(1) != 0 {
		v176 = v164
		v177 = v162
		goto L38
	} else {
		goto L45
	}
L45:
	;
	if v164 == int32(0) {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L43
L47:
	;
	if v177 != int32(73) {
		v195 = v176
		v196 = v177
		v199 = int32(0)
		goto L22
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	F__Z8tc_purgev(m)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L1
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475644, 0, 4)))
	v195 = v193
	v196 = int32(0)
	v199 = int32(1)
	goto L22
L52:
	;
	v207 = v195
	goto L55
L53:
	;
	goto L54
L54:
	;
	v229 = F___pthread_mutex_lock(m, int32(27475564))
	mBase = m.M
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475644, 0, 4)))
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27475652, 0, 1))))
	if v233 == int32(0) {
		v62 = v231
		v63 = v196
		v64 = v233
		v66 = v199
		goto L20
	} else {
		goto L60
	}
L55:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 8, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 4)))
	m.T0[v216].(func(*base.Module, int32))(m, v215)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L1
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	F_my_free(m, v207)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	if v214 != 0 {
		v207 = v214
		goto L55
	} else {
		goto L59
	}
L59:
	;
	goto L56
L60:
	;
	if v231 != 0 {
		v62 = v231
		v63 = v196
		v64 = v233
		v66 = v199
		goto L20
	} else {
		goto L61
	}
L61:
	;
	goto L21
L62:
	;
	v255 = int32(27475592)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475592, 0, 4)))
	if v258 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	v305 = int32(0)
	v307 = m.G1
	v309 = v307 + int32(368)
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4))) = v305
	if v310 == v305 {
		goto L81
	} else {
		goto L82
	}
L67:
	;
	goto L66
L68:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475592, 12, 4)))
	if v261 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v265 = int32(27475604)
	goto L70
L70:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475604, 0, 4)))
	v273 = base.AtomicRmwCmpxchg32(m, v265, int32(0), v269, v269|int32(-2147483648))
	if v269 != v273 {
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v276 = int32(27475600)
	goto L73
L72:
	;
	goto L71
L73:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475600, 0, 4)))
	v284 = base.AtomicRmwCmpxchg32(m, v276, int32(0), v280, v280+int32(1))
	if v280 != v284 {
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v286 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v276, v286)
	mBase = m.M
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475604, 0, 4)))
	if v288&v286 == int32(0) {
		goto L67
	} else {
		goto L76
	}
L75:
	;
	goto L74
L76:
	;
	v294 = v288
	goto L77
L77:
	;
	F___wait(m, v265, int32(0), v294)
	mBase = m.M
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475604, 0, 4)))
	if v298&int32(2147483647) != 0 {
		v294 = v298
		goto L77
	} else {
		goto L79
	}
L78:
	;
	goto L67
L79:
	;
	goto L78
L80:
	;
	m.G0 = v10 + int32(16)
	return int32(0)
L81:
	;
	goto L80
L82:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 144, 1))))
	if v315 == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v320 = F_pthread_mutex_destroy(m, v310+int32(56))
	mBase = m.M
	v323 = F_pthread_cond_destroy(m, v310+int32(4))
	mBase = m.M
	v325 = F___pthread_mutex_lock(m, int32(18968800))
	mBase = m.M
	v326 = int32(18968600)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
	v330 = v328 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4))) = v330
	if v330 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v335 = F_pthread_cond_signal(m, int32(18968856))
	mBase = m.M
	goto L86
L85:
	;
	goto L86
L86:
	;
	v337 = F___pthread_mutex_unlock(m, int32(18968800))
	mBase = m.M
	F___wrap_free(m, v310)
	mBase = m.M
	goto L81
}
func F_handle_match(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v266 int32
	_ = v266
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395, v395__h uint64
	_, _ = v395, v395__h
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v405, v405__h uint64
	_, _ = v405, v405__h
	var v406 int32
	_ = v406
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v457 int32
	_ = v457
	var v459, v459__h uint64
	_, _ = v459, v459__h
	var v476 int32
	_ = v476
	v6 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(224)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4))) = v6
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v25 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(224)
	return v476
L2:
	;
	goto L5
L3:
	;
	goto L4
L4:
	;
	v66 = int32(20)
	v67 = v20 + v66
	v71 = l1 + l2*v66
	v73 = l0 + int32(8)
	v75 = l0 + v66
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = v76
	goto L11
L5:
	;
	v43 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v50 != 0 {
		v476 = int32(1)
		goto L1
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	if v43 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	goto L4
L11:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32, int32, int32) int32)(m, v92, v73, v82, v93)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v121 - v95
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122<<(uint(int32(2))%32)+int32(15992684))), 0, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L7
	} else {
		goto L25
	}
L13:
	;
	goto L12
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v95
	if v95 <= int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v102) < base.Ui32(v103) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v106) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v105 = int32(14)
	goto L20
L19:
	;
	v105 = int32(0)
	goto L20
L20:
	;
	v121 = v102
	v122 = v105
	goto L13
L21:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = v109 + v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v110
	v121 = v110
	v122 = int32(12)
	goto L13
L22:
	;
	goto L23
L23:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v114 = v113 + v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106<<(uint(int32(2))%32))), 15991632, 4)))
	if v118 == int32(16) {
		v82 = v114
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v121 = v114
	v122 = v118
	goto L13
L25:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v132
	v134 = int32(1)
	if v130 != 0 {
		v476 = v134
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v135) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v145 = v67
	goto L30
L28:
	;
	goto L29
L29:
	;
	v166 = int32(2)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v167 != v166 {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	v153 = int32(0)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if v154 != int32(2) {
		v476 = v153
		goto L1
	} else {
		goto L32
	}
L31:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v163
	v476 = int32(1)
	goto L1
L32:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(12))), 0, 4)))
	if v159 != 0 {
		v476 = v153
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v161 = v145 + int32(20)
	if base.Ui32(v161) <= base.Ui32(v71) {
		v145 = v161
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	if v253&int32(3) != v250 {
		goto L58
	} else {
		goto L59
	}
L36:
	;
	v250 = v135
	v253 = v167
	v255 = v67
	goto L35
L37:
	;
	goto L38
L38:
	;
	if v135&int32(1) == int32(0) {
		v250 = v135
		v253 = v166
		v255 = v67
		goto L35
	} else {
		goto L39
	}
L39:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(32))), 0, 4)))
	if v176 != 0 {
		v250 = v135
		v253 = v166
		v255 = v67
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v188 = v20 - l1
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4))) = int32(2147483647)
	v194 = int32(20)
	v195 = v188 + v194
	v197 = base.I32_div_s(v195, v194)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	if base.Ui32(v197) < base.Ui32(v198) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v250 = v247
	v253 = v236
	v255 = v226 + int32(40)
	goto L35
L43:
	;
	v226 = l1 + v188
	v228 = v226 + int32(40)
	if base.Ui32(v71) < base.Ui32(v228) {
		goto L51
	} else {
		goto L52
	}
L44:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v201*v197)), 0, 4))) = int32(2147483647)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 29, 1))))
	if v206&int32(2) != 0 {
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v210 = F_mem_root_allocate_dynamic(m, v209, l4, v197)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	if v210 != 0 {
		goto L43
	} else {
		goto L49
	}
L49:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v212 + int32(1)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	if v216 == int32(0) {
		goto L43
	} else {
		goto L50
	}
L50:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	base.MemoryCopy(m, v219+v197*v216, v18+int32(120), v216)
	goto L43
L51:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v230
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v232 - int32(1)
	v476 = v134
	goto L1
L52:
	;
	goto L53
L53:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	if v236 == int32(2) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(52))), 0, 4)))
	if v241 == int32(0) {
		v188 = v195
		goto L41
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	goto L42
L57:
	;
	goto L56
L58:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	goto L61
L59:
	;
	goto L60
L60:
	;
	v356 = base.I32_div_s(v255-l1, int32(20))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	if base.Ui32(v356) < base.Ui32(v357) {
		goto L86
	} else {
		goto L87
	}
L61:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v282 < v266 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v476 = v134
	goto L1
L63:
	;
	v476 = int32(0)
	goto L1
L64:
	;
	goto L65
L65:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v288 = v285
	goto L66
L66:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int32, int32, int32) int32)(m, v301, v73, v288, v302)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L7
	} else {
		goto L69
	}
L67:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v333 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L68:
	;
	goto L67
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v304
	if v304 <= int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v312) < base.Ui32(v313) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v316) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v315 = int32(14)
	goto L75
L74:
	;
	v315 = int32(0)
	goto L75
L75:
	;
	v332 = v315
	goto L68
L76:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v319 + v304
	v332 = int32(12)
	goto L68
L77:
	;
	goto L78
L78:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v324 = v323 + v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v324
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316<<(uint(int32(2))%32))), 15991632, 4)))
	if v328 == int32(16) {
		v288 = v324
		goto L66
	} else {
		goto L79
	}
L79:
	;
	v332 = v328
	goto L68
L80:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341*int32(60)+v332<<(uint(int32(2))%32)+int32(15992144))), 0, 4)))
	v350 = m.T0[v349].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L7
	} else {
		goto L83
	}
L81:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	if v336 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	v476 = v134
	goto L1
L83:
	;
	if v350 == int32(0) {
		goto L61
	} else {
		goto L84
	}
L84:
	;
	goto L62
L85:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	if v385&int32(2) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L86:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359+v360*v356)), 0, 4))) = int32(0)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 29, 1))))
	if v365&int32(2) != 0 {
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v369 = F_mem_root_allocate_dynamic(m, v368, l4, v356)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L7
	} else {
		goto L90
	}
L90:
	;
	if v369 != 0 {
		goto L85
	} else {
		goto L91
	}
L91:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v371 + int32(1)
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	if v375 == int32(0) {
		goto L85
	} else {
		goto L92
	}
L92:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	base.MemoryCopy(m, v378+v356*v375, v18+int32(116), v375)
	goto L85
L93:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4)))
	base.Simd_p_fx742(m, v18, l0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v457
	base.MemoryCopy(m, v75, v18+int32(12), int32(84))
	v476 = v134
	goto L1
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v255
	v476 = int32(0)
	goto L1
L95:
	;
	v390 = int32(0)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4)))
	if v391 < v390 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v394 = int32(0)
	base.Simd_p_fx743(m, l0, v18)
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v401 = int32(84)
	base.MemoryCopy(m, v18+int32(12), v75, v401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4))) = v398
	v406 = int32(120)
	base.Simd_p_fx744(m, l0, v18)
	base.MemoryCopy(m, v18+int32(140), v75, v401)
	v416 = F_json_skip_level_and_count(m, v18+v406, v18+int32(112))
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L7
	} else {
		goto L99
	}
L97:
	;
	v421 = v390
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4))) = v421
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	if base.Ui32(v356) < base.Ui32(v423) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	if v416 != 0 {
		goto L93
	} else {
		goto L100
	}
L100:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	v421 = int32(0) - v419
	goto L98
L101:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425+v426*v356)), 0, 4))) = v421
	goto L94
L102:
	;
	goto L103
L103:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 29, 1))))
	if v432&int32(2) != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	goto L94
L105:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	if base.Ui32(v435) <= base.Ui32(v356) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v438 = F_mem_root_allocate_dynamic(m, v437, l4, v356)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L7
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	if v444 == int32(0) {
		goto L104
	} else {
		goto L111
	}
L109:
	;
	if v438 != 0 {
		goto L104
	} else {
		goto L110
	}
L110:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v440 + int32(1)
	goto L108
L111:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	base.MemoryCopy(m, v447+v444*v356, v18+int32(112), v444)
	goto L104
}
func F_handler_rowid_filter_check(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	if v5 != 0 {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 316, 4)))
		m.T0[v49].(func(*base.Module, int32, int32))(m, l0, v47)
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
			v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v52, v53)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				return int32(0)
			} else {
				return v56
			}
		}
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
		v7 = F_thd_kill_level(m, v6)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
				if v24 == int32(0) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 316, 4)))
					m.T0[v49].(func(*base.Module, int32, int32))(m, l0, v47)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
						v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v52, v53)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							return v56
						}
					}
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
					v30 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v27, v28, v29)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						if v30 == int32(0) {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
							v35 = v34
						} else {
							v35 = v30
						}
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
						if v38 == int32(1) {
							v41 = int32(0) - v35
						} else {
							v41 = v35
						}
						if v41 <= int32(0) {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 316, 4)))
							m.T0[v49].(func(*base.Module, int32, int32))(m, l0, v47)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
								v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v52, v53)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									return v56
								}
							}
						} else {
							return int32(2)
						}
					}
				}
			} else {
				v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				if v15&int64(281474976710657) == int64(0) {
					v20 = int32(50)
				} else {
					v20 = int32(100)
				}
				if v7 <= v20 {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
					if v24 == int32(0) {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 316, 4)))
						m.T0[v49].(func(*base.Module, int32, int32))(m, l0, v47)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
							v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v52, v53)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								return v56
							}
						}
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
						v30 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v27, v28, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							if v30 == int32(0) {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
								v35 = v34
							} else {
								v35 = v30
							}
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
							if v38 == int32(1) {
								v41 = int32(0) - v35
							} else {
								v41 = v35
							}
							if v41 <= int32(0) {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 316, 4)))
								m.T0[v49].(func(*base.Module, int32, int32))(m, l0, v47)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
									v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v52, v53)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										return v56
									}
								}
							} else {
								return int32(2)
							}
						}
					}
				} else {
					return int32(3)
				}
			}
		}
	}
}
