package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5mtr_t11commit_fileER11fil_space_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int64
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	v9 = m.G0
	v10 = int32(16)
	v11 = v9 - v10
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v15 = v13 | v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v15)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746404, 0, 4)))
	if v18 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z27log_write_and_flush_preparev(m)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L8
	}
L2:
	;
	v23 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v23
	v25 = F__ZN5mtr_t7encryptEv(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(0)
	v33 = F__ZN5mtr_t6crc32cEv(m, l0)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v35 = v25 + int32(8)
	goto L1
L7:
	;
	v35 = v33
	goto L1
L8:
	;
	goto L9
L9:
	;
	v38 = int32(27746216)
	v41 = F___pthread_rwlock_trywrlock(m, v38)
	mBase = m.M
	if v41 != int32(10) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618984, 0, 4)))
	m.T0[v111].(func(*base.Module, int32, int32, int32))(m, v11, l0, v35)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L5
	} else {
		goto L37
	}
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
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v48 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v61 = F___pthread_rwlock_trywrlock(m, v38)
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
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v51 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v52 = base.AtomicFence(m)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v53 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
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
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v67 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L13
L26:
	;
	v101 = F___pthread_rwlock_trywrlock(m, v38)
	mBase = m.M
	if v101 == int32(10) {
		goto L24
	} else {
		goto L36
	}
L27:
	;
	goto L28
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v77 = base.AtomicRmwCmpxchg32(m, v38, int32(4), v73, v73+int32(1))
	if v73 != v77 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v80 = v67 | int32(-2147483648)
	v82 = base.AtomicRmwCmpxchg32(m, v38, int32(0), v67, v80)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v84 = F___timedwait(m, v38, v80)
	mBase = m.M
	goto L31
L30:
	;
	goto L29
L31:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v92 = base.AtomicRmwCmpxchg32(m, v38, int32(4), v88, v88-int32(1))
	if v88 != v92 {
		goto L31
	} else {
		goto L33
	}
L32:
	;
	if v84 == int32(0) {
		goto L26
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	if v84 != int32(27) {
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
	if l2 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v126 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	F__Z19log_write_and_flushv(m)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L5
	} else {
		goto L41
	}
L39:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	if v114 == int64(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = int64(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4))) = v119
	goto L38
L41:
	;
	goto L42
L42:
	;
	v129 = int32(27746216)
	goto L46
L43:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v167 = v165 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v167)
	if l2 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L45:
	;
	goto L43
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v141 = int32(1)
	v145 = v140 & int32(2147483647)
	if v145 != v141 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v152 != 0 {
		goto L55
	} else {
		goto L56
	}
L48:
	;
	v148 = v140 - v141
	goto L50
L49:
	;
	v148 = int32(0)
	goto L50
L50:
	;
	if v145 != int32(2147483647) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v152 = v148
	goto L53
L52:
	;
	v152 = int32(0)
	goto L53
L53:
	;
	v154 = base.AtomicRmwCmpxchg32(m, v129, int32(0), v140, v152)
	if v154 != v140 {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	goto L47
L55:
	;
	goto L45
L56:
	;
	v156 = int32(0)
	if base.B2i32(v139 == v156)&base.B2i32(v156 <= v140) != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	F___wasilibc_futex_wake_wasix(m, v129, v145)
	mBase = m.M
	goto L55
L58:
	;
	v207 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v208 != 0 {
		goto L76
	} else {
		goto L77
	}
L59:
	;
	v203 = int32(1)
	goto L58
L60:
	;
	goto L61
L61:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	v174 = F_strlen(m, l2)
	mBase = m.M
	v176 = v174 + int32(1)
	v177 = F___wrap_malloc(m, v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	if v176 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	base.MemoryCopy(m, v177, l2, v176)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v180 = int32(18741572)
	v181 = F___pthread_mutex_lock(m, v180)
	mBase = m.M
	v182 = F__Z19os_file_rename_funcPKcS0_(m, v173, l2)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L5
	} else {
		goto L67
	}
L66:
	;
	v189 = F___pthread_mutex_unlock(m, v180)
	mBase = m.M
	if v188 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	if v182 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v188 = v177
	goto L66
L69:
	;
	goto L70
L70:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4))) = v177
	v188 = v173
	goto L66
L71:
	;
	v203 = v182
	goto L58
L72:
	;
	F_dlfree(m, v188)
	mBase = m.M
	goto L71
L73:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v193 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v197 = F_malloc_usable_size(m, v188)
	mBase = m.M
	v200 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v197))
	goto L72
L75:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4)))
	if v249 != 0 {
		goto L86
	} else {
		goto L87
	}
L76:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 4)))
	if v209 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = int32(0)
	goto L75
L79:
	;
	v212 = v209
	goto L82
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(0)
	v232 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v232
	v235 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v232
	goto L75
L82:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v208, v212)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L5
	} else {
		goto L84
	}
L83:
	;
	goto L81
L84:
	;
	if v218 != 0 {
		v212 = v218
		goto L82
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m, v251, v249)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L5
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	m.G0 = v11 + int32(16)
	return v203
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = int32(0)
	goto L88
}
func F__ZN5mtr_t4initEP11buf_block_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int64
	_ = v197
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	if v81 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v15 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v15))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v18 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v26 = v23
	v28 = v18 << (uint(int32(3)) % 32)
	goto L6
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v35 != l1 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L1
L8:
	;
	v66 = int32(8)
	v69 = v28 - v66
	if v69 != 0 {
		v26 = v26 + v66
		v28 = v69
		goto L6
	} else {
		goto L15
	}
L9:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 1))))
	if v39&int32(2) == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v44 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v44)), 0, 4))) = int32(18)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v50 = v48 | v44
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v50)
	if v48&int32(8) != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v55 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v55) < base.Ui64(int64(2)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v63 = int32(8)
	goto L14
L13:
	;
	v63 = int32(0)
	goto L14
L14:
	;
	v64 = v56&int32(247) | v63
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v64)
	goto L1
L15:
	;
	goto L7
L16:
	;
	v212 = int32(180)
	v213 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(180), 4)))))
	v219 = base.AtomicRmwAdd32(m, l1, v212, v213&int32(-536870912)^int32(1610612736))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v220&int32(1) == int32(0) {
		goto L60
	} else {
		goto L61
	}
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 4)))
	if v84 != base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64))) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v89 = base.I32_wrap_i64(v12)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	v92 = v90 + int32(4)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v93 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	if v176 == int32(0) {
		goto L16
	} else {
		goto L50
	}
L20:
	;
	v155 = int32(0)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 16, 4)))
	if base.Ui32(v89) < base.Ui32(v156) {
		v164 = v155
		goto L44
	} else {
		goto L45
	}
L21:
	;
	v134 = v92
	goto L41
L22:
	;
	v120 = v93
	goto L38
L23:
	;
	v98 = v92
	v100 = v93
	goto L26
L24:
	;
	goto L25
L25:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	if v116 != 0 {
		goto L21
	} else {
		goto L37
	}
L26:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v106 = base.B2i32(base.Ui32(v105) < base.Ui32(v89))
	if base.Ui32(v105) < base.Ui32(v89) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v107 != v92 {
		v148 = v107
		goto L20
	} else {
		goto L35
	}
L28:
	;
	v107 = v98
	goto L30
L29:
	;
	v107 = v100
	goto L30
L30:
	;
	if base.Ui32(v105) < base.Ui32(v89) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v110 = int32(4)
	goto L33
L32:
	;
	v110 = int32(0)
	goto L33
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v110)), 0, 4)))
	if v112 != 0 {
		v98 = v107
		v100 = v112
		goto L26
	} else {
		goto L34
	}
L34:
	;
	goto L27
L35:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	if v114 != 0 {
		goto L22
	} else {
		goto L36
	}
L36:
	;
	v176 = int32(0)
	goto L19
L37:
	;
	v176 = int32(0)
	goto L19
L38:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	if v129 != 0 {
		v120 = v129
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v148 = v120
	goto L20
L40:
	;
	goto L39
L41:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v134 == v142 {
		v134 = v141
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v148 = v141
	goto L20
L43:
	;
	goto L42
L44:
	;
	v176 = v164
	goto L19
L45:
	;
	if v148 == v92 {
		v164 = v155
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 20, 4)))
	if base.Ui32(v159) < base.Ui32(v89) {
		v164 = v155
		goto L44
	} else {
		goto L47
	}
L47:
	;
	F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m, v90, v148, v89)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	return
L49:
	;
	v164 = int32(1)
	goto L44
L50:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	if v180 != 0 {
		goto L16
	} else {
		goto L51
	}
L51:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	if v181 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v179 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v179, v182)
	mBase = m.M
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v179, v184)
	mBase = m.M
	F___wrap_free(m, v181)
	mBase = m.M
	goto L55
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = int64(0)
	goto L16
L57:
	;
	F_dlfree(m, v179)
	mBase = m.M
	goto L56
L58:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v190 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v194 = F_malloc_usable_size(m, v179)
	mBase = m.M
	v197 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v194))
	goto L57
L60:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 516, 4)))
	if base.Ui32(int32(509)) <= base.Ui32(v226+int32(11)) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	return
L63:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v231 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v285 = v225
	v288 = v226
	goto L65
L65:
	;
	v289 = v288 + v285
	v291 = v289 + int32(9)
	v294 = base.I32_wrap_i64(int64(base.Ui64(v12) >> (uint(int64(32)) % 64)))
	v296 = v289 + int32(8)
	if base.Ui64(v12) < base.Ui64(int64(549755813888)) {
		v354 = v294
		v356 = int32(1)
		goto L77
	} else {
		goto L78
	}
L66:
	;
	v234 = int32(0)
	v237 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v234, int32(520), v234)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L48
	} else {
		goto L69
	}
L67:
	;
	v248 = v231
	goto L68
L68:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(24))), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4)))
	v257 = v255 + int32(520)
	if base.Ui32(v252) < base.Ui32(v257) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	if v237 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4))) = v237
	goto L72
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v237
	v248 = v237
	goto L68
L73:
	;
	v260 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v248, int32(520))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L48
	} else {
		goto L76
	}
L74:
	;
	v267 = v255
	v268 = v249
	v269 = v257
	goto L75
L75:
	;
	v270 = v267 + v268
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 516, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(36))), 0, 4))) = v269
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v276
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 516, 4)))
	v285 = v270
	v288 = v283
	goto L65
L76:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(36))), 0, 4)))
	v267 = v264
	v268 = v260
	v269 = v264 + int32(520)
	goto L75
L77:
	;
	v357 = v296 + v356
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))) = uint8(v354)
	v360 = v356 + int32(1)
	v361 = base.I32_wrap_i64(v12)
	if base.Ui32(v361) < base.Ui32(int32(128)) {
		goto L91
	} else {
		goto L92
	}
L78:
	;
	if base.Ui64(v12) <= base.Ui64(int64(70918499991551)) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v302 = int32(128)
	v303 = v294 - v302
	v307 = int32(base.Ui32(v303)>>(uint(int32(8))%32)) | v302
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))) = uint8(v307)
	v354 = v303
	v356 = int32(2)
	goto L77
L80:
	;
	goto L81
L81:
	;
	if base.Ui64(v12) <= base.Ui64(int64(9078117754732543)) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v349 = int32(base.Ui32(v345) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v296)), 1, 1))) = uint8(v349)
	v354 = v345
	v356 = v344 + int32(2)
	goto L77
L83:
	;
	v313 = v294 - int32(16512)
	v317 = int32(base.Ui32(v313)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))) = uint8(v317)
	v344 = int32(1)
	v345 = v313
	goto L82
L84:
	;
	goto L85
L85:
	;
	if base.Ui64(v12) <= base.Ui64(int64(1161999622361579519)) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 1, 1))) = uint8(v337)
	v342 = int32(base.Ui32(v336) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v296)), 0, 1))) = uint8(v342)
	v344 = v338
	v345 = v336
	goto L82
L87:
	;
	v323 = v294 - int32(2113664)
	v336 = v323
	v337 = int32(base.Ui32(v323)>>(uint(int32(24))%32)) | int32(-32)
	v338 = int32(2)
	goto L86
L88:
	;
	goto L89
L89:
	;
	v330 = v294 - int32(270549120)
	v332 = int32(base.Ui32(v330) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 2, 1))) = uint8(v332)
	v336 = v330
	v337 = int32(240)
	v338 = int32(3)
	goto L86
L90:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v420)), 0, 1))) = uint8(v419)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v427 = v296 + (v420 + int32(1))
	v432 = v427 + (v296 ^ int32(-1)) | int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))) = uint8(v432)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 516, 4))) = v427 - v434 - int32(8)
	v440 = int32(24)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v440)
	goto L62
L91:
	;
	v419 = v361
	v420 = v360
	goto L90
L92:
	;
	goto L93
L93:
	;
	v364 = v296 + v360
	if base.Ui32(v361) <= base.Ui32(int32(16511)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v367 = int32(128)
	v368 = v361 - v367
	v372 = int32(base.Ui32(v368)>>(uint(int32(8))%32)) | v367
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v372)
	v419 = v368
	v420 = v356 + int32(2)
	goto L90
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(v361) <= base.Ui32(int32(2113663)) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v415 = int32(base.Ui32(v411) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v412)), 1, 1))) = uint8(v415)
	v419 = v411
	v420 = v412 + int32(2)
	goto L90
L98:
	;
	v379 = v361 - int32(16512)
	v383 = int32(base.Ui32(v379)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v383)
	v411 = v379
	v412 = v360
	goto L97
L99:
	;
	goto L100
L100:
	;
	if base.Ui32(v361) <= base.Ui32(int32(270549119)) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v405)
	v409 = int32(base.Ui32(v403) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v404)), 0, 1))) = uint8(v409)
	v411 = v403
	v412 = v404
	goto L97
L102:
	;
	v390 = v361 - int32(2113664)
	v403 = v390
	v404 = v356 + int32(2)
	v405 = int32(base.Ui32(v390)>>(uint(int32(24))%32)) | int32(-32)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v396 = v361 - int32(270549120)
	v398 = int32(base.Ui32(v396) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2, 1))) = uint8(v398)
	v403 = v396
	v404 = v356 + int32(3)
	v405 = int32(240)
	goto L101
}
func F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	v4 = l3
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v5&int32(1) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v10 == v4 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v18) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L4
L6:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v92&int32(1) != 0 {
		goto L1
	} else {
		goto L24
	}
L7:
	;
	v21 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v21))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v26 = v24 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v26)
	if v24&int32(3) == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v32 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v40 = v37
	v41 = v32 << (uint(int32(3)) % 32)
	goto L13
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v44 != l1 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v76 = int32(8)
	v79 = v41 - v76
	if v79 != 0 {
		v40 = v40 + v76
		v41 = v79
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(4))), 0, 4)))
	if v48&int32(6) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v48&int32(16) != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(4))), 0, 4))) = v48 | int32(16)
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v60&int32(8) != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v64 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v64) < base.Ui64(int64(2)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v72 = int32(8)
	goto L22
L21:
	;
	v72 = int32(0)
	goto L22
L22:
	;
	v73 = v65&int32(247) | v72
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v73)
	goto L6
L23:
	;
	goto L14
L24:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v96 = int32(1)
	v98 = l2 - v13
	v101 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v95, l1, v96, v96, v98&int32(65535))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return
L26:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v103)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 516, 4))) = v101 - v105 - int32(7)
	v111 = v98 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v111)
	goto L1
}
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int64
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int64
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v166 int32
	_ = v166
	v7 = int32(8)
	v13 = l3<<(uint(v7)%32) | int32(base.Ui32(l3&int32(65280))>>(uint(v7)%32))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v14&int32(1) != 0 {
		v28 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v166
L2:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v13)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v35) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v17 != v13&int32(255) {
		v28 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v22 == l3&int32(255) {
		v166 = int32(0)
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = l2 + int32(1)
	goto L2
L6:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v109&int32(1) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L7:
	;
	v38 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v38))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v43 = v41 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v43)
	if v41&int32(3) == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v49 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v57 = v54
	v58 = v49 << (uint(int32(3)) % 32)
	goto L13
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v61 != l1 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v93 = int32(8)
	v96 = v58 - v93
	if v96 != 0 {
		v57 = v57 + v93
		v58 = v96
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4)))
	if v65&int32(6) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v65&int32(16) != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4))) = v65 | int32(16)
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v77&int32(8) != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v81 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v81) < base.Ui64(int64(2)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v89 = int32(8)
	goto L22
L21:
	;
	v89 = int32(0)
	goto L22
L22:
	;
	v90 = v82&int32(247) | v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v90)
	goto L6
L23:
	;
	goto L14
L24:
	;
	v114 = v28 - v30
	v117 = l2 + int32(2) - v28
	if base.Ui32(v117) <= base.Ui32(int32(490)) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v166 = int32(1)
	goto L1
L27:
	;
	v153 = v117 + v114
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v153)
	goto L26
L28:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v124 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v120, l1, v117, int32(1), v114&int32(65535))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v139 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v135, l1, v117, int32(0), v114&int32(65535))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L31
	} else {
		goto L36
	}
L31:
	;
	return int32(0)
L32:
	;
	if v117 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	base.MemoryCopy(m, v124, v28, v117)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 516, 4))) = v124 + v117 - v129 - int32(8)
	goto L27
L36:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 516, 4))) = v139 - v141 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), v28, v117)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L27
}
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int64
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	v7 = int32(8)
	v11 = l3<<(uint(v7)%32) | int32(base.Ui32(l3)>>(uint(v7)%32))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v12&int32(1) != 0 {
		v25 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v11)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v32) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v15 != v11&int32(255) {
		v25 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v19 == l3&int32(255) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v25 = l2 + int32(1)
	goto L2
L6:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v106&int32(1) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L7:
	;
	v35 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v35))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v40 = v38 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v40)
	if v38&int32(3) == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v46 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v54 = v51
	v55 = v46 << (uint(int32(3)) % 32)
	goto L13
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v58 != l1 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v90 = int32(8)
	v93 = v55 - v90
	if v93 != 0 {
		v54 = v54 + v90
		v55 = v93
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(4))), 0, 4)))
	if v62&int32(6) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v62&int32(16) != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(4))), 0, 4))) = v62 | int32(16)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v74&int32(8) != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v78 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v78) < base.Ui64(int64(2)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v86 = int32(8)
	goto L22
L21:
	;
	v86 = int32(0)
	goto L22
L22:
	;
	v87 = v79&int32(247) | v86
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v87)
	goto L6
L23:
	;
	goto L14
L24:
	;
	v111 = v25 - v27
	v114 = l2 + int32(2) - v25
	if base.Ui32(v114) <= base.Ui32(int32(490)) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	goto L1
L27:
	;
	v148 = v114 + v111
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v148)
	goto L26
L28:
	;
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v121 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v117, l1, v114, int32(1), v111&int32(65535))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v134 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v130, l1, v114, int32(0), v111&int32(65535))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L31
	} else {
		goto L36
	}
L31:
	;
	return
L32:
	;
	if v114 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	base.MemoryCopy(m, v121, v25, v114)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 516, 4))) = v121 + v114 - v124 - int32(8)
	goto L27
L36:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 516, 4))) = v134 - v136 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), v25, v114)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L27
}
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int64
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int64
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v185 int32
	_ = v185
	v7 = int32(8)
	v8 = base.I32_rotr(l3, v7)
	v16 = v8 ^ int32(base.Ui32((l3^base.I32_rotr(l3, int32(16)))&int32(-16711936))>>(uint(v7)%32))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v17&int32(1) != 0 {
		v47 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v185
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v54) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != v16&int32(255) {
		v47 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v26 != int32(base.Ui32(v16)>>(uint(int32(8))%32))&int32(255) {
		v47 = l2 + int32(1)
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v34 != int32(base.Ui32(v16)>>(uint(int32(16))%32))&int32(255) {
		v47 = l2 + int32(2)
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if v41 == int32(base.Ui32(v8)>>(uint(int32(24))%32)) {
		v185 = int32(0)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v47 = l2 + int32(3)
	goto L2
L8:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v128&int32(1) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L9:
	;
	v57 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v57))
	goto L8
L10:
	;
	goto L11
L11:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v62 = v60 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v62)
	if v60&int32(3) == int32(1) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	goto L8
L13:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v68 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v76 = v73
	v77 = v68 << (uint(int32(3)) % 32)
	goto L15
L15:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v80 != l1 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L12
L17:
	;
	v112 = int32(8)
	v115 = v77 - v112
	if v115 != 0 {
		v76 = v76 + v112
		v77 = v115
		goto L15
	} else {
		goto L25
	}
L18:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(4))), 0, 4)))
	if v84&int32(6) == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	if v84&int32(16) != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(4))), 0, 4))) = v84 | int32(16)
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v96&int32(8) != 0 {
		goto L12
	} else {
		goto L21
	}
L21:
	;
	v100 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v100) < base.Ui64(int64(2)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v108 = int32(8)
	goto L24
L23:
	;
	v108 = int32(0)
	goto L24
L24:
	;
	v109 = v101&int32(247) | v108
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v109)
	goto L8
L25:
	;
	goto L16
L26:
	;
	v133 = v47 - v49
	v136 = l2 + int32(4) - v47
	if base.Ui32(v136) <= base.Ui32(int32(490)) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	v185 = int32(1)
	goto L1
L29:
	;
	v172 = v136 + v133
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v172)
	goto L28
L30:
	;
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v143 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v139, l1, v136, int32(1), v133&int32(65535))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v158 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v154, l1, v136, int32(0), v133&int32(65535))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L33
	} else {
		goto L38
	}
L33:
	;
	return int32(0)
L34:
	;
	if v136 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	base.MemoryCopy(m, v143, v47, v136)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 516, 4))) = v143 + v136 - v148 - int32(8)
	goto L29
L38:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 516, 4))) = v158 - v160 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), v47, v136)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L29
}
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	mBase := m.M
	_ = mBase
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v27 int64
	_ = v27
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v168 int64
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v220 int64
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	v11 = int64(56)
	v13 = int64(65280)
	v15 = int64(40)
	v17 = l3<<(uint(v11)%64) | l3&v13<<(uint(v15)%64)
	v18 = int64(16711680)
	v20 = int64(24)
	v22 = int64(4278190080)
	v24 = int64(8)
	v27 = v17 | (l3&v18<<(uint(v20)%64) | l3&v22<<(uint(v24)%64))
	v45 = v27 | (int64(base.Ui64(l3)>>(uint(v24)%64))&v22 | int64(base.Ui64(l3)>>(uint(v20)%64))&v18 | (int64(base.Ui64(l3)>>(uint(v15)%64))&v13 | int64(base.Ui64(l3)>>(uint(v11)%64))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v46&int32(1) != 0 {
		v115 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v45
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v122) {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v49 != base.I32_wrap_i64(v45)&int32(255) {
		v115 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v56 != base.I32_wrap_i64(int64(base.Ui64(v45)>>(uint(int64(8))%64)))&int32(255) {
		v115 = l2 + int32(1)
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v65 != base.I32_wrap_i64(int64(base.Ui64(v45)>>(uint(int64(16))%64)))&int32(255) {
		v115 = l2 + int32(2)
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if v74 != base.I32_wrap_i64(int64(base.Ui64(v45)>>(uint(int64(24))%64)))&int32(255) {
		v115 = l2 + int32(3)
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v83 != base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(int64(32))%64)))&int32(255) {
		v115 = l2 + int32(4)
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
	if v92 != base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(int64(40))%64)))&int32(255) {
		v115 = l2 + int32(5)
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v101 != base.I32_wrap_i64(int64(base.Ui64(v17)>>(uint(int64(48))%64)))&int32(255) {
		v115 = l2 + int32(6)
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))))
	if v108 == base.I32_wrap_i64(l3&int64(255)) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v115 = l2 + int32(7)
	goto L2
L12:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v196&int32(1) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L13:
	;
	v125 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v125))
	goto L12
L14:
	;
	goto L15
L15:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v130 = v128 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v130)
	if v128&int32(3) == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L12
L17:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v136 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v144 = v141
	v145 = v136 << (uint(int32(3)) % 32)
	goto L19
L19:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	if v148 != l1 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L16
L21:
	;
	v180 = int32(8)
	v183 = v145 - v180
	if v183 != 0 {
		v144 = v144 + v180
		v145 = v183
		goto L19
	} else {
		goto L29
	}
L22:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(4))), 0, 4)))
	if v152&int32(6) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v152&int32(16) != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(4))), 0, 4))) = v152 | int32(16)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v164&int32(8) != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v168 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v168) < base.Ui64(int64(2)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v176 = int32(8)
	goto L28
L27:
	;
	v176 = int32(0)
	goto L28
L28:
	;
	v177 = v169&int32(247) | v176
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v177)
	goto L12
L29:
	;
	goto L20
L30:
	;
	v201 = v115 - v117
	v204 = l2 + int32(8) - v115
	if base.Ui32(v204) <= base.Ui32(int32(490)) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	goto L1
L33:
	;
	v238 = v204 + v201
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v238)
	goto L32
L34:
	;
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v211 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v207, l1, v204, int32(1), v201&int32(65535))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v224 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v220, l1, v204, int32(0), v201&int32(65535))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L37
	} else {
		goto L42
	}
L37:
	;
	return
L38:
	;
	if v204 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	base.MemoryCopy(m, v211, v115, v204)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 516, 4))) = v211 + v204 - v214 - int32(8)
	goto L33
L42:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 516, 4))) = v224 - v226 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), v115, v204)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	goto L33
}
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int64
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v233 int64
	_ = v233
	var v236 int64
	_ = v236
	var v238 int32
	_ = v238
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v260 int64
	_ = v260
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v281 int64
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v364 int32
	_ = v364
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v446 int32
	_ = v446
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470, v470__h uint64
	_, _ = v470, v470__h
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int64
	_ = v491
	var v494 int32
	_ = v494
	var v506 int64
	_ = v506
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v528 int64
	_ = v528
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int64
	_ = v601
	var v602 int64
	_ = v602
	var v604 int64
	_ = v604
	var v606 int64
	_ = v606
	var v609 int64
	_ = v609
	var v611 int64
	_ = v611
	var v613 int64
	_ = v613
	var v615 int64
	_ = v615
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int64
	_ = v640
	var v644 int64
	_ = v644
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v718 int32
	_ = v718
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v755 int32
	_ = v755
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v827 int32
	_ = v827
	var v828 int64
	_ = v828
	var v829 int64
	_ = v829
	var v831 int64
	_ = v831
	var v833 int64
	_ = v833
	var v836 int64
	_ = v836
	var v838 int64
	_ = v838
	var v840 int64
	_ = v840
	var v842 int64
	_ = v842
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int64
	_ = v867
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v882 int32
	_ = v882
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v946 int32
	_ = v946
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v988 int64
	_ = v988
	var v993 int64
	_ = v993
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1025 int32
	_ = v1025
	var v1026 int64
	_ = v1026
	var v1028 int64
	_ = v1028
	var v1035 int32
	_ = v1035
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1045 int32
	_ = v1045
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1112 int32
	_ = v1112
	var v1116 int32
	_ = v1116
	var v1119 int64
	_ = v1119
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1142 int32
	_ = v1142
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1244 int32
	_ = v1244
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	v2 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(48)
	m.G0 = v16
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v18&int32(4) == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v1188 != 0 {
		goto L310
	} else {
		goto L311
	}
L2:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	if v1001 != 0 {
		goto L265
	} else {
		goto L266
	}
L3:
	;
	v23 = int32(3)
	if v18&v23 != v23 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 516, 4)))
	if v28 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v18&int32(1) != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L6
L8:
	;
	F__ZN5mtr_t19process_freed_pagesEv(m, l0)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	F__ZN5mtr_t8do_writeEv(m, v16+int32(32), l0)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L11
	} else {
		goto L143
	}
L11:
	;
	return
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v36 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v47 = v37 + v36<<(uint(int32(3))%32) - int32(8)
	goto L16
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	goto L1
L16:
	;
	v57 = v47 + int32(4)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if base.I32_popcnt(v58) != int32(1) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L15
L18:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v47 != v446 {
		v47 = v47 - int32(8)
		goto L16
	} else {
		goto L142
	}
L19:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v149 = base.AtomicRmwSub32(m, v146, int32(180), int32(1))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v150&int32(16) != 0 {
		goto L53
	} else {
		goto L54
	}
L20:
	;
	switch base.I32_ctz(v58) - int32(5) {
	case 0:
		goto L23
	case 1, 2:
		goto L21
	case 3:
		goto L22
	default:
		goto L19
	}
L21:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4)))
	if v58 == int32(128) {
		goto L42
	} else {
		goto L43
	}
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 64, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v73, int32(88), 4))), uint32(v74))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 128, 4))) = int32(0)
	goto L26
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v68 = base.AtomicRmwSub32(m, v65, int32(124), int32(1))
	if v68 != int32(-2147483647) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v65)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L11
	} else {
		goto L25
	}
L25:
	;
	goto L18
L26:
	;
	v81 = v77 + int32(96)
	goto L30
L29:
	;
	goto L18
L30:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v93 = int32(1)
	v97 = v92 & int32(2147483647)
	if v97 != v93 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v104 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v100 = v92 - v93
	goto L34
L33:
	;
	v100 = int32(0)
	goto L34
L34:
	;
	if v97 != int32(2147483647) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v104 = v100
	goto L37
L36:
	;
	v104 = int32(0)
	goto L37
L37:
	;
	v106 = base.AtomicRmwCmpxchg32(m, v81, int32(0), v92, v104)
	if v106 != v92 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	goto L31
L39:
	;
	goto L29
L40:
	;
	v108 = int32(0)
	if base.B2i32(v91 == v108)&base.B2i32(v108 <= v92) != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	F___wasilibc_futex_wake_wasix(m, v81, v97)
	mBase = m.M
	goto L39
L42:
	;
	v123 = int32(-65536)
	goto L44
L43:
	;
	v123 = int32(-1)
	goto L44
L44:
	;
	v124 = v118 + v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4))) = v124
	if v124 != 0 {
		goto L18
	} else {
		goto L45
	}
L45:
	;
	v126 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v117, int32(132), 4))), uint32(v126))
	if v58 == int32(128) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v117)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L11
	} else {
		goto L52
	}
L47:
	;
	v131 = int32(3)
	v133 = base.AtomicRmwSub32(m, v117, int32(0), v131)
	if v133 != v131 {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v136 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v117, int32(124), 4))), uint32(v136))
	v139 = int32(3)
	v141 = base.AtomicRmwSub32(m, v117, v136, v139)
	if v141 == v139 {
		goto L18
	} else {
		goto L51
	}
L50:
	;
	goto L18
L51:
	;
	goto L46
L52:
	;
	goto L18
L53:
	;
	v153 = int32(0)
	v155 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v146, int32(16), 8)))))
	if base.Ui64(v155) <= base.Ui64(int64(1)) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v380 = v150
	goto L55
L55:
	;
	switch v380 - int32(1) {
	case 0:
		goto L128
	default:
		goto L127
	case 7:
		goto L18
	}
L56:
	;
	goto L59
L57:
	;
	goto L58
L58:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v380 = v378
	goto L55
L59:
	;
	v159 = int32(27746216)
	v162 = F___pthread_rwlock_trywrlock(m, v159)
	mBase = m.M
	if v162 != int32(10) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v232 = int32(0)
	v233 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v236 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v238 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v241 = v233 + v236&int64(8589934591)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4)))
	if v243 == v232 {
		v313 = v153
		goto L87
	} else {
		goto L88
	}
L62:
	;
	goto L60
L63:
	;
	goto L62
L64:
	;
	v167 = int32(-100)
	goto L65
L65:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v169 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v182 = F___pthread_rwlock_trywrlock(m, v159)
	mBase = m.M
	if v182 != int32(10) {
		goto L63
	} else {
		goto L73
	}
L67:
	;
	goto L66
L68:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v172 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v173 = base.AtomicFence(m)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v174 == int32(0) {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v177 != 0 {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v178 = base.AtomicFence(m)
	v180 = v167 + int32(2)
	if v180 != 0 {
		v167 = v180
		goto L65
	} else {
		goto L72
	}
L72:
	;
	goto L67
L73:
	;
	goto L74
L74:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v188 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	goto L63
L76:
	;
	v222 = F___pthread_rwlock_trywrlock(m, v159)
	mBase = m.M
	if v222 == int32(10) {
		goto L74
	} else {
		goto L86
	}
L77:
	;
	goto L78
L78:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v198 = base.AtomicRmwCmpxchg32(m, v159, int32(4), v194, v194+int32(1))
	if v194 != v198 {
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v201 = v188 | int32(-2147483648)
	v203 = base.AtomicRmwCmpxchg32(m, v159, int32(0), v188, v201)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v205 = F___timedwait(m, v159, v201)
	mBase = m.M
	goto L81
L80:
	;
	goto L79
L81:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v213 = base.AtomicRmwCmpxchg32(m, v159, int32(4), v209, v209-int32(1))
	if v209 != v213 {
		goto L81
	} else {
		goto L83
	}
L82:
	;
	if v205 == int32(0) {
		goto L76
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	if v205 != int32(27) {
		goto L63
	} else {
		goto L85
	}
L85:
	;
	goto L76
L86:
	;
	goto L75
L87:
	;
	F__ZN10buf_pool_t22insert_into_flush_listEP10buf_page_tP11buf_block_ty(m, v313, v146, v241)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L11
	} else {
		goto L110
	}
L88:
	;
	v248 = v243
	goto L89
L89:
	;
	v260 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v248, int32(16), 8)))))
	if v260 != int64(1) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v313 = v291
	goto L87
L91:
	;
	goto L90
L92:
	;
	if base.Ui64(v260) <= base.Ui64(v241) {
		v313 = v153
		goto L87
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v248)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L11
	} else {
		goto L108
	}
L95:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 188, 4)))
	if v264 == int32(0) {
		v291 = v248
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4)))
	if v291 != v303 {
		goto L91
	} else {
		goto L107
	}
L97:
	;
	v268 = v264
	v269 = v248
	goto L98
L98:
	;
	v281 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v268, int32(16), 8)))))
	if v281 == int64(1) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v291 = v287
	goto L96
L100:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 188, 4)))
	if v288 != 0 {
		v268 = v288
		v269 = v287
		goto L98
	} else {
		goto L106
	}
L101:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v268)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L11
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	if base.Ui64(v281) <= base.Ui64(v241) {
		v291 = v269
		goto L96
	} else {
		goto L105
	}
L104:
	;
	v287 = v269
	goto L100
L105:
	;
	v287 = v268
	goto L100
L106:
	;
	goto L99
L107:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v306
	goto L91
L108:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4)))
	if v311 != 0 {
		v248 = v311
		goto L89
	} else {
		goto L109
	}
L109:
	;
	v313 = v153
	goto L87
L110:
	;
	goto L111
L111:
	;
	v327 = int32(27746216)
	goto L115
L112:
	;
	v364 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L58
L114:
	;
	goto L112
L115:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v339 = int32(1)
	v343 = v338 & int32(2147483647)
	if v343 != v339 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if v350 != 0 {
		goto L124
	} else {
		goto L125
	}
L117:
	;
	v346 = v338 - v339
	goto L119
L118:
	;
	v346 = int32(0)
	goto L119
L119:
	;
	if v343 != int32(2147483647) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v350 = v346
	goto L122
L121:
	;
	v350 = int32(0)
	goto L122
L122:
	;
	v352 = base.AtomicRmwCmpxchg32(m, v327, int32(0), v338, v350)
	if v352 != v338 {
		goto L115
	} else {
		goto L123
	}
L123:
	;
	goto L116
L124:
	;
	goto L114
L125:
	;
	v354 = int32(0)
	if base.B2i32(v337 == v354)&base.B2i32(v354 <= v338) != 0 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	F___wasilibc_futex_wake_wasix(m, v327, v343)
	mBase = m.M
	goto L124
L127:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 160, 4)))
	v407 = v380 & int32(4)
	if v407 != 0 {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	v396 = base.AtomicRmwSub32(m, v146, int32(156), int32(1))
	if v396 != int32(-2147483647) {
		goto L18
	} else {
		goto L129
	}
L129:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v146+int32(32))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L11
	} else {
		goto L130
	}
L130:
	;
	goto L18
L131:
	;
	v408 = int32(-65536)
	goto L133
L132:
	;
	v408 = int32(-1)
	goto L133
L133:
	;
	v409 = v403 + v408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 160, 4))) = v409
	if v409 != 0 {
		goto L18
	} else {
		goto L134
	}
L134:
	;
	v412 = v146 + int32(32)
	v413 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v146, int32(164), 4))), uint32(v413))
	if v407 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v412)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L11
	} else {
		goto L141
	}
L136:
	;
	v416 = int32(3)
	v418 = base.AtomicRmwSub32(m, v412, int32(0), v416)
	if v418 != v416 {
		goto L135
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v421 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v146, int32(156), 4))), uint32(v421))
	v424 = int32(3)
	v426 = base.AtomicRmwSub32(m, v146, int32(32), v424)
	if v426 == v424 {
		goto L18
	} else {
		goto L140
	}
L139:
	;
	goto L18
L140:
	;
	goto L135
L141:
	;
	goto L18
L142:
	;
	goto L17
L143:
	;
	F__ZN5mtr_t19process_freed_pagesEv(m, l0)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L11
	} else {
		goto L144
	}
L144:
	;
	v471 = int32(16)
	base.Simd_p_fx679(m, v16)
	v474 = v16 + v471
	v475 = m.G0
	goto L147
L145:
	;
	v978 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v978
	if v975 == v978 {
		goto L257
	} else {
		goto L258
	}
L146:
	;
	v960 = int32(18742584)
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742584, 0, 4))) = v962 + v957
	v975 = v957
	goto L145
L147:
	;
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v476&int32(8) != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	m.ExcPending = 0
	m.G0 = v475
	F__ZSt9terminatev(m)
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L11
	} else {
		goto L256
	}
L150:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v482 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v486 = int32(0)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4)))
	if v488 == v486 {
		v573 = v486
		goto L153
	} else {
		goto L154
	}
L151:
	;
	goto L152
L152:
	;
	F__ZN5mtr_t18commit_log_releaseEv(m, l0)
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L149
	} else {
		goto L195
	}
L153:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v480+v479<<(uint(int32(3))%32) != v574 {
		goto L175
	} else {
		goto L176
	}
L154:
	;
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 8)))
	v494 = v488
	goto L155
L155:
	;
	v506 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v494, int32(16), 8)))))
	if v506 != int64(1) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v573 = int32(0)
	goto L153
L157:
	;
	if base.Ui64(v506) <= base.Ui64(v491) {
		v573 = int32(0)
		goto L153
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v494)
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L149
	} else {
		goto L173
	}
L160:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 188, 4)))
	if v511 == int32(0) {
		v538 = v494
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4)))
	if v550 != v538 {
		v573 = v538
		goto L153
	} else {
		goto L172
	}
L162:
	;
	v515 = v511
	v516 = v494
	goto L163
L163:
	;
	v528 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v515, int32(16), 8)))))
	if v528 == int64(1) {
		goto L166
	} else {
		goto L167
	}
L164:
	;
	v538 = v534
	goto L161
L165:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 188, 4)))
	if v535 != 0 {
		v515 = v535
		v516 = v534
		goto L163
	} else {
		goto L171
	}
L166:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v515)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L149
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	if base.Ui64(v528) <= base.Ui64(v491) {
		v538 = v516
		goto L161
	} else {
		goto L170
	}
L169:
	;
	v534 = v516
	goto L165
L170:
	;
	v534 = v515
	goto L165
L171:
	;
	goto L164
L172:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v553
	v573 = v538
	goto L153
L173:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742572, 0, 4)))
	if v558 != 0 {
		v494 = v558
		goto L155
	} else {
		goto L174
	}
L174:
	;
	goto L156
L175:
	;
	v583 = v479<<(uint(int32(3))%32) + v480 - int32(8)
	v587 = v574
	v591 = v2
	goto L178
L176:
	;
	v665 = v2
	goto L177
L177:
	;
	v668 = int32(18742584)
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742584, 0, 4))) = v670 + v665
	F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(0))
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L149
	} else {
		goto L188
	}
L178:
	;
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583+int32(4))), 0, 1))))
	if v596&int32(16) != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	v665 = v651
	goto L177
L180:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 168, 4)))
	v601 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8)))
	v602 = int64(56)
	v604 = int64(65280)
	v606 = int64(40)
	v609 = int64(16711680)
	v611 = int64(24)
	v613 = int64(4278190080)
	v615 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 16, 8))) = v601<<(uint(v602)%64) | v601&v604<<(uint(v606)%64) | (v601&v609<<(uint(v611)%64) | v601&v613<<(uint(v615)%64)) | (int64(base.Ui64(v601)>>(uint(v615)%64))&v613 | int64(base.Ui64(v601)>>(uint(v611)%64))&v609 | (int64(base.Ui64(v601)>>(uint(v606)%64))&v604 | int64(base.Ui64(v601)>>(uint(v602)%64))))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 172, 4)))
	if v638 != 0 {
		goto L183
	} else {
		goto L184
	}
L181:
	;
	v650 = v587
	v651 = v591
	goto L182
L182:
	;
	if v583 != v650 {
		v583 = v583 - int32(8)
		v587 = v650
		v591 = v651
		goto L178
	} else {
		goto L187
	}
L183:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 168, 4)))
	v640 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 16, 8))) = v640
	goto L185
L184:
	;
	goto L185
L185:
	;
	v644 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 8)))
	F__ZN10buf_pool_t22insert_into_flush_listEP10buf_page_tP11buf_block_ty(m, v573, v599, v644)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L149
	} else {
		goto L186
	}
L186:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v650 = v647
	v651 = v591 + int32(1)
	goto L182
L187:
	;
	goto L179
L188:
	;
	v677 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	F__ZN5mtr_t18commit_log_releaseEv(m, l0)
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L149
	} else {
		goto L189
	}
L189:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v680 == int32(0) {
		v975 = v665
		goto L145
	} else {
		goto L190
	}
L190:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v689 = v683 + v680<<(uint(int32(3))%32)
	goto L191
L191:
	;
	v701 = v689 - int32(8)
	F__ZNK15mtr_memo_slot_t7releaseEv(m, v701)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L149
	} else {
		goto L193
	}
L192:
	;
	v975 = v665
	goto L145
L193:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v701 != v704 {
		v689 = v701
		goto L191
	} else {
		goto L194
	}
L194:
	;
	goto L192
L195:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v708 == int32(0) {
		v957 = v2
		goto L146
	} else {
		goto L196
	}
L196:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v718 = v711 + v708<<(uint(int32(3))%32) - int32(8)
	v727 = v2
	goto L197
L197:
	;
	v731 = v718 + int32(4)
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	if base.I32_popcnt(v732) != int32(1) {
		goto L200
	} else {
		goto L201
	}
L198:
	;
	v957 = v923
	goto L146
L199:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v926 != v718 {
		v718 = v718 - int32(8)
		v727 = v923
		goto L197
	} else {
		goto L255
	}
L200:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	v823 = base.AtomicRmwSub32(m, v820, int32(180), int32(1))
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	if v824&int32(16) != 0 {
		goto L236
	} else {
		goto L237
	}
L201:
	;
	switch base.I32_ctz(v732) - int32(5) {
	case 0:
		goto L204
	case 1, 2:
		goto L202
	case 3:
		goto L203
	default:
		goto L200
	}
L202:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 128, 4)))
	if v732 == int32(128) {
		goto L223
	} else {
		goto L224
	}
L203:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 64, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v747, int32(88), 4))), uint32(v748))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 128, 4))) = int32(0)
	goto L207
L204:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	v742 = base.AtomicRmwSub32(m, v739, int32(124), int32(1))
	if v742 != int32(-2147483647) {
		v923 = v727
		goto L199
	} else {
		goto L205
	}
L205:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v739)
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L149
	} else {
		goto L206
	}
L206:
	;
	v923 = v727
	goto L199
L207:
	;
	v755 = v751 + int32(96)
	goto L211
L210:
	;
	v923 = v727
	goto L199
L211:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 4, 4)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 4)))
	v767 = int32(1)
	v771 = v766 & int32(2147483647)
	if v771 != v767 {
		goto L213
	} else {
		goto L214
	}
L212:
	;
	if v778 != 0 {
		goto L220
	} else {
		goto L221
	}
L213:
	;
	v774 = v766 - v767
	goto L215
L214:
	;
	v774 = int32(0)
	goto L215
L215:
	;
	if v771 != int32(2147483647) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v778 = v774
	goto L218
L217:
	;
	v778 = int32(0)
	goto L218
L218:
	;
	v780 = base.AtomicRmwCmpxchg32(m, v755, int32(0), v766, v778)
	if v780 != v766 {
		goto L211
	} else {
		goto L219
	}
L219:
	;
	goto L212
L220:
	;
	goto L210
L221:
	;
	v782 = int32(0)
	if base.B2i32(v765 == v782)&base.B2i32(v782 <= v766) != 0 {
		goto L220
	} else {
		goto L222
	}
L222:
	;
	F___wasilibc_futex_wake_wasix(m, v755, v771)
	mBase = m.M
	goto L220
L223:
	;
	v797 = int32(-65536)
	goto L225
L224:
	;
	v797 = int32(-1)
	goto L225
L225:
	;
	v798 = v792 + v797
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 128, 4))) = v798
	if v798 != 0 {
		v923 = v727
		goto L199
	} else {
		goto L226
	}
L226:
	;
	v800 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v791, int32(132), 4))), uint32(v800))
	if v732 == int32(128) {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v791)
	mBase = m.M
	v819 = m.ExcPending
	if v819 != 0 {
		goto L149
	} else {
		goto L233
	}
L228:
	;
	v805 = int32(3)
	v807 = base.AtomicRmwSub32(m, v791, int32(0), v805)
	if v807 != v805 {
		goto L227
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v810 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v791, int32(124), 4))), uint32(v810))
	v813 = int32(3)
	v815 = base.AtomicRmwSub32(m, v791, v810, v813)
	if v815 == v813 {
		v923 = v727
		goto L199
	} else {
		goto L232
	}
L231:
	;
	v923 = v727
	goto L199
L232:
	;
	goto L227
L233:
	;
	v923 = v727
	goto L199
L234:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 160, 4)))
	if v877 == int32(4) {
		goto L244
	} else {
		goto L245
	}
L235:
	;
	v882 = base.AtomicRmwSub32(m, v820, int32(156), int32(1))
	if v882 != int32(-2147483647) {
		v923 = v874
		goto L199
	} else {
		goto L242
	}
L236:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 168, 4)))
	v828 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8)))
	v829 = int64(56)
	v831 = int64(65280)
	v833 = int64(40)
	v836 = int64(16711680)
	v838 = int64(24)
	v840 = int64(4278190080)
	v842 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 16, 8))) = v828<<(uint(v829)%64) | v828&v831<<(uint(v833)%64) | (v828&v836<<(uint(v838)%64) | v828&v840<<(uint(v842)%64)) | (int64(base.Ui64(v828)>>(uint(v842)%64))&v840 | int64(base.Ui64(v828)>>(uint(v838)%64))&v836 | (int64(base.Ui64(v828)>>(uint(v833)%64))&v831 | int64(base.Ui64(v828)>>(uint(v829)%64))))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 172, 4)))
	if v865 != 0 {
		goto L239
	} else {
		goto L240
	}
L237:
	;
	v874 = v727
	v875 = v824
	goto L238
L238:
	;
	v877 = v875 & int32(-17)
	switch v877 - int32(1) {
	case 0:
		goto L235
	case 1, 3:
		goto L234
	default:
		v923 = v874
		goto L199
	}
L239:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 168, 4)))
	v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 16, 8))) = v867
	goto L241
L240:
	;
	goto L241
L241:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	v874 = v727 + int32(1)
	v875 = v871
	goto L238
L242:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v820+int32(32))
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L149
	} else {
		goto L243
	}
L243:
	;
	v923 = v874
	goto L199
L244:
	;
	v894 = int32(-65536)
	goto L246
L245:
	;
	v894 = int32(-1)
	goto L246
L246:
	;
	v895 = v889 + v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 160, 4))) = v895
	if v895 != 0 {
		v923 = v874
		goto L199
	} else {
		goto L247
	}
L247:
	;
	v898 = v820 + int32(32)
	v899 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v820, int32(164), 4))), uint32(v899))
	if v877 == int32(4) {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v898)
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L149
	} else {
		goto L254
	}
L249:
	;
	v904 = int32(3)
	v906 = base.AtomicRmwSub32(m, v898, int32(0), v904)
	if v906 != v904 {
		goto L248
	} else {
		goto L252
	}
L250:
	;
	goto L251
L251:
	;
	v909 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v820, int32(156), 4))), uint32(v909))
	v912 = int32(3)
	v914 = base.AtomicRmwSub32(m, v820, int32(32), v912)
	if v914 == v912 {
		v923 = v874
		goto L199
	} else {
		goto L253
	}
L252:
	;
	v923 = v874
	goto L199
L253:
	;
	goto L248
L254:
	;
	v923 = v874
	goto L199
L255:
	;
	goto L198
L256:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L257:
	;
	v993 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 8, 8)))
	if v993 != int64(0) {
		goto L261
	} else {
		goto L262
	}
L258:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v982 == int32(0) {
		goto L257
	} else {
		goto L259
	}
L259:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 1468, 4)))
	if v985 == int32(0) {
		goto L257
	} else {
		goto L260
	}
L260:
	;
	v988 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v985)), 8, 8))) = v988 + base.I64_extend_i32_u(v975)
	goto L257
L261:
	;
	F__Z15buf_flush_aheadyb(m, v993, base.I32_wrap_i64(v993)&int32(1))
	mBase = m.M
	v1000 = m.ExcPending
	if v1000 != 0 {
		goto L11
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	goto L1
L264:
	;
	goto L263
L265:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	v1004 = v1002 + int32(140)
	F__ZNSt3__25mutex4lockEv(m, v1004)
	mBase = m.M
	v1006 = m.ExcPending
	if v1006 != 0 {
		goto L11
	} else {
		goto L268
	}
L266:
	;
	goto L267
L267:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v1136 != 0 {
		goto L302
	} else {
		goto L303
	}
L268:
	;
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 0, 4)))
	v1010 = v1007 + int32(4)
	if v1008 != v1010 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1013 = v1008
	goto L272
L270:
	;
	goto L271
L271:
	;
	F__ZNSt3__25mutex6unlockEv(m, v1004)
	mBase = m.M
	v1101 = m.ExcPending
	if v1101 != 0 {
		goto L11
	} else {
		goto L290
	}
L272:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	v1026 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = v1026
	v1028 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v1028
	goto L274
L273:
	;
	goto L271
L274:
	;
	F__ZN9range_set9add_rangeE7range_t(m, v1025+int32(164), v16+int32(8))
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 4, 4)))
	if v1042 != 0 {
		goto L280
	} else {
		goto L281
	}
L276:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L11
	} else {
		goto L278
	}
L277:
	;
	goto L275
L278:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L279:
	;
	if v1074 != v1010 {
		v1013 = v1074
		goto L272
	} else {
		goto L289
	}
L280:
	;
	v1045 = v1042
	goto L283
L281:
	;
	goto L282
L282:
	;
	v1058 = v1013
	goto L286
L283:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 4)))
	if v1056 != 0 {
		v1045 = v1056
		goto L283
	} else {
		goto L285
	}
L285:
	;
	v1074 = v1045
	goto L279
L286:
	;
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 8, 4)))
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 4)))
	if v1058 != v1071 {
		v1058 = v1070
		goto L286
	} else {
		goto L288
	}
L287:
	;
	v1074 = v1070
	goto L279
L288:
	;
	goto L287
L289:
	;
	goto L273
L290:
	;
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	if v1102 != 0 {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 4, 4)))
	if v1103 != 0 {
		goto L295
	} else {
		goto L296
	}
L292:
	;
	goto L293
L293:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = int64(0)
	goto L267
L294:
	;
	if v1102 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L295:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v1102, v1104)
	mBase = m.M
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1103)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v1102, v1106)
	mBase = m.M
	F___wrap_free(m, v1103)
	mBase = m.M
	goto L297
L296:
	;
	goto L297
L297:
	;
	goto L294
L298:
	;
	goto L293
L299:
	;
	F_dlfree(m, v1102)
	mBase = m.M
	goto L298
L300:
	;
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1112 == int32(0) {
		goto L299
	} else {
		goto L301
	}
L301:
	;
	v1116 = F_malloc_usable_size(m, v1102)
	mBase = m.M
	v1119 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1116))
	goto L299
L302:
	;
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1142 = v1137 + v1136<<(uint(int32(3))%32)
	goto L305
L303:
	;
	goto L304
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	goto L1
L305:
	;
	v1155 = v1142 - int32(8)
	F__ZNK15mtr_memo_slot_t7releaseEv(m, v1155)
	mBase = m.M
	v1157 = m.ExcPending
	if v1157 != 0 {
		goto L11
	} else {
		goto L307
	}
L306:
	;
	goto L304
L307:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v1155 != v1158 {
		v1142 = v1155
		goto L305
	} else {
		goto L308
	}
L308:
	;
	goto L306
L309:
	;
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4)))
	if v1244 != 0 {
		goto L320
	} else {
		goto L321
	}
L310:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1188)), 8, 4)))
	if v1189 != 0 {
		goto L313
	} else {
		goto L314
	}
L311:
	;
	goto L312
L312:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = int32(0)
	goto L309
L313:
	;
	v1191 = v1189
	goto L316
L314:
	;
	goto L315
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(0)
	v1222 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v1222
	v1225 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v1225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v1225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v1222
	goto L309
L316:
	;
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1188, v1191)
	mBase = m.M
	v1205 = m.ExcPending
	if v1205 != 0 {
		goto L11
	} else {
		goto L318
	}
L317:
	;
	goto L315
L318:
	;
	if v1203 != 0 {
		v1191 = v1203
		goto L316
	} else {
		goto L319
	}
L319:
	;
	goto L317
L320:
	;
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m, v1246, v1244)
	mBase = m.M
	v1248 = m.ExcPending
	if v1248 != 0 {
		goto L11
	} else {
		goto L323
	}
L321:
	;
	goto L322
L322:
	;
	m.G0 = v16 + int32(48)
	return
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = int32(0)
	goto L322
}
func F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v136 int64
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v7&int32(1) != 0 {
		v27 = l2
		v28 = l3
		v29 = l4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v31 = int32(0)
	v32 = base.B2i32(v29 == v31)
	if v32 == v31 {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	v12 = l2
	v13 = l3
	v14 = l4
	goto L4
L4:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v17 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v16 != v17 {
		v27 = v12
		v28 = v13
		v29 = v14
		goto L2
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	v19 = int32(1)
	v24 = v14 - v19
	if v24 != 0 {
		v12 = v12 + v19
		v13 = v13 + v19
		v14 = v24
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	base.MemoryCopy(m, v27, v28, v29)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v41) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v115&int32(1) != 0 {
		goto L1
	} else {
		goto L29
	}
L12:
	;
	v44 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v44))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v49 = v47 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v49)
	if v47&int32(3) == int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	goto L11
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v55 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v63 = v60
	v64 = v55 << (uint(int32(3)) % 32)
	goto L18
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v67 != l1 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L15
L20:
	;
	v99 = int32(8)
	v102 = v64 - v99
	if v102 != 0 {
		v63 = v63 + v99
		v64 = v102
		goto L18
	} else {
		goto L28
	}
L21:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(4))), 0, 4)))
	if v71&int32(6) == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if v71&int32(16) != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(4))), 0, 4))) = v71 | int32(16)
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v83&int32(8) != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v87 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v87) < base.Ui64(int64(2)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v95 = int32(8)
	goto L27
L26:
	;
	v95 = int32(0)
	goto L27
L27:
	;
	v96 = v88&int32(247) | v95
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v96)
	goto L11
L28:
	;
	goto L19
L29:
	;
	v118 = v27 - v36
	if base.Ui32(v29) <= base.Ui32(int32(490)) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v154 = v118 + v29
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v154)
	goto L1
L31:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v125 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v121, l1, v29, int32(1), v118&int32(65535))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v140 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v136, l1, v29, int32(0), v118&int32(65535))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L34
	} else {
		goto L39
	}
L34:
	;
	return
L35:
	;
	if v32 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	base.MemoryCopy(m, v125, v27, v29)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 516, 4))) = v125 + v29 - v130 - int32(8)
	goto L30
L39:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 516, 4))) = v140 - v142 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), v27, v29)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L34
	} else {
		goto L40
	}
L40:
	;
	goto L30
}
func F__ZN5mtr_t6x_lockEP8sux_lockI14ssux_lock_implILb1EEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(4))), 0, 4)))
	v10 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(132), 4)))))
	if v8 == v10 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v12 + int32(1)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if base.Ui32(v33) <= base.Ui32(v32) {
			F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v43 = v42
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v47 = v44 + v43<<(uint(int32(3))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
				return
			}
		} else {
			v43 = v32
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v47 = v44 + v43<<(uint(int32(3))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
			return
		}
	} else {
		v16 = int32(0)
		v19 = base.AtomicRmwCmpxchg32(m, l1, v16, v16, int32(3))
		if v19 != 0 {
			F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, l1)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				v24 = base.AtomicRmwOr32(m, l1, int32(124), int32(-2147483648))
				if v24 != 0 {
					F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, l1, v24)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(1)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(132), 4))), uint32(v8))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						if base.Ui32(v33) <= base.Ui32(v32) {
							F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v43 = v42
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v47 = v44 + v43<<(uint(int32(3))%32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
								return
							}
						} else {
							v43 = v32
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v47 = v44 + v43<<(uint(int32(3))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(1)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(132), 4))), uint32(v8))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					if base.Ui32(v33) <= base.Ui32(v32) {
						F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v43 = v42
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v47 = v44 + v43<<(uint(int32(3))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
							return
						}
					} else {
						v43 = v32
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v47 = v44 + v43<<(uint(int32(3))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
						return
					}
				}
			}
		} else {
			v24 = base.AtomicRmwOr32(m, l1, int32(124), int32(-2147483648))
			if v24 != 0 {
				F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, l1, v24)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(1)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(132), 4))), uint32(v8))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					if base.Ui32(v33) <= base.Ui32(v32) {
						F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v43 = v42
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v47 = v44 + v43<<(uint(int32(3))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
							return
						}
					} else {
						v43 = v32
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v47 = v44 + v43<<(uint(int32(3))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(1)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(132), 4))), uint32(v8))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				if base.Ui32(v33) <= base.Ui32(v32) {
					F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v43 = v42
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v47 = v44 + v43<<(uint(int32(3))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
						return
					}
				} else {
					v43 = v32
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v47 = v44 + v43<<(uint(int32(3))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = l1
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v51 + int32(1)
					return
				}
			}
		}
	}
}
func F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	v6 = int32(0)
	v15 = int32(17)
	v16 = int32(1)
	if l2 == v6 {
		v30 = l4
		v31 = v15
		v33 = v16
		v34 = v6
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if l2 != v21 {
			v30 = l4
			v31 = v15
			v33 = v16
			v34 = int32(0)
		} else {
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
			if base.Ui32(l4) < base.Ui32(v24) {
				v30 = l4
				v31 = v15
				v33 = v16
				v34 = int32(0)
			} else {
				v30 = l4 - v24
				v31 = int32(7)
				v33 = int32(0)
				v34 = int32(128)
			}
		}
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 516, 4)))
	if base.Ui32(int32(509)) <= base.Ui32(l3+v31+v37) {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		if v41 == int32(0) {
			v44 = int32(0)
			v47 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v44, int32(520), v44)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v47
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
				v60 = v47
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(24))), 0, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(36))), 0, 4)))
				v69 = v67 + int32(520)
				if base.Ui32(v64) < base.Ui32(v69) {
					v72 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v60, int32(520))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(36))), 0, 4)))
						v79 = v72
						v80 = v76 + int32(520)
						v81 = v76
						v82 = v79 + v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
						v97 = v82
						v100 = v95
						v101 = v100 + v97
						v103 = v101 + int32(9)
						v105 = v101 + int32(8)
						if v33 != 0 {
							v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v166 = v109
								v169 = int32(1)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v115 = int32(128)
									v116 = v109 - v115
									v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
									v166 = v116
									v169 = int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v126 = v109 - int32(16512)
										v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
										v157 = v126
										v158 = int32(1)
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v136 = v109 - int32(2113664)
											v149 = v136
											v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
											v151 = int32(2)
										} else {
											v143 = v109 - int32(270549120)
											v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
											v149 = v143
											v150 = int32(240)
											v151 = int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
										v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
										v157 = v149
										v158 = v151
									}
									v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
									v166 = v157
									v169 = v158 + int32(2)
								}
							}
							v170 = v169 + v105
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
							v173 = v169 + int32(1)
							v174 = base.I32_wrap_i64(l1)
							if base.Ui32(v174) < base.Ui32(int32(128)) {
								v233 = v174
								v235 = v173
							} else {
								v177 = v173 + v105
								if base.Ui32(v174) <= base.Ui32(int32(16511)) {
									v180 = int32(128)
									v181 = v174 - v180
									v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
									v233 = v181
									v235 = v169 + int32(2)
								} else {
									if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
										v192 = v174 - int32(16512)
										v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
										v224 = v173
										v225 = v192
									} else {
										if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
											v203 = v174 - int32(2113664)
											v216 = v169 + int32(2)
											v217 = v203
											v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v209 = v174 - int32(270549120)
											v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
											v216 = v169 + int32(3)
											v217 = v209
											v218 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
										v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
										v224 = v216
										v225 = v217
									}
									v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
									v233 = v225
									v235 = v224 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
							v241 = v235 + int32(1)
						} else {
							v241 = int32(1)
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v304 = v30
							v306 = v241
						} else {
							v248 = v241 + v105
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v251 = int32(128)
								v252 = v30 - v251
								v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
								v304 = v252
								v306 = v241 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v263 = v30 - int32(16512)
									v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
									v295 = v263
									v296 = v241
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v272 = v30 - int32(2113664)
										v287 = v272
										v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
										v289 = v241 + int32(1)
									} else {
										v280 = v30 - int32(270549120)
										v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
										v287 = v280
										v288 = int32(240)
										v289 = v241 + int32(2)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
									v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
									v295 = v287
									v296 = v289
								}
								v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
								v304 = v295
								v306 = v296 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
						v311 = v306 + int32(1)
						if int32(17) <= v311+l3 {
							v316 = v34 | int32(80)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
							v321 = l3 + v306 - int32(14)
							if base.Ui32(int32(16510)) < base.Ui32(v321) {
								v326 = int32(2)
							} else {
								v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
							}
							v327 = v326 + v321
							if base.Ui32(v327) < base.Ui32(int32(128)) {
								v382 = v327
								v384 = v103
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(16511)) {
									v332 = int32(128)
									v333 = v327 - v332
									v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
									v382 = v333
									v384 = v101 + int32(10)
								} else {
									if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
										v344 = v327 - int32(16512)
										v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
										v375 = v344
										v376 = v103
									} else {
										if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
											v355 = v327 - int32(2113664)
											v368 = v355
											v369 = v101 + int32(10)
											v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v361 = v327 - int32(270549120)
											v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
											v368 = v361
											v369 = v101 + int32(11)
											v370 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
										v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
										v375 = v368
										v376 = v369
									}
									v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
									v382 = v375
									v384 = v376 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
							v387 = v384 + int32(1)
							if v33 != 0 {
								v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
								if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
									v448 = v390
									v449 = v387
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
										v395 = int32(128)
										v396 = v390 - v395
										v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
										v448 = v396
										v449 = v384 + int32(2)
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
											v407 = v390 - int32(16512)
											v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
											v438 = v387
											v440 = v407
										} else {
											if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
												v416 = v390 - int32(2113664)
												v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
												v432 = v416
												v433 = v384 + int32(2)
											} else {
												v424 = v390 - int32(270549120)
												v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
												v431 = int32(240)
												v432 = v424
												v433 = v384 + int32(3)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
											v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
											v438 = v433
											v440 = v432
										}
										v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
										v448 = v440
										v449 = v438 + int32(2)
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
								v452 = v449 + int32(1)
								v453 = base.I32_wrap_i64(l1)
								if base.Ui32(v453) < base.Ui32(int32(128)) {
									v508 = v453
									v510 = v452
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(16511)) {
										v458 = int32(128)
										v459 = v453 - v458
										v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
										v508 = v459
										v510 = v449 + int32(2)
									} else {
										if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
											v470 = v453 - int32(16512)
											v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
											v501 = v470
											v502 = v452
										} else {
											if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
												v481 = v453 - int32(2113664)
												v494 = v481
												v495 = v449 + int32(2)
												v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
											} else {
												v487 = v453 - int32(270549120)
												v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
												v494 = v487
												v495 = v449 + int32(3)
												v496 = int32(240)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
											v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
											v501 = v494
											v502 = v495
										}
										v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
										v508 = v501
										v510 = v502 + int32(2)
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
								v517 = v510 + int32(1)
							} else {
								v517 = v387
							}
							if base.Ui32(v30) < base.Ui32(int32(128)) {
								v572 = v30
								v574 = v517
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(16511)) {
									v522 = int32(128)
									v523 = v30 - v522
									v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
									v572 = v523
									v574 = v517 + int32(1)
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
										v534 = v30 - int32(16512)
										v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
										v565 = v534
										v566 = v517
									} else {
										if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
											v545 = v30 - int32(2113664)
											v558 = v545
											v559 = v517 + int32(1)
											v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v551 = v30 - int32(270549120)
											v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
											v558 = v551
											v559 = v517 + int32(2)
											v560 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
										v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
										v565 = v558
										v566 = v559
									}
									v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
									v572 = v565
									v574 = v566 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
							return v574 + int32(1)
						} else {
							v579 = v311 + v105
							v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(80)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
							return v579
						}
					}
				} else {
					v79 = v61
					v80 = v69
					v81 = v67
					v82 = v79 + v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
					v97 = v82
					v100 = v95
					v101 = v100 + v97
					v103 = v101 + int32(9)
					v105 = v101 + int32(8)
					if v33 != 0 {
						v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v166 = v109
							v169 = int32(1)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v115 = int32(128)
								v116 = v109 - v115
								v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
								v166 = v116
								v169 = int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v126 = v109 - int32(16512)
									v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
									v157 = v126
									v158 = int32(1)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v136 = v109 - int32(2113664)
										v149 = v136
										v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
										v151 = int32(2)
									} else {
										v143 = v109 - int32(270549120)
										v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
										v149 = v143
										v150 = int32(240)
										v151 = int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
									v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
									v157 = v149
									v158 = v151
								}
								v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
								v166 = v157
								v169 = v158 + int32(2)
							}
						}
						v170 = v169 + v105
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
						v173 = v169 + int32(1)
						v174 = base.I32_wrap_i64(l1)
						if base.Ui32(v174) < base.Ui32(int32(128)) {
							v233 = v174
							v235 = v173
						} else {
							v177 = v173 + v105
							if base.Ui32(v174) <= base.Ui32(int32(16511)) {
								v180 = int32(128)
								v181 = v174 - v180
								v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
								v233 = v181
								v235 = v169 + int32(2)
							} else {
								if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
									v192 = v174 - int32(16512)
									v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
									v224 = v173
									v225 = v192
								} else {
									if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
										v203 = v174 - int32(2113664)
										v216 = v169 + int32(2)
										v217 = v203
										v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v209 = v174 - int32(270549120)
										v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
										v216 = v169 + int32(3)
										v217 = v209
										v218 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
									v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
									v224 = v216
									v225 = v217
								}
								v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
								v233 = v225
								v235 = v224 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
						v241 = v235 + int32(1)
					} else {
						v241 = int32(1)
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v304 = v30
						v306 = v241
					} else {
						v248 = v241 + v105
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v251 = int32(128)
							v252 = v30 - v251
							v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
							v304 = v252
							v306 = v241 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v263 = v30 - int32(16512)
								v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
								v295 = v263
								v296 = v241
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v272 = v30 - int32(2113664)
									v287 = v272
									v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
									v289 = v241 + int32(1)
								} else {
									v280 = v30 - int32(270549120)
									v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
									v287 = v280
									v288 = int32(240)
									v289 = v241 + int32(2)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
								v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
								v295 = v287
								v296 = v289
							}
							v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
							v304 = v295
							v306 = v296 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
					v311 = v306 + int32(1)
					if int32(17) <= v311+l3 {
						v316 = v34 | int32(80)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
						v321 = l3 + v306 - int32(14)
						if base.Ui32(int32(16510)) < base.Ui32(v321) {
							v326 = int32(2)
						} else {
							v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
						}
						v327 = v326 + v321
						if base.Ui32(v327) < base.Ui32(int32(128)) {
							v382 = v327
							v384 = v103
						} else {
							if base.Ui32(v327) <= base.Ui32(int32(16511)) {
								v332 = int32(128)
								v333 = v327 - v332
								v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
								v382 = v333
								v384 = v101 + int32(10)
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
									v344 = v327 - int32(16512)
									v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
									v375 = v344
									v376 = v103
								} else {
									if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
										v355 = v327 - int32(2113664)
										v368 = v355
										v369 = v101 + int32(10)
										v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v361 = v327 - int32(270549120)
										v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
										v368 = v361
										v369 = v101 + int32(11)
										v370 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
									v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
									v375 = v368
									v376 = v369
								}
								v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
								v382 = v375
								v384 = v376 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
						v387 = v384 + int32(1)
						if v33 != 0 {
							v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v448 = v390
								v449 = v387
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v395 = int32(128)
									v396 = v390 - v395
									v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
									v448 = v396
									v449 = v384 + int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v407 = v390 - int32(16512)
										v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
										v438 = v387
										v440 = v407
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v416 = v390 - int32(2113664)
											v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
											v432 = v416
											v433 = v384 + int32(2)
										} else {
											v424 = v390 - int32(270549120)
											v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
											v431 = int32(240)
											v432 = v424
											v433 = v384 + int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
										v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
										v438 = v433
										v440 = v432
									}
									v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
									v448 = v440
									v449 = v438 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
							v452 = v449 + int32(1)
							v453 = base.I32_wrap_i64(l1)
							if base.Ui32(v453) < base.Ui32(int32(128)) {
								v508 = v453
								v510 = v452
							} else {
								if base.Ui32(v453) <= base.Ui32(int32(16511)) {
									v458 = int32(128)
									v459 = v453 - v458
									v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
									v508 = v459
									v510 = v449 + int32(2)
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
										v470 = v453 - int32(16512)
										v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
										v501 = v470
										v502 = v452
									} else {
										if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
											v481 = v453 - int32(2113664)
											v494 = v481
											v495 = v449 + int32(2)
											v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v487 = v453 - int32(270549120)
											v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
											v494 = v487
											v495 = v449 + int32(3)
											v496 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
										v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
										v501 = v494
										v502 = v495
									}
									v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
									v508 = v501
									v510 = v502 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
							v517 = v510 + int32(1)
						} else {
							v517 = v387
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v572 = v30
							v574 = v517
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v522 = int32(128)
								v523 = v30 - v522
								v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
								v572 = v523
								v574 = v517 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v534 = v30 - int32(16512)
									v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
									v565 = v534
									v566 = v517
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v545 = v30 - int32(2113664)
										v558 = v545
										v559 = v517 + int32(1)
										v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v551 = v30 - int32(270549120)
										v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
										v558 = v551
										v559 = v517 + int32(2)
										v560 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
									v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
									v565 = v558
									v566 = v559
								}
								v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
								v572 = v565
								v574 = v566 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
						return v574 + int32(1)
					} else {
						v579 = v311 + v105
						v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(80)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
						return v579
					}
				}
			}
		} else {
			v60 = v41
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(24))), 0, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(36))), 0, 4)))
			v69 = v67 + int32(520)
			if base.Ui32(v64) < base.Ui32(v69) {
				v72 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v60, int32(520))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(36))), 0, 4)))
					v79 = v72
					v80 = v76 + int32(520)
					v81 = v76
					v82 = v79 + v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
					v97 = v82
					v100 = v95
					v101 = v100 + v97
					v103 = v101 + int32(9)
					v105 = v101 + int32(8)
					if v33 != 0 {
						v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v166 = v109
							v169 = int32(1)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v115 = int32(128)
								v116 = v109 - v115
								v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
								v166 = v116
								v169 = int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v126 = v109 - int32(16512)
									v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
									v157 = v126
									v158 = int32(1)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v136 = v109 - int32(2113664)
										v149 = v136
										v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
										v151 = int32(2)
									} else {
										v143 = v109 - int32(270549120)
										v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
										v149 = v143
										v150 = int32(240)
										v151 = int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
									v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
									v157 = v149
									v158 = v151
								}
								v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
								v166 = v157
								v169 = v158 + int32(2)
							}
						}
						v170 = v169 + v105
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
						v173 = v169 + int32(1)
						v174 = base.I32_wrap_i64(l1)
						if base.Ui32(v174) < base.Ui32(int32(128)) {
							v233 = v174
							v235 = v173
						} else {
							v177 = v173 + v105
							if base.Ui32(v174) <= base.Ui32(int32(16511)) {
								v180 = int32(128)
								v181 = v174 - v180
								v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
								v233 = v181
								v235 = v169 + int32(2)
							} else {
								if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
									v192 = v174 - int32(16512)
									v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
									v224 = v173
									v225 = v192
								} else {
									if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
										v203 = v174 - int32(2113664)
										v216 = v169 + int32(2)
										v217 = v203
										v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v209 = v174 - int32(270549120)
										v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
										v216 = v169 + int32(3)
										v217 = v209
										v218 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
									v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
									v224 = v216
									v225 = v217
								}
								v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
								v233 = v225
								v235 = v224 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
						v241 = v235 + int32(1)
					} else {
						v241 = int32(1)
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v304 = v30
						v306 = v241
					} else {
						v248 = v241 + v105
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v251 = int32(128)
							v252 = v30 - v251
							v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
							v304 = v252
							v306 = v241 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v263 = v30 - int32(16512)
								v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
								v295 = v263
								v296 = v241
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v272 = v30 - int32(2113664)
									v287 = v272
									v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
									v289 = v241 + int32(1)
								} else {
									v280 = v30 - int32(270549120)
									v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
									v287 = v280
									v288 = int32(240)
									v289 = v241 + int32(2)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
								v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
								v295 = v287
								v296 = v289
							}
							v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
							v304 = v295
							v306 = v296 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
					v311 = v306 + int32(1)
					if int32(17) <= v311+l3 {
						v316 = v34 | int32(80)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
						v321 = l3 + v306 - int32(14)
						if base.Ui32(int32(16510)) < base.Ui32(v321) {
							v326 = int32(2)
						} else {
							v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
						}
						v327 = v326 + v321
						if base.Ui32(v327) < base.Ui32(int32(128)) {
							v382 = v327
							v384 = v103
						} else {
							if base.Ui32(v327) <= base.Ui32(int32(16511)) {
								v332 = int32(128)
								v333 = v327 - v332
								v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
								v382 = v333
								v384 = v101 + int32(10)
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
									v344 = v327 - int32(16512)
									v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
									v375 = v344
									v376 = v103
								} else {
									if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
										v355 = v327 - int32(2113664)
										v368 = v355
										v369 = v101 + int32(10)
										v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v361 = v327 - int32(270549120)
										v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
										v368 = v361
										v369 = v101 + int32(11)
										v370 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
									v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
									v375 = v368
									v376 = v369
								}
								v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
								v382 = v375
								v384 = v376 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
						v387 = v384 + int32(1)
						if v33 != 0 {
							v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v448 = v390
								v449 = v387
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v395 = int32(128)
									v396 = v390 - v395
									v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
									v448 = v396
									v449 = v384 + int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v407 = v390 - int32(16512)
										v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
										v438 = v387
										v440 = v407
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v416 = v390 - int32(2113664)
											v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
											v432 = v416
											v433 = v384 + int32(2)
										} else {
											v424 = v390 - int32(270549120)
											v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
											v431 = int32(240)
											v432 = v424
											v433 = v384 + int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
										v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
										v438 = v433
										v440 = v432
									}
									v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
									v448 = v440
									v449 = v438 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
							v452 = v449 + int32(1)
							v453 = base.I32_wrap_i64(l1)
							if base.Ui32(v453) < base.Ui32(int32(128)) {
								v508 = v453
								v510 = v452
							} else {
								if base.Ui32(v453) <= base.Ui32(int32(16511)) {
									v458 = int32(128)
									v459 = v453 - v458
									v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
									v508 = v459
									v510 = v449 + int32(2)
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
										v470 = v453 - int32(16512)
										v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
										v501 = v470
										v502 = v452
									} else {
										if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
											v481 = v453 - int32(2113664)
											v494 = v481
											v495 = v449 + int32(2)
											v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v487 = v453 - int32(270549120)
											v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
											v494 = v487
											v495 = v449 + int32(3)
											v496 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
										v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
										v501 = v494
										v502 = v495
									}
									v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
									v508 = v501
									v510 = v502 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
							v517 = v510 + int32(1)
						} else {
							v517 = v387
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v572 = v30
							v574 = v517
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v522 = int32(128)
								v523 = v30 - v522
								v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
								v572 = v523
								v574 = v517 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v534 = v30 - int32(16512)
									v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
									v565 = v534
									v566 = v517
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v545 = v30 - int32(2113664)
										v558 = v545
										v559 = v517 + int32(1)
										v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v551 = v30 - int32(270549120)
										v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
										v558 = v551
										v559 = v517 + int32(2)
										v560 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
									v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
									v565 = v558
									v566 = v559
								}
								v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
								v572 = v565
								v574 = v566 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
						return v574 + int32(1)
					} else {
						v579 = v311 + v105
						v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(80)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
						return v579
					}
				}
			} else {
				v79 = v61
				v80 = v69
				v81 = v67
				v82 = v79 + v81
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
				v97 = v82
				v100 = v95
				v101 = v100 + v97
				v103 = v101 + int32(9)
				v105 = v101 + int32(8)
				if v33 != 0 {
					v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
					if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
						v166 = v109
						v169 = int32(1)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
							v115 = int32(128)
							v116 = v109 - v115
							v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
							v166 = v116
							v169 = int32(2)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
								v126 = v109 - int32(16512)
								v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
								v157 = v126
								v158 = int32(1)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
									v136 = v109 - int32(2113664)
									v149 = v136
									v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
									v151 = int32(2)
								} else {
									v143 = v109 - int32(270549120)
									v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
									v149 = v143
									v150 = int32(240)
									v151 = int32(3)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
								v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
								v157 = v149
								v158 = v151
							}
							v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
							v166 = v157
							v169 = v158 + int32(2)
						}
					}
					v170 = v169 + v105
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
					v173 = v169 + int32(1)
					v174 = base.I32_wrap_i64(l1)
					if base.Ui32(v174) < base.Ui32(int32(128)) {
						v233 = v174
						v235 = v173
					} else {
						v177 = v173 + v105
						if base.Ui32(v174) <= base.Ui32(int32(16511)) {
							v180 = int32(128)
							v181 = v174 - v180
							v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
							v233 = v181
							v235 = v169 + int32(2)
						} else {
							if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
								v192 = v174 - int32(16512)
								v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
								v224 = v173
								v225 = v192
							} else {
								if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
									v203 = v174 - int32(2113664)
									v216 = v169 + int32(2)
									v217 = v203
									v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v209 = v174 - int32(270549120)
									v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
									v216 = v169 + int32(3)
									v217 = v209
									v218 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
								v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
								v224 = v216
								v225 = v217
							}
							v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
							v233 = v225
							v235 = v224 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
					v241 = v235 + int32(1)
				} else {
					v241 = int32(1)
				}
				if base.Ui32(v30) < base.Ui32(int32(128)) {
					v304 = v30
					v306 = v241
				} else {
					v248 = v241 + v105
					if base.Ui32(v30) <= base.Ui32(int32(16511)) {
						v251 = int32(128)
						v252 = v30 - v251
						v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
						v304 = v252
						v306 = v241 + int32(1)
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
							v263 = v30 - int32(16512)
							v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
							v295 = v263
							v296 = v241
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
								v272 = v30 - int32(2113664)
								v287 = v272
								v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
								v289 = v241 + int32(1)
							} else {
								v280 = v30 - int32(270549120)
								v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
								v287 = v280
								v288 = int32(240)
								v289 = v241 + int32(2)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
							v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
							v295 = v287
							v296 = v289
						}
						v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
						v304 = v295
						v306 = v296 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
				v311 = v306 + int32(1)
				if int32(17) <= v311+l3 {
					v316 = v34 | int32(80)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
					v321 = l3 + v306 - int32(14)
					if base.Ui32(int32(16510)) < base.Ui32(v321) {
						v326 = int32(2)
					} else {
						v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
					}
					v327 = v326 + v321
					if base.Ui32(v327) < base.Ui32(int32(128)) {
						v382 = v327
						v384 = v103
					} else {
						if base.Ui32(v327) <= base.Ui32(int32(16511)) {
							v332 = int32(128)
							v333 = v327 - v332
							v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
							v382 = v333
							v384 = v101 + int32(10)
						} else {
							if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
								v344 = v327 - int32(16512)
								v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
								v375 = v344
								v376 = v103
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
									v355 = v327 - int32(2113664)
									v368 = v355
									v369 = v101 + int32(10)
									v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v361 = v327 - int32(270549120)
									v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
									v368 = v361
									v369 = v101 + int32(11)
									v370 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
								v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
								v375 = v368
								v376 = v369
							}
							v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
							v382 = v375
							v384 = v376 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
					v387 = v384 + int32(1)
					if v33 != 0 {
						v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v448 = v390
							v449 = v387
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v395 = int32(128)
								v396 = v390 - v395
								v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
								v448 = v396
								v449 = v384 + int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v407 = v390 - int32(16512)
									v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
									v438 = v387
									v440 = v407
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v416 = v390 - int32(2113664)
										v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
										v432 = v416
										v433 = v384 + int32(2)
									} else {
										v424 = v390 - int32(270549120)
										v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
										v431 = int32(240)
										v432 = v424
										v433 = v384 + int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
									v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
									v438 = v433
									v440 = v432
								}
								v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
								v448 = v440
								v449 = v438 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
						v452 = v449 + int32(1)
						v453 = base.I32_wrap_i64(l1)
						if base.Ui32(v453) < base.Ui32(int32(128)) {
							v508 = v453
							v510 = v452
						} else {
							if base.Ui32(v453) <= base.Ui32(int32(16511)) {
								v458 = int32(128)
								v459 = v453 - v458
								v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
								v508 = v459
								v510 = v449 + int32(2)
							} else {
								if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
									v470 = v453 - int32(16512)
									v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
									v501 = v470
									v502 = v452
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
										v481 = v453 - int32(2113664)
										v494 = v481
										v495 = v449 + int32(2)
										v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v487 = v453 - int32(270549120)
										v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
										v494 = v487
										v495 = v449 + int32(3)
										v496 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
									v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
									v501 = v494
									v502 = v495
								}
								v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
								v508 = v501
								v510 = v502 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
						v517 = v510 + int32(1)
					} else {
						v517 = v387
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v572 = v30
						v574 = v517
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v522 = int32(128)
							v523 = v30 - v522
							v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
							v572 = v523
							v574 = v517 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v534 = v30 - int32(16512)
								v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
								v565 = v534
								v566 = v517
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v545 = v30 - int32(2113664)
									v558 = v545
									v559 = v517 + int32(1)
									v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v551 = v30 - int32(270549120)
									v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
									v558 = v551
									v559 = v517 + int32(2)
									v560 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
								v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
								v565 = v558
								v566 = v559
							}
							v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
							v572 = v565
							v574 = v566 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
					return v574 + int32(1)
				} else {
					v579 = v311 + v105
					v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(80)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
					return v579
				}
			}
		}
	} else {
		v97 = v36
		v100 = v37
		v101 = v100 + v97
		v103 = v101 + int32(9)
		v105 = v101 + int32(8)
		if v33 != 0 {
			v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
			if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
				v166 = v109
				v169 = int32(1)
			} else {
				if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
					v115 = int32(128)
					v116 = v109 - v115
					v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
					v166 = v116
					v169 = int32(2)
				} else {
					if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
						v126 = v109 - int32(16512)
						v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
						v157 = v126
						v158 = int32(1)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
							v136 = v109 - int32(2113664)
							v149 = v136
							v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
							v151 = int32(2)
						} else {
							v143 = v109 - int32(270549120)
							v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
							v149 = v143
							v150 = int32(240)
							v151 = int32(3)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
						v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
						v157 = v149
						v158 = v151
					}
					v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
					v166 = v157
					v169 = v158 + int32(2)
				}
			}
			v170 = v169 + v105
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
			v173 = v169 + int32(1)
			v174 = base.I32_wrap_i64(l1)
			if base.Ui32(v174) < base.Ui32(int32(128)) {
				v233 = v174
				v235 = v173
			} else {
				v177 = v173 + v105
				if base.Ui32(v174) <= base.Ui32(int32(16511)) {
					v180 = int32(128)
					v181 = v174 - v180
					v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
					v233 = v181
					v235 = v169 + int32(2)
				} else {
					if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
						v192 = v174 - int32(16512)
						v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
						v224 = v173
						v225 = v192
					} else {
						if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
							v203 = v174 - int32(2113664)
							v216 = v169 + int32(2)
							v217 = v203
							v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v209 = v174 - int32(270549120)
							v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
							v216 = v169 + int32(3)
							v217 = v209
							v218 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
						v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
						v224 = v216
						v225 = v217
					}
					v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
					v233 = v225
					v235 = v224 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
			v241 = v235 + int32(1)
		} else {
			v241 = int32(1)
		}
		if base.Ui32(v30) < base.Ui32(int32(128)) {
			v304 = v30
			v306 = v241
		} else {
			v248 = v241 + v105
			if base.Ui32(v30) <= base.Ui32(int32(16511)) {
				v251 = int32(128)
				v252 = v30 - v251
				v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
				v304 = v252
				v306 = v241 + int32(1)
			} else {
				if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
					v263 = v30 - int32(16512)
					v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
					v295 = v263
					v296 = v241
				} else {
					if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
						v272 = v30 - int32(2113664)
						v287 = v272
						v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
						v289 = v241 + int32(1)
					} else {
						v280 = v30 - int32(270549120)
						v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
						v287 = v280
						v288 = int32(240)
						v289 = v241 + int32(2)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
					v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
					v295 = v287
					v296 = v289
				}
				v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
				v304 = v295
				v306 = v296 + int32(2)
			}
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
		v311 = v306 + int32(1)
		if int32(17) <= v311+l3 {
			v316 = v34 | int32(80)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
			v321 = l3 + v306 - int32(14)
			if base.Ui32(int32(16510)) < base.Ui32(v321) {
				v326 = int32(2)
			} else {
				v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
			}
			v327 = v326 + v321
			if base.Ui32(v327) < base.Ui32(int32(128)) {
				v382 = v327
				v384 = v103
			} else {
				if base.Ui32(v327) <= base.Ui32(int32(16511)) {
					v332 = int32(128)
					v333 = v327 - v332
					v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
					v382 = v333
					v384 = v101 + int32(10)
				} else {
					if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
						v344 = v327 - int32(16512)
						v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
						v375 = v344
						v376 = v103
					} else {
						if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
							v355 = v327 - int32(2113664)
							v368 = v355
							v369 = v101 + int32(10)
							v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v361 = v327 - int32(270549120)
							v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
							v368 = v361
							v369 = v101 + int32(11)
							v370 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
						v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
						v375 = v368
						v376 = v369
					}
					v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
					v382 = v375
					v384 = v376 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
			v387 = v384 + int32(1)
			if v33 != 0 {
				v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
				if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
					v448 = v390
					v449 = v387
				} else {
					if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
						v395 = int32(128)
						v396 = v390 - v395
						v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
						v448 = v396
						v449 = v384 + int32(2)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
							v407 = v390 - int32(16512)
							v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
							v438 = v387
							v440 = v407
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
								v416 = v390 - int32(2113664)
								v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
								v432 = v416
								v433 = v384 + int32(2)
							} else {
								v424 = v390 - int32(270549120)
								v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
								v431 = int32(240)
								v432 = v424
								v433 = v384 + int32(3)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
							v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
							v438 = v433
							v440 = v432
						}
						v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
						v448 = v440
						v449 = v438 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
				v452 = v449 + int32(1)
				v453 = base.I32_wrap_i64(l1)
				if base.Ui32(v453) < base.Ui32(int32(128)) {
					v508 = v453
					v510 = v452
				} else {
					if base.Ui32(v453) <= base.Ui32(int32(16511)) {
						v458 = int32(128)
						v459 = v453 - v458
						v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
						v508 = v459
						v510 = v449 + int32(2)
					} else {
						if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
							v470 = v453 - int32(16512)
							v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
							v501 = v470
							v502 = v452
						} else {
							if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
								v481 = v453 - int32(2113664)
								v494 = v481
								v495 = v449 + int32(2)
								v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
							} else {
								v487 = v453 - int32(270549120)
								v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
								v494 = v487
								v495 = v449 + int32(3)
								v496 = int32(240)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
							v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
							v501 = v494
							v502 = v495
						}
						v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
						v508 = v501
						v510 = v502 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
				v517 = v510 + int32(1)
			} else {
				v517 = v387
			}
			if base.Ui32(v30) < base.Ui32(int32(128)) {
				v572 = v30
				v574 = v517
			} else {
				if base.Ui32(v30) <= base.Ui32(int32(16511)) {
					v522 = int32(128)
					v523 = v30 - v522
					v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
					v572 = v523
					v574 = v517 + int32(1)
				} else {
					if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
						v534 = v30 - int32(16512)
						v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
						v565 = v534
						v566 = v517
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
							v545 = v30 - int32(2113664)
							v558 = v545
							v559 = v517 + int32(1)
							v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v551 = v30 - int32(270549120)
							v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
							v558 = v551
							v559 = v517 + int32(2)
							v560 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
						v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
						v565 = v558
						v566 = v559
					}
					v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
					v572 = v565
					v574 = v566 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
			return v574 + int32(1)
		} else {
			v579 = v311 + v105
			v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(80)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
			return v579
		}
	}
}
