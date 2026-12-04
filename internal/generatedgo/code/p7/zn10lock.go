package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb(m *base.Module, l0 int64, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int64
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v197 int64
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int64
	_ = v208
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v221 int64
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v296 int64
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v307 int64
	_ = v307
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int64
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	goto L1
L1:
	;
	v11 = int32(27587584)
	goto L7
L2:
	;
	if v32 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L2
L5:
	;
	v32 = v30
	goto L4
L6:
	;
	v30 = int32(10)
	goto L5
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	switch v18&int32(2147483647) - int32(2147483646) {
	case 0:
		v30 = int32(6)
		goto L5
	case 1:
		goto L6
	default:
		goto L9
	}
L8:
	;
	v32 = int32(0)
	goto L4
L9:
	;
	v26 = base.AtomicRmwCmpxchg32(m, v11, int32(0), v18, v18+int32(1))
	if v26 != v18 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27587584))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587708, 0, 4)))
	v47 = base.I32_wrap_i64(l0) + base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64)))*int32(1048577)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587704, 0, 4)))
	v50 = base.I32_rem_u_s(v47, v49)
	v51 = int32(2)
	v55 = base.I32_div_u_s(v50, int32(15))
	v60 = v40 + v50<<(uint(v51)%32) + v55<<(uint(v51)%32) + int32(4)
	v62 = v60 & int32(-64)
	v63 = int32(0)
	v66 = base.AtomicRmwCmpxchg32(m, v62, v63, v63, int32(-2147483648))
	if v66 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	v68 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v69 = int32(0)
	v72 = base.AtomicRmwCmpxchg32(m, v62, v69, v69, int32(-2147483648))
	if v72 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v84 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	goto L18
L20:
	;
	goto L23
L21:
	;
	goto L22
L22:
	;
	v83 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L19
L23:
	;
	v76 = F_pthread_cond_wait(m, int32(27587640), int32(27587616))
	mBase = m.M
	v77 = int32(0)
	v80 = base.AtomicRmwCmpxchg32(m, v62, v77, v77, int32(-2147483648))
	if v80 != 0 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	goto L24
L26:
	;
	if l1 == int32(0) {
		v232 = v62
		goto L44
	} else {
		goto L45
	}
L27:
	;
	v89 = v84
	goto L28
L28:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 40, 8)))
	if l0 == v96 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L26
L30:
	;
	v100 = v89
	v101 = v89
	goto L33
L31:
	;
	goto L32
L32:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if v126 != 0 {
		v89 = v126
		goto L28
	} else {
		goto L43
	}
L33:
	;
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 40, 8)))
	v111 = v101
	goto L35
L35:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
	if v117 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v100, v60)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L14
	} else {
		goto L42
	}
L37:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v100, v60)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L14
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 40, 8)))
	if v122 != v107 {
		v111 = v117
		goto L35
	} else {
		goto L41
	}
L40:
	;
	goto L26
L41:
	;
	goto L36
L42:
	;
	v100 = v117
	v101 = v117
	goto L33
L43:
	;
	goto L29
L44:
	;
	v237 = int32(27587616)
	v238 = F___pthread_mutex_lock(m, v237)
	mBase = m.M
	v241 = base.AtomicRmwSub32(m, v232, int32(0), int32(-2147483648))
	v243 = F_pthread_cond_signal(m, int32(27587640))
	mBase = m.M
	v245 = F___pthread_mutex_unlock(m, v237)
	mBase = m.M
	goto L73
L45:
	;
	v138 = int32(27587616)
	v139 = F___pthread_mutex_lock(m, v138)
	mBase = m.M
	v142 = base.AtomicRmwSub32(m, v62, int32(0), int32(-2147483648))
	v144 = F_pthread_cond_signal(m, int32(27587640))
	mBase = m.M
	v146 = F___pthread_mutex_unlock(m, v138)
	mBase = m.M
	goto L46
L46:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587700, 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587696, 0, 4)))
	v151 = base.I32_rem_u_s(v47, v150)
	v152 = int32(2)
	v156 = base.I32_div_u_s(v151, int32(15))
	v161 = v148 + v151<<(uint(v152)%32) + v156<<(uint(v152)%32) + int32(4)
	v163 = v161 & int32(-64)
	v164 = int32(0)
	v167 = base.AtomicRmwCmpxchg32(m, v163, v164, v164, int32(-2147483648))
	if v167 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v169 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v170 = int32(0)
	v173 = base.AtomicRmwCmpxchg32(m, v163, v170, v170, int32(-2147483648))
	if v173 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v185 == int32(0) {
		v232 = v163
		goto L44
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	goto L54
L52:
	;
	goto L53
L53:
	;
	v184 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L50
L54:
	;
	v177 = F_pthread_cond_wait(m, int32(27587640), int32(27587616))
	mBase = m.M
	v178 = int32(0)
	v181 = base.AtomicRmwCmpxchg32(m, v163, v178, v178, int32(-2147483648))
	if v181 != 0 {
		goto L54
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	goto L55
L57:
	;
	v190 = v185
	goto L58
L58:
	;
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 40, 8)))
	if l0 == v197 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v201, v161)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L14
	} else {
		goto L72
	}
L60:
	;
	goto L59
L61:
	;
	v201 = v190
	v202 = v190
	goto L64
L62:
	;
	goto L63
L63:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
	if v225 != 0 {
		v190 = v225
		goto L58
	} else {
		goto L71
	}
L64:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 40, 8)))
	v212 = v202
	goto L66
L66:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4)))
	if v218 == int32(0) {
		goto L60
	} else {
		goto L68
	}
L67:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v201, v161)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L14
	} else {
		goto L70
	}
L68:
	;
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 40, 8)))
	if v221 != v208 {
		v212 = v218
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v201 = v218
	v202 = v218
	goto L64
L71:
	;
	v232 = v163
	goto L44
L72:
	;
	v232 = v163
	goto L44
L73:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587692, 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587688, 0, 4)))
	v250 = base.I32_rem_u_s(v47, v249)
	v251 = int32(2)
	v255 = base.I32_div_u_s(v250, int32(15))
	v260 = v247 + v250<<(uint(v251)%32) + v255<<(uint(v251)%32) + int32(4)
	v262 = v260 & int32(-64)
	v263 = int32(0)
	v266 = base.AtomicRmwCmpxchg32(m, v262, v263, v263, int32(-2147483648))
	if v266 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v268 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v269 = int32(0)
	v272 = base.AtomicRmwCmpxchg32(m, v262, v269, v269, int32(-2147483648))
	if v272 != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	goto L76
L76:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	if v284 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	goto L76
L78:
	;
	goto L81
L79:
	;
	goto L80
L80:
	;
	v283 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L77
L81:
	;
	v276 = F_pthread_cond_wait(m, int32(27587640), int32(27587616))
	mBase = m.M
	v277 = int32(0)
	v280 = base.AtomicRmwCmpxchg32(m, v262, v277, v277, int32(-2147483648))
	if v280 != 0 {
		goto L81
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	goto L82
L84:
	;
	v336 = int32(27587616)
	v337 = F___pthread_mutex_lock(m, v336)
	mBase = m.M
	v340 = base.AtomicRmwSub32(m, v262, int32(0), int32(-2147483648))
	v342 = F_pthread_cond_signal(m, int32(27587640))
	mBase = m.M
	v344 = F___pthread_mutex_unlock(m, v336)
	mBase = m.M
	goto L102
L85:
	;
	v289 = v284
	goto L86
L86:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 40, 8)))
	if l0 == v296 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L84
L88:
	;
	v300 = v289
	v301 = v289
	goto L91
L89:
	;
	goto L90
L90:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 16, 4)))
	if v326 != 0 {
		v289 = v326
		goto L86
	} else {
		goto L101
	}
L91:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 40, 8)))
	v311 = v301
	goto L93
L93:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	if v317 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v300, v260)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L14
	} else {
		goto L100
	}
L95:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v300, v260)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L14
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 40, 8)))
	if v322 != v307 {
		v311 = v317
		goto L93
	} else {
		goto L99
	}
L98:
	;
	goto L84
L99:
	;
	goto L94
L100:
	;
	v300 = v317
	v301 = v317
	goto L91
L101:
	;
	goto L87
L102:
	;
	goto L103
L103:
	;
	v345 = int32(27587584)
	goto L107
L104:
	;
	return
L106:
	;
	goto L104
L107:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v357 = int32(1)
	v361 = v356 & int32(2147483647)
	if v361 != v357 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if v368 != 0 {
		goto L116
	} else {
		goto L117
	}
L109:
	;
	v364 = v356 - v357
	goto L111
L110:
	;
	v364 = int32(0)
	goto L111
L111:
	;
	if v361 != int32(2147483647) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v368 = v364
	goto L114
L113:
	;
	v368 = int32(0)
	goto L114
L114:
	;
	v370 = base.AtomicRmwCmpxchg32(m, v345, int32(0), v356, v368)
	if v370 != v356 {
		goto L107
	} else {
		goto L115
	}
L115:
	;
	goto L108
L116:
	;
	goto L106
L117:
	;
	v372 = int32(0)
	if base.B2i32(v355 == v372)&base.B2i32(v372 <= v356) != 0 {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	F___wasilibc_futex_wake_wasix(m, v345, v361)
	mBase = m.M
	goto L116
}
